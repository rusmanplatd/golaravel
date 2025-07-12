package providers

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// BroadcastingServiceProvider handles broadcasting and WebSocket services
type BroadcastingServiceProvider struct{}

// NewBroadcastingServiceProvider creates a new BroadcastingServiceProvider instance
func NewBroadcastingServiceProvider() *BroadcastingServiceProvider {
	return &BroadcastingServiceProvider{}
}

// Register registers broadcasting services in the container
func (p *BroadcastingServiceProvider) Register(app *framework.Application) error {
	app.GetLogger().Info("BroadcastingServiceProvider: Registering broadcasting services")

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

	app.GetLogger().Info("BroadcastingServiceProvider: Broadcasting services registered successfully")
	return nil
}

// Boot boots the broadcasting services and registers routes
func (p *BroadcastingServiceProvider) Boot(app *framework.Application) error {
	app.GetLogger().Info("BroadcastingServiceProvider: Booting broadcasting services")

	// Register broadcasting routes
	app.RegisterRoutes(func(r *router.Router) {
		p.registerBroadcastingRoutes(r, app)
	})

	// Set global broadcaster
	broadcaster := app.MustMake("broadcaster").(broadcasting.Broadcaster)
	broadcasting.SetGlobalBroadcaster(broadcaster)

	app.GetLogger().Info("BroadcastingServiceProvider: Broadcasting services booted successfully")
	return nil
}

// registerBroadcastingRoutes registers all broadcasting and WebSocket routes
func (p *BroadcastingServiceProvider) registerBroadcastingRoutes(r *router.Router, app *framework.Application) {
	app.GetLogger().Info("BroadcastingServiceProvider: Starting to register broadcasting routes")

	// Get WebSocket handler from container
	wsHandler, err := app.Make("websocket_handler")
	if err != nil {
		app.GetLogger().Error("Failed to get WebSocket handler: " + err.Error())
		return
	}
	app.GetLogger().Info("BroadcastingServiceProvider: WebSocket handler retrieved successfully")

	// Get channel auth middleware from container
	authMiddleware, err := app.Make("channel_auth_middleware")
	if err != nil {
		app.GetLogger().Error("Failed to get channel auth middleware: " + err.Error())
		return
	}
	app.GetLogger().Info("BroadcastingServiceProvider: Channel auth middleware retrieved successfully")

	// Register WebSocket route
	r.GET("/broadcasting/socket", func(c *gin.Context) {
		handler := wsHandler.(*broadcasting.WebSocketHandler)
		handler.HandleWebSocket(c.Writer, c.Request)
	})
	app.GetLogger().Info("BroadcastingServiceProvider: WebSocket route registered at /broadcasting/socket")

	// Register channel authentication route
	r.POST("/broadcasting/auth", func(c *gin.Context) {
		middleware := authMiddleware.(*middleware.ChannelAuthMiddleware)
		middleware.ValidateChannelAuth()(c)
	})
	app.GetLogger().Info("BroadcastingServiceProvider: Channel auth route registered at /broadcasting/auth")

	app.GetLogger().Info("BroadcastingServiceProvider: Broadcasting routes registered successfully")
}
