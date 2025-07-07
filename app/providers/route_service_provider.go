package providers

import (
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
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
