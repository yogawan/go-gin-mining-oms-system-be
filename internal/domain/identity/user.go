package identity

import (
	"time"

	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/platform/database"
)

// User represents an authenticated actor scoped to an Organization and optionally a Branch.
type User struct {
	database.BaseModel

	OrganizationID uuid.UUID  `gorm:"type:uuid;not null;index:idx_users_organization_id;uniqueIndex:idx_users_org_email,priority:1,where:deleted_at IS NULL"`
	BranchID       *uuid.UUID `gorm:"type:uuid;index:idx_users_branch_id"`
	Name           string     `gorm:"type:varchar(150);not null"`
	Email          string     `gorm:"type:varchar(150);not null;uniqueIndex:idx_users_org_email,priority:2,where:deleted_at IS NULL"`
	PasswordHash   string     `gorm:"type:varchar(255);not null" json:"-"`
	Phone          string     `gorm:"type:varchar(30);not null;default:''"`
	IsActive       bool       `gorm:"type:boolean;not null;default:true"`
	LastLoginAt    *time.Time `gorm:"type:timestamptz"`

	Organization Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch       *Branch      `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	UserRoles    []UserRole   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Roles        []Role       `gorm:"many2many:user_roles;joinForeignKey:UserID;joinReferences:RoleID"`
}

// TableName returns the database table name for User.
func (User) TableName() string {
	return "users"
}
