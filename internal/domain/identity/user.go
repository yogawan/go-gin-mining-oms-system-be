// internal/domain/identity/user.go
package identity

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type User struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       *uuid.UUID `gorm:"type:uuid;index"`

    FullName string `gorm:"size:150;not null"`
    Email    string `gorm:"size:150;not null;uniqueIndex"`
    Password string `gorm:"size:255;not null"`
    Phone    string `gorm:"size:30"`
    Status   string `gorm:"size:20;default:active"`

    Organization Organization `gorm:"foreignKey:OrganizationID"`
    Branch       *Branch      `gorm:"foreignKey:BranchID"`
    UserRoles    []UserRole   `gorm:"foreignKey:UserID"`
}
