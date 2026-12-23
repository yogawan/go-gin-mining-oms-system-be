// internal/domain/asset/maintenance.go
package asset

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type MaintenanceWorkOrder struct {
    database.BaseModel

    EquipmentID uuid.UUID `gorm:"type:uuid;not null;index"`

    WorkOrderNumber string    `gorm:"size:50;not null;uniqueIndex"`
    Type            string    `gorm:"size:30;not null"`
    Description     string    `gorm:"type:text"`
    ScheduledAt     *time.Time
    CompletedAt     *time.Time
    Cost            int64     `gorm:"not null;default:0"`
    Status          string    `gorm:"size:30;not null;default:scheduled"`
}
