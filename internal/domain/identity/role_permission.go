// internal/domain/identity/role_permission.go
package identity

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type RolePermission struct {
    database.BaseModel

    RoleID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_role_permission"`
    PermissionID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_role_permission"`

    Role       Role       `gorm:"foreignKey:RoleID"`
    Permission Permission `gorm:"foreignKey:PermissionID"`
}