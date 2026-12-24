package identity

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

	"go-gin-mining-oms-system-be/internal/platform/database"
)

func TestIdentity_TableNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Organization", (Organization{}).TableName(), "organizations"},
		{"Branch", (Branch{}).TableName(), "branches"},
		{"User", (User{}).TableName(), "users"},
		{"Role", (Role{}).TableName(), "roles"},
		{"Permission", (Permission{}).TableName(), "permissions"},
		{"UserRole", (UserRole{}).TableName(), "user_roles"},
		{"RolePermission", (RolePermission{}).TableName(), "role_permissions"},
	}

	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s.TableName() = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestIdentity_BaseModelUUIDGeneration(t *testing.T) {
	t.Parallel()

	models := []interface {
		BeforeCreate(*gorm.DB) error
	}{
		&Organization{},
		&Branch{},
		&User{},
		&Role{},
		&Permission{},
		&UserRole{},
		&RolePermission{},
	}

	for _, m := range models {
		if err := m.BeforeCreate(nil); err != nil {
			t.Fatalf("BeforeCreate(%T) failed: %v", m, err)
		}
	}
}

func TestRole_BeforeDelete_ProtectsSystemRole(t *testing.T) {
	t.Parallel()

	sysRole := &Role{Code: "super_admin", Name: "Super Admin", IsSystem: true}
	if err := sysRole.BeforeDelete(nil); !errors.Is(err, ErrSystemRoleProtected) {
		t.Fatalf("expected ErrSystemRoleProtected, got %v", err)
	}

	customRole := &Role{Code: "operator", Name: "Operator", IsSystem: false}
	if err := customRole.BeforeDelete(nil); err != nil {
		t.Fatalf("expected nil for non-system role, got %v", err)
	}
}

func TestUser_PasswordHashExcludedFromJSON(t *testing.T) {
	t.Parallel()

	u := User{
		Name:         "Budi",
		Email:        "budi@example.com",
		PasswordHash: "super-secret-hash",
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if strings.Contains(string(raw), "super-secret-hash") {
		t.Fatalf("expected PasswordHash to be omitted from JSON, got %s", string(raw))
	}
}

func TestIdentityMigrations_LoadFromDisk(t *testing.T) {
	t.Parallel()

	migDir := filepath.Join("..", "..", "platform", "database", "migrations")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	m, err := database.NewMigrator(&gorm.DB{}, os.DirFS(migDir), logger)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migs := m.Migrations()
	if len(migs) == 0 {
		t.Fatal("expected at least 1 migration")
	}
	if migs[0].Version != 1 || migs[0].Name != "create_identity_tables" {
		t.Fatalf("unexpected first migration: %+v", migs[0])
	}
	if strings.TrimSpace(migs[0].UpSQL) == "" || strings.TrimSpace(migs[0].DownSQL) == "" {
		t.Fatal("expected non-empty up and down SQL for identity migration")
	}
}

// TestIdentityModels_PostgreSQLIntegration verifies identity migrations, constraints,
// relationships, system role protection, soft delete, and multi-tenant isolation against PostgreSQL.
func TestIdentityModels_PostgreSQLIntegration(t *testing.T) {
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

	orgA := &Organization{Code: "ORG-A", Name: "PT Pasir Nusantara", LegalName: "PT Pasir Nusantara Tbk", IsActive: true}
	orgB := &Organization{Code: "ORG-B", Name: "PT Tambang Sejahtera", IsActive: true}
	if err := tx.Create(orgA).Error; err != nil {
		t.Fatalf("create orgA failed: %v", err)
	}
	if err := tx.Create(orgB).Error; err != nil {
		t.Fatalf("create orgB failed: %v", err)
	}
	if orgA.ID == uuid.Nil || orgB.ID == uuid.Nil {
		t.Fatal("expected UUIDs to be generated")
	}

	// Duplicate organization code must fail.
	if err := tx.Create(&Organization{Code: "ORG-A", Name: "Dup"}).Error; err == nil {
		t.Fatal("expected duplicate organization code to fail")
	}

	branchA := &Branch{OrganizationID: orgA.ID, Code: "SITE-01", Name: "Site Merapi", IsActive: true}
	branchB := &Branch{OrganizationID: orgB.ID, Code: "SITE-01", Name: "Site Kalimantan", IsActive: true}
	if err := tx.Create(branchA).Error; err != nil {
		t.Fatalf("create branchA failed: %v", err)
	}
	if err := tx.Create(branchB).Error; err != nil {
		t.Fatalf("create branchB with same code in different org failed: %v", err)
	}

	// Cross-organization branch assignment must fail via composite FK fk_users_org_branch.
	crossUser := &User{
		OrganizationID: orgA.ID,
		BranchID:       &branchB.ID,
		Name:           "Cross Tenant",
		Email:          "cross@example.com",
		PasswordHash:   "hash",
		IsActive:       true,
	}
	if err := tx.Create(crossUser).Error; err == nil {
		t.Fatal("expected cross-organization branch assignment to fail")
	}

	userA := &User{
		OrganizationID: orgA.ID,
		BranchID:       &branchA.ID,
		Name:           "Andi",
		Email:          "admin@mining.local",
		PasswordHash:   "hash-a",
		IsActive:       true,
	}
	userB := &User{
		OrganizationID: orgB.ID,
		BranchID:       &branchB.ID,
		Name:           "Budi",
		Email:          "admin@mining.local",
		PasswordHash:   "hash-b",
		IsActive:       true,
	}
	if err := tx.Create(userA).Error; err != nil {
		t.Fatalf("create userA failed: %v", err)
	}
	if err := tx.Create(userB).Error; err != nil {
		t.Fatalf("create userB with same email in different org failed: %v", err)
	}

	// Duplicate email within same org must fail.
	if err := tx.Create(&User{
		OrganizationID: orgA.ID,
		Name:           "Dup",
		Email:          "admin@mining.local",
		PasswordHash:   "hash",
	}).Error; err == nil {
		t.Fatal("expected duplicate email within same organization to fail")
	}

	// TenantScope isolation check.
	var orgAUsers []User
	if err := tx.Scopes(database.TenantScope(orgA.ID)).Find(&orgAUsers).Error; err != nil {
		t.Fatalf("TenantScope query failed: %v", err)
	}
	if len(orgAUsers) != 1 || orgAUsers[0].ID != userA.ID {
		t.Fatalf("expected only userA in orgA scope, got %+v", orgAUsers)
	}

	// Global system role and org-scoped role + permissions.
	sysRole := &Role{Code: "super_admin", Name: "Super Admin", IsSystem: true}
	orgRole := &Role{OrganizationID: &orgA.ID, Code: "site_manager", Name: "Site Manager", IsSystem: false}
	if err := tx.Create(sysRole).Error; err != nil {
		t.Fatalf("create sysRole failed: %v", err)
	}
	if err := tx.Create(orgRole).Error; err != nil {
		t.Fatalf("create orgRole failed: %v", err)
	}

	// System role cannot be deleted.
	if err := tx.Delete(sysRole).Error; !errors.Is(err, ErrSystemRoleProtected) {
		t.Fatalf("expected ErrSystemRoleProtected on delete, got %v", err)
	}

	perm := &Permission{Code: "inventory.warehouse.read", Name: "Read Warehouse", Module: "inventory"}
	if err := tx.Create(perm).Error; err != nil {
		t.Fatalf("create permission failed: %v", err)
	}

	rp := &RolePermission{RoleID: orgRole.ID, PermissionID: perm.ID}
	if err := tx.Create(rp).Error; err != nil {
		t.Fatalf("create role_permission failed: %v", err)
	}

	ur := &UserRole{UserID: userA.ID, RoleID: orgRole.ID, BranchID: &branchA.ID}
	if err := tx.Create(ur).Error; err != nil {
		t.Fatalf("create user_role failed: %v", err)
	}

	// Preload many-to-many Roles -> Permissions on User.
	var loadedUser User
	if err := tx.Preload("Roles.Permissions").First(&loadedUser, "id = ?", userA.ID).Error; err != nil {
		t.Fatalf("preload user roles/permissions failed: %v", err)
	}
	if len(loadedUser.Roles) != 1 || len(loadedUser.Roles[0].Permissions) != 1 {
		t.Fatalf("expected 1 role with 1 permission, got %+v", loadedUser.Roles)
	}

	// Soft delete userA.
	if err := tx.Delete(userA).Error; err != nil {
		t.Fatalf("soft delete userA failed: %v", err)
	}
	var count int64
	if err := tx.Model(&User{}).Where("id = ?", userA.ID).Count(&count).Error; err != nil {
		t.Fatalf("count userA failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 active users for userA after soft delete, got %d", count)
	}
}
