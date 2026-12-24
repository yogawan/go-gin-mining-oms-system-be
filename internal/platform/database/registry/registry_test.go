package registry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"go-gin-mining-oms-system-be/internal/domain/asset"
	"go-gin-mining-oms-system-be/internal/domain/audit"
	"go-gin-mining-oms-system-be/internal/domain/finance"
	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/domain/inventory"
	"go-gin-mining-oms-system-be/internal/domain/operations"
	"go-gin-mining-oms-system-be/internal/domain/procurement"
	"go-gin-mining-oms-system-be/internal/domain/workflow"
	"go-gin-mining-oms-system-be/internal/platform/database"
	"go-gin-mining-oms-system-be/internal/platform/database/migrations"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRegistry_AllModelsCountAndTableNames(t *testing.T) {
	t.Parallel()

	models := AllModels()
	expected := ExpectedTables()

	if len(models) != len(expected) {
		t.Fatalf("model count mismatch: got %d, want %d", len(models), len(expected))
	}

	seen := make(map[string]struct{}, len(models))
	for i, m := range models {
		tabler, ok := m.(schema.Tabler)
		if !ok {
			t.Fatalf("model at index %d (%T) does not implement schema.Tabler", i, m)
		}
		tableName := tabler.TableName()
		if tableName != expected[i] {
			t.Fatalf("model %T TableName() = %q, want %q", m, tableName, expected[i])
		}
		if _, dup := seen[tableName]; dup {
			t.Fatalf("duplicate table name registered: %q", tableName)
		}
		seen[tableName] = struct{}{}
	}
}

func TestRegistry_EmbeddedMigrationsLoad(t *testing.T) {
	t.Parallel()

	m, err := database.NewMigrator(&gorm.DB{}, migrations.FS, discardLogger())
	if err != nil {
		t.Fatalf("NewMigrator with embedded FS failed: %v", err)
	}
	migs := m.Migrations()
	if len(migs) != 8 {
		t.Fatalf("expected 8 embedded migrations, got %d", len(migs))
	}
	for _, mig := range migs {
		if mig.UpSQL == "" || mig.DownSQL == "" {
			t.Fatalf("migration %d (%s) missing up or down SQL", mig.Version, mig.Name)
		}
	}
}

func openIntegrationDB(t *testing.T) (*gorm.DB, context.Context) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: TEST_DATABASE_URL / DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	db, err := database.NewGORMDB(ctx, database.Config{DSN: dsn, LogLevel: "silent"}, discardLogger())
	if err != nil {
		t.Fatalf("NewGORMDB failed: %v", err)
	}
	t.Cleanup(func() { _ = database.Close(db) })

	return db, ctx
}

func resetAndMigrate(t *testing.T, ctx context.Context, db *gorm.DB) {
	t.Helper()

	if err := RollbackMigrations(ctx, db, 0, discardLogger()); err != nil {
		t.Fatalf("RollbackMigrations failed: %v", err)
	}
	if err := RunMigrations(ctx, db, discardLogger()); err != nil {
		t.Fatalf("RunMigrations failed: %v", err)
	}
	t.Cleanup(func() {
		_ = RollbackMigrations(context.Background(), db, 0, discardLogger())
	})
}

func TestPhase7_MigrationUpDownAndSchemaValidation(t *testing.T) {
	db, ctx := openIntegrationDB(t)
	resetAndMigrate(t, ctx, db)

	migrator, err := database.NewMigrator(db, migrations.FS, discardLogger())
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}
	version, dirty, err := migrator.Version(ctx)
	if err != nil {
		t.Fatalf("Version failed: %v", err)
	}
	if version != 8 || dirty {
		t.Fatalf("unexpected migration state: version=%d dirty=%v", version, dirty)
	}

	// Verify every registered GORM model has a matching table in PostgreSQL.
	for _, model := range AllModels() {
		if !db.Migrator().HasTable(model) {
			t.Fatalf("expected PostgreSQL table for model %T to exist", model)
		}
	}

	// Verify critical PostgreSQL column types per PRD section 5.1.
	type colCheck struct {
		table    string
		column   string
		dataType string
	}
	checks := []colCheck{
		{"organizations", "id", "uuid"},
		{"organizations", "deleted_at", "timestamp with time zone"},
		{"stock_balances", "quantity", "numeric"},
		{"stock_balances", "reserved_quantity", "numeric"},
		{"purchase_orders", "subtotal", "bigint"},
		{"purchase_orders", "order_date", "date"},
		{"expenses", "amount", "bigint"},
		{"revenues", "amount", "bigint"},
		{"audit_logs", "old_values", "jsonb"},
		{"audit_logs", "new_values", "jsonb"},
		{"organizations", "is_active", "boolean"},
	}

	for _, c := range checks {
		var actual string
		err := db.WithContext(ctx).Raw(
			`SELECT data_type FROM information_schema.columns WHERE table_schema = 'public' AND table_name = ? AND column_name = ?`,
			c.table, c.column,
		).Scan(&actual).Error
		if err != nil {
			t.Fatalf("query column %s.%s failed: %v", c.table, c.column, err)
		}
		if actual != c.dataType {
			t.Fatalf("column %s.%s data_type = %q, want %q", c.table, c.column, actual, c.dataType)
		}
	}

	// Verify AuditLog has no deleted_at column (append-only).
	var deletedAtCount int64
	if err := db.WithContext(ctx).Raw(
		`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'audit_logs' AND column_name = 'deleted_at'`,
	).Scan(&deletedAtCount).Error; err != nil {
		t.Fatalf("query audit_logs columns failed: %v", err)
	}
	if deletedAtCount != 0 {
		t.Fatalf("audit_logs must not have deleted_at column, found %d", deletedAtCount)
	}

	// Verify full rollback drops all tables and re-running Up restores them.
	if err := RollbackMigrations(ctx, db, 0, discardLogger()); err != nil {
		t.Fatalf("RollbackMigrations failed: %v", err)
	}
	for _, table := range ExpectedTables() {
		if db.Migrator().HasTable(table) {
			t.Fatalf("expected table %q to be dropped after rollback", table)
		}
	}
	if err := RunMigrations(ctx, db, discardLogger()); err != nil {
		t.Fatalf("re-applying RunMigrations after rollback failed: %v", err)
	}
}

func TestPhase7_ForeignKeysAndConstraints(t *testing.T) {
	db, ctx := openIntegrationDB(t)
	resetAndMigrate(t, ctx, db)
	gdb := db.WithContext(ctx)

	org := identity.Organization{Code: "ORG-FK", Name: "PT Tambang Pasir", IsActive: true}
	if err := gdb.Create(&org).Error; err != nil {
		t.Fatalf("create org failed: %v", err)
	}
	if org.ID == uuid.Nil {
		t.Fatal("expected UUID to be generated for Organization")
	}

	// Update should bump UpdatedAt.
	origUpdatedAt := org.UpdatedAt
	time.Sleep(15 * time.Millisecond)
	if err := gdb.Model(&org).Update("name", "PT Tambang Pasir Nusantara").Error; err != nil {
		t.Fatalf("update org failed: %v", err)
	}
	var reloadedOrg identity.Organization
	if err := gdb.First(&reloadedOrg, "id = ?", org.ID).Error; err != nil {
		t.Fatalf("reload org failed: %v", err)
	}
	if !reloadedOrg.UpdatedAt.After(origUpdatedAt) {
		t.Fatalf("expected UpdatedAt to advance: before=%v after=%v", origUpdatedAt, reloadedOrg.UpdatedAt)
	}

	branch := identity.Branch{OrganizationID: org.ID, Code: "BR-01", Name: "Site Merapi", IsActive: true}
	if err := gdb.Create(&branch).Error; err != nil {
		t.Fatalf("create branch failed: %v", err)
	}

	user := identity.User{
		OrganizationID: org.ID,
		BranchID:       &branch.ID,
		Name:           "Admin",
		Email:          "admin@pasir.co.id",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := gdb.Create(&user).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	wh := inventory.Warehouse{OrganizationID: org.ID, BranchID: branch.ID, Code: "WH-01", Name: "Stockpile A", IsActive: true}
	prod := inventory.Product{OrganizationID: org.ID, Code: "PRD-01", Name: "Pasir Silika", Unit: "ton", IsActive: true}
	if err := gdb.Create(&wh).Error; err != nil {
		t.Fatalf("create warehouse failed: %v", err)
	}
	if err := gdb.Create(&prod).Error; err != nil {
		t.Fatalf("create product failed: %v", err)
	}

	// Decimal precision check.
	qty := decimal.RequireFromString("1234.5678")
	sb := inventory.StockBalance{
		OrganizationID:   org.ID,
		WarehouseID:      wh.ID,
		ProductID:        prod.ID,
		Quantity:         qty,
		ReservedQuantity: decimal.RequireFromString("100.2500"),
	}
	if err := gdb.Create(&sb).Error; err != nil {
		t.Fatalf("create stock_balance failed: %v", err)
	}
	var loadedSB inventory.StockBalance
	if err := gdb.First(&loadedSB, "id = ?", sb.ID).Error; err != nil {
		t.Fatalf("reload stock_balance failed: %v", err)
	}
	if !loadedSB.Quantity.Equal(qty) {
		t.Fatalf("decimal precision mismatch: got %s, want %s", loadedSB.Quantity.String(), qty.String())
	}

	// Unique constraint check on (warehouse_id, product_id).
	dupSB := inventory.StockBalance{
		OrganizationID: org.ID,
		WarehouseID:    wh.ID,
		ProductID:      prod.ID,
		Quantity:       decimal.NewFromInt(10),
	}
	if err := gdb.Create(&dupSB).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate (warehouse_id, product_id)")
	}

	// DB CHECK constraints (using raw SQL to verify PostgreSQL enforces them directly).
	if err := gdb.Exec(
		`INSERT INTO stock_balances (id, organization_id, warehouse_id, product_id, quantity, reserved_quantity)
		 VALUES (?, ?, ?, ?, -5, 0)`,
		uuid.New(), org.ID, wh.ID, prod.ID,
	).Error; err == nil {
		t.Fatal("expected DB check constraint error for negative stock_balances.quantity")
	}

	if err := gdb.Exec(
		`INSERT INTO expenses (id, organization_id, branch_id, expense_number, category, amount, expense_date, status, created_by)
		 VALUES (?, ?, ?, 'EXP-BAD', 'fuel', 0, CURRENT_DATE, 'pending', ?)`,
		uuid.New(), org.ID, branch.ID, user.ID,
	).Error; err == nil {
		t.Fatal("expected DB check constraint error for expenses.amount <= 0")
	}

	// ON DELETE RESTRICT check: hard-deleting organization with existing branch must fail.
	if err := gdb.Unscoped().Delete(&org).Error; err == nil {
		t.Fatal("expected ON DELETE RESTRICT error when hard-deleting organization with branches")
	}

	// ON DELETE SET NULL check: AuditLog.UserID becomes NULL when User is hard-deleted (after removing other FK refs or using a dedicated user).
	auditor := identity.User{
		OrganizationID: org.ID,
		Name:           "Temp Auditor",
		Email:          "auditor@pasir.co.id",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := gdb.Create(&auditor).Error; err != nil {
		t.Fatalf("create auditor failed: %v", err)
	}
	logEntry := audit.AuditLog{
		OrganizationID: org.ID,
		UserID:         &auditor.ID,
		Action:         "create",
		Module:         "identity",
		EntityType:     "user",
		EntityID:       auditor.ID,
		NewValues:      audit.JSONB(`{"email":"auditor@pasir.co.id"}`),
	}
	if err := gdb.Create(&logEntry).Error; err != nil {
		t.Fatalf("create audit log failed: %v", err)
	}
	if err := gdb.Unscoped().Delete(&auditor).Error; err != nil {
		t.Fatalf("hard-delete auditor failed: %v", err)
	}
	var loadedLog audit.AuditLog
	if err := gdb.First(&loadedLog, "id = ?", logEntry.ID).Error; err != nil {
		t.Fatalf("reload audit log failed: %v", err)
	}
	if loadedLog.UserID != nil {
		t.Fatalf("expected audit_logs.user_id to be SET NULL after user deletion, got %v", *loadedLog.UserID)
	}
}

func TestPhase7_SoftDeleteAndAppendOnly(t *testing.T) {
	db, ctx := openIntegrationDB(t)
	resetAndMigrate(t, ctx, db)
	gdb := db.WithContext(ctx)

	org := identity.Organization{Code: "ORG-SD", Name: "PT Pasir SoftDelete", IsActive: true}
	if err := gdb.Create(&org).Error; err != nil {
		t.Fatalf("create org failed: %v", err)
	}

	branch := identity.Branch{OrganizationID: org.ID, Code: "BR-SD", Name: "Site A", IsActive: true}
	if err := gdb.Create(&branch).Error; err != nil {
		t.Fatalf("create branch failed: %v", err)
	}

	// Soft delete branch.
	if err := gdb.Delete(&branch).Error; err != nil {
		t.Fatalf("soft delete branch failed: %v", err)
	}

	var found identity.Branch
	err := gdb.First(&found, "id = ?", branch.ID).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound for soft-deleted branch, got %v", err)
	}

	var unscoped identity.Branch
	if err := gdb.Unscoped().First(&unscoped, "id = ?", branch.ID).Error; err != nil {
		t.Fatalf("expected Unscoped query to find soft-deleted branch: %v", err)
	}
	if !unscoped.DeletedAt.Valid {
		t.Fatal("expected DeletedAt.Valid to be true")
	}

	// Partial unique index allows reusing code after soft delete.
	reused := identity.Branch{OrganizationID: org.ID, Code: "BR-SD", Name: "Site A Reopened", IsActive: true}
	if err := gdb.Create(&reused).Error; err != nil {
		t.Fatalf("expected creating branch with soft-deleted code to succeed, got: %v", err)
	}

	// System role deletion is blocked.
	sysRole := identity.Role{Name: "Super Admin", Code: "super_admin", IsSystem: true}
	if err := gdb.Create(&sysRole).Error; err != nil {
		t.Fatalf("create system role failed: %v", err)
	}
	if err := gdb.Delete(&sysRole).Error; !errors.Is(err, identity.ErrSystemRoleProtected) {
		t.Fatalf("expected ErrSystemRoleProtected, got %v", err)
	}

	// AuditLog is append-only.
	logEntry := audit.AuditLog{
		OrganizationID: org.ID,
		Action:         "create",
		Module:         "identity",
		EntityType:     "organization",
		EntityID:       org.ID,
	}
	if err := gdb.Create(&logEntry).Error; err != nil {
		t.Fatalf("create audit log failed: %v", err)
	}
	if err := gdb.Model(&logEntry).Update("action", "hacked").Error; !errors.Is(err, audit.ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on update, got %v", err)
	}
	if err := gdb.Delete(&logEntry).Error; !errors.Is(err, audit.ErrAuditLogImmutable) {
		t.Fatalf("expected ErrAuditLogImmutable on delete, got %v", err)
	}
}

func TestPhase7_TenantIsolation(t *testing.T) {
	db, ctx := openIntegrationDB(t)
	resetAndMigrate(t, ctx, db)
	gdb := db.WithContext(ctx)

	orgA := identity.Organization{Code: "ORG-A", Name: "Org Alpha", IsActive: true}
	orgB := identity.Organization{Code: "ORG-B", Name: "Org Beta", IsActive: true}
	if err := gdb.Create(&orgA).Error; err != nil {
		t.Fatalf("create orgA failed: %v", err)
	}
	if err := gdb.Create(&orgB).Error; err != nil {
		t.Fatalf("create orgB failed: %v", err)
	}

	branchA := identity.Branch{OrganizationID: orgA.ID, Code: "BR-1", Name: "Branch A", IsActive: true}
	branchB := identity.Branch{OrganizationID: orgB.ID, Code: "BR-1", Name: "Branch B", IsActive: true}
	if err := gdb.Create(&branchA).Error; err != nil {
		t.Fatalf("create branchA failed: %v", err)
	}
	if err := gdb.Create(&branchB).Error; err != nil {
		t.Fatalf("create branchB failed: %v", err)
	}

	userA := identity.User{OrganizationID: orgA.ID, BranchID: &branchA.ID, Name: "User A", Email: "u@a.com", PasswordHash: "x"}
	userB := identity.User{OrganizationID: orgB.ID, BranchID: &branchB.ID, Name: "User B", Email: "u@b.com", PasswordHash: "x"}
	if err := gdb.Create(&userA).Error; err != nil {
		t.Fatalf("create userA failed: %v", err)
	}
	if err := gdb.Create(&userB).Error; err != nil {
		t.Fatalf("create userB failed: %v", err)
	}

	expA := finance.Expense{OrganizationID: orgA.ID, BranchID: branchA.ID, ExpenseNumber: "EXP-1", Category: "fuel", Amount: 100000, ExpenseDate: time.Now(), CreatedBy: userA.ID}
	expB := finance.Expense{OrganizationID: orgB.ID, BranchID: branchB.ID, ExpenseNumber: "EXP-1", Category: "fuel", Amount: 200000, ExpenseDate: time.Now(), CreatedBy: userB.ID}
	if err := gdb.Create(&expA).Error; err != nil {
		t.Fatalf("create expA failed: %v", err)
	}
	if err := gdb.Create(&expB).Error; err != nil {
		t.Fatalf("create expB failed: %v", err)
	}

	// Verify TenantScope isolates queries to Org A only.
	var orgAExpenses []finance.Expense
	if err := gdb.Scopes(database.TenantScope(orgA.ID)).Find(&orgAExpenses).Error; err != nil {
		t.Fatalf("query orgA expenses failed: %v", err)
	}
	if len(orgAExpenses) != 1 || orgAExpenses[0].ID != expA.ID {
		t.Fatalf("tenant isolation breach: expected only expA, got %+v", orgAExpenses)
	}

	// Verify composite foreign keys prevent cross-tenant references at the PostgreSQL level.
	crossUser := identity.User{
		OrganizationID: orgA.ID,
		BranchID:       &branchB.ID, // belongs to Org B!
		Name:           "Cross Tenant User",
		Email:          "cross@a.com",
		PasswordHash:   "x",
	}
	if err := gdb.Create(&crossUser).Error; err == nil {
		t.Fatal("expected composite FK error when User in Org A references Branch in Org B")
	}

	crossWarehouse := inventory.Warehouse{
		OrganizationID: orgA.ID,
		BranchID:       branchB.ID, // belongs to Org B!
		Code:           "WH-CROSS",
		Name:           "Cross Warehouse",
	}
	if err := gdb.Create(&crossWarehouse).Error; err == nil {
		t.Fatal("expected composite FK error when Warehouse in Org A references Branch in Org B")
	}

	crossEquipment := asset.Equipment{
		OrganizationID: orgA.ID,
		BranchID:       branchB.ID, // belongs to Org B!
		Code:           "EQ-CROSS",
		Name:           "Cross Excavator",
	}
	if err := gdb.Create(&crossEquipment).Error; err == nil {
		t.Fatal("expected composite FK error when Equipment in Org A references Branch in Org B")
	}

	supplierB := procurement.Supplier{
		OrganizationID: orgB.ID,
		Code:           "SUP-B",
		Name:           "Supplier Beta",
		IsActive:       true,
	}
	if err := gdb.Create(&supplierB).Error; err != nil {
		t.Fatalf("create supplierB failed: %v", err)
	}
	crossPO := procurement.PurchaseOrder{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		SupplierID:     supplierB.ID, // belongs to Org B!
		PONumber:       "PO-CROSS",
		OrderDate:      time.Now(),
		CreatedBy:      userA.ID,
	}
	if err := gdb.Create(&crossPO).Error; err == nil {
		t.Fatal("expected composite FK error when PurchaseOrder in Org A references Supplier in Org B")
	}

	crossProduction := operations.Production{
		OrganizationID:   orgA.ID,
		BranchID:         branchB.ID, // belongs to Org B!
		ProductionNumber: "PROD-CROSS",
		ProductID:        uuid.New(),
		ProductionDate:   time.Now(),
		TargetQuantity:   decimal.NewFromInt(100),
		Unit:             "ton",
		CreatedBy:        userA.ID,
	}
	if err := gdb.Create(&crossProduction).Error; err == nil {
		t.Fatal("expected composite FK error when Production in Org A references Branch in Org B")
	}

	crossApproval := workflow.Approval{
		OrganizationID: orgA.ID,
		ReferenceType:  "expense",
		ReferenceID:    expA.ID,
		RequestedBy:    userA.ID,
	}
	if err := gdb.Create(&crossApproval).Error; err != nil {
		t.Fatalf("create valid approval failed: %v", err)
	}
	var orgBApprovals []workflow.Approval
	if err := gdb.Scopes(database.TenantScope(orgB.ID)).Find(&orgBApprovals).Error; err != nil {
		t.Fatalf("query orgB approvals failed: %v", err)
	}
	if len(orgBApprovals) != 0 {
		t.Fatalf("expected 0 approvals for Org B, got %d", len(orgBApprovals))
	}
}
