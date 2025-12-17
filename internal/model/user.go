package model

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"uniqueIndex;size:100"`
	Password  string
	CreatedAt time.Time
}
