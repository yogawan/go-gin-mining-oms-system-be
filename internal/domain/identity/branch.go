package identity

import (
	"github.com/google/uuid"

	"go-gin-mining-oms-system-be/internal/platform/database"
)

// Branch represents an operational site or office belonging to an Organization.
type Branch struct {
	database.BaseModel

	OrganizationID uuid.UUID `gorm:"type:uuid;not null;index:idx_branches_organization_id;uniqueIndex:idx_branches_org_code,priority:1,where:deleted_at IS NULL"`
	Code           string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_branches_org_code,priority:2,where:deleted_at IS NULL"`
	Name           string    `gorm:"type:varchar(150);not null"`
	Address        string    `gorm:"type:text;not null;default:''"`
	IsActive       bool      `gorm:"type:boolean;not null;default:true"`

	Organization Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Users        []User       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Branch.
func (Branch) TableName() string {
	return "branches"
}
