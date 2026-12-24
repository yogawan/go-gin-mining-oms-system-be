package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

const schemaMigrationsTable = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version BIGINT PRIMARY KEY,
	dirty BOOLEAN NOT NULL DEFAULT FALSE,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

var (
	// ErrDirtyDatabase indicates a previous migration failed mid-way and requires manual intervention + Force.
	ErrDirtyDatabase = errors.New("database is in dirty migration state")
	// ErrNoMigrations indicates no valid migration files were discovered.
	ErrNoMigrations = errors.New("no migration files found")
)

// Migration represents a paired versioned SQL migration (up and optional down).
type Migration struct {
	Version int64
	Name    string
	UpSQL   string
	DownSQL string
}

// Migrator executes versioned SQL up and down migrations tracked in schema_migrations.
type Migrator struct {
	db         *gorm.DB
	logger     *slog.Logger
	migrations []Migration
}

// NewMigrator loads and validates *.up.sql / *.down.sql migration files from fsys.
func NewMigrator(db *gorm.DB, fsys fs.FS, logger *slog.Logger) (*Migrator, error) {
	if db == nil {
		return nil, errors.New("migrator: db is nil")
	}
	if fsys == nil {
		return nil, errors.New("migrator: fsys is nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	migrations, err := loadMigrations(fsys)
	if err != nil {
		return nil, err
	}

	return &Migrator{
		db:         db,
		logger:     logger,
		migrations: migrations,
	}, nil
}

// Migrations returns a copy of the loaded migrations sorted by version ascending.
func (m *Migrator) Migrations() []Migration {
	out := make([]Migration, len(m.migrations))
	copy(out, m.migrations)
	return out
}

// Up applies all pending up migrations in ascending version order.
func (m *Migrator) Up(ctx context.Context) error {
	if len(m.migrations) == 0 {
		return ErrNoMigrations
	}

	sqlDB, err := m.db.DB()
	if err != nil {
		return fmt.Errorf("migrator: db.DB: %w", err)
	}

	if err := ensureMigrationsTable(ctx, sqlDB); err != nil {
		return err
	}

	currentVersion, dirty, err := m.Version(ctx)
	if err != nil {
		return err
	}
	if dirty {
		return fmt.Errorf("%w at version %d", ErrDirtyDatabase, currentVersion)
	}

	applied := 0
	for _, mig := range m.migrations {
		if mig.Version <= currentVersion {
			continue
		}
		if strings.TrimSpace(mig.UpSQL) == "" {
			return fmt.Errorf("migration %d (%s) has empty up SQL", mig.Version, mig.Name)
		}

		if err := applyMigration(ctx, sqlDB, mig.Version, mig.UpSQL, false); err != nil {
			return fmt.Errorf("apply migration %d (%s): %w", mig.Version, mig.Name, err)
		}

		applied++
		m.logger.Info("migration applied", "version", mig.Version, "name", mig.Name)
	}

	if applied == 0 {
		m.logger.Info("migrations: no pending changes", "version", currentVersion)
	}
	return nil
}

// Down rolls back up to `steps` applied migrations in descending version order.
// If steps <= 0, all applied migrations are rolled back.
func (m *Migrator) Down(ctx context.Context, steps int) error {
	if len(m.migrations) == 0 {
		return ErrNoMigrations
	}

	sqlDB, err := m.db.DB()
	if err != nil {
		return fmt.Errorf("migrator: db.DB: %w", err)
	}

	if err := ensureMigrationsTable(ctx, sqlDB); err != nil {
		return err
	}

	currentVersion, dirty, err := m.Version(ctx)
	if err != nil {
		return err
	}
	if dirty {
		return fmt.Errorf("%w at version %d", ErrDirtyDatabase, currentVersion)
	}
	if currentVersion == 0 {
		m.logger.Info("migrations: nothing to roll back")
		return nil
	}

	rolledBack := 0
	for i := len(m.migrations) - 1; i >= 0; i-- {
		mig := m.migrations[i]
		if mig.Version > currentVersion {
			continue
		}
		if steps > 0 && rolledBack >= steps {
			break
		}
		if strings.TrimSpace(mig.DownSQL) == "" {
			return fmt.Errorf("migration %d (%s) has empty down SQL", mig.Version, mig.Name)
		}

		if err := applyMigration(ctx, sqlDB, mig.Version, mig.DownSQL, true); err != nil {
			return fmt.Errorf("rollback migration %d (%s): %w", mig.Version, mig.Name, err)
		}

		rolledBack++
		m.logger.Info("migration rolled back", "version", mig.Version, "name", mig.Name)
	}

	return nil
}

// Version returns the latest applied migration version and whether the database is dirty.
func (m *Migrator) Version(ctx context.Context) (int64, bool, error) {
	sqlDB, err := m.db.DB()
	if err != nil {
		return 0, false, fmt.Errorf("migrator: db.DB: %w", err)
	}

	if err := ensureMigrationsTable(ctx, sqlDB); err != nil {
		return 0, false, err
	}

	var version int64
	var dirty bool
	err = sqlDB.QueryRowContext(ctx,
		`SELECT version, dirty FROM schema_migrations ORDER BY version DESC LIMIT 1`,
	).Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("query schema_migrations: %w", err)
	}
	return version, dirty, nil
}

// Force resets the dirty flag and sets the recorded migration version.
func (m *Migrator) Force(ctx context.Context, version int64) error {
	if version < 0 {
		return errors.New("migrator: version must be >= 0")
	}

	sqlDB, err := m.db.DB()
	if err != nil {
		return fmt.Errorf("migrator: db.DB: %w", err)
	}

	if err := ensureMigrationsTable(ctx, sqlDB); err != nil {
		return err
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations`); err != nil {
		return fmt.Errorf("clear schema_migrations: %w", err)
	}
	if version > 0 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (version, dirty) VALUES ($1, FALSE)`,
			version,
		); err != nil {
			return fmt.Errorf("insert forced version: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit force: %w", err)
	}
	return nil
}

func ensureMigrationsTable(ctx context.Context, sqlDB *sql.DB) error {
	if _, err := sqlDB.ExecContext(ctx, schemaMigrationsTable); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	return nil
}

func applyMigration(ctx context.Context, sqlDB *sql.DB, version int64, query string, isDown bool) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query); err != nil {
		return err
	}

	if isDown {
		if _, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version = $1`, version); err != nil {
			return fmt.Errorf("delete migration record: %w", err)
		}
	} else {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (version, dirty) VALUES ($1, FALSE)
			 ON CONFLICT (version) DO UPDATE SET dirty = FALSE, applied_at = NOW()`,
			version,
		); err != nil {
			return fmt.Errorf("record migration version: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}

func loadMigrations(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	byVersion := make(map[int64]*Migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		version, migName, direction, ok := parseMigrationFilename(name)
		if !ok {
			continue
		}

		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read migration file %s: %w", name, err)
		}

		mig, exists := byVersion[version]
		if !exists {
			mig = &Migration{Version: version, Name: migName}
			byVersion[version] = mig
		}

		switch direction {
		case "up":
			if mig.UpSQL != "" {
				return nil, fmt.Errorf("duplicate up migration for version %d", version)
			}
			mig.UpSQL = string(content)
		case "down":
			if mig.DownSQL != "" {
				return nil, fmt.Errorf("duplicate down migration for version %d", version)
			}
			mig.DownSQL = string(content)
		}
	}

	versions := make([]int64, 0, len(byVersion))
	for v := range byVersion {
		versions = append(versions, v)
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })

	result := make([]Migration, 0, len(versions))
	for _, v := range versions {
		result = append(result, *byVersion[v])
	}
	return result, nil
}

// parseMigrationFilename parses "<version>_<name>.(up|down).sql".
func parseMigrationFilename(filename string) (version int64, name string, direction string, ok bool) {
	switch {
	case strings.HasSuffix(filename, ".up.sql"):
		direction = "up"
		filename = strings.TrimSuffix(filename, ".up.sql")
	case strings.HasSuffix(filename, ".down.sql"):
		direction = "down"
		filename = strings.TrimSuffix(filename, ".down.sql")
	default:
		return 0, "", "", false
	}

	idx := strings.IndexByte(filename, '_')
	if idx <= 0 || idx == len(filename)-1 {
		return 0, "", "", false
	}

	v, err := strconv.ParseInt(filename[:idx], 10, 64)
	if err != nil || v <= 0 {
		return 0, "", "", false
	}

	return v, filename[idx+1:], direction, true
}
