package broadcasting

import (
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// PresenceUser represents a user in a presence channel
type PresenceUser struct {
	ID           string                 `json:"id"`
	UserID       string                 `json:"user_id"`
	ConnectionID string                 `json:"connection_id"`
	UserInfo     map[string]interface{} `json:"user_info"`
	JoinedAt     time.Time              `json:"joined_at"`
	LastSeenAt   time.Time              `json:"last_seen_at"`
	Status       string                 `json:"status"` // online, away, busy, offline
}

// PresenceChannel manages presence for a specific channel
type PresenceChannel struct {
	Name        string                   `json:"name"`
	Users       map[string]*PresenceUser `json:"users"`
	Connections map[string]*PresenceUser `json:"-"` // Map connection ID to user
	mu          sync.RWMutex             `json:"-"`
	logger      logger.Logger            `json:"-"`
	onJoin      func(user *PresenceUser) `json:"-"`
	onLeave     func(user *PresenceUser) `json:"-"`
	onUpdate    func(user *PresenceUser) `json:"-"`
}

// NewPresenceChannel creates a new presence channel
func NewPresenceChannel(name string, logger logger.Logger) *PresenceChannel {
	return &PresenceChannel{
		Name:        name,
		Users:       make(map[string]*PresenceUser),
		Connections: make(map[string]*PresenceUser),
		logger:      logger,
	}
}

// SetEventHandlers sets event handlers for presence events
func (pc *PresenceChannel) SetEventHandlers(
	onJoin func(user *PresenceUser),
	onLeave func(user *PresenceUser),
	onUpdate func(user *PresenceUser),
) {
	pc.onJoin = onJoin
	pc.onLeave = onLeave
	pc.onUpdate = onUpdate
}

// Join adds a user to the presence channel
func (pc *PresenceChannel) Join(connectionID, userID string, userInfo map[string]interface{}) (*PresenceUser, error) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	// Check if user is already in the channel
	existingUser, userExists := pc.Users[userID]

	// Create or update presence user
	var presenceUser *PresenceUser
	if userExists {
		// User already exists, add new connection
		presenceUser = existingUser
		presenceUser.ConnectionID = connectionID // Update to latest connection
		presenceUser.LastSeenAt = time.Now()
		presenceUser.Status = "online"

		// Update user info if provided
		if userInfo != nil {
			presenceUser.UserInfo = userInfo
		}
	} else {
		// New user joining
		presenceUser = &PresenceUser{
			ID:           ulid.Make().String(),
			UserID:       userID,
			ConnectionID: connectionID,
			UserInfo:     userInfo,
			JoinedAt:     time.Now(),
			LastSeenAt:   time.Now(),
			Status:       "online",
		}

		if presenceUser.UserInfo == nil {
			presenceUser.UserInfo = make(map[string]interface{})
		}

		pc.Users[userID] = presenceUser
	}

	// Map connection to user
	pc.Connections[connectionID] = presenceUser

	if pc.logger != nil {
		pc.logger.Info("User joined presence channel",
			logger.String("channel", pc.Name),
			logger.String("user_id", userID),
			logger.String("connection_id", connectionID),
			logger.Bool("existing_user", userExists))
	}

	// Trigger join event if it's a new user
	if !userExists && pc.onJoin != nil {
		go pc.onJoin(presenceUser)
	} else if userExists && pc.onUpdate != nil {
		go pc.onUpdate(presenceUser)
	}

	return presenceUser, nil
}

// Leave removes a user from the presence channel
func (pc *PresenceChannel) Leave(connectionID string) (*PresenceUser, error) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	// Find user by connection ID
	presenceUser, exists := pc.Connections[connectionID]
	if !exists {
		return nil, fmt.Errorf("connection %s not found in presence channel", connectionID)
	}

	// Remove connection mapping
	delete(pc.Connections, connectionID)

	// Check if user has other connections
	hasOtherConnections := false
	for _, user := range pc.Connections {
		if user.UserID == presenceUser.UserID {
			hasOtherConnections = true
			break
		}
	}

	// If no other connections, remove user from channel
	if !hasOtherConnections {
		delete(pc.Users, presenceUser.UserID)
		presenceUser.Status = "offline"

		if pc.logger != nil {
			pc.logger.Info("User left presence channel",
				logger.String("channel", pc.Name),
				logger.String("user_id", presenceUser.UserID),
				logger.String("connection_id", connectionID))
		}

		// Trigger leave event
		if pc.onLeave != nil {
			go pc.onLeave(presenceUser)
		}
	} else {
		// Update to a different connection
		for connID, user := range pc.Connections {
			if user.UserID == presenceUser.UserID {
				presenceUser.ConnectionID = connID
				break
			}
		}
	}

	return presenceUser, nil
}

// UpdateUserStatus updates a user's status in the presence channel
func (pc *PresenceChannel) UpdateUserStatus(userID, status string) error {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	user, exists := pc.Users[userID]
	if !exists {
		return fmt.Errorf("user %s not found in presence channel", userID)
	}

	oldStatus := user.Status
	user.Status = status
	user.LastSeenAt = time.Now()

	if pc.logger != nil {
		pc.logger.Debug("User status updated",
			logger.String("channel", pc.Name),
			logger.String("user_id", userID),
			logger.String("old_status", oldStatus),
			logger.String("new_status", status))
	}

	// Trigger update event
	if pc.onUpdate != nil {
		go pc.onUpdate(user)
	}

	return nil
}

// UpdateUserInfo updates a user's info in the presence channel
func (pc *PresenceChannel) UpdateUserInfo(userID string, userInfo map[string]interface{}) error {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	user, exists := pc.Users[userID]
	if !exists {
		return fmt.Errorf("user %s not found in presence channel", userID)
	}

	user.UserInfo = userInfo
	user.LastSeenAt = time.Now()

	if pc.logger != nil {
		pc.logger.Debug("User info updated",
			logger.String("channel", pc.Name),
			logger.String("user_id", userID))
	}

	// Trigger update event
	if pc.onUpdate != nil {
		go pc.onUpdate(user)
	}

	return nil
}

// GetUsers returns all users in the presence channel
func (pc *PresenceChannel) GetUsers() []*PresenceUser {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	users := make([]*PresenceUser, 0, len(pc.Users))
	for _, user := range pc.Users {
		users = append(users, user)
	}

	return users
}

// GetUser returns a specific user from the presence channel
func (pc *PresenceChannel) GetUser(userID string) (*PresenceUser, bool) {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	user, exists := pc.Users[userID]
	return user, exists
}

// GetUserByConnection returns a user by connection ID
func (pc *PresenceChannel) GetUserByConnection(connectionID string) (*PresenceUser, bool) {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	user, exists := pc.Connections[connectionID]
	return user, exists
}

// GetUserCount returns the number of users in the presence channel
func (pc *PresenceChannel) GetUserCount() int {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	return len(pc.Users)
}

// GetConnectionCount returns the number of connections in the presence channel
func (pc *PresenceChannel) GetConnectionCount() int {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	return len(pc.Connections)
}

// IsUserPresent checks if a user is present in the channel
func (pc *PresenceChannel) IsUserPresent(userID string) bool {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	_, exists := pc.Users[userID]
	return exists
}

// GetPresenceData returns presence data for the channel
func (pc *PresenceChannel) GetPresenceData() map[string]interface{} {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	users := make([]map[string]interface{}, 0, len(pc.Users))
	for _, user := range pc.Users {
		userData := map[string]interface{}{
			"id":           user.UserID,
			"user_id":      user.UserID,
			"status":       user.Status,
			"joined_at":    user.JoinedAt,
			"last_seen_at": user.LastSeenAt,
		}

		// Add user info
		for key, value := range user.UserInfo {
			userData[key] = value
		}

		users = append(users, userData)
	}

	return map[string]interface{}{
		"count": len(pc.Users),
		"users": users,
	}
}

// CleanupInactiveUsers removes users who haven't been seen for a while
func (pc *PresenceChannel) CleanupInactiveUsers(timeout time.Duration) []*PresenceUser {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	now := time.Now()
	inactiveUsers := make([]*PresenceUser, 0)

	for userID, user := range pc.Users {
		if now.Sub(user.LastSeenAt) > timeout {
			// Mark as offline and remove
			user.Status = "offline"
			delete(pc.Users, userID)

			// Remove all connections for this user
			for connID, connUser := range pc.Connections {
				if connUser.UserID == userID {
					delete(pc.Connections, connID)
				}
			}

			inactiveUsers = append(inactiveUsers, user)

			if pc.logger != nil {
				pc.logger.Info("Cleaned up inactive user",
					logger.String("channel", pc.Name),
					logger.String("user_id", userID),
					logger.Duration("inactive_for", now.Sub(user.LastSeenAt)))
			}

			// Trigger leave event
			if pc.onLeave != nil {
				go pc.onLeave(user)
			}
		}
	}

	return inactiveUsers
}

// PresenceManager manages multiple presence channels
type PresenceManager struct {
	channels map[string]*PresenceChannel
	mu       sync.RWMutex
	logger   logger.Logger
	cleanup  struct {
		interval time.Duration
		timeout  time.Duration
		stopCh   chan struct{}
	}
}

// NewPresenceManager creates a new presence manager
func NewPresenceManager(logger logger.Logger) *PresenceManager {
	pm := &PresenceManager{
		channels: make(map[string]*PresenceChannel),
		logger:   logger,
	}

	// Set default cleanup settings
	pm.cleanup.interval = 5 * time.Minute
	pm.cleanup.timeout = 10 * time.Minute
	pm.cleanup.stopCh = make(chan struct{})

	return pm
}

// GetOrCreateChannel gets or creates a presence channel
func (pm *PresenceManager) GetOrCreateChannel(channelName string) *PresenceChannel {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	channel, exists := pm.channels[channelName]
	if !exists {
		channel = NewPresenceChannel(channelName, pm.logger)
		pm.channels[channelName] = channel

		// Set up event handlers for broadcasting
		channel.SetEventHandlers(
			pm.handleUserJoin,
			pm.handleUserLeave,
			pm.handleUserUpdate,
		)

		if pm.logger != nil {
			pm.logger.Info("Created new presence channel",
				logger.String("channel", channelName))
		}
	}

	return channel
}

// GetChannel returns a presence channel if it exists
func (pm *PresenceManager) GetChannel(channelName string) (*PresenceChannel, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	channel, exists := pm.channels[channelName]
	return channel, exists
}

// RemoveChannel removes a presence channel
func (pm *PresenceManager) RemoveChannel(channelName string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	delete(pm.channels, channelName)

	if pm.logger != nil {
		pm.logger.Info("Removed presence channel",
			logger.String("channel", channelName))
	}
}

// JoinChannel adds a user to a presence channel
func (pm *PresenceManager) JoinChannel(channelName, connectionID, userID string, userInfo map[string]interface{}) (*PresenceUser, error) {
	channel := pm.GetOrCreateChannel(channelName)
	return channel.Join(connectionID, userID, userInfo)
}

// LeaveChannel removes a user from a presence channel
func (pm *PresenceManager) LeaveChannel(channelName, connectionID string) (*PresenceUser, error) {
	channel, exists := pm.GetChannel(channelName)
	if !exists {
		return nil, fmt.Errorf("presence channel %s not found", channelName)
	}

	return channel.Leave(connectionID)
}

// LeaveAllChannels removes a connection from all presence channels
func (pm *PresenceManager) LeaveAllChannels(connectionID string) []*PresenceUser {
	pm.mu.RLock()
	channels := make([]*PresenceChannel, 0, len(pm.channels))
	for _, channel := range pm.channels {
		channels = append(channels, channel)
	}
	pm.mu.RUnlock()

	leftUsers := make([]*PresenceUser, 0)
	for _, channel := range channels {
		if user, err := channel.Leave(connectionID); err == nil && user != nil {
			leftUsers = append(leftUsers, user)
		}
	}

	return leftUsers
}

// GetChannelUsers returns users in a presence channel
func (pm *PresenceManager) GetChannelUsers(channelName string) ([]*PresenceUser, error) {
	channel, exists := pm.GetChannel(channelName)
	if !exists {
		return nil, fmt.Errorf("presence channel %s not found", channelName)
	}

	return channel.GetUsers(), nil
}

// GetChannelPresenceData returns presence data for a channel
func (pm *PresenceManager) GetChannelPresenceData(channelName string) (map[string]interface{}, error) {
	channel, exists := pm.GetChannel(channelName)
	if !exists {
		return nil, fmt.Errorf("presence channel %s not found", channelName)
	}

	return channel.GetPresenceData(), nil
}

// UpdateUserStatus updates a user's status in a channel
func (pm *PresenceManager) UpdateUserStatus(channelName, userID, status string) error {
	channel, exists := pm.GetChannel(channelName)
	if !exists {
		return fmt.Errorf("presence channel %s not found", channelName)
	}

	return channel.UpdateUserStatus(userID, status)
}

// UpdateUserInfo updates a user's info in a channel
func (pm *PresenceManager) UpdateUserInfo(channelName, userID string, userInfo map[string]interface{}) error {
	channel, exists := pm.GetChannel(channelName)
	if !exists {
		return fmt.Errorf("presence channel %s not found", channelName)
	}

	return channel.UpdateUserInfo(userID, userInfo)
}

// StartCleanup starts the cleanup process for inactive users
func (pm *PresenceManager) StartCleanup() {
	go pm.cleanupWorker()
}

// StopCleanup stops the cleanup process
func (pm *PresenceManager) StopCleanup() {
	close(pm.cleanup.stopCh)
}

// SetCleanupSettings configures cleanup settings
func (pm *PresenceManager) SetCleanupSettings(interval, timeout time.Duration) {
	pm.cleanup.interval = interval
	pm.cleanup.timeout = timeout
}

// cleanupWorker runs the cleanup process
func (pm *PresenceManager) cleanupWorker() {
	ticker := time.NewTicker(pm.cleanup.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			pm.cleanupInactiveUsers()
		case <-pm.cleanup.stopCh:
			return
		}
	}
}

// cleanupInactiveUsers cleans up inactive users from all channels
func (pm *PresenceManager) cleanupInactiveUsers() {
	pm.mu.RLock()
	channels := make([]*PresenceChannel, 0, len(pm.channels))
	for _, channel := range pm.channels {
		channels = append(channels, channel)
	}
	pm.mu.RUnlock()

	totalCleaned := 0
	for _, channel := range channels {
		inactiveUsers := channel.CleanupInactiveUsers(pm.cleanup.timeout)
		totalCleaned += len(inactiveUsers)
	}

	if totalCleaned > 0 && pm.logger != nil {
		pm.logger.Info("Cleaned up inactive users",
			logger.Int("total_cleaned", totalCleaned))
	}
}

// GetStats returns presence statistics
func (pm *PresenceManager) GetStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	totalUsers := 0
	totalConnections := 0
	channelStats := make(map[string]interface{})

	for name, channel := range pm.channels {
		userCount := channel.GetUserCount()
		connCount := channel.GetConnectionCount()

		totalUsers += userCount
		totalConnections += connCount

		channelStats[name] = map[string]interface{}{
			"users":       userCount,
			"connections": connCount,
		}
	}

	return map[string]interface{}{
		"total_channels":    len(pm.channels),
		"total_users":       totalUsers,
		"total_connections": totalConnections,
		"channels":          channelStats,
	}
}

// Event handlers for broadcasting presence events

func (pm *PresenceManager) handleUserJoin(user *PresenceUser) {
	// This would typically broadcast a user joined event
	if pm.logger != nil {
		pm.logger.Debug("User joined presence channel",
			logger.String("user_id", user.UserID),
			logger.String("connection_id", user.ConnectionID))
	}
}

func (pm *PresenceManager) handleUserLeave(user *PresenceUser) {
	// This would typically broadcast a user left event
	if pm.logger != nil {
		pm.logger.Debug("User left presence channel",
			logger.String("user_id", user.UserID),
			logger.String("connection_id", user.ConnectionID))
	}
}

func (pm *PresenceManager) handleUserUpdate(user *PresenceUser) {
	// This would typically broadcast a user updated event
	if pm.logger != nil {
		pm.logger.Debug("User updated in presence channel",
			logger.String("user_id", user.UserID),
			logger.String("status", user.Status))
	}
}

// PresenceEvent represents a presence-related event
type PresenceEvent struct {
	*BaseBroadcastEvent
	EventType string        `json:"event_type"` // join, leave, update
	User      *PresenceUser `json:"user"`
	Channel   string        `json:"channel"`
}

// NewPresenceJoinEvent creates a user joined event
func NewPresenceJoinEvent(channel string, user *PresenceUser) *PresenceEvent {
	return &PresenceEvent{
		BaseBroadcastEvent: NewBaseBroadcastEvent(
			"presence.user_joined",
			[]string{channel},
			map[string]interface{}{
				"event_type": "join",
				"user":       user,
				"channel":    channel,
			},
		),
		EventType: "join",
		User:      user,
		Channel:   channel,
	}
}

// NewPresenceLeaveEvent creates a user left event
func NewPresenceLeaveEvent(channel string, user *PresenceUser) *PresenceEvent {
	return &PresenceEvent{
		BaseBroadcastEvent: NewBaseBroadcastEvent(
			"presence.user_left",
			[]string{channel},
			map[string]interface{}{
				"event_type": "leave",
				"user":       user,
				"channel":    channel,
			},
		),
		EventType: "leave",
		User:      user,
		Channel:   channel,
	}
}

// NewPresenceUpdateEvent creates a user updated event
func NewPresenceUpdateEvent(channel string, user *PresenceUser) *PresenceEvent {
	return &PresenceEvent{
		BaseBroadcastEvent: NewBaseBroadcastEvent(
			"presence.user_updated",
			[]string{channel},
			map[string]interface{}{
				"event_type": "update",
				"user":       user,
				"channel":    channel,
			},
		),
		EventType: "update",
		User:      user,
		Channel:   channel,
	}
}
