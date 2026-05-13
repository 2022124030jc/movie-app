package models

import "time"

type Comment struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"type:bigint unsigned;not null;index:idx_user_id" json:"user_id"`
	MovieID   uint64    `gorm:"type:bigint unsigned;not null;index:idx_movie_id" json:"movie_id"`
	ParentID  uint64    `gorm:"type:bigint unsigned;default:0" json:"parent_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Status    int8      `gorm:"type:tinyint;default:1;index:idx_status" json:"status"`
	LikeCount int       `gorm:"type:int;default:0" json:"like_count"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (Comment) TableName() string {
	return "comments"
}
