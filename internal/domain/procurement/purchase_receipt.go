// internal/domain/procurement/purchase_receipt.go
package procurement

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type PurchaseReceipt struct {
    database.BaseModel

    PurchaseOrderID uuid.UUID `gorm:"type:uuid;not null;index"`
    ReceiptNumber   string    `gorm:"size:50;not null;uniqueIndex"`
    Status          string    `gorm:"size:30;not null;default:received"`
    Notes           string    `gorm:"type:text"`

    Items []PurchaseReceiptItem `gorm:"foreignKey:PurchaseReceiptID"`
}

type PurchaseReceiptItem struct {
    database.BaseModel

    PurchaseReceiptID uuid.UUID `gorm:"type:uuid;not null;index"`
    PurchaseOrderItemID uuid.UUID `gorm:"type:uuid;not null;index"`
    QuantityReceived int64 `gorm:"not null"`
}
