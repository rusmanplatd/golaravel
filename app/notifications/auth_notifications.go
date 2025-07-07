package notifications

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/notifications"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// generateNotificationID generates a unique notification ID
func generateNotificationID() string {
	return ulid.Make().String()
}

// UserWelcomeNotification sends a welcome message to new users
type UserWelcomeNotification struct {
	*notifications.BaseNotification
	User     *models.User `json:"user"`
	LoginURL string       `json:"login_url"`
}

// NewUserWelcomeNotification creates a new welcome notification
func NewUserWelcomeNotification(user *models.User, loginURL string) *UserWelcomeNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"login_url":  loginURL,
	}

	return &UserWelcomeNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_welcome",
			fmt.Sprintf("Welcome to our platform, %s!", user.Name),
			fmt.Sprintf("Welcome to our platform, %s!", user.Name),
			data,
			[]string{"mail", "database"},
			0,
			false,
			0,
		),
		User:     user,
		LoginURL: loginURL,
	}
}

// ToMail converts the notification to a mail message
func (n *UserWelcomeNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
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
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   "Welcome!",
		"message": fmt.Sprintf("Welcome to our platform, %s!", n.User.Name),
		"data":    n.GetData(),
	}, nil
}

// UserPasswordResetNotification sends password reset instructions
type UserPasswordResetNotification struct {
	*notifications.BaseNotification
	User      *models.User `json:"user"`
	Token     string       `json:"token"`
	ResetURL  string       `json:"reset_url"`
	ExpiresAt time.Time    `json:"expires_at"`
}

// NewUserPasswordResetNotification creates a new password reset notification
func NewUserPasswordResetNotification(user *models.User, token, resetURL string, expiresAt time.Time) *UserPasswordResetNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"token":      token,
		"reset_url":  resetURL,
		"expires_at": expiresAt,
	}

	return &UserPasswordResetNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_password_reset",
			"Reset Your Password",
			"You have requested a password reset. Please use the link provided to reset your password.",
			data,
			[]string{"mail"},
			0,
			false,
			0,
		),
		User:      user,
		Token:     token,
		ResetURL:  resetURL,
		ExpiresAt: expiresAt,
	}
}

// ToMail converts the notification to a mail message
func (n *UserPasswordResetNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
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
	*notifications.BaseNotification
	User            *models.User `json:"user"`
	Token           string       `json:"token"`
	VerificationURL string       `json:"verification_url"`
}

// NewUserEmailVerificationNotification creates a new email verification notification
func NewUserEmailVerificationNotification(user *models.User, token, verificationURL string) *UserEmailVerificationNotification {
	data := map[string]interface{}{
		"user_name":        user.Name,
		"user_email":       user.Email,
		"token":            token,
		"verification_url": verificationURL,
	}

	return &UserEmailVerificationNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_email_verification",
			"Verify Your Email Address",
			"Please verify your email address to complete your registration.",
			data,
			[]string{"mail"},
			0,
			false,
			0,
		),
		User:            user,
		Token:           token,
		VerificationURL: verificationURL,
	}
}

// ToMail converts the notification to a mail message
func (n *UserEmailVerificationNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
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
	*notifications.BaseNotification
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	IsReset   bool         `json:"is_reset"`
}

// NewUserPasswordChangeNotification creates a new password change notification
func NewUserPasswordChangeNotification(user *models.User, ipAddress string, isReset bool) *UserPasswordChangeNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"ip_address": ipAddress,
		"is_reset":   isReset,
		"timestamp":  time.Now(),
	}

	title := "Password Changed"
	message := "Your password has been successfully changed."
	if isReset {
		title = "Password Reset Successfully"
		message = "Your password has been reset successfully."
	}

	return &UserPasswordChangeNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_password_change",
			title,
			message,
			data,
			[]string{"mail", "database"},
			0,
			false,
			0,
		),
		User:      user,
		IPAddress: ipAddress,
		IsReset:   isReset,
	}
}

// ToMail converts the notification to a mail message
func (n *UserPasswordChangeNotification) ToMail() (*channels.MailMessage, error) {
	subject := "Password Changed"
	if n.IsReset {
		subject = "Password Reset Successfully"
	}

	return &channels.MailMessage{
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
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   title,
		"message": message,
		"data":    n.GetData(),
	}, nil
}

// UserLoginNotification notifies users about login activity
type UserLoginNotification struct {
	*notifications.BaseNotification
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	UserAgent string       `json:"user_agent"`
	Success   bool         `json:"success"`
}

// NewUserLoginNotification creates a new login notification
func NewUserLoginNotification(user *models.User, ipAddress, userAgent string, success bool) *UserLoginNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"ip_address": ipAddress,
		"user_agent": userAgent,
		"success":    success,
		"timestamp":  time.Now(),
	}

	return &UserLoginNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_login",
			"Login Successful",
			fmt.Sprintf("Successful login from IP address %s", ipAddress),
			data,
			[]string{"database"},
			0,
			false,
			0,
		),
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
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   title,
		"message": message,
		"data":    n.GetData(),
	}, nil
}

// UserAccountLockNotification notifies users when their account is locked
type UserAccountLockNotification struct {
	*notifications.BaseNotification
	User      *models.User `json:"user"`
	Reason    string       `json:"reason"`
	IPAddress string       `json:"ip_address"`
}

// NewUserAccountLockNotification creates a new account lock notification
func NewUserAccountLockNotification(user *models.User, reason, ipAddress string) *UserAccountLockNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"reason":     reason,
		"ip_address": ipAddress,
		"timestamp":  time.Now(),
	}

	return &UserAccountLockNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_account_lock",
			"Account Security Alert - Account Locked",
			fmt.Sprintf("Your account has been locked due to: %s", reason),
			data,
			[]string{"mail", "database"},
			0,
			false,
			0,
		),
		User:      user,
		Reason:    reason,
		IPAddress: ipAddress,
	}
}

// ToMail converts the notification to a mail message
func (n *UserAccountLockNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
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
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   "Account Locked",
		"message": fmt.Sprintf("Your account has been locked due to: %s", n.Reason),
		"data":    n.GetData(),
	}, nil
}

// UserRoleChangeNotification notifies users when their role changes
type UserRoleChangeNotification struct {
	*notifications.BaseNotification
	User      *models.User `json:"user"`
	OldRole   *models.Role `json:"old_role"`
	NewRole   *models.Role `json:"new_role"`
	ChangedBy string       `json:"changed_by"`
}

// NewUserRoleChangeNotification creates a new role change notification
func NewUserRoleChangeNotification(user *models.User, oldRole, newRole *models.Role, changedBy string) *UserRoleChangeNotification {
	data := map[string]interface{}{
		"user_name":  user.Name,
		"user_email": user.Email,
		"old_role":   oldRole.Name,
		"new_role":   newRole.Name,
		"changed_by": changedBy,
		"timestamp":  time.Now(),
	}

	return &UserRoleChangeNotification{
		BaseNotification: notifications.NewBaseNotification(
			generateNotificationID(),
			"user_role_change",
			"Your Role Has Been Updated",
			fmt.Sprintf("Your role has been changed from %s to %s", oldRole.Name, newRole.Name),
			data,
			[]string{"mail", "database"},
			0,
			false,
			0,
		),
		User:      user,
		OldRole:   oldRole,
		NewRole:   newRole,
		ChangedBy: changedBy,
	}
}

// ToMail converts the notification to a mail message
func (n *UserRoleChangeNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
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
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   "Role Updated",
		"message": fmt.Sprintf("Your role has been changed from %s to %s", n.OldRole.Name, n.NewRole.Name),
		"data":    n.GetData(),
	}, nil
}
