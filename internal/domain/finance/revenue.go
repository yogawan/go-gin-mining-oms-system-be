package finance

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrInvalidRevenueStatus is returned when Revenue.Status is not recognized.
	ErrInvalidRevenueStatus = errors.New("invalid revenue status")
	// ErrInvalidRevenueAmount is returned when Revenue.Amount is not positive.
	ErrInvalidRevenueAmount = errors.New("revenue amount must be greater than zero")
)

// RevenueStatus represents the lifecycle state of a Revenue transaction.
type RevenueStatus string

const (
	RevenueStatusDraft     RevenueStatus = "draft"
	RevenueStatusPending   RevenueStatus = "pending"
	RevenueStatusConfirmed RevenueStatus = "confirmed"
	RevenueStatusRejected  RevenueStatus = "rejected"
	RevenueStatusCancelled RevenueStatus = "cancelled"
)

// IsValid reports whether the RevenueStatus is one of the supported constants.
func (s RevenueStatus) IsValid() bool {
	switch s {
	case RevenueStatusDraft,
		RevenueStatusPending,
		RevenueStatusConfirmed,
		RevenueStatusRejected,
		RevenueStatusCancelled:
		return true
	default:
		return false
	}
}

// Revenue represents an income/sales transaction record for a Branch.
// Amount is stored as int64 in the smallest currency unit (e.g., Rupiah).
type Revenue struct {
	database.BaseModel

	OrganizationID uuid.UUID     `gorm:"type:uuid;not null;index:idx_revenues_organization_id;uniqueIndex:idx_revenues_org_number,priority:1,where:deleted_at IS NULL"`
	BranchID       uuid.UUID     `gorm:"type:uuid;not null;index:idx_revenues_branch_id"`
	RevenueNumber  string        `gorm:"type:varchar(50);not null;uniqueIndex:idx_revenues_org_number,priority:2,where:deleted_at IS NULL"`
	Category       string        `gorm:"type:varchar(100);not null;index:idx_revenues_category"`
	Amount         int64         `gorm:"type:bigint;not null"`
	RevenueDate    time.Time     `gorm:"type:date;not null;index:idx_revenues_date"`
	Description    string        `gorm:"type:text;not null;default:''"`
	Status         RevenueStatus `gorm:"type:varchar(30);not null;default:'pending';index:idx_revenues_status"`
	CreatedBy      uuid.UUID     `gorm:"type:uuid;not null;index:idx_revenues_created_by"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch        *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	CreatedByUser *identity.User         `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Revenue.
func (Revenue) TableName() string {
	return "revenues"
}

// IsEditable reports whether the Revenue can be modified directly before finalization.
func (r *Revenue) IsEditable() bool {
	return r.Status == RevenueStatusDraft || r.Status == RevenueStatusPending
}

// IsFinal reports whether the Revenue has reached a finalized state requiring a correction workflow.
func (r *Revenue) IsFinal() bool {
	return r.Status == RevenueStatusConfirmed ||
		r.Status == RevenueStatusRejected ||
		r.Status == RevenueStatusCancelled
}

// Validate checks Revenue invariants before persisting.
func (r *Revenue) Validate() error {
	if !r.Status.IsValid() {
		return ErrInvalidRevenueStatus
	}
	if r.Amount <= 0 {
		return ErrInvalidRevenueAmount
	}
	return nil
}

// BeforeSave enforces Revenue invariants on create and update.
func (r *Revenue) BeforeSave(_ *gorm.DB) error {
	if r.Status == "" {
		r.Status = RevenueStatusPending
	}
	return r.Validate()
}
