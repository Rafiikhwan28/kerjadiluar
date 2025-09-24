package repository

import (
	"time"
)

type Role struct {
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"unique;not null"`
}

type User struct {
	ID           string `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string `gorm:"unique;not null"`
	PasswordHash string `gorm:"not null"`
	FullName     string
	RoleID       int
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Profile struct {
	ID        string `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    string `gorm:"type:uuid;unique"`
	Phone     string
	Bio       string
	Location  string
	Company   string
	CreatedAt time.Time
	UpdatedAt time.Time
}
