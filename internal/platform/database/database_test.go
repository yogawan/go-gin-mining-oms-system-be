package database

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "mining_user")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "mining_oms")
	t.Setenv("DB_SSLMODE", "verify-full")
	t.Setenv("DB_MAX_OPEN_CONNS", "30")
	t.Setenv("DB_MAX_IDLE_CONNS", "12")
	t.Setenv("DB_CONN_MAX_LIFETIME", "10m")
	t.Setenv("DB_LOG_LEVEL", "info")

	cfg := LoadConfigFromEnv()

	if cfg.Host != "db.internal" || cfg.Port != "5433" {
		t.Fatalf("unexpected host/port: %s:%s", cfg.Host, cfg.Port)
	}
	if cfg.MaxOpenConns != 30 || cfg.MaxIdleConns != 12 {
		t.Fatalf("unexpected pool sizes: %d/%d", cfg.MaxOpenConns, cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime != 10*time.Minute {
		t.Fatalf("unexpected ConnMaxLifetime: %v", cfg.ConnMaxLifetime)
	}

	dsn, err := cfg.EffectiveDSN()
	if err != nil {
		t.Fatalf("EffectiveDSN error: %v", err)
	}
	if dsn == "" {
		t.Fatal("expected non-empty DSN")
	}
}

func TestConfig_ValidateAndEffectiveDSN(t *testing.T) {
	t.Parallel()

	t.Run("missing fields fails", func(t *testing.T) {
		t.Parallel()
		cfg := Config{}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected validation error for empty config")
		}
	})

	t.Run("explicit DSN takes precedence", func(t *testing.T) {
		t.Parallel()
		want := "postgres://user:pass@localhost:5432/oms?sslmode=disable"
		cfg := Config{DSN: want}
		got, err := cfg.EffectiveDSN()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestConnectWithRetry_RespectsContextCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	cfg := Config{
		DSN:        "host=127.0.0.1 port=1 user=invalid dbname=invalid sslmode=disable connect_timeout=1",
		MaxRetries: 5,
		LogLevel:   "silent",
	}

	_, err := ConnectWithRetry(ctx, cfg, discardLogger())
	if err == nil {
		t.Fatal("expected error connecting to unreachable port")
	}
}

func TestPingAndClose_NilSafety(t *testing.T) {
	t.Parallel()

	if err := Ping(context.Background(), nil); err == nil {
		t.Fatal("expected error when pinging nil db")
	}
	if err := Close(nil); err != nil {
		t.Fatalf("expected nil error closing nil db, got %v", err)
	}
}

func TestTxContextHelpers(t *testing.T) {
	t.Parallel()

	root := &gorm.DB{}
	tx := &gorm.DB{}

	if got := TxFromCtx(context.Background(), root); got != root {
		t.Fatal("expected fallback db when context has no tx")
	}

	ctx := WithTx(context.Background(), tx)
	if got := TxFromCtx(ctx, root); got != tx {
		t.Fatal("expected tx from context")
	}
}

// TestPostgreSQLIntegration verifies live PostgreSQL connection, BaseModel UUID/timestamps/soft-delete,
// and versioned SQL migrations when TEST_DATABASE_URL or DATABASE_URL is configured.
func TestPostgreSQLIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: TEST_DATABASE_URL / DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := NewGORMDB(ctx, Config{DSN: dsn, LogLevel: "silent"}, discardLogger())
	if err != nil {
		t.Fatalf("NewGORMDB failed: %v", err)
	}
	defer func() { _ = Close(db) }()

	if err := Ping(ctx, db); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	// Verify BaseModel behavior against real PostgreSQL.
	type foundationProbe struct {
		BaseModel
		Name string `gorm:"type:varchar(100);not null"`
	}
	if err := db.AutoMigrate(&foundationProbe{}); err != nil {
		t.Fatalf("AutoMigrate probe failed: %v", err)
	}
	defer func() { _ = db.Migrator().DropTable(&foundationProbe{}) }()

	rec := &foundationProbe{Name: "phase1-check"}
	if err := db.WithContext(ctx).Create(rec).Error; err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if rec.ID == uuid.Nil {
		t.Fatal("expected auto-generated UUID")
	}
	if rec.CreatedAt.IsZero() || rec.UpdatedAt.IsZero() {
		t.Fatal("expected timestamps to be populated")
	}

	// Verify soft delete.
	if err := db.WithContext(ctx).Delete(rec).Error; err != nil {
		t.Fatalf("Soft delete failed: %v", err)
	}
	var count int64
	if err := db.WithContext(ctx).Model(&foundationProbe{}).Where("id = ?", rec.ID).Count(&count).Error; err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 active rows after soft delete, got %d", count)
	}

	// Verify versioned SQL migration up/down.
	fsys := fstest.MapFS{
		"000001_create_probe.up.sql":   {Data: []byte(`CREATE TABLE IF NOT EXISTS _phase1_mig_probe (id UUID PRIMARY KEY);`)},
		"000001_create_probe.down.sql": {Data: []byte(`DROP TABLE IF EXISTS _phase1_mig_probe;`)},
	}
	migrator, err := NewMigrator(db, fsys, discardLogger())
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}
	if err := migrator.Up(ctx); err != nil {
		t.Fatalf("migrator.Up failed: %v", err)
	}
	ver, dirty, err := migrator.Version(ctx)
	if err != nil || dirty || ver != 1 {
		t.Fatalf("unexpected version state: ver=%d dirty=%v err=%v", ver, dirty, err)
	}
	if err := migrator.Down(ctx, 1); err != nil {
		t.Fatalf("migrator.Down failed: %v", err)
	}
}
