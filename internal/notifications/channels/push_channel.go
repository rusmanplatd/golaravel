package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// PushChannel handles push notifications
type PushChannel struct {
	client      *http.Client
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      PushChannelConfig
}

// PushChannelConfig represents configuration for the push channel
type PushChannelConfig struct {
	Provider     string `json:"provider"` // fcm, apns
	DefaultQueue bool   `json:"default_queue"`
	Timeout      int    `json:"timeout"` // seconds

	// FCM configuration
	FCMServerKey string `json:"fcm_server_key"`
	FCMSenderID  string `json:"fcm_sender_id"`
	FCMURL       string `json:"fcm_url"`

	// APNs configuration
	APNsKeyID      string `json:"apns_key_id"`
	APNsTeamID     string `json:"apns_team_id"`
	APNsBundleID   string `json:"apns_bundle_id"`
	APNsKeyPath    string `json:"apns_key_path"`
	APNsProduction bool   `json:"apns_production"`
}

// NewPushChannel creates a new push channel
func NewPushChannel(logger logger.Logger, config PushChannelConfig) *PushChannel {
	client := &http.Client{
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	if config.Timeout == 0 {
		client.Timeout = 30 * time.Second
	}

	// Set default URLs
	if config.FCMURL == "" {
		config.FCMURL = "https://fcm.googleapis.com/fcm/send"
	}

	return &PushChannel{
		client:      client,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends a push notification
func (c *PushChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has push notifications enabled
	if !recipient.IsChannelEnabled("push") {
		c.logger.Debug("Push channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Check quiet hours
	if recipient.IsInQuietHours() {
		c.logger.Debug("Recipient is in quiet hours, skipping push notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to push message
	pushMessage, err := notification.ToPush()
	if err != nil {
		return fmt.Errorf("failed to convert notification to push message: %w", err)
	}

	// Set device ID if not already set
	if pushMessage.DeviceID == "" {
		deviceID := recipient.GetRouteFor("push")
		if deviceID == "" {
			return fmt.Errorf("no device ID found for recipient %s", recipient.GetID())
		}
		pushMessage.DeviceID = deviceID
	}

	// Send based on provider
	switch c.config.Provider {
	case "fcm":
		return c.sendViaFCM(ctx, pushMessage)
	case "apns":
		return c.sendViaAPNs(ctx, pushMessage)
	default:
		return fmt.Errorf("unsupported push provider: %s", c.config.Provider)
	}
}

// sendViaFCM sends push notification via Firebase Cloud Messaging
func (c *PushChannel) sendViaFCM(ctx context.Context, message *PushMessage) error {
	payload := map[string]interface{}{
		"to": message.DeviceID,
		"notification": map[string]interface{}{
			"title": message.Title,
			"body":  message.Body,
		},
	}

	// Add optional fields
	if message.Icon != "" {
		payload["notification"].(map[string]interface{})["icon"] = message.Icon
	}
	if message.Sound != "" {
		payload["notification"].(map[string]interface{})["sound"] = message.Sound
	}
	if message.Badge > 0 {
		payload["notification"].(map[string]interface{})["badge"] = message.Badge
	}
	if len(message.Data) > 0 {
		payload["data"] = message.Data
	}
	if message.Priority != "" {
		payload["priority"] = message.Priority
	}
	if message.TTL > 0 {
		payload["time_to_live"] = message.TTL
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal FCM payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.FCMURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create FCM request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "key="+c.config.FCMServerKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send FCM push: %w", err)
	}
	defer resp.Body.Close()

	var fcmResp struct {
		Success int `json:"success"`
		Failure int `json:"failure"`
		Results []struct {
			MessageID string `json:"message_id"`
			Error     string `json:"error"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&fcmResp); err != nil {
		return fmt.Errorf("failed to decode FCM response: %w", err)
	}

	if fcmResp.Failure > 0 && len(fcmResp.Results) > 0 {
		return fmt.Errorf("FCM push failed: %s", fcmResp.Results[0].Error)
	}

	c.logger.Info("Push notification sent successfully via FCM",
		logger.String("device_id", message.DeviceID),
		logger.String("title", message.Title))

	return nil
}

// sendViaAPNs sends push notification via Apple Push Notification service
func (c *PushChannel) sendViaAPNs(ctx context.Context, message *PushMessage) error {
	// This is a simplified implementation
	// TODO: In a real implementation, you would use the APNs HTTP/2 API with JWT authentication
	return fmt.Errorf("APNs push implementation not yet available - please use a proper APNs library")
}

// GetName returns the channel name
func (c *PushChannel) GetName() string {
	return "push"
}

// ShouldQueue returns whether notifications should be queued
func (c *PushChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *PushChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive push notifications
func (c *PushChannel) ValidateRecipient(recipient Recipient) error {
	deviceID := recipient.GetRouteFor("push")
	if deviceID == "" {
		return fmt.Errorf("recipient %s has no device ID", recipient.GetID())
	}

	// Basic device ID validation
	if len(deviceID) < 10 {
		return fmt.Errorf("invalid device ID: %s", deviceID)
	}

	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *PushChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}
