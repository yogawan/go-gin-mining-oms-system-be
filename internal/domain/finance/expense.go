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
	// ErrInvalidExpenseStatus is returned when Expense.Status is not recognized.
	ErrInvalidExpenseStatus = errors.New("invalid expense status")
	// ErrInvalidExpenseAmount is returned when Expense.Amount is not positive.
	ErrInvalidExpenseAmount = errors.New("expense amount must be greater than zero")
)

// ExpenseStatus represents the lifecycle state of an Expense transaction.
type ExpenseStatus string

const (
	ExpenseStatusDraft     ExpenseStatus = "draft"
	ExpenseStatusPending   ExpenseStatus = "pending"
	ExpenseStatusApproved  ExpenseStatus = "approved"
	ExpenseStatusRejected  ExpenseStatus = "rejected"
	ExpenseStatusPaid      ExpenseStatus = "paid"
	ExpenseStatusCancelled ExpenseStatus = "cancelled"
)

// IsValid reports whether the ExpenseStatus is one of the supported constants.
func (s ExpenseStatus) IsValid() bool {
	switch s {
	case ExpenseStatusDraft,
		ExpenseStatusPending,
		ExpenseStatusApproved,
		ExpenseStatusRejected,
		ExpenseStatusPaid,
		ExpenseStatusCancelled:
		return true
	default:
		return false
	}
}

// Expense represents an operational or administrative expenditure record for a Branch.
// Amount is stored as int64 in the smallest currency unit (e.g., Rupiah).
type Expense struct {
	database.BaseModel

	OrganizationID uuid.UUID     `gorm:"type:uuid;not null;index:idx_expenses_organization_id;uniqueIndex:idx_expenses_org_number,priority:1,where:deleted_at IS NULL"`
	BranchID       uuid.UUID     `gorm:"type:uuid;not null;index:idx_expenses_branch_id"`
	ExpenseNumber  string        `gorm:"type:varchar(50);not null;uniqueIndex:idx_expenses_org_number,priority:2,where:deleted_at IS NULL"`
	Category       string        `gorm:"type:varchar(100);not null;index:idx_expenses_category"`
	Amount         int64         `gorm:"type:bigint;not null"`
	ExpenseDate    time.Time     `gorm:"type:date;not null;index:idx_expenses_date"`
	Description    string        `gorm:"type:text;not null;default:''"`
	Status         ExpenseStatus `gorm:"type:varchar(30);not null;default:'pending';index:idx_expenses_status"`
	CreatedBy      uuid.UUID     `gorm:"type:uuid;not null;index:idx_expenses_created_by"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch        *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	CreatedByUser *identity.User         `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Expense.
func (Expense) TableName() string {
	return "expenses"
}

// IsEditable reports whether the Expense can be modified directly before finalization.
func (e *Expense) IsEditable() bool {
	return e.Status == ExpenseStatusDraft || e.Status == ExpenseStatusPending
}

// IsFinal reports whether the Expense has reached a finalized state requiring a correction workflow.
func (e *Expense) IsFinal() bool {
	return e.Status == ExpenseStatusApproved ||
		e.Status == ExpenseStatusPaid ||
		e.Status == ExpenseStatusRejected ||
		e.Status == ExpenseStatusCancelled
}

// Validate checks Expense invariants before persisting.
func (e *Expense) Validate() error {
	if !e.Status.IsValid() {
		return ErrInvalidExpenseStatus
	}
	if e.Amount <= 0 {
		return ErrInvalidExpenseAmount
	}
	return nil
}

// BeforeSave enforces Expense invariants on create and update.
func (e *Expense) BeforeSave(_ *gorm.DB) error {
	if e.Status == "" {
		e.Status = ExpenseStatusPending
	}
	return e.Validate()
}
