// internal/domain/inventory/stock_balance.go
package inventory

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type StockBalance struct {
    database.BaseModel

    WarehouseID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_stock"`
    ProductID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_stock"`

    Quantity   int64 `gorm:"not null;default:0"`
    Reserved   int64 `gorm:"not null;default:0"`
}
