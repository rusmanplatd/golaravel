package broadcasting

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// EchoServer provides Laravel Echo-like functionality
type EchoServer struct {
	broadcaster Broadcaster
	upgrader    websocket.Upgrader
	logger      logger.Logger
	apps        map[string]*EchoApp
	mu          sync.RWMutex

	// Configuration
	maxConnections int
	pingInterval   time.Duration
	pongTimeout    time.Duration

	// Statistics
	totalConnections  int64
	activeConnections int64
}

// EchoApp represents an application configuration
type EchoApp struct {
	ID             string
	Key            string
	Secret         string
	MaxConnections int
	EnableStats    bool
	EnablePresence bool
	EnablePrivate  bool
	connections    map[string]*EchoConnection
	mu             sync.RWMutex
}

// EchoConnection represents a WebSocket connection in Echo server
type EchoConnection struct {
	ID            string
	AppID         string
	UserID        string
	SocketID      string
	conn          *websocket.Conn
	channels      map[string]bool
	authenticated bool
	lastPing      time.Time
	mu            sync.RWMutex
	logger        logger.Logger
	closeChan     chan struct{}
	sendChan      chan []byte
}

// EchoMessage represents a message in Echo protocol
type EchoMessage struct {
	Event   string                 `json:"event"`
	Channel string                 `json:"channel,omitempty"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// EchoAuthRequest represents an authentication request
type EchoAuthRequest struct {
	SocketID    string `json:"socket_id"`
	ChannelName string `json:"channel_name"`
	Auth        string `json:"auth,omitempty"`
	ChannelData string `json:"channel_data,omitempty"`
}

// EchoAuthResponse represents an authentication response
type EchoAuthResponse struct {
	Auth        string `json:"auth"`
	ChannelData string `json:"channel_data,omitempty"`
}

// NewEchoServer creates a new Echo server
func NewEchoServer(broadcaster Broadcaster, logger logger.Logger) *EchoServer {
	return &EchoServer{
		broadcaster: broadcaster,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		logger:         logger,
		apps:           make(map[string]*EchoApp),
		maxConnections: 10000,
		pingInterval:   30 * time.Second,
		pongTimeout:    60 * time.Second,
	}
}

// RegisterApp registers an application
func (es *EchoServer) RegisterApp(app *EchoApp) {
	es.mu.Lock()
	defer es.mu.Unlock()

	app.connections = make(map[string]*EchoConnection)
	es.apps[app.Key] = app

	es.logger.Info("Echo app registered",
		logger.String("app_id", app.ID),
		logger.String("app_key", app.Key))
}

// HandleWebSocket handles WebSocket connections for Echo protocol
func (es *EchoServer) HandleWebSocket(c *gin.Context) {
	appKey := c.Param("app_key")
	if appKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "App key is required"})
		return
	}

	es.mu.RLock()
	app, exists := es.apps[appKey]
	es.mu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "App not found"})
		return
	}

	// Upgrade connection
	conn, err := es.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		es.logger.Error("Failed to upgrade WebSocket connection", logger.ErrorField(err))
		return
	}

	// Create Echo connection
	echoConn := es.createConnection(app, conn)

	es.logger.Info("New Echo WebSocket connection",
		logger.String("app_key", appKey),
		logger.String("connection_id", echoConn.ID),
		logger.String("socket_id", echoConn.SocketID))

	// Handle connection
	go es.handleConnection(echoConn)
}

// HandleAuth handles channel authentication
func (es *EchoServer) HandleAuth(c *gin.Context) {
	var authReq EchoAuthRequest
	if err := c.ShouldBindJSON(&authReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Validate channel name
	if !es.isValidChannelName(authReq.ChannelName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid channel name"})
		return
	}

	// For private channels, validate authentication
	if strings.HasPrefix(authReq.ChannelName, "private-") {
		if !es.validatePrivateChannelAuth(authReq) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Authentication failed"})
			return
		}
	}

	// For presence channels, validate and get user data
	if strings.HasPrefix(authReq.ChannelName, "presence-") {
		if !es.validatePresenceChannelAuth(authReq) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Authentication failed"})
			return
		}
	}

	// Generate auth signature
	auth := es.generateAuthSignature(authReq.SocketID, authReq.ChannelName)

	response := EchoAuthResponse{
		Auth: auth,
	}

	// Add channel data for presence channels
	if strings.HasPrefix(authReq.ChannelName, "presence-") {
		response.ChannelData = es.getChannelData(authReq)
	}

	c.JSON(http.StatusOK, response)
}

// HandleStats returns server statistics
func (es *EchoServer) HandleStats(c *gin.Context) {
	es.mu.RLock()
	defer es.mu.RUnlock()

	stats := gin.H{
		"total_connections":  es.totalConnections,
		"active_connections": es.activeConnections,
		"apps":               len(es.apps),
	}

	// Add per-app statistics
	appStats := make(map[string]interface{})
	for key, app := range es.apps {
		app.mu.RLock()
		appStats[key] = gin.H{
			"connections": len(app.connections),
		}
		app.mu.RUnlock()
	}
	stats["app_stats"] = appStats

	c.JSON(http.StatusOK, stats)
}

// HandleChannels returns channel information
func (es *EchoServer) HandleChannels(c *gin.Context) {
	prefix := c.Query("filter_by_prefix")
	info := c.Query("info")

	channels := make(map[string]interface{})

	es.mu.RLock()
	for _, app := range es.apps {
		app.mu.RLock()
		for _, conn := range app.connections {
			conn.mu.RLock()
			for channelName := range conn.channels {
				if prefix == "" || strings.HasPrefix(channelName, prefix) {
					if _, exists := channels[channelName]; !exists {
						channelInfo := gin.H{}

						if strings.Contains(info, "user_count") {
							channelInfo["user_count"] = es.getChannelUserCount(channelName)
						}

						if strings.Contains(info, "subscription_count") {
							channelInfo["subscription_count"] = es.getChannelSubscriptionCount(channelName)
						}

						channels[channelName] = channelInfo
					}
				}
			}
			conn.mu.RUnlock()
		}
		app.mu.RUnlock()
	}
	es.mu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"channels": channels,
	})
}

// HandleChannelUsers returns users in a presence channel
func (es *EchoServer) HandleChannelUsers(c *gin.Context) {
	channelName := c.Param("channel")

	if !strings.HasPrefix(channelName, "presence-") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only presence channels supported"})
		return
	}

	users := es.getPresenceChannelUsers(channelName)

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

// createConnection creates a new Echo connection
func (es *EchoServer) createConnection(app *EchoApp, conn *websocket.Conn) *EchoConnection {
	connID := generateConnectionID()
	socketID := generateSocketID()

	echoConn := &EchoConnection{
		ID:        connID,
		AppID:     app.ID,
		SocketID:  socketID,
		conn:      conn,
		channels:  make(map[string]bool),
		lastPing:  time.Now(),
		logger:    es.logger,
		closeChan: make(chan struct{}),
		sendChan:  make(chan []byte, 256),
	}

	// Add to app connections
	app.mu.Lock()
	app.connections[connID] = echoConn
	app.mu.Unlock()

	// Update statistics
	es.mu.Lock()
	es.totalConnections++
	es.activeConnections++
	es.mu.Unlock()

	return echoConn
}

// handleConnection handles a WebSocket connection
func (es *EchoServer) handleConnection(echoConn *EchoConnection) {
	defer es.closeConnection(echoConn)

	// Send connection established event
	es.sendConnectionEstablished(echoConn)

	// Start ping/pong handling
	go es.handlePingPong(echoConn)
	go es.handleSending(echoConn)

	// Set read deadline
	echoConn.conn.SetReadDeadline(time.Now().Add(es.pongTimeout))

	// Set pong handler
	echoConn.conn.SetPongHandler(func(string) error {
		echoConn.mu.Lock()
		echoConn.lastPing = time.Now()
		echoConn.mu.Unlock()
		echoConn.conn.SetReadDeadline(time.Now().Add(es.pongTimeout))
		return nil
	})

	// Handle incoming messages
	for {
		_, messageData, err := echoConn.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				es.logger.Error("WebSocket error", logger.ErrorField(err))
			}
			break
		}

		if err := es.handleMessage(echoConn, messageData); err != nil {
			es.logger.Error("Failed to handle message",
				logger.String("connection_id", echoConn.ID),
				logger.ErrorField(err))
		}
	}
}

// handleMessage handles incoming messages
func (es *EchoServer) handleMessage(echoConn *EchoConnection, messageData []byte) error {
	var msg EchoMessage
	if err := json.Unmarshal(messageData, &msg); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	switch msg.Event {
	case "pusher:subscribe":
		return es.handleSubscribe(echoConn, msg)
	case "pusher:unsubscribe":
		return es.handleUnsubscribe(echoConn, msg)
	case "pusher:ping":
		return es.handlePing(echoConn)
	case "client-event":
		return es.handleClientEvent(echoConn, msg)
	default:
		es.logger.Warn("Unknown message event",
			logger.String("event", msg.Event),
			logger.String("connection_id", echoConn.ID))
	}

	return nil
}

// handleSubscribe handles channel subscription
func (es *EchoServer) handleSubscribe(echoConn *EchoConnection, msg EchoMessage) error {
	channelName := msg.Channel
	if channelName == "" {
		return fmt.Errorf("channel name is required")
	}

	// Validate channel access
	if !es.canAccessChannel(echoConn, channelName) {
		return es.sendSubscriptionError(echoConn, channelName, "Access denied")
	}

	// Add to channels
	echoConn.mu.Lock()
	echoConn.channels[channelName] = true
	echoConn.mu.Unlock()

	// Send subscription succeeded
	if err := es.sendSubscriptionSucceeded(echoConn, channelName); err != nil {
		return err
	}

	// Handle presence channel join
	if strings.HasPrefix(channelName, "presence-") {
		return es.handlePresenceJoin(echoConn, channelName)
	}

	return nil
}

// handleUnsubscribe handles channel unsubscription
func (es *EchoServer) handleUnsubscribe(echoConn *EchoConnection, msg EchoMessage) error {
	channelName := msg.Channel
	if channelName == "" {
		return fmt.Errorf("channel name is required")
	}

	// Remove from channels
	echoConn.mu.Lock()
	delete(echoConn.channels, channelName)
	echoConn.mu.Unlock()

	// Handle presence channel leave
	if strings.HasPrefix(channelName, "presence-") {
		return es.handlePresenceLeave(echoConn, channelName)
	}

	return nil
}

// handlePing handles ping messages
func (es *EchoServer) handlePing(echoConn *EchoConnection) error {
	return es.sendPong(echoConn)
}

// handleClientEvent handles client-triggered events
func (es *EchoServer) handleClientEvent(echoConn *EchoConnection, msg EchoMessage) error {
	// Only allow client events on private and presence channels
	if !strings.HasPrefix(msg.Channel, "private-") && !strings.HasPrefix(msg.Channel, "presence-") {
		return fmt.Errorf("client events only allowed on private/presence channels")
	}

	// Check if user is subscribed to the channel
	echoConn.mu.RLock()
	subscribed := echoConn.channels[msg.Channel]
	echoConn.mu.RUnlock()

	if !subscribed {
		return fmt.Errorf("not subscribed to channel")
	}

	// Broadcast to other users in the channel
	return es.broadcastClientEvent(echoConn, msg)
}

// sendConnectionEstablished sends connection established event
func (es *EchoServer) sendConnectionEstablished(echoConn *EchoConnection) error {
	response := map[string]interface{}{
		"event": "pusher:connection_established",
		"data": map[string]interface{}{
			"socket_id":        echoConn.SocketID,
			"activity_timeout": 120,
		},
	}

	return es.sendToConnection(echoConn, response)
}

// sendSubscriptionSucceeded sends subscription succeeded event
func (es *EchoServer) sendSubscriptionSucceeded(echoConn *EchoConnection, channelName string) error {
	response := map[string]interface{}{
		"event":   "pusher:subscription_succeeded",
		"channel": channelName,
		"data":    map[string]interface{}{},
	}

	// Add presence data for presence channels
	if strings.HasPrefix(channelName, "presence-") {
		response["data"] = map[string]interface{}{
			"presence": map[string]interface{}{
				"ids":   es.getPresenceChannelUserIDs(channelName),
				"hash":  es.getPresenceChannelUsers(channelName),
				"count": es.getChannelUserCount(channelName),
			},
		}
	}

	return es.sendToConnection(echoConn, response)
}

// sendSubscriptionError sends subscription error
func (es *EchoServer) sendSubscriptionError(echoConn *EchoConnection, channelName, errorMsg string) error {
	response := map[string]interface{}{
		"event":   "pusher:subscription_error",
		"channel": channelName,
		"data": map[string]interface{}{
			"message": errorMsg,
		},
	}

	return es.sendToConnection(echoConn, response)
}

// sendPong sends pong response
func (es *EchoServer) sendPong(echoConn *EchoConnection) error {
	response := map[string]interface{}{
		"event": "pusher:pong",
		"data":  map[string]interface{}{},
	}

	return es.sendToConnection(echoConn, response)
}

// sendToConnection sends data to a connection
func (es *EchoServer) sendToConnection(echoConn *EchoConnection, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	select {
	case echoConn.sendChan <- jsonData:
		return nil
	case <-echoConn.closeChan:
		return fmt.Errorf("connection closed")
	default:
		return fmt.Errorf("send channel full")
	}
}

// handleSending handles sending messages to WebSocket
func (es *EchoServer) handleSending(echoConn *EchoConnection) {
	for {
		select {
		case data := <-echoConn.sendChan:
			echoConn.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := echoConn.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				es.logger.Error("Failed to write message",
					logger.String("connection_id", echoConn.ID),
					logger.ErrorField(err))
				return
			}
		case <-echoConn.closeChan:
			return
		}
	}
}

// handlePingPong handles ping/pong mechanism
func (es *EchoServer) handlePingPong(echoConn *EchoConnection) {
	ticker := time.NewTicker(es.pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			echoConn.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := echoConn.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-echoConn.closeChan:
			return
		}
	}
}

// closeConnection closes a connection and cleans up
func (es *EchoServer) closeConnection(echoConn *EchoConnection) {
	close(echoConn.closeChan)
	echoConn.conn.Close()

	// Remove from app connections
	es.mu.RLock()
	if app, exists := es.apps[echoConn.AppID]; exists {
		app.mu.Lock()
		delete(app.connections, echoConn.ID)
		app.mu.Unlock()
	}
	es.mu.RUnlock()

	// Update statistics
	es.mu.Lock()
	es.activeConnections--
	es.mu.Unlock()

	// Handle presence channel leaves
	echoConn.mu.RLock()
	for channelName := range echoConn.channels {
		if strings.HasPrefix(channelName, "presence-") {
			es.handlePresenceLeave(echoConn, channelName)
		}
	}
	echoConn.mu.RUnlock()

	es.logger.Info("Echo connection closed",
		logger.String("connection_id", echoConn.ID),
		logger.String("socket_id", echoConn.SocketID))
}

// Helper functions for validation and utilities
func (es *EchoServer) isValidChannelName(channelName string) bool {
	// Basic validation - can be extended
	return len(channelName) > 0 && len(channelName) <= 200
}

func (es *EchoServer) canAccessChannel(echoConn *EchoConnection, channelName string) bool {
	// Public channels are always accessible
	if !strings.HasPrefix(channelName, "private-") && !strings.HasPrefix(channelName, "presence-") {
		return true
	}

	// For private/presence channels, check if user is authenticated
	return echoConn.authenticated
}

func (es *EchoServer) validatePrivateChannelAuth(authReq EchoAuthRequest) bool {
	// Implement your authentication logic here
	// For now, just check if auth is provided
	return authReq.Auth != ""
}

func (es *EchoServer) validatePresenceChannelAuth(authReq EchoAuthRequest) bool {
	// Implement your authentication logic here
	// For now, just check if auth and channel_data are provided
	return authReq.Auth != "" && authReq.ChannelData != ""
}

func (es *EchoServer) generateAuthSignature(socketID, channelName string) string {
	// Implement your signature generation logic here
	// This should match your frontend authentication
	return fmt.Sprintf("auth_signature_%s_%s", socketID, channelName)
}

func (es *EchoServer) getChannelData(authReq EchoAuthRequest) string {
	// Return channel data for presence channels
	return authReq.ChannelData
}

func (es *EchoServer) getChannelUserCount(channelName string) int {
	// Implement channel user count logic
	return 0
}

func (es *EchoServer) getChannelSubscriptionCount(channelName string) int {
	// Implement channel subscription count logic
	return 0
}

func (es *EchoServer) getPresenceChannelUsers(channelName string) map[string]interface{} {
	// Implement presence channel users logic
	return make(map[string]interface{})
}

func (es *EchoServer) getPresenceChannelUserIDs(channelName string) []string {
	// Implement presence channel user IDs logic
	return []string{}
}

func (es *EchoServer) handlePresenceJoin(echoConn *EchoConnection, channelName string) error {
	// Implement presence join logic
	return nil
}

func (es *EchoServer) handlePresenceLeave(echoConn *EchoConnection, channelName string) error {
	// Implement presence leave logic
	return nil
}

func (es *EchoServer) broadcastClientEvent(echoConn *EchoConnection, msg EchoMessage) error {
	// Implement client event broadcasting
	return nil
}

// Utility functions
func generateConnectionID() string {
	return fmt.Sprintf("conn_%d", time.Now().UnixNano())
}

func generateSocketID() string {
	return fmt.Sprintf("socket_%d", time.Now().UnixNano())
}
