package providers

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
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
		broadcaster := app.MustMake("broadcaster").(broadcasting.Broadcaster)
		wsHandler := app.MustMake("websocket_handler").(*broadcasting.WebSocketHandler)
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			panic(err) // In production, handle this properly
		}
		return api.NewWebSocketController(broadcaster, wsHandler, internalLogger)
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
	// Get services from container
	wsController := app.MustMake("websocket_controller").(*api.WebSocketController)
	channelAuth := app.MustMake("channel_auth_middleware").(*middleware.ChannelAuthMiddleware)

	// Basic WebSocket connection
	r.GET("/ws", wsController.HandleWebSocket)

	// Broadcasting routes
	broadcastingGroup := r.Group("/broadcasting")
	{
		// Channel authentication for private/presence channels
		broadcastingGroup.POST("/auth", channelAuth.ValidateChannelAuth(), wsController.HandleChannelAuth)

		// WebSocket connection with app key (Echo compatible)
		broadcastingGroup.GET("/ws/:app_key", wsController.HandleEchoWebSocket)

		// Get users in a presence channel (requires auth for private/presence channels)
		broadcastingGroup.GET("/channel/:channel/users", channelAuth.AuthenticateChannel(), wsController.HandleChannelUsers)

		// Get channel information (requires auth for private/presence channels)
		broadcastingGroup.GET("/channel/:channel", channelAuth.AuthenticateChannel(), wsController.HandleChannelInfo)

		// Server-side event triggering (requires authentication)
		broadcastingGroup.POST("/events", channelAuth.RequireChannelAuth(), wsController.HandleTriggerEvent)

		// Batch event triggering (requires authentication)
		broadcastingGroup.POST("/batch_events", channelAuth.RequireChannelAuth(), wsController.HandleBatchEvents)
	}

	// Real-time API endpoints
	realtimeGroup := r.Group("/api/v1/realtime")
	{
		// Get connection info
		realtimeGroup.GET("/info", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"websocket_url": "/ws",
				"auth_endpoint": "/broadcasting/auth",
				"app_key":       "app-key", // This should come from config
				"cluster":       "mt1",     // This should come from config
			})
		})

		// Channel subscription endpoint (alternative to WebSocket)
		realtimeGroup.POST("/subscribe", channelAuth.AuthenticateChannel(), wsController.HandleSubscribe)

		// Channel unsubscribe endpoint
		realtimeGroup.POST("/unsubscribe", channelAuth.AuthenticateChannel(), wsController.HandleUnsubscribe)

		// Send message to channel
		realtimeGroup.POST("/channels/:channel/events", channelAuth.AuthenticateChannel(), wsController.HandleSendMessage)
	}

	// Echo server compatible endpoints
	echoGroup := r.Group("/app")
	{
		// WebSocket connection with app key
		echoGroup.GET("/:key", wsController.HandleEchoWebSocket)
	}

	// Server-sent events endpoint for browsers that don't support WebSockets
	r.GET("/events", wsController.HandleServerSentEvents)
}
