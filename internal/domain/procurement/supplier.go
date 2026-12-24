package procurement

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

// Supplier represents a vendor or supplier of goods and materials for an Organization.
type Supplier struct {
	database.BaseModel

	OrganizationID uuid.UUID `gorm:"type:uuid;not null;index:idx_suppliers_organization_id;uniqueIndex:idx_suppliers_org_code,priority:1,where:deleted_at IS NULL"`
	Code           string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_suppliers_org_code,priority:2,where:deleted_at IS NULL"`
	Name           string    `gorm:"type:varchar(150);not null"`
	Email          string    `gorm:"type:varchar(150);not null;default:''"`
	Phone          string    `gorm:"type:varchar(30);not null;default:''"`
	Address        string    `gorm:"type:text;not null;default:''"`
	IsActive       bool      `gorm:"type:boolean;not null;default:true"`

	Organization   *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	PurchaseOrders []PurchaseOrder        `gorm:"foreignKey:SupplierID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Supplier.
func (Supplier) TableName() string {
	return "suppliers"
}
