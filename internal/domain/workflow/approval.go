// internal/domain/workflow/approval.go
package workflow

import (
    "time"

    "github.com/google/uuid"
    "internal/platform/database"
)

type ApprovalRequest struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    RequestedBy    uuid.UUID `gorm:"type:uuid;not null;index"`
    ApprovedBy     *uuid.UUID `gorm:"type:uuid"`

    ReferenceType string `gorm:"size:50;not null"`
    ReferenceID   uuid.UUID `gorm:"type:uuid;not null;index"`

    Status      string `gorm:"size:30;not null;default:pending"`
    Description string `gorm:"type:text"`
    RequestedAt time.Time
    ApprovedAt  *time.Time
}
