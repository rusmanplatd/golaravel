package listeners

import (
	"context"
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// AuthEventListeners handles authentication-related events
type AuthEventListeners struct {
	logger          logger.Logger
	activityLogger  activity.ActivityLoggerInterface
	notificationMgr *notifications.NotificationManager
	queueManager    *queue.QueueManager
}

// NewAuthEventListeners creates a new AuthEventListeners instance
func NewAuthEventListeners(
	logger logger.Logger,
	activityLogger activity.ActivityLoggerInterface,
	notificationMgr *notifications.NotificationManager,
	queueManager *queue.QueueManager,
) *AuthEventListeners {
	return &AuthEventListeners{
		logger:          logger,
		activityLogger:  activityLogger,
		notificationMgr: notificationMgr,
		queueManager:    queueManager,
	}
}

// HandleLoginAttempted handles login attempt events
func (l *AuthEventListeners) HandleLoginAttempted(ctx context.Context, event *events.LoginAttempted) error {
	// Log the login attempt
	l.logger.Info(fmt.Sprintf("Login attempt for email: %s, Success: %t, IP: %s",
		event.Email, event.Success, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("Login attempt").
		WithProperties(map[string]interface{}{
			"email":      event.Email,
			"ip_address": event.IPAddress,
			"user_agent": event.UserAgent,
			"success":    event.Success,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log login attempt activity: %v", err))
	}

	return nil
}

// HandleLoginSuccessful handles successful login events
func (l *AuthEventListeners) HandleLoginSuccessful(ctx context.Context, event *events.LoginSuccessful) error {
	// Log successful login
	l.logger.Info(fmt.Sprintf("Successful login for user: %s (%s) from IP: %s",
		event.User.Name, event.User.Email, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("User logged in").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"ip_address": event.IPAddress,
			"user_agent": event.UserAgent,
			"token_id":   event.TokenID,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log successful login activity: %v", err))
	}

	// Update user's last login
	go l.updateLastLogin(event.User, event.IPAddress)

	return nil
}

// HandleLoginFailed handles failed login events
func (l *AuthEventListeners) HandleLoginFailed(ctx context.Context, event *events.LoginFailed) error {
	// Log failed login
	l.logger.Warn(fmt.Sprintf("Failed login attempt for email: %s, Reason: %s, IP: %s",
		event.Email, event.Reason, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("Login failed").
		WithProperties(map[string]interface{}{
			"email":      event.Email,
			"ip_address": event.IPAddress,
			"user_agent": event.UserAgent,
			"reason":     event.Reason,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log failed login activity: %v", err))
	}

	// Check for brute force attempts
	go l.checkBruteForceAttempts(event.Email, event.IPAddress)

	return nil
}

// HandleLogoutSuccessful handles successful logout events
func (l *AuthEventListeners) HandleLogoutSuccessful(ctx context.Context, event *events.LogoutSuccessful) error {
	// Log successful logout
	l.logger.Info(fmt.Sprintf("User logged out: %s (%s) from IP: %s",
		event.User.Name, event.User.Email, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("User logged out").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"ip_address": event.IPAddress,
			"token_id":   event.TokenID,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log logout activity: %v", err))
	}

	return nil
}

// HandleTokenRefreshed handles token refresh events
func (l *AuthEventListeners) HandleTokenRefreshed(ctx context.Context, event *events.TokenRefreshed) error {
	// Log token refresh
	l.logger.Info(fmt.Sprintf("Token refreshed for user: %s (%s) from IP: %s",
		event.User.Name, event.User.Email, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("Access token refreshed").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"old_token_id": event.OldTokenID,
			"new_token_id": event.NewTokenID,
			"ip_address":   event.IPAddress,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log token refresh activity: %v", err))
	}

	return nil
}

// HandleTokenRevoked handles token revocation events
func (l *AuthEventListeners) HandleTokenRevoked(ctx context.Context, event *events.TokenRevoked) error {
	// Log token revocation
	l.logger.Info(fmt.Sprintf("Token revoked for user: %s (%s), Reason: %s, Revoked by: %s",
		event.User.Name, event.User.Email, event.Reason, event.RevokedBy))

	// Create activity log entry
	err := l.activityLogger.Log("Access token revoked").
		PerformOn(event.User).
		WithProperties(map[string]interface{}{
			"token_id":   event.TokenID,
			"reason":     event.Reason,
			"revoked_by": event.RevokedBy,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log token revocation activity: %v", err))
	}

	return nil
}

// HandlePasswordResetRequested handles password reset request events
func (l *AuthEventListeners) HandlePasswordResetRequested(ctx context.Context, event *events.PasswordResetRequested) error {
	// Log password reset request
	l.logger.Info(fmt.Sprintf("Password reset requested for user: %s (%s) from IP: %s",
		event.User.Name, event.User.Email, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("Password reset requested").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"ip_address": event.IPAddress,
			"token":      event.Token,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log password reset request activity: %v", err))
	}

	// Send password reset email
	go l.sendPasswordResetEmail(event.User, event.Token)

	return nil
}

// HandlePasswordResetCompleted handles password reset completion events
func (l *AuthEventListeners) HandlePasswordResetCompleted(ctx context.Context, event *events.PasswordResetCompleted) error {
	// Log password reset completion
	l.logger.Info(fmt.Sprintf("Password reset completed for user: %s (%s) from IP: %s",
		event.User.Name, event.User.Email, event.IPAddress))

	// Create activity log entry
	err := l.activityLogger.Log("Password reset completed").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"ip_address": event.IPAddress,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log password reset completion activity: %v", err))
	}

	// Send password reset confirmation email
	go l.sendPasswordResetConfirmationEmail(event.User)

	return nil
}

// HandleEmailVerificationRequested handles email verification request events
func (l *AuthEventListeners) HandleEmailVerificationRequested(ctx context.Context, event *events.EmailVerificationRequested) error {
	// Log email verification request
	l.logger.Info(fmt.Sprintf("Email verification requested for user: %s (%s)",
		event.User.Name, event.User.Email))

	// Create activity log entry
	err := l.activityLogger.Log("Email verification requested").
		PerformOn(event.User).
		CausedBy(event.User).
		WithProperties(map[string]interface{}{
			"token": event.Token,
		}).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log email verification request activity: %v", err))
	}

	// Send verification email
	go l.sendEmailVerificationEmail(event.User, event.Token)

	return nil
}

// HandleEmailVerificationCompleted handles email verification completion events
func (l *AuthEventListeners) HandleEmailVerificationCompleted(ctx context.Context, event *events.EmailVerificationCompleted) error {
	// Log email verification completion
	l.logger.Info(fmt.Sprintf("Email verification completed for user: %s (%s)",
		event.User.Name, event.User.Email))

	// Create activity log entry
	err := l.activityLogger.Log("Email verification completed").
		PerformOn(event.User).
		CausedBy(event.User).
		InLog("auth").
		Save()

	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to log email verification completion activity: %v", err))
	}

	// Send welcome email
	go l.sendWelcomeEmail(event.User)

	return nil
}

// Helper methods

func (l *AuthEventListeners) updateLastLogin(user *models.User, ipAddress string) {
	// This would typically update the user's last login timestamp and IP
	// Implementation depends on your user repository
	l.logger.Debug(fmt.Sprintf("Updating last login for user: %s, IP: %s", user.ID, ipAddress))
}

func (l *AuthEventListeners) checkBruteForceAttempts(email, ipAddress string) {
	// This would check for brute force attempts and potentially block the IP
	// Implementation depends on your security requirements
	l.logger.Debug(fmt.Sprintf("Checking brute force attempts for email: %s, IP: %s", email, ipAddress))
}

func (l *AuthEventListeners) sendPasswordResetEmail(user *models.User, token string) {
	// Queue password reset email
	job := queue.NewFunctionJob("send_password_reset_email", map[string]interface{}{
		"type":  "password_reset",
		"user":  user,
		"token": token,
	}, func(ctx context.Context, payload interface{}) error {
		// Implementation would send the actual email
		return nil
	})

	err := l.queueManager.Default().Push(context.Background(), job)
	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to queue password reset email: %v", err))
	}
}

func (l *AuthEventListeners) sendPasswordResetConfirmationEmail(user *models.User) {
	// Queue password reset confirmation email
	job := queue.NewFunctionJob("send_password_reset_confirmation_email", map[string]interface{}{
		"type": "password_reset_confirmation",
		"user": user,
	}, func(ctx context.Context, payload interface{}) error {
		// Implementation would send the actual email
		return nil
	})

	err := l.queueManager.Default().Push(context.Background(), job)
	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to queue password reset confirmation email: %v", err))
	}
}

func (l *AuthEventListeners) sendEmailVerificationEmail(user *models.User, token string) {
	// Queue email verification email
	job := queue.NewFunctionJob("send_email_verification_email", map[string]interface{}{
		"type":  "email_verification",
		"user":  user,
		"token": token,
	}, func(ctx context.Context, payload interface{}) error {
		// Implementation would send the actual email
		return nil
	})

	err := l.queueManager.Default().Push(context.Background(), job)
	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to queue email verification email: %v", err))
	}
}

func (l *AuthEventListeners) sendWelcomeEmail(user *models.User) {
	// Queue welcome email
	job := queue.NewFunctionJob("send_welcome_email", map[string]interface{}{
		"type": "welcome",
		"user": user,
	}, func(ctx context.Context, payload interface{}) error {
		// Implementation would send the actual email
		return nil
	})

	err := l.queueManager.Default().Push(context.Background(), job)
	if err != nil {
		l.logger.Error(fmt.Sprintf("Failed to queue welcome email: %v", err))
	}
}
