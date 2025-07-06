package events

import (
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
)

// UserOnlineEvent represents a user coming online
type UserOnlineEvent struct {
	*broadcasting.BaseBroadcastEvent
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}

// NewUserOnlineEvent creates a new user online event
func NewUserOnlineEvent(userID, username string) *UserOnlineEvent {
	event := &UserOnlineEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"user.online",
			[]string{"presence-global", "private-user." + userID},
			map[string]interface{}{
				"user_id":  userID,
				"username": username,
			},
		),
		UserID:   userID,
		Username: username,
	}
	event.SetBroadcastAs("UserOnline")
	return event
}

// UserOfflineEvent represents a user going offline
type UserOfflineEvent struct {
	*broadcasting.BaseBroadcastEvent
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}

// NewUserOfflineEvent creates a new user offline event
func NewUserOfflineEvent(userID, username string) *UserOfflineEvent {
	event := &UserOfflineEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"user.offline",
			[]string{"presence-global", "private-user." + userID},
			map[string]interface{}{
				"user_id":  userID,
				"username": username,
			},
		),
		UserID:   userID,
		Username: username,
	}
	event.SetBroadcastAs("UserOffline")
	return event
}

// MessageSentEvent represents a message being sent
type MessageSentEvent struct {
	*broadcasting.BaseBroadcastEvent
	MessageID string `json:"message_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Message   string `json:"message"`
	Channel   string `json:"channel"`
}

// NewMessageSentEvent creates a new message sent event
func NewMessageSentEvent(messageID, userID, username, message, channel string) *MessageSentEvent {
	event := &MessageSentEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"message.sent",
			[]string{"private-chat." + channel},
			map[string]interface{}{
				"message_id": messageID,
				"user_id":    userID,
				"username":   username,
				"message":    message,
				"channel":    channel,
			},
		),
		MessageID: messageID,
		UserID:    userID,
		Username:  username,
		Message:   message,
		Channel:   channel,
	}
	event.SetBroadcastAs("MessageSent")
	return event
}

// NotificationSentEvent represents a notification being sent
type NotificationSentEvent struct {
	*broadcasting.BaseBroadcastEvent
	NotificationID string                 `json:"notification_id"`
	UserID         string                 `json:"user_id"`
	Title          string                 `json:"title"`
	Message        string                 `json:"message"`
	Type           string                 `json:"type"`
	Data           map[string]interface{} `json:"data"`
}

// NewNotificationSentEvent creates a new notification sent event
func NewNotificationSentEvent(notificationID, userID, title, message, notificationType string, data map[string]interface{}) *NotificationSentEvent {
	event := &NotificationSentEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"notification.sent",
			[]string{"private-user." + userID},
			map[string]interface{}{
				"notification_id": notificationID,
				"user_id":         userID,
				"title":           title,
				"message":         message,
				"type":            notificationType,
				"data":            data,
			},
		),
		NotificationID: notificationID,
		UserID:         userID,
		Title:          title,
		Message:        message,
		Type:           notificationType,
		Data:           data,
	}
	event.SetBroadcastAs("NotificationSent")
	return event
}

// SystemAnnouncementEvent represents a system-wide announcement
type SystemAnnouncementEvent struct {
	*broadcasting.BaseBroadcastEvent
	Title   string `json:"title"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// NewSystemAnnouncementEvent creates a new system announcement event
func NewSystemAnnouncementEvent(title, message, announcementType string) *SystemAnnouncementEvent {
	event := &SystemAnnouncementEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"system.announcement",
			[]string{"public-announcements"},
			map[string]interface{}{
				"title":   title,
				"message": message,
				"type":    announcementType,
			},
		),
		Title:   title,
		Message: message,
		Type:    announcementType,
	}
	event.SetBroadcastAs("SystemAnnouncement")
	return event
}

// UserTypingEvent represents a user typing in a channel
type UserTypingEvent struct {
	*broadcasting.BaseBroadcastEvent
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Channel  string `json:"channel"`
}

// NewUserTypingEvent creates a new user typing event
func NewUserTypingEvent(userID, username, channel string) *UserTypingEvent {
	event := &UserTypingEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"user.typing",
			[]string{"private-chat." + channel},
			map[string]interface{}{
				"user_id":  userID,
				"username": username,
				"channel":  channel,
			},
		),
		UserID:   userID,
		Username: username,
		Channel:  channel,
	}
	event.SetBroadcastAs("UserTyping")
	return event
}

// UserStoppedTypingEvent represents a user stopping typing in a channel
type UserStoppedTypingEvent struct {
	*broadcasting.BaseBroadcastEvent
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Channel  string `json:"channel"`
}

// NewUserStoppedTypingEvent creates a new user stopped typing event
func NewUserStoppedTypingEvent(userID, username, channel string) *UserStoppedTypingEvent {
	event := &UserStoppedTypingEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"user.stopped.typing",
			[]string{"private-chat." + channel},
			map[string]interface{}{
				"user_id":  userID,
				"username": username,
				"channel":  channel,
			},
		),
		UserID:   userID,
		Username: username,
		Channel:  channel,
	}
	event.SetBroadcastAs("UserStoppedTyping")
	return event
}

// OrderStatusUpdatedEvent represents an order status update
type OrderStatusUpdatedEvent struct {
	*broadcasting.BaseBroadcastEvent
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// NewOrderStatusUpdatedEvent creates a new order status updated event
func NewOrderStatusUpdatedEvent(orderID, userID, status, message string, timestamp int64) *OrderStatusUpdatedEvent {
	event := &OrderStatusUpdatedEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"order.status.updated",
			[]string{"private-user." + userID, "private-orders"},
			map[string]interface{}{
				"order_id":  orderID,
				"user_id":   userID,
				"status":    status,
				"message":   message,
				"timestamp": timestamp,
			},
		),
		OrderID:   orderID,
		UserID:    userID,
		Status:    status,
		Message:   message,
		Timestamp: timestamp,
	}
	event.SetBroadcastAs("OrderStatusUpdated")
	return event
}

// LiveDataUpdateEvent represents a live data update (e.g., dashboard metrics)
type LiveDataUpdateEvent struct {
	*broadcasting.BaseBroadcastEvent
	DataType string                 `json:"data_type"`
	Data     map[string]interface{} `json:"data"`
}

// NewLiveDataUpdateEvent creates a new live data update event
func NewLiveDataUpdateEvent(dataType string, data map[string]interface{}) *LiveDataUpdateEvent {
	event := &LiveDataUpdateEvent{
		BaseBroadcastEvent: broadcasting.NewBaseBroadcastEvent(
			"live.data.update",
			[]string{"private-dashboard", "private-analytics"},
			map[string]interface{}{
				"data_type": dataType,
				"data":      data,
			},
		),
		DataType: dataType,
		Data:     data,
	}
	event.SetBroadcastAs("LiveDataUpdate")
	return event
}
