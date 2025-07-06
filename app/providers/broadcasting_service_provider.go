package providers

import (
	"time"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// BroadcastingServiceProvider handles broadcasting registration
type BroadcastingServiceProvider struct{}

// NewBroadcastingServiceProvider creates a new BroadcastingServiceProvider instance
func NewBroadcastingServiceProvider() *BroadcastingServiceProvider {
	return &BroadcastingServiceProvider{}
}

// Register registers broadcasting-related services
func (p *BroadcastingServiceProvider) Register(app *framework.Application) error {
	// Register broadcast manager
	app.GetContainer().Singleton("broadcasting.manager", func() interface{} {
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		return broadcasting.NewBroadcastManager(log)
	})

	// Register WebSocket handler
	app.GetContainer().Singleton("broadcasting.websocket.handler", func() interface{} {
		broadcaster := app.GetContainer().MustMake("broadcasting.manager").(broadcasting.Broadcaster)
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		return broadcasting.NewWebSocketHandler(broadcaster, log)
	})

	return nil
}

// Boot initializes broadcasting services
func (p *BroadcastingServiceProvider) Boot(app *framework.Application) error {
	// Get broadcast manager
	manager := app.GetContainer().MustMake("broadcasting.manager").(*broadcasting.BroadcastManager)

	// Set global broadcaster
	broadcasting.SetGlobalBroadcaster(manager)

	// Start cleanup worker for inactive connections
	manager.StartCleanupWorker(30 * time.Second)

	return nil
}
