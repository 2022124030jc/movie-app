package models

import "time"

type Genre struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TmdbID    int       `gorm:"type:int;default:0;index:idx_tmdb_id" json:"tmdb_id"`
	Name      string    `gorm:"type:varchar(32);not null;uniqueIndex:uk_name" json:"name"`
	NameEn    string    `gorm:"type:varchar(64);default:''" json:"name_en"`
	Icon      string    `gorm:"type:varchar(64);default:''" json:"icon"`
	SortOrder int       `gorm:"type:int;default:0" json:"sort_order"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (Genre) TableName() string {
	return "genres"
}
