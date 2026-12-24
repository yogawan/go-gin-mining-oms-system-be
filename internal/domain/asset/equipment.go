package asset

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrInvalidEquipmentStatus is returned when Equipment.Status is not recognized.
	ErrInvalidEquipmentStatus = errors.New("invalid equipment status")
	// ErrNegativePurchasePrice is returned when Equipment.PurchasePrice is negative.
	ErrNegativePurchasePrice = errors.New("equipment purchase price cannot be negative")
)

// EquipmentStatus represents the operational state of an Equipment asset.
type EquipmentStatus string

const (
	EquipmentStatusActive      EquipmentStatus = "active"
	EquipmentStatusMaintenance EquipmentStatus = "maintenance"
	EquipmentStatusInactive    EquipmentStatus = "inactive"
	EquipmentStatusRetired     EquipmentStatus = "retired"
)

// IsValid reports whether the EquipmentStatus is one of the supported constants.
func (s EquipmentStatus) IsValid() bool {
	switch s {
	case EquipmentStatusActive,
		EquipmentStatusMaintenance,
		EquipmentStatusInactive,
		EquipmentStatusRetired:
		return true
	default:
		return false
	}
}

// Equipment represents a heavy machinery or operational asset owned by an Organization and Branch.
type Equipment struct {
	database.BaseModel

	OrganizationID uuid.UUID       `gorm:"type:uuid;not null;index:idx_equipments_organization_id;uniqueIndex:idx_equipments_org_code,priority:1,where:deleted_at IS NULL"`
	BranchID       uuid.UUID       `gorm:"type:uuid;not null;index:idx_equipments_branch_id"`
	Code           string          `gorm:"type:varchar(50);not null;uniqueIndex:idx_equipments_org_code,priority:2,where:deleted_at IS NULL"`
	Name           string          `gorm:"type:varchar(150);not null"`
	Category       string          `gorm:"type:varchar(100);not null;default:'';index:idx_equipments_category"`
	Brand          string          `gorm:"type:varchar(100);not null;default:''"`
	Model          string          `gorm:"type:varchar(100);not null;default:''"`
	SerialNumber   string          `gorm:"type:varchar(100);not null;default:''"`
	PurchaseDate   *time.Time      `gorm:"type:date"`
	PurchasePrice  int64           `gorm:"type:bigint;not null;default:0"`
	Status         EquipmentStatus `gorm:"type:varchar(30);not null;default:'active';index:idx_equipments_status"`

	Organization *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch       *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Maintenances []Maintenance          `gorm:"foreignKey:EquipmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Equipment.
func (Equipment) TableName() string {
	return "equipments"
}

// IsOperational reports whether the Equipment is active and eligible for normal operational scheduling.
func (e *Equipment) IsOperational() bool {
	return e.Status == EquipmentStatusActive
}

// Validate checks Equipment invariants before persisting.
func (e *Equipment) Validate() error {
	if !e.Status.IsValid() {
		return ErrInvalidEquipmentStatus
	}
	if e.PurchasePrice < 0 {
		return ErrNegativePurchasePrice
	}
	return nil
}

// BeforeSave enforces Equipment invariants on create and update.
func (e *Equipment) BeforeSave(_ *gorm.DB) error {
	if e.Status == "" {
		e.Status = EquipmentStatusActive
	}
	return e.Validate()
}
