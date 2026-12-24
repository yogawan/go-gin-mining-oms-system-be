package identity

import "go-gin-mining-oms-system-be/internal/platform/database"

// Permission represents a global system capability assigned to roles.
type Permission struct {
	database.BaseModel

	Code        string `gorm:"type:varchar(100);not null;uniqueIndex:idx_permissions_code,where:deleted_at IS NULL"`
	Name        string `gorm:"type:varchar(150);not null"`
	Description string `gorm:"type:text;not null;default:''"`
	Module      string `gorm:"type:varchar(100);not null;index:idx_permissions_module"`

	RolePermissions []RolePermission `gorm:"foreignKey:PermissionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Permission.
func (Permission) TableName() string {
	return "permissions"
}
