package providers

import (
	"reflect"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/observers"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/eloquent"
	"github.com/rusman-plat-d/golaravel/internal/framework"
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
	// Get dependencies for observers
	logger := app.GetLogger()

	// Get activity logger if available
	var activityLogger activity.ActivityLoggerInterface
	if activityService, err := app.Make("activity.logger"); err == nil {
		if typed, ok := activityService.(activity.ActivityLoggerInterface); ok {
			activityLogger = typed
		}
	}

	// Get event manager if available
	var eventManager *events.EventManager
	if eventService, err := app.Make("event.dispatcher"); err == nil {
		if typed, ok := eventService.(*events.EventManager); ok {
			eventManager = typed
		}
	}

	// Register User observer
	if logger != nil {
		userObserver := observers.NewUserObserver(logger, activityLogger, eventManager)
		manager.Register(reflect.TypeOf(models.User{}), userObserver)
	}

	// Register other observers here as needed
	// Example:
	// if logger != nil {
	//     postObserver := observers.NewPostObserver(logger, activityLogger, eventManager)
	//     manager.Register(reflect.TypeOf(models.Post{}), postObserver)
	// }
}
