package responses

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// AuthResponse represents a successful authentication response
type AuthResponse struct {
	AccessToken  string   `json:"access_token"`
	TokenType    string   `json:"token_type"`
	ExpiresIn    int      `json:"expires_in"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	Scope        string   `json:"scope,omitempty"`
	User         UserData `json:"user"`
}

// UserData represents user data in responses
type UserData struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Avatar          string     `json:"avatar,omitempty"`
	IsActive        bool       `json:"is_active"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	Roles           []RoleData `json:"roles,omitempty"`
}

// RoleData represents role data in responses
type RoleData struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	GuardName   string           `json:"guard_name"`
	Permissions []PermissionData `json:"permissions,omitempty"`
}

// PermissionData represents permission data in responses
type PermissionData struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	GuardName string `json:"guard_name"`
}

// RegisterResponse represents a successful registration response
type RegisterResponse struct {
	Message string   `json:"message"`
	User    UserData `json:"user"`
}

// LoginResponse represents a successful login response
type LoginResponse struct {
	Message string       `json:"message"`
	Auth    AuthResponse `json:"auth"`
}

// ForgotPasswordResponse represents a successful forgot password response
type ForgotPasswordResponse struct {
	Message string `json:"message"`
}

// ResetPasswordResponse represents a successful password reset response
type ResetPasswordResponse struct {
	Message string `json:"message"`
}

// ChangePasswordResponse represents a successful password change response
type ChangePasswordResponse struct {
	Message string `json:"message"`
}

// VerifyEmailResponse represents a successful email verification response
type VerifyEmailResponse struct {
	Message string `json:"message"`
}

// ResendVerificationResponse represents a successful resend verification response
type ResendVerificationResponse struct {
	Message string `json:"message"`
}

// ProfileResponse represents a profile response
type ProfileResponse struct {
	User UserData `json:"user"`
}

// UpdateProfileResponse represents a successful profile update response
type UpdateProfileResponse struct {
	Message string   `json:"message"`
	User    UserData `json:"user"`
}

// RefreshTokenResponse represents a successful token refresh response
type RefreshTokenResponse struct {
	Message string       `json:"message"`
	Auth    AuthResponse `json:"auth"`
}

// LogoutResponse represents a successful logout response
type LogoutResponse struct {
	Message string `json:"message"`
}

// ToUserData converts a User model to UserData response
func ToUserData(user *models.User) UserData {
	userData := UserData{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: user.EmailVerifiedAt,
		Avatar:          user.Avatar,
		IsActive:        user.IsActive,
		LastLoginAt:     user.LastLoginAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}

	// Convert roles if present
	if len(user.Roles) > 0 {
		userData.Roles = make([]RoleData, len(user.Roles))
		for i, role := range user.Roles {
			userData.Roles[i] = RoleData{
				ID:        role.ID,
				Name:      role.Name,
				GuardName: role.GuardName,
			}

			// Convert permissions if present
			if len(role.Permissions) > 0 {
				userData.Roles[i].Permissions = make([]PermissionData, len(role.Permissions))
				for j, perm := range role.Permissions {
					userData.Roles[i].Permissions[j] = PermissionData{
						ID:        perm.ID,
						Name:      perm.Name,
						GuardName: perm.GuardName,
					}
				}
			}
		}
	}

	return userData
}
