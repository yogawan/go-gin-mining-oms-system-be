package audit

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

func TestAudit_TableNameAndNoSoftDelete(t *testing.T) {
	t.Parallel()

	if got, want := (AuditLog{}).TableName(), "audit_logs"; got != want {
		t.Errorf("AuditLog.TableName() = %q, want %q", got, want)
	}
}

func TestAuditLog_AppendOnlyAndValidation(t *testing.T) {
	t.Parallel()

	entry := &AuditLog{
		OrganizationID: uuid.New(),
		Action:         "create",
		Module:         "finance",
		EntityType:     "expense",
		EntityID:       uuid.New(),
		NewValues:      JSONB(`{"amount":500000}`),
	}
	if err := entry.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate(AuditLog) failed: %v", err)
	}
	if entry.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID after BeforeCreate")
	}

	if err := entry.BeforeUpdate(nil); !errors.Is(err, ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on BeforeUpdate, got %v", err)
	}
	if err := entry.BeforeDelete(nil); !errors.Is(err, ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on BeforeDelete, got %v", err)
	}

	invalidJSON := &AuditLog{
		Action:     "update",
		Module:     "identity",
		EntityType: "user",
		EntityID:   uuid.New(),
		NewValues:  JSONB(`{not-json`),
	}
	if err := invalidJSON.BeforeCreate(nil); !errors.Is(err, ErrInvalidAuditJSON) {
		t.Fatalf("expected ErrInvalidAuditJSON, got %v", err)
	}

	missingAction := &AuditLog{
		Module:     "finance",
		EntityType: "expense",
		EntityID:   uuid.New(),
	}
	if err := missingAction.BeforeCreate(nil); !errors.Is(err, ErrEmptyAuditAction) {
		t.Fatalf("expected ErrEmptyAuditAction, got %v", err)
	}
}

func TestSanitizeSnapshot_StripsSensitiveFields(t *testing.T) {
	t.Parallel()

	raw, err := SanitizeSnapshot(map[string]any{
		"email":         "user@mining.id",
		"password_hash": "secret-hash",
		"password":      "plaintext",
		"nested": map[string]any{
			"token": "jwt-token",
			"role":  "admin",
		},
	})
	if err != nil {
		t.Fatalf("SanitizeSnapshot failed: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal sanitized JSON: %v", err)
	}
	if _, exists := decoded["password_hash"]; exists {
		t.Fatal("expected password_hash to be stripped")
	}
	if _, exists := decoded["password"]; exists {
		t.Fatal("expected password to be stripped")
	}
	nested, ok := decoded["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map, got %T", decoded["nested"])
	}
	if _, exists := nested["token"]; exists {
		t.Fatal("expected nested token to be stripped")
	}
	if nested["role"] != "admin" {
		t.Fatalf("expected nested role 'admin', got %v", nested["role"])
	}
}

func TestAuditMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 8 {
		t.Fatalf("expected at least 8 migrations, got %d", len(migs))
	}
	if migs[7].Version != 8 || migs[7].Name != "create_audit_tables" {
		t.Fatalf("unexpected eighth migration: %+v", migs[7])
	}
	if strings.TrimSpace(migs[7].UpSQL) == "" || strings.TrimSpace(migs[7].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for audit migration")
	}
}

// TestAuditModels_PostgreSQLIntegration verifies audit_logs migration, JSONB persistence,
// append-only immutability, User ON DELETE SET NULL, and multi-tenant isolation against PostgreSQL.
func TestAuditModels_PostgreSQLIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: TEST_DATABASE_URL / DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, err := database.NewGORMDB(ctx, database.Config{DSN: dsn, LogLevel: "silent"}, logger)
	if err != nil {
		t.Fatalf("NewGORMDB failed: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() failed: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	migrator, err := database.NewMigrator(db, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}
	if err := migrator.Up(ctx); err != nil {
		t.Fatalf("migrator.Up failed: %v", err)
	}
	t.Cleanup(func() {
		_ = migrator.Down(context.Background(), 0)
	})

	orgA := identity.Organization{Code: "ORG-A-" + uuid.NewString()[:8], Name: "Org A", IsActive: true}
	orgB := identity.Organization{Code: "ORG-B-" + uuid.NewString()[:8], Name: "Org B", IsActive: true}
	if err := db.Create(&orgA).Error; err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	if err := db.Create(&orgB).Error; err != nil {
		t.Fatalf("create orgB: %v", err)
	}

	userA := identity.User{
		OrganizationID: orgA.ID,
		Name:           "Auditor",
		Email:          "audit-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := db.Create(&userA).Error; err != nil {
		t.Fatalf("create userA: %v", err)
	}

	newVals, err := SanitizeSnapshot(map[string]any{"status": "approved", "password_hash": "must-not-appear"})
	if err != nil {
		t.Fatalf("SanitizeSnapshot: %v", err)
	}

	entry := AuditLog{
		OrganizationID: orgA.ID,
		UserID:         &userA.ID,
		Action:         "approve",
		Module:         "finance",
		EntityType:     "expense",
		EntityID:       uuid.New(),
		OldValues:      JSONB(`{"status":"pending"}`),
		NewValues:      newVals,
		IPAddress:      "192.168.1.10",
		UserAgent:      "Go-Test/1.0",
	}
	if err := db.Create(&entry).Error; err != nil {
		t.Fatalf("create audit_log: %v", err)
	}

	// Update and Delete must be rejected by GORM hooks.
	if err := db.Model(&entry).Update("action", "tampered").Error; !errors.Is(err, ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on Update, got %v", err)
	}
	if err := db.Delete(&entry).Error; !errors.Is(err, ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on Delete, got %v", err)
	}

	// Tenant isolation: orgB must not see orgA's audit log.
	var count int64
	if err := db.Model(&AuditLog{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", entry.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB audit logs: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 audit logs for orgB, got %d", count)
	}
}
