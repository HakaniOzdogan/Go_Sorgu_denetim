package models

import "time"

// User, "users" tablosundaki bir satırı temsil eden GORM modelidir.
type User struct {
	ID           int       `gorm:"column:id;primaryKey" json:"id"`
	Username     string    `gorm:"column:username;size:50;unique;not null" json:"username"`
	PasswordHash string    `gorm:"column:password_hash;not null" json:"-"`
	Role         string    `gorm:"column:role;size:20;not null;default:viewer;check:role_chk,role IN ('admin','viewer')" json:"role"`
	CreatedAt    time.Time `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
}

func (User) TableName() string {
	return "users"
}
