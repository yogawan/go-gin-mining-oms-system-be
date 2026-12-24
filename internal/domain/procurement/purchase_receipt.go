package procurement

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/domain/inventory"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrInvalidReceiptStatus is returned when PurchaseReceipt.Status is not recognized.
	ErrInvalidReceiptStatus = errors.New("invalid purchase receipt status")
	// ErrInvalidReceiptItemQuantity is returned when PurchaseReceiptItem.QuantityReceived is not positive.
	ErrInvalidReceiptItemQuantity = errors.New("purchase receipt item quantity received must be greater than zero")
)

// PurchaseReceiptStatus represents the lifecycle state of a PurchaseReceipt.
type PurchaseReceiptStatus string

const (
	ReceiptStatusDraft     PurchaseReceiptStatus = "draft"
	ReceiptStatusReceived  PurchaseReceiptStatus = "received"
	ReceiptStatusCancelled PurchaseReceiptStatus = "cancelled"
)

// IsValid reports whether the PurchaseReceiptStatus is one of the supported constants.
func (s PurchaseReceiptStatus) IsValid() bool {
	switch s {
	case ReceiptStatusDraft,
		ReceiptStatusReceived,
		ReceiptStatusCancelled:
		return true
	default:
		return false
	}
}

// PurchaseReceipt records the receipt of goods against a PurchaseOrder into a Warehouse.
type PurchaseReceipt struct {
	database.BaseModel

	OrganizationID  uuid.UUID             `gorm:"type:uuid;not null;index:idx_purchase_receipts_organization_id;uniqueIndex:idx_purchase_receipts_org_number,priority:1,where:deleted_at IS NULL"`
	PurchaseOrderID uuid.UUID             `gorm:"type:uuid;not null;index:idx_purchase_receipts_po_id"`
	WarehouseID     uuid.UUID             `gorm:"type:uuid;not null;index:idx_purchase_receipts_warehouse_id"`
	ReceiptNumber   string                `gorm:"type:varchar(50);not null;uniqueIndex:idx_purchase_receipts_org_number,priority:2,where:deleted_at IS NULL"`
	ReceiptDate     time.Time             `gorm:"type:date;not null"`
	Status          PurchaseReceiptStatus `gorm:"type:varchar(30);not null;default:'draft';index:idx_purchase_receipts_status"`
	ReceivedBy      uuid.UUID             `gorm:"type:uuid;not null;index:idx_purchase_receipts_received_by"`
	Notes           string                `gorm:"type:text;not null;default:''"`

	Organization   *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	PurchaseOrder  *PurchaseOrder         `gorm:"foreignKey:PurchaseOrderID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Warehouse      *inventory.Warehouse   `gorm:"foreignKey:WarehouseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	ReceivedByUser *identity.User         `gorm:"foreignKey:ReceivedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Items          []PurchaseReceiptItem  `gorm:"foreignKey:PurchaseReceiptID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for PurchaseReceipt.
func (PurchaseReceipt) TableName() string {
	return "purchase_receipts"
}

// Validate checks PurchaseReceipt invariants before persisting.
func (r *PurchaseReceipt) Validate() error {
	if !r.Status.IsValid() {
		return ErrInvalidReceiptStatus
	}
	return nil
}

// BeforeSave enforces PurchaseReceipt invariants on create and update.
func (r *PurchaseReceipt) BeforeSave(_ *gorm.DB) error {
	if r.Status == "" {
		r.Status = ReceiptStatusDraft
	}
	return r.Validate()
}

// PurchaseReceiptItem represents the received quantity for a specific PurchaseOrderItem.
type PurchaseReceiptItem struct {
	database.BaseModel

	OrganizationID      uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_receipt_items_organization_id"`
	PurchaseReceiptID   uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_receipt_items_receipt_id"`
	PurchaseOrderItemID uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_receipt_items_po_item_id"`
	ProductID           uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_receipt_items_product_id"`
	QuantityReceived    decimal.Decimal `gorm:"type:numeric(18,4);not null"`
	Notes               string          `gorm:"type:text;not null;default:''"`

	Organization      *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	PurchaseReceipt   *PurchaseReceipt       `gorm:"foreignKey:PurchaseReceiptID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	PurchaseOrderItem *PurchaseOrderItem     `gorm:"foreignKey:PurchaseOrderItemID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Product           *inventory.Product     `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for PurchaseReceiptItem.
func (PurchaseReceiptItem) TableName() string {
	return "purchase_receipt_items"
}

// Validate checks PurchaseReceiptItem invariants before persisting.
func (i *PurchaseReceiptItem) Validate() error {
	if !i.QuantityReceived.IsPositive() {
		return ErrInvalidReceiptItemQuantity
	}
	return nil
}

// BeforeSave enforces PurchaseReceiptItem invariants on create and update.
func (i *PurchaseReceiptItem) BeforeSave(_ *gorm.DB) error {
	return i.Validate()
}
