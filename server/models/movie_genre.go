package models

import "time"

type MovieGenre struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	MovieID   uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_movie_genre" json:"movie_id"`
	GenreID   uint     `gorm:"type:int unsigned;not null;uniqueIndex:uk_movie_genre" json:"genre_id"`
	Source    string   `gorm:"type:varchar(16);default:'tmdb'" json:"source"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (MovieGenre) TableName() string {
	return "movie_genres"
}