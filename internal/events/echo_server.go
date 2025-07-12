package events

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// EchoServer represents a Laravel Echo-like server
type EchoServer struct {
	broadcaster    *WebSocketBroadcaster
	authGuard      AuthGuard
	channels       map[string]*EchoChannel
	clients        map[string]*EchoClient
	middleware     []EchoMiddleware
	config         *EchoConfig
	stats          *EchoStats
	mutex          sync.RWMutex
	upgrader       websocket.Upgrader
	shutdownChan   chan struct{}
	isShuttingDown bool
}

// EchoConfig represents Echo server configuration
type EchoConfig struct {
	Host                     string        `json:"host"`
	Port                     int           `json:"port"`
	AllowedOrigins           []string      `json:"allowed_origins"`
	MaxConnections           int           `json:"max_connections"`
	PingInterval             time.Duration `json:"ping_interval"`
	PongTimeout              time.Duration `json:"pong_timeout"`
	ReadTimeout              time.Duration `json:"read_timeout"`
	WriteTimeout             time.Duration `json:"write_timeout"`
	MaxMessageSize           int64         `json:"max_message_size"`
	EnableCompression        bool          `json:"enable_compression"`
	EnableStats              bool          `json:"enable_stats"`
	AuthEndpoint             string        `json:"auth_endpoint"`
	ClientAppKey             string        `json:"client_app_key"`
	ClientAppSecret          string        `json:"client_app_secret"`
	EnableSSL                bool          `json:"enable_ssl"`
	SSLCertPath              string        `json:"ssl_cert_path"`
	SSLKeyPath               string        `json:"ssl_key_path"`
	DatabaseURL              string        `json:"database_url"`
	RedisURL                 string        `json:"redis_url"`
	LogLevel                 string        `json:"log_level"`
	EnableCORS               bool          `json:"enable_cors"`
	EnablePresence           bool          `json:"enable_presence"`
	EnablePrivateChannels    bool          `json:"enable_private_channels"`
	EnableClientEvents       bool          `json:"enable_client_events"`
	MaxChannelsPerConnection int           `json:"max_channels_per_connection"`
	MaxBackpressure          int           `json:"max_backpressure"`
}

// DefaultEchoConfig returns default Echo configuration
func DefaultEchoConfig() *EchoConfig {
	return &EchoConfig{
		Host:                     "localhost",
		Port:                     6001,
		AllowedOrigins:           []string{"*"},
		MaxConnections:           1000,
		PingInterval:             30 * time.Second,
		PongTimeout:              10 * time.Second,
		ReadTimeout:              60 * time.Second,
		WriteTimeout:             10 * time.Second,
		MaxMessageSize:           1024 * 1024, // 1MB
		EnableCompression:        true,
		EnableStats:              true,
		AuthEndpoint:             "/broadcasting/auth",
		ClientAppKey:             "app-key",
		ClientAppSecret:          "app-secret",
		EnableSSL:                false,
		LogLevel:                 "info",
		EnableCORS:               true,
		EnablePresence:           true,
		EnablePrivateChannels:    true,
		EnableClientEvents:       true,
		MaxChannelsPerConnection: 100,
		MaxBackpressure:          64,
	}
}

// EchoStats represents Echo server statistics
type EchoStats struct {
	TotalConnections     int64     `json:"total_connections"`
	CurrentConnections   int64     `json:"current_connections"`
	TotalChannels        int64     `json:"total_channels"`
	TotalMessages        int64     `json:"total_messages"`
	MessagesSent         int64     `json:"messages_sent"`
	MessagesReceived     int64     `json:"messages_received"`
	BytesSent            int64     `json:"bytes_sent"`
	BytesReceived        int64     `json:"bytes_received"`
	Uptime               time.Time `json:"uptime"`
	PeakConnections      int64     `json:"peak_connections"`
	FailedConnections    int64     `json:"failed_connections"`
	ChannelSubscriptions int64     `json:"channel_subscriptions"`
	PresenceUpdates      int64     `json:"presence_updates"`
	ClientEvents         int64     `json:"client_events"`
	mutex                sync.RWMutex
}

// EchoClient represents a connected client
type EchoClient struct {
	ID              string                 `json:"id"`
	UserID          string                 `json:"user_id"`
	SocketID        string                 `json:"socket_id"`
	Connection      *websocket.Conn        `json:"-"`
	Channels        map[string]bool        `json:"channels"`
	PresenceData    map[string]interface{} `json:"presence_data"`
	ConnectedAt     time.Time              `json:"connected_at"`
	LastPingAt      time.Time              `json:"last_ping_at"`
	LastPongAt      time.Time              `json:"last_pong_at"`
	MessageQueue    chan *EchoMessage      `json:"-"`
	IsAuthenticated bool                   `json:"is_authenticated"`
	AppKey          string                 `json:"app_key"`
	UserAgent       string                 `json:"user_agent"`
	IPAddress       string                 `json:"ip_address"`
	mutex           sync.RWMutex
}

// EchoChannel represents a channel
type EchoChannel struct {
	Name            string                                    `json:"name"`
	Type            ChannelType                               `json:"type"`
	Clients         map[string]*EchoClient                    `json:"clients"`
	PresenceData    map[string]map[string]interface{}         `json:"presence_data"`
	CreatedAt       time.Time                                 `json:"created_at"`
	MessageCount    int64                                     `json:"message_count"`
	SubscriberCount int64                                     `json:"subscriber_count"`
	AuthCallback    func(string, map[string]interface{}) bool `json:"-"`
	mutex           sync.RWMutex
}

// EchoMessage represents a message
type EchoMessage struct {
	Event     string                 `json:"event"`
	Channel   string                 `json:"channel,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	SocketID  string                 `json:"socket_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// EchoMiddleware represents Echo middleware
type EchoMiddleware func(ctx context.Context, client *EchoClient, message *EchoMessage, next func() error) error

// AuthGuard represents authentication guard
type AuthGuard interface {
	Authenticate(r *http.Request) (*AuthUser, error)
	AuthorizeChannel(user *AuthUser, channel string, data map[string]interface{}) bool
}

// AuthUser represents an authenticated user
type AuthUser struct {
	ID       string                 `json:"id"`
	Username string                 `json:"username"`
	Email    string                 `json:"email"`
	Data     map[string]interface{} `json:"data"`
}

// NewEchoServer creates a new Echo server
func NewEchoServer(config *EchoConfig) *EchoServer {
	if config == nil {
		config = DefaultEchoConfig()
	}

	return &EchoServer{
		broadcaster:  NewWebSocketBroadcaster(),
		channels:     make(map[string]*EchoChannel),
		clients:      make(map[string]*EchoClient),
		middleware:   []EchoMiddleware{},
		config:       config,
		stats:        &EchoStats{Uptime: time.Now()},
		shutdownChan: make(chan struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return config.EnableCORS || checkOrigin(r, config.AllowedOrigins)
			},
			ReadBufferSize:    1024,
			WriteBufferSize:   1024,
			EnableCompression: config.EnableCompression,
		},
	}
}

// SetAuthGuard sets the authentication guard
func (s *EchoServer) SetAuthGuard(guard AuthGuard) {
	s.authGuard = guard
}

// AddMiddleware adds middleware to the server
func (s *EchoServer) AddMiddleware(middleware EchoMiddleware) {
	s.middleware = append(s.middleware, middleware)
}

// Start starts the Echo server
func (s *EchoServer) Start() error {
	router := gin.Default()

	// Add CORS middleware if enabled
	if s.config.EnableCORS {
		router.Use(s.corsMiddleware())
	}

	// WebSocket endpoint
	router.GET("/app/:key", s.handleWebSocket)

	// Authentication endpoint
	router.POST("/broadcasting/auth", s.handleAuth)

	// Statistics endpoint
	if s.config.EnableStats {
		router.GET("/stats", s.handleStats)
	}

	// Health check endpoint
	router.GET("/health", s.handleHealth)

	// Start ping ticker
	go s.pingTicker()

	// Start cleanup ticker
	go s.cleanupTicker()

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	log.Printf("Echo server starting on %s", addr)

	if s.config.EnableSSL {
		return router.RunTLS(addr, s.config.SSLCertPath, s.config.SSLKeyPath)
	}

	return router.Run(addr)
}

// Stop stops the Echo server
func (s *EchoServer) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isShuttingDown {
		return nil
	}

	s.isShuttingDown = true
	close(s.shutdownChan)

	// Close all client connections
	for _, client := range s.clients {
		client.Connection.Close()
	}

	log.Println("Echo server stopped")
	return nil
}

// handleWebSocket handles WebSocket connections
func (s *EchoServer) handleWebSocket(c *gin.Context) {
	appKey := c.Param("key")
	if appKey != s.config.ClientAppKey {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid app key"})
		return
	}

	// Check connection limit
	s.stats.mutex.RLock()
	currentConnections := s.stats.CurrentConnections
	s.stats.mutex.RUnlock()

	if currentConnections >= int64(s.config.MaxConnections) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Connection limit exceeded"})
		return
	}

	// Upgrade to WebSocket
	conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		s.incrementFailedConnections()
		return
	}

	// Create client
	client := s.createClient(conn, c.Request)

	// Handle client
	go s.handleClient(client)
}

// createClient creates a new client
func (s *EchoServer) createClient(conn *websocket.Conn, r *http.Request) *EchoClient {
	client := &EchoClient{
		ID:           generateClientID(),
		SocketID:     generateSocketID(),
		Connection:   conn,
		Channels:     make(map[string]bool),
		PresenceData: make(map[string]interface{}),
		ConnectedAt:  time.Now(),
		MessageQueue: make(chan *EchoMessage, s.config.MaxBackpressure),
		AppKey:       s.config.ClientAppKey,
		UserAgent:    r.UserAgent(),
		IPAddress:    getClientIP(r),
	}

	// Set connection options
	conn.SetReadLimit(s.config.MaxMessageSize)
	conn.SetReadDeadline(time.Now().Add(s.config.ReadTimeout))
	conn.SetPongHandler(func(string) error {
		client.LastPongAt = time.Now()
		conn.SetReadDeadline(time.Now().Add(s.config.ReadTimeout))
		return nil
	})

	// Add to clients
	s.mutex.Lock()
	s.clients[client.ID] = client
	s.mutex.Unlock()

	// Update stats
	s.incrementConnections()

	return client
}

// handleClient handles a client connection
func (s *EchoServer) handleClient(client *EchoClient) {
	defer s.cleanupClient(client)

	// Send connection established message
	s.sendToClient(client, &EchoMessage{
		Event: "pusher:connection_established",
		Data: map[string]interface{}{
			"socket_id":        client.SocketID,
			"activity_timeout": s.config.PingInterval.Seconds(),
		},
		Timestamp: time.Now(),
	})

	// Start message sender
	go s.clientMessageSender(client)

	// Handle incoming messages
	for {
		var message EchoMessage
		if err := client.Connection.ReadJSON(&message); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		message.Timestamp = time.Now()
		s.incrementMessagesReceived()

		// Process message through middleware
		if err := s.processMessage(client, &message); err != nil {
			log.Printf("Message processing error: %v", err)
		}
	}
}

// processMessage processes a message through middleware
func (s *EchoServer) processMessage(client *EchoClient, message *EchoMessage) error {
	ctx := context.Background()

	// Apply middleware
	var next func() error
	next = func() error {
		return s.handleMessage(client, message)
	}

	for i := len(s.middleware) - 1; i >= 0; i-- {
		middleware := s.middleware[i]
		currentNext := next
		next = func() error {
			return middleware(ctx, client, message, currentNext)
		}
	}

	return next()
}

// handleMessage handles a client message
func (s *EchoServer) handleMessage(client *EchoClient, message *EchoMessage) error {
	switch message.Event {
	case "pusher:subscribe":
		return s.handleSubscribe(client, message)
	case "pusher:unsubscribe":
		return s.handleUnsubscribe(client, message)
	case "pusher:ping":
		return s.handlePing(client, message)
	default:
		// Handle client events
		if s.config.EnableClientEvents && strings.HasPrefix(message.Event, "client-") {
			return s.handleClientEvent(client, message)
		}
		return fmt.Errorf("unknown event: %s", message.Event)
	}
}

// handleSubscribe handles channel subscription
func (s *EchoServer) handleSubscribe(client *EchoClient, message *EchoMessage) error {
	channelName, ok := message.Data["channel"].(string)
	if !ok {
		return fmt.Errorf("invalid channel name")
	}

	// Check if client can subscribe to more channels
	if len(client.Channels) >= s.config.MaxChannelsPerConnection {
		return fmt.Errorf("max channels per connection exceeded")
	}

	// Get or create channel
	channel := s.getOrCreateChannel(channelName)

	// Check authorization for private/presence channels
	if channel.Type != PublicChannel {
		if !s.authorizeChannel(client, channel, message.Data) {
			return s.sendToClient(client, &EchoMessage{
				Event:   "pusher:subscription_error",
				Channel: channelName,
				Data: map[string]interface{}{
					"type":   "AuthError",
					"error":  "Unauthorized",
					"status": 401,
				},
				Timestamp: time.Now(),
			})
		}
	}

	// Subscribe client to channel
	s.subscribeClientToChannel(client, channel)

	// Send subscription success
	response := &EchoMessage{
		Event:     "pusher:subscription_succeeded",
		Channel:   channelName,
		Data:      map[string]interface{}{},
		Timestamp: time.Now(),
	}

	// Add presence data for presence channels
	if channel.Type == PresenceChannel {
		response.Data["presence"] = map[string]interface{}{
			"count": channel.SubscriberCount,
			"ids":   s.getChannelUserIDs(channel),
			"hash":  s.getChannelPresenceHash(channel),
		}
	}

	return s.sendToClient(client, response)
}

// handleUnsubscribe handles channel unsubscription
func (s *EchoServer) handleUnsubscribe(client *EchoClient, message *EchoMessage) error {
	channelName, ok := message.Data["channel"].(string)
	if !ok {
		return fmt.Errorf("invalid channel name")
	}

	// Unsubscribe client from channel
	s.unsubscribeClientFromChannel(client, channelName)

	return nil
}

// handlePing handles ping messages
func (s *EchoServer) handlePing(client *EchoClient, message *EchoMessage) error {
	client.LastPingAt = time.Now()

	return s.sendToClient(client, &EchoMessage{
		Event:     "pusher:pong",
		Data:      map[string]interface{}{},
		Timestamp: time.Now(),
	})
}

// handleClientEvent handles client events
func (s *EchoServer) handleClientEvent(client *EchoClient, message *EchoMessage) error {
	if message.Channel == "" {
		return fmt.Errorf("channel required for client events")
	}

	// Check if client is subscribed to the channel
	if !client.Channels[message.Channel] {
		return fmt.Errorf("client not subscribed to channel")
	}

	// Get channel
	channel := s.getChannel(message.Channel)
	if channel == nil {
		return fmt.Errorf("channel not found")
	}

	// Only allow client events on private/presence channels
	if channel.Type == PublicChannel {
		return fmt.Errorf("client events not allowed on public channels")
	}

	// Broadcast to other clients in the channel
	return s.broadcastToChannel(channel, message, client.SocketID)
}

// sendToClient sends a message to a client
func (s *EchoServer) sendToClient(client *EchoClient, message *EchoMessage) error {
	select {
	case client.MessageQueue <- message:
		return nil
	default:
		return fmt.Errorf("client message queue full")
	}
}

// clientMessageSender sends messages to a client
func (s *EchoServer) clientMessageSender(client *EchoClient) {
	ticker := time.NewTicker(s.config.WriteTimeout)
	defer ticker.Stop()

	for {
		select {
		case message := <-client.MessageQueue:
			client.Connection.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
			if err := client.Connection.WriteJSON(message); err != nil {
				log.Printf("Error sending message to client %s: %v", client.ID, err)
				return
			}
			s.incrementMessagesSent()

		case <-ticker.C:
			client.Connection.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
			if err := client.Connection.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-s.shutdownChan:
			return
		}
	}
}

// getOrCreateChannel gets or creates a channel
func (s *EchoServer) getOrCreateChannel(name string) *EchoChannel {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if channel, exists := s.channels[name]; exists {
		return channel
	}

	channelType := PublicChannel
	if isPrivateChannel(name) {
		channelType = PrivateChannel
	} else if isPresenceChannel(name) {
		channelType = PresenceChannel
	}

	channel := &EchoChannel{
		Name:         name,
		Type:         channelType,
		Clients:      make(map[string]*EchoClient),
		PresenceData: make(map[string]map[string]interface{}),
		CreatedAt:    time.Now(),
	}

	s.channels[name] = channel
	s.incrementTotalChannels()

	return channel
}

// getChannel gets a channel by name
func (s *EchoServer) getChannel(name string) *EchoChannel {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.channels[name]
}

// subscribeClientToChannel subscribes a client to a channel
func (s *EchoServer) subscribeClientToChannel(client *EchoClient, channel *EchoChannel) {
	client.mutex.Lock()
	client.Channels[channel.Name] = true
	client.mutex.Unlock()

	channel.mutex.Lock()
	channel.Clients[client.ID] = client
	channel.SubscriberCount++
	channel.mutex.Unlock()

	s.incrementChannelSubscriptions()

	// Send member added event for presence channels
	if channel.Type == PresenceChannel && client.IsAuthenticated {
		s.broadcastToChannel(channel, &EchoMessage{
			Event:   "pusher:member_added",
			Channel: channel.Name,
			Data: map[string]interface{}{
				"user_id":   client.UserID,
				"user_info": client.PresenceData,
			},
			Timestamp: time.Now(),
		}, client.SocketID)
	}
}

// unsubscribeClientFromChannel unsubscribes a client from a channel
func (s *EchoServer) unsubscribeClientFromChannel(client *EchoClient, channelName string) {
	client.mutex.Lock()
	delete(client.Channels, channelName)
	client.mutex.Unlock()

	channel := s.getChannel(channelName)
	if channel != nil {
		channel.mutex.Lock()
		delete(channel.Clients, client.ID)
		channel.SubscriberCount--
		channel.mutex.Unlock()

		// Send member removed event for presence channels
		if channel.Type == PresenceChannel && client.IsAuthenticated {
			s.broadcastToChannel(channel, &EchoMessage{
				Event:   "pusher:member_removed",
				Channel: channelName,
				Data: map[string]interface{}{
					"user_id": client.UserID,
				},
				Timestamp: time.Now(),
			}, client.SocketID)
		}

		// Remove empty channels
		if channel.SubscriberCount == 0 {
			s.removeChannel(channelName)
		}
	}
}

// broadcastToChannel broadcasts a message to all clients in a channel
func (s *EchoServer) broadcastToChannel(channel *EchoChannel, message *EchoMessage, excludeSocketID string) error {
	channel.mutex.RLock()
	clients := make([]*EchoClient, 0, len(channel.Clients))
	for _, client := range channel.Clients {
		if client.SocketID != excludeSocketID {
			clients = append(clients, client)
		}
	}
	channel.mutex.RUnlock()

	for _, client := range clients {
		s.sendToClient(client, message)
	}

	channel.mutex.Lock()
	channel.MessageCount++
	channel.mutex.Unlock()

	return nil
}

// authorizeChannel authorizes a client for a channel
func (s *EchoServer) authorizeChannel(client *EchoClient, channel *EchoChannel, data map[string]interface{}) bool {
	if s.authGuard == nil {
		return false
	}

	// For now, we'll implement a simple authorization check
	// TODO: In a real implementation, this would validate signatures, etc.
	return true
}

// removeChannel removes an empty channel
func (s *EchoServer) removeChannel(name string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.channels, name)
}

// cleanupClient cleans up a client connection
func (s *EchoServer) cleanupClient(client *EchoClient) {
	// Remove from all channels
	for channelName := range client.Channels {
		s.unsubscribeClientFromChannel(client, channelName)
	}

	// Remove from clients
	s.mutex.Lock()
	delete(s.clients, client.ID)
	s.mutex.Unlock()

	// Close connection
	client.Connection.Close()

	// Update stats
	s.decrementConnections()
}

// Utility methods

// getChannelUserIDs returns user IDs in a channel
func (s *EchoServer) getChannelUserIDs(channel *EchoChannel) []string {
	channel.mutex.RLock()
	defer channel.mutex.RUnlock()

	var userIDs []string
	for _, client := range channel.Clients {
		if client.IsAuthenticated {
			userIDs = append(userIDs, client.UserID)
		}
	}
	return userIDs
}

// getChannelPresenceHash returns presence data hash for a channel
func (s *EchoServer) getChannelPresenceHash(channel *EchoChannel) map[string]interface{} {
	channel.mutex.RLock()
	defer channel.mutex.RUnlock()

	hash := make(map[string]interface{})
	for _, client := range channel.Clients {
		if client.IsAuthenticated {
			hash[client.UserID] = client.PresenceData
		}
	}
	return hash
}

// pingTicker sends ping messages to clients
func (s *EchoServer) pingTicker() {
	ticker := time.NewTicker(s.config.PingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.pingClients()
		case <-s.shutdownChan:
			return
		}
	}
}

// pingClients sends ping to all connected clients
func (s *EchoServer) pingClients() {
	s.mutex.RLock()
	clients := make([]*EchoClient, 0, len(s.clients))
	for _, client := range s.clients {
		clients = append(clients, client)
	}
	s.mutex.RUnlock()

	for _, client := range clients {
		// Check if client is still responsive
		if time.Since(client.LastPongAt) > s.config.PongTimeout {
			log.Printf("Client %s timed out", client.ID)
			client.Connection.Close()
			continue
		}

		// Send ping
		select {
		case client.MessageQueue <- &EchoMessage{
			Event:     "pusher:ping",
			Data:      map[string]interface{}{},
			Timestamp: time.Now(),
		}:
		default:
			// Client queue is full, close connection
			client.Connection.Close()
		}
	}
}

// cleanupTicker performs periodic cleanup
func (s *EchoServer) cleanupTicker() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.performCleanup()
		case <-s.shutdownChan:
			return
		}
	}
}

// performCleanup performs periodic cleanup tasks
func (s *EchoServer) performCleanup() {
	// Remove empty channels
	s.mutex.Lock()
	for name, channel := range s.channels {
		if channel.SubscriberCount == 0 {
			delete(s.channels, name)
		}
	}
	s.mutex.Unlock()
}

// HTTP handlers

// corsMiddleware returns CORS middleware
func (s *EchoServer) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// handleAuth handles authentication requests
func (s *EchoServer) handleAuth(c *gin.Context) {
	// Implementation depends on your authentication system
	c.JSON(http.StatusOK, gin.H{
		"auth": "authenticated",
	})
}

// handleStats handles statistics requests
func (s *EchoServer) handleStats(c *gin.Context) {
	s.stats.mutex.RLock()
	stats := EchoStats{
		TotalConnections:     s.stats.TotalConnections,
		CurrentConnections:   s.stats.CurrentConnections,
		TotalChannels:        s.stats.TotalChannels,
		TotalMessages:        s.stats.TotalMessages,
		MessagesSent:         s.stats.MessagesSent,
		MessagesReceived:     s.stats.MessagesReceived,
		BytesSent:            s.stats.BytesSent,
		BytesReceived:        s.stats.BytesReceived,
		Uptime:               s.stats.Uptime,
		PeakConnections:      s.stats.PeakConnections,
		FailedConnections:    s.stats.FailedConnections,
		ChannelSubscriptions: s.stats.ChannelSubscriptions,
		PresenceUpdates:      s.stats.PresenceUpdates,
		ClientEvents:         s.stats.ClientEvents,
	}
	s.stats.mutex.RUnlock()

	c.JSON(http.StatusOK, &stats)
}

// handleHealth handles health check requests
func (s *EchoServer) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"uptime": time.Since(s.stats.Uptime).String(),
	})
}

// Statistics methods

func (s *EchoServer) incrementConnections() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.TotalConnections++
	s.stats.CurrentConnections++
	if s.stats.CurrentConnections > s.stats.PeakConnections {
		s.stats.PeakConnections = s.stats.CurrentConnections
	}
}

func (s *EchoServer) decrementConnections() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.CurrentConnections--
}

func (s *EchoServer) incrementFailedConnections() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.FailedConnections++
}

func (s *EchoServer) incrementTotalChannels() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.TotalChannels++
}

func (s *EchoServer) incrementChannelSubscriptions() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.ChannelSubscriptions++
}

func (s *EchoServer) incrementMessagesSent() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.MessagesSent++
	s.stats.TotalMessages++
}

func (s *EchoServer) incrementMessagesReceived() {
	s.stats.mutex.Lock()
	defer s.stats.mutex.Unlock()
	s.stats.MessagesReceived++
}

// Utility functions

func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}

func generateSocketID() string {
	return fmt.Sprintf("socket_%d", time.Now().UnixNano())
}

func getClientIP(r *http.Request) string {
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	return r.RemoteAddr
}

func checkOrigin(r *http.Request, allowedOrigins []string) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	for _, allowed := range allowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}

	return false
}
