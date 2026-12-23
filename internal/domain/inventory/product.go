// internal/domain/inventory/product.go
package inventory

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Product struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`

    SKU         string `gorm:"size:100;not null"`
    Name        string `gorm:"size:150;not null"`
    Description string `gorm:"type:text"`
    Category    string `gorm:"size:100"`
    Unit        string `gorm:"size:30;not null"`
    Status      string `gorm:"size:20;default:active"`
}
