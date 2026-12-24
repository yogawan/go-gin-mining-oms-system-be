package inventory

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

// Warehouse represents a physical storage location or stockpile belonging to a Branch.
type Warehouse struct {
	database.BaseModel

	OrganizationID uuid.UUID `gorm:"type:uuid;not null;index:idx_warehouses_organization_id;uniqueIndex:idx_warehouses_org_code,priority:1,where:deleted_at IS NULL"`
	BranchID       uuid.UUID `gorm:"type:uuid;not null;index:idx_warehouses_branch_id"`
	Code           string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_warehouses_org_code,priority:2,where:deleted_at IS NULL"`
	Name           string    `gorm:"type:varchar(150);not null"`
	Location       string    `gorm:"type:varchar(255);not null;default:''"`
	IsActive       bool      `gorm:"type:boolean;not null;default:true"`

	Organization   *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch         *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	StockBalances  []StockBalance         `gorm:"foreignKey:WarehouseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	StockMovements []StockMovement        `gorm:"foreignKey:WarehouseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Warehouse.
func (Warehouse) TableName() string {
	return "warehouses"
}
