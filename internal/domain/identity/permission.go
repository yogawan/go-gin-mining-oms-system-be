// internal/domain/identity/permission.go
package identity

import "internal/platform/database"

type Permission struct {
    database.BaseModel

    Code        string `gorm:"size:100;not null;uniqueIndex"`
    Name        string `gorm:"size:100;not null"`
    Description string `gorm:"type:text"`
}