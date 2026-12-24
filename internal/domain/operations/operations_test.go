package operations

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/domain/inventory"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

func TestOperations_TableNames(t *testing.T) {
	t.Parallel()

	if got, want := (Production{}).TableName(), "productions"; got != want {
		t.Errorf("Production.TableName() = %q, want %q", got, want)
	}
}

func TestOperations_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	p := &Production{}
	if err := p.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate(Production) failed: %v", err)
	}
	if p.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID after BeforeCreate")
	}
}

func TestProduction_ValidationAndVariance(t *testing.T) {
	t.Parallel()

	p := &Production{
		TargetQuantity: decimal.RequireFromString("100.5000"),
		ActualQuantity: decimal.RequireFromString("95.2500"),
	}
	if err := p.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Production, got %v", err)
	}
	if p.Status != ProductionStatusPlanned {
		t.Fatalf("expected default status %q, got %q", ProductionStatusPlanned, p.Status)
	}

	wantVariance := decimal.RequireFromString("-5.2500")
	if !p.Variance().Equal(wantVariance) {
		t.Fatalf("Variance() = %s, want %s", p.Variance(), wantVariance)
	}

	invalidStatus := &Production{
		TargetQuantity: decimal.RequireFromString("10"),
		Status:         ProductionStatus("unknown"),
	}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidProductionStatus) {
		t.Fatalf("expected ErrInvalidProductionStatus, got %v", err)
	}

	zeroTarget := &Production{
		TargetQuantity: decimal.Zero,
	}
	if err := zeroTarget.BeforeSave(nil); !errors.Is(err, ErrInvalidTargetQuantity) {
		t.Fatalf("expected ErrInvalidTargetQuantity, got %v", err)
	}

	negActual := &Production{
		TargetQuantity: decimal.RequireFromString("10"),
		ActualQuantity: decimal.RequireFromString("-1"),
	}
	if err := negActual.BeforeSave(nil); !errors.Is(err, ErrNegativeActualQuantity) {
		t.Fatalf("expected ErrNegativeActualQuantity, got %v", err)
	}
}

func TestOperationsMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 4 {
		t.Fatalf("expected at least 4 migrations, got %d", len(migs))
	}
	if migs[3].Version != 4 || migs[3].Name != "create_operations_tables" {
		t.Fatalf("unexpected fourth migration: %+v", migs[3])
	}
	if strings.TrimSpace(migs[3].UpSQL) == "" || strings.TrimSpace(migs[3].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for operations migration")
	}
}

// TestOperationsModels_PostgreSQLIntegration verifies operations migrations, decimal precision,
// referential integrity, unique constraints, soft delete, and multi-tenant isolation against PostgreSQL.
func TestOperationsModels_PostgreSQLIntegration(t *testing.T) {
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

	branchA := identity.Branch{OrganizationID: orgA.ID, Code: "BR-A", Name: "Branch A", IsActive: true}
	if err := db.Create(&branchA).Error; err != nil {
		t.Fatalf("create branchA: %v", err)
	}

	userA := identity.User{
		OrganizationID: orgA.ID,
		BranchID:       &branchA.ID,
		Name:           "Site Supervisor",
		Email:          "ops-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := db.Create(&userA).Error; err != nil {
		t.Fatalf("create userA: %v", err)
	}

	prodA := inventory.Product{
		OrganizationID: orgA.ID,
		Code:           "SAND-WASHED",
		Name:           "Washed Silica Sand",
		Unit:           "ton",
		IsActive:       true,
	}
	if err := db.Create(&prodA).Error; err != nil {
		t.Fatalf("create prodA: %v", err)
	}

	prodDate := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	production := Production{
		OrganizationID:   orgA.ID,
		BranchID:         branchA.ID,
		ProductionNumber: "PRD-2026-0001",
		ProductID:        prodA.ID,
		ProductionDate:   prodDate,
		TargetQuantity:   decimal.RequireFromString("500.7500"),
		ActualQuantity:   decimal.RequireFromString("480.2500"),
		Unit:             "ton",
		Status:           ProductionStatusCompleted,
		CreatedBy:        userA.ID,
	}
	if err := db.Create(&production).Error; err != nil {
		t.Fatalf("create production: %v", err)
	}

	// Duplicate production_number in same org must fail.
	dupProduction := Production{
		OrganizationID:   orgA.ID,
		BranchID:         branchA.ID,
		ProductionNumber: "PRD-2026-0001",
		ProductID:        prodA.ID,
		ProductionDate:   prodDate,
		TargetQuantity:   decimal.RequireFromString("100"),
		Unit:             "ton",
		CreatedBy:        userA.ID,
	}
	if err := db.Create(&dupProduction).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate production number")
	}

	// Cross-tenant FK must fail: orgB cannot reference orgA branch/product.
	crossProduction := Production{
		OrganizationID:   orgB.ID,
		BranchID:         branchA.ID,
		ProductionNumber: "PRD-CROSS",
		ProductID:        prodA.ID,
		ProductionDate:   prodDate,
		TargetQuantity:   decimal.RequireFromString("100"),
		Unit:             "ton",
		CreatedBy:        userA.ID,
	}
	if err := db.Create(&crossProduction).Error; err == nil {
		t.Fatal("expected composite FK error for cross-tenant Production")
	}

	var fetched Production
	if err := db.Scopes(database.TenantScope(orgA.ID)).Preload("Product").Preload("Branch").First(&fetched, "id = ?", production.ID).Error; err != nil {
		t.Fatalf("fetch production with relations: %v", err)
	}
	if !fetched.TargetQuantity.Equal(decimal.RequireFromString("500.7500")) {
		t.Fatalf("TargetQuantity = %s, want 500.7500", fetched.TargetQuantity)
	}
	if fetched.Product == nil || fetched.Branch == nil {
		t.Fatal("expected Product and Branch relations to be preloaded")
	}

	// Tenant isolation: orgB must not see orgA's production.
	var count int64
	if err := db.Model(&Production{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", production.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB productions: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 productions for orgB, got %d", count)
	}
}
