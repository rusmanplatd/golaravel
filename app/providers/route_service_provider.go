package providers

import (
	"github.com/gin-gonic/gin"

	apiControllers "github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/storage"
	"github.com/rusman-plat-d/golaravel/routes/api"
	"github.com/rusman-plat-d/golaravel/routes/web"
)

// RouteServiceProvider handles route registration
type RouteServiceProvider struct{}

// NewRouteServiceProvider creates a new RouteServiceProvider instance
func NewRouteServiceProvider() *RouteServiceProvider {
	return &RouteServiceProvider{}
}

// Register registers route-related services
func (p *RouteServiceProvider) Register(app *framework.Application) error {
	// Register any route-related services here
	return nil
}

// Boot registers application routes
func (p *RouteServiceProvider) Boot(app *framework.Application) error {
	app.GetLogger().Info("RouteServiceProvider: Starting route registration...")

	// Get router from application
	router := app.GetRouter()
	ginEngine := router.GetEngine()

	// Get services from container
	authService, err := p.getAuthService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get auth service", logger.ErrorField(err))
		return err
	}

	userService, err := p.getUserService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get user service", logger.ErrorField(err))
		return err
	}

	rolePermissionService, err := p.getRolePermissionService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get role permission service", logger.ErrorField(err))
		return err
	}

	tenantService, err := p.getTenantService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get tenant service", logger.ErrorField(err))
		return err
	}

	notificationService, err := p.getNotificationService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get notification service", logger.ErrorField(err))
		return err
	}

	oauthService, err := p.getOAuthService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get oauth service", logger.ErrorField(err))
		return err
	}

	activityLogService, err := p.getActivityLogService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get activity log service", logger.ErrorField(err))
		return err
	}

	storageService, err := p.getStorageService(app)
	if err != nil {
		app.GetLogger().Error("Failed to get storage service", logger.ErrorField(err))
		return err
	}

	// Register web authentication routes
	app.GetLogger().Info("Registering web authentication routes...")
	web.AuthRoutes(ginEngine, authService, userService, oauthService)

	// Register API routes
	app.GetLogger().Info("Registering API v1 routes...")
	api.V1Routes(ginEngine, userService, rolePermissionService, tenantService, authService, notificationService, oauthService, activityLogService, storageService)

	// Register admin routes
	app.GetLogger().Info("Registering admin routes...")
	web.AdminRoutes(ginEngine, userService, rolePermissionService, tenantService, oauthService)

	// Add OAuth2 discovery and well-known endpoints
	app.GetLogger().Info("Registering OAuth2 discovery endpoints...")
	oauthController := apiControllers.NewOAuthController(oauthService, userService)

	// Well-known endpoints
	ginEngine.GET("/.well-known/openid_configuration", oauthController.Discovery)
	ginEngine.GET("/.well-known/jwks.json", oauthController.GetJWKS)
	ginEngine.GET("/oauth/scopes", oauthController.GetScopes)

	// Authorization consent screen
	ginEngine.GET("/oauth/authorize", oauthController.AuthorizeGET)

	// Register static asset routes
	app.GetLogger().Info("Registering static asset routes...")
	p.registerStaticAssets(ginEngine)

	// Add a welcome route
	ginEngine.GET("/", func(c *gin.Context) {
		c.HTML(200, "welcome", gin.H{
			"title": "Welcome to GoLaravel",
		})
	})

	app.GetLogger().Info("RouteServiceProvider: All routes registered successfully")
	return nil
}

// Helper methods to get services from the container with proper error handling

func (p *RouteServiceProvider) getAuthService(app *framework.Application) (services.AuthServiceInterface, error) {
	service, err := app.Make("auth.service")
	if err != nil {
		return nil, err
	}
	return service.(services.AuthServiceInterface), nil
}

func (p *RouteServiceProvider) getUserService(app *framework.Application) (services.UserServiceInterface, error) {
	service, err := app.Make("user.service")
	if err != nil {
		return nil, err
	}
	return service.(services.UserServiceInterface), nil
}

func (p *RouteServiceProvider) getTenantService(app *framework.Application) (services.TenantServiceInterface, error) {
	service, err := app.Make("tenant.service")
	if err != nil {
		return nil, err
	}
	return service.(services.TenantServiceInterface), nil
}

func (p *RouteServiceProvider) getRolePermissionService(app *framework.Application) (services.RolePermissionServiceInterface, error) {
	service, err := app.Make("role_permission.service")
	if err != nil {
		return nil, err
	}
	return service.(services.RolePermissionServiceInterface), nil
}

func (p *RouteServiceProvider) getOAuthService(app *framework.Application) (oauth.OAuthServiceInterface, error) {
	service, err := app.Make("oauth.service")
	if err != nil {
		return nil, err
	}
	return service.(oauth.OAuthServiceInterface), nil
}

func (p *RouteServiceProvider) getBroadcaster(app *framework.Application) (broadcasting.Broadcaster, error) {
	service, err := app.Make("broadcaster")
	if err != nil {
		return nil, err
	}
	return service.(broadcasting.Broadcaster), nil
}

func (p *RouteServiceProvider) getWebSocketHandler(app *framework.Application) (*broadcasting.WebSocketHandler, error) {
	service, err := app.Make("websocket.handler")
	if err != nil {
		return nil, err
	}
	return service.(*broadcasting.WebSocketHandler), nil
}

func (p *RouteServiceProvider) getLogger(app *framework.Application) (logger.Logger, error) {
	service, err := app.Make("logger")
	if err != nil {
		return nil, err
	}
	return service.(logger.Logger), nil
}

func (p *RouteServiceProvider) getNotificationService(app *framework.Application) (services.NotificationServiceInterface, error) {
	service, err := app.Make("notification.service")
	if err != nil {
		return nil, err
	}
	return service.(services.NotificationServiceInterface), nil
}

func (p *RouteServiceProvider) getActivityLogService(app *framework.Application) (*activity.ActivityLogService, error) {
	service, err := app.Make("activity_log.service")
	if err != nil {
		return nil, err
	}
	return service.(*activity.ActivityLogService), nil
}

func (p *RouteServiceProvider) getStorageService(app *framework.Application) (storage.Storage, error) {
	service, err := app.Make("storage.service")
	if err != nil {
		return nil, err
	}
	return service.(storage.Storage), nil
}

// registerStaticAssets registers static asset serving routes
func (p *RouteServiceProvider) registerStaticAssets(ginEngine *gin.Engine) {
	// Serve static assets from public directory
	ginEngine.Static("/css", "./public/css")
	ginEngine.Static("/js", "./public/js")
	ginEngine.Static("/images", "./public/images")
	ginEngine.Static("/fonts", "./public/fonts")
	ginEngine.Static("/assets", "./public")

	// Serve uploaded files from storage
	ginEngine.Static("/storage", "./storage/app/public")

	// Serve favicon
	ginEngine.StaticFile("/favicon.ico", "./public/favicon.ico")
	ginEngine.StaticFile("/robots.txt", "./public/robots.txt")
}
