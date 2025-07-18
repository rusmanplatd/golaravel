package channels

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"golang.org/x/net/http2"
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
	// Laravel-style APNs implementation with HTTP/2 and JWT
	// TODO: In a real implementation, you would use the APNs HTTP/2 API with JWT authentication

	// Validate configuration
	if c.config.APNsKeyID == "" || c.config.APNsTeamID == "" || c.config.APNsBundleID == "" || c.config.APNsKeyPath == "" {
		return fmt.Errorf("incomplete APNs configuration")
	}

	// Read private key file
	privateKeyData, err := os.ReadFile(c.config.APNsKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read APNs private key: %w", err)
	}

	// Parse private key
	block, _ := pem.Decode(privateKeyData)
	if block == nil || block.Type != "PRIVATE KEY" {
		return fmt.Errorf("failed to decode APNs private key")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse APNs private key: %w", err)
	}

	ecdsaKey, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return fmt.Errorf("APNs key is not an ECDSA key")
	}

	// Generate JWT token
	token, err := c.generateAPNsJWT(ecdsaKey)
	if err != nil {
		return fmt.Errorf("failed to generate APNs JWT: %w", err)
	}

	// Determine APNs URL based on production flag
	baseURL := "https://api.development.push.apple.com"
	if c.config.APNsProduction {
		baseURL = "https://api.push.apple.com"
	}

	// Create request URL
	deviceToken := message.DeviceID
	url := fmt.Sprintf("%s/3/device/%s", baseURL, deviceToken)

	// Prepare payload
	payload := map[string]interface{}{
		"aps": map[string]interface{}{
			"alert": map[string]interface{}{
				"title": message.Title,
				"body":  message.Body,
			},
			"content-available": 1,
		},
	}

	// Add optional fields
	if message.Sound != "" {
		payload["aps"].(map[string]interface{})["sound"] = message.Sound
	}

	if message.Badge > 0 {
		payload["aps"].(map[string]interface{})["badge"] = message.Badge
	}

	// Add custom data
	if len(message.Data) > 0 {
		for k, v := range message.Data {
			if k != "aps" { // Prevent overriding the aps dictionary
				payload[k] = v
			}
		}
	}

	// Marshal payload to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal APNs payload: %w", err)
	}

	// Create HTTP/2 client
	transport := &http2.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create APNs request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("apns-topic", c.config.APNsBundleID)
	req.Header.Set("apns-push-type", "alert") // For notification

	// Set optional headers
	if message.Priority == "high" {
		req.Header.Set("apns-priority", "10") // High priority
	} else {
		req.Header.Set("apns-priority", "5") // Normal priority
	}

	if message.TTL > 0 {
		expiration := time.Now().Add(time.Duration(message.TTL) * time.Second).Unix()
		req.Header.Set("apns-expiration", fmt.Sprintf("%d", expiration))
	}

	// Set unique ID for this notification
	apnsID := uuid.New().String()
	req.Header.Set("apns-id", apnsID)

	// Send request
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send APNs push: %w", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode == 200 {
		c.logger.Info("Push notification sent successfully via APNs",
			logger.String("device_id", message.DeviceID),
			logger.String("title", message.Title),
			logger.String("apns_id", apnsID))
		return nil
	}

	// Handle error response
	var errorResponse struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&errorResponse); err != nil {
		return fmt.Errorf("APNs push failed with status %d", resp.StatusCode)
	}

	return fmt.Errorf("APNs push failed: %s", errorResponse.Reason)
}

// generateAPNsJWT generates a JWT token for APNs authentication
func (c *PushChannel) generateAPNsJWT(privateKey *ecdsa.PrivateKey) (string, error) {
	// Create JWT header
	header := map[string]interface{}{
		"alg": "ES256",
		"kid": c.config.APNsKeyID,
	}

	// Create JWT claims
	now := time.Now()
	claims := map[string]interface{}{
		"iss": c.config.APNsTeamID,
		"iat": now.Unix(),
	}

	// Create JWT token
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JWT header: %w", err)
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JWT claims: %w", err)
	}

	// Base64 encode header and claims
	headerBase64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	claimsBase64 := base64.RawURLEncoding.EncodeToString(claimsJSON)

	// Create signature input
	signatureInput := headerBase64 + "." + claimsBase64

	// Create signature
	hash := sha256.Sum256([]byte(signatureInput))
	r, s, err := ecdsa.Sign(rand.Reader, privateKey, hash[:])
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	// Convert signature to ASN.1 DER format
	signature, err := asn1.Marshal(struct {
		R, S *big.Int
	}{r, s})
	if err != nil {
		return "", fmt.Errorf("failed to marshal signature: %w", err)
	}

	// Base64 encode signature
	signatureBase64 := base64.RawURLEncoding.EncodeToString(signature)

	// Create JWT token
	token := headerBase64 + "." + claimsBase64 + "." + signatureBase64

	return token, nil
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
