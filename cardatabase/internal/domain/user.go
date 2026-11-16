package domain

import "github.com/google/uuid"

type User struct {
	ID       uuid.UUID `gorm:"primaryKey"`
	Username string    `gorm:"unique;not null"`
	Password string    `gorm:"not null"`
	Role     string    `gorm:"not null"`
}

type AccountCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
