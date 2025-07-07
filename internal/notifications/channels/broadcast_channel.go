package channels

import (
	"context"
	"fmt"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// BroadcastChannel handles real-time broadcast notifications
type BroadcastChannel struct {
	broadcaster broadcasting.Broadcaster
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      BroadcastChannelConfig
}

// BroadcastChannelConfig represents configuration for the broadcast channel
type BroadcastChannelConfig struct {
	DefaultQueue bool     `json:"default_queue"`
	Channels     []string `json:"channels"`   // Default channels to broadcast to
	EventName    string   `json:"event_name"` // Default event name
}

// NewBroadcastChannel creates a new broadcast channel
func NewBroadcastChannel(broadcaster broadcasting.Broadcaster, logger logger.Logger, config BroadcastChannelConfig) *BroadcastChannel {
	// Set default event name
	if config.EventName == "" {
		config.EventName = "notification.received"
	}

	return &BroadcastChannel{
		broadcaster: broadcaster,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends a broadcast notification
func (c *BroadcastChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has broadcast notifications enabled
	if !recipient.IsChannelEnabled("broadcast") {
		c.logger.Debug("Broadcast channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Get broadcast data from notification
	broadcastData, err := c.prepareBroadcastData(notification, recipient)
	if err != nil {
		return fmt.Errorf("failed to prepare broadcast data: %w", err)
	}

	// Determine channels to broadcast to
	channels := c.getBroadcastChannels(notification, recipient)
	if len(channels) == 0 {
		return fmt.Errorf("no broadcast channels configured for recipient %s", recipient.GetID())
	}

	// Create broadcast event
	event := broadcasting.NewBaseBroadcastEvent(
		c.config.EventName,
		channels,
		broadcastData,
	)

	// Broadcast the event
	if err := c.broadcaster.Broadcast(event); err != nil {
		return fmt.Errorf("failed to broadcast notification: %w", err)
	}

	c.logger.Info("Broadcast notification sent successfully",
		logger.String("recipient_id", recipient.GetID()),
		logger.String("notification_id", notification.GetID()),
		logger.String("channels", fmt.Sprintf("%v", channels)))

	return nil
}

// prepareBroadcastData prepares the data to be broadcast
func (c *BroadcastChannel) prepareBroadcastData(notification Notification, recipient Recipient) (map[string]interface{}, error) {
	// Try to get custom broadcast data from notification
	if broadcastable, ok := notification.(BroadcastableNotification); ok {
		return broadcastable.ToBroadcast(recipient)
	}

	// Fall back to default broadcast data
	return map[string]interface{}{
		"id":           notification.GetID(),
		"type":         notification.GetType(),
		"title":        notification.GetTitle(),
		"message":      notification.GetMessage(),
		"data":         notification.GetData(),
		"priority":     notification.GetPriority(),
		"recipient_id": recipient.GetID(),
		"timestamp":    fmt.Sprintf("%d", notification.GetDelay().Nanoseconds()),
	}, nil
}

// getBroadcastChannels determines which channels to broadcast to
func (c *BroadcastChannel) getBroadcastChannels(notification Notification, recipient Recipient) []string {
	var channels []string

	// Check if notification specifies custom channels
	if broadcastable, ok := notification.(BroadcastableNotification); ok {
		customChannels := broadcastable.GetBroadcastChannels(recipient)
		if len(customChannels) > 0 {
			channels = append(channels, customChannels...)
		}
	}

	// Add recipient-specific channels
	recipientChannels := recipient.GetRouteFor("broadcast")
	if recipientChannels != "" {
		channels = append(channels, recipientChannels)
	}

	// Add default private user channel
	channels = append(channels, fmt.Sprintf("private-user.%s", recipient.GetID()))

	// Add configured default channels
	for _, channel := range c.config.Channels {
		// Replace placeholders
		if channel == "{user_id}" {
			channel = fmt.Sprintf("private-user.%s", recipient.GetID())
		}
		channels = append(channels, channel)
	}

	// Remove duplicates
	return c.removeDuplicateChannels(channels)
}

// removeDuplicateChannels removes duplicate channels from the slice
func (c *BroadcastChannel) removeDuplicateChannels(channels []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, channel := range channels {
		if !seen[channel] {
			seen[channel] = true
			result = append(result, channel)
		}
	}

	return result
}

// GetName returns the channel name
func (c *BroadcastChannel) GetName() string {
	return "broadcast"
}

// ShouldQueue returns whether notifications should be queued
func (c *BroadcastChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *BroadcastChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive broadcast notifications
func (c *BroadcastChannel) ValidateRecipient(recipient Recipient) error {
	if recipient.GetID() == "" {
		return fmt.Errorf("recipient has no ID for broadcast notifications")
	}
	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *BroadcastChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}

// BroadcastableNotification interface for notifications that support custom broadcast data
type BroadcastableNotification interface {
	ToBroadcast(recipient Recipient) (map[string]interface{}, error)
	GetBroadcastChannels(recipient Recipient) []string
}
