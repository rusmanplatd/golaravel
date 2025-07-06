package facades

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/notifications"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// NotificationFacade provides a simple interface to the notification system
type NotificationFacade struct {
	manager *notifications.NotificationManager
	factory *notifications.NotificationJobFactory
	mu      sync.RWMutex
}

var (
	notificationInstance *NotificationFacade
	notificationOnce     sync.Once
)

// Notification returns the singleton notification facade instance
func Notification() *NotificationFacade {
	notificationOnce.Do(func() {
		notificationInstance = &NotificationFacade{}
	})
	return notificationInstance
}

// SetManager sets the notification manager
func (nf *NotificationFacade) SetManager(manager *notifications.NotificationManager) {
	nf.mu.Lock()
	defer nf.mu.Unlock()
	nf.manager = manager
}

// SetFactory sets the notification job factory
func (nf *NotificationFacade) SetFactory(factory *notifications.NotificationJobFactory) {
	nf.mu.Lock()
	defer nf.mu.Unlock()
	nf.factory = factory
}

// Send sends a notification to a recipient
func (nf *NotificationFacade) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.Send(ctx, notification, recipient)
}

// SendVia sends a notification via specific channels
func (nf *NotificationFacade) SendVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.SendVia(ctx, notification, recipient, channelNames)
}

// SendNow sends a notification immediately, bypassing queue
func (nf *NotificationFacade) SendNow(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.SendNow(ctx, notification, recipient)
}

// SendNowVia sends a notification immediately via specific channels
func (nf *NotificationFacade) SendNowVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.SendNowVia(ctx, notification, recipient, channelNames)
}

// Broadcast sends a notification to multiple recipients
func (nf *NotificationFacade) Broadcast(ctx context.Context, notification channels.Notification, recipients []channels.Recipient) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.Broadcast(ctx, notification, recipients)
}

// SendFromTemplate sends a notification using a template
func (nf *NotificationFacade) SendFromTemplate(ctx context.Context, templateName string, recipient channels.Recipient, data map[string]interface{}) error {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.SendFromTemplate(ctx, templateName, recipient, data)
}

// GetChannels returns all registered channels
func (nf *NotificationFacade) GetChannels() map[string]channels.Channel {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.GetChannels()
}

// GetChannelNames returns all registered channel names
func (nf *NotificationFacade) GetChannelNames() []string {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	return manager.GetChannelNames()
}

// RegisterChannel registers a notification channel
func (nf *NotificationFacade) RegisterChannel(channel channels.Channel) {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	manager.RegisterChannel(channel)
}

// AddMiddleware adds a middleware to the notification pipeline
func (nf *NotificationFacade) AddMiddleware(middleware notifications.Middleware) {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	manager.AddMiddleware(middleware)
}

// AddInterceptor adds an interceptor to the notification pipeline
func (nf *NotificationFacade) AddInterceptor(interceptor notifications.Interceptor) {
	nf.mu.RLock()
	manager := nf.manager
	nf.mu.RUnlock()

	if manager == nil {
		panic("notification manager not initialized")
	}

	manager.AddInterceptor(interceptor)
}

// NotificationBuilder provides a fluent interface for building notifications
type NotificationBuilder struct {
	id       string
	notType  string
	title    string
	message  string
	data     map[string]interface{}
	channels []string
	priority int
	queue    bool
	delay    int // seconds
}

// NewNotification creates a new notification builder
func (nf *NotificationFacade) NewNotification(notificationType string) *NotificationBuilder {
	return &NotificationBuilder{
		id:      generateNotificationID(),
		notType: notificationType,
		data:    make(map[string]interface{}),
		queue:   false,
		delay:   0,
	}
}

// WithTitle sets the notification title
func (nb *NotificationBuilder) WithTitle(title string) *NotificationBuilder {
	nb.title = title
	return nb
}

// WithMessage sets the notification message
func (nb *NotificationBuilder) WithMessage(message string) *NotificationBuilder {
	nb.message = message
	return nb
}

// WithData adds data to the notification
func (nb *NotificationBuilder) WithData(key string, value interface{}) *NotificationBuilder {
	nb.data[key] = value
	return nb
}

// WithAllData sets all notification data
func (nb *NotificationBuilder) WithAllData(data map[string]interface{}) *NotificationBuilder {
	nb.data = data
	return nb
}

// Via sets the notification channels
func (nb *NotificationBuilder) Via(channels ...string) *NotificationBuilder {
	nb.channels = channels
	return nb
}

// WithPriority sets the notification priority
func (nb *NotificationBuilder) WithPriority(priority int) *NotificationBuilder {
	nb.priority = priority
	return nb
}

// Queue sets the notification to be queued
func (nb *NotificationBuilder) Queue() *NotificationBuilder {
	nb.queue = true
	return nb
}

// Delay sets a delay before sending (in seconds)
func (nb *NotificationBuilder) Delay(seconds int) *NotificationBuilder {
	nb.delay = seconds
	return nb
}

// Build creates the notification
func (nb *NotificationBuilder) Build() channels.Notification {
	return notifications.NewBaseNotification(
		nb.id,
		nb.notType,
		nb.title,
		nb.message,
		nb.data,
		nb.channels,
		nb.priority,
		nb.queue,
		time.Duration(nb.delay)*time.Second,
	)
}

// SendTo sends the notification to a recipient
func (nb *NotificationBuilder) SendTo(ctx context.Context, recipient channels.Recipient) error {
	notification := nb.Build()
	return Notification().Send(ctx, notification, recipient)
}

// SendToVia sends the notification to a recipient via specific channels
func (nb *NotificationBuilder) SendToVia(ctx context.Context, recipient channels.Recipient, channels []string) error {
	notification := nb.Build()
	return Notification().SendVia(ctx, notification, recipient, channels)
}

// SendToMany sends the notification to multiple recipients
func (nb *NotificationBuilder) SendToMany(ctx context.Context, recipients []channels.Recipient) error {
	notification := nb.Build()
	return Notification().Broadcast(ctx, notification, recipients)
}

// RecipientBuilder provides a fluent interface for building recipients
type RecipientBuilder struct {
	id              string
	routes          map[string]string
	preferences     map[string]interface{}
	enabledChannels []string
}

// NewRecipient creates a new recipient builder
func (nf *NotificationFacade) NewRecipient(id string) *RecipientBuilder {
	return &RecipientBuilder{
		id:              id,
		routes:          make(map[string]string),
		preferences:     make(map[string]interface{}),
		enabledChannels: []string{},
	}
}

// WithRoute sets a route for a specific channel
func (rb *RecipientBuilder) WithRoute(channel, route string) *RecipientBuilder {
	rb.routes[channel] = route
	return rb
}

// WithEmail sets the email route
func (rb *RecipientBuilder) WithEmail(email string) *RecipientBuilder {
	rb.routes["mail"] = email
	return rb
}

// WithSlack sets the Slack route
func (rb *RecipientBuilder) WithSlack(channel string) *RecipientBuilder {
	rb.routes["slack"] = channel
	return rb
}

// WithSMS sets the SMS route
func (rb *RecipientBuilder) WithSMS(phone string) *RecipientBuilder {
	rb.routes["sms"] = phone
	return rb
}

// WithPreference sets a preference
func (rb *RecipientBuilder) WithPreference(key string, value interface{}) *RecipientBuilder {
	rb.preferences[key] = value
	return rb
}

// EnableChannel enables a specific channel
func (rb *RecipientBuilder) EnableChannel(channel string) *RecipientBuilder {
	for _, enabled := range rb.enabledChannels {
		if enabled == channel {
			return rb // Already enabled
		}
	}
	rb.enabledChannels = append(rb.enabledChannels, channel)
	return rb
}

// EnableChannels enables multiple channels
func (rb *RecipientBuilder) EnableChannels(channels ...string) *RecipientBuilder {
	for _, channel := range channels {
		rb.EnableChannel(channel)
	}
	return rb
}

// Build creates the recipient
func (rb *RecipientBuilder) Build() channels.Recipient {
	return notifications.NewBaseRecipient(
		rb.id,
		rb.routes,
		rb.preferences,
		rb.enabledChannels,
	)
}

// Helper functions

// generateNotificationID generates a unique notification ID
func generateNotificationID() string {
	return fmt.Sprintf("notif_%d", time.Now().UnixNano())
}

// Quick helper functions for common notification types

// Info sends an info notification
func (nf *NotificationFacade) Info(ctx context.Context, title, message string, recipient channels.Recipient) error {
	notification := nf.NewNotification("info").
		WithTitle(title).
		WithMessage(message).
		Build()
	return nf.Send(ctx, notification, recipient)
}

// Success sends a success notification
func (nf *NotificationFacade) Success(ctx context.Context, title, message string, recipient channels.Recipient) error {
	notification := nf.NewNotification("success").
		WithTitle(title).
		WithMessage(message).
		Build()
	return nf.Send(ctx, notification, recipient)
}

// Warning sends a warning notification
func (nf *NotificationFacade) Warning(ctx context.Context, title, message string, recipient channels.Recipient) error {
	notification := nf.NewNotification("warning").
		WithTitle(title).
		WithMessage(message).
		Build()
	return nf.Send(ctx, notification, recipient)
}

// Error sends an error notification
func (nf *NotificationFacade) Error(ctx context.Context, title, message string, recipient channels.Recipient) error {
	notification := nf.NewNotification("error").
		WithTitle(title).
		WithMessage(message).
		Build()
	return nf.Send(ctx, notification, recipient)
}
