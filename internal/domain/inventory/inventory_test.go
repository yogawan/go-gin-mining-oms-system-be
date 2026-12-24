package inventory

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
	"go-gin-mining-oms-system-be/internal/platform/database"
)

func TestInventory_TableNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Warehouse", (Warehouse{}).TableName(), "warehouses"},
		{"Product", (Product{}).TableName(), "products"},
		{"StockBalance", (StockBalance{}).TableName(), "stock_balances"},
		{"StockMovement", (StockMovement{}).TableName(), "stock_movements"},
	}

	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s.TableName() = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestInventory_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	models := []interface {
		BeforeCreate(*gorm.DB) error
	}{
		&Warehouse{},
		&Product{},
		&StockBalance{},
		&StockMovement{},
	}

	for _, m := range models {
		if err := m.BeforeCreate(nil); err != nil {
			t.Fatalf("BeforeCreate(%T) failed: %v", m, err)
		}
	}
}

func TestStockBalance_DecimalPrecisionAndIntegrity(t *testing.T) {
	t.Parallel()

	qty := decimal.RequireFromString("1250.7500")
	reserved := decimal.RequireFromString("250.2500")
	bal := &StockBalance{
		Quantity:         qty,
		ReservedQuantity: reserved,
	}

	if err := bal.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid StockBalance, got %v", err)
	}
	wantAvail := decimal.RequireFromString("1000.5000")
	if !bal.AvailableQuantity().Equal(wantAvail) {
		t.Fatalf("AvailableQuantity() = %s, want %s", bal.AvailableQuantity().String(), wantAvail.String())
	}

	// Exact decimal arithmetic avoids binary floating-point drift (0.1 + 0.2 == 0.3).
	a := decimal.RequireFromString("0.1000")
	b := decimal.RequireFromString("0.2000")
	if !a.Add(b).Equal(decimal.RequireFromString("0.3000")) {
		t.Fatalf("expected exact decimal addition 0.3000, got %s", a.Add(b).String())
	}

	negQty := &StockBalance{
		Quantity:         decimal.RequireFromString("-0.0001"),
		ReservedQuantity: decimal.Zero,
	}
	if err := negQty.BeforeSave(nil); !errors.Is(err, ErrNegativeStockQuantity) {
		t.Fatalf("expected ErrNegativeStockQuantity, got %v", err)
	}

	negReserved := &StockBalance{
		Quantity:         decimal.RequireFromString("10"),
		ReservedQuantity: decimal.RequireFromString("-1"),
	}
	if err := negReserved.BeforeSave(nil); !errors.Is(err, ErrNegativeReservedQuantity) {
		t.Fatalf("expected ErrNegativeReservedQuantity, got %v", err)
	}

	exceeds := &StockBalance{
		Quantity:         decimal.RequireFromString("10.0000"),
		ReservedQuantity: decimal.RequireFromString("10.0001"),
	}
	if err := exceeds.BeforeSave(nil); !errors.Is(err, ErrReservedExceedsQuantity) {
		t.Fatalf("expected ErrReservedExceedsQuantity, got %v", err)
	}
}

func TestStockMovement_ValidationAndDeleteProtection(t *testing.T) {
	t.Parallel()

	validIn := &StockMovement{
		MovementType: MovementTypeIn,
		Quantity:     decimal.RequireFromString("150.1250"),
	}
	if err := validIn.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid StockMovement, got %v", err)
	}

	validNegAdj := &StockMovement{
		MovementType: MovementTypeAdjustment,
		Quantity:     decimal.RequireFromString("-5.5000"),
	}
	if err := validNegAdj.BeforeSave(nil); err != nil {
		t.Fatalf("expected negative adjustment to be valid, got %v", err)
	}

	invalidType := &StockMovement{
		MovementType: MovementType("unknown"),
		Quantity:     decimal.RequireFromString("10"),
	}
	if err := invalidType.BeforeSave(nil); !errors.Is(err, ErrInvalidMovementType) {
		t.Fatalf("expected ErrInvalidMovementType, got %v", err)
	}

	zeroQty := &StockMovement{
		MovementType: MovementTypeOut,
		Quantity:     decimal.Zero,
	}
	if err := zeroQty.BeforeSave(nil); !errors.Is(err, ErrInvalidMovementQuantity) {
		t.Fatalf("expected ErrInvalidMovementQuantity for zero quantity, got %v", err)
	}

	negOut := &StockMovement{
		MovementType: MovementTypeOut,
		Quantity:     decimal.RequireFromString("-1"),
	}
	if err := negOut.BeforeSave(nil); !errors.Is(err, ErrInvalidMovementQuantity) {
		t.Fatalf("expected ErrInvalidMovementQuantity for negative out, got %v", err)
	}

	if err := validIn.BeforeDelete(nil); !errors.Is(err, ErrStockMovementProtected) {
		t.Fatalf("expected ErrStockMovementProtected, got %v", err)
	}
}

func TestInventoryMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 2 {
		t.Fatalf("expected at least 2 migrations, got %d", len(migs))
	}
	if migs[1].Version != 2 || migs[1].Name != "create_inventory_tables" {
		t.Fatalf("unexpected second migration: %+v", migs[1])
	}
	if strings.TrimSpace(migs[1].UpSQL) == "" || strings.TrimSpace(migs[1].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for inventory migration")
	}
}

// TestInventoryModels_PostgreSQLIntegration verifies inventory migrations, decimal precision,
// stock integrity constraints, delete protection, and multi-tenant isolation against PostgreSQL.
func TestInventoryModels_PostgreSQLIntegration(t *testing.T) {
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
	defer func() { _ = database.Close(db) }()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	migrator, err := database.NewMigrator(db, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	if err := migrator.Up(ctx); err != nil {
		t.Fatalf("migrator.Up failed: %v", err)
	}
	defer func() { _ = migrator.Down(context.Background(), 0) }()

	tx := db.WithContext(ctx)

	orgA := &identity.Organization{Code: "INV-ORG-A", Name: "PT Pasir Jaya", IsActive: true}
	orgB := &identity.Organization{Code: "INV-ORG-B", Name: "PT Tambang Maju", IsActive: true}
	if err := tx.Create(orgA).Error; err != nil {
		t.Fatalf("create orgA failed: %v", err)
	}
	if err := tx.Create(orgB).Error; err != nil {
		t.Fatalf("create orgB failed: %v", err)
	}

	branchA := &identity.Branch{OrganizationID: orgA.ID, Code: "BR-01", Name: "Quarry A", IsActive: true}
	branchB := &identity.Branch{OrganizationID: orgB.ID, Code: "BR-01", Name: "Quarry B", IsActive: true}
	if err := tx.Create(branchA).Error; err != nil {
		t.Fatalf("create branchA failed: %v", err)
	}
	if err := tx.Create(branchB).Error; err != nil {
		t.Fatalf("create branchB failed: %v", err)
	}

	userA := &identity.User{
		OrganizationID: orgA.ID,
		BranchID:       &branchA.ID,
		Name:           "Operator A",
		Email:          "op-a@example.com",
		PasswordHash:   "hash",
		IsActive:       true,
	}
	if err := tx.Create(userA).Error; err != nil {
		t.Fatalf("create userA failed: %v", err)
	}

	// Cross-organization branch assignment on Warehouse must fail.
	if err := tx.Create(&Warehouse{
		OrganizationID: orgA.ID,
		BranchID:       branchB.ID,
		Code:           "WH-CROSS",
		Name:           "Cross Warehouse",
		IsActive:       true,
	}).Error; err == nil {
		t.Fatal("expected cross-organization warehouse branch to fail")
	}

	whA := &Warehouse{OrganizationID: orgA.ID, BranchID: branchA.ID, Code: "WH-01", Name: "Stockpile Utama", Location: "Blok A", IsActive: true}
	whB := &Warehouse{OrganizationID: orgB.ID, BranchID: branchB.ID, Code: "WH-01", Name: "Stockpile B", Location: "Blok B", IsActive: true}
	if err := tx.Create(whA).Error; err != nil {
		t.Fatalf("create whA failed: %v", err)
	}
	if err := tx.Create(whB).Error; err != nil {
		t.Fatalf("create whB with same code in different org failed: %v", err)
	}

	prodA := &Product{OrganizationID: orgA.ID, Code: "SND-01", Name: "Pasir Silika", Category: "Sand", Unit: "ton", IsActive: true}
	prodB := &Product{OrganizationID: orgB.ID, Code: "SND-01", Name: "Pasir Beton", Category: "Sand", Unit: "m3", IsActive: true}
	if err := tx.Create(prodA).Error; err != nil {
		t.Fatalf("create prodA failed: %v", err)
	}
	if err := tx.Create(prodB).Error; err != nil {
		t.Fatalf("create prodB failed: %v", err)
	}

	// Cross-organization StockBalance must fail.
	if err := tx.Create(&StockBalance{
		OrganizationID:   orgA.ID,
		WarehouseID:      whA.ID,
		ProductID:        prodB.ID,
		Quantity:         decimal.RequireFromString("100.0000"),
		ReservedQuantity: decimal.Zero,
	}).Error; err == nil {
		t.Fatal("expected cross-organization StockBalance to fail")
	}

	balA := &StockBalance{
		OrganizationID:   orgA.ID,
		WarehouseID:      whA.ID,
		ProductID:        prodA.ID,
		Quantity:         decimal.RequireFromString("12345.6789"),
		ReservedQuantity: decimal.RequireFromString("2345.1234"),
	}
	if err := tx.Create(balA).Error; err != nil {
		t.Fatalf("create balA failed: %v", err)
	}

	var loadedBal StockBalance
	if err := tx.First(&loadedBal, "id = ?", balA.ID).Error; err != nil {
		t.Fatalf("load balA failed: %v", err)
	}
	if !loadedBal.Quantity.Equal(decimal.RequireFromString("12345.6789")) {
		t.Fatalf("expected decimal quantity 12345.6789, got %s", loadedBal.Quantity.String())
	}
	if !loadedBal.AvailableQuantity().Equal(decimal.RequireFromString("10000.5555")) {
		t.Fatalf("expected available quantity 10000.5555, got %s", loadedBal.AvailableQuantity().String())
	}

	// Duplicate StockBalance for same (warehouse_id, product_id) must fail.
	if err := tx.Create(&StockBalance{
		OrganizationID:   orgA.ID,
		WarehouseID:      whA.ID,
		ProductID:        prodA.ID,
		Quantity:         decimal.RequireFromString("1.0000"),
		ReservedQuantity: decimal.Zero,
	}).Error; err == nil {
		t.Fatal("expected duplicate StockBalance for same warehouse and product to fail")
	}

	refID := uuid.New()
	movA := &StockMovement{
		OrganizationID: orgA.ID,
		WarehouseID:    whA.ID,
		ProductID:      prodA.ID,
		MovementType:   MovementTypeIn,
		Quantity:       decimal.RequireFromString("12345.6789"),
		ReferenceType:  "production",
		ReferenceID:    &refID,
		Notes:          "Initial stockpile intake",
		CreatedBy:      userA.ID,
	}
	if err := tx.Create(movA).Error; err != nil {
		t.Fatalf("create movA failed: %v", err)
	}

	// StockMovement cannot be deleted.
	if err := tx.Delete(movA).Error; !errors.Is(err, ErrStockMovementProtected) {
		t.Fatalf("expected ErrStockMovementProtected on delete, got %v", err)
	}

	// TenantScope isolation check.
	var orgAWarehouses []Warehouse
	if err := tx.Scopes(database.TenantScope(orgA.ID)).Find(&orgAWarehouses).Error; err != nil {
		t.Fatalf("TenantScope query failed: %v", err)
	}
	if len(orgAWarehouses) != 1 || orgAWarehouses[0].ID != whA.ID {
		t.Fatalf("expected only whA in orgA scope, got %+v", orgAWarehouses)
	}
}
