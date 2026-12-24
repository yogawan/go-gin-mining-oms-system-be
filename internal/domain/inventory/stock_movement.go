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
	// ErrInvalidMovementType is returned when MovementType is not a recognized value.
	ErrInvalidMovementType = errors.New("invalid stock movement type")
	// ErrInvalidMovementQuantity is returned when StockMovement.Quantity violates movement rules.
	ErrInvalidMovementQuantity = errors.New("invalid stock movement quantity")
	// ErrStockMovementProtected is returned when attempting to delete a historical StockMovement.
	ErrStockMovementProtected = errors.New("stock movement cannot be deleted")
)

// MovementType represents the classification of a stock movement ledger entry.
type MovementType string

const (
	MovementTypeIn          MovementType = "in"
	MovementTypeOut         MovementType = "out"
	MovementTypeAdjustment  MovementType = "adjustment"
	MovementTypeTransferIn  MovementType = "transfer_in"
	MovementTypeTransferOut MovementType = "transfer_out"
	MovementTypeReserve     MovementType = "reserve"
	MovementTypeRelease     MovementType = "release"
)

// IsValid reports whether the MovementType is one of the supported constants.
func (t MovementType) IsValid() bool {
	switch t {
	case MovementTypeIn,
		MovementTypeOut,
		MovementTypeAdjustment,
		MovementTypeTransferIn,
		MovementTypeTransferOut,
		MovementTypeReserve,
		MovementTypeRelease:
		return true
	default:
		return false
	}
}

// StockMovement records an immutable historical change to inventory stock.
type StockMovement struct {
	database.BaseModel

	OrganizationID uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_movements_organization_id"`
	WarehouseID    uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_movements_warehouse_id"`
	ProductID      uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_movements_product_id"`
	MovementType   MovementType    `gorm:"type:varchar(30);not null;index:idx_stock_movements_type"`
	Quantity       decimal.Decimal `gorm:"type:numeric(18,4);not null"`
	ReferenceType  string          `gorm:"type:varchar(50);not null;default:'';index:idx_stock_movements_reference,priority:1"`
	ReferenceID    *uuid.UUID      `gorm:"type:uuid;index:idx_stock_movements_reference,priority:2"`
	Notes          string          `gorm:"type:text;not null;default:''"`
	CreatedBy      uuid.UUID       `gorm:"type:uuid;not null;index:idx_stock_movements_created_by"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Warehouse     *Warehouse             `gorm:"foreignKey:WarehouseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Product       *Product               `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	CreatedByUser *identity.User         `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for StockMovement.
func (StockMovement) TableName() string {
	return "stock_movements"
}

// Validate checks movement type and quantity rules before persisting.
func (m *StockMovement) Validate() error {
	if !m.MovementType.IsValid() {
		return ErrInvalidMovementType
	}
	if m.Quantity.IsZero() {
		return ErrInvalidMovementQuantity
	}
	if m.MovementType != MovementTypeAdjustment && m.Quantity.IsNegative() {
		return ErrInvalidMovementQuantity
	}
	return nil
}

// BeforeSave validates StockMovement fields before create or update.
func (m *StockMovement) BeforeSave(_ *gorm.DB) error {
	return m.Validate()
}

// BeforeDelete prevents deletion of historical StockMovement records.
func (m *StockMovement) BeforeDelete(_ *gorm.DB) error {
	return ErrStockMovementProtected
}
