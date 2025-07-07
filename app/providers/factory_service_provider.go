package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/database"
	factoryService "github.com/rusman-plat-d/golaravel/internal/factories"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// FactoryServiceProvider provides factory management services
type FactoryServiceProvider struct{}

// NewFactoryServiceProvider creates a new FactoryServiceProvider instance
func NewFactoryServiceProvider() *FactoryServiceProvider {
	return &FactoryServiceProvider{}
}

// Register registers the factory service in the container
func (p *FactoryServiceProvider) Register(app *framework.Application) error {
	// Register factory service as a singleton
	app.Singleton("factory.service", func() interface{} {
		// Get database from container
		db := app.MustMake("database").(*database.Database)

		// Create and return factory service
		return factoryService.NewFactoryService(db)
	})

	// Register factory service interface alias
	app.Bind("factories", func() interface{} {
		return app.MustMake("factory.service")
	})

	return nil
}

// Boot boots the factory service provider
func (p *FactoryServiceProvider) Boot(app *framework.Application) error {
	// Get factory service from container
	factoryServiceInstance := app.MustMake("factory.service").(*factoryService.FactoryService)

	// Validate all factories are properly configured
	if err := factoryServiceInstance.ValidateFactories(); err != nil {
		app.GetLogger().Warn("Factory validation warning: " + err.Error())
		// Don't fail the boot process for factory validation errors
	}

	// Register factory service globally for easy access
	app.Instance("global.factories", factoryServiceInstance)

	return nil
}
