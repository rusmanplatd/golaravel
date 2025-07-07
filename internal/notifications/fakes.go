package notifications

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// FakeNotificationManager is a fake implementation for testing
type FakeNotificationManager struct {
	sentNotifications []SentNotification
	mu                sync.RWMutex
	shouldFail        bool
	failureError      error
	delay             time.Duration
}

// SentNotification represents a notification that was sent during testing
type SentNotification struct {
	Notification channels.Notification  `json:"notification"`
	Recipient    channels.Recipient     `json:"recipient"`
	Channels     []string               `json:"channels"`
	SentAt       time.Time              `json:"sent_at"`
	Context      map[string]interface{} `json:"context"`
}

// NewFakeNotificationManager creates a new fake notification manager
func NewFakeNotificationManager() *FakeNotificationManager {
	return &FakeNotificationManager{
		sentNotifications: make([]SentNotification, 0),
		shouldFail:        false,
	}
}

// Send records a notification as sent
func (f *FakeNotificationManager) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	return f.SendVia(ctx, notification, recipient, []string{"default"})
}

// SendVia records a notification as sent via specific channels
func (f *FakeNotificationManager) SendVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	if f.delay > 0 {
		time.Sleep(f.delay)
	}

	if f.shouldFail {
		return f.failureError
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	// Extract context values for testing
	contextData := make(map[string]interface{})
	if userID := ctx.Value("user_id"); userID != nil {
		contextData["user_id"] = userID
	}
	if locale := ctx.Value("notification_locale"); locale != nil {
		contextData["locale"] = locale
	}

	sentNotification := SentNotification{
		Notification: notification,
		Recipient:    recipient,
		Channels:     channelNames,
		SentAt:       time.Now(),
		Context:      contextData,
	}

	f.sentNotifications = append(f.sentNotifications, sentNotification)
	return nil
}

// SendNow records a notification as sent immediately
func (f *FakeNotificationManager) SendNow(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	return f.Send(ctx, notification, recipient)
}

// SendNowVia records a notification as sent immediately via specific channels
func (f *FakeNotificationManager) SendNowVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	return f.SendVia(ctx, notification, recipient, channelNames)
}

// Broadcast records notifications as sent to multiple recipients
func (f *FakeNotificationManager) Broadcast(ctx context.Context, notification channels.Notification, recipients []channels.Recipient) error {
	for _, recipient := range recipients {
		if err := f.Send(ctx, notification, recipient); err != nil {
			return err
		}
	}
	return nil
}

// SetShouldFail makes the fake manager fail on next operations
func (f *FakeNotificationManager) SetShouldFail(shouldFail bool, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.shouldFail = shouldFail
	f.failureError = err
}

// SetDelay adds a delay to notification sending (for testing timeouts)
func (f *FakeNotificationManager) SetDelay(delay time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delay = delay
}

// Reset clears all recorded notifications
func (f *FakeNotificationManager) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sentNotifications = make([]SentNotification, 0)
	f.shouldFail = false
	f.failureError = nil
	f.delay = 0
}

// GetSentNotifications returns all sent notifications
func (f *FakeNotificationManager) GetSentNotifications() []SentNotification {
	f.mu.RLock()
	defer f.mu.RUnlock()

	// Return a copy to prevent data races
	notifications := make([]SentNotification, len(f.sentNotifications))
	copy(notifications, f.sentNotifications)
	return notifications
}

// AssertSent checks if a notification was sent
func (f *FakeNotificationManager) AssertSent(notificationType string) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, sent := range f.sentNotifications {
		if sent.Notification.GetType() == notificationType {
			return nil
		}
	}

	return fmt.Errorf("notification of type '%s' was not sent", notificationType)
}

// AssertSentTo checks if a notification was sent to a specific recipient
func (f *FakeNotificationManager) AssertSentTo(recipientID, notificationType string) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, sent := range f.sentNotifications {
		if sent.Recipient.GetID() == recipientID && sent.Notification.GetType() == notificationType {
			return nil
		}
	}

	return fmt.Errorf("notification of type '%s' was not sent to recipient '%s'", notificationType, recipientID)
}

// AssertSentVia checks if a notification was sent via specific channels
func (f *FakeNotificationManager) AssertSentVia(notificationType string, channels []string) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, sent := range f.sentNotifications {
		if sent.Notification.GetType() == notificationType {
			if f.channelsMatch(sent.Channels, channels) {
				return nil
			}
		}
	}

	return fmt.Errorf("notification of type '%s' was not sent via channels %v", notificationType, channels)
}

// AssertSentTimes checks if a notification was sent a specific number of times
func (f *FakeNotificationManager) AssertSentTimes(notificationType string, expectedCount int) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	count := 0
	for _, sent := range f.sentNotifications {
		if sent.Notification.GetType() == notificationType {
			count++
		}
	}

	if count != expectedCount {
		return fmt.Errorf("notification of type '%s' was sent %d times, expected %d", notificationType, count, expectedCount)
	}

	return nil
}

// AssertNotSent checks if a notification was NOT sent
func (f *FakeNotificationManager) AssertNotSent(notificationType string) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, sent := range f.sentNotifications {
		if sent.Notification.GetType() == notificationType {
			return fmt.Errorf("notification of type '%s' was sent but should not have been", notificationType)
		}
	}

	return nil
}

// AssertNothingSent checks if no notifications were sent
func (f *FakeNotificationManager) AssertNothingSent() error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	if len(f.sentNotifications) > 0 {
		return fmt.Errorf("expected no notifications to be sent, but %d were sent", len(f.sentNotifications))
	}

	return nil
}

// GetSentNotificationsFor returns notifications sent to a specific recipient
func (f *FakeNotificationManager) GetSentNotificationsFor(recipientID string) []SentNotification {
	f.mu.RLock()
	defer f.mu.RUnlock()

	var notifications []SentNotification
	for _, sent := range f.sentNotifications {
		if sent.Recipient.GetID() == recipientID {
			notifications = append(notifications, sent)
		}
	}

	return notifications
}

// GetSentNotificationsOfType returns notifications of a specific type
func (f *FakeNotificationManager) GetSentNotificationsOfType(notificationType string) []SentNotification {
	f.mu.RLock()
	defer f.mu.RUnlock()

	var notifications []SentNotification
	for _, sent := range f.sentNotifications {
		if sent.Notification.GetType() == notificationType {
			notifications = append(notifications, sent)
		}
	}

	return notifications
}

// GetSentNotificationsVia returns notifications sent via specific channels
func (f *FakeNotificationManager) GetSentNotificationsVia(channels []string) []SentNotification {
	f.mu.RLock()
	defer f.mu.RUnlock()

	var notifications []SentNotification
	for _, sent := range f.sentNotifications {
		if f.channelsMatch(sent.Channels, channels) {
			notifications = append(notifications, sent)
		}
	}

	return notifications
}

// channelsMatch checks if two channel slices match
func (f *FakeNotificationManager) channelsMatch(channels1, channels2 []string) bool {
	if len(channels1) != len(channels2) {
		return false
	}

	for _, c1 := range channels1 {
		found := false
		for _, c2 := range channels2 {
			if c1 == c2 {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// FakeChannel is a fake implementation of a notification channel for testing
type FakeChannel struct {
	name             string
	sentMessages     []interface{}
	shouldFail       bool
	failureError     error
	shouldQueue      bool
	retryPolicy      channels.RetryPolicy
	validationErrors map[string]error
	mu               sync.RWMutex
}

// NewFakeChannel creates a new fake channel
func NewFakeChannel(name string) *FakeChannel {
	return &FakeChannel{
		name:             name,
		sentMessages:     make([]interface{}, 0),
		shouldFail:       false,
		shouldQueue:      false,
		retryPolicy:      channels.DefaultRetryPolicy(),
		validationErrors: make(map[string]error),
	}
}

// Send records a message as sent
func (fc *FakeChannel) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	if fc.shouldFail {
		return fc.failureError
	}

	fc.mu.Lock()
	defer fc.mu.Unlock()

	// Convert notification based on channel type
	var message interface{}
	var err error

	switch fc.name {
	case "mail":
		message, err = notification.ToMail()
	case "sms":
		message, err = notification.ToSMS()
	case "slack":
		message, err = notification.ToSlack()
	case "push":
		message, err = notification.ToPush()
	case "webhook":
		message, err = notification.ToWebhook()
	case "database":
		message, err = notification.ToDatabase()
	default:
		message = map[string]interface{}{
			"title":   notification.GetTitle(),
			"message": notification.GetMessage(),
			"data":    notification.GetData(),
		}
	}

	if err != nil {
		return err
	}

	fc.sentMessages = append(fc.sentMessages, message)
	return nil
}

// GetName returns the channel name
func (fc *FakeChannel) GetName() string {
	return fc.name
}

// ShouldQueue returns whether notifications should be queued
func (fc *FakeChannel) ShouldQueue() bool {
	return fc.shouldQueue
}

// GetRetryPolicy returns the retry policy
func (fc *FakeChannel) GetRetryPolicy() channels.RetryPolicy {
	return fc.retryPolicy
}

// ValidateRecipient validates if the recipient can receive notifications
func (fc *FakeChannel) ValidateRecipient(recipient channels.Recipient) error {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	if err, exists := fc.validationErrors[recipient.GetID()]; exists {
		return err
	}

	return nil
}

// SetShouldFail makes the channel fail on next operations
func (fc *FakeChannel) SetShouldFail(shouldFail bool, err error) {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.shouldFail = shouldFail
	fc.failureError = err
}

// SetShouldQueue sets whether the channel should queue notifications
func (fc *FakeChannel) SetShouldQueue(shouldQueue bool) {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.shouldQueue = shouldQueue
}

// SetValidationError sets a validation error for a specific recipient
func (fc *FakeChannel) SetValidationError(recipientID string, err error) {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.validationErrors[recipientID] = err
}

// GetSentMessages returns all sent messages
func (fc *FakeChannel) GetSentMessages() []interface{} {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	messages := make([]interface{}, len(fc.sentMessages))
	copy(messages, fc.sentMessages)
	return messages
}

// GetSentMessageCount returns the number of sent messages
func (fc *FakeChannel) GetSentMessageCount() int {
	fc.mu.RLock()
	defer fc.mu.RUnlock()
	return len(fc.sentMessages)
}

// Reset clears all sent messages
func (fc *FakeChannel) Reset() {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.sentMessages = make([]interface{}, 0)
	fc.shouldFail = false
	fc.failureError = nil
	fc.validationErrors = make(map[string]error)
}

// FakeRecipient is a fake implementation of a notification recipient for testing
type FakeRecipient struct {
	id              string
	routes          map[string]string
	preferences     map[string]interface{}
	enabledChannels map[string]bool
	inQuietHours    bool
}

// NewFakeRecipient creates a new fake recipient
func NewFakeRecipient(id string) *FakeRecipient {
	return &FakeRecipient{
		id:              id,
		routes:          make(map[string]string),
		preferences:     make(map[string]interface{}),
		enabledChannels: make(map[string]bool),
		inQuietHours:    false,
	}
}

// GetID returns the recipient ID
func (fr *FakeRecipient) GetID() string {
	return fr.id
}

// GetRouteFor returns the route for a specific channel
func (fr *FakeRecipient) GetRouteFor(channel string) string {
	return fr.routes[channel]
}

// GetPreferences returns all preferences
func (fr *FakeRecipient) GetPreferences() map[string]interface{} {
	return fr.preferences
}

// IsChannelEnabled checks if a channel is enabled
func (fr *FakeRecipient) IsChannelEnabled(channel string) bool {
	enabled, exists := fr.enabledChannels[channel]
	if !exists {
		return true // Default to enabled
	}
	return enabled
}

// IsInQuietHours checks if the recipient is in quiet hours
func (fr *FakeRecipient) IsInQuietHours() bool {
	return fr.inQuietHours
}

// SetRoute sets a route for a channel
func (fr *FakeRecipient) SetRoute(channel, route string) *FakeRecipient {
	fr.routes[channel] = route
	return fr
}

// SetPreference sets a preference
func (fr *FakeRecipient) SetPreference(key string, value interface{}) *FakeRecipient {
	fr.preferences[key] = value
	return fr
}

// EnableChannel enables a channel
func (fr *FakeRecipient) EnableChannel(channel string) *FakeRecipient {
	fr.enabledChannels[channel] = true
	return fr
}

// DisableChannel disables a channel
func (fr *FakeRecipient) DisableChannel(channel string) *FakeRecipient {
	fr.enabledChannels[channel] = false
	return fr
}

// SetInQuietHours sets the quiet hours status
func (fr *FakeRecipient) SetInQuietHours(inQuietHours bool) *FakeRecipient {
	fr.inQuietHours = inQuietHours
	return fr
}

// TestNotificationBuilder helps build notifications for testing
type TestNotificationBuilder struct {
	id       string
	notType  string
	title    string
	message  string
	data     map[string]interface{}
	priority int
	queue    bool
	delay    time.Duration
}

// NewTestNotification creates a new test notification builder
func NewTestNotification(notType string) *TestNotificationBuilder {
	return &TestNotificationBuilder{
		id:       fmt.Sprintf("test_%d", time.Now().UnixNano()),
		notType:  notType,
		data:     make(map[string]interface{}),
		priority: 0,
		queue:    false,
		delay:    0,
	}
}

// WithTitle sets the notification title
func (tnb *TestNotificationBuilder) WithTitle(title string) *TestNotificationBuilder {
	tnb.title = title
	return tnb
}

// WithMessage sets the notification message
func (tnb *TestNotificationBuilder) WithMessage(message string) *TestNotificationBuilder {
	tnb.message = message
	return tnb
}

// WithData adds data to the notification
func (tnb *TestNotificationBuilder) WithData(key string, value interface{}) *TestNotificationBuilder {
	tnb.data[key] = value
	return tnb
}

// WithPriority sets the notification priority
func (tnb *TestNotificationBuilder) WithPriority(priority int) *TestNotificationBuilder {
	tnb.priority = priority
	return tnb
}

// WithQueue sets whether the notification should be queued
func (tnb *TestNotificationBuilder) WithQueue(queue bool) *TestNotificationBuilder {
	tnb.queue = queue
	return tnb
}

// WithDelay sets the notification delay
func (tnb *TestNotificationBuilder) WithDelay(delay time.Duration) *TestNotificationBuilder {
	tnb.delay = delay
	return tnb
}

// Build creates the test notification
func (tnb *TestNotificationBuilder) Build() channels.Notification {
	return NewBaseNotification(
		tnb.id,
		tnb.notType,
		tnb.title,
		tnb.message,
		tnb.data,
		[]string{},
		tnb.priority,
		tnb.queue,
		tnb.delay,
	)
}

// NotificationTestSuite provides utilities for testing notifications
type NotificationTestSuite struct {
	FakeManager  *FakeNotificationManager
	FakeChannels map[string]*FakeChannel
}

// NewNotificationTestSuite creates a new notification test suite
func NewNotificationTestSuite() *NotificationTestSuite {
	return &NotificationTestSuite{
		FakeManager:  NewFakeNotificationManager(),
		FakeChannels: make(map[string]*FakeChannel),
	}
}

// AddFakeChannel adds a fake channel to the test suite
func (nts *NotificationTestSuite) AddFakeChannel(name string) *FakeChannel {
	channel := NewFakeChannel(name)
	nts.FakeChannels[name] = channel
	return channel
}

// GetFakeChannel returns a fake channel by name
func (nts *NotificationTestSuite) GetFakeChannel(name string) *FakeChannel {
	return nts.FakeChannels[name]
}

// Reset resets all fakes in the test suite
func (nts *NotificationTestSuite) Reset() {
	nts.FakeManager.Reset()
	for _, channel := range nts.FakeChannels {
		channel.Reset()
	}
}

// AssertNotificationSent asserts that a notification was sent
func (nts *NotificationTestSuite) AssertNotificationSent(notificationType string) error {
	return nts.FakeManager.AssertSent(notificationType)
}

// AssertNotificationSentTo asserts that a notification was sent to a recipient
func (nts *NotificationTestSuite) AssertNotificationSentTo(recipientID, notificationType string) error {
	return nts.FakeManager.AssertSentTo(recipientID, notificationType)
}

// AssertNotificationNotSent asserts that a notification was not sent
func (nts *NotificationTestSuite) AssertNotificationNotSent(notificationType string) error {
	return nts.FakeManager.AssertNotSent(notificationType)
}

// AssertNothingSent asserts that no notifications were sent
func (nts *NotificationTestSuite) AssertNothingSent() error {
	return nts.FakeManager.AssertNothingSent()
}

// Example test helper functions

// CreateTestUser creates a fake recipient for testing
func CreateTestUser(id, email, phone string) *FakeRecipient {
	return NewFakeRecipient(id).
		SetRoute("mail", email).
		SetRoute("sms", phone).
		SetRoute("slack", "#general").
		EnableChannel("mail").
		EnableChannel("sms").
		EnableChannel("slack").
		SetPreference("name", "Test User").
		SetPreference("locale", "en").
		SetPreference("timezone", "UTC")
}

// CreateTestWelcomeNotification creates a test welcome notification
func CreateTestWelcomeNotification(userName string) channels.Notification {
	return NewTestNotification("welcome").
		WithTitle("Welcome!").
		WithMessage(fmt.Sprintf("Welcome to our platform, %s!", userName)).
		WithData("user_name", userName).
		WithPriority(1).
		Build()
}

// CreateTestPasswordResetNotification creates a test password reset notification
func CreateTestPasswordResetNotification(resetURL string) channels.Notification {
	return NewTestNotification("password_reset").
		WithTitle("Reset Your Password").
		WithMessage("Click the link to reset your password.").
		WithData("reset_url", resetURL).
		WithPriority(2).
		Build()
}
