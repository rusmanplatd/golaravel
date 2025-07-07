package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// OnDemandNotification represents a notification that doesn't require database storage
type OnDemandNotification struct {
	*BaseNotification
	skipDatabase bool
}

// NewOnDemandNotification creates a new on-demand notification
func NewOnDemandNotification(id, notType, title, message string, data map[string]interface{}) *OnDemandNotification {
	return &OnDemandNotification{
		BaseNotification: NewBaseNotification(
			id,
			notType,
			title,
			message,
			data,
			[]string{}, // No default channels
			0,          // Default priority
			false,      // Don't queue by default
			0,          // No delay
		),
		skipDatabase: true,
	}
}

// ShouldSkipDatabase returns whether this notification should skip database storage
func (n *OnDemandNotification) ShouldSkipDatabase() bool {
	return n.skipDatabase
}

// AnonymousNotifiable represents a recipient that doesn't exist in the database
type AnonymousNotifiable struct {
	routes          map[string]string
	preferences     map[string]interface{}
	enabledChannels map[string]bool
	quietHoursStart *time.Time
	quietHoursEnd   *time.Time
}

// NewAnonymousNotifiable creates a new anonymous notifiable
func NewAnonymousNotifiable() *AnonymousNotifiable {
	return &AnonymousNotifiable{
		routes:          make(map[string]string),
		preferences:     make(map[string]interface{}),
		enabledChannels: make(map[string]bool),
	}
}

// Route sets the route for a specific channel
func (a *AnonymousNotifiable) Route(channel, route string) *AnonymousNotifiable {
	a.routes[channel] = route
	return a
}

// Via enables specific channels
func (a *AnonymousNotifiable) Via(channels ...string) *AnonymousNotifiable {
	for _, channel := range channels {
		a.enabledChannels[channel] = true
	}
	return a
}

// SetQuietHours sets quiet hours for the notifiable
func (a *AnonymousNotifiable) SetQuietHours(start, end time.Time) *AnonymousNotifiable {
	a.quietHoursStart = &start
	a.quietHoursEnd = &end
	return a
}

// SetPreference sets a preference value
func (a *AnonymousNotifiable) SetPreference(key string, value interface{}) *AnonymousNotifiable {
	a.preferences[key] = value
	return a
}

// GetID returns a generated ID for the anonymous notifiable
func (a *AnonymousNotifiable) GetID() string {
	return fmt.Sprintf("anonymous_%d", time.Now().UnixNano())
}

// GetRouteFor returns the route for a specific channel
func (a *AnonymousNotifiable) GetRouteFor(channel string) string {
	return a.routes[channel]
}

// GetPreferences returns all preferences
func (a *AnonymousNotifiable) GetPreferences() map[string]interface{} {
	return a.preferences
}

// IsChannelEnabled checks if a channel is enabled
func (a *AnonymousNotifiable) IsChannelEnabled(channel string) bool {
	enabled, exists := a.enabledChannels[channel]
	return exists && enabled
}

// IsInQuietHours checks if the current time is within quiet hours
func (a *AnonymousNotifiable) IsInQuietHours() bool {
	if a.quietHoursStart == nil || a.quietHoursEnd == nil {
		return false
	}

	now := time.Now()
	start := *a.quietHoursStart
	end := *a.quietHoursEnd

	// Handle cases where quiet hours span midnight
	if start.After(end) {
		return now.After(start) || now.Before(end)
	}

	return now.After(start) && now.Before(end)
}

// OnDemandNotificationManager handles on-demand notifications
type OnDemandNotificationManager struct {
	manager *NotificationManager
}

// NewOnDemandNotificationManager creates a new on-demand notification manager
func NewOnDemandNotificationManager(manager *NotificationManager) *OnDemandNotificationManager {
	return &OnDemandNotificationManager{
		manager: manager,
	}
}

// SendToEmail sends an on-demand notification to an email address
func (m *OnDemandNotificationManager) SendToEmail(ctx context.Context, email, title, message string, data map[string]interface{}) error {
	notification := NewOnDemandNotification(
		generateNotificationID(),
		"email",
		title,
		message,
		data,
	)

	recipient := NewAnonymousNotifiable().
		Route("mail", email).
		Via("mail")

	return m.manager.Send(ctx, notification, recipient)
}

// SendToSMS sends an on-demand notification to a phone number
func (m *OnDemandNotificationManager) SendToSMS(ctx context.Context, phoneNumber, message string, data map[string]interface{}) error {
	notification := NewOnDemandNotification(
		generateNotificationID(),
		"sms",
		"SMS Notification",
		message,
		data,
	)

	recipient := NewAnonymousNotifiable().
		Route("sms", phoneNumber).
		Via("sms")

	return m.manager.Send(ctx, notification, recipient)
}

// SendToSlack sends an on-demand notification to a Slack channel
func (m *OnDemandNotificationManager) SendToSlack(ctx context.Context, slackChannel, title, message string, data map[string]interface{}) error {
	notification := NewOnDemandNotification(
		generateNotificationID(),
		"slack",
		title,
		message,
		data,
	)

	recipient := NewAnonymousNotifiable().
		Route("slack", slackChannel).
		Via("slack")

	return m.manager.Send(ctx, notification, recipient)
}

// SendToWebhook sends an on-demand notification to a webhook URL
func (m *OnDemandNotificationManager) SendToWebhook(ctx context.Context, webhookURL, title, message string, data map[string]interface{}) error {
	notification := NewOnDemandNotification(
		generateNotificationID(),
		"webhook",
		title,
		message,
		data,
	)

	recipient := NewAnonymousNotifiable().
		Route("webhook", webhookURL).
		Via("webhook")

	return m.manager.Send(ctx, notification, recipient)
}

// SendToPush sends an on-demand notification to a device
func (m *OnDemandNotificationManager) SendToPush(ctx context.Context, deviceID, title, message string, data map[string]interface{}) error {
	notification := NewOnDemandNotification(
		generateNotificationID(),
		"push",
		title,
		message,
		data,
	)

	recipient := NewAnonymousNotifiable().
		Route("push", deviceID).
		Via("push")

	return m.manager.Send(ctx, notification, recipient)
}

// SendViaChannels sends an on-demand notification via specific channels
func (m *OnDemandNotificationManager) SendViaChannels(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	return m.manager.SendVia(ctx, notification, recipient, channelNames)
}

// Notify sends a custom on-demand notification
func (m *OnDemandNotificationManager) Notify(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	return m.manager.Send(ctx, notification, recipient)
}

// NotificationBuilder for on-demand notifications
type OnDemandNotificationBuilder struct {
	notification *OnDemandNotification
	recipient    *AnonymousNotifiable
}

// NewOnDemandBuilder creates a new on-demand notification builder
func (m *OnDemandNotificationManager) NewBuilder() *OnDemandNotificationBuilder {
	return &OnDemandNotificationBuilder{
		notification: NewOnDemandNotification("", "", "", "", make(map[string]interface{})),
		recipient:    NewAnonymousNotifiable(),
	}
}

// WithType sets the notification type
func (b *OnDemandNotificationBuilder) WithType(notType string) *OnDemandNotificationBuilder {
	b.notification.notType = notType
	return b
}

// WithTitle sets the notification title
func (b *OnDemandNotificationBuilder) WithTitle(title string) *OnDemandNotificationBuilder {
	b.notification.title = title
	return b
}

// WithMessage sets the notification message
func (b *OnDemandNotificationBuilder) WithMessage(message string) *OnDemandNotificationBuilder {
	b.notification.message = message
	return b
}

// WithData adds data to the notification
func (b *OnDemandNotificationBuilder) WithData(key string, value interface{}) *OnDemandNotificationBuilder {
	b.notification.data[key] = value
	return b
}

// WithAllData sets all notification data
func (b *OnDemandNotificationBuilder) WithAllData(data map[string]interface{}) *OnDemandNotificationBuilder {
	b.notification.data = data
	return b
}

// ToEmail sets the email route
func (b *OnDemandNotificationBuilder) ToEmail(email string) *OnDemandNotificationBuilder {
	b.recipient.Route("mail", email).Via("mail")
	return b
}

// ToSMS sets the SMS route
func (b *OnDemandNotificationBuilder) ToSMS(phoneNumber string) *OnDemandNotificationBuilder {
	b.recipient.Route("sms", phoneNumber).Via("sms")
	return b
}

// ToSlack sets the Slack route
func (b *OnDemandNotificationBuilder) ToSlack(slackChannel string) *OnDemandNotificationBuilder {
	b.recipient.Route("slack", slackChannel).Via("slack")
	return b
}

// ToWebhook sets the webhook route
func (b *OnDemandNotificationBuilder) ToWebhook(webhookURL string) *OnDemandNotificationBuilder {
	b.recipient.Route("webhook", webhookURL).Via("webhook")
	return b
}

// ToPush sets the push route
func (b *OnDemandNotificationBuilder) ToPush(deviceID string) *OnDemandNotificationBuilder {
	b.recipient.Route("push", deviceID).Via("push")
	return b
}

// ViaChannels enables specific channels
func (b *OnDemandNotificationBuilder) ViaChannels(channels ...string) *OnDemandNotificationBuilder {
	b.recipient.Via(channels...)
	return b
}

// Send sends the on-demand notification
func (b *OnDemandNotificationBuilder) Send(ctx context.Context, manager *OnDemandNotificationManager) error {
	// Generate ID if not set
	if b.notification.id == "" {
		b.notification.id = generateNotificationID()
	}

	return manager.Notify(ctx, b.notification, b.recipient)
}
