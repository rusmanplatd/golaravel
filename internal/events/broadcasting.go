package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// BroadcastEvent represents an event that can be broadcasted
type BroadcastEvent interface {
	Event
	GetChannels() []string
	GetBroadcastName() string
	GetBroadcastData() map[string]interface{}
	ShouldBroadcast() bool
	GetBroadcastOn() []string
}

// BaseBroadcastEvent provides a base implementation for broadcast events
type BaseBroadcastEvent struct {
	BaseEvent
	Channels      []string               `json:"channels"`
	BroadcastName string                 `json:"broadcast_name"`
	BroadcastData map[string]interface{} `json:"broadcast_data"`
	ShouldBcast   bool                   `json:"should_broadcast"`
	BroadcastOn   []string               `json:"broadcast_on"`
}

// GetChannels returns the channels to broadcast on
func (e *BaseBroadcastEvent) GetChannels() []string {
	return e.Channels
}

// GetBroadcastName returns the broadcast name
func (e *BaseBroadcastEvent) GetBroadcastName() string {
	if e.BroadcastName == "" {
		return e.GetName()
	}
	return e.BroadcastName
}

// GetBroadcastData returns the data to broadcast
func (e *BaseBroadcastEvent) GetBroadcastData() map[string]interface{} {
	if e.BroadcastData == nil {
		return e.GetPayload().(map[string]interface{})
	}
	return e.BroadcastData
}

// ShouldBroadcast returns whether the event should be broadcasted
func (e *BaseBroadcastEvent) ShouldBroadcast() bool {
	return e.ShouldBcast
}

// GetBroadcastOn returns the broadcast drivers to use
func (e *BaseBroadcastEvent) GetBroadcastOn() []string {
	if len(e.BroadcastOn) == 0 {
		return []string{"websocket"}
	}
	return e.BroadcastOn
}

// BroadcastChannel represents a broadcast channel
type BroadcastChannel interface {
	GetName() string
	GetType() ChannelType
	CanJoin(userID string, data map[string]interface{}) bool
	GetUsers() []string
	AddUser(userID string)
	RemoveUser(userID string)
	GetPresenceData(userID string) map[string]interface{}
}

// ChannelType represents the type of channel
type ChannelType string

const (
	PublicChannel   ChannelType = "public"
	PrivateChannel  ChannelType = "private"
	PresenceChannel ChannelType = "presence"
)

// BaseChannel provides a base implementation for channels
type BaseChannel struct {
	Name         string                            `json:"name"`
	Type         ChannelType                       `json:"type"`
	Users        map[string]bool                   `json:"users"`
	PresenceData map[string]map[string]interface{} `json:"presence_data"`
	AuthCallback func(string, map[string]interface{}) bool
	mutex        sync.RWMutex
}

// NewBaseChannel creates a new base channel
func NewBaseChannel(name string, channelType ChannelType) *BaseChannel {
	return &BaseChannel{
		Name:         name,
		Type:         channelType,
		Users:        make(map[string]bool),
		PresenceData: make(map[string]map[string]interface{}),
	}
}

// GetName returns the channel name
func (c *BaseChannel) GetName() string {
	return c.Name
}

// GetType returns the channel type
func (c *BaseChannel) GetType() ChannelType {
	return c.Type
}

// CanJoin checks if a user can join the channel
func (c *BaseChannel) CanJoin(userID string, data map[string]interface{}) bool {
	if c.Type == PublicChannel {
		return true
	}

	if c.AuthCallback != nil {
		return c.AuthCallback(userID, data)
	}

	return false
}

// GetUsers returns all users in the channel
func (c *BaseChannel) GetUsers() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var users []string
	for userID := range c.Users {
		users = append(users, userID)
	}
	return users
}

// AddUser adds a user to the channel
func (c *BaseChannel) AddUser(userID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Users[userID] = true
}

// RemoveUser removes a user from the channel
func (c *BaseChannel) RemoveUser(userID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.Users, userID)
	delete(c.PresenceData, userID)
}

// GetPresenceData returns presence data for a user
func (c *BaseChannel) GetPresenceData(userID string) map[string]interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.PresenceData[userID]
}

// SetPresenceData sets presence data for a user
func (c *BaseChannel) SetPresenceData(userID string, data map[string]interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.PresenceData[userID] = data
}

// SetAuthCallback sets the authorization callback
func (c *BaseChannel) SetAuthCallback(callback func(string, map[string]interface{}) bool) {
	c.AuthCallback = callback
}

// Broadcaster represents a broadcasting interface
type Broadcaster interface {
	Broadcast(ctx context.Context, event BroadcastEvent) error
	Subscribe(channel string, userID string, conn *websocket.Conn) error
	Unsubscribe(channel string, userID string) error
	GetChannel(name string) BroadcastChannel
	CreateChannel(name string, channelType ChannelType) BroadcastChannel
	AuthorizeChannel(channel string, userID string, data map[string]interface{}) bool
	GetConnectedUsers(channel string) []string
	SendToUser(userID string, event BroadcastEvent) error
	SendToChannel(channel string, event BroadcastEvent) error
}

// WebSocketBroadcaster implements broadcasting via WebSocket
type WebSocketBroadcaster struct {
	channels     map[string]BroadcastChannel
	connections  map[string]map[string]*websocket.Conn // channel -> userID -> conn
	userChannels map[string]map[string]bool            // userID -> channels
	upgrader     websocket.Upgrader
	mutex        sync.RWMutex
}

// NewWebSocketBroadcaster creates a new WebSocket broadcaster
func NewWebSocketBroadcaster() *WebSocketBroadcaster {
	return &WebSocketBroadcaster{
		channels:     make(map[string]BroadcastChannel),
		connections:  make(map[string]map[string]*websocket.Conn),
		userChannels: make(map[string]map[string]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
		},
	}
}

// Broadcast broadcasts an event to all relevant channels
func (b *WebSocketBroadcaster) Broadcast(ctx context.Context, event BroadcastEvent) error {
	if !event.ShouldBroadcast() {
		return nil
	}

	message := BroadcastMessage{
		Event:   event.GetBroadcastName(),
		Channel: "",
		Data:    event.GetBroadcastData(),
		Time:    time.Now(),
	}

	for _, channelName := range event.GetChannels() {
		message.Channel = channelName
		if err := b.SendToChannel(channelName, event); err != nil {
			log.Printf("Failed to broadcast to channel %s: %v", channelName, err)
		}
	}

	return nil
}

// Subscribe subscribes a user to a channel
func (b *WebSocketBroadcaster) Subscribe(channel string, userID string, conn *websocket.Conn) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	// Get or create channel
	ch := b.GetChannel(channel)
	if ch == nil {
		// Auto-create public channels
		if isPublicChannel(channel) {
			ch = b.CreateChannel(channel, PublicChannel)
		} else {
			return fmt.Errorf("channel %s not found", channel)
		}
	}

	// Check authorization
	if !ch.CanJoin(userID, nil) {
		return fmt.Errorf("unauthorized to join channel %s", channel)
	}

	// Add connection
	if b.connections[channel] == nil {
		b.connections[channel] = make(map[string]*websocket.Conn)
	}
	b.connections[channel][userID] = conn

	// Add user to channel
	ch.AddUser(userID)

	// Track user channels
	if b.userChannels[userID] == nil {
		b.userChannels[userID] = make(map[string]bool)
	}
	b.userChannels[userID][channel] = true

	// Send subscription confirmation
	confirmMsg := BroadcastMessage{
		Event:   "pusher:subscription_succeeded",
		Channel: channel,
		Data:    map[string]interface{}{},
		Time:    time.Now(),
	}

	if ch.GetType() == PresenceChannel {
		confirmMsg.Data["presence"] = map[string]interface{}{
			"count": len(ch.GetUsers()),
			"ids":   ch.GetUsers(),
			"hash":  b.getPresenceHash(ch),
		}
	}

	return b.sendToConnection(conn, confirmMsg)
}

// Unsubscribe unsubscribes a user from a channel
func (b *WebSocketBroadcaster) Unsubscribe(channel string, userID string) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	// Remove connection
	if channelConns, exists := b.connections[channel]; exists {
		delete(channelConns, userID)
		if len(channelConns) == 0 {
			delete(b.connections, channel)
		}
	}

	// Remove user from channel
	if ch := b.GetChannel(channel); ch != nil {
		ch.RemoveUser(userID)
	}

	// Remove from user channels
	if userChans, exists := b.userChannels[userID]; exists {
		delete(userChans, channel)
		if len(userChans) == 0 {
			delete(b.userChannels, userID)
		}
	}

	return nil
}

// GetChannel returns a channel by name
func (b *WebSocketBroadcaster) GetChannel(name string) BroadcastChannel {
	b.mutex.RLock()
	defer b.mutex.RUnlock()
	return b.channels[name]
}

// CreateChannel creates a new channel
func (b *WebSocketBroadcaster) CreateChannel(name string, channelType ChannelType) BroadcastChannel {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	channel := NewBaseChannel(name, channelType)
	b.channels[name] = channel
	return channel
}

// AuthorizeChannel authorizes a user for a channel
func (b *WebSocketBroadcaster) AuthorizeChannel(channel string, userID string, data map[string]interface{}) bool {
	ch := b.GetChannel(channel)
	if ch == nil {
		return false
	}
	return ch.CanJoin(userID, data)
}

// GetConnectedUsers returns users connected to a channel
func (b *WebSocketBroadcaster) GetConnectedUsers(channel string) []string {
	ch := b.GetChannel(channel)
	if ch == nil {
		return []string{}
	}
	return ch.GetUsers()
}

// SendToUser sends an event to a specific user
func (b *WebSocketBroadcaster) SendToUser(userID string, event BroadcastEvent) error {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	message := BroadcastMessage{
		Event: event.GetBroadcastName(),
		Data:  event.GetBroadcastData(),
		Time:  time.Now(),
	}

	// Send to all channels the user is connected to
	if userChans, exists := b.userChannels[userID]; exists {
		for channel := range userChans {
			if channelConns, exists := b.connections[channel]; exists {
				if conn, exists := channelConns[userID]; exists {
					message.Channel = channel
					if err := b.sendToConnection(conn, message); err != nil {
						log.Printf("Failed to send to user %s on channel %s: %v", userID, channel, err)
					}
				}
			}
		}
	}

	return nil
}

// SendToChannel sends an event to all users in a channel
func (b *WebSocketBroadcaster) SendToChannel(channel string, event BroadcastEvent) error {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	channelConns, exists := b.connections[channel]
	if !exists {
		return nil // No connections to this channel
	}

	message := BroadcastMessage{
		Event:   event.GetBroadcastName(),
		Channel: channel,
		Data:    event.GetBroadcastData(),
		Time:    time.Now(),
	}

	for userID, conn := range channelConns {
		if err := b.sendToConnection(conn, message); err != nil {
			log.Printf("Failed to send to user %s on channel %s: %v", userID, channel, err)
			// Remove failed connection
			delete(channelConns, userID)
		}
	}

	return nil
}

// sendToConnection sends a message to a WebSocket connection
func (b *WebSocketBroadcaster) sendToConnection(conn *websocket.Conn, message BroadcastMessage) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, data)
}

// getPresenceHash returns presence data for a channel
func (b *WebSocketBroadcaster) getPresenceHash(channel BroadcastChannel) map[string]interface{} {
	hash := make(map[string]interface{})
	for _, userID := range channel.GetUsers() {
		if presenceData := channel.GetPresenceData(userID); presenceData != nil {
			hash[userID] = presenceData
		}
	}
	return hash
}

// BroadcastMessage represents a message to be broadcasted
type BroadcastMessage struct {
	Event   string                 `json:"event"`
	Channel string                 `json:"channel"`
	Data    map[string]interface{} `json:"data"`
	Time    time.Time              `json:"time"`
}

// BroadcastManager manages broadcasting
type BroadcastManager struct {
	broadcasters map[string]Broadcaster
	default_     string
	channels     map[string]BroadcastChannel
	middleware   []BroadcastMiddleware
	mutex        sync.RWMutex
}

// BroadcastMiddleware represents broadcast middleware
type BroadcastMiddleware func(ctx context.Context, event BroadcastEvent, next func() error) error

// NewBroadcastManager creates a new broadcast manager
func NewBroadcastManager() *BroadcastManager {
	return &BroadcastManager{
		broadcasters: make(map[string]Broadcaster),
		channels:     make(map[string]BroadcastChannel),
		middleware:   []BroadcastMiddleware{},
	}
}

// RegisterBroadcaster registers a broadcaster
func (m *BroadcastManager) RegisterBroadcaster(name string, broadcaster Broadcaster) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.broadcasters[name] = broadcaster
}

// SetDefault sets the default broadcaster
func (m *BroadcastManager) SetDefault(name string) {
	m.default_ = name
}

// GetBroadcaster returns a broadcaster by name
func (m *BroadcastManager) GetBroadcaster(name string) Broadcaster {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if name == "" {
		name = m.default_
	}

	return m.broadcasters[name]
}

// Broadcast broadcasts an event using the default broadcaster
func (m *BroadcastManager) Broadcast(ctx context.Context, event BroadcastEvent) error {
	return m.BroadcastOn(ctx, event, m.default_)
}

// BroadcastOn broadcasts an event using a specific broadcaster
func (m *BroadcastManager) BroadcastOn(ctx context.Context, event BroadcastEvent, broadcasterName string) error {
	broadcaster := m.GetBroadcaster(broadcasterName)
	if broadcaster == nil {
		return fmt.Errorf("broadcaster %s not found", broadcasterName)
	}

	// Apply middleware
	var next func() error
	next = func() error {
		return broadcaster.Broadcast(ctx, event)
	}

	for i := len(m.middleware) - 1; i >= 0; i-- {
		middleware := m.middleware[i]
		currentNext := next
		next = func() error {
			return middleware(ctx, event, currentNext)
		}
	}

	return next()
}

// AddMiddleware adds broadcast middleware
func (m *BroadcastManager) AddMiddleware(middleware BroadcastMiddleware) {
	m.middleware = append(m.middleware, middleware)
}

// Channel creates or gets a channel
func (m *BroadcastManager) Channel(name string, channelType ChannelType) BroadcastChannel {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if channel, exists := m.channels[name]; exists {
		return channel
	}

	channel := NewBaseChannel(name, channelType)
	m.channels[name] = channel
	return channel
}

// PrivateChannel creates a private channel
func (m *BroadcastManager) PrivateChannel(name string) BroadcastChannel {
	return m.Channel("private-"+name, PrivateChannel)
}

// PresenceChannel creates a presence channel
func (m *BroadcastManager) PresenceChannel(name string) BroadcastChannel {
	return m.Channel("presence-"+name, PresenceChannel)
}

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	broadcaster *WebSocketBroadcaster
	authFunc    func(r *http.Request) (string, error)
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(broadcaster *WebSocketBroadcaster) *WebSocketHandler {
	return &WebSocketHandler{
		broadcaster: broadcaster,
	}
}

// SetAuthFunc sets the authentication function
func (h *WebSocketHandler) SetAuthFunc(authFunc func(r *http.Request) (string, error)) {
	h.authFunc = authFunc
}

// HandleWebSocket handles WebSocket connections
func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	var userID string
	if h.authFunc != nil {
		var err error
		userID, err = h.authFunc(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	} else {
		userID = "anonymous"
	}

	// Upgrade connection
	conn, err := h.broadcaster.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Handle messages
	for {
		var msg WebSocketMessage
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		if err := h.handleMessage(conn, userID, msg); err != nil {
			log.Printf("WebSocket message error: %v", err)
		}
	}

	// Clean up subscriptions
	h.cleanupUserSubscriptions(userID)
}

// WebSocketMessage represents a WebSocket message
type WebSocketMessage struct {
	Event   string                 `json:"event"`
	Channel string                 `json:"channel,omitempty"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// handleMessage handles a WebSocket message
func (h *WebSocketHandler) handleMessage(conn *websocket.Conn, userID string, msg WebSocketMessage) error {
	switch msg.Event {
	case "pusher:subscribe":
		return h.broadcaster.Subscribe(msg.Channel, userID, conn)
	case "pusher:unsubscribe":
		return h.broadcaster.Unsubscribe(msg.Channel, userID)
	case "pusher:ping":
		return h.sendPong(conn)
	default:
		// Handle custom events
		return h.handleCustomEvent(conn, userID, msg)
	}
}

// sendPong sends a pong response
func (h *WebSocketHandler) sendPong(conn *websocket.Conn) error {
	response := BroadcastMessage{
		Event: "pusher:pong",
		Data:  map[string]interface{}{},
		Time:  time.Now(),
	}
	return h.broadcaster.sendToConnection(conn, response)
}

// handleCustomEvent handles custom events
func (h *WebSocketHandler) handleCustomEvent(conn *websocket.Conn, userID string, msg WebSocketMessage) error {
	// For client events, you might want to broadcast them to other users
	// This is typically used for presence channels
	if msg.Channel != "" && isPresenceChannel(msg.Channel) {
		// Broadcast to other users in the channel
		event := &BaseBroadcastEvent{
			BaseEvent: BaseEvent{
				Name:    msg.Event,
				Payload: msg.Data,
			},
			Channels:    []string{msg.Channel},
			ShouldBcast: true,
		}

		return h.broadcaster.SendToChannel(msg.Channel, event)
	}

	return nil
}

// cleanupUserSubscriptions cleans up user subscriptions when they disconnect
func (h *WebSocketHandler) cleanupUserSubscriptions(userID string) {
	// This would typically iterate through all channels and remove the user
	// Implementation depends on how you track user subscriptions
}

// Helper functions

// isPublicChannel checks if a channel is public
func isPublicChannel(channel string) bool {
	return !isPrivateChannel(channel) && !isPresenceChannel(channel)
}

// isPrivateChannel checks if a channel is private
func isPrivateChannel(channel string) bool {
	return len(channel) > 8 && channel[:8] == "private-"
}

// isPresenceChannel checks if a channel is a presence channel
func isPresenceChannel(channel string) bool {
	return len(channel) > 9 && channel[:9] == "presence-"
}

// Event broadcasting helpers

// Broadcast broadcasts an event
func Broadcast(event BroadcastEvent) {
	// This would use a global broadcast manager
	// Implementation depends on your application structure
}

// ToChannel broadcasts to a specific channel
func ToChannel(channel string) *ChannelBroadcaster {
	return &ChannelBroadcaster{
		channels: []string{channel},
	}
}

// ToChannels broadcasts to multiple channels
func ToChannels(channels []string) *ChannelBroadcaster {
	return &ChannelBroadcaster{
		channels: channels,
	}
}

// ToUser broadcasts to a specific user
func ToUser(userID string) *UserBroadcaster {
	return &UserBroadcaster{
		userID: userID,
	}
}

// ChannelBroadcaster broadcasts to channels
type ChannelBroadcaster struct {
	channels []string
}

// Send sends an event to the channels
func (b *ChannelBroadcaster) Send(event BroadcastEvent) error {
	// Set channels on the event
	if baseBroadcast, ok := event.(*BaseBroadcastEvent); ok {
		baseBroadcast.Channels = b.channels
	}

	// Use global broadcast manager to send
	return nil // Implementation depends on global manager
}

// UserBroadcaster broadcasts to a user
type UserBroadcaster struct {
	userID string
}

// Send sends an event to the user
func (b *UserBroadcaster) Send(event BroadcastEvent) error {
	// Use global broadcast manager to send to user
	return nil // Implementation depends on global manager
}

// Real-time event classes

// UserJoinedEvent represents a user joining
type UserJoinedEvent struct {
	*BaseBroadcastEvent
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Channel  string `json:"channel"`
}

// NewUserJoinedEvent creates a new user joined event
func NewUserJoinedEvent(userID, userName, channel string) *UserJoinedEvent {
	return &UserJoinedEvent{
		BaseBroadcastEvent: &BaseBroadcastEvent{
			BaseEvent: BaseEvent{
				Name: "user.joined",
				Payload: map[string]interface{}{
					"user_id":   userID,
					"user_name": userName,
					"channel":   channel,
				},
			},
			Channels:    []string{channel},
			ShouldBcast: true,
		},
		UserID:   userID,
		UserName: userName,
		Channel:  channel,
	}
}

// UserLeftEvent represents a user leaving
type UserLeftEvent struct {
	*BaseBroadcastEvent
	UserID  string `json:"user_id"`
	Channel string `json:"channel"`
}

// NewUserLeftEvent creates a new user left event
func NewUserLeftEvent(userID, channel string) *UserLeftEvent {
	return &UserLeftEvent{
		BaseBroadcastEvent: &BaseBroadcastEvent{
			BaseEvent: BaseEvent{
				Name: "user.left",
				Payload: map[string]interface{}{
					"user_id": userID,
					"channel": channel,
				},
			},
			Channels:    []string{channel},
			ShouldBcast: true,
		},
		UserID:  userID,
		Channel: channel,
	}
}

// MessageSentEvent represents a message being sent
type MessageSentEvent struct {
	*BaseBroadcastEvent
	MessageID string `json:"message_id"`
	UserID    string `json:"user_id"`
	Content   string `json:"content"`
	Channel   string `json:"channel"`
}

// NewMessageSentEvent creates a new message sent event
func NewMessageSentEvent(messageID, userID, content, channel string) *MessageSentEvent {
	return &MessageSentEvent{
		BaseBroadcastEvent: &BaseBroadcastEvent{
			BaseEvent: BaseEvent{
				Name: "message.sent",
				Payload: map[string]interface{}{
					"message_id": messageID,
					"user_id":    userID,
					"content":    content,
					"channel":    channel,
				},
			},
			Channels:    []string{channel},
			ShouldBcast: true,
		},
		MessageID: messageID,
		UserID:    userID,
		Content:   content,
		Channel:   channel,
	}
}
