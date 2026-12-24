package workflow

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrInvalidApprovalStatus is returned when Approval.Status is not recognized.
	ErrInvalidApprovalStatus = errors.New("invalid approval status")
	// ErrEmptyReferenceType is returned when Approval.ReferenceType is blank.
	ErrEmptyReferenceType = errors.New("approval reference type is required")
	// ErrNilReferenceID is returned when Approval.ReferenceID is uuid.Nil.
	ErrNilReferenceID = errors.New("approval reference id is required")
	// ErrApproverRequired is returned when an approved record has no ApprovedBy user.
	ErrApproverRequired = errors.New("approved_by is required when approval status is approved")
)

// ApprovalStatus represents the lifecycle state of an Approval request.
type ApprovalStatus string

const (
	ApprovalStatusPending   ApprovalStatus = "pending"
	ApprovalStatusApproved  ApprovalStatus = "approved"
	ApprovalStatusRejected  ApprovalStatus = "rejected"
	ApprovalStatusCancelled ApprovalStatus = "cancelled"
)

// IsValid reports whether the ApprovalStatus is one of the supported constants.
func (s ApprovalStatus) IsValid() bool {
	switch s {
	case ApprovalStatusPending,
		ApprovalStatusApproved,
		ApprovalStatusRejected,
		ApprovalStatusCancelled:
		return true
	default:
		return false
	}
}

// Approval represents a cross-module approval workflow record tied to a referenced entity.
type Approval struct {
	database.BaseModel

	OrganizationID uuid.UUID      `gorm:"type:uuid;not null;index:idx_approvals_organization_id"`
	ReferenceType  string         `gorm:"type:varchar(50);not null;index:idx_approvals_reference,priority:1"`
	ReferenceID    uuid.UUID      `gorm:"type:uuid;not null;index:idx_approvals_reference,priority:2"`
	RequestedBy    uuid.UUID      `gorm:"type:uuid;not null;index:idx_approvals_requested_by"`
	ApprovedBy     *uuid.UUID     `gorm:"type:uuid;index:idx_approvals_approved_by"`
	Status         ApprovalStatus `gorm:"type:varchar(30);not null;default:'pending';index:idx_approvals_status"`
	RequestedAt    time.Time      `gorm:"type:timestamptz;not null;index:idx_approvals_requested_at"`
	ApprovedAt     *time.Time     `gorm:"type:timestamptz"`
	Notes          string         `gorm:"type:text;not null;default:''"`

	Organization    *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	RequestedByUser *identity.User         `gorm:"foreignKey:RequestedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	ApprovedByUser  *identity.User         `gorm:"foreignKey:ApprovedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// TableName returns the database table name for Approval.
func (Approval) TableName() string {
	return "approvals"
}

// IsPending reports whether the Approval is still awaiting a decision.
func (a *Approval) IsPending() bool {
	return a.Status == ApprovalStatusPending
}

// Validate checks Approval invariants before persisting.
func (a *Approval) Validate() error {
	if !a.Status.IsValid() {
		return ErrInvalidApprovalStatus
	}
	if strings.TrimSpace(a.ReferenceType) == "" {
		return ErrEmptyReferenceType
	}
	if a.ReferenceID == uuid.Nil {
		return ErrNilReferenceID
	}
	if a.Status == ApprovalStatusApproved && (a.ApprovedBy == nil || *a.ApprovedBy == uuid.Nil) {
		return ErrApproverRequired
	}
	return nil
}

// BeforeCreate ensures BaseModel UUID generation and default RequestedAt timestamp.
func (a *Approval) BeforeCreate(tx *gorm.DB) error {
	if err := a.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}
	if a.RequestedAt.IsZero() {
		a.RequestedAt = time.Now().UTC()
	}
	return nil
}

// BeforeSave enforces Approval invariants on create and update.
func (a *Approval) BeforeSave(_ *gorm.DB) error {
	if a.Status == "" {
		a.Status = ApprovalStatusPending
	}
	return a.Validate()
}
