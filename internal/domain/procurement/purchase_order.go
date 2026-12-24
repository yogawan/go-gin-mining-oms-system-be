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
	// ErrInvalidPOStatus is returned when PurchaseOrder.Status is not recognized.
	ErrInvalidPOStatus = errors.New("invalid purchase order status")
	// ErrNegativePOAmount is returned when a monetary field on PurchaseOrder or PurchaseOrderItem is negative.
	ErrNegativePOAmount = errors.New("purchase order monetary amount cannot be negative")
	// ErrInvalidPOItemQuantity is returned when PurchaseOrderItem.Quantity is not positive.
	ErrInvalidPOItemQuantity = errors.New("purchase order item quantity must be greater than zero")
)

// PurchaseOrderStatus represents the lifecycle state of a PurchaseOrder.
type PurchaseOrderStatus string

const (
	POStatusDraft             PurchaseOrderStatus = "draft"
	POStatusPending           PurchaseOrderStatus = "pending"
	POStatusApproved          PurchaseOrderStatus = "approved"
	POStatusPartiallyReceived PurchaseOrderStatus = "partially_received"
	POStatusReceived          PurchaseOrderStatus = "received"
	POStatusCancelled         PurchaseOrderStatus = "cancelled"
)

// IsValid reports whether the PurchaseOrderStatus is one of the supported constants.
func (s PurchaseOrderStatus) IsValid() bool {
	switch s {
	case POStatusDraft,
		POStatusPending,
		POStatusApproved,
		POStatusPartiallyReceived,
		POStatusReceived,
		POStatusCancelled:
		return true
	default:
		return false
	}
}

// PurchaseOrder represents a procurement order issued to a Supplier for a Branch.
type PurchaseOrder struct {
	database.BaseModel

	OrganizationID uuid.UUID           `gorm:"type:uuid;not null;index:idx_purchase_orders_organization_id;uniqueIndex:idx_purchase_orders_org_number,priority:1,where:deleted_at IS NULL"`
	BranchID       uuid.UUID           `gorm:"type:uuid;not null;index:idx_purchase_orders_branch_id"`
	SupplierID     uuid.UUID           `gorm:"type:uuid;not null;index:idx_purchase_orders_supplier_id"`
	PONumber       string              `gorm:"column:po_number;type:varchar(50);not null;uniqueIndex:idx_purchase_orders_org_number,priority:2,where:deleted_at IS NULL"`
	OrderDate      time.Time           `gorm:"type:date;not null"`
	ExpectedDate   *time.Time          `gorm:"type:date"`
	Status         PurchaseOrderStatus `gorm:"type:varchar(30);not null;default:'draft';index:idx_purchase_orders_status"`
	Subtotal       int64               `gorm:"type:bigint;not null;default:0"`
	TaxAmount      int64               `gorm:"type:bigint;not null;default:0"`
	TotalAmount    int64               `gorm:"type:bigint;not null;default:0"`
	Notes          string              `gorm:"type:text;not null;default:''"`
	CreatedBy      uuid.UUID           `gorm:"type:uuid;not null;index:idx_purchase_orders_created_by"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch        *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Supplier      *Supplier              `gorm:"foreignKey:SupplierID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	CreatedByUser *identity.User         `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Items         []PurchaseOrderItem    `gorm:"foreignKey:PurchaseOrderID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Receipts      []PurchaseReceipt      `gorm:"foreignKey:PurchaseOrderID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for PurchaseOrder.
func (PurchaseOrder) TableName() string {
	return "purchase_orders"
}

// IsEditable reports whether the PurchaseOrder can be modified without a revision workflow.
func (po *PurchaseOrder) IsEditable() bool {
	return po.Status == POStatusDraft || po.Status == POStatusPending
}

// RecalculateTotals computes Subtotal from Items and updates TotalAmount = Subtotal + TaxAmount.
func (po *PurchaseOrder) RecalculateTotals() {
	var subtotal int64
	for _, item := range po.Items {
		subtotal += item.Subtotal
	}
	po.Subtotal = subtotal
	po.TotalAmount = po.Subtotal + po.TaxAmount
}

// Validate checks PurchaseOrder invariants before persisting.
func (po *PurchaseOrder) Validate() error {
	if !po.Status.IsValid() {
		return ErrInvalidPOStatus
	}
	if po.Subtotal < 0 || po.TaxAmount < 0 || po.TotalAmount < 0 {
		return ErrNegativePOAmount
	}
	return nil
}

// BeforeSave enforces PurchaseOrder invariants on create and update.
func (po *PurchaseOrder) BeforeSave(_ *gorm.DB) error {
	if po.Status == "" {
		po.Status = POStatusDraft
	}
	return po.Validate()
}

// PurchaseOrderItem represents a line item within a PurchaseOrder.
type PurchaseOrderItem struct {
	database.BaseModel

	OrganizationID  uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_order_items_organization_id"`
	PurchaseOrderID uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_order_items_po_id"`
	ProductID       uuid.UUID       `gorm:"type:uuid;not null;index:idx_purchase_order_items_product_id"`
	Quantity        decimal.Decimal `gorm:"type:numeric(18,4);not null"`
	UnitPrice       int64           `gorm:"type:bigint;not null;default:0"`
	Subtotal        int64           `gorm:"type:bigint;not null;default:0"`
	Notes           string          `gorm:"type:text;not null;default:''"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	PurchaseOrder *PurchaseOrder         `gorm:"foreignKey:PurchaseOrderID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Product       *inventory.Product     `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	ReceiptItems  []PurchaseReceiptItem  `gorm:"foreignKey:PurchaseOrderItemID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for PurchaseOrderItem.
func (PurchaseOrderItem) TableName() string {
	return "purchase_order_items"
}

// Validate checks PurchaseOrderItem invariants before persisting.
func (i *PurchaseOrderItem) Validate() error {
	if !i.Quantity.IsPositive() {
		return ErrInvalidPOItemQuantity
	}
	if i.UnitPrice < 0 || i.Subtotal < 0 {
		return ErrNegativePOAmount
	}
	return nil
}

// BeforeSave enforces PurchaseOrderItem invariants on create and update.
func (i *PurchaseOrderItem) BeforeSave(_ *gorm.DB) error {
	return i.Validate()
}
