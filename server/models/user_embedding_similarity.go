package models

import "time"

type UserEmbeddingSimilarity struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair_emb" json:"user_id"`
	SimilarUserID uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair_emb" json:"similar_user_id"`
	Similarity    float64   `gorm:"type:decimal(6,5);not null" json:"similarity"`
	CommonGenres int       `gorm:"type:int;default:0" json:"common_genres"`
	ComputedAt   time.Time `gorm:"type:datetime;not null" json:"computed_at"`
}

func (UserEmbeddingSimilarity) TableName() string {
	return "user_embedding_similarities"
}