package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel provides a reusable UUID primary key, automatic timestamps,
// and soft-delete support for domain entities.
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time      `gorm:"type:timestamptz;not null;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamptz;index"`
}

// BeforeCreate ensures a UUID is generated before inserting a new record.
func (m *BaseModel) BeforeCreate(_ *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}
