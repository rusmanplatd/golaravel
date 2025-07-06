package providers

import (
	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/listeners"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/email"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	internalLogger "github.com/rusman-plat-d/golaravel/internal/logger"
)

// EventServiceProvider handles event and listener registration
type EventServiceProvider struct{}

// NewEventServiceProvider creates a new EventServiceProvider instance
func NewEventServiceProvider() *EventServiceProvider {
	return &EventServiceProvider{}
}

// Register registers event-related services
func (p *EventServiceProvider) Register(app *framework.Application) error {
	// Register event dispatcher
	app.Singleton("event.dispatcher", func() interface{} {
		logger, _ := app.Make("internal.logger")
		if logger == nil {
			// Fallback to nil if internal logger not available
			return events.NewEventDispatcher(nil)
		}
		return events.NewEventDispatcher(logger.(internalLogger.Logger))
	})

	return nil
}

// Boot registers event listeners
func (p *EventServiceProvider) Boot(app *framework.Application) error {
	dispatcher, err := app.Make("event.dispatcher")
	if err != nil {
		return err
	}

	eventDispatcher := dispatcher.(events.EventDispatcher)

	// Register event listeners
	p.registerEventListeners(app, eventDispatcher)

	return nil
}

// registerEventListeners registers all event listeners
func (p *EventServiceProvider) registerEventListeners(app *framework.Application, dispatcher events.EventDispatcher) {
	// Get dependencies
	emailService, _ := app.Make("email.service")
	userRepo, _ := app.Make("user.repository")
	loggerInstance, _ := app.Make("internal.logger")

	config := app.GetConfig()

	// Use internal logger if available
	var logger internalLogger.Logger
	if loggerInstance != nil {
		logger = loggerInstance.(internalLogger.Logger)
	}

	// User-related events
	if emailService != nil && logger != nil {
		welcomeListener := listeners.NewSendWelcomeEmailListener(
			emailService.(email.EmailServiceInterface),
			logger,
		)
		dispatcher.Listen("user.registered", welcomeListener)

		passwordResetListener := listeners.NewSendPasswordResetEmailListener(
			emailService.(email.EmailServiceInterface),
			logger,
			config.App.URL,
		)
		dispatcher.Listen("user.password_reset_requested", passwordResetListener)

		emailVerificationListener := listeners.NewSendEmailVerificationListener(
			emailService.(email.EmailServiceInterface),
			logger,
			config.App.URL,
		)
		dispatcher.Listen("user.email_verification_requested", emailVerificationListener)
	}

	// Login tracking
	if userRepo != nil && logger != nil {
		loginListener := listeners.NewLogUserLoginListener(logger)
		dispatcher.Listen("user.logged_in", loginListener)

		updateLastLoginListener := listeners.NewUpdateUserLastLoginListener(
			userRepo.(repositories.UserRepositoryInterface),
			logger,
		)
		dispatcher.Listen("user.logged_in", updateLastLoginListener)
	}

	// Admin notifications
	if emailService != nil && logger != nil {
		adminEmails := []string{"admin@example.com"} // This should come from config
		adminNotifyListener := listeners.NewNotifyAdminOfNewUserListener(
			emailService.(email.EmailServiceInterface),
			logger,
			adminEmails,
		)
		dispatcher.Listen("user.registered", adminNotifyListener)
	}
}
