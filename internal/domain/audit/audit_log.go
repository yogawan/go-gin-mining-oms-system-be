// internal/domain/audit/audit_log.go
package audit

import (
    "github.com/google/uuid"
    "internal/platform/database"
)

type AuditLog struct {
    database.BaseModel

    OrganizationID uuid.UUID `gorm:"type:uuid;not null;index"`
    UserID         *uuid.UUID `gorm:"type:uuid;index"`

    Action        string `gorm:"size:100;not null"`
    Resource      string `gorm:"size:100;not null"`
    ResourceID    string `gorm:"size:100;index"`
    IPAddress     string `gorm:"size:45"`
    UserAgent     string `gorm:"type:text"`
    Changes       string `gorm:"type:jsonb"`
}
