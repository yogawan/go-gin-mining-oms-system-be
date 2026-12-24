package inventory

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrNegativeStockQuantity is returned when StockBalance.Quantity is negative.
	ErrNegativeStockQuantity = errors.New("stock quantity cannot be negative")
	// ErrNegativeReservedQuantity is returned when StockBalance.ReservedQuantity is negative.
	ErrNegativeReservedQuantity = errors.New("reserved quantity cannot be negative")
	// ErrReservedExceedsQuantity is returned when ReservedQuantity exceeds Quantity.
	ErrReservedExceedsQuantity = errors.New("reserved quantity cannot exceed stock quantity")
)

// StockBalance stores the current on-hand and reserved quantity of a Product in a Warehouse.
type StockBalance struct {
	database.BaseModel

	OrganizationID   uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_balances_organization_id"`
	WarehouseID      uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_balances_warehouse_id;uniqueIndex:idx_stock_balances_warehouse_product,priority:1,where:deleted_at IS NULL"`
	ProductID        uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_balances_product_id;uniqueIndex:idx_stock_balances_warehouse_product,priority:2,where:deleted_at IS NULL"`
	Quantity         decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0"`
	ReservedQuantity decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0"`

	Organization *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Warehouse    *Warehouse             `gorm:"foreignKey:WarehouseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Product      *Product               `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for StockBalance.
func (StockBalance) TableName() string {
	return "stock_balances"
}

// AvailableQuantity returns the unreserved quantity available for allocation or dispatch.
func (b *StockBalance) AvailableQuantity() decimal.Decimal {
	return b.Quantity.Sub(b.ReservedQuantity)
}

// Validate checks stock integrity invariants before persisting.
func (b *StockBalance) Validate() error {
	if b.Quantity.IsNegative() {
		return ErrNegativeStockQuantity
	}
	if b.ReservedQuantity.IsNegative() {
		return ErrNegativeReservedQuantity
	}
	if b.ReservedQuantity.GreaterThan(b.Quantity) {
		return ErrReservedExceedsQuantity
	}
	return nil
}

// BeforeSave enforces stock integrity invariants on create and update.
func (b *StockBalance) BeforeSave(_ *gorm.DB) error {
	return b.Validate()
}
