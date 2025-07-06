package events

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

// LoginAttempted event is fired when a login attempt is made
type LoginAttempted struct {
	*BaseEvent
	Email     string `json:"email"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	Success   bool   `json:"success"`
}

// NewLoginAttempted creates a new LoginAttempted event
func NewLoginAttempted(email, ipAddress, userAgent string, success bool) *LoginAttempted {
	return &LoginAttempted{
		BaseEvent: NewBaseEvent("auth.login_attempted", map[string]interface{}{
			"email":      email,
			"ip_address": ipAddress,
			"user_agent": userAgent,
			"success":    success,
		}),
		Email:     email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   success,
	}
}

// LoginSuccessful event is fired when a login is successful
type LoginSuccessful struct {
	*BaseEvent
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	UserAgent string       `json:"user_agent"`
	TokenID   string       `json:"token_id"`
}

// NewLoginSuccessful creates a new LoginSuccessful event
func NewLoginSuccessful(user *models.User, ipAddress, userAgent, tokenID string) *LoginSuccessful {
	return &LoginSuccessful{
		BaseEvent: NewBaseEvent("auth.login_successful", map[string]interface{}{
			"user":       user,
			"ip_address": ipAddress,
			"user_agent": userAgent,
			"token_id":   tokenID,
		}),
		User:      user,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		TokenID:   tokenID,
	}
}

// LoginFailed event is fired when a login fails
type LoginFailed struct {
	*BaseEvent
	Email     string `json:"email"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	Reason    string `json:"reason"`
}

// NewLoginFailed creates a new LoginFailed event
func NewLoginFailed(email, ipAddress, userAgent, reason string) *LoginFailed {
	return &LoginFailed{
		BaseEvent: NewBaseEvent("auth.login_failed", map[string]interface{}{
			"email":      email,
			"ip_address": ipAddress,
			"user_agent": userAgent,
			"reason":     reason,
		}),
		Email:     email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Reason:    reason,
	}
}

// LogoutSuccessful event is fired when a logout is successful
type LogoutSuccessful struct {
	*BaseEvent
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	TokenID   string       `json:"token_id"`
}

// NewLogoutSuccessful creates a new LogoutSuccessful event
func NewLogoutSuccessful(user *models.User, ipAddress, tokenID string) *LogoutSuccessful {
	return &LogoutSuccessful{
		BaseEvent: NewBaseEvent("auth.logout_successful", map[string]interface{}{
			"user":       user,
			"ip_address": ipAddress,
			"token_id":   tokenID,
		}),
		User:      user,
		IPAddress: ipAddress,
		TokenID:   tokenID,
	}
}

// TokenRefreshed event is fired when an access token is refreshed
type TokenRefreshed struct {
	*BaseEvent
	User       *models.User `json:"user"`
	OldTokenID string       `json:"old_token_id"`
	NewTokenID string       `json:"new_token_id"`
	IPAddress  string       `json:"ip_address"`
}

// NewTokenRefreshed creates a new TokenRefreshed event
func NewTokenRefreshed(user *models.User, oldTokenID, newTokenID, ipAddress string) *TokenRefreshed {
	return &TokenRefreshed{
		BaseEvent: NewBaseEvent("auth.token_refreshed", map[string]interface{}{
			"user":         user,
			"old_token_id": oldTokenID,
			"new_token_id": newTokenID,
			"ip_address":   ipAddress,
		}),
		User:       user,
		OldTokenID: oldTokenID,
		NewTokenID: newTokenID,
		IPAddress:  ipAddress,
	}
}

// TokenRevoked event is fired when an access token is revoked
type TokenRevoked struct {
	*BaseEvent
	User      *models.User `json:"user"`
	TokenID   string       `json:"token_id"`
	Reason    string       `json:"reason"`
	RevokedBy string       `json:"revoked_by"`
}

// NewTokenRevoked creates a new TokenRevoked event
func NewTokenRevoked(user *models.User, tokenID, reason, revokedBy string) *TokenRevoked {
	return &TokenRevoked{
		BaseEvent: NewBaseEvent("auth.token_revoked", map[string]interface{}{
			"user":       user,
			"token_id":   tokenID,
			"reason":     reason,
			"revoked_by": revokedBy,
		}),
		User:      user,
		TokenID:   tokenID,
		Reason:    reason,
		RevokedBy: revokedBy,
	}
}

// PasswordResetRequested event is fired when a password reset is requested
type PasswordResetRequested struct {
	*BaseEvent
	User      *models.User `json:"user"`
	Token     string       `json:"token"`
	IPAddress string       `json:"ip_address"`
}

// NewPasswordResetRequested creates a new PasswordResetRequested event
func NewPasswordResetRequested(user *models.User, token, ipAddress string) *PasswordResetRequested {
	return &PasswordResetRequested{
		BaseEvent: NewBaseEvent("auth.password_reset_requested", map[string]interface{}{
			"user":       user,
			"token":      token,
			"ip_address": ipAddress,
		}),
		User:      user,
		Token:     token,
		IPAddress: ipAddress,
	}
}

// PasswordResetCompleted event is fired when a password reset is completed
type PasswordResetCompleted struct {
	*BaseEvent
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
}

// NewPasswordResetCompleted creates a new PasswordResetCompleted event
func NewPasswordResetCompleted(user *models.User, ipAddress string) *PasswordResetCompleted {
	return &PasswordResetCompleted{
		BaseEvent: NewBaseEvent("auth.password_reset_completed", map[string]interface{}{
			"user":       user,
			"ip_address": ipAddress,
		}),
		User:      user,
		IPAddress: ipAddress,
	}
}

// EmailVerificationRequested event is fired when email verification is requested
type EmailVerificationRequested struct {
	*BaseEvent
	User  *models.User `json:"user"`
	Token string       `json:"token"`
}

// NewEmailVerificationRequested creates a new EmailVerificationRequested event
func NewEmailVerificationRequested(user *models.User, token string) *EmailVerificationRequested {
	return &EmailVerificationRequested{
		BaseEvent: NewBaseEvent("auth.email_verification_requested", map[string]interface{}{
			"user":  user,
			"token": token,
		}),
		User:  user,
		Token: token,
	}
}

// EmailVerificationCompleted event is fired when email verification is completed
type EmailVerificationCompleted struct {
	*BaseEvent
	User *models.User `json:"user"`
}

// NewEmailVerificationCompleted creates a new EmailVerificationCompleted event
func NewEmailVerificationCompleted(user *models.User) *EmailVerificationCompleted {
	return &EmailVerificationCompleted{
		BaseEvent: NewBaseEvent("auth.email_verification_completed", user),
		User:      user,
	}
}
