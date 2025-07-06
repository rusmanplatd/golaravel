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

// SlackChannel handles Slack notifications
type SlackChannel struct {
	client      *http.Client
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      SlackChannelConfig
}

// SlackChannelConfig represents configuration for the Slack channel
type SlackChannelConfig struct {
	WebhookURL   string `json:"webhook_url"`
	Token        string `json:"token"`
	Channel      string `json:"channel"`
	Username     string `json:"username"`
	IconEmoji    string `json:"icon_emoji"`
	IconURL      string `json:"icon_url"`
	DefaultQueue bool   `json:"default_queue"`
	Timeout      int    `json:"timeout"` // seconds
}

// NewSlackChannel creates a new Slack channel
func NewSlackChannel(logger logger.Logger, config SlackChannelConfig) *SlackChannel {
	client := &http.Client{
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	if config.Timeout == 0 {
		client.Timeout = 30 * time.Second
	}

	return &SlackChannel{
		client:      client,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends a Slack notification
func (c *SlackChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has Slack notifications enabled
	if !recipient.IsChannelEnabled("slack") {
		c.logger.Debug("Slack channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Check quiet hours
	if recipient.IsInQuietHours() {
		c.logger.Debug("Recipient is in quiet hours, skipping Slack notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to Slack message
	slackMessage, err := notification.ToSlack()
	if err != nil {
		return fmt.Errorf("failed to convert notification to Slack message: %w", err)
	}

	// Set default values if not provided
	if slackMessage.Channel == "" {
		slackMessage.Channel = recipient.GetRouteFor("slack")
		if slackMessage.Channel == "" {
			slackMessage.Channel = c.config.Channel
		}
	}

	if slackMessage.Username == "" {
		slackMessage.Username = c.config.Username
	}

	if slackMessage.IconEmoji == "" && slackMessage.IconURL == "" {
		if c.config.IconEmoji != "" {
			slackMessage.IconEmoji = c.config.IconEmoji
		} else if c.config.IconURL != "" {
			slackMessage.IconURL = c.config.IconURL
		}
	}

	// Send the message
	if c.config.WebhookURL != "" {
		return c.sendViaWebhook(ctx, slackMessage)
	} else if c.config.Token != "" {
		return c.sendViaAPI(ctx, slackMessage)
	}

	return fmt.Errorf("no Slack webhook URL or token configured")
}

// sendViaWebhook sends message via Slack webhook
func (c *SlackChannel) sendViaWebhook(ctx context.Context, message *SlackMessage) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.WebhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack webhook returned status %d", resp.StatusCode)
	}

	c.logger.Info("Slack notification sent successfully via webhook",
		logger.String("channel", message.Channel),
		logger.String("text", message.Text))

	return nil
}

// sendViaAPI sends message via Slack API
func (c *SlackChannel) sendViaAPI(ctx context.Context, message *SlackMessage) error {
	// Prepare API payload
	payload := map[string]interface{}{
		"channel": message.Channel,
		"text":    message.Text,
	}

	if message.Username != "" {
		payload["username"] = message.Username
	}
	if message.IconEmoji != "" {
		payload["icon_emoji"] = message.IconEmoji
	}
	if message.IconURL != "" {
		payload["icon_url"] = message.IconURL
	}
	if len(message.Attachments) > 0 {
		payload["attachments"] = message.Attachments
	}
	if len(message.Blocks) > 0 {
		payload["blocks"] = message.Blocks
	}
	if message.ThreadTS != "" {
		payload["thread_ts"] = message.ThreadTS
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack API payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://slack.com/api/chat.postMessage", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create API request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.Token)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Slack API request: %w", err)
	}
	defer resp.Body.Close()

	var apiResponse struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return fmt.Errorf("failed to decode Slack API response: %w", err)
	}

	if !apiResponse.OK {
		return fmt.Errorf("Slack API error: %s", apiResponse.Error)
	}

	c.logger.Info("Slack notification sent successfully via API",
		logger.String("channel", message.Channel),
		logger.String("text", message.Text))

	return nil
}

// GetName returns the channel name
func (c *SlackChannel) GetName() string {
	return "slack"
}

// ShouldQueue returns whether notifications should be queued
func (c *SlackChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *SlackChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive Slack notifications
func (c *SlackChannel) ValidateRecipient(recipient Recipient) error {
	slackChannel := recipient.GetRouteFor("slack")
	if slackChannel == "" && c.config.Channel == "" {
		return fmt.Errorf("recipient %s has no Slack channel configured", recipient.GetID())
	}
	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *SlackChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}
