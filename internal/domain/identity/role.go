package identity

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/platform/database"
)

// ErrSystemRoleProtected is returned when attempting to delete a protected system role.
var ErrSystemRoleProtected = errors.New("system role cannot be deleted")

// Role represents an authorization role, either global (OrganizationID == nil) or organization-scoped.
type Role struct {
	database.BaseModel

	OrganizationID *uuid.UUID `gorm:"type:uuid;index:idx_roles_organization_id"`
	Name           string     `gorm:"type:varchar(100);not null"`
	Code           string     `gorm:"type:varchar(50);not null;index:idx_roles_code"`
	Description    string     `gorm:"type:text;not null;default:''"`
	IsSystem       bool       `gorm:"type:boolean;not null;default:false"`

	Organization    *Organization    `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	UserRoles       []UserRole       `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	RolePermissions []RolePermission `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Permissions     []Permission     `gorm:"many2many:role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID"`
}

// TableName returns the database table name for Role.
func (Role) TableName() string {
	return "roles"
}

// BeforeDelete prevents accidental deletion of protected system roles.
func (r *Role) BeforeDelete(tx *gorm.DB) error {
	if r.IsSystem {
		return ErrSystemRoleProtected
	}
	if tx != nil && r.ID != uuid.Nil {
		var isSystem bool
		if err := tx.Session(&gorm.Session{NewDB: true}).
			Model(&Role{}).
			Select("is_system").
			Where("id = ?", r.ID).
			Take(&isSystem).Error; err == nil && isSystem {
			return ErrSystemRoleProtected
		}
	}
	return nil
}
