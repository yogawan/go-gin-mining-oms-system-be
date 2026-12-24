package identity

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/platform/database"
)

// RolePermission represents an explicit many-to-many assignment of a Permission to a Role.
type RolePermission struct {
	database.BaseModel

	RoleID       uuid.UUID `gorm:"type:uuid;not null;index:idx_role_permissions_role_id;uniqueIndex:idx_role_permissions_role_perm,priority:1,where:deleted_at IS NULL"`
	PermissionID uuid.UUID `gorm:"type:uuid;not null;index:idx_role_permissions_permission_id;uniqueIndex:idx_role_permissions_role_perm,priority:2,where:deleted_at IS NULL"`

	Role       Role       `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Permission Permission `gorm:"foreignKey:PermissionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for RolePermission.
func (RolePermission) TableName() string {
	return "role_permissions"
}
