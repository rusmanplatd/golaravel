package listeners

import (
	"context"
	"fmt"

	"github.com/rusman-plat-d/golaravel/internal/events"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// UserEventSubscriber handles all user-related events
type UserEventSubscriber struct {
	logger logger.Logger
}

// NewUserEventSubscriber creates a new user event subscriber
func NewUserEventSubscriber(logger logger.Logger) *UserEventSubscriber {
	return &UserEventSubscriber{
		logger: logger,
	}
}

// Subscribe registers all user event listeners
func (s *UserEventSubscriber) Subscribe(dispatcher events.Dispatcher) error {
	// Map events to handler methods
	eventMap := map[string][]string{
		"user.registered":      {"HandleUserRegistered"},
		"user.login":           {"HandleUserLogin", "LogUserActivity"},
		"user.logout":          {"HandleUserLogout", "LogUserActivity"},
		"user.password.reset":  {"HandlePasswordReset"},
		"user.email.verified":  {"HandleEmailVerified"},
		"user.profile.updated": {"HandleProfileUpdated"},
		"user.deleted":         {"HandleUserDeleted"},
	}

	// Register listeners using reflection-like approach
	for eventName, methods := range eventMap {
		for _, method := range methods {
			listener := s.createMethodListener(method)
			if err := dispatcher.Listen(eventName, listener); err != nil {
				return fmt.Errorf("failed to register listener %s for event %s: %w", method, eventName, err)
			}
		}
	}

	return nil
}

// createMethodListener creates a listener that calls the specified method
func (s *UserEventSubscriber) createMethodListener(methodName string) events.Listener {
	return events.NewFunctionListener(
		fmt.Sprintf("UserEventSubscriber.%s", methodName),
		func(ctx context.Context, event events.Event) error {
			switch methodName {
			case "HandleUserRegistered":
				return s.HandleUserRegistered(ctx, event)
			case "HandleUserLogin":
				return s.HandleUserLogin(ctx, event)
			case "HandleUserLogout":
				return s.HandleUserLogout(ctx, event)
			case "LogUserActivity":
				return s.LogUserActivity(ctx, event)
			case "HandlePasswordReset":
				return s.HandlePasswordReset(ctx, event)
			case "HandleEmailVerified":
				return s.HandleEmailVerified(ctx, event)
			case "HandleProfileUpdated":
				return s.HandleProfileUpdated(ctx, event)
			case "HandleUserDeleted":
				return s.HandleUserDeleted(ctx, event)
			default:
				return fmt.Errorf("unknown method: %s", methodName)
			}
		},
	)
}

// HandleUserRegistered handles user registration events
func (s *UserEventSubscriber) HandleUserRegistered(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("User registered",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Send welcome email
	if err := s.sendWelcomeEmail(userEvent); err != nil {
		s.logger.Error("Failed to send welcome email",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
		// Don't return error to avoid breaking other listeners
	}

	// Send welcome notification
	if err := s.sendWelcomeNotification(userEvent); err != nil {
		s.logger.Error("Failed to send welcome notification",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// HandleUserLogin handles user login events
func (s *UserEventSubscriber) HandleUserLogin(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("User logged in",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Update last login timestamp
	if err := s.updateLastLoginTime(userEvent); err != nil {
		s.logger.Error("Failed to update last login time",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// HandleUserLogout handles user logout events
func (s *UserEventSubscriber) HandleUserLogout(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("User logged out",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Clear user sessions
	if err := s.clearUserSessions(userEvent); err != nil {
		s.logger.Error("Failed to clear user sessions",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// LogUserActivity logs user activity for audit purposes
func (s *UserEventSubscriber) LogUserActivity(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("User activity logged",
		logger.String("user_id", userEvent.UserID),
		logger.String("activity", event.GetName()),
		logger.Any("data", userEvent.Data))

	// Save to audit log table
	activityLog := map[string]interface{}{
		"log_name":     "user_activity",
		"description":  fmt.Sprintf("User activity: %s", event.GetName()),
		"subject_type": "user",
		"subject_id":   userEvent.UserID,
		"causer_type":  "user",
		"causer_id":    userEvent.UserID,
		"properties":   userEvent.Data,
		"event":        event.GetName(),
	}

	// In a real implementation, we would inject the activity log repository
	// and save the activity log to the database
	// Example:
	// err := s.activityLogRepository.Create(&activityLog)
	// if err != nil {
	//     s.logger.Error("Failed to save activity log",
	//         logger.String("user_id", userEvent.UserID),
	//         logger.String("activity", event.GetName()),
	//         logger.ErrorField(err))
	// }

	// For now, just log the activity
	s.logger.Debug("Activity log created",
		logger.String("log_name", activityLog["log_name"].(string)),
		logger.String("description", activityLog["description"].(string)),
		logger.String("event", activityLog["event"].(string)))

	return nil
}

// HandlePasswordReset handles password reset events
func (s *UserEventSubscriber) HandlePasswordReset(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("Password reset",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Send password reset confirmation email
	if err := s.sendPasswordResetConfirmation(userEvent); err != nil {
		s.logger.Error("Failed to send password reset confirmation",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// HandleEmailVerified handles email verification events
func (s *UserEventSubscriber) HandleEmailVerified(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("Email verified",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Send email verification confirmation
	if err := s.sendEmailVerificationConfirmation(userEvent); err != nil {
		s.logger.Error("Failed to send email verification confirmation",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// HandleProfileUpdated handles profile update events
func (s *UserEventSubscriber) HandleProfileUpdated(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("Profile updated",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Invalidate user cache
	if err := s.invalidateUserCache(userEvent); err != nil {
		s.logger.Error("Failed to invalidate user cache",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// HandleUserDeleted handles user deletion events
func (s *UserEventSubscriber) HandleUserDeleted(ctx context.Context, event events.Event) error {
	userEvent, ok := event.(*events.UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}

	s.logger.Info("User deleted",
		logger.String("user_id", userEvent.UserID),
		logger.String("event", event.GetName()))

	// Clean up user data
	if err := s.cleanupUserData(userEvent); err != nil {
		s.logger.Error("Failed to cleanup user data",
			logger.String("user_id", userEvent.UserID),
			logger.ErrorField(err))
	}

	return nil
}

// Helper methods (these would be implemented based on your specific services)

func (s *UserEventSubscriber) sendWelcomeEmail(userEvent *events.UserEvent) error {
	// Implementation would use the mail service to send welcome email
	s.logger.Debug("Sending welcome email", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) sendWelcomeNotification(userEvent *events.UserEvent) error {
	// Implementation would use the notification service
	s.logger.Debug("Sending welcome notification", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) updateLastLoginTime(userEvent *events.UserEvent) error {
	// Implementation would update user's last login timestamp
	s.logger.Debug("Updating last login time", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) clearUserSessions(userEvent *events.UserEvent) error {
	// Implementation would clear user sessions
	s.logger.Debug("Clearing user sessions", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) sendPasswordResetConfirmation(userEvent *events.UserEvent) error {
	// Implementation would send password reset confirmation email
	s.logger.Debug("Sending password reset confirmation", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) sendEmailVerificationConfirmation(userEvent *events.UserEvent) error {
	// Implementation would send email verification confirmation
	s.logger.Debug("Sending email verification confirmation", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) invalidateUserCache(userEvent *events.UserEvent) error {
	// Implementation would invalidate user cache
	s.logger.Debug("Invalidating user cache", logger.String("user_id", userEvent.UserID))
	return nil
}

func (s *UserEventSubscriber) cleanupUserData(userEvent *events.UserEvent) error {
	// Implementation would cleanup user-related data
	s.logger.Debug("Cleaning up user data", logger.String("user_id", userEvent.UserID))
	return nil
}
