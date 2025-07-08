package providers

import (
	"reflect"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/observers"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/eloquent"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"gorm.io/gorm"
)

// ObserverServiceProvider handles observer registration
type ObserverServiceProvider struct{}

// NewObserverServiceProvider creates a new ObserverServiceProvider instance
func NewObserverServiceProvider() *ObserverServiceProvider {
	return &ObserverServiceProvider{}
}

// Register registers observer-related services
func (p *ObserverServiceProvider) Register(app *framework.Application) error {
	// Register observer manager as singleton
	app.Singleton("observer.manager", func() interface{} {
		return eloquent.NewObserverManager()
	})

	// Register observer registry as singleton
	app.Singleton("observer.registry", func() interface{} {
		return eloquent.NewObserverRegistry()
	})

	return nil
}

// Boot registers application observers
func (p *ObserverServiceProvider) Boot(app *framework.Application) error {
	// Get observer manager from container
	manager := app.MustMake("observer.manager").(*eloquent.ObserverManager)

	// Register observers
	p.registerObservers(app, manager)

	return nil
}

// registerObservers registers all application observers
func (p *ObserverServiceProvider) registerObservers(app *framework.Application, manager *eloquent.ObserverManager) {
	// Get database connection from container
	var db *gorm.DB
	if dbService, err := app.Make("database"); err == nil {
		if dbInstance, ok := dbService.(*database.Database); ok {
			db = dbInstance.Default()
		}
	}

	// Register User observer
	if db != nil {
		userObserver := observers.NewUserObserver(db)
		manager.Register(reflect.TypeOf(models.User{}), userObserver)
	}

	// Register other observers here as needed
	// Example:
	// if db != nil {
	//     postObserver := observers.NewPostObserver(db)
	//     manager.Register(reflect.TypeOf(models.Post{}), postObserver)
	// }
}
