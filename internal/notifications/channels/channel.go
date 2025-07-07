package channels

import (
	"context"
	"time"
)

// Channel represents a notification delivery channel
type Channel interface {
	// Send sends a notification through this channel
	Send(ctx context.Context, notification Notification, recipient Recipient) error

	// GetName returns the channel name
	GetName() string

	// ShouldQueue returns whether notifications should be queued for this channel
	ShouldQueue() bool

	// GetRetryPolicy returns the retry policy for this channel
	GetRetryPolicy() RetryPolicy

	// ValidateRecipient validates if the recipient can receive notifications through this channel
	ValidateRecipient(recipient Recipient) error
}

// Notification represents a notification to be sent
type Notification interface {
	GetID() string
	GetType() string
	GetData() map[string]interface{}
	GetTitle() string
	GetMessage() string
	GetPriority() int
	ShouldQueue() bool
	GetDelay() time.Duration

	// Channel-specific conversion methods
	ToMail() (*MailMessage, error)
	ToSlack() (*SlackMessage, error)
	ToWebhook() (*WebhookMessage, error)
	ToPush() (*PushMessage, error)
	ToSMS() (*SMSMessage, error)
	ToDatabase() (map[string]interface{}, error)
}

// Recipient represents a notification recipient
type Recipient interface {
	GetID() string
	GetRouteFor(channel string) string
	GetPreferences() map[string]interface{}
	IsChannelEnabled(channel string) bool
	IsInQuietHours() bool
}

// RetryPolicy defines retry behavior for failed notifications
type RetryPolicy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Backoff     BackoffStrategy
}

// BackoffStrategy defines how delays are calculated between retries
type BackoffStrategy string

const (
	BackoffFixed       BackoffStrategy = "fixed"
	BackoffLinear      BackoffStrategy = "linear"
	BackoffExponential BackoffStrategy = "exponential"
)

// DefaultRetryPolicy returns a sensible default retry policy
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 3,
		BaseDelay:   time.Minute,
		MaxDelay:    time.Hour,
		Backoff:     BackoffExponential,
	}
}

// CalculateDelay calculates the delay for a retry attempt
func (rp RetryPolicy) CalculateDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	var delay time.Duration

	switch rp.Backoff {
	case BackoffFixed:
		delay = rp.BaseDelay
	case BackoffLinear:
		delay = time.Duration(attempt) * rp.BaseDelay
	case BackoffExponential:
		delay = time.Duration(attempt*attempt) * rp.BaseDelay
	default:
		delay = rp.BaseDelay
	}

	if delay > rp.MaxDelay {
		delay = rp.MaxDelay
	}

	return delay
}

// ChannelManager manages notification channels
type ChannelManager struct {
	channels map[string]Channel
}

// NewChannelManager creates a new channel manager
func NewChannelManager() *ChannelManager {
	return &ChannelManager{
		channels: make(map[string]Channel),
	}
}

// Register registers a channel
func (cm *ChannelManager) Register(channel Channel) {
	cm.channels[channel.GetName()] = channel
}

// Get retrieves a channel by name
func (cm *ChannelManager) Get(name string) (Channel, bool) {
	channel, exists := cm.channels[name]
	return channel, exists
}

// GetAll returns all registered channels
func (cm *ChannelManager) GetAll() map[string]Channel {
	return cm.channels
}

// GetNames returns all channel names
func (cm *ChannelManager) GetNames() []string {
	names := make([]string, 0, len(cm.channels))
	for name := range cm.channels {
		names = append(names, name)
	}
	return names
}

// Message types for different channels

// MailMessage represents an email notification
type MailMessage struct {
	To          []string               `json:"to"`
	CC          []string               `json:"cc"`
	BCC         []string               `json:"bcc"`
	Subject     string                 `json:"subject"`
	Body        string                 `json:"body"`
	HTMLBody    string                 `json:"html_body"`
	Template    string                 `json:"template"`
	Data        map[string]interface{} `json:"data"`
	Attachments []Attachment           `json:"attachments"`
	Priority    string                 `json:"priority"`
	Headers     map[string]string      `json:"headers"`
}

// Attachment represents an email attachment
type Attachment struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"`
	Path        string `json:"path"`
}

// SlackMessage represents a Slack notification
type SlackMessage struct {
	Channel     string            `json:"channel"`
	Text        string            `json:"text"`
	Username    string            `json:"username"`
	IconEmoji   string            `json:"icon_emoji"`
	IconURL     string            `json:"icon_url"`
	Attachments []SlackAttachment `json:"attachments"`
	Blocks      []SlackBlock      `json:"blocks"`
	ThreadTS    string            `json:"thread_ts"`
}

// SlackAttachment represents a Slack message attachment
type SlackAttachment struct {
	Color      string       `json:"color"`
	Title      string       `json:"title"`
	TitleLink  string       `json:"title_link"`
	Text       string       `json:"text"`
	Fields     []SlackField `json:"fields"`
	Footer     string       `json:"footer"`
	FooterIcon string       `json:"footer_icon"`
	Timestamp  int64        `json:"ts"`
}

// SlackField represents a field in a Slack attachment
type SlackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// SlackBlock represents a Slack block element
type SlackBlock struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

// WebhookMessage represents a webhook notification
type WebhookMessage struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    interface{}       `json:"body"`
	Timeout time.Duration     `json:"timeout"`
}

// PushMessage represents a push notification
type PushMessage struct {
	Title    string                 `json:"title"`
	Body     string                 `json:"body"`
	Icon     string                 `json:"icon"`
	Badge    int                    `json:"badge"`
	Sound    string                 `json:"sound"`
	Data     map[string]interface{} `json:"data"`
	DeviceID string                 `json:"device_id"`
	Topic    string                 `json:"topic"`
	Priority string                 `json:"priority"`
	TTL      int                    `json:"ttl"`
}

// DeliveryResult represents the result of a notification delivery
type DeliveryResult struct {
	Success   bool                   `json:"success"`
	MessageID string                 `json:"message_id"`
	Error     error                  `json:"error"`
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
}

// ChannelConfig represents configuration for a channel
type ChannelConfig struct {
	Name     string                 `json:"name"`
	Enabled  bool                   `json:"enabled"`
	Settings map[string]interface{} `json:"settings"`
}

// SMSMessage represents an SMS notification
type SMSMessage struct {
	To       string `json:"to"`
	From     string `json:"from"`
	Body     string `json:"body"`
	MediaURL string `json:"media_url,omitempty"` // For MMS
}
