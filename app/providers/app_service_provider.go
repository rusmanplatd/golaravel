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

	// Register internal logger for services
	app.Singleton("internal.logger", func() interface{} {
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.GetConfig().App.Env,
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			app.GetLogger().Error("Failed to create internal logger: " + err.Error())
			return nil
		}
		return internalLogger
	})

	// Register email service
	app.Singleton("email.service", func() interface{} {
		config := app.GetConfig()
		internalLogger, _ := app.Make("internal.logger")
		return email.NewEmailService(
			config.Mail.Host,
			config.Mail.Port,
			config.Mail.Username,
			config.Mail.Password,
			config.Mail.FromAddress,
			config.Mail.FromName,
			internalLogger.(logger.Logger),
		)
	})

	// Register broadcaster first (needed by other services)
	app.Singleton("broadcaster", func() interface{} {
		internalLogger, _ := app.Make("internal.logger")
		return broadcasting.NewBroadcastManager(internalLogger.(logger.Logger))
	})

	// Register websocket handler
	app.Singleton("websocket.handler", func() interface{} {
		broadcaster, _ := app.Make("broadcaster")
		internalLogger, _ := app.Make("internal.logger")
		return broadcasting.NewWebSocketHandler(
			broadcaster.(broadcasting.Broadcaster),
			internalLogger.(logger.Logger),
		)
	})

	// Register activity log service
	app.Singleton("activity_log.service", func() interface{} {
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
		userRepo, _ := app.Make("user.repository")
		oauthService, _ := app.Make("oauth.service")
		emailService, _ := app.Make("email.service")
		internalLogger, _ := app.Make("internal.logger")

		return services.NewAuthService(
			app.GetDatabase(),
			internalLogger.(logger.Logger),
			userRepo.(repositories.UserRepositoryInterface),
			oauthService.(oauth.OAuthServiceInterface),
			emailService.(email.EmailServiceInterface),
			config.App.URL,
			config.App.URL, // frontendURL - same as app URL for now
		)
	})

	app.Singleton("role_permission.service", func() interface{} {
		internalLogger, _ := app.Make("internal.logger")
		return services.NewRolePermissionService(
			app.GetDatabase(),
			internalLogger.(logger.Logger),
			nil, // permCache - will be nil for now
		)
	})

	app.Singleton("user.service", func() interface{} {
		userRepo, _ := app.Make("user.repository")
		rolePermissionService, _ := app.Make("role_permission.service")
		internalLogger, _ := app.Make("internal.logger")

		return services.NewUserService(
			app.GetDatabase(),
			internalLogger.(logger.Logger),
			userRepo.(repositories.UserRepositoryInterface),
			rolePermissionService.(services.RolePermissionServiceInterface),
		)
	})

	app.Singleton("tenant.service", func() interface{} {
		tenantRepo, _ := app.Make("tenant.repository")
		userRepo, _ := app.Make("user.repository")
		internalLogger, _ := app.Make("internal.logger")

		return services.NewTenantService(
			app.GetDatabase(),
			internalLogger.(logger.Logger),
			tenantRepo.(repositories.TenantRepositoryInterface),
			userRepo.(repositories.UserRepositoryInterface),
		)
	})

	// Register notification service (needs broadcaster, dispatcher, queue manager)
	app.Singleton("notification.service", func() interface{} {
		broadcaster, _ := app.Make("broadcaster")
		internalLogger, _ := app.Make("internal.logger")

		// For now, create minimal notification service with nil dependencies
		// This can be enhanced later when event dispatcher and queue manager are implemented
		return services.NewNotificationService(
			app.GetDatabase().Default(),
			broadcaster.(broadcasting.Broadcaster),
			nil, // dispatcher - can be nil for now
			nil, // queueManager - can be nil for now
			internalLogger.(logger.Logger),
		)
	})

	return nil
}

// Boot performs any necessary bootstrapping
func (p *AppServiceProvider) Boot(app *framework.Application) error {
	// Perform any bootstrapping here
	return nil
}
