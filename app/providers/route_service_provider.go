package providers

import (
	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	routesApi "github.com/rusman-plat-d/golaravel/routes/api"
	routesWeb "github.com/rusman-plat-d/golaravel/routes/web"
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

	// Get required services from the container
	authService, err := p.getAuthService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get auth service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Auth service resolved successfully")

	userService, err := p.getUserService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get user service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: User service resolved successfully")

	tenantService, err := p.getTenantService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get tenant service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Tenant service resolved successfully")

	rolePermissionService, err := p.getRolePermissionService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get role permission service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Role permission service resolved successfully")

	notificationService, err := p.getNotificationService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get notification service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Notification service resolved successfully")

	oauthService, err := p.getOAuthService(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get oauth service: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: OAuth service resolved successfully")

	broadcaster, err := p.getBroadcaster(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get broadcaster: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Broadcaster resolved successfully")

	wsHandler, err := p.getWebSocketHandler(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get websocket handler: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: WebSocket handler resolved successfully")

	logger, err := p.getLogger(app)
	if err != nil {
		app.GetLogger().Error("RouteServiceProvider: Failed to get logger: " + err.Error())
		return err
	}
	app.GetLogger().Info("RouteServiceProvider: Logger resolved successfully")

	// Create controllers
	app.GetLogger().Info("RouteServiceProvider: Creating controllers...")
	authController := api.NewAuthController(authService)
	userController := api.NewUserController(userService)
	tenantController := api.NewTenantController(tenantService)
	oauthController := api.NewOAuthController(oauthService)
	app.GetLogger().Info("RouteServiceProvider: Controllers created successfully")

	// Register API routes with all dependencies
	app.GetLogger().Info("RouteServiceProvider: Registering API routes...")
	routesApi.RegisterAPIRoutes(
		app.GetRouter(),
		authService,
		userService,
		tenantService,
		notificationService,
		oauthService,
		broadcaster,
		wsHandler,
		logger,
	)
	app.GetLogger().Info("RouteServiceProvider: API routes registered successfully")

	// Register web routes with dependencies
	app.GetLogger().Info("RouteServiceProvider: Registering web routes...")
	routesWeb.RegisterWebRoutes(
		app.GetRouter(),
		tenantService,
		rolePermissionService,
		authService,
		oauthService,
	)
	app.GetLogger().Info("RouteServiceProvider: Web routes registered successfully")

	// Register additional route groups with proper controllers
	app.GetLogger().Info("RouteServiceProvider: Setting up additional route groups...")
	routesWeb.SetupAuthRoutes(
		app.GetRouter().GetEngine(),
		authController,
		oauthService,
	)

	routesWeb.SetupOAuthAPIRoutes(
		app.GetRouter().GetEngine(),
		oauthController,
		oauthService,
	)

	routesWeb.RegisterTenantRoutes(
		app.GetRouter().GetEngine(),
		tenantController,
		tenantService,
		oauthService,
		logger,
	)

	routesWeb.RegisterUserRoutes(
		app.GetRouter().GetEngine(),
		userController,
		oauthService,
	)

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

func (p *RouteServiceProvider) getNotificationService(app *framework.Application) (services.NotificationServiceInterface, error) {
	service, err := app.Make("notification.service")
	if err != nil {
		return nil, err
	}
	return service.(services.NotificationServiceInterface), nil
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
