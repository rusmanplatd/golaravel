package providers

import (
	appFacades "github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/internal/facades"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// FacadeServiceProvider handles facade registration
type FacadeServiceProvider struct{}

// NewFacadeServiceProvider creates a new FacadeServiceProvider instance
func NewFacadeServiceProvider() *FacadeServiceProvider {
	return &FacadeServiceProvider{}
}

// Register registers facade-related services
func (p *FacadeServiceProvider) Register(app *framework.Application) error {
	// Set the application instance for facades
	facades.SetApplication(app)

	return nil
}

// Boot registers all facades
func (p *FacadeServiceProvider) Boot(app *framework.Application) error {
	// Register Auth facade
	facades.RegisterFacade("Auth", appFacades.Auth)

	// Register User facade
	facades.RegisterFacade("User", appFacades.User)

	// Register Storage facade
	facades.RegisterFacade("Storage", appFacades.Storage)

	return nil
}
