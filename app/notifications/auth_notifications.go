package notifications

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/notifications"
)

// generateNotificationID generates a unique notification ID
func generateNotificationID() string {
	return ulid.Make().String()
}

// UserWelcomeNotification sends a welcome message to new users
type UserWelcomeNotification struct {
	notifications.BaseNotification
	User     *models.User `json:"user"`
	LoginURL string       `json:"login_url"`
}

// NewUserWelcomeNotification creates a new welcome notification
func NewUserWelcomeNotification(user *models.User, loginURL string) *UserWelcomeNotification {
	return &UserWelcomeNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       generateNotificationID(),
			Type:     "user_welcome",
			Channels: []string{"mail", "database"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"login_url":  loginURL,
			},
		},
		User:     user,
		LoginURL: loginURL,
	}
}

// ToMail converts the notification to a mail message
func (n *UserWelcomeNotification) ToMail() (*notifications.MailMessage, error) {
	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  fmt.Sprintf("Welcome to our platform, %s!", n.User.Name),
		Template: "welcome",
		Data: map[string]interface{}{
			"user_name": n.User.Name,
			"login_url": n.LoginURL,
		},
	}, nil
}

// ToDatabase converts the notification to database data
func (n *UserWelcomeNotification) ToDatabase() (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":      n.ID,
		"type":    n.Type,
		"title":   "Welcome!",
		"message": fmt.Sprintf("Welcome to our platform, %s!", n.User.Name),
		"data":    n.Data,
	}, nil
}

// UserPasswordResetNotification sends password reset instructions
type UserPasswordResetNotification struct {
	notifications.BaseNotification
	User      *models.User `json:"user"`
	Token     string       `json:"token"`
	ResetURL  string       `json:"reset_url"`
	ExpiresAt time.Time    `json:"expires_at"`
}

// NewUserPasswordResetNotification creates a new password reset notification
func NewUserPasswordResetNotification(user *models.User, token, resetURL string, expiresAt time.Time) *UserPasswordResetNotification {
	return &UserPasswordResetNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_password_reset",
			Channels: []string{"mail"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"token":      token,
				"reset_url":  resetURL,
				"expires_at": expiresAt,
			},
		},
		User:      user,
		Token:     token,
		ResetURL:  resetURL,
		ExpiresAt: expiresAt,
	}
}

// ToMail converts the notification to a mail message
func (n *UserPasswordResetNotification) ToMail() (*notifications.MailMessage, error) {
	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  "Reset Your Password",
		Template: "password_reset",
		Data: map[string]interface{}{
			"user_name":  n.User.Name,
			"reset_url":  n.ResetURL,
			"expires_at": n.ExpiresAt.Format("January 2, 2006 at 3:04 PM"),
		},
	}, nil
}

// UserEmailVerificationNotification sends email verification instructions
type UserEmailVerificationNotification struct {
	notifications.BaseNotification
	User            *models.User `json:"user"`
	Token           string       `json:"token"`
	VerificationURL string       `json:"verification_url"`
}

// NewUserEmailVerificationNotification creates a new email verification notification
func NewUserEmailVerificationNotification(user *models.User, token, verificationURL string) *UserEmailVerificationNotification {
	return &UserEmailVerificationNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_email_verification",
			Channels: []string{"mail"},
			Data: map[string]interface{}{
				"user_name":        user.Name,
				"user_email":       user.Email,
				"token":            token,
				"verification_url": verificationURL,
			},
		},
		User:            user,
		Token:           token,
		VerificationURL: verificationURL,
	}
}

// ToMail converts the notification to a mail message
func (n *UserEmailVerificationNotification) ToMail() (*notifications.MailMessage, error) {
	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  "Verify Your Email Address",
		Template: "email_verification",
		Data: map[string]interface{}{
			"user_name":        n.User.Name,
			"verification_url": n.VerificationURL,
		},
	}, nil
}

// UserPasswordChangeNotification notifies users when their password is changed
type UserPasswordChangeNotification struct {
	notifications.BaseNotification
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	IsReset   bool         `json:"is_reset"`
}

// NewUserPasswordChangeNotification creates a new password change notification
func NewUserPasswordChangeNotification(user *models.User, ipAddress string, isReset bool) *UserPasswordChangeNotification {
	return &UserPasswordChangeNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_password_change",
			Channels: []string{"mail", "database"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"ip_address": ipAddress,
				"is_reset":   isReset,
				"timestamp":  time.Now(),
			},
		},
		User:      user,
		IPAddress: ipAddress,
		IsReset:   isReset,
	}
}

// ToMail converts the notification to a mail message
func (n *UserPasswordChangeNotification) ToMail() (*notifications.MailMessage, error) {
	subject := "Password Changed"
	if n.IsReset {
		subject = "Password Reset Successfully"
	}

	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  subject,
		Template: "password_change",
		Data: map[string]interface{}{
			"user_name":  n.User.Name,
			"ip_address": n.IPAddress,
			"is_reset":   n.IsReset,
			"timestamp":  time.Now().Format("January 2, 2006 at 3:04 PM"),
		},
	}, nil
}

// ToDatabase converts the notification to database data
func (n *UserPasswordChangeNotification) ToDatabase() (map[string]interface{}, error) {
	title := "Password Changed"
	message := fmt.Sprintf("Your password was changed from IP address %s", n.IPAddress)

	if n.IsReset {
		title = "Password Reset"
		message = fmt.Sprintf("Your password was reset from IP address %s", n.IPAddress)
	}

	return map[string]interface{}{
		"id":      n.ID,
		"type":    n.Type,
		"title":   title,
		"message": message,
		"data":    n.Data,
	}, nil
}

// UserLoginNotification notifies users about login activity
type UserLoginNotification struct {
	notifications.BaseNotification
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	UserAgent string       `json:"user_agent"`
	Success   bool         `json:"success"`
}

// NewUserLoginNotification creates a new login notification
func NewUserLoginNotification(user *models.User, ipAddress, userAgent string, success bool) *UserLoginNotification {
	return &UserLoginNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_login",
			Channels: []string{"database"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"ip_address": ipAddress,
				"user_agent": userAgent,
				"success":    success,
				"timestamp":  time.Now(),
			},
		},
		User:      user,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   success,
	}
}

// ToDatabase converts the notification to database data
func (n *UserLoginNotification) ToDatabase() (map[string]interface{}, error) {
	title := "Login Successful"
	message := fmt.Sprintf("Successful login from IP address %s", n.IPAddress)

	if !n.Success {
		title = "Login Failed"
		message = fmt.Sprintf("Failed login attempt from IP address %s", n.IPAddress)
	}

	return map[string]interface{}{
		"id":      n.ID,
		"type":    n.Type,
		"title":   title,
		"message": message,
		"data":    n.Data,
	}, nil
}

// UserAccountLockNotification notifies users when their account is locked
type UserAccountLockNotification struct {
	notifications.BaseNotification
	User      *models.User `json:"user"`
	Reason    string       `json:"reason"`
	IPAddress string       `json:"ip_address"`
}

// NewUserAccountLockNotification creates a new account lock notification
func NewUserAccountLockNotification(user *models.User, reason, ipAddress string) *UserAccountLockNotification {
	return &UserAccountLockNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_account_lock",
			Channels: []string{"mail", "database"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"reason":     reason,
				"ip_address": ipAddress,
				"timestamp":  time.Now(),
			},
		},
		User:      user,
		Reason:    reason,
		IPAddress: ipAddress,
	}
}

// ToMail converts the notification to a mail message
func (n *UserAccountLockNotification) ToMail() (*notifications.MailMessage, error) {
	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  "Account Security Alert - Account Locked",
		Template: "account_lock",
		Data: map[string]interface{}{
			"user_name":  n.User.Name,
			"reason":     n.Reason,
			"ip_address": n.IPAddress,
			"timestamp":  time.Now().Format("January 2, 2006 at 3:04 PM"),
		},
		Priority: "high",
	}, nil
}

// ToDatabase converts the notification to database data
func (n *UserAccountLockNotification) ToDatabase() (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":      n.ID,
		"type":    n.Type,
		"title":   "Account Locked",
		"message": fmt.Sprintf("Your account has been locked due to: %s", n.Reason),
		"data":    n.Data,
	}, nil
}

// UserRoleChangeNotification notifies users when their role changes
type UserRoleChangeNotification struct {
	notifications.BaseNotification
	User      *models.User `json:"user"`
	OldRole   *models.Role `json:"old_role"`
	NewRole   *models.Role `json:"new_role"`
	ChangedBy string       `json:"changed_by"`
}

// NewUserRoleChangeNotification creates a new role change notification
func NewUserRoleChangeNotification(user *models.User, oldRole, newRole *models.Role, changedBy string) *UserRoleChangeNotification {
	return &UserRoleChangeNotification{
		BaseNotification: notifications.BaseNotification{
			ID:       notifications.GenerateNotificationID(),
			Type:     "user_role_change",
			Channels: []string{"mail", "database"},
			Data: map[string]interface{}{
				"user_name":  user.Name,
				"user_email": user.Email,
				"old_role":   oldRole.Name,
				"new_role":   newRole.Name,
				"changed_by": changedBy,
				"timestamp":  time.Now(),
			},
		},
		User:      user,
		OldRole:   oldRole,
		NewRole:   newRole,
		ChangedBy: changedBy,
	}
}

// ToMail converts the notification to a mail message
func (n *UserRoleChangeNotification) ToMail() (*notifications.MailMessage, error) {
	return &notifications.MailMessage{
		To:       []string{n.User.Email},
		Subject:  "Your Role Has Been Updated",
		Template: "role_change",
		Data: map[string]interface{}{
			"user_name":  n.User.Name,
			"old_role":   n.OldRole.Name,
			"new_role":   n.NewRole.Name,
			"changed_by": n.ChangedBy,
			"timestamp":  time.Now().Format("January 2, 2006 at 3:04 PM"),
		},
	}, nil
}

// ToDatabase converts the notification to database data
func (n *UserRoleChangeNotification) ToDatabase() (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":      n.ID,
		"type":    n.Type,
		"title":   "Role Updated",
		"message": fmt.Sprintf("Your role has been changed from %s to %s", n.OldRole.Name, n.NewRole.Name),
		"data":    n.Data,
	}, nil
}
