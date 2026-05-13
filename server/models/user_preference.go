package models

import "time"

type UserPreference struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_genre" json:"user_id"`
	GenreID   uint      `gorm:"type:int unsigned;not null;uniqueIndex:uk_user_genre" json:"genre_id"`
	Weight   float64   `gorm:"type:decimal(3,2);default:1.00" json:"weight"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (UserPreference) TableName() string {
	return "user_preferences"
}