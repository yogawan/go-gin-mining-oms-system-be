// internal/domain/identity/branch.go
package identity

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Branch struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_branch_code"`
    Name           string    `gorm:"size:150;not null"`
    Code           string    `gorm:"size:50;not null;uniqueIndex:idx_branch_code"`
    Address        string    `gorm:"type:text"`
    Status         string    `gorm:"size:20;default:active"`

    Organization Organization `gorm:"foreignKey:OrganizationID"`
}
