package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// SMSChannel handles SMS notifications
type SMSChannel struct {
	client      *http.Client
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      SMSChannelConfig
}

// SMSChannelConfig represents configuration for the SMS channel
type SMSChannelConfig struct {
	Provider     string `json:"provider"` // twilio, nexmo, aws_sns
	From         string `json:"from"`     // Sender phone number or name
	DefaultQueue bool   `json:"default_queue"`
	Timeout      int    `json:"timeout"` // seconds

	// Twilio configuration
	TwilioAccountSID string `json:"twilio_account_sid"`
	TwilioAuthToken  string `json:"twilio_auth_token"`
	TwilioAPIURL     string `json:"twilio_api_url"`

	// Nexmo/Vonage configuration
	NexmoAPIKey    string `json:"nexmo_api_key"`
	NexmoAPISecret string `json:"nexmo_api_secret"`
	NexmoAPIURL    string `json:"nexmo_api_url"`

	// AWS SNS configuration
	AWSRegion          string `json:"aws_region"`
	AWSAccessKeyID     string `json:"aws_access_key_id"`
	AWSSecretAccessKey string `json:"aws_secret_access_key"`
}

// NewSMSChannel creates a new SMS channel
func NewSMSChannel(logger logger.Logger, config SMSChannelConfig) *SMSChannel {
	client := &http.Client{
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	if config.Timeout == 0 {
		client.Timeout = 30 * time.Second
	}

	// Set default API URLs
	if config.TwilioAPIURL == "" {
		config.TwilioAPIURL = "https://api.twilio.com/2010-04-01"
	}
	if config.NexmoAPIURL == "" {
		config.NexmoAPIURL = "https://rest.nexmo.com/sms/json"
	}

	return &SMSChannel{
		client:      client,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends an SMS notification
func (c *SMSChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has SMS enabled
	if !recipient.IsChannelEnabled("sms") {
		c.logger.Debug("SMS channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Check quiet hours
	if recipient.IsInQuietHours() {
		c.logger.Debug("Recipient is in quiet hours, skipping SMS notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to SMS message
	smsMessage, err := notification.ToSMS()
	if err != nil {
		return fmt.Errorf("failed to convert notification to SMS message: %w", err)
	}

	// Set recipient if not already set
	if smsMessage.To == "" {
		phoneNumber := recipient.GetRouteFor("sms")
		if phoneNumber == "" {
			return fmt.Errorf("no phone number found for recipient %s", recipient.GetID())
		}
		smsMessage.To = phoneNumber
	}

	// Set default from if not set
	if smsMessage.From == "" {
		smsMessage.From = c.config.From
	}

	// Send based on provider
	switch c.config.Provider {
	case "twilio":
		return c.sendViaTwilio(ctx, smsMessage)
	case "nexmo", "vonage":
		return c.sendViaNexmo(ctx, smsMessage)
	case "aws_sns":
		return c.sendViaAWSSNS(ctx, smsMessage)
	default:
		return fmt.Errorf("unsupported SMS provider: %s", c.config.Provider)
	}
}

// sendViaTwilio sends SMS via Twilio
func (c *SMSChannel) sendViaTwilio(ctx context.Context, message *SMSMessage) error {
	apiURL := fmt.Sprintf("%s/Accounts/%s/Messages.json", c.config.TwilioAPIURL, c.config.TwilioAccountSID)

	data := url.Values{}
	data.Set("To", message.To)
	data.Set("From", message.From)
	data.Set("Body", message.Body)

	if message.MediaURL != "" {
		data.Set("MediaUrl", message.MediaURL)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create Twilio request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.config.TwilioAccountSID, c.config.TwilioAuthToken)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Twilio SMS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errorResp struct {
			Message string `json:"message"`
			Code    int    `json:"code"`
		}
		json.NewDecoder(resp.Body).Decode(&errorResp)
		return fmt.Errorf("Twilio API error: %s (code: %d)", errorResp.Message, errorResp.Code)
	}

	c.logger.Info("SMS sent successfully via Twilio",
		logger.String("to", message.To),
		logger.String("from", message.From))

	return nil
}

// sendViaNexmo sends SMS via Nexmo/Vonage
func (c *SMSChannel) sendViaNexmo(ctx context.Context, message *SMSMessage) error {
	payload := map[string]interface{}{
		"api_key":    c.config.NexmoAPIKey,
		"api_secret": c.config.NexmoAPISecret,
		"to":         message.To,
		"from":       message.From,
		"text":       message.Body,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal Nexmo payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.NexmoAPIURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create Nexmo request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Nexmo SMS: %w", err)
	}
	defer resp.Body.Close()

	var nexmoResp struct {
		Messages []struct {
			Status    string `json:"status"`
			MessageID string `json:"message-id"`
			To        string `json:"to"`
			ErrorText string `json:"error-text"`
		} `json:"messages"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&nexmoResp); err != nil {
		return fmt.Errorf("failed to decode Nexmo response: %w", err)
	}

	if len(nexmoResp.Messages) == 0 {
		return fmt.Errorf("no messages in Nexmo response")
	}

	msg := nexmoResp.Messages[0]
	if msg.Status != "0" {
		return fmt.Errorf("Nexmo SMS failed: %s", msg.ErrorText)
	}

	c.logger.Info("SMS sent successfully via Nexmo",
		logger.String("to", message.To),
		logger.String("from", message.From),
		logger.String("message_id", msg.MessageID))

	return nil
}

// sendViaAWSSNS sends SMS via AWS SNS
func (c *SMSChannel) sendViaAWSSNS(ctx context.Context, message *SMSMessage) error {
	// Laravel-style AWS SNS implementation
	// TODO: In a real implementation, you would use the AWS SDK

	// Configure AWS credentials
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(c.config.AWSRegion),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			c.config.AWSAccessKeyID,
			c.config.AWSSecretAccessKey,
			"",
		)),
	)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create SNS client
	snsClient := sns.NewFromConfig(cfg)

	// Prepare message attributes for sender ID
	messageAttributes := map[string]types.MessageAttributeValue{}

	// Add sender ID if provided
	if message.From != "" {
		messageAttributes["AWS.SNS.SMS.SenderID"] = types.MessageAttributeValue{
			DataType:    aws.String("String"),
			StringValue: aws.String(message.From),
		}
	}

	// Set SMS type (Promotional or Transactional)
	messageAttributes["AWS.SNS.SMS.SMSType"] = types.MessageAttributeValue{
		DataType:    aws.String("String"),
		StringValue: aws.String("Transactional"), // Higher priority
	}

	// Prepare phone number in E.164 format
	phoneNumber := message.To
	if !strings.HasPrefix(phoneNumber, "+") {
		phoneNumber = "+" + phoneNumber
	}

	// Create publish input
	input := &sns.PublishInput{
		Message:           aws.String(message.Body),
		PhoneNumber:       aws.String(phoneNumber),
		MessageAttributes: messageAttributes,
	}

	// Send SMS
	result, err := snsClient.Publish(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to send AWS SNS SMS: %w", err)
	}

	c.logger.Info("SMS sent successfully via AWS SNS",
		logger.String("to", message.To),
		logger.String("from", message.From),
		logger.String("message_id", *result.MessageId))

	return nil
}

// GetName returns the channel name
func (c *SMSChannel) GetName() string {
	return "sms"
}

// ShouldQueue returns whether notifications should be queued
func (c *SMSChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *SMSChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive SMS notifications
func (c *SMSChannel) ValidateRecipient(recipient Recipient) error {
	phoneNumber := recipient.GetRouteFor("sms")
	if phoneNumber == "" {
		return fmt.Errorf("recipient %s has no phone number", recipient.GetID())
	}

	// Basic phone number validation
	if !c.isValidPhoneNumber(phoneNumber) {
		return fmt.Errorf("invalid phone number: %s", phoneNumber)
	}

	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *SMSChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}

// isValidPhoneNumber performs basic phone number validation
func (c *SMSChannel) isValidPhoneNumber(phoneNumber string) bool {
	// Remove common formatting characters
	cleaned := strings.ReplaceAll(phoneNumber, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")
	cleaned = strings.ReplaceAll(cleaned, ".", "")

	// Check if it starts with + and has digits
	if strings.HasPrefix(cleaned, "+") {
		cleaned = cleaned[1:]
	}

	// Must be between 10 and 15 digits
	if len(cleaned) < 10 || len(cleaned) > 15 {
		return false
	}

	// Must contain only digits
	for _, char := range cleaned {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
