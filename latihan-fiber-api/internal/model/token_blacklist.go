package model

import "time"

// TokenBlacklist menyimpan token yang sudah dicabut.
type TokenBlacklist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TokenHash string    `gorm:"size:64;uniqueIndex" json:"-"`
	ExpiresAt time.Time `json:"kedaluwarsa_pada"`
	CreatedAt time.Time `json:"dibuat_pada"`
}
