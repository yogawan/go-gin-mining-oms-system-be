// internal/domain/inventory/warehouse.go
package inventory

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Warehouse struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`

    Name     string `gorm:"size:150;not null"`
    Code     string `gorm:"size:50;not null"`
    Location string `gorm:"type:text"`
    Status   string `gorm:"size:20;default:active"`
}
