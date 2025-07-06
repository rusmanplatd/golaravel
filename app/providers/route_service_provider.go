package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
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

	// Register web routes
	routes.RegisterWebRoutes(app.GetRouter())

	return nil
}
