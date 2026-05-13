package models

import "time"

type Movie struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TmdbID         int       `gorm:"type:int;default:0;uniqueIndex:uk_tmdb_id" json:"tmdb_id"`
	Title          string    `gorm:"type:varchar(256);not null;index:idx_title,length:64" json:"title"`
	OriginalTitle  string    `gorm:"type:varchar(256);default:''" json:"original_title"`
	Overview       string    `gorm:"type:text" json:"overview"`
	PosterPath     string    `gorm:"type:varchar(512);default:''" json:"poster_path"`
	BackdropPath   string    `gorm:"type:varchar(512);default:''" json:"backdrop_path"`
	ReleaseDate    *time.Time `gorm:"type:date;index:idx_release_date" json:"release_date"`
	Runtime        int       `gorm:"type:int;default:0" json:"runtime"`
	VoteAverage    float64   `gorm:"type:decimal(3,1);default:0.0" json:"vote_average"`
	VoteCount      int       `gorm:"type:int;default:0" json:"vote_count"`
	Popularity     float64   `gorm:"type:decimal(10,2);default:0.00;index:idx_popularity" json:"popularity"`
	LocalRating    float64   `gorm:"type:decimal(3,1);default:0.0;index:idx_local_rating" json:"local_rating"`
	LocalRateCount int       `gorm:"type:int;default:0" json:"local_rate_count"`
	FavoriteCount  int       `gorm:"type:int;default:0" json:"favorite_count"`
	CommentCount   int       `gorm:"type:int;default:0" json:"comment_count"`
	IsHot          int8      `gorm:"type:tinyint;default:0;index:idx_is_hot" json:"is_hot"`
	Status         int8      `gorm:"type:tinyint;default:1;index:idx_status" json:"status"`
	CreatedAt      time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt      time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (Movie) TableName() string {
	return "movies"
}
