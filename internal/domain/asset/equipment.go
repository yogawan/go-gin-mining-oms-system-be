// internal/domain/asset/equipment.go
package asset

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Equipment struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`

    AssetCode   string `gorm:"size:50;not null;uniqueIndex"`
    Name        string `gorm:"size:150;not null"`
    Category    string `gorm:"size:100"`
    Brand       string `gorm:"size:100"`
    Model       string `gorm:"size:100"`
    SerialNumber string `gorm:"size:100"`
    Status      string `gorm:"size:30;default:active"`
    Description string `gorm:"type:text"`
}
