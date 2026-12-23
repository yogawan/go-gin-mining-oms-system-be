// internal/domain/finance/expense.go
package finance

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type Expense struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    BranchID       uuid.UUID `gorm:"type:uuid;not null;index"`

    ExpenseNumber string    `gorm:"size:50;not null;uniqueIndex"`
    Category      string    `gorm:"size:100;not null"`
    Amount        int64     `gorm:"not null"`
    Description   string    `gorm:"type:text"`
    ExpenseDate   time.Time `gorm:"not null"`
    Status        string    `gorm:"size:30;default:pending"`
}
