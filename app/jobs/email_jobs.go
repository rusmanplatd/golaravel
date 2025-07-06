package jobs

import (
	"context"
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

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
	notification := notifications.NewPasswordResetNotification(
		fmt.Sprintf("http://localhost:8080/reset-password?token=%s", j.Token),
		j.User.CreatedAt, // Using created_at as placeholder for expires_at
	)

	// Create notifiable user
	notifiable := &notifications.NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notifiable, notification)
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
	notification := notifications.NewWelcomeNotification(
		j.User.Name,
		"http://localhost:8080/login",
	)

	// Create notifiable user
	notifiable := &notifications.NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notifiable, notification)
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
	notification := notifications.NewNotificationBuilder("email_verification").
		Via("mail").
		WithData("user_name", j.User.Name).
		WithData("verification_url", fmt.Sprintf("http://localhost:8080/verify-email?token=%s", j.Token)).
		Build()

	// Create notifiable user
	notifiable := &notifications.NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notifiable, notification)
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
	notification := notifications.NewNotificationBuilder("password_reset_confirmation").
		Via("mail").
		WithData("user_name", j.User.Name).
		WithData("message", "Your password has been successfully reset.").
		Build()

	// Create notifiable user
	notifiable := &notifications.NotifiableUser{
		ID:       j.User.ID,
		Email:    j.User.Email,
		Channels: []string{"mail"},
	}

	// Send notification
	err := j.notification.Send(ctx, notifiable, notification)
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
