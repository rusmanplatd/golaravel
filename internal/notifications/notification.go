package notifications

import (
	"context"
	"fmt"
	"time"
)

// Notification represents a notification that can be sent
type Notification interface {
	Via() []string
	GetID() string
	GetData() map[string]interface{}
	ToMail() (*MailMessage, error)
	ToDatabase() (map[string]interface{}, error)
	ToSlack() (*SlackMessage, error)
	ToWebhook() (*WebhookMessage, error)
	ShouldQueue() bool
	GetDelay() time.Duration
}

// BaseNotification provides a base implementation for notifications
type BaseNotification struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Data     map[string]interface{} `json:"data"`
	Channels []string               `json:"channels"`
	Queue    bool                   `json:"queue"`
	Delay    time.Duration          `json:"delay"`
}

// Via returns the notification channels
func (n *BaseNotification) Via() []string {
	return n.Channels
}

// GetID returns the notification ID
func (n *BaseNotification) GetID() string {
	return n.ID
}

// GetData returns the notification data
func (n *BaseNotification) GetData() map[string]interface{} {
	return n.Data
}

// ToMail converts to mail message (default implementation)
func (n *BaseNotification) ToMail() (*MailMessage, error) {
	return &MailMessage{
		Subject: "Notification",
		Body:    "You have a new notification",
		Data:    n.Data,
	}, nil
}

// ToDatabase converts to database data (default implementation)
func (n *BaseNotification) ToDatabase() (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":   n.ID,
		"type": n.Type,
		"data": n.Data,
	}, nil
}

// ToSlack converts to Slack message (default implementation)
func (n *BaseNotification) ToSlack() (*SlackMessage, error) {
	return &SlackMessage{
		Text: "You have a new notification",
		Data: n.Data,
	}, nil
}

// ToWebhook converts to webhook message (default implementation)
func (n *BaseNotification) ToWebhook() (*WebhookMessage, error) {
	return &WebhookMessage{
		URL:     "",
		Method:  "POST",
		Headers: map[string]string{"Content-Type": "application/json"},
		Body:    n.Data,
	}, nil
}

// ShouldQueue returns whether the notification should be queued
func (n *BaseNotification) ShouldQueue() bool {
	return n.Queue
}

// GetDelay returns the delay before sending
func (n *BaseNotification) GetDelay() time.Duration {
	return n.Delay
}

// Notifiable represents an entity that can receive notifications
type Notifiable interface {
	RouteNotificationFor(channel string) string
	GetNotificationChannels() []string
}

// User implements Notifiable (example)
type NotifiableUser struct {
	ID       string            `json:"id"`
	Email    string            `json:"email"`
	Phone    string            `json:"phone"`
	SlackID  string            `json:"slack_id"`
	Channels []string          `json:"channels"`
	Settings map[string]string `json:"settings"`
}

// RouteNotificationFor returns the route for a specific channel
func (u *NotifiableUser) RouteNotificationFor(channel string) string {
	switch channel {
	case "mail":
		return u.Email
	case "sms":
		return u.Phone
	case "slack":
		return u.SlackID
	default:
		return ""
	}
}

// GetNotificationChannels returns available notification channels
func (u *NotifiableUser) GetNotificationChannels() []string {
	return u.Channels
}

// MailMessage represents an email notification
type MailMessage struct {
	To          []string               `json:"to"`
	CC          []string               `json:"cc"`
	BCC         []string               `json:"bcc"`
	Subject     string                 `json:"subject"`
	Body        string                 `json:"body"`
	Template    string                 `json:"template"`
	Data        map[string]interface{} `json:"data"`
	Attachments []Attachment           `json:"attachments"`
	Priority    string                 `json:"priority"`
}

// Attachment represents an email attachment
type Attachment struct {
	Name        string `json:"name"`
	Content     []byte `json:"content"`
	ContentType string `json:"content_type"`
	Path        string `json:"path"`
}

// SlackMessage represents a Slack notification
type SlackMessage struct {
	Channel     string                 `json:"channel"`
	Text        string                 `json:"text"`
	Username    string                 `json:"username"`
	IconEmoji   string                 `json:"icon_emoji"`
	IconURL     string                 `json:"icon_url"`
	Attachments []SlackAttachment      `json:"attachments"`
	Data        map[string]interface{} `json:"data"`
}

// SlackAttachment represents a Slack attachment
type SlackAttachment struct {
	Color      string                 `json:"color"`
	Title      string                 `json:"title"`
	TitleLink  string                 `json:"title_link"`
	Text       string                 `json:"text"`
	Fields     []SlackField           `json:"fields"`
	Footer     string                 `json:"footer"`
	FooterIcon string                 `json:"footer_icon"`
	Timestamp  int64                  `json:"ts"`
	Data       map[string]interface{} `json:"data"`
}

// SlackField represents a Slack field
type SlackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// WebhookMessage represents a webhook notification
type WebhookMessage struct {
	URL     string                 `json:"url"`
	Method  string                 `json:"method"`
	Headers map[string]string      `json:"headers"`
	Body    map[string]interface{} `json:"body"`
}

// SMSMessage represents an SMS notification
type SMSMessage struct {
	To      string `json:"to"`
	Message string `json:"message"`
	From    string `json:"from"`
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
}

// Channel represents a notification channel
type Channel interface {
	Send(ctx context.Context, notifiable Notifiable, notification Notification) error
	GetName() string
	ShouldQueue() bool
}

// MailChannel sends email notifications
type MailChannel struct {
	mailer Mailer
}

// Mailer interface for sending emails
type Mailer interface {
	Send(ctx context.Context, message *MailMessage) error
}

// NewMailChannel creates a new mail channel
func NewMailChannel(mailer Mailer) Channel {
	return &MailChannel{mailer: mailer}
}

// Send sends an email notification
func (c *MailChannel) Send(ctx context.Context, notifiable Notifiable, notification Notification) error {
	message, err := notification.ToMail()
	if err != nil {
		return fmt.Errorf("failed to convert notification to mail: %w", err)
	}

	// Set recipient
	if len(message.To) == 0 {
		email := notifiable.RouteNotificationFor("mail")
		if email == "" {
			return fmt.Errorf("no email address found for notifiable")
		}
		message.To = []string{email}
	}

	return c.mailer.Send(ctx, message)
}

// GetName returns the channel name
func (c *MailChannel) GetName() string {
	return "mail"
}

// ShouldQueue returns whether the channel should be queued
func (c *MailChannel) ShouldQueue() bool {
	return true
}

// DatabaseChannel stores notifications in database
type DatabaseChannel struct {
	storage NotificationStorage
}

// NotificationStorage interface for storing notifications
type NotificationStorage interface {
	Store(ctx context.Context, notifiable Notifiable, notification Notification, data map[string]interface{}) error
}

// NewDatabaseChannel creates a new database channel
func NewDatabaseChannel(storage NotificationStorage) Channel {
	return &DatabaseChannel{storage: storage}
}

// Send stores the notification in database
func (c *DatabaseChannel) Send(ctx context.Context, notifiable Notifiable, notification Notification) error {
	data, err := notification.ToDatabase()
	if err != nil {
		return fmt.Errorf("failed to convert notification to database format: %w", err)
	}

	return c.storage.Store(ctx, notifiable, notification, data)
}

// GetName returns the channel name
func (c *DatabaseChannel) GetName() string {
	return "database"
}

// ShouldQueue returns whether the channel should be queued
func (c *DatabaseChannel) ShouldQueue() bool {
	return false
}

// SlackChannel sends Slack notifications
type SlackChannel struct {
	client SlackClient
}

// SlackClient interface for sending Slack messages
type SlackClient interface {
	Send(ctx context.Context, message *SlackMessage) error
}

// NewSlackChannel creates a new Slack channel
func NewSlackChannel(client SlackClient) Channel {
	return &SlackChannel{client: client}
}

// Send sends a Slack notification
func (c *SlackChannel) Send(ctx context.Context, notifiable Notifiable, notification Notification) error {
	message, err := notification.ToSlack()
	if err != nil {
		return fmt.Errorf("failed to convert notification to Slack message: %w", err)
	}

	// Set channel if not set
	if message.Channel == "" {
		channel := notifiable.RouteNotificationFor("slack")
		if channel == "" {
			return fmt.Errorf("no Slack channel found for notifiable")
		}
		message.Channel = channel
	}

	return c.client.Send(ctx, message)
}

// GetName returns the channel name
func (c *SlackChannel) GetName() string {
	return "slack"
}

// ShouldQueue returns whether the channel should be queued
func (c *SlackChannel) ShouldQueue() bool {
	return true
}

// NotificationManager manages notification sending
type NotificationManager struct {
	channels map[string]Channel
	queue    Queue
}

// Queue interface for queuing notifications
type Queue interface {
	Push(ctx context.Context, job interface{}) error
}

// NewNotificationManager creates a new notification manager
func NewNotificationManager() *NotificationManager {
	return &NotificationManager{
		channels: make(map[string]Channel),
	}
}

// RegisterChannel registers a notification channel
func (m *NotificationManager) RegisterChannel(name string, channel Channel) {
	m.channels[name] = channel
}

// SetQueue sets the queue for async notifications
func (m *NotificationManager) SetQueue(queue Queue) {
	m.queue = queue
}

// Send sends a notification to a notifiable entity
func (m *NotificationManager) Send(ctx context.Context, notifiable Notifiable, notification Notification) error {
	channels := notification.Via()

	for _, channelName := range channels {
		channel, exists := m.channels[channelName]
		if !exists {
			return fmt.Errorf("notification channel %s not found", channelName)
		}

		if notification.ShouldQueue() && channel.ShouldQueue() && m.queue != nil {
			// Queue the notification
			job := &NotificationJob{
				Channel:      channelName,
				Notifiable:   notifiable,
				Notification: notification,
			}

			if err := m.queue.Push(ctx, job); err != nil {
				return fmt.Errorf("failed to queue notification: %w", err)
			}
		} else {
			// Send immediately
			if err := channel.Send(ctx, notifiable, notification); err != nil {
				return fmt.Errorf("failed to send notification via %s: %w", channelName, err)
			}
		}
	}

	return nil
}

// SendNow sends a notification immediately (bypass queue)
func (m *NotificationManager) SendNow(ctx context.Context, notifiable Notifiable, notification Notification) error {
	channels := notification.Via()

	for _, channelName := range channels {
		channel, exists := m.channels[channelName]
		if !exists {
			return fmt.Errorf("notification channel %s not found", channelName)
		}

		if err := channel.Send(ctx, notifiable, notification); err != nil {
			return fmt.Errorf("failed to send notification via %s: %w", channelName, err)
		}
	}

	return nil
}

// Broadcast sends a notification to multiple notifiable entities
func (m *NotificationManager) Broadcast(ctx context.Context, notifiables []Notifiable, notification Notification) error {
	for _, notifiable := range notifiables {
		if err := m.Send(ctx, notifiable, notification); err != nil {
			return err
		}
	}
	return nil
}

// NotificationJob represents a queued notification job
type NotificationJob struct {
	Channel      string       `json:"channel"`
	Notifiable   Notifiable   `json:"notifiable"`
	Notification Notification `json:"notification"`
}

// Handle processes the notification job
func (j *NotificationJob) Handle(ctx context.Context) error {
	// This would be implemented by the queue system
	return nil
}

// NotificationBuilder helps build notifications
type NotificationBuilder struct {
	notification *BaseNotification
}

// NewNotificationBuilder creates a new notification builder
func NewNotificationBuilder(notificationType string) *NotificationBuilder {
	return &NotificationBuilder{
		notification: &BaseNotification{
			ID:       generateNotificationID(),
			Type:     notificationType,
			Data:     make(map[string]interface{}),
			Channels: []string{},
			Queue:    false,
			Delay:    0,
		},
	}
}

// Via sets the notification channels
func (b *NotificationBuilder) Via(channels ...string) *NotificationBuilder {
	b.notification.Channels = channels
	return b
}

// WithData sets notification data
func (b *NotificationBuilder) WithData(key string, value interface{}) *NotificationBuilder {
	b.notification.Data[key] = value
	return b
}

// WithAllData sets all notification data
func (b *NotificationBuilder) WithAllData(data map[string]interface{}) *NotificationBuilder {
	b.notification.Data = data
	return b
}

// Queue sets the notification to be queued
func (b *NotificationBuilder) Queue() *NotificationBuilder {
	b.notification.Queue = true
	return b
}

// Delay sets a delay before sending
func (b *NotificationBuilder) Delay(delay time.Duration) *NotificationBuilder {
	b.notification.Delay = delay
	return b
}

// Build returns the built notification
func (b *NotificationBuilder) Build() Notification {
	return b.notification
}

// Common notification types

// WelcomeNotification sends a welcome message
type WelcomeNotification struct {
	BaseNotification
	UserName string
	LoginURL string
}

// NewWelcomeNotification creates a welcome notification
func NewWelcomeNotification(userName, loginURL string) Notification {
	return &WelcomeNotification{
		BaseNotification: BaseNotification{
			ID:       generateNotificationID(),
			Type:     "welcome",
			Channels: []string{"mail", "database"},
			Data: map[string]interface{}{
				"user_name": userName,
				"login_url": loginURL,
			},
		},
		UserName: userName,
		LoginURL: loginURL,
	}
}

// ToMail converts to welcome email
func (n *WelcomeNotification) ToMail() (*MailMessage, error) {
	return &MailMessage{
		Subject:  fmt.Sprintf("Welcome %s!", n.UserName),
		Template: "welcome",
		Data: map[string]interface{}{
			"user_name": n.UserName,
			"login_url": n.LoginURL,
		},
	}, nil
}

// PasswordResetNotification sends password reset instructions
type PasswordResetNotification struct {
	BaseNotification
	ResetURL  string
	ExpiresAt time.Time
}

// NewPasswordResetNotification creates a password reset notification
func NewPasswordResetNotification(resetURL string, expiresAt time.Time) Notification {
	return &PasswordResetNotification{
		BaseNotification: BaseNotification{
			ID:       generateNotificationID(),
			Type:     "password_reset",
			Channels: []string{"mail"},
			Data: map[string]interface{}{
				"reset_url":  resetURL,
				"expires_at": expiresAt,
			},
		},
		ResetURL:  resetURL,
		ExpiresAt: expiresAt,
	}
}

// ToMail converts to password reset email
func (n *PasswordResetNotification) ToMail() (*MailMessage, error) {
	return &MailMessage{
		Subject:  "Password Reset Request",
		Template: "password_reset",
		Data: map[string]interface{}{
			"reset_url":  n.ResetURL,
			"expires_at": n.ExpiresAt,
		},
		Priority: "high",
	}, nil
}

// SystemAlertNotification sends system alerts
type SystemAlertNotification struct {
	BaseNotification
	Level   string
	Message string
	Details map[string]interface{}
}

// NewSystemAlertNotification creates a system alert notification
func NewSystemAlertNotification(level, message string, details map[string]interface{}) Notification {
	return &SystemAlertNotification{
		BaseNotification: BaseNotification{
			ID:       generateNotificationID(),
			Type:     "system_alert",
			Channels: []string{"slack", "mail"},
			Data: map[string]interface{}{
				"level":   level,
				"message": message,
				"details": details,
			},
		},
		Level:   level,
		Message: message,
		Details: details,
	}
}

// ToSlack converts to Slack alert
func (n *SystemAlertNotification) ToSlack() (*SlackMessage, error) {
	color := "good"
	if n.Level == "error" || n.Level == "critical" {
		color = "danger"
	} else if n.Level == "warning" {
		color = "warning"
	}

	return &SlackMessage{
		Text: fmt.Sprintf("System Alert: %s", n.Message),
		Attachments: []SlackAttachment{
			{
				Color: color,
				Title: fmt.Sprintf("%s Alert", n.Level),
				Text:  n.Message,
				Fields: []SlackField{
					{
						Title: "Level",
						Value: n.Level,
						Short: true,
					},
					{
						Title: "Time",
						Value: time.Now().Format(time.RFC3339),
						Short: true,
					},
				},
				Footer:    "GoLaravel System",
				Timestamp: time.Now().Unix(),
			},
		},
	}, nil
}

// Helper functions

// generateNotificationID generates a unique notification ID
func generateNotificationID() string {
	// In a real implementation, use ULID or UUID
	return fmt.Sprintf("notif_%d", time.Now().UnixNano())
}

// Config represents notification configuration
type Config struct {
	DefaultChannels []string    `mapstructure:"default_channels"`
	Mail            MailConfig  `mapstructure:"mail"`
	Slack           SlackConfig `mapstructure:"slack"`
	Database        DBConfig    `mapstructure:"database"`
	Queue           QueueConfig `mapstructure:"queue"`
}

// MailConfig represents mail configuration
type MailConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	FromName string `mapstructure:"from_name"`
}

// SlackConfig represents Slack configuration
type SlackConfig struct {
	Token   string `mapstructure:"token"`
	Channel string `mapstructure:"channel"`
}

// DBConfig represents database configuration
type DBConfig struct {
	Table string `mapstructure:"table"`
}

// QueueConfig represents queue configuration
type QueueConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Connection string `mapstructure:"connection"`
	Queue      string `mapstructure:"queue"`
}

// NotificationData represents stored notification data
type NotificationData struct {
	ID           string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	Type         string                 `json:"type" gorm:"not null"`
	NotifiableID string                 `json:"notifiable_id" gorm:"type:char(26);index"`
	Data         map[string]interface{} `json:"data" gorm:"type:jsonb"`
	ReadAt       *time.Time             `json:"read_at,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// TableName returns the table name
func (NotificationData) TableName() string {
	return "notifications"
}

// MarkAsRead marks the notification as read
func (n *NotificationData) MarkAsRead() {
	now := time.Now()
	n.ReadAt = &now
}

// IsRead checks if the notification is read
func (n *NotificationData) IsRead() bool {
	return n.ReadAt != nil
}
