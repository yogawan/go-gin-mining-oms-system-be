package inventory

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

// Product represents a material, commodity, or consumable tracked in inventory.
type Product struct {
	database.BaseModel

	OrganizationID uuid.UUID `gorm:"type:uuid;not null;index:idx_products_organization_id;uniqueIndex:idx_products_org_code,priority:1,where:deleted_at IS NULL"`
	Code           string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_products_org_code,priority:2,where:deleted_at IS NULL"`
	Name           string    `gorm:"type:varchar(150);not null"`
	Description    string    `gorm:"type:text;not null;default:''"`
	Category       string    `gorm:"type:varchar(100);not null;default:'';index:idx_products_category"`
	Unit           string    `gorm:"type:varchar(30);not null"`
	IsActive       bool      `gorm:"type:boolean;not null;default:true"`

	Organization   *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	StockBalances  []StockBalance         `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	StockMovements []StockMovement        `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Product.
func (Product) TableName() string {
	return "products"
}
