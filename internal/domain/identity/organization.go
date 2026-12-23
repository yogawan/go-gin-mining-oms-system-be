// internal/domain/identity/organization.go
package identity

import (
    "internal/platform/database"
)

type Organization struct {
    database.BaseModel

    Name        string `gorm:"size:150;not null"`
    Code        string `gorm:"size:50;not null;uniqueIndex"`
    Email       string `gorm:"size:150"`
    Phone       string `gorm:"size:30"`
    Address     string `gorm:"type:text"`
    Status      string `gorm:"size:20;not null;default:active"`

    Branches []Branch `gorm:"foreignKey:OrganizationID"`
}
