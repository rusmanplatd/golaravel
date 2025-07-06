package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// WebSocketController handles WebSocket connections and real-time communication
type WebSocketController struct {
	broadcaster    broadcasting.Broadcaster
	wsHandler      *broadcasting.WebSocketHandler
	logger         logger.Logger
	upgrader       websocket.Upgrader
	allowedOrigins []string
	appKey         string
}

// NewWebSocketController creates a new WebSocket controller
func NewWebSocketController(broadcaster broadcasting.Broadcaster, wsHandler *broadcasting.WebSocketHandler, logger logger.Logger) *WebSocketController {
	return &WebSocketController{
		broadcaster: broadcaster,
		wsHandler:   wsHandler,
		logger:      logger,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// Allow all origins in development - should be configurable
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		allowedOrigins: []string{"*"}, // Should come from config
		appKey:         "app-key",     // Should come from config
	}
}

// HandleWebSocket handles WebSocket connection requests
func (c *WebSocketController) HandleWebSocket(ctx *gin.Context) {
	// Delegate to the WebSocketHandler
	c.wsHandler.HandleWebSocket(ctx.Writer, ctx.Request)
}

// HandleEchoWebSocket handles Echo-compatible WebSocket connections
func (c *WebSocketController) HandleEchoWebSocket(ctx *gin.Context) {
	appKey := ctx.Param("key")
	if appKey != c.appKey {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid app key", nil)
		return
	}

	c.HandleWebSocket(ctx)
}

// HandleChannelAuth handles channel authentication for private/presence channels
func (c *WebSocketController) HandleChannelAuth(ctx *gin.Context) {
	var authRequest struct {
		SocketID    string `json:"socket_id" binding:"required"`
		ChannelName string `json:"channel_name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&authRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Extract user ID from request (should be authenticated)
	userID := c.getUserIDFromContext(ctx)
	if userID == "" {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Check if user can access the channel
	canAccess := c.authorizeChannel(userID, authRequest.ChannelName)
	if !canAccess {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Access denied to channel", nil)
		return
	}

	// Generate authentication signature (simplified)
	auth := c.generateChannelAuth(authRequest.SocketID, authRequest.ChannelName, userID)

	helpers.SuccessResponse(ctx, gin.H{
		"auth":         auth,
		"channel_data": c.getChannelData(userID, authRequest.ChannelName),
	})
}

// HandleChannelUsers returns users in a presence channel
func (c *WebSocketController) HandleChannelUsers(ctx *gin.Context) {
	channelName := ctx.Param("channel")

	// Check if it's a presence channel
	if !strings.HasPrefix(channelName, "presence-") {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Not a presence channel", nil)
		return
	}

	// Get presence data if broadcaster supports it
	if broadcastManager, ok := c.broadcaster.(*broadcasting.BroadcastManager); ok {
		presenceData, err := broadcastManager.GetPresenceChannelData(channelName)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Channel not found", err)
			return
		}

		helpers.SuccessResponse(ctx, presenceData)
		return
	}

	// Fallback to basic connection info
	connections := c.broadcaster.GetChannelConnections(channelName)
	users := make([]gin.H, 0, len(connections))

	for _, conn := range connections {
		if conn.GetUserID() != "" {
			users = append(users, gin.H{
				"id": conn.GetUserID(),
				// Add more user data as needed
			})
		}
	}

	helpers.SuccessResponse(ctx, gin.H{
		"count": len(users),
		"users": users,
	})
}

// HandleChannelInfo returns information about a channel
func (c *WebSocketController) HandleChannelInfo(ctx *gin.Context) {
	channelName := ctx.Param("channel")

	connections := c.broadcaster.GetChannelConnections(channelName)

	info := gin.H{
		"occupied":           len(connections) > 0,
		"subscription_count": len(connections),
	}

	// Add user count for presence channels
	if strings.HasPrefix(channelName, "presence-") {
		userCount := 0
		for _, conn := range connections {
			if conn.GetUserID() != "" {
				userCount++
			}
		}
		info["user_count"] = userCount
	}

	helpers.SuccessResponse(ctx, info)
}

// HandleTriggerEvent handles server-side event triggering
func (c *WebSocketController) HandleTriggerEvent(ctx *gin.Context) {
	var eventRequest struct {
		Name     string                 `json:"name" binding:"required"`
		Data     map[string]interface{} `json:"data"`
		Channel  string                 `json:"channel"`
		Channels []string               `json:"channels"`
		SocketID string                 `json:"socket_id,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&eventRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Determine channels to broadcast to
	channels := eventRequest.Channels
	if eventRequest.Channel != "" {
		channels = append(channels, eventRequest.Channel)
	}

	if len(channels) == 0 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No channels specified", nil)
		return
	}

	// Create broadcast event
	broadcastEvent := broadcasting.NewBaseBroadcastEvent(
		eventRequest.Name,
		channels,
		eventRequest.Data,
	)

	// Broadcast the event
	err := c.broadcaster.Broadcast(broadcastEvent)
	if err != nil {
		c.logger.Error("Failed to broadcast event",
			logger.String("event", eventRequest.Name),
			logger.ErrorField(err))
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to broadcast event", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Event broadcasted successfully",
	})
}

// HandleBatchEvents handles batch event triggering
func (c *WebSocketController) HandleBatchEvents(ctx *gin.Context) {
	var batchRequest struct {
		Batch []struct {
			Name     string                 `json:"name" binding:"required"`
			Data     map[string]interface{} `json:"data"`
			Channel  string                 `json:"channel"`
			Channels []string               `json:"channels"`
		} `json:"batch" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&batchRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	results := make([]gin.H, 0, len(batchRequest.Batch))

	for _, eventReq := range batchRequest.Batch {
		// Determine channels
		channels := eventReq.Channels
		if eventReq.Channel != "" {
			channels = append(channels, eventReq.Channel)
		}

		if len(channels) == 0 {
			results = append(results, gin.H{
				"success": false,
				"error":   "No channels specified",
			})
			continue
		}

		// Create and broadcast event
		broadcastEvent := broadcasting.NewBaseBroadcastEvent(
			eventReq.Name,
			channels,
			eventReq.Data,
		)

		err := c.broadcaster.Broadcast(broadcastEvent)
		if err != nil {
			results = append(results, gin.H{
				"success": false,
				"error":   err.Error(),
			})
		} else {
			results = append(results, gin.H{
				"success": true,
			})
		}
	}

	helpers.SuccessResponse(ctx, gin.H{
		"batch": results,
	})
}

// HandleSubscribe handles channel subscription via HTTP
func (c *WebSocketController) HandleSubscribe(ctx *gin.Context) {
	var subscribeRequest struct {
		Channel string `json:"channel" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&subscribeRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// This would typically store the subscription in a database or cache
	// For now, just return success
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Subscribed to channel",
		"channel": subscribeRequest.Channel,
	})
}

// HandleUnsubscribe handles channel unsubscription via HTTP
func (c *WebSocketController) HandleUnsubscribe(ctx *gin.Context) {
	var unsubscribeRequest struct {
		Channel string `json:"channel" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&unsubscribeRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// This would typically remove the subscription from database or cache
	// For now, just return success
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Unsubscribed from channel",
		"channel": unsubscribeRequest.Channel,
	})
}

// HandleSendMessage handles sending messages to channels
func (c *WebSocketController) HandleSendMessage(ctx *gin.Context) {
	channelName := ctx.Param("channel")

	var messageRequest struct {
		Name string                 `json:"name" binding:"required"`
		Data map[string]interface{} `json:"data"`
	}

	if err := ctx.ShouldBindJSON(&messageRequest); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get user ID from context
	userID := c.getUserIDFromContext(ctx)

	// Create broadcast event
	broadcastEvent := broadcasting.NewBaseBroadcastEvent(
		messageRequest.Name,
		[]string{channelName},
		messageRequest.Data,
	)

	// Add user information to data
	if userID != "" {
		broadcastEvent.AddData("user_id", userID)
	}

	// Broadcast the event
	err := c.broadcaster.BroadcastToChannel(channelName, broadcastEvent)
	if err != nil {
		c.logger.Error("Failed to send message to channel",
			logger.String("channel", channelName),
			logger.String("event", messageRequest.Name),
			logger.ErrorField(err))
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to send message", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Message sent successfully",
	})
}

// HandleServerSentEvents handles server-sent events for browsers without WebSocket support
func (c *WebSocketController) HandleServerSentEvents(ctx *gin.Context) {
	// Set SSE headers
	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")
	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Header("Access-Control-Allow-Headers", "Cache-Control")

	// Get channels from query parameters
	channels := ctx.QueryArray("channels")
	if len(channels) == 0 {
		channels = []string{"public"}
	}

	// Create a channel to receive events
	eventChan := make(chan []byte, 100)
	defer close(eventChan)

	// This is a simplified implementation
	// In a real implementation, you would subscribe to the channels
	// and forward events to the SSE stream

	// Send initial connection event
	ctx.Writer.Write([]byte("data: {\"event\":\"connected\",\"data\":{}}\n\n"))
	ctx.Writer.Flush()

	// Keep connection alive with periodic heartbeat
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Request.Context().Done():
			return
		case <-ticker.C:
			// Send heartbeat
			ctx.Writer.Write([]byte("data: {\"event\":\"heartbeat\",\"data\":{}}\n\n"))
			ctx.Writer.Flush()
		case event := <-eventChan:
			// Send event data
			ctx.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", event)))
			ctx.Writer.Flush()
		}
	}
}

// Helper methods

func (c *WebSocketController) getUserIDFromRequest(r *http.Request) string {
	// Extract user ID from JWT token, session, or query parameter
	// This is a simplified implementation
	if userID := r.URL.Query().Get("user_id"); userID != "" {
		return userID
	}
	return "anonymous"
}

func (c *WebSocketController) getUserIDFromContext(ctx *gin.Context) string {
	// Extract user ID from Gin context (set by auth middleware)
	if userID, exists := ctx.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return c.getUserIDFromRequest(ctx.Request)
}

func (c *WebSocketController) authorizeChannel(userID, channelName string) bool {
	// Implement channel authorization logic
	// For private channels, check if user has access
	// For presence channels, check if user can join

	if strings.HasPrefix(channelName, "private-") || strings.HasPrefix(channelName, "presence-") {
		// For now, allow all authenticated users
		return userID != "" && userID != "anonymous"
	}

	// Public channels are open to all
	return true
}

func (c *WebSocketController) generateChannelAuth(socketID, channelName, userID string) string {
	// Generate authentication signature for channel
	// This should use HMAC with a secret key
	// For now, return a simple concatenated string
	return fmt.Sprintf("%s:%s:%s", socketID, channelName, userID)
}

func (c *WebSocketController) getChannelData(userID, channelName string) string {
	// Return channel-specific data for presence channels
	if strings.HasPrefix(channelName, "presence-") {
		data := map[string]interface{}{
			"user_id": userID,
			"user_info": map[string]interface{}{
				"id": userID,
				// Add more user data as needed
			},
		}

		if jsonData, err := json.Marshal(data); err == nil {
			return string(jsonData)
		}
	}

	return "{}"
}

// BroadcastUserEvent broadcasts a user-specific event
func (c *WebSocketController) BroadcastUserEvent(userID, eventName string, data map[string]interface{}) error {
	event := events.NewUserOnlineEvent(userID, "username") // This should get actual username
	return c.broadcaster.BroadcastToUser(userID, event)
}

// BroadcastSystemEvent broadcasts a system-wide event
func (c *WebSocketController) BroadcastSystemEvent(eventName string, data map[string]interface{}) error {
	event := events.NewSystemAnnouncementEvent("System", "System message", "info")
	return c.broadcaster.Broadcast(event)
}
