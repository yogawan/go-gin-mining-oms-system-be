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
	// ErrInvalidMaintenanceType is returned when Maintenance.MaintenanceType is not recognized.
	ErrInvalidMaintenanceType = errors.New("invalid maintenance type")
	// ErrInvalidMaintenanceStatus is returned when Maintenance.Status is not recognized.
	ErrInvalidMaintenanceStatus = errors.New("invalid maintenance status")
	// ErrNegativeMaintenanceCost is returned when Maintenance.Cost is negative.
	ErrNegativeMaintenanceCost = errors.New("maintenance cost cannot be negative")
)

// MaintenanceType represents the classification of an Equipment maintenance record.
type MaintenanceType string

const (
	MaintenanceTypePreventive MaintenanceType = "preventive"
	MaintenanceTypeCorrective MaintenanceType = "corrective"
	MaintenanceTypeInspection MaintenanceType = "inspection"
	MaintenanceTypeEmergency  MaintenanceType = "emergency"
)

// IsValid reports whether the MaintenanceType is one of the supported constants.
func (t MaintenanceType) IsValid() bool {
	switch t {
	case MaintenanceTypePreventive,
		MaintenanceTypeCorrective,
		MaintenanceTypeInspection,
		MaintenanceTypeEmergency:
		return true
	default:
		return false
	}
}

// MaintenanceStatus represents the lifecycle state of a Maintenance record.
type MaintenanceStatus string

const (
	MaintenanceStatusScheduled  MaintenanceStatus = "scheduled"
	MaintenanceStatusInProgress MaintenanceStatus = "in_progress"
	MaintenanceStatusCompleted  MaintenanceStatus = "completed"
	MaintenanceStatusCancelled  MaintenanceStatus = "cancelled"
)

// IsValid reports whether the MaintenanceStatus is one of the supported constants.
func (s MaintenanceStatus) IsValid() bool {
	switch s {
	case MaintenanceStatusScheduled,
		MaintenanceStatusInProgress,
		MaintenanceStatusCompleted,
		MaintenanceStatusCancelled:
		return true
	default:
		return false
	}
}

// Maintenance represents a scheduled or completed maintenance work record for an Equipment.
type Maintenance struct {
	database.BaseModel

	OrganizationID    uuid.UUID         `gorm:"type:uuid;not null;index:idx_maintenances_organization_id;uniqueIndex:idx_maintenances_org_number,priority:1,where:deleted_at IS NULL"`
	EquipmentID       uuid.UUID         `gorm:"type:uuid;not null;index:idx_maintenances_equipment_id"`
	MaintenanceNumber string            `gorm:"type:varchar(50);not null;uniqueIndex:idx_maintenances_org_number,priority:2,where:deleted_at IS NULL"`
	MaintenanceType   MaintenanceType   `gorm:"type:varchar(30);not null;index:idx_maintenances_type"`
	ScheduledDate     time.Time         `gorm:"type:date;not null;index:idx_maintenances_scheduled_date"`
	CompletedDate     *time.Time        `gorm:"type:date"`
	Cost              int64             `gorm:"type:bigint;not null;default:0"`
	Status            MaintenanceStatus `gorm:"type:varchar(30);not null;default:'scheduled';index:idx_maintenances_status"`
	Description       string            `gorm:"type:text;not null;default:''"`
	Notes             string            `gorm:"type:text;not null;default:''"`

	Organization *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Equipment    *Equipment             `gorm:"foreignKey:EquipmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Maintenance.
func (Maintenance) TableName() string {
	return "maintenances"
}

// Validate checks Maintenance invariants before persisting.
func (m *Maintenance) Validate() error {
	if !m.MaintenanceType.IsValid() {
		return ErrInvalidMaintenanceType
	}
	if !m.Status.IsValid() {
		return ErrInvalidMaintenanceStatus
	}
	if m.Cost < 0 {
		return ErrNegativeMaintenanceCost
	}
	return nil
}

// BeforeSave enforces Maintenance invariants on create and update.
func (m *Maintenance) BeforeSave(_ *gorm.DB) error {
	if m.Status == "" {
		m.Status = MaintenanceStatusScheduled
	}
	return m.Validate()
}
