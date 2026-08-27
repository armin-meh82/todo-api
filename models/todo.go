package models

import "time"

type Todo struct {
	ID          uint      `gorm:"primaryKey"`
	Title       string    `gorm:"not null"`
	Description string
	Completed   bool

	UserID uint
	User   User

	CreatedAt time.Time
	UpdatedAt time.Time
}