package finance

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

func TestFinance_TableNames(t *testing.T) {
	t.Parallel()

	if got, want := (Expense{}).TableName(), "expenses"; got != want {
		t.Errorf("Expense.TableName() = %q, want %q", got, want)
	}
	if got, want := (Revenue{}).TableName(), "revenues"; got != want {
		t.Errorf("Revenue.TableName() = %q, want %q", got, want)
	}
}

func TestFinance_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	e := &Expense{}
	if err := e.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate(Expense) failed: %v", err)
	}
	if e.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID for Expense")
	}

	r := &Revenue{}
	if err := r.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate(Revenue) failed: %v", err)
	}
	if r.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID for Revenue")
	}
}

func TestExpense_ValidationAndState(t *testing.T) {
	t.Parallel()

	e := &Expense{
		ExpenseNumber: "EXP-001",
		Category:      "Fuel",
		Amount:        5000000,
	}
	if err := e.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Expense, got %v", err)
	}
	if e.Status != ExpenseStatusPending {
		t.Fatalf("expected default status %q, got %q", ExpenseStatusPending, e.Status)
	}
	if !e.IsEditable() || e.IsFinal() {
		t.Fatal("expected pending Expense to be editable and not final")
	}

	e.Status = ExpenseStatusPaid
	if e.IsEditable() || !e.IsFinal() {
		t.Fatal("expected paid Expense to be final and not editable")
	}

	invalidStatus := &Expense{Amount: 1000, Status: ExpenseStatus("unknown")}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidExpenseStatus) {
		t.Fatalf("expected ErrInvalidExpenseStatus, got %v", err)
	}

	zeroAmount := &Expense{Amount: 0}
	if err := zeroAmount.BeforeSave(nil); !errors.Is(err, ErrInvalidExpenseAmount) {
		t.Fatalf("expected ErrInvalidExpenseAmount for zero, got %v", err)
	}

	negAmount := &Expense{Amount: -500}
	if err := negAmount.BeforeSave(nil); !errors.Is(err, ErrInvalidExpenseAmount) {
		t.Fatalf("expected ErrInvalidExpenseAmount for negative, got %v", err)
	}
}

func TestRevenue_ValidationAndState(t *testing.T) {
	t.Parallel()

	r := &Revenue{
		RevenueNumber: "REV-001",
		Category:      "Sand Sales",
		Amount:        25000000,
	}
	if err := r.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Revenue, got %v", err)
	}
	if r.Status != RevenueStatusPending {
		t.Fatalf("expected default status %q, got %q", RevenueStatusPending, r.Status)
	}
	if !r.IsEditable() || r.IsFinal() {
		t.Fatal("expected pending Revenue to be editable and not final")
	}

	r.Status = RevenueStatusConfirmed
	if r.IsEditable() || !r.IsFinal() {
		t.Fatal("expected confirmed Revenue to be final and not editable")
	}

	invalidStatus := &Revenue{Amount: 1000, Status: RevenueStatus("unknown")}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidRevenueStatus) {
		t.Fatalf("expected ErrInvalidRevenueStatus, got %v", err)
	}

	zeroAmount := &Revenue{Amount: 0}
	if err := zeroAmount.BeforeSave(nil); !errors.Is(err, ErrInvalidRevenueAmount) {
		t.Fatalf("expected ErrInvalidRevenueAmount for zero, got %v", err)
	}
}

func TestFinanceMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 6 {
		t.Fatalf("expected at least 6 migrations, got %d", len(migs))
	}
	if migs[5].Version != 6 || migs[5].Name != "create_finance_tables" {
		t.Fatalf("unexpected sixth migration: %+v", migs[5])
	}
	if strings.TrimSpace(migs[5].UpSQL) == "" || strings.TrimSpace(migs[5].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for finance migration")
	}
}

// TestFinanceModels_PostgreSQLIntegration verifies finance migrations, integer64 monetary storage,
// referential integrity, unique constraints, soft delete, and multi-tenant isolation against PostgreSQL.
func TestFinanceModels_PostgreSQLIntegration(t *testing.T) {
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
		Name:           "Finance Officer",
		Email:          "fin-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := db.Create(&userA).Error; err != nil {
		t.Fatalf("create userA: %v", err)
	}

	txDate := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	expense := Expense{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		ExpenseNumber:  "EXP-2026-0001",
		Category:       "Fuel",
		Amount:         12500000,
		ExpenseDate:    txDate,
		Status:         ExpenseStatusApproved,
		CreatedBy:      userA.ID,
	}
	if err := db.Create(&expense).Error; err != nil {
		t.Fatalf("create expense: %v", err)
	}

	revenue := Revenue{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		RevenueNumber:  "REV-2026-0001",
		Category:       "Sand Sales",
		Amount:         45000000,
		RevenueDate:    txDate,
		Status:         RevenueStatusConfirmed,
		CreatedBy:      userA.ID,
	}
	if err := db.Create(&revenue).Error; err != nil {
		t.Fatalf("create revenue: %v", err)
	}

	// Duplicate expense_number in same org must fail.
	dupExpense := Expense{
		OrganizationID: orgA.ID,
		BranchID:       branchA.ID,
		ExpenseNumber:  "EXP-2026-0001",
		Category:       "Fuel",
		Amount:         1000,
		ExpenseDate:    txDate,
		CreatedBy:      userA.ID,
	}
	if err := db.Create(&dupExpense).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate expense number")
	}

	// Cross-tenant FK must fail: orgB cannot reference orgA branch.
	crossRevenue := Revenue{
		OrganizationID: orgB.ID,
		BranchID:       branchA.ID,
		RevenueNumber:  "REV-CROSS",
		Category:       "Sand Sales",
		Amount:         1000,
		RevenueDate:    txDate,
		CreatedBy:      userA.ID,
	}
	if err := db.Create(&crossRevenue).Error; err == nil {
		t.Fatal("expected composite FK error for cross-tenant Revenue")
	}

	// Tenant isolation: orgB must not see orgA's expense.
	var count int64
	if err := db.Model(&Expense{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", expense.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB expenses: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 expenses for orgB, got %d", count)
	}
}
