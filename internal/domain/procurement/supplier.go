// internal/domain/procurement/supplier.go
package procurement

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Supplier struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`

    Name        string `gorm:"size:150;not null"`
    Code        string `gorm:"size:50;not null"`
    Email       string `gorm:"size:150"`
    Phone       string `gorm:"size:30"`
    Address     string `gorm:"type:text"`
    Status      string `gorm:"size:20;default:active"`
}
