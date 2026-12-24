package registry

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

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

// AllModels returns every registered domain GORM model in dependency order.
func AllModels() []any {
	return []any{
		// Identity
		&identity.Organization{},
		&identity.Branch{},
		&identity.User{},
		&identity.Role{},
		&identity.Permission{},
		&identity.UserRole{},
		&identity.RolePermission{},

		// Inventory
		&inventory.Warehouse{},
		&inventory.Product{},
		&inventory.StockBalance{},
		&inventory.StockMovement{},

		// Procurement
		&procurement.Supplier{},
		&procurement.PurchaseOrder{},
		&procurement.PurchaseOrderItem{},
		&procurement.PurchaseReceipt{},
		&procurement.PurchaseReceiptItem{},

		// Operations
		&operations.Production{},

		// Asset
		&asset.Equipment{},
		&asset.Maintenance{},

		// Finance
		&finance.Expense{},
		&finance.Revenue{},

		// Workflow
		&workflow.Approval{},

		// Audit
		&audit.AuditLog{},
	}
}

// ExpectedTables returns the expected PostgreSQL table names for all registered models.
func ExpectedTables() []string {
	return []string{
		"organizations",
		"branches",
		"users",
		"roles",
		"permissions",
		"user_roles",
		"role_permissions",
		"warehouses",
		"products",
		"stock_balances",
		"stock_movements",
		"suppliers",
		"purchase_orders",
		"purchase_order_items",
		"purchase_receipts",
		"purchase_receipt_items",
		"productions",
		"equipments",
		"maintenances",
		"expenses",
		"revenues",
		"approvals",
		"audit_logs",
	}
}

// RunMigrations applies all pending versioned SQL migrations using the embedded migration FS.
func RunMigrations(ctx context.Context, db *gorm.DB, logger *slog.Logger) error {
	migrator, err := database.NewMigrator(db, migrations.FS, logger)
	if err != nil {
		return err
	}
	return migrator.Up(ctx)
}

// RollbackMigrations rolls back `steps` applied versioned SQL migrations (all if steps <= 0).
func RollbackMigrations(ctx context.Context, db *gorm.DB, steps int, logger *slog.Logger) error {
	migrator, err := database.NewMigrator(db, migrations.FS, logger)
	if err != nil {
		return err
	}
	return migrator.Down(ctx, steps)
}

// AutoMigrateAll runs GORM AutoMigrate for all registered models (for development/prototyping only).
func AutoMigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(AllModels()...)
}
