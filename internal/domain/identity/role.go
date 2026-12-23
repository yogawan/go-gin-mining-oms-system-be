// internal/domain/identity/role.go
package identity

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type Role struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_role_name"`
    Name            string    `gorm:"size:100;not null;uniqueIndex:idx_role_name"`
    Description     string    `gorm:"type:text"`

    UserRoles       []UserRole       `gorm:"foreignKey:RoleID"`
    RolePermissions []RolePermission `gorm:"foreignKey:RoleID"`
}

type UserRole struct {
    database.BaseModel

    UserID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_role"`
    RoleID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_role"`
}
