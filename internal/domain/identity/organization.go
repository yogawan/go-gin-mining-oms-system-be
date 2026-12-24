package identity

import "go-gin-mining-oms-system-be/internal/platform/database"

// Organization represents a mining company tenant in the multi-organization schema.
type Organization struct {
	database.BaseModel

	Code      string `gorm:"type:varchar(50);not null;uniqueIndex:idx_organizations_code,where:deleted_at IS NULL"`
	Name      string `gorm:"type:varchar(150);not null"`
	LegalName string `gorm:"type:varchar(200);not null;default:''"`
	Email     string `gorm:"type:varchar(150);not null;default:''"`
	Phone     string `gorm:"type:varchar(30);not null;default:''"`
	Address   string `gorm:"type:text;not null;default:''"`
	IsActive  bool   `gorm:"type:boolean;not null;default:true"`

	Branches []Branch `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Users    []User   `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Roles    []Role   `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Organization.
func (Organization) TableName() string {
	return "organizations"
}
