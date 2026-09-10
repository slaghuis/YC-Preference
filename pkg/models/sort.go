package models

import (
    "time"
)

type UserSortOrder struct {
    ID        uint           `gorm:"primaryKey"`
    UserID    string         `gorm:"index;not null"`
    SortOrder string
    CreatedAt time.Time
    UpdatedAt time.Time
}
