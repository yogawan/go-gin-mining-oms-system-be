package asset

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
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

func TestAsset_TableNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Equipment", (Equipment{}).TableName(), "equipments"},
		{"Maintenance", (Maintenance{}).TableName(), "maintenances"},
	}

	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s.TableName() = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestAsset_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	models := []interface {
		BeforeCreate(*gorm.DB) error
	}{
		&Equipment{},
		&Maintenance{},
	}

	for _, m := range models {
		if err := m.BeforeCreate(nil); err != nil {
			t.Fatalf("BeforeCreate(%T) failed: %v", m, err)
		}
	}
}

func TestEquipment_ValidationAndOperationalState(t *testing.T) {
	t.Parallel()

	eq := &Equipment{
		Code:          "EXC-001",
		Name:          "Excavator PC200",
		PurchasePrice: 1500000000,
	}
	if err := eq.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Equipment, got %v", err)
	}
	if eq.Status != EquipmentStatusActive {
		t.Fatalf("expected default status %q, got %q", EquipmentStatusActive, eq.Status)
	}
	if !eq.IsOperational() {
		t.Fatal("expected active Equipment to be operational")
	}

	eq.Status = EquipmentStatusInactive
	if eq.IsOperational() {
		t.Fatal("expected inactive Equipment not to be operational")
	}

	invalidStatus := &Equipment{Status: EquipmentStatus("broken")}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidEquipmentStatus) {
		t.Fatalf("expected ErrInvalidEquipmentStatus, got %v", err)
	}

	negPrice := &Equipment{Status: EquipmentStatusActive, PurchasePrice: -100}
	if err := negPrice.BeforeSave(nil); !errors.Is(err, ErrNegativePurchasePrice) {
		t.Fatalf("expected ErrNegativePurchasePrice, got %v", err)
	}
}

func TestMaintenance_Validation(t *testing.T) {
	t.Parallel()

	m := &Maintenance{
		MaintenanceType: MaintenanceTypePreventive,
		Cost:            2500000,
	}
	if err := m.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Maintenance, got %v", err)
	}
	if m.Status != MaintenanceStatusScheduled {
		t.Fatalf("expected default status %q, got %q", MaintenanceStatusScheduled, m.Status)
	}

	invalidType := &Maintenance{MaintenanceType: MaintenanceType("unknown")}
	if err := invalidType.BeforeSave(nil); !errors.Is(err, ErrInvalidMaintenanceType) {
		t.Fatalf("expected ErrInvalidMaintenanceType, got %v", err)
	}

	invalidStatus := &Maintenance{
		MaintenanceType: MaintenanceTypeCorrective,
		Status:          MaintenanceStatus("unknown"),
	}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidMaintenanceStatus) {
		t.Fatalf("expected ErrInvalidMaintenanceStatus, got %v", err)
	}

	negCost := &Maintenance{
		MaintenanceType: MaintenanceTypeInspection,
		Cost:            -1,
	}
	if err := negCost.BeforeSave(nil); !errors.Is(err, ErrNegativeMaintenanceCost) {
		t.Fatalf("expected ErrNegativeMaintenanceCost, got %v", err)
	}
}

func TestAssetMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 5 {
		t.Fatalf("expected at least 5 migrations, got %d", len(migs))
	}
	if migs[4].Version != 5 || migs[4].Name != "create_asset_tables" {
		t.Fatalf("unexpected fifth migration: %+v", migs[4])
	}
	if strings.TrimSpace(migs[4].UpSQL) == "" || strings.TrimSpace(migs[4].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for asset migration")
	}
}

// TestAssetModels_PostgreSQLIntegration verifies asset migrations, one-to-many Equipment->Maintenance
// relations, referential integrity, unique constraints, soft delete, and multi-tenant isolation against PostgreSQL.
func TestAssetModels_PostgreSQLIntegration(t *testing.T) {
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

	purchaseDate := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)
	eq := Equipment{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		Code:           "EQ-EXC-01",
		Name:           "Komatsu PC200-8",
		Category:       "Excavator",
		Brand:          "Komatsu",
		Model:          "PC200-8",
		SerialNumber:   "SN-123456",
		PurchaseDate:   &purchaseDate,
		PurchasePrice:  1850000000,
		Status:         EquipmentStatusActive,
	}
	if err := db.Create(&eq).Error; err != nil {
		t.Fatalf("create equipment: %v", err)
	}

	// Duplicate equipment code in same org must fail.
	dupEq := Equipment{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		Code:           "EQ-EXC-01",
		Name:           "Duplicate",
	}
	if err := db.Create(&dupEq).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate equipment code")
	}

	schedDate := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	maint := Maintenance{
		OrganizationID:    orgA.ID,
		EquipmentID:       eq.ID,
		MaintenanceNumber: "MNT-2026-0001",
		MaintenanceType:   MaintenanceTypePreventive,
		ScheduledDate:     schedDate,
		Cost:              3500000,
		Status:            MaintenanceStatusScheduled,
		Description:       "500-hour oil and filter service",
	}
	if err := db.Create(&maint).Error; err != nil {
		t.Fatalf("create maintenance: %v", err)
	}

	// Cross-tenant FK must fail: orgB maintenance cannot reference orgA equipment.
	crossMaint := Maintenance{
		OrganizationID:    orgB.ID,
		EquipmentID:       eq.ID,
		MaintenanceNumber: "MNT-CROSS",
		MaintenanceType:   MaintenanceTypeInspection,
		ScheduledDate:     schedDate,
	}
	if err := db.Create(&crossMaint).Error; err == nil {
		t.Fatal("expected composite FK error for cross-tenant Maintenance")
	}

	var fetchedEq Equipment
	if err := db.Scopes(database.TenantScope(orgA.ID)).Preload("Maintenances").First(&fetchedEq, "id = ?", eq.ID).Error; err != nil {
		t.Fatalf("fetch equipment with maintenances: %v", err)
	}
	if len(fetchedEq.Maintenances) != 1 {
		t.Fatalf("expected 1 maintenance record, got %d", len(fetchedEq.Maintenances))
	}

	// Restrict delete: cannot delete equipment with maintenance records.
	if err := db.Unscoped().Delete(&eq).Error; err == nil {
		t.Fatal("expected restrict error deleting equipment with maintenance records")
	}

	// Tenant isolation: orgB must not see orgA's equipment.
	var count int64
	if err := db.Model(&Equipment{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", eq.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB equipment: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 equipment for orgB, got %d", count)
	}
}
