package models

import "time"

type User struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username    string     `gorm:"type:varchar(32);uniqueIndex:uk_username" json:"username"`
	Password    string     `gorm:"type:varchar(128);not null" json:"-"`
	OpenID      string     `gorm:"type:varchar(64);uniqueIndex:uk_openid" json:"openid"`
	UnionID     string     `gorm:"type:varchar(64);default:''" json:"union_id"`
	Nickname    string     `gorm:"type:varchar(64);default:''" json:"nickname"`
	Avatar      string     `gorm:"type:varchar(512);default:''" json:"avatar"`
	Gender      int8       `gorm:"type:tinyint;default:0" json:"gender"`
	Role        int8       `gorm:"type:tinyint;default:0;index:idx_role" json:"role"`
	IsNew       int8       `gorm:"type:tinyint;default:1" json:"is_new"`
	Status      int8       `gorm:"type:tinyint;default:1;index:idx_status" json:"status"`
	LastLoginAt *time.Time `gorm:"type:datetime" json:"last_login_at"`
	CreatedAt   time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
