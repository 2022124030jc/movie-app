package models

import "time"

type Favorite struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"type:bigint unsigned;not null;index:idx_user_id;uniqueIndex:uk_user_movie,priority:1" json:"user_id"`
	MovieID   uint64    `gorm:"type:bigint unsigned;not null;index:idx_movie_id;uniqueIndex:uk_user_movie,priority:2" json:"movie_id"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (Favorite) TableName() string {
	return "favorites"
}
