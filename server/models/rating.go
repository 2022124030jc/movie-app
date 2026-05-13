package models

import "time"

type Rating struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"type:bigint unsigned;not null;index:idx_user_id;uniqueIndex:uk_user_movie,priority:1" json:"user_id"`
	MovieID   uint64    `gorm:"type:bigint unsigned;not null;index:idx_movie_id;uniqueIndex:uk_user_movie,priority:2" json:"movie_id"`
	Score     float64   `gorm:"type:decimal(2,1);not null" json:"score"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (Rating) TableName() string {
	return "ratings"
}
