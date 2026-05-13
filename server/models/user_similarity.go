package models

import "time"

type UserSimilarity struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair" json:"user_id"`
	SimilarUserID uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair" json:"similar_user_id"`
	Similarity    float64   `gorm:"type:decimal(6,5);not null" json:"similarity"`
	CommonCount  int       `gorm:"type:int;default:0" json:"common_count"`
	ComputedAt   time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"computed_at"`
}

func (UserSimilarity) TableName() string {
	return "user_similarities"
}