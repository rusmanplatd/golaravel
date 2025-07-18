package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// WebhookChannel handles webhook notifications
type WebhookChannel struct {
	client      *http.Client
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      WebhookChannelConfig
}

// WebhookChannelConfig represents configuration for the webhook channel
type WebhookChannelConfig struct {
	URL          string            `json:"url"`
	Method       string            `json:"method"`
	Headers      map[string]string `json:"headers"`
	DefaultQueue bool              `json:"default_queue"`
	Timeout      int               `json:"timeout"` // seconds
	VerifySSL    bool              `json:"verify_ssl"`
	Secret       string            `json:"secret"`      // For HMAC signature
	SignHeader   string            `json:"sign_header"` // Header name for signature
}

// NewWebhookChannel creates a new webhook channel
func NewWebhookChannel(logger logger.Logger, config WebhookChannelConfig) *WebhookChannel {
	client := &http.Client{
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	if config.Timeout == 0 {
		client.Timeout = 30 * time.Second
	}

	// Set default method
	if config.Method == "" {
		config.Method = "POST"
	}

	// Set default headers
	if config.Headers == nil {
		config.Headers = make(map[string]string)
	}
	if config.Headers["Content-Type"] == "" {
		config.Headers["Content-Type"] = "application/json"
	}

	return &WebhookChannel{
		client:      client,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends a webhook notification
func (c *WebhookChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has webhook notifications enabled
	if !recipient.IsChannelEnabled("webhook") {
		c.logger.Debug("Webhook channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to webhook message
	webhookMessage, err := notification.ToWebhook()
	if err != nil {
		return fmt.Errorf("failed to convert notification to webhook message: %w", err)
	}

	// Use recipient's webhook URL if available, otherwise use default
	webhookURL := recipient.GetRouteFor("webhook")
	if webhookURL == "" {
		webhookURL = c.config.URL
	}
	if webhookURL == "" {
		return fmt.Errorf("no webhook URL configured for recipient %s", recipient.GetID())
	}

	// Override webhook message URL if not set
	if webhookMessage.URL == "" {
		webhookMessage.URL = webhookURL
	}

	// Set default method if not set
	if webhookMessage.Method == "" {
		webhookMessage.Method = c.config.Method
	}

	// Set default timeout if not set
	if webhookMessage.Timeout == 0 {
		webhookMessage.Timeout = time.Duration(c.config.Timeout) * time.Second
		if webhookMessage.Timeout == 0 {
			webhookMessage.Timeout = 30 * time.Second
		}
	}

	// Merge headers
	if webhookMessage.Headers == nil {
		webhookMessage.Headers = make(map[string]string)
	}
	for key, value := range c.config.Headers {
		if webhookMessage.Headers[key] == "" {
			webhookMessage.Headers[key] = value
		}
	}

	return c.sendWebhook(ctx, webhookMessage)
}

// sendWebhook sends the actual webhook request
func (c *WebhookChannel) sendWebhook(ctx context.Context, message *WebhookMessage) error {
	var body io.Reader

	// Prepare request body
	if message.Body != nil {
		switch v := message.Body.(type) {
		case string:
			body = strings.NewReader(v)
		case []byte:
			body = bytes.NewReader(v)
		default:
			jsonBody, err := json.Marshal(v)
			if err != nil {
				return fmt.Errorf("failed to marshal webhook body: %w", err)
			}
			body = bytes.NewReader(jsonBody)
		}
	}

	// Create request with timeout context
	reqCtx, cancel := context.WithTimeout(ctx, message.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, message.Method, message.URL, body)
	if err != nil {
		return fmt.Errorf("failed to create webhook request: %w", err)
	}

	// Set headers
	for key, value := range message.Headers {
		req.Header.Set(key, value)
	}

	// Add signature if secret is configured
	if c.config.Secret != "" && c.config.SignHeader != "" {
		signature, err := c.generateSignature(message.Body, c.config.Secret)
		if err != nil {
			return fmt.Errorf("failed to generate webhook signature: %w", err)
		}
		req.Header.Set(c.config.SignHeader, signature)
	}

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	c.logger.Info("Webhook notification sent successfully",
		logger.String("url", message.URL),
		logger.String("method", message.Method),
		logger.Int("status_code", resp.StatusCode))

	return nil
}

// generateSignature generates HMAC signature for webhook security
func (c *WebhookChannel) generateSignature(body interface{}, secret string) (string, error) {
	// Laravel-style HMAC signature implementation with crypto/hmac

	// Convert body to bytes
	var bodyBytes []byte
	var err error

	switch v := body.(type) {
	case string:
		bodyBytes = []byte(v)
	case []byte:
		bodyBytes = v
	default:
		// Marshal to JSON for other types
		bodyBytes, err = json.Marshal(v)
		if err != nil {
			return "", fmt.Errorf("failed to marshal body for signature: %w", err)
		}
	}

	// Create HMAC-SHA256 hash with the secret key
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(bodyBytes)
	signature := hex.EncodeToString(h.Sum(nil))

	// Format signature similar to Laravel's Webhook signature
	// Laravel uses "sha256=hash" format for webhook signatures
	return fmt.Sprintf("sha256=%s", signature), nil
}

// verifySignature verifies the HMAC signature from a webhook request
func (c *WebhookChannel) verifySignature(body []byte, signature string, secret string) bool {
	// Calculate expected signature
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(body)
	expectedSignature := fmt.Sprintf("sha256=%s", hex.EncodeToString(h.Sum(nil)))

	// Compare signatures using constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(expectedSignature), []byte(signature))
}

// ValidateWebhookRequest validates a webhook request signature
func (c *WebhookChannel) ValidateWebhookRequest(r *http.Request, secret string) (bool, error) {
	// Get signature from header
	signatureHeader := c.config.SignHeader
	if signatureHeader == "" {
		signatureHeader = "X-Signature"
	}

	signature := r.Header.Get(signatureHeader)
	if signature == "" {
		return false, fmt.Errorf("missing signature header: %s", signatureHeader)
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return false, fmt.Errorf("failed to read request body: %w", err)
	}

	// Restore request body for further processing
	r.Body = io.NopCloser(bytes.NewBuffer(body))

	// Verify signature
	if !c.verifySignature(body, signature, secret) {
		return false, fmt.Errorf("invalid signature")
	}

	return true, nil
}

// GetName returns the channel name
func (c *WebhookChannel) GetName() string {
	return "webhook"
}

// ShouldQueue returns whether notifications should be queued
func (c *WebhookChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *WebhookChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive webhook notifications
func (c *WebhookChannel) ValidateRecipient(recipient Recipient) error {
	webhookURL := recipient.GetRouteFor("webhook")
	if webhookURL == "" && c.config.URL == "" {
		return fmt.Errorf("recipient %s has no webhook URL configured", recipient.GetID())
	}

	// Basic URL validation
	if webhookURL != "" && !strings.HasPrefix(webhookURL, "http") {
		return fmt.Errorf("invalid webhook URL: %s", webhookURL)
	}

	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *WebhookChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}
