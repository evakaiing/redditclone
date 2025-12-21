package model

import "time"

type Session struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID    string    `json:"userId" gorm:"type:uuid;not null"`
	Token     string    `gorm:"type:varchar(512);not null"`
	ExpiresAt time.Time `json:"expiresAt" gorm:"not null"`
}
