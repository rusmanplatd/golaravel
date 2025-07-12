package broadcasting

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// Broadcaster handles real-time event broadcasting
type Broadcaster interface {
	// Broadcast sends an event to channels
	Broadcast(event BroadcastEvent) error
	// BroadcastToChannel sends an event to a specific channel
	BroadcastToChannel(channel string, event BroadcastEvent) error
	// BroadcastToUser sends an event to a specific user
	BroadcastToUser(userID string, event BroadcastEvent) error
	// Subscribe subscribes a connection to channels
	Subscribe(conn Connection, channels []string) error
	// Unsubscribe unsubscribes a connection from channels
	Unsubscribe(conn Connection, channels []string) error
	// GetConnections returns all active connections
	GetConnections() []Connection
	// GetChannelConnections returns connections for a specific channel
	GetChannelConnections(channel string) []Connection
	// Shutdown gracefully shuts down the broadcaster
	Shutdown(ctx context.Context) error
}

// BroadcastEvent represents an event to be broadcasted
type BroadcastEvent interface {
	// GetEventName returns the event name
	GetEventName() string
	// GetChannels returns the channels to broadcast to
	GetChannels() []string
	// GetData returns the event data
	GetData() map[string]interface{}
	// ShouldBroadcast determines if the event should be broadcasted
	ShouldBroadcast() bool
	// GetBroadcastAs returns the name to broadcast the event as
	GetBroadcastAs() string
}

// Connection represents a WebSocket connection
type Connection interface {
	// GetID returns the connection ID
	GetID() string
	// GetUserID returns the user ID (if authenticated)
	GetUserID() string
	// Send sends data to the connection
	Send(data []byte) error
	// Close closes the connection
	Close() error
	// IsActive returns whether the connection is active
	IsActive() bool
	// GetChannels returns the channels this connection is subscribed to
	GetChannels() []string
	// SetChannels sets the channels this connection is subscribed to
	SetChannels(channels []string)
}

// Channel represents a broadcast channel
type Channel struct {
	Name        string
	Private     bool
	Presence    bool
	Connections map[string]Connection
	mu          sync.RWMutex
}

// NewChannel creates a new channel
func NewChannel(name string, private, presence bool) *Channel {
	return &Channel{
		Name:        name,
		Private:     private,
		Presence:    presence,
		Connections: make(map[string]Connection),
	}
}

// AddConnection adds a connection to the channel
func (c *Channel) AddConnection(conn Connection) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Connections[conn.GetID()] = conn
}

// RemoveConnection removes a connection from the channel
func (c *Channel) RemoveConnection(connID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.Connections, connID)
}

// GetConnections returns all connections in the channel
func (c *Channel) GetConnections() []Connection {
	c.mu.RLock()
	defer c.mu.RUnlock()

	connections := make([]Connection, 0, len(c.Connections))
	for _, conn := range c.Connections {
		if conn.IsActive() {
			connections = append(connections, conn)
		}
	}
	return connections
}

// GetConnectionCount returns the number of active connections
func (c *Channel) GetConnectionCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	count := 0
	for _, conn := range c.Connections {
		if conn.IsActive() {
			count++
		}
	}
	return count
}

// BroadcastManager implements the Broadcaster interface
type BroadcastManager struct {
	channels        map[string]*Channel
	connections     map[string]Connection
	presenceManager *PresenceManager
	mu              sync.RWMutex
	logger          logger.Logger
	shutdownCh      chan struct{}
	wg              sync.WaitGroup
}

// NewBroadcastManager creates a new broadcast manager
func NewBroadcastManager(logger logger.Logger) *BroadcastManager {
	bm := &BroadcastManager{
		channels:        make(map[string]*Channel),
		connections:     make(map[string]Connection),
		presenceManager: NewPresenceManager(logger),
		logger:          logger,
		shutdownCh:      make(chan struct{}),
	}

	// Start presence cleanup
	bm.presenceManager.StartCleanup()

	return bm
}

// Broadcast sends an event to channels
func (bm *BroadcastManager) Broadcast(event BroadcastEvent) error {
	if !event.ShouldBroadcast() {
		return nil
	}

	data, err := json.Marshal(map[string]interface{}{
		"event": event.GetBroadcastAs(),
		"data":  event.GetData(),
		"time":  time.Now().Unix(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	channels := event.GetChannels()
	for _, channelName := range channels {
		if err := bm.broadcastToChannelData(channelName, data); err != nil {
			bm.logger.Error("Failed to broadcast to channel",
				logger.String("channel", channelName),
				logger.String("event", event.GetEventName()),
				logger.ErrorField(err))
		}
	}

	return nil
}

// BroadcastToChannel sends an event to a specific channel
func (bm *BroadcastManager) BroadcastToChannel(channelName string, event BroadcastEvent) error {
	if !event.ShouldBroadcast() {
		return nil
	}

	data, err := json.Marshal(map[string]interface{}{
		"event": event.GetBroadcastAs(),
		"data":  event.GetData(),
		"time":  time.Now().Unix(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	return bm.broadcastToChannelData(channelName, data)
}

// BroadcastToUser sends an event to a specific user
func (bm *BroadcastManager) BroadcastToUser(userID string, event BroadcastEvent) error {
	if !event.ShouldBroadcast() {
		return nil
	}

	data, err := json.Marshal(map[string]interface{}{
		"event": event.GetBroadcastAs(),
		"data":  event.GetData(),
		"time":  time.Now().Unix(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	bm.mu.RLock()
	defer bm.mu.RUnlock()

	for _, conn := range bm.connections {
		if conn.GetUserID() == userID && conn.IsActive() {
			if err := conn.Send(data); err != nil {
				bm.logger.Error("Failed to send to user connection",
					logger.String("user_id", userID),
					logger.String("connection_id", conn.GetID()),
					logger.ErrorField(err))
			}
		}
	}

	return nil
}

// Subscribe subscribes a connection to channels
func (bm *BroadcastManager) Subscribe(conn Connection, channels []string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	// Add connection to global connections map
	bm.connections[conn.GetID()] = conn

	// Subscribe to each channel
	for _, channelName := range channels {
		channel := bm.getOrCreateChannel(channelName)
		channel.AddConnection(conn)

		// Handle presence channels
		if isPresenceChannel(channelName) && conn.GetUserID() != "" && conn.GetUserID() != "anonymous" {
			// Extract user info (this could be enhanced to get actual user data)
			userInfo := map[string]interface{}{
				"id":   conn.GetUserID(),
				"name": conn.GetUserID(), // This should be replaced with actual user name
			}

			// Release lock temporarily for presence operations to avoid deadlock
			bm.mu.Unlock()
			_, err := bm.JoinPresenceChannel(channelName, conn.GetID(), conn.GetUserID(), userInfo)
			bm.mu.Lock()

			if err != nil {
				bm.logger.Error("Failed to join presence channel",
					logger.String("channel", channelName),
					logger.String("user_id", conn.GetUserID()),
					logger.ErrorField(err))
			}
		}
	}

	// Update connection's channel list
	conn.SetChannels(channels)

	bm.logger.Info("Connection subscribed to channels",
		logger.String("connection_id", conn.GetID()),
		logger.String("user_id", conn.GetUserID()),
		logger.Any("channels", channels))

	return nil
}

// Unsubscribe unsubscribes a connection from channels
func (bm *BroadcastManager) Unsubscribe(conn Connection, channels []string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	for _, channelName := range channels {
		if channel, exists := bm.channels[channelName]; exists {
			channel.RemoveConnection(conn.GetID())
		}

		// Handle presence channels
		if isPresenceChannel(channelName) && conn.GetUserID() != "" && conn.GetUserID() != "anonymous" {
			// Release lock temporarily for presence operations to avoid deadlock
			bm.mu.Unlock()
			_, err := bm.LeavePresenceChannel(channelName, conn.GetID())
			bm.mu.Lock()

			if err != nil {
				bm.logger.Error("Failed to leave presence channel",
					logger.String("channel", channelName),
					logger.String("user_id", conn.GetUserID()),
					logger.ErrorField(err))
			}
		}
	}

	// Update connection's channel list
	currentChannels := conn.GetChannels()
	newChannels := make([]string, 0)
	for _, ch := range currentChannels {
		found := false
		for _, unsubCh := range channels {
			if ch == unsubCh {
				found = true
				break
			}
		}
		if !found {
			newChannels = append(newChannels, ch)
		}
	}
	conn.SetChannels(newChannels)

	bm.logger.Info("Connection unsubscribed from channels",
		logger.String("connection_id", conn.GetID()),
		logger.Any("channels", channels))

	return nil
}

// GetConnections returns all active connections
func (bm *BroadcastManager) GetConnections() []Connection {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	connections := make([]Connection, 0, len(bm.connections))
	for _, conn := range bm.connections {
		if conn.IsActive() {
			connections = append(connections, conn)
		}
	}
	return connections
}

// GetChannelConnections returns connections for a specific channel
func (bm *BroadcastManager) GetChannelConnections(channelName string) []Connection {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	if channel, exists := bm.channels[channelName]; exists {
		return channel.GetConnections()
	}
	return []Connection{}
}

// Shutdown gracefully shuts down the broadcaster
func (bm *BroadcastManager) Shutdown(ctx context.Context) error {
	close(bm.shutdownCh)

	// Stop presence cleanup
	bm.presenceManager.StopCleanup()

	// Wait for all goroutines to finish or timeout
	done := make(chan struct{})
	go func() {
		bm.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		bm.logger.Info("Broadcast manager shutdown completed")
	case <-ctx.Done():
		bm.logger.Warn("Broadcast manager shutdown timed out")
	}

	// Close all connections
	bm.mu.Lock()
	defer bm.mu.Unlock()

	for _, conn := range bm.connections {
		conn.Close()
	}

	return nil
}

// broadcastToChannelData broadcasts raw data to a channel
func (bm *BroadcastManager) broadcastToChannelData(channelName string, data []byte) error {
	bm.mu.RLock()
	channel, exists := bm.channels[channelName]
	bm.mu.RUnlock()

	if !exists {
		return fmt.Errorf("channel %s does not exist", channelName)
	}

	connections := channel.GetConnections()
	for _, conn := range connections {
		if err := conn.Send(data); err != nil {
			bm.logger.Error("Failed to send to connection",
				logger.String("channel", channelName),
				logger.String("connection_id", conn.GetID()),
				logger.ErrorField(err))
		}
	}

	return nil
}

// getOrCreateChannel gets an existing channel or creates a new one
func (bm *BroadcastManager) getOrCreateChannel(name string) *Channel {
	if channel, exists := bm.channels[name]; exists {
		return channel
	}

	// Determine channel type based on name
	private := false
	presence := false

	if len(name) > 8 && name[:8] == "private-" {
		private = true
	}
	if len(name) > 9 && name[:9] == "presence-" {
		private = true
		presence = true
	}

	channel := NewChannel(name, private, presence)
	bm.channels[name] = channel

	bm.logger.Info("Created new channel",
		logger.String("channel", name),
		logger.Bool("private", private),
		logger.Bool("presence", presence))

	return channel
}

// CleanupInactiveConnections removes inactive connections
func (bm *BroadcastManager) CleanupInactiveConnections() {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	// Remove inactive connections from global map
	for connID, conn := range bm.connections {
		if !conn.IsActive() {
			delete(bm.connections, connID)

			// Remove from all channels
			for _, channel := range bm.channels {
				channel.RemoveConnection(connID)
			}
		}
	}
}

// StartCleanupWorker starts a background worker to clean up inactive connections
func (bm *BroadcastManager) StartCleanupWorker(interval time.Duration) {
	bm.wg.Add(1)
	go func() {
		defer bm.wg.Done()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				bm.CleanupInactiveConnections()
			case <-bm.shutdownCh:
				return
			}
		}
	}()
}

// Global broadcaster instance
var globalBroadcaster Broadcaster

// SetGlobalBroadcaster sets the global broadcaster
func SetGlobalBroadcaster(broadcaster Broadcaster) {
	globalBroadcaster = broadcaster
}

// GetGlobalBroadcaster gets the global broadcaster
func GetGlobalBroadcaster() Broadcaster {
	return globalBroadcaster
}

// Global helper functions

// Broadcast broadcasts an event globally
func Broadcast(event BroadcastEvent) error {
	if globalBroadcaster != nil {
		return globalBroadcaster.Broadcast(event)
	}
	return fmt.Errorf("no global broadcaster set")
}

// BroadcastToChannel broadcasts to a specific channel globally
func BroadcastToChannel(channel string, event BroadcastEvent) error {
	if globalBroadcaster != nil {
		return globalBroadcaster.BroadcastToChannel(channel, event)
	}
	return fmt.Errorf("no global broadcaster set")
}

// BroadcastToUser broadcasts to a specific user globally
func BroadcastToUser(userID string, event BroadcastEvent) error {
	if globalBroadcaster != nil {
		return globalBroadcaster.BroadcastToUser(userID, event)
	}
	return fmt.Errorf("no global broadcaster set")
}

// Presence-related methods for BroadcastManager

// GetPresenceManager returns the presence manager
func (bm *BroadcastManager) GetPresenceManager() *PresenceManager {
	return bm.presenceManager
}

// JoinPresenceChannel adds a user to a presence channel
func (bm *BroadcastManager) JoinPresenceChannel(channelName, connectionID, userID string, userInfo map[string]interface{}) (*PresenceUser, error) {
	// Only handle presence channels
	if !isPresenceChannel(channelName) {
		return nil, fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	user, err := bm.presenceManager.JoinChannel(channelName, connectionID, userID, userInfo)
	if err != nil {
		return nil, err
	}

	// Broadcast presence join event
	event := NewPresenceJoinEvent(channelName, user)
	if broadcastErr := bm.BroadcastToChannel(channelName, event); broadcastErr != nil {
		bm.logger.Error("Failed to broadcast presence join event",
			logger.String("channel", channelName),
			logger.String("user_id", userID),
			logger.ErrorField(broadcastErr))
	}

	return user, nil
}

// LeavePresenceChannel removes a user from a presence channel
func (bm *BroadcastManager) LeavePresenceChannel(channelName, connectionID string) (*PresenceUser, error) {
	// Only handle presence channels
	if !isPresenceChannel(channelName) {
		return nil, fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	user, err := bm.presenceManager.LeaveChannel(channelName, connectionID)
	if err != nil {
		return nil, err
	}

	// Broadcast presence leave event
	event := NewPresenceLeaveEvent(channelName, user)
	if broadcastErr := bm.BroadcastToChannel(channelName, event); broadcastErr != nil {
		bm.logger.Error("Failed to broadcast presence leave event",
			logger.String("channel", channelName),
			logger.String("user_id", user.UserID),
			logger.ErrorField(broadcastErr))
	}

	return user, nil
}

// LeaveAllPresenceChannels removes a connection from all presence channels
func (bm *BroadcastManager) LeaveAllPresenceChannels(connectionID string) []*PresenceUser {
	leftUsers := bm.presenceManager.LeaveAllChannels(connectionID)

	// Broadcast leave events for each channel
	for _, user := range leftUsers {
		// Find which channels the user left (this is a simplified approach)
		// TODO: In a real implementation, you might want to track this more efficiently
		for channelName := range bm.channels {
			if isPresenceChannel(channelName) {
				event := NewPresenceLeaveEvent(channelName, user)
				if broadcastErr := bm.BroadcastToChannel(channelName, event); broadcastErr != nil {
					bm.logger.Error("Failed to broadcast presence leave event",
						logger.String("channel", channelName),
						logger.String("user_id", user.UserID),
						logger.ErrorField(broadcastErr))
				}
			}
		}
	}

	return leftUsers
}

// GetPresenceChannelUsers returns users in a presence channel
func (bm *BroadcastManager) GetPresenceChannelUsers(channelName string) ([]*PresenceUser, error) {
	if !isPresenceChannel(channelName) {
		return nil, fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	return bm.presenceManager.GetChannelUsers(channelName)
}

// GetPresenceChannelData returns presence data for a channel
func (bm *BroadcastManager) GetPresenceChannelData(channelName string) (map[string]interface{}, error) {
	if !isPresenceChannel(channelName) {
		return nil, fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	return bm.presenceManager.GetChannelPresenceData(channelName)
}

// UpdatePresenceUserStatus updates a user's status in a presence channel
func (bm *BroadcastManager) UpdatePresenceUserStatus(channelName, userID, status string) error {
	if !isPresenceChannel(channelName) {
		return fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	err := bm.presenceManager.UpdateUserStatus(channelName, userID, status)
	if err != nil {
		return err
	}

	// Get updated user and broadcast update event
	if channel, exists := bm.presenceManager.GetChannel(channelName); exists {
		if user, userExists := channel.GetUser(userID); userExists {
			event := NewPresenceUpdateEvent(channelName, user)
			if broadcastErr := bm.BroadcastToChannel(channelName, event); broadcastErr != nil {
				bm.logger.Error("Failed to broadcast presence update event",
					logger.String("channel", channelName),
					logger.String("user_id", userID),
					logger.ErrorField(broadcastErr))
			}
		}
	}

	return nil
}

// UpdatePresenceUserInfo updates a user's info in a presence channel
func (bm *BroadcastManager) UpdatePresenceUserInfo(channelName, userID string, userInfo map[string]interface{}) error {
	if !isPresenceChannel(channelName) {
		return fmt.Errorf("channel %s is not a presence channel", channelName)
	}

	err := bm.presenceManager.UpdateUserInfo(channelName, userID, userInfo)
	if err != nil {
		return err
	}

	// Get updated user and broadcast update event
	if channel, exists := bm.presenceManager.GetChannel(channelName); exists {
		if user, userExists := channel.GetUser(userID); userExists {
			event := NewPresenceUpdateEvent(channelName, user)
			if broadcastErr := bm.BroadcastToChannel(channelName, event); broadcastErr != nil {
				bm.logger.Error("Failed to broadcast presence update event",
					logger.String("channel", channelName),
					logger.String("user_id", userID),
					logger.ErrorField(broadcastErr))
			}
		}
	}

	return nil
}

// GetPresenceStats returns presence statistics
func (bm *BroadcastManager) GetPresenceStats() map[string]interface{} {
	return bm.presenceManager.GetStats()
}

// Helper function to check if a channel is a presence channel
func isPresenceChannel(channelName string) bool {
	return len(channelName) > 9 && channelName[:9] == "presence-"
}
