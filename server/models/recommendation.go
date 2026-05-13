package models

import "time"

type Recommendation struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_movie" json:"user_id"`
	MovieID     uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_movie" json:"movie_id"`
	Score       float64   `gorm:"type:decimal(8,5);not null" json:"score"`
	Source      string    `gorm:"type:varchar(32);default:'cf'" json:"source"`
	SourceDetail string    `gorm:"type:varchar(32);default:''" json:"source_detail"`
	Reason     string    `gorm:"type:varchar(256);default:''" json:"reason"`
	ComputedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"computed_at"`
}

func (Recommendation) TableName() string {
	return "recommendations"
}