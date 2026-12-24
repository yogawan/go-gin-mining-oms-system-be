package audit

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-gin-mining-oms-system-be/internal/domain/identity"
)

var (
	// ErrAuditLogImmutable is returned when attempting to update or delete an append-only AuditLog.
	ErrAuditLogImmutable = errors.New("audit log is append-only and cannot be modified or deleted")
	// ErrEmptyAuditAction is returned when AuditLog.Action is blank.
	ErrEmptyAuditAction = errors.New("audit log action is required")
	// ErrEmptyAuditModule is returned when AuditLog.Module is blank.
	ErrEmptyAuditModule = errors.New("audit log module is required")
	// ErrEmptyAuditEntityType is returned when AuditLog.EntityType is blank.
	ErrEmptyAuditEntityType = errors.New("audit log entity type is required")
	// ErrNilAuditEntityID is returned when AuditLog.EntityID is uuid.Nil.
	ErrNilAuditEntityID = errors.New("audit log entity id is required")
	// ErrInvalidAuditJSON is returned when OldValues or NewValues contains invalid JSON.
	ErrInvalidAuditJSON = errors.New("audit log snapshot must be valid JSON")
)

// JSONB represents a PostgreSQL JSONB column value backed by raw JSON bytes.
type JSONB json.RawMessage

// Value implements driver.Valuer for PostgreSQL JSONB persistence.
func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	if !json.Valid(j) {
		return nil, ErrInvalidAuditJSON
	}
	return string(j), nil
}

// Scan implements sql.Scanner for reading PostgreSQL JSONB values.
func (j *JSONB) Scan(value any) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		if len(v) == 0 {
			*j = nil
			return nil
		}
		cp := make([]byte, len(v))
		copy(cp, v)
		*j = JSONB(cp)
		return nil
	case string:
		if v == "" {
			*j = nil
			return nil
		}
		*j = JSONB([]byte(v))
		return nil
	default:
		return fmt.Errorf("audit.JSONB: unsupported scan type %T", value)
	}
}

// MarshalJSON implements json.Marshaler.
func (j JSONB) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (j *JSONB) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("audit.JSONB: UnmarshalJSON on nil pointer")
	}
	*j = append((*j)[0:0], data...)
	return nil
}

// GormDataType tells GORM to treat JSONB as PostgreSQL jsonb.
func (JSONB) GormDataType() string {
	return "jsonb"
}

// AuditLog records an immutable, append-only audit trail entry for system activity.
// It intentionally does not embed BaseModel because audit logs have no UpdatedAt or soft-delete DeletedAt.
type AuditLog struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID  `gorm:"type:uuid;not null;index:idx_audit_logs_organization_id"`
	UserID         *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_user_id"`
	Action         string     `gorm:"type:varchar(100);not null;index:idx_audit_logs_action"`
	Module         string     `gorm:"type:varchar(100);not null;index:idx_audit_logs_module"`
	EntityType     string     `gorm:"type:varchar(100);not null;index:idx_audit_logs_entity,priority:1"`
	EntityID       uuid.UUID  `gorm:"type:uuid;not null;index:idx_audit_logs_entity,priority:2"`
	OldValues      JSONB      `gorm:"type:jsonb"`
	NewValues      JSONB      `gorm:"type:jsonb"`
	IPAddress      string     `gorm:"type:varchar(45);not null;default:''"`
	UserAgent      string     `gorm:"type:text;not null;default:''"`
	CreatedAt      time.Time  `gorm:"type:timestamptz;not null;autoCreateTime;index:idx_audit_logs_created_at"`

	Organization *identity.Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	User         *identity.User         `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// TableName returns the database table name for AuditLog.
func (AuditLog) TableName() string {
	return "audit_logs"
}

// Validate checks AuditLog invariants before persisting.
func (a *AuditLog) Validate() error {
	if strings.TrimSpace(a.Action) == "" {
		return ErrEmptyAuditAction
	}
	if strings.TrimSpace(a.Module) == "" {
		return ErrEmptyAuditModule
	}
	if strings.TrimSpace(a.EntityType) == "" {
		return ErrEmptyAuditEntityType
	}
	if a.EntityID == uuid.Nil {
		return ErrNilAuditEntityID
	}
	if len(a.OldValues) > 0 && !json.Valid(a.OldValues) {
		return ErrInvalidAuditJSON
	}
	if len(a.NewValues) > 0 && !json.Valid(a.NewValues) {
		return ErrInvalidAuditJSON
	}
	return nil
}

// BeforeCreate generates a UUID if missing and validates AuditLog fields.
func (a *AuditLog) BeforeCreate(_ *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return a.Validate()
}

// BeforeUpdate prevents mutating append-only AuditLog records.
func (a *AuditLog) BeforeUpdate(_ *gorm.DB) error {
	return ErrAuditLogImmutable
}

// BeforeDelete prevents deleting append-only AuditLog records.
func (a *AuditLog) BeforeDelete(_ *gorm.DB) error {
	return ErrAuditLogImmutable
}

var sensitiveAuditKeys = map[string]struct{}{
	"password":      {},
	"password_hash": {},
	"passwordhash":  {},
	"secret":        {},
	"token":         {},
	"access_token":  {},
	"refresh_token": {},
}

// SanitizeSnapshot removes sensitive fields (such as password hashes or tokens)
// and marshals the remaining map into JSONB for audit storage.
func SanitizeSnapshot(values map[string]any) (JSONB, error) {
	if len(values) == 0 {
		return nil, nil
	}
	sanitized := sanitizeMap(values)
	raw, err := json.Marshal(sanitized)
	if err != nil {
		return nil, err
	}
	return JSONB(raw), nil
}

func sanitizeMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if _, sensitive := sensitiveAuditKeys[strings.ToLower(k)]; sensitive {
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			out[k] = sanitizeMap(nested)
			continue
		}
		out[k] = v
	}
	return out
}
