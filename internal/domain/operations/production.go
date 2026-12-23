// internal/domain/operations/production.go
package operations

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type ProductionBatch struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`

    BatchNumber string    `gorm:"size:50;not null;uniqueIndex"`
    ProductID   uuid.UUID `gorm:"type:uuid;not null;index"`
    PlannedQty  int64     `gorm:"not null"`
    ActualQty   int64     `gorm:"not null;default:0"`
    StartedAt   *time.Time
    CompletedAt *time.Time
    Status      string    `gorm:"size:30;not null;default:planned"`
    Notes       string    `gorm:"type:text"`
}
