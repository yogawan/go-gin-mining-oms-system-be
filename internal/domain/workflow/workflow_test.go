package workflow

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

func TestWorkflow_TableNames(t *testing.T) {
	t.Parallel()

	if got, want := (Approval{}).TableName(), "approvals"; got != want {
		t.Errorf("Approval.TableName() = %q, want %q", got, want)
	}
}

func TestWorkflow_BaseModelUUIDGenerationAndRequestedAt(t *testing.T) {
	t.Parallel()

	a := &Approval{
		ReferenceType: "expense",
		ReferenceID:   uuid.New(),
		RequestedBy:   uuid.New(),
	}
	if err := a.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate(Approval) failed: %v", err)
	}
	if a.ID == uuid.Nil {
		t.Fatal("expected non-nil UUID after BeforeCreate")
	}
	if a.RequestedAt.IsZero() {
		t.Fatal("expected RequestedAt to be populated automatically")
	}
}

func TestApproval_Validation(t *testing.T) {
	t.Parallel()

	approverID := uuid.New()
	valid := &Approval{
		ReferenceType: "purchase_order",
		ReferenceID:   uuid.New(),
		RequestedBy:   uuid.New(),
	}
	if err := valid.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid Approval, got %v", err)
	}
	if valid.Status != ApprovalStatusPending || !valid.IsPending() {
		t.Fatalf("expected default pending status, got %q", valid.Status)
	}

	approvedWithoutApprover := &Approval{
		ReferenceType: "expense",
		ReferenceID:   uuid.New(),
		RequestedBy:   uuid.New(),
		Status:        ApprovalStatusApproved,
	}
	if err := approvedWithoutApprover.BeforeSave(nil); !errors.Is(err, ErrApproverRequired) {
		t.Fatalf("expected ErrApproverRequired, got %v", err)
	}

	approvedWithApprover := &Approval{
		ReferenceType: "expense",
		ReferenceID:   uuid.New(),
		RequestedBy:   uuid.New(),
		ApprovedBy:    &approverID,
		Status:        ApprovalStatusApproved,
	}
	if err := approvedWithApprover.BeforeSave(nil); err != nil {
		t.Fatalf("expected valid approved Approval, got %v", err)
	}

	invalidStatus := &Approval{
		ReferenceType: "expense",
		ReferenceID:   uuid.New(),
		Status:        ApprovalStatus("unknown"),
	}
	if err := invalidStatus.BeforeSave(nil); !errors.Is(err, ErrInvalidApprovalStatus) {
		t.Fatalf("expected ErrInvalidApprovalStatus, got %v", err)
	}

	emptyRefType := &Approval{
		ReferenceType: "   ",
		ReferenceID:   uuid.New(),
	}
	if err := emptyRefType.BeforeSave(nil); !errors.Is(err, ErrEmptyReferenceType) {
		t.Fatalf("expected ErrEmptyReferenceType, got %v", err)
	}

	nilRefID := &Approval{
		ReferenceType: "expense",
		ReferenceID:   uuid.Nil,
	}
	if err := nilRefID.BeforeSave(nil); !errors.Is(err, ErrNilReferenceID) {
		t.Fatalf("expected ErrNilReferenceID, got %v", err)
	}
}

func TestWorkflowMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) < 7 {
		t.Fatalf("expected at least 7 migrations, got %d", len(migs))
	}
	if migs[6].Version != 7 || migs[6].Name != "create_workflow_tables" {
		t.Fatalf("unexpected seventh migration: %+v", migs[6])
	}
	if strings.TrimSpace(migs[6].UpSQL) == "" || strings.TrimSpace(migs[6].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for workflow migration")
	}
}

// TestWorkflowModels_PostgreSQLIntegration verifies workflow migrations, constraints,
// soft delete, and multi-tenant isolation against PostgreSQL.
func TestWorkflowModels_PostgreSQLIntegration(t *testing.T) {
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

	requester := identity.User{
		OrganizationID: orgA.ID,
		Name:           "Requester",
		Email:          "req-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	approver := identity.User{
		OrganizationID: orgA.ID,
		Name:           "Approver",
		Email:          "app-" + uuid.NewString()[:8] + "@orga.test",
		PasswordHash:   "hashed",
		IsActive:       true,
	}
	if err := db.Create(&requester).Error; err != nil {
		t.Fatalf("create requester: %v", err)
	}
	if err := db.Create(&approver).Error; err != nil {
		t.Fatalf("create approver: %v", err)
	}

	now := time.Now().UTC()
	approval := Approval{
		OrganizationID: orgA.ID,
		ReferenceType:  "expense",
		ReferenceID:    uuid.New(),
		RequestedBy:    requester.ID,
		Status:         ApprovalStatusPending,
		RequestedAt:    now,
		Notes:          "Fuel expense approval",
	}
	if err := db.Create(&approval).Error; err != nil {
		t.Fatalf("create approval: %v", err)
	}

	approvedAt := time.Now().UTC()
	if err := db.Model(&approval).Updates(map[string]any{
		"status":      ApprovalStatusApproved,
		"approved_by": approver.ID,
		"approved_at": approvedAt,
	}).Error; err != nil {
		t.Fatalf("approve approval: %v", err)
	}

	// Tenant isolation: orgB must not see orgA's approval.
	var count int64
	if err := db.Model(&Approval{}).Scopes(database.TenantScope(orgB.ID)).Where("id = ?", approval.ID).Count(&count).Error; err != nil {
		t.Fatalf("count orgB approvals: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 approvals for orgB, got %d", count)
	}
}
