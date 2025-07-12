package providers

import (
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/email"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// AppServiceProvider registers core application services
type AppServiceProvider struct{}

// NewAppServiceProvider creates a new AppServiceProvider instance
func NewAppServiceProvider() *AppServiceProvider {
	return &AppServiceProvider{}
}

// Register registers services in the container
func (p *AppServiceProvider) Register(app *framework.Application) error {
	// Register repositories first
	app.Singleton("user.repository", func() interface{} {
		return repositories.NewUserRepository(app.GetDatabase())
	})

	app.Singleton("tenant.repository", func() interface{} {
		return repositories.NewTenantRepository(app.GetDatabase())
	})

	app.Singleton("activity_log.repository", func() interface{} {
		return repositories.NewActivityLogRepository(app.GetDatabase())
	})

	app.Singleton("meeting.repository", func() interface{} {
		return repositories.NewMeetingRepository(app.GetDatabase().Default())
	})

	app.Singleton("meeting_template.repository", func() interface{} {
		return repositories.NewMeetingTemplateRepository(app.GetDatabase())
	})

	app.Singleton("meeting_recording.repository", func() interface{} {
		return repositories.NewMeetingRecordingRepository(app.GetDatabase())
	})

	// Register internal logger for services
	app.Singleton("internal.logger", func() interface{} {
		// Create a simple logger config
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.GetConfig().App.Env,
			Channels: map[string]logger.ChannelConfig{
				"console": {
					Driver: "console",
					Level:  logger.InfoLevel,
				},
			},
		}

		// Create logger
		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create internal logger: " + err.Error())

			// Create a fallback logger with minimal config
			fallbackLogger, fallbackErr := logger.NewLogger(&logger.Config{
				Level:       logger.InfoLevel,
				Environment: "production",
			})

			if fallbackErr != nil {
				app.GetLogger().Error("Failed to create fallback logger: " + fallbackErr.Error())
				return nil
			}

			return fallbackLogger
		}

		return internalLogger
	})

	// Register OAuth service
	app.Singleton("oauth.service", func() interface{} {
		config := app.GetConfig()
		oauthService, err := oauth.NewOAuthService(
			app.GetDatabase(),
			"", // privateKeyPEM - will be generated if empty
			"", // publicKeyPEM - will be generated if empty
			config.App.URL,
		)
		if err != nil {
			app.GetLogger().Error("Failed to create OAuth service: " + err.Error())
			return nil
		}
		return oauthService
	})

	// Register email service
	app.Singleton("email.service", func() interface{} {
		config := app.GetConfig()

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for email service: " + err.Error())
			return nil
		}

		return email.NewEmailService(
			config.Mail.Host,
			config.Mail.Port,
			config.Mail.Username,
			config.Mail.Password,
			config.Mail.FromAddress,
			config.Mail.FromName,
			internalLogger,
		)
	})

	// Register broadcaster first (needed by other services)
	app.Singleton("broadcaster", func() interface{} {
		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for broadcaster: " + err.Error())
			return nil
		}

		return broadcasting.NewBroadcastManager(internalLogger)
	})

	// Register websocket handler
	app.Singleton("websocket.handler", func() interface{} {
		broadcaster, err := app.Make("broadcaster")
		if err != nil {
			app.GetLogger().Error("Failed to get broadcaster for websocket handler: " + err.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for websocket handler: " + err.Error())
			return nil
		}

		return broadcasting.NewWebSocketHandler(
			broadcaster.(broadcasting.Broadcaster),
			internalLogger,
		)
	})

	// Register activity log service
	app.Singleton("activity_log.service", func() interface{} {
		// Create activity log service without logger dependency
		return activity.NewActivityLogService(app.GetDatabase())
	})

	// Register storage service
	app.Singleton("storage.service", func() interface{} {
		storageManager, err := storage.NewStorageManager(&storage.Config{
			Default: "local",
			Disks: map[string]storage.DiskConfig{
				"local": {
					Driver: "local",
					Root:   "storage/app",
				},
				"public": {
					Driver: "local",
					Root:   "storage/app/public",
					URL:    "/storage",
				},
			},
		})
		if err != nil {
			app.GetLogger().Error("Failed to create storage manager: " + err.Error())
			return nil
		}
		return storageManager.Default()
	})

	// Register services
	app.Singleton("auth.service", func() interface{} {
		config := app.GetConfig()
		userRepo, err1 := app.Make("user.repository")
		if err1 != nil {
			app.GetLogger().Error("Failed to get user repository: " + err1.Error())
			return nil
		}

		oauthService, err2 := app.Make("oauth.service")
		if err2 != nil {
			app.GetLogger().Error("Failed to get oauth service: " + err2.Error())
			return nil
		}

		emailService, err3 := app.Make("email.service")
		if err3 != nil {
			app.GetLogger().Error("Failed to get email service: " + err3.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for auth service: " + err.Error())
			return nil
		}

		// Ensure all dependencies are not nil
		if userRepo == nil || oauthService == nil || emailService == nil {
			app.GetLogger().Error("One or more dependencies for auth service are nil")
			return nil
		}

		return services.NewAuthService(
			app.GetDatabase(),
			internalLogger,
			userRepo.(repositories.UserRepositoryInterface),
			oauthService.(oauth.OAuthServiceInterface),
			emailService.(email.EmailServiceInterface),
			config.App.URL,
			config.App.URL, // frontendURL - same as app URL for now
		)
	})

	// Register role permission service
	app.Singleton("role_permission.service", func() interface{} {
		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for role permission service: " + err.Error())
			return nil
		}

		// Pass nil for the cache interface for now
		return services.NewRolePermissionService(
			app.GetDatabase(),
			internalLogger,
			nil, // permCache - will be nil for now
		)
	})

	app.Singleton("user.service", func() interface{} {
		userRepo, err1 := app.Make("user.repository")
		if err1 != nil {
			app.GetLogger().Error("Failed to get user repository: " + err1.Error())
			return nil
		}

		rolePermissionService, err2 := app.Make("role_permission.service")
		if err2 != nil {
			app.GetLogger().Error("Failed to get role permission service: " + err2.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for user service: " + err.Error())
			return nil
		}

		return services.NewUserService(
			app.GetDatabase(),
			internalLogger,
			userRepo.(repositories.UserRepositoryInterface),
			rolePermissionService.(services.RolePermissionServiceInterface),
		)
	})

	app.Singleton("tenant.service", func() interface{} {
		tenantRepo, err1 := app.Make("tenant.repository")
		if err1 != nil {
			app.GetLogger().Error("Failed to get tenant repository: " + err1.Error())
			return nil
		}

		userRepo, err2 := app.Make("user.repository")
		if err2 != nil {
			app.GetLogger().Error("Failed to get user repository: " + err2.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for tenant service: " + err.Error())
			return nil
		}

		return services.NewTenantService(
			app.GetDatabase(),
			internalLogger,
			tenantRepo.(repositories.TenantRepositoryInterface),
			userRepo.(repositories.UserRepositoryInterface),
		)
	})

	// Register notification service (needs broadcaster, dispatcher, queue manager)
	app.Singleton("notification.service", func() interface{} {
		broadcaster, err1 := app.Make("broadcaster")
		if err1 != nil {
			app.GetLogger().Error("Failed to get broadcaster: " + err1.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for notification service: " + err.Error())
			return nil
		}

		// For now, create minimal notification service with nil dependencies
		// This can be enhanced later when event dispatcher and queue manager are implemented
		return services.NewNotificationService(
			app.GetDatabase().Default(),
			broadcaster.(broadcasting.Broadcaster),
			nil, // dispatcher - can be nil for now
			nil, // queueManager - can be nil for now
			internalLogger,
		)
	})

	// Register LiveKit service provider
	livekitProvider := &LiveKitServiceProvider{}
	err := livekitProvider.Register(app)
	if err != nil {
		app.GetLogger().Error("Failed to register LiveKit service provider: " + err.Error())
	}

	// Register recording service provider
	recordingProvider := &RecordingServiceProvider{}
	err = recordingProvider.Register(app)
	if err != nil {
		app.GetLogger().Error("Failed to register Recording service provider: " + err.Error())
	}

	// Register meeting service
	app.Singleton("meeting.service", func() interface{} {
		meetingRepo, _ := app.Make("meeting.repository")
		userRepo, _ := app.Make("user.repository")

		return services.NewMeetingService(
			meetingRepo.(repositories.MeetingRepositoryInterface),
			userRepo.(repositories.UserRepositoryInterface),
		)
	})

	// Register meeting template service
	app.Singleton("meeting_template.service", func() interface{} {
		templateRepo, err1 := app.Make("meeting_template.repository")
		if err1 != nil {
			app.GetLogger().Error("Failed to get meeting template repository: " + err1.Error())
			return nil
		}

		userRepo, err2 := app.Make("user.repository")
		if err2 != nil {
			app.GetLogger().Error("Failed to get user repository: " + err2.Error())
			return nil
		}

		meetingRepo, err3 := app.Make("meeting.repository")
		if err3 != nil {
			app.GetLogger().Error("Failed to get meeting repository: " + err3.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for meeting template service: " + err.Error())
			return nil
		}

		return services.NewMeetingTemplateService(
			templateRepo.(repositories.MeetingTemplateRepositoryInterface),
			userRepo.(repositories.UserRepositoryInterface),
			meetingRepo.(repositories.MeetingRepositoryInterface),
			internalLogger,
		)
	})

	// Register meeting recording service
	app.Singleton("meeting_recording.service", func() interface{} {
		recordingRepo, err1 := app.Make("meeting_recording.repository")
		if err1 != nil {
			app.GetLogger().Error("Failed to get meeting recording repository: " + err1.Error())
			return nil
		}

		meetingRepo, err2 := app.Make("meeting.repository")
		if err2 != nil {
			app.GetLogger().Error("Failed to get meeting repository: " + err2.Error())
			return nil
		}

		// Create a default logger directly instead of trying to get it from the container
		logConfig := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "production",
			Channels:    make(map[string]logger.ChannelConfig),
		}

		internalLogger, err := logger.NewLogger(logConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create logger for meeting recording service: " + err.Error())
			return nil
		}

		// Use the new constructor with dependencies
		return services.NewMeetingRecordingServiceWithDeps(
			app.GetDatabase(),
			internalLogger,
			recordingRepo.(repositories.MeetingRecordingRepositoryInterface),
			meetingRepo.(repositories.MeetingRepositoryInterface),
		)
	})

	return nil
}

// Boot performs any necessary bootstrapping
func (p *AppServiceProvider) Boot(app *framework.Application) error {
	// Perform any bootstrapping here

	// Boot LiveKit service provider
	livekitProvider := NewLiveKitServiceProvider()
	if err := livekitProvider.Boot(app); err != nil {
		app.GetLogger().Error("Failed to boot LiveKit service provider: " + err.Error())
	}

	// Boot Recording service provider
	recordingProvider := NewRecordingServiceProvider()
	if err := recordingProvider.Boot(app); err != nil {
		app.GetLogger().Error("Failed to boot Recording service provider: " + err.Error())
	}

	return nil
}
