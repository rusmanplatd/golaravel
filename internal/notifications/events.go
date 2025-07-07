package notifications

import (
	"time"

	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// NotificationEvent represents a base notification event
type NotificationEvent struct {
	NotificationID string                 `json:"notification_id"`
	RecipientID    string                 `json:"recipient_id"`
	Channel        string                 `json:"channel"`
	Timestamp      time.Time              `json:"timestamp"`
	Data           map[string]interface{} `json:"data"`
}

// GetEventName returns the event name
func (e *NotificationEvent) GetEventName() string {
	return "notification.event"
}

// GetData returns the event data
func (e *NotificationEvent) GetData() map[string]interface{} {
	return map[string]interface{}{
		"notification_id": e.NotificationID,
		"recipient_id":    e.RecipientID,
		"channel":         e.Channel,
		"timestamp":       e.Timestamp,
		"data":            e.Data,
	}
}

// NotificationSendingEvent is fired before a notification is sent
type NotificationSendingEvent struct {
	*NotificationEvent
	Notification channels.Notification `json:"-"`
	Recipient    channels.Recipient    `json:"-"`
}

// NewNotificationSendingEvent creates a new notification sending event
func NewNotificationSendingEvent(notification channels.Notification, recipient channels.Recipient, channel string) *NotificationSendingEvent {
	return &NotificationSendingEvent{
		NotificationEvent: &NotificationEvent{
			NotificationID: notification.GetID(),
			RecipientID:    recipient.GetID(),
			Channel:        channel,
			Timestamp:      time.Now(),
			Data:           notification.GetData(),
		},
		Notification: notification,
		Recipient:    recipient,
	}
}

// GetEventName returns the event name
func (e *NotificationSendingEvent) GetEventName() string {
	return "notification.sending"
}

// NotificationSentEvent is fired after a notification is successfully sent
type NotificationSentEvent struct {
	*NotificationEvent
	Notification channels.Notification `json:"-"`
	Recipient    channels.Recipient    `json:"-"`
	Duration     time.Duration         `json:"duration"`
	Response     interface{}           `json:"response,omitempty"`
}

// NewNotificationSentEvent creates a new notification sent event
func NewNotificationSentEvent(notification channels.Notification, recipient channels.Recipient, channel string, duration time.Duration, response interface{}) *NotificationSentEvent {
	return &NotificationSentEvent{
		NotificationEvent: &NotificationEvent{
			NotificationID: notification.GetID(),
			RecipientID:    recipient.GetID(),
			Channel:        channel,
			Timestamp:      time.Now(),
			Data:           notification.GetData(),
		},
		Notification: notification,
		Recipient:    recipient,
		Duration:     duration,
		Response:     response,
	}
}

// GetEventName returns the event name
func (e *NotificationSentEvent) GetEventName() string {
	return "notification.sent"
}

// GetData returns the event data with additional fields
func (e *NotificationSentEvent) GetData() map[string]interface{} {
	data := e.NotificationEvent.GetData()
	data["duration_ms"] = e.Duration.Milliseconds()
	if e.Response != nil {
		data["response"] = e.Response
	}
	return data
}

// NotificationFailedEvent is fired when a notification fails to send
type NotificationFailedEvent struct {
	*NotificationEvent
	Notification channels.Notification `json:"-"`
	Recipient    channels.Recipient    `json:"-"`
	Error        error                 `json:"-"`
	ErrorMessage string                `json:"error_message"`
	Attempts     int                   `json:"attempts"`
	WillRetry    bool                  `json:"will_retry"`
}

// NewNotificationFailedEvent creates a new notification failed event
func NewNotificationFailedEvent(notification channels.Notification, recipient channels.Recipient, channel string, err error, attempts int, willRetry bool) *NotificationFailedEvent {
	errorMessage := ""
	if err != nil {
		errorMessage = err.Error()
	}

	return &NotificationFailedEvent{
		NotificationEvent: &NotificationEvent{
			NotificationID: notification.GetID(),
			RecipientID:    recipient.GetID(),
			Channel:        channel,
			Timestamp:      time.Now(),
			Data:           notification.GetData(),
		},
		Notification: notification,
		Recipient:    recipient,
		Error:        err,
		ErrorMessage: errorMessage,
		Attempts:     attempts,
		WillRetry:    willRetry,
	}
}

// GetEventName returns the event name
func (e *NotificationFailedEvent) GetEventName() string {
	return "notification.failed"
}

// GetData returns the event data with additional fields
func (e *NotificationFailedEvent) GetData() map[string]interface{} {
	data := e.NotificationEvent.GetData()
	data["error_message"] = e.ErrorMessage
	data["attempts"] = e.Attempts
	data["will_retry"] = e.WillRetry
	return data
}

// NotificationQueuedEvent is fired when a notification is queued
type NotificationQueuedEvent struct {
	*NotificationEvent
	Notification channels.Notification `json:"-"`
	Recipient    channels.Recipient    `json:"-"`
	QueueName    string                `json:"queue_name"`
	Delay        time.Duration         `json:"delay"`
}

// NewNotificationQueuedEvent creates a new notification queued event
func NewNotificationQueuedEvent(notification channels.Notification, recipient channels.Recipient, channel, queueName string, delay time.Duration) *NotificationQueuedEvent {
	return &NotificationQueuedEvent{
		NotificationEvent: &NotificationEvent{
			NotificationID: notification.GetID(),
			RecipientID:    recipient.GetID(),
			Channel:        channel,
			Timestamp:      time.Now(),
			Data:           notification.GetData(),
		},
		Notification: notification,
		Recipient:    recipient,
		QueueName:    queueName,
		Delay:        delay,
	}
}

// GetEventName returns the event name
func (e *NotificationQueuedEvent) GetEventName() string {
	return "notification.queued"
}

// GetData returns the event data with additional fields
func (e *NotificationQueuedEvent) GetData() map[string]interface{} {
	data := e.NotificationEvent.GetData()
	data["queue_name"] = e.QueueName
	data["delay_ms"] = e.Delay.Milliseconds()
	return data
}

// NotificationRetriedEvent is fired when a notification is retried
type NotificationRetriedEvent struct {
	*NotificationEvent
	Notification  channels.Notification `json:"-"`
	Recipient     channels.Recipient    `json:"-"`
	AttemptNumber int                   `json:"attempt_number"`
	MaxAttempts   int                   `json:"max_attempts"`
	NextRetryAt   *time.Time            `json:"next_retry_at,omitempty"`
}

// NewNotificationRetriedEvent creates a new notification retried event
func NewNotificationRetriedEvent(notification channels.Notification, recipient channels.Recipient, channel string, attemptNumber, maxAttempts int, nextRetryAt *time.Time) *NotificationRetriedEvent {
	return &NotificationRetriedEvent{
		NotificationEvent: &NotificationEvent{
			NotificationID: notification.GetID(),
			RecipientID:    recipient.GetID(),
			Channel:        channel,
			Timestamp:      time.Now(),
			Data:           notification.GetData(),
		},
		Notification:  notification,
		Recipient:     recipient,
		AttemptNumber: attemptNumber,
		MaxAttempts:   maxAttempts,
		NextRetryAt:   nextRetryAt,
	}
}

// GetEventName returns the event name
func (e *NotificationRetriedEvent) GetEventName() string {
	return "notification.retried"
}

// GetData returns the event data with additional fields
func (e *NotificationRetriedEvent) GetData() map[string]interface{} {
	data := e.NotificationEvent.GetData()
	data["attempt_number"] = e.AttemptNumber
	data["max_attempts"] = e.MaxAttempts
	if e.NextRetryAt != nil {
		data["next_retry_at"] = e.NextRetryAt
	}
	return data
}

// EventDispatcher interface for dispatching notification events
type EventDispatcher interface {
	Dispatch(event interface{}) error
}

// NotificationEventListener interface for listening to notification events
type NotificationEventListener interface {
	Handle(event interface{}) error
	SupportsEvent(eventName string) bool
}

// DefaultNotificationEventListener provides default handling for notification events
type DefaultNotificationEventListener struct {
	logger interface {
		Info(msg string, fields ...interface{})
		Error(msg string, fields ...interface{})
		Debug(msg string, fields ...interface{})
	}
}

// NewDefaultNotificationEventListener creates a new default event listener
func NewDefaultNotificationEventListener(logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
}) *DefaultNotificationEventListener {
	return &DefaultNotificationEventListener{
		logger: logger,
	}
}

// Handle handles notification events
func (l *DefaultNotificationEventListener) Handle(event interface{}) error {
	switch e := event.(type) {
	case *NotificationSendingEvent:
		l.logger.Debug("Notification sending",
			"notification_id", e.NotificationID,
			"recipient_id", e.RecipientID,
			"channel", e.Channel)

	case *NotificationSentEvent:
		l.logger.Info("Notification sent successfully",
			"notification_id", e.NotificationID,
			"recipient_id", e.RecipientID,
			"channel", e.Channel,
			"duration_ms", e.Duration.Milliseconds())

	case *NotificationFailedEvent:
		l.logger.Error("Notification failed",
			"notification_id", e.NotificationID,
			"recipient_id", e.RecipientID,
			"channel", e.Channel,
			"error", e.ErrorMessage,
			"attempts", e.Attempts,
			"will_retry", e.WillRetry)

	case *NotificationQueuedEvent:
		l.logger.Debug("Notification queued",
			"notification_id", e.NotificationID,
			"recipient_id", e.RecipientID,
			"channel", e.Channel,
			"queue_name", e.QueueName,
			"delay_ms", e.Delay.Milliseconds())

	case *NotificationRetriedEvent:
		l.logger.Info("Notification retried",
			"notification_id", e.NotificationID,
			"recipient_id", e.RecipientID,
			"channel", e.Channel,
			"attempt_number", e.AttemptNumber,
			"max_attempts", e.MaxAttempts)
	}

	return nil
}

// SupportsEvent checks if the listener supports the given event
func (l *DefaultNotificationEventListener) SupportsEvent(eventName string) bool {
	supportedEvents := []string{
		"notification.sending",
		"notification.sent",
		"notification.failed",
		"notification.queued",
		"notification.retried",
	}

	for _, supported := range supportedEvents {
		if supported == eventName {
			return true
		}
	}

	return false
}
