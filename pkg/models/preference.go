package models

import (
    "time"
    "gorm.io/datatypes"
)

type UserPreference struct {
    ID        uint           `gorm:"primaryKey"`
    UserID    string         `gorm:"index;not null"`
    Filters   datatypes.JSON `gorm:"type:jsonb"` // Postgres JSONB
    CreatedAt time.Time
    UpdatedAt time.Time
}
