package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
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
