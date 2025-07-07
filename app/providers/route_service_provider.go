package providers

import (
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/routes"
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
	// Register API routes
	routes.RegisterAPIRoutes(app.GetRouter())

	// Get services for web routes
	tenantService, _ := app.Make("tenant.service")
	rolePermissionService, _ := app.Make("role_permission.service")
	authService, _ := app.Make("auth.service")
	oauthService, _ := app.Make("oauth.service")

	// Register web routes
	routes.RegisterWebRoutes(
		app.GetRouter(),
		tenantService.(services.TenantServiceInterface),
		rolePermissionService.(services.RolePermissionServiceInterface),
		authService.(services.AuthServiceInterface),
		oauthService.(oauth.OAuthServiceInterface),
	)

	return nil
}
