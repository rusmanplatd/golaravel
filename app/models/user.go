package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	BaseModel
	Name            string     `json:"name" gorm:"not null" validate:"required,min=2,max=100"`
	Email           string     `json:"email" gorm:"unique;not null" validate:"required,email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	Password        string     `json:"-" gorm:"not null" validate:"required,min=8"`
	RememberToken   string     `json:"-" gorm:"type:varchar(100)"`
	Avatar          string     `json:"avatar,omitempty"`
	IsActive        bool       `json:"is_active" gorm:"default:true"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	
	// Relationships
	Roles []Role `json:"roles,omitempty" gorm:"many2many:user_roles;"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook to hash password before creating user
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate to generate ULID
	if err := u.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}
	
	// Hash password if it's not already hashed
	if len(u.Password) > 0 && !u.isPasswordHashed() {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	
	return nil
}

// BeforeUpdate hook to hash password before updating user
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Hash password if it's changed and not already hashed
	if len(u.Password) > 0 && !u.isPasswordHashed() {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	
	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// SetPassword sets a new password for the user
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// IsEmailVerified checks if the user's email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

// MarkEmailAsVerified marks the user's email as verified
func (u *User) MarkEmailAsVerified() {
	now := time.Now()
	u.EmailVerifiedAt = &now
}

// UpdateLastLogin updates the user's last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(permissionName string) bool {
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Name == permissionName {
				return true
			}
		}
	}
	return false
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	return u.Name
}

// GetDisplayName returns the user's display name (name or email)
func (u *User) GetDisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.Email
}

// isPasswordHashed checks if the password is already hashed
func (u *User) isPasswordHashed() bool {
	// bcrypt hashes always start with $2a$, $2b$, or $2y$
	return len(u.Password) == 60 && u.Password[0] == '$'
} 