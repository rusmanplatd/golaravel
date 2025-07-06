package broadcasting

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// WebSocketConnection implements the Connection interface
type WebSocketConnection struct {
	id       string
	userID   string
	conn     *websocket.Conn
	channels []string
	mu       sync.RWMutex
	active   bool
	logger   logger.Logger
}

// NewWebSocketConnection creates a new WebSocket connection
func NewWebSocketConnection(conn *websocket.Conn, userID string, logger logger.Logger) *WebSocketConnection {
	return &WebSocketConnection{
		id:       ulid.Make().String(),
		userID:   userID,
		conn:     conn,
		channels: make([]string, 0),
		active:   true,
		logger:   logger,
	}
}

// GetID returns the connection ID
func (wsc *WebSocketConnection) GetID() string {
	return wsc.id
}

// GetUserID returns the user ID
func (wsc *WebSocketConnection) GetUserID() string {
	return wsc.userID
}

// Send sends data to the connection
func (wsc *WebSocketConnection) Send(data []byte) error {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	if !wsc.active {
		return fmt.Errorf("connection is not active")
	}

	if err := wsc.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		wsc.active = false
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// Close closes the connection
func (wsc *WebSocketConnection) Close() error {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	wsc.active = false
	return wsc.conn.Close()
}

// IsActive returns whether the connection is active
func (wsc *WebSocketConnection) IsActive() bool {
	wsc.mu.RLock()
	defer wsc.mu.RUnlock()
	return wsc.active
}

// GetChannels returns the channels this connection is subscribed to
func (wsc *WebSocketConnection) GetChannels() []string {
	wsc.mu.RLock()
	defer wsc.mu.RUnlock()

	channels := make([]string, len(wsc.channels))
	copy(channels, wsc.channels)
	return channels
}

// SetChannels sets the channels this connection is subscribed to
func (wsc *WebSocketConnection) SetChannels(channels []string) {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	wsc.channels = make([]string, len(channels))
	copy(wsc.channels, channels)
}

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	broadcaster Broadcaster
	upgrader    websocket.Upgrader
	logger      logger.Logger
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(broadcaster Broadcaster, logger logger.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		broadcaster: broadcaster,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		logger: logger,
	}
}

// HandleWebSocket handles WebSocket connections
func (wsh *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := wsh.upgrader.Upgrade(w, r, nil)
	if err != nil {
		wsh.logger.Error("Failed to upgrade connection", logger.ErrorField(err))
		return
	}

	// Get user ID from request (could be from JWT token, session, etc.)
	userID := wsh.getUserIDFromRequest(r)

	// Create WebSocket connection
	wsConn := NewWebSocketConnection(conn, userID, wsh.logger)

	wsh.logger.Info("New WebSocket connection established",
		logger.String("connection_id", wsConn.GetID()),
		logger.String("user_id", userID))

	// Handle connection
	go wsh.handleConnection(wsConn)
}

// handleConnection handles a WebSocket connection
func (wsh *WebSocketHandler) handleConnection(wsConn *WebSocketConnection) {
	defer func() {
		wsConn.Close()
		wsh.logger.Info("WebSocket connection closed",
			logger.String("connection_id", wsConn.GetID()))
	}()

	// Set read deadline
	wsConn.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	// Set pong handler to reset read deadline
	wsConn.conn.SetPongHandler(func(string) error {
		wsConn.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping ticker
	ticker := time.NewTicker(54 * time.Second)
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ticker.C:
				wsConn.mu.Lock()
				if wsConn.active {
					if err := wsConn.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
						wsConn.active = false
						wsConn.mu.Unlock()
						return
					}
				}
				wsConn.mu.Unlock()
			}
		}
	}()

	// Handle incoming messages
	for {
		_, message, err := wsConn.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				wsh.logger.Error("WebSocket error", logger.ErrorField(err))
			}
			break
		}

		// Handle the message
		if err := wsh.handleMessage(wsConn, message); err != nil {
			wsh.logger.Error("Failed to handle message",
				logger.String("connection_id", wsConn.GetID()),
				logger.ErrorField(err))
		}
	}
}

// handleMessage handles incoming WebSocket messages
func (wsh *WebSocketHandler) handleMessage(wsConn *WebSocketConnection, message []byte) error {
	var msg struct {
		Type     string                 `json:"type"`
		Channels []string               `json:"channels,omitempty"`
		Data     map[string]interface{} `json:"data,omitempty"`
	}

	if err := json.Unmarshal(message, &msg); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	switch msg.Type {
	case "subscribe":
		if len(msg.Channels) > 0 {
			return wsh.broadcaster.Subscribe(wsConn, msg.Channels)
		}
	case "unsubscribe":
		if len(msg.Channels) > 0 {
			return wsh.broadcaster.Unsubscribe(wsConn, msg.Channels)
		}
	case "ping":
		// Send pong response
		response := map[string]interface{}{
			"type": "pong",
			"time": time.Now().Unix(),
		}
		data, _ := json.Marshal(response)
		return wsConn.Send(data)
	default:
		wsh.logger.Warn("Unknown message type",
			logger.String("type", msg.Type),
			logger.String("connection_id", wsConn.GetID()))
	}

	return nil
}

// getUserIDFromRequest extracts user ID from HTTP request
func (wsh *WebSocketHandler) getUserIDFromRequest(r *http.Request) string {
	// This is a simplified implementation
	// In a real application, you would extract the user ID from:
	// - JWT token in Authorization header
	// - Session cookie
	// - Query parameter
	// - etc.

	// For now, return empty string (anonymous user)
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	return userID
}

// BaseBroadcastEvent provides a base implementation for BroadcastEvent
type BaseBroadcastEvent struct {
	EventName   string
	Channels    []string
	Data        map[string]interface{}
	BroadcastAs string
}

// NewBaseBroadcastEvent creates a new base broadcast event
func NewBaseBroadcastEvent(eventName string, channels []string, data map[string]interface{}) *BaseBroadcastEvent {
	return &BaseBroadcastEvent{
		EventName:   eventName,
		Channels:    channels,
		Data:        data,
		BroadcastAs: eventName,
	}
}

// GetEventName returns the event name
func (e *BaseBroadcastEvent) GetEventName() string {
	return e.EventName
}

// GetName returns the event name (for internal/events.Event interface compatibility)
func (e *BaseBroadcastEvent) GetName() string {
	return e.EventName
}

// GetPayload returns the event data (for internal/events.Event interface compatibility)
func (e *BaseBroadcastEvent) GetPayload() interface{} {
	return e.Data
}

// GetTimestamp returns the current time (for internal/events.Event interface compatibility)
func (e *BaseBroadcastEvent) GetTimestamp() time.Time {
	return time.Now()
}

// GetChannels returns the channels to broadcast to
func (e *BaseBroadcastEvent) GetChannels() []string {
	return e.Channels
}

// GetData returns the event data
func (e *BaseBroadcastEvent) GetData() map[string]interface{} {
	return e.Data
}

// ShouldBroadcast determines if the event should be broadcasted
func (e *BaseBroadcastEvent) ShouldBroadcast() bool {
	return len(e.Channels) > 0
}

// GetBroadcastAs returns the name to broadcast the event as
func (e *BaseBroadcastEvent) GetBroadcastAs() string {
	if e.BroadcastAs != "" {
		return e.BroadcastAs
	}
	return e.EventName
}

// SetBroadcastAs sets the broadcast name
func (e *BaseBroadcastEvent) SetBroadcastAs(name string) {
	e.BroadcastAs = name
}

// AddChannel adds a channel to broadcast to
func (e *BaseBroadcastEvent) AddChannel(channel string) {
	e.Channels = append(e.Channels, channel)
}

// SetData sets the event data
func (e *BaseBroadcastEvent) SetData(data map[string]interface{}) {
	e.Data = data
}

// AddData adds data to the event
func (e *BaseBroadcastEvent) AddData(key string, value interface{}) {
	if e.Data == nil {
		e.Data = make(map[string]interface{})
	}
	e.Data[key] = value
}
