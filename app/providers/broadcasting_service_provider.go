package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// BroadcastingServiceProvider handles broadcasting and WebSocket services
type BroadcastingServiceProvider struct{}

// Register registers broadcasting services in the container
func (p *BroadcastingServiceProvider) Register(app *framework.Application) error {
	// Register broadcast manager
	app.Singleton("broadcaster", func() interface{} {
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			panic(err) // In production, handle this properly
		}
		return broadcasting.NewBroadcastManager(internalLogger)
	})

	// Register WebSocket handler
	app.Singleton("websocket_handler", func() interface{} {
		broadcaster := app.MustMake("broadcaster").(broadcasting.Broadcaster)
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			panic(err) // In production, handle this properly
		}
		return broadcasting.NewWebSocketHandler(broadcaster, internalLogger)
	})

	// Register WebSocket controller
	app.Singleton("websocket_controller", func() interface{} {
		return nil
	})

	// Register channel auth middleware
	app.Singleton("channel_auth_middleware", func() interface{} {
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			panic(err) // In production, handle this properly
		}
		return middleware.NewChannelAuthMiddlewareWithDefaults(internalLogger)
	})

	return nil
}

// Boot boots the broadcasting services and registers routes
func (p *BroadcastingServiceProvider) Boot(app *framework.Application) error {
	// Register broadcasting routes
	app.RegisterRoutes(func(r *router.Router) {
		p.registerBroadcastingRoutes(r, app)
	})

	// Set global broadcaster
	broadcaster := app.MustMake("broadcaster").(broadcasting.Broadcaster)
	broadcasting.SetGlobalBroadcaster(broadcaster)

	return nil
}

// registerBroadcastingRoutes registers all broadcasting and WebSocket routes
func (p *BroadcastingServiceProvider) registerBroadcastingRoutes(r *router.Router, app *framework.Application) {

}
