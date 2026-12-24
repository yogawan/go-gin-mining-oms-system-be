package identity

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/platform/database"
)

// UserRole represents an explicit many-to-many assignment of a Role to a User, optionally scoped to a Branch.
type UserRole struct {
	database.BaseModel

	UserID   uuid.UUID  `gorm:"type:uuid;not null;index:idx_user_roles_user_id"`
	RoleID   uuid.UUID  `gorm:"type:uuid;not null;index:idx_user_roles_role_id"`
	BranchID *uuid.UUID `gorm:"type:uuid;index:idx_user_roles_branch_id"`

	User   User    `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Role   Role    `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch *Branch `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// TableName returns the database table name for UserRole.
func (UserRole) TableName() string {
	return "user_roles"
}
