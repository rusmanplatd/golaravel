package models

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"gorm.io/gorm"
)

// EmailVerificationToken represents an email verification token
type EmailVerificationToken struct {
	BaseModel
	Email     string     `json:"email" gorm:"index;not null"`
	Token     string     `json:"token" gorm:"unique;not null"`
	ExpiresAt time.Time  `json:"expires_at" gorm:"not null"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	IsUsed    bool       `json:"is_used" gorm:"default:false"`
	UserID    string     `json:"user_id" gorm:"type:char(26);index"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the EmailVerificationToken model
func (EmailVerificationToken) TableName() string {
	return "email_verification_tokens"
}

// BeforeCreate hook to generate token before creating
func (e *EmailVerificationToken) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate to generate ULID
	if err := e.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Generate secure token if not provided
	if e.Token == "" {
		token, err := generateEmailVerificationToken(32)
		if err != nil {
			return err
		}
		e.Token = token
	}

	// Set expiration time (24 hours from now)
	if e.ExpiresAt.IsZero() {
		e.ExpiresAt = time.Now().Add(24 * time.Hour)
	}

	return nil
}

// IsExpired checks if the token has expired
func (e *EmailVerificationToken) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// IsValid checks if the token is valid (not used and not expired)
func (e *EmailVerificationToken) IsValid() bool {
	return !e.IsUsed && !e.IsExpired()
}

// MarkAsUsed marks the token as used
func (e *EmailVerificationToken) MarkAsUsed() {
	now := time.Now()
	e.UsedAt = &now
	e.IsUsed = true
}

// generateEmailVerificationToken generates a cryptographically secure random token
func generateEmailVerificationToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
