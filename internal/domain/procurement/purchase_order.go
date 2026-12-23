// internal/domain/procurement/purchase_order.go
package procurement

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type PurchaseOrder struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`
    SupplierID     uuid.UUID `gorm:"type:uuid;not null;index"`

    OrderNumber string    `gorm:"size:50;not null;uniqueIndex"`
    OrderDate   time.Time `gorm:"not null"`
    ExpectedAt  *time.Time
    Status      string    `gorm:"size:30;not null;default:draft"`
    TotalAmount int64     `gorm:"not null;default:0"`

    Items []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID"`
}

type PurchaseOrderItem struct {
    database.BaseModel

    PurchaseOrderID uuid.UUID `gorm:"type:uuid;not null;index"`
    ProductID       uuid.UUID `gorm:"type:uuid;not null;index"`

    Quantity   int64 `gorm:"not null"`
    UnitPrice  int64 `gorm:"not null"`
    Subtotal   int64 `gorm:"not null"`
}
