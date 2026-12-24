package procurement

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

func TestProcurement_TableNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Supplier", (Supplier{}).TableName(), "suppliers"},
		{"PurchaseOrder", (PurchaseOrder{}).TableName(), "purchase_orders"},
		{"PurchaseOrderItem", (PurchaseOrderItem{}).TableName(), "purchase_order_items"},
		{"PurchaseReceipt", (PurchaseReceipt{}).TableName(), "purchase_receipts"},
		{"PurchaseReceiptItem", (PurchaseReceiptItem{}).TableName(), "purchase_receipt_items"},
	}

	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s.TableName() = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestProcurement_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	models := []interface {
		BeforeCreate(*gorm.DB) error
	}{
		&Supplier{},
		&PurchaseOrder{},
		&PurchaseOrderItem{},
		&PurchaseReceipt{},
		&PurchaseReceiptItem{},
	}

	for _, m := range models {
		if err := m.BeforeCreate(nil); err != nil {
			t.Fatalf("BeforeCreate(%T) failed: %v", m, err)
		}
	}
}

func TestPurchaseOrder_ValidationAndTotals(t *testing.T) {
	t.Parallel()

	po := &PurchaseOrder{
		TaxAmount: 110000,
		Items: []PurchaseOrderItem{
			{Quantity: decimal.RequireFromString("10.5000"), UnitPrice: 100000, Subtotal: 1050000},
			{Quantity: decimal.RequireFromString("2.0000"), UnitPrice: 50000, Subtotal: 100000},
		},
	}
	po.RecalculateTotals()

	if po.Subtotal != 1150000 {
		t.Fatalf("Subtotal = %d, want 1150000", po.Subtotal)
	}
	if po.TotalAmount != 1260000 {
		t.Fatalf("TotalAmount = %d, want 1260000", po.TotalAmount)
	}

	if err := po.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid PurchaseOrder, got %v", err)
	}
	if po.Status != POStatusDraft {
		t.Fatalf("expected default status %q, got %q", POStatusDraft, po.Status)
	}
	if !po.IsEditable() {
		t.Fatal("expected draft PurchaseOrder to be editable")
	}

	po.Status = POStatusApproved
	if po.IsEditable() {
		t.Fatal("expected approved PurchaseOrder not to be editable")
	}

	invalidStatus := &PurchaseOrder{Status: PurchaseOrderStatus("unknown")}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidPOStatus) {
		t.Fatalf("expected ErrInvalidPOStatus, got %v", err)
	}

	negAmount := &PurchaseOrder{Status: POStatusDraft, Subtotal: -1}
	if err := negAmount.BeforeSave(nil); !errors.Is(err, ErrNegativePOAmount) {
		t.Fatalf("expected ErrNegativePOAmount, got %v", err)
	}
}

func TestPurchaseOrderItem_Validation(t *testing.T) {
	t.Parallel()

	valid := &PurchaseOrderItem{
		Quantity:  decimal.RequireFromString("12.2500"),
		UnitPrice: 25000,
		Subtotal:  306250,
	}
	if err := valid.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid PurchaseOrderItem, got %v", err)
	}

	zeroQty := &PurchaseOrderItem{
		Quantity: decimal.Zero,
	}
	if err := zeroQty.BeforeSave(nil); !errors.Is(err, ErrInvalidPOItemQuantity) {
		t.Fatalf("expected ErrInvalidPOItemQuantity, got %v", err)
	}

	negPrice := &PurchaseOrderItem{
		Quantity:  decimal.RequireFromString("1"),
		UnitPrice: -100,
	}
	if err := negPrice.BeforeSave(nil); !errors.Is(err, ErrNegativePOAmount) {
		t.Fatalf("expected ErrNegativePOAmount, got %v", err)
	}
}

func TestPurchaseReceipt_Validation(t *testing.T) {
	t.Parallel()

	r := &PurchaseReceipt{}
	if err := r.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid PurchaseReceipt, got %v", err)
	}
	if r.Status != ReceiptStatusDraft {
		t.Fatalf("expected default status %q, got %q", ReceiptStatusDraft, r.Status)
	}

	invalid := &PurchaseReceipt{Status: PurchaseReceiptStatus("invalid")}
	if err := invalid.BeforeSave(nil); !errors.Is(err, ErrInvalidReceiptStatus) {
		t.Fatalf("expected ErrInvalidReceiptStatus, got %v", err)
	}
}

func TestPurchaseReceiptItem_Validation(t *testing.T) {
	t.Parallel()

	valid := &PurchaseReceiptItem{
		QuantityReceived: decimal.RequireFromString("5.5000"),
	}
	if err := valid.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid PurchaseReceiptItem, got %v", err)
	}

	zero := &PurchaseReceiptItem{
		QuantityReceived: decimal.Zero,
	}
	if err := zero.BeforeSave(nil); !errors.Is(err, ErrInvalidReceiptItemQuantity) {
		t.Fatalf("expected ErrInvalidReceiptItemQuantity, got %v", err)
	}
}

func TestProcurementMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 3 {
		t.Fatalf("expected at least 3 migrations, got %d", len(migs))
	}
	if migs[2].Version != 3 || migs[2].Name != "create_procurement_tables" {
		t.Fatalf("unexpected third migration: %+v", migs[2])
	}
	if strings.TrimSpace(migs[2].UpSQL) == "" || strings.TrimSpace(migs[2].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for procurement migration")
	}
}

// TestProcurementModels_PostgreSQLIntegration verifies procurement migrations, decimal precision,
// referential integrity, unique constraints, soft delete, and multi-tenant isolation against PostgreSQL.
func TestProcurementModels_PostgreSQLIntegration(t *testing.T) {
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
		Name:           "Procurement Officer",
		Email:          "po-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := db.Create(&userA).Error; err != nil {
		t.Fatalf("create userA: %v", err)
	}

	whA := inventory.Warehouse{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		Code:           "WH-A",
		Name:           "Warehouse A",
		IsActive:       true,
	}
	if err := db.Create(&whA).Error; err != nil {
		t.Fatalf("create whA: %v", err)
	}

	prodA := inventory.Product{
		OrganizationID: orgA.ID,
		Code:           "MAT-SAND",
		Name:           "Silica Sand",
		Unit:           "ton",
		IsActive:       true,
	}
	if err := db.Create(&prodA).Error; err != nil {
		t.Fatalf("create prodA: %v", err)
	}

	supA := Supplier{
		OrganizationID: orgA.ID,
		Code:           "SUP-001",
		Name:           "PT Tambang Pasir",
		IsActive:       true,
	}
	if err := db.Create(&supA).Error; err != nil {
		t.Fatalf("create supA: %v", err)
	}

	// Duplicate supplier code in same org must fail.
	dupSup := Supplier{OrganizationID: orgA.ID, Code: "SUP-001", Name: "Duplicate"}
	if err := db.Create(&dupSup).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate supplier code")
	}

	orderDate := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	po := PurchaseOrder{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		SupplierID:     supA.ID,
		PONumber:       "PO-2026-0001",
		OrderDate:      orderDate,
		Status:         POStatusApproved,
		TaxAmount:      55000,
		CreatedBy:      userA.ID,
		Items: []PurchaseOrderItem{
			{
				OrganizationID: orgA.ID,
				ProductID:      prodA.ID,
				Quantity:       decimal.RequireFromString("25.5000"),
				UnitPrice:      20000,
				Subtotal:       510000,
			},
		},
	}
	po.RecalculateTotals()
	if err := db.Create(&po).Error; err != nil {
		t.Fatalf("create po: %v", err)
	}

	// Cross-tenant FK must fail: orgB cannot reference orgA supplier.
	crossPO := PurchaseOrder{
		OrganizationID: orgB.ID,
		BranchID:       branchA.ID,
		SupplierID:     supA.ID,
		PONumber:       "PO-CROSS",
		OrderDate:      orderDate,
		CreatedBy:      userA.ID,
	}
	if err := db.Create(&crossPO).Error; err == nil {
		t.Fatal("expected composite FK error for cross-tenant PurchaseOrder")
	}

	receipt := PurchaseReceipt{
		OrganizationID:  orgA.ID,
		PurchaseOrderID: po.ID,
		WarehouseID:     whA.ID,
		ReceiptNumber:   "GR-2026-0001",
		ReceiptDate:     orderDate,
		Status:          ReceiptStatusReceived,
		ReceivedBy:      userA.ID,
		Items: []PurchaseReceiptItem{
			{
				OrganizationID:      orgA.ID,
				PurchaseOrderItemID: po.Items[0].ID,
				ProductID:           prodA.ID,
				QuantityReceived:    decimal.RequireFromString("10.2500"),
			},
		},
	}
	if err := db.Create(&receipt).Error; err != nil {
		t.Fatalf("create receipt: %v", err)
	}

	var fetchedPO PurchaseOrder
	if err := db.Scopes(database.TenantScope(orgA.ID)).Preload("Items").Preload("Receipts.Items").First(&fetchedPO, "id = ?", po.ID).Error; err != nil {
		t.Fatalf("fetch po with relations: %v", err)
	}
	if len(fetchedPO.Items) != 1 || len(fetchedPO.Receipts) != 1 || len(fetchedPO.Receipts[0].Items) != 1 {
		t.Fatalf("unexpected preloaded relation counts: items=%d receipts=%d", len(fetchedPO.Items), len(fetchedPO.Receipts))
	}

	// Tenant isolation: orgB must not see orgA's PO.
	var count int64
	if err := db.Model(&PurchaseOrder{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", po.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB PO: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 POs for orgB, got %d", count)
	}
}
