package models

import "time"

type UserEmbedding struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_id" json:"user_id"`
	Vector       string    `gorm:"type:json;not null" json:"vector"`
	GenrePrefs   string    `gorm:"type:json" json:"genre_prefs"`
	LongTermPrefs string  `gorm:"type:json" json:"long_term_prefs"`
	RecentPrefs string    `gorm:"type:json" json:"recent_prefs"`
	AvgRating   float64   `gorm:"type:decimal(3,1);default:0" json:"avg_rating"`
	RatingCount int       `gorm:"type:int;default:0" json:"rating_count"`
	RatingStd   float64   `gorm:"type:decimal(4,2);default:0" json:"rating_std"`
	ActiveDays  int       `gorm:"type:int;default:0" json:"active_days"`
	ComputedAt time.Time `gorm:"type:datetime;not null" json:"computed_at"`
}

func (UserEmbedding) TableName() string {
	return "user_embeddings"
}