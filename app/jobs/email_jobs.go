package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	appNotifications "github.com/rusman-plat-d/golaravel/app/notifications"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// NotifiableUser represents a user that can receive notifications
type NotifiableUser struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Channels []string `json:"channels"`
}

// GetID returns the user ID
func (u *NotifiableUser) GetID() string {
	return u.ID
}

// GetRouteFor returns the route for a specific channel
func (u *NotifiableUser) GetRouteFor(channel string) string {
	switch channel {
	case "mail":
		return u.Email
	default:
		return ""
	}
}

// GetPreferences returns user preferences
func (u *NotifiableUser) GetPreferences() map[string]interface{} {
	return map[string]interface{}{}
}

// IsChannelEnabled checks if a channel is enabled for the user
func (u *NotifiableUser) IsChannelEnabled(channel string) bool {
	for _, c := range u.Channels {
		if c == channel {
			return true
		}
	}
	return false
}

// IsInQuietHours checks if the user is in quiet hours
func (u *NotifiableUser) IsInQuietHours() bool {
	return false
}

// SendPasswordResetEmailJob handles sending password reset emails
type SendPasswordResetEmailJob struct {
	queue.BaseJob
	User         *models.User `json:"user"`
	Token        string       `json:"token"`
	logger       logger.Logger
	notification *notifications.NotificationManager
}

// NewSendPasswordResetEmailJob creates a new password reset email job
func NewSendPasswordResetEmailJob(user *models.User, token string, logger logger.Logger, notification *notifications.NotificationManager) *SendPasswordResetEmailJob {
	return &SendPasswordResetEmailJob{
		BaseJob: queue.BaseJob{
			Name:       "send_password_reset_email",
			Queue:      "emails",
			MaxRetries: 3,
		},
		User:         user,
		Token:        token,
		logger:       logger,
		notification: notification,
	}
}

// Handle executes the job
func (j *SendPasswordResetEmailJob) Handle(ctx context.Context) error {
	j.logger.Info(fmt.Sprintf("Sending password reset email to user: %s (%s)", j.User.Name, j.User.Email))

	// Create password reset notification
	resetURL := fmt.Sprintf("http://localhost:8080/reset-password?token=%s", j.Token)
	expiresAt := time.Now().Add(24 * time.Hour) // 24 hours from now
	notification := appNotifications.NewUserPasswordResetNotification(j.User, j.Token, resetURL, expiresAt)

	// Create notifiable user
	notifiable := &NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notification, notifiable)
	if err != nil {
		j.logger.Error(fmt.Sprintf("Failed to send password reset email: %v", err))
		return err
	}

	j.logger.Info(fmt.Sprintf("Password reset email sent successfully to: %s", j.User.Email))
	return nil
}

// Failed handles job failure
func (j *SendPasswordResetEmailJob) Failed(ctx context.Context, err error) error {
	j.logger.Error(fmt.Sprintf("Password reset email job failed for user %s: %v", j.User.Email, err))
	return j.BaseJob.Failed(ctx, err)
}

// SendWelcomeEmailJob handles sending welcome emails
type SendWelcomeEmailJob struct {
	queue.BaseJob
	User         *models.User `json:"user"`
	logger       logger.Logger
	notification *notifications.NotificationManager
}

// NewSendWelcomeEmailJob creates a new welcome email job
func NewSendWelcomeEmailJob(user *models.User, logger logger.Logger, notification *notifications.NotificationManager) *SendWelcomeEmailJob {
	return &SendWelcomeEmailJob{
		BaseJob: queue.BaseJob{
			Name:       "send_welcome_email",
			Queue:      "emails",
			MaxRetries: 3,
		},
		User:         user,
		logger:       logger,
		notification: notification,
	}
}

// Handle executes the job
func (j *SendWelcomeEmailJob) Handle(ctx context.Context) error {
	j.logger.Info(fmt.Sprintf("Sending welcome email to user: %s (%s)", j.User.Name, j.User.Email))

	// Create welcome notification
	loginURL := "http://localhost:8080/login"
	notification := appNotifications.NewUserWelcomeNotification(j.User, loginURL)

	// Create notifiable user
	notifiable := &NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notification, notifiable)
	if err != nil {
		j.logger.Error(fmt.Sprintf("Failed to send welcome email: %v", err))
		return err
	}

	j.logger.Info(fmt.Sprintf("Welcome email sent successfully to: %s", j.User.Email))
	return nil
}

// Failed handles job failure
func (j *SendWelcomeEmailJob) Failed(ctx context.Context, err error) error {
	j.logger.Error(fmt.Sprintf("Welcome email job failed for user %s: %v", j.User.Email, err))
	return j.BaseJob.Failed(ctx, err)
}

// SendEmailVerificationJob handles sending email verification emails
type SendEmailVerificationJob struct {
	queue.BaseJob
	User         *models.User `json:"user"`
	Token        string       `json:"token"`
	logger       logger.Logger
	notification *notifications.NotificationManager
}

// NewSendEmailVerificationJob creates a new email verification job
func NewSendEmailVerificationJob(user *models.User, token string, logger logger.Logger, notification *notifications.NotificationManager) *SendEmailVerificationJob {
	return &SendEmailVerificationJob{
		BaseJob: queue.BaseJob{
			Name:       "send_email_verification",
			Queue:      "emails",
			MaxRetries: 3,
		},
		User:         user,
		Token:        token,
		logger:       logger,
		notification: notification,
	}
}

// Handle executes the job
func (j *SendEmailVerificationJob) Handle(ctx context.Context) error {
	j.logger.Info(fmt.Sprintf("Sending email verification to user: %s (%s)", j.User.Name, j.User.Email))

	// Create email verification notification
	verificationURL := fmt.Sprintf("http://localhost:8080/verify-email?token=%s", j.Token)
	notification := appNotifications.NewUserEmailVerificationNotification(j.User, j.Token, verificationURL)

	// Create notifiable user
	notifiable := &NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notification, notifiable)
	if err != nil {
		j.logger.Error(fmt.Sprintf("Failed to send email verification: %v", err))
		return err
	}

	j.logger.Info(fmt.Sprintf("Email verification sent successfully to: %s", j.User.Email))
	return nil
}

// Failed handles job failure
func (j *SendEmailVerificationJob) Failed(ctx context.Context, err error) error {
	j.logger.Error(fmt.Sprintf("Email verification job failed for user %s: %v", j.User.Email, err))
	return j.BaseJob.Failed(ctx, err)
}

// SendPasswordResetConfirmationJob handles sending password reset confirmation emails
type SendPasswordResetConfirmationJob struct {
	queue.BaseJob
	User         *models.User `json:"user"`
	logger       logger.Logger
	notification *notifications.NotificationManager
}

// NewSendPasswordResetConfirmationJob creates a new password reset confirmation job
func NewSendPasswordResetConfirmationJob(user *models.User, logger logger.Logger, notification *notifications.NotificationManager) *SendPasswordResetConfirmationJob {
	return &SendPasswordResetConfirmationJob{
		BaseJob: queue.BaseJob{
			Name:       "send_password_reset_confirmation",
			Queue:      "emails",
			MaxRetries: 3,
		},
		User:         user,
		logger:       logger,
		notification: notification,
	}
}

// Handle executes the job
func (j *SendPasswordResetConfirmationJob) Handle(ctx context.Context) error {
	j.logger.Info(fmt.Sprintf("Sending password reset confirmation to user: %s (%s)", j.User.Name, j.User.Email))

	// Create password reset confirmation notification
	notification := appNotifications.NewUserPasswordChangeNotification(j.User, "127.0.0.1", true)

	// Create notifiable user
	notifiable := &NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notification, notifiable)
	if err != nil {
		j.logger.Error(fmt.Sprintf("Failed to send password reset confirmation: %v", err))
		return err
	}

	j.logger.Info(fmt.Sprintf("Password reset confirmation sent successfully to: %s", j.User.Email))
	return nil
}

// Failed handles job failure
func (j *SendPasswordResetConfirmationJob) Failed(ctx context.Context, err error) error {
	j.logger.Error(fmt.Sprintf("Password reset confirmation job failed for user %s: %v", j.User.Email, err))
	return j.BaseJob.Failed(ctx, err)
}
