// internal/domain/inventory/stock_movement.go
package inventory

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type StockMovement struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    WarehouseID    uuid.UUID `gorm:"type:uuid;not null;index"`
    ProductID      uuid.UUID `gorm:"type:uuid;not null;index"`
    ReferenceID    *uuid.UUID `gorm:"type:uuid;index"`

    Type      string `gorm:"size:30;not null"`
    Quantity  int64  `gorm:"not null"`
    Direction string `gorm:"size:10;not null"`
    Notes     string `gorm:"type:text"`
}
