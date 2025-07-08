package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// PasswordServiceInterface defines password-related operations
type PasswordServiceInterface interface {
	HashPassword(password string) (string, error)
	VerifyPassword(hashedPassword, password string) bool
	GenerateSecureToken(length int) (string, error)
	IsValidPasswordHash(hash string) bool
}

// PasswordService implements password operations using bcrypt
type PasswordService struct {
	cost int
}

// NewPasswordService creates a new password service instance
func NewPasswordService() PasswordServiceInterface {
	return &PasswordService{
		cost: bcrypt.DefaultCost, // Cost 10 is the default and provides good security
	}
}

// NewPasswordServiceWithCost creates a password service with custom bcrypt cost
func NewPasswordServiceWithCost(cost int) PasswordServiceInterface {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	return &PasswordService{
		cost: cost,
	}
}

// HashPassword hashes a password using bcrypt
func (ps *PasswordService) HashPassword(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), ps.cost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	return string(hashedBytes), nil
}

// VerifyPassword verifies a password against its hash using constant-time comparison
func (ps *PasswordService) VerifyPassword(hashedPassword, password string) bool {
	if hashedPassword == "" || password == "" {
		return false
	}

	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// GenerateSecureToken generates a cryptographically secure random token
func (ps *PasswordService) GenerateSecureToken(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("token length must be positive")
	}

	// Generate random bytes
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random token: %w", err)
	}

	// Convert to hex string (doubles the length)
	return hex.EncodeToString(bytes), nil
}

// IsValidPasswordHash checks if a string is a valid bcrypt hash
func (ps *PasswordService) IsValidPasswordHash(hash string) bool {
	if hash == "" {
		return false
	}

	// Try to extract cost from hash to validate format
	_, err := bcrypt.Cost([]byte(hash))
	return err == nil
}

// SecureCompare performs constant-time comparison of two strings
func SecureCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// GeneratePasswordResetToken generates a secure token for password reset
func GeneratePasswordResetToken() (string, error) {
	service := NewPasswordService()
	return service.GenerateSecureToken(32) // 64 character hex string
}

// GenerateEmailVerificationToken generates a secure token for email verification
func GenerateEmailVerificationToken() (string, error) {
	service := NewPasswordService()
	return service.GenerateSecureToken(32) // 64 character hex string
}

// ValidatePasswordStrength validates password strength (basic implementation)
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	if len(password) > 128 {
		return fmt.Errorf("password must be less than 128 characters long")
	}

	// Check for at least one digit, one lowercase, one uppercase
	hasDigit := false
	hasLower := false
	hasUpper := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case char >= '0' && char <= '9':
			hasDigit = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 33 && char <= 126 && !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'z') && !(char >= 'A' && char <= 'Z'):
			hasSpecial = true
		}
	}

	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}

	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}

	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// IsCommonPassword checks if a password is in a list of common passwords
func IsCommonPassword(password string) bool {
	// List of most common passwords - in a real implementation,
	// this would be loaded from a file or database
	commonPasswords := map[string]bool{
		"password":    true,
		"123456":      true,
		"password123": true,
		"admin":       true,
		"qwerty":      true,
		"letmein":     true,
		"welcome":     true,
		"monkey":      true,
		"1234567890":  true,
		"abc123":      true,
	}

	return commonPasswords[password]
}
