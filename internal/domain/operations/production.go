package operations

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
	"go-gin-mining-oms-system-be/internal/domain/inventory"
	"go-gin-mining-oms-system-be/internal/platform/database"
)

var (
	// ErrInvalidProductionStatus is returned when Production.Status is not recognized.
	ErrInvalidProductionStatus = errors.New("invalid production status")
	// ErrInvalidTargetQuantity is returned when Production.TargetQuantity is not positive.
	ErrInvalidTargetQuantity = errors.New("production target quantity must be greater than zero")
	// ErrNegativeActualQuantity is returned when Production.ActualQuantity is negative.
	ErrNegativeActualQuantity = errors.New("production actual quantity cannot be negative")
)

// ProductionStatus represents the lifecycle state of a Production record.
type ProductionStatus string

const (
	ProductionStatusPlanned    ProductionStatus = "planned"
	ProductionStatusInProgress ProductionStatus = "in_progress"
	ProductionStatusCompleted  ProductionStatus = "completed"
	ProductionStatusCancelled  ProductionStatus = "cancelled"
)

// IsValid reports whether the ProductionStatus is one of the supported constants.
func (s ProductionStatus) IsValid() bool {
	switch s {
	case ProductionStatusPlanned,
		ProductionStatusInProgress,
		ProductionStatusCompleted,
		ProductionStatusCancelled:
		return true
	default:
		return false
	}
}

// Production represents a mining production batch/output record for a Branch and Product.
type Production struct {
	database.BaseModel

	OrganizationID   uuid.UUID        `gorm:"type:uuid;not null;index:idx_productions_organization_id;uniqueIndex:idx_productions_org_number,priority:1,where:deleted_at IS NULL"`
	BranchID         uuid.UUID        `gorm:"type:uuid;not null;index:idx_productions_branch_id"`
	ProductionNumber string           `gorm:"type:varchar(50);not null;uniqueIndex:idx_productions_org_number,priority:2,where:deleted_at IS NULL"`
	ProductID        uuid.UUID        `gorm:"type:uuid;not null;index:idx_productions_product_id"`
	ProductionDate   time.Time        `gorm:"type:date;not null;index:idx_productions_date"`
	TargetQuantity   decimal.Decimal  `gorm:"type:numeric(18,4);not null"`
	ActualQuantity   decimal.Decimal  `gorm:"type:numeric(18,4);not null;default:0"`
	Unit             string           `gorm:"type:varchar(30);not null"`
	Status           ProductionStatus `gorm:"type:varchar(30);not null;default:'planned';index:idx_productions_status"`
	Notes            string           `gorm:"type:text;not null;default:''"`
	CreatedBy        uuid.UUID        `gorm:"type:uuid;not null;index:idx_productions_created_by"`

	Organization  *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Branch        *identity.Branch       `gorm:"foreignKey:BranchID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Product       *inventory.Product     `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	CreatedByUser *identity.User         `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

// TableName returns the database table name for Production.
func (Production) TableName() string {
	return "productions"
}

// Variance returns ActualQuantity minus TargetQuantity.
func (p *Production) Variance() decimal.Decimal {
	return p.ActualQuantity.Sub(p.TargetQuantity)
}

// Validate checks Production invariants before persisting.
func (p *Production) Validate() error {
	if !p.Status.IsValid() {
		return ErrInvalidProductionStatus
	}
	if !p.TargetQuantity.IsPositive() {
		return ErrInvalidTargetQuantity
	}
	if p.ActualQuantity.IsNegative() {
		return ErrNegativeActualQuantity
	}
	return nil
}

// BeforeSave enforces Production invariants on create and update.
func (p *Production) BeforeSave(_ *gorm.DB) error {
	if p.Status == "" {
		p.Status = ProductionStatusPlanned
	}
	return p.Validate()
}
