package database

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TenantScope filters queries to records belonging to the specified organization.
func TenantScope(organizationID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("organization_id = ?", organizationID)
	}
}
