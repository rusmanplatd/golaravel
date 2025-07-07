package providers

import (
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
	routesWeb "github.com/rusman-plat-d/golaravel/routes/web"
)

// WebServiceProvider provides web-specific services and routes
type WebServiceProvider struct{}

// NewWebServiceProvider creates a new web service provider
func NewWebServiceProvider() *WebServiceProvider {
	return &WebServiceProvider{}
}

// Register registers web services in the container
func (p *WebServiceProvider) Register(app *framework.Application) error {
	// Register web-specific services here if needed
	return nil
}

// Boot boots the web service provider
func (p *WebServiceProvider) Boot(app *framework.Application) error {
	// Get router from container
	routerInterface, err := app.Make("router")
	if err != nil {
		return err
	}

	router, ok := routerInterface.(*router.Router)
	if !ok {
		return err
	}

	// Get OAuth service for authentication
	oauthInterface, err := app.Make("oauth.service")
	if err != nil {
		return err
	}

	oauthService, ok := oauthInterface.(oauth.OAuthServiceInterface)
	if !ok {
		return err
	}

	// Get all required services
	authInterface, err := app.Make("auth.service")
	if err != nil {
		return err
	}

	authService, ok := authInterface.(services.AuthServiceInterface)
	if !ok {
		// If auth service doesn't match expected interface, skip web routes
		return nil
	}

	// Get tenant service
	tenantInterface, err := app.Make("tenant.service")
	if err != nil {
		return err
	}

	tenantService, ok := tenantInterface.(services.TenantServiceInterface)
	if !ok {
		return err
	}

	// Get role permission service
	rolePermissionInterface, err := app.Make("role_permission.service")
	if err != nil {
		return err
	}

	rolePermissionService, ok := rolePermissionInterface.(services.RolePermissionServiceInterface)
	if !ok {
		return err
	}

	// Register all web routes with all required services
	routesWeb.RegisterWebRoutes(
		router,
		tenantService,
		rolePermissionService,
		authService,
		oauthService,
	)

	return nil
}

// GetOrder returns the boot order for this provider
func (p *WebServiceProvider) GetOrder() int {
	return 100 // Boot after core services but before application routes
}

// GetName returns the name of this provider
func (p *WebServiceProvider) GetName() string {
	return "WebServiceProvider"
}

// GetDescription returns the description of this provider
func (p *WebServiceProvider) GetDescription() string {
	return "Provides web routes, middleware, and authentication for the web interface"
}

// GetDependencies returns the dependencies of this provider
func (p *WebServiceProvider) GetDependencies() []string {
	return []string{
		"router",
		"oauth.service",
		"auth.service",
	}
}

// IsDeferred returns whether this provider is deferred
func (p *WebServiceProvider) IsDeferred() bool {
	return false
}

// GetProvidedServices returns the services provided by this provider
func (p *WebServiceProvider) GetProvidedServices() []string {
	return []string{
		"web.routes",
		"web.middleware",
		"web.auth",
	}
}
