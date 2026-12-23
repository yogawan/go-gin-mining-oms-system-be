// internal/domain/finance/revenue.go
package finance

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type Revenue struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`

    RevenueNumber string    `gorm:"size:50;not null;uniqueIndex"`
    Source        string    `gorm:"size:100;not null"`
    Amount        int64     `gorm:"not null"`
    Description   string    `gorm:"type:text"`
    RevenueDate   time.Time `gorm:"not null"`
    Status        string    `gorm:"size:30;default:confirmed"`
}
