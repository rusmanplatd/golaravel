package factories

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// NotificationFactory provides factory methods for creating Notification models
type NotificationFactory struct {
	count      int
	states     []string
	attributes map[string]interface{}
	sequences  map[string]func(int) interface{}
}

// NewNotificationFactory creates a new NotificationFactory instance
func NewNotificationFactory() *NotificationFactory {
	return &NotificationFactory{
		count:      1,
		states:     []string{},
		attributes: make(map[string]interface{}),
		sequences:  make(map[string]func(int) interface{}),
	}
}

// Count sets the number of models to create
func (f *NotificationFactory) Count(count int) *NotificationFactory {
	f.count = count
	return f
}

// State applies a predefined state to the factory
func (f *NotificationFactory) State(state string) *NotificationFactory {
	f.states = append(f.states, state)
	return f
}

// With sets custom attributes for the factory
func (f *NotificationFactory) With(attributes map[string]interface{}) *NotificationFactory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Sequence defines a sequence function for an attribute
func (f *NotificationFactory) Sequence(attribute string, fn func(int) interface{}) *NotificationFactory {
	f.sequences[attribute] = fn
	return f
}

// Make creates models without persisting them
func (f *NotificationFactory) Make() []*models.Notification {
	notifications := make([]*models.Notification, f.count)
	for i := 0; i < f.count; i++ {
		notifications[i] = f.makeOne(i + 1)
	}
	return notifications
}

// MakeOne creates a single model without persisting it
func (f *NotificationFactory) MakeOne(index int) *models.Notification {
	return f.makeOne(index)
}

// Create creates and persists models to the database
func (f *NotificationFactory) Create() []*models.Notification {
	notifications := f.Make()
	// Here you would typically save to database
	return notifications
}

// CreateOne creates and persists a single model to the database
func (f *NotificationFactory) CreateOne() *models.Notification {
	notification := f.makeOne(1)
	// Here you would typically save to database
	return notification
}

// makeOne creates a single notification model
func (f *NotificationFactory) makeOne(index int) *models.Notification {
	now := time.Now()

	notification := &models.Notification{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			CreatedBy: f.getCreatedBy(),
			UpdatedAt: now,
			UpdatedBy: f.getCreatedBy(),
		},
		UserID:     f.getUserID(),
		Type:       f.getType(),
		Title:      f.getTitle(),
		Message:    f.getMessage(),
		Status:     f.getStatus(),
		Channel:    f.getChannel(),
		ReadAt:     f.getReadAt(),
		Data:       f.getData(),
		Priority:   f.getPriority(),
		ExpiresAt:  f.getExpiresAt(),
		ActionURL:  f.getActionURL(),
		ActionText: f.getActionText(),
		IconURL:    f.getIconURL(),
	}

	// Apply custom attributes
	f.applyCustomAttributes(notification, index)

	// Apply states
	f.applyStates(notification)

	return notification
}

// Default attribute generators
func (f *NotificationFactory) getUserID() string {
	if val, exists := f.attributes["user_id"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *NotificationFactory) getType() models.NotificationType {
	if val, exists := f.attributes["type"]; exists {
		return val.(models.NotificationType)
	}
	types := []models.NotificationType{
		models.NotificationTypeInfo,
		models.NotificationTypeSuccess,
		models.NotificationTypeWarning,
		models.NotificationTypeError,
		models.NotificationTypeSystem,
	}
	return types[rand.Intn(len(types))]
}

func (f *NotificationFactory) getTitle() string {
	if val, exists := f.attributes["title"]; exists {
		return val.(string)
	}
	titles := []string{
		"Welcome to our platform!",
		"Your account has been verified",
		"Password reset requested",
		"New message received",
		"Payment successful",
		"Order confirmed",
		"Achievement unlocked",
		"Friend request received",
		"System maintenance scheduled",
		"Security alert",
		"Profile updated",
		"New feature available",
		"Subscription expires soon",
		"Weekly summary",
		"Important update",
	}
	return randomString(titles)
}

func (f *NotificationFactory) getMessage() string {
	if val, exists := f.attributes["message"]; exists {
		return val.(string)
	}
	messages := []string{
		"Welcome to our platform! We're excited to have you join our community.",
		"Your email address has been successfully verified. You can now access all features.",
		"A password reset has been requested for your account. Click the link to proceed.",
		"You have received a new message from another user. Check your inbox.",
		"Your payment has been processed successfully. Thank you for your purchase.",
		"Your order has been confirmed and is being processed. You'll receive updates soon.",
		"Congratulations! You've unlocked a new achievement. Keep up the great work!",
		"Someone has sent you a friend request. Would you like to accept it?",
		"We'll be performing system maintenance tonight. Some features may be unavailable.",
		"We detected unusual activity on your account. Please review your recent activity.",
		"Your profile information has been updated successfully.",
		"A new feature is now available. Check it out and let us know what you think!",
		"Your subscription will expire in 7 days. Renew now to continue enjoying our services.",
		"Here's your weekly summary of activities and updates.",
		"An important update is available. Please review the changes.",
	}
	return randomString(messages)
}

func (f *NotificationFactory) getChannel() string {
	if val, exists := f.attributes["channel"]; exists {
		return val.(string)
	}
	channels := []string{"email", "sms", "push", "in_app", "webhook"}
	return randomString(channels)
}

func (f *NotificationFactory) getIsRead() bool {
	if val, exists := f.attributes["is_read"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.3 // 30% chance of being read
}

func (f *NotificationFactory) getStatus() models.NotificationStatus {
	if val, exists := f.attributes["status"]; exists {
		return val.(models.NotificationStatus)
	}
	statuses := []models.NotificationStatus{
		models.NotificationStatusUnread,
		models.NotificationStatusRead,
		models.NotificationStatusArchived,
	}
	return statuses[rand.Intn(len(statuses))]
}

func (f *NotificationFactory) getReadAt() *time.Time {
	if val, exists := f.attributes["read_at"]; exists {
		if val == nil {
			return nil
		}
		readAt := val.(time.Time)
		return &readAt
	}
	// If status is read, set read time
	if f.getStatus() == models.NotificationStatusRead {
		readAt := time.Now().Add(-time.Duration(rand.Intn(168)) * time.Hour) // Within last week
		return &readAt
	}
	return nil
}

func (f *NotificationFactory) getData() map[string]interface{} {
	if val, exists := f.attributes["data"]; exists {
		return val.(map[string]interface{})
	}

	dataOptions := []map[string]interface{}{
		{
			"user_id":    ulid.Make().String(),
			"action":     "login",
			"ip_address": "192.168.1.1",
		},
		{
			"order_id":       ulid.Make().String(),
			"amount":         99.99,
			"currency":       "USD",
			"payment_method": "credit_card",
		},
		{
			"message_id":  ulid.Make().String(),
			"sender_name": "John Doe",
			"preview":     "Hey there! How are you doing?",
		},
		{
			"achievement_id": ulid.Make().String(),
			"title":          "First Login",
			"points":         100,
		},
		{
			"friend_id":      ulid.Make().String(),
			"friend_name":    "Jane Smith",
			"mutual_friends": 5,
		},
	}

	return dataOptions[rand.Intn(len(dataOptions))]
}

func (f *NotificationFactory) getPriority() int {
	if val, exists := f.attributes["priority"]; exists {
		return val.(int)
	}
	return rand.Intn(10) // 0-9 priority levels
}

func (f *NotificationFactory) getExpiresAt() *time.Time {
	if val, exists := f.attributes["expires_at"]; exists {
		if val == nil {
			return nil
		}
		expiresAt := val.(time.Time)
		return &expiresAt
	}
	// 50% chance of having expiration
	if rand.Float64() < 0.5 {
		expiresAt := time.Now().Add(time.Duration(rand.Intn(30)+1) * 24 * time.Hour) // 1-30 days
		return &expiresAt
	}
	return nil
}

func (f *NotificationFactory) getActionURL() string {
	if val, exists := f.attributes["action_url"]; exists {
		return val.(string)
	}
	// 60% chance of having action URL
	if rand.Float64() < 0.6 {
		urls := []string{
			"/dashboard",
			"/profile",
			"/messages",
			"/orders",
			"/settings",
			"/achievements",
			"/friends",
			"/notifications",
			"/billing",
			"/support",
		}
		return randomString(urls)
	}
	return ""
}

func (f *NotificationFactory) getActionText() string {
	if val, exists := f.attributes["action_text"]; exists {
		return val.(string)
	}
	// 40% chance of having action text
	if rand.Float64() < 0.4 {
		actionTexts := []string{
			"View Details", "Take Action", "Learn More", "Update Now",
			"Confirm", "Review", "Accept", "Decline", "Continue",
		}
		return randomString(actionTexts)
	}
	return ""
}

func (f *NotificationFactory) getIconURL() string {
	if val, exists := f.attributes["icon_url"]; exists {
		return val.(string)
	}
	// 40% chance of having icon
	if rand.Float64() < 0.4 {
		icons := []string{
			"/images/icons/info.png",
			"/images/icons/success.png",
			"/images/icons/warning.png",
			"/images/icons/error.png",
			"/images/icons/system.png",
			"/images/icons/user.png",
			"/images/icons/message.png",
			"/images/icons/bell.png",
		}
		return randomString(icons)
	}
	return ""
}

func (f *NotificationFactory) getCreatedBy() string {
	if val, exists := f.attributes["created_by"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *NotificationFactory) applyCustomAttributes(notification *models.Notification, index int) {
	// Apply sequence functions
	for attr, fn := range f.sequences {
		value := fn(index)
		switch attr {
		case "user_id":
			notification.UserID = value.(string)
		case "type":
			notification.Type = value.(models.NotificationType)
		case "title":
			notification.Title = value.(string)
		case "message":
			notification.Message = value.(string)
		case "channel":
			notification.Channel = value.(string)
		case "priority":
			notification.Priority = value.(int)
		case "status":
			notification.Status = value.(models.NotificationStatus)
		}
	}

	// Apply direct attributes
	for attr, value := range f.attributes {
		switch attr {
		case "user_id":
			notification.UserID = value.(string)
		case "type":
			notification.Type = value.(models.NotificationType)
		case "title":
			notification.Title = value.(string)
		case "message":
			notification.Message = value.(string)
		case "channel":
			notification.Channel = value.(string)
		case "priority":
			notification.Priority = value.(int)
		case "status":
			notification.Status = value.(models.NotificationStatus)
		case "read_at":
			if value == nil {
				notification.ReadAt = nil
			} else {
				readAt := value.(time.Time)
				notification.ReadAt = &readAt
			}
		case "data":
			notification.Data = value.(map[string]interface{})
		case "expires_at":
			if value == nil {
				notification.ExpiresAt = nil
			} else {
				expiresAt := value.(time.Time)
				notification.ExpiresAt = &expiresAt
			}
		case "action_url":
			notification.ActionURL = value.(string)
		case "action_text":
			notification.ActionText = value.(string)
		case "icon_url":
			notification.IconURL = value.(string)
		}
	}
}

func (f *NotificationFactory) applyStates(notification *models.Notification) {
	for _, state := range f.states {
		switch state {
		case "unread":
			notification.Status = models.NotificationStatusUnread
			notification.ReadAt = nil
		case "read":
			notification.Status = models.NotificationStatusRead
			readAt := time.Now().Add(-time.Duration(rand.Intn(168)) * time.Hour)
			notification.ReadAt = &readAt
		case "archived":
			notification.Status = models.NotificationStatusArchived
			readAt := time.Now().Add(-time.Duration(rand.Intn(720)) * time.Hour)
			notification.ReadAt = &readAt
		case "urgent":
			notification.Priority = 9
			notification.Type = models.NotificationTypeError
		case "marketing":
			notification.Type = models.NotificationTypeInfo
			notification.Priority = 1
			notification.Channel = "email"
		case "system":
			notification.Type = models.NotificationTypeSystem
			notification.Priority = 5
			notification.Channel = "in_app"
		case "failed":
			notification.Channel = "email"
			notification.Priority = 8
			notification.Type = models.NotificationTypeError
		case "scheduled":
			notification.Priority = 5
			expiresAt := time.Now().Add(time.Duration(rand.Intn(168)+1) * time.Hour)
			notification.ExpiresAt = &expiresAt
		}
	}
}

// State methods
func (f *NotificationFactory) Unread() *NotificationFactory {
	return f.State("unread")
}

func (f *NotificationFactory) Read() *NotificationFactory {
	return f.State("read")
}

func (f *NotificationFactory) Archived() *NotificationFactory {
	return f.State("archived")
}

func (f *NotificationFactory) Urgent() *NotificationFactory {
	return f.State("urgent")
}

func (f *NotificationFactory) Marketing() *NotificationFactory {
	return f.State("marketing")
}

func (f *NotificationFactory) System() *NotificationFactory {
	return f.State("system")
}

func (f *NotificationFactory) Failed() *NotificationFactory {
	return f.State("failed")
}

func (f *NotificationFactory) Scheduled() *NotificationFactory {
	return f.State("scheduled")
}

// Helper methods
func (f *NotificationFactory) ForUser(userID string) *NotificationFactory {
	return f.With(map[string]interface{}{"user_id": userID})
}

func (f *NotificationFactory) WithType(notificationType models.NotificationType) *NotificationFactory {
	return f.With(map[string]interface{}{"type": notificationType})
}

func (f *NotificationFactory) WithTitle(title string) *NotificationFactory {
	return f.With(map[string]interface{}{"title": title})
}

func (f *NotificationFactory) WithMessage(message string) *NotificationFactory {
	return f.With(map[string]interface{}{"message": message})
}

func (f *NotificationFactory) WithChannel(channel string) *NotificationFactory {
	return f.With(map[string]interface{}{"channel": channel})
}

func (f *NotificationFactory) WithPriority(priority int) *NotificationFactory {
	return f.With(map[string]interface{}{"priority": priority})
}

func (f *NotificationFactory) WithData(data map[string]interface{}) *NotificationFactory {
	return f.With(map[string]interface{}{"data": data})
}

func (f *NotificationFactory) SequentialUsers(userIDPrefix string) *NotificationFactory {
	return f.Sequence("user_id", func(index int) interface{} {
		return fmt.Sprintf("%s_%d", userIDPrefix, index)
	})
}

func (f *NotificationFactory) SequentialTitles(titlePrefix string) *NotificationFactory {
	return f.Sequence("title", func(index int) interface{} {
		return fmt.Sprintf("%s #%d", titlePrefix, index)
	})
}

func (f *NotificationFactory) SequentialMessages(messagePrefix string) *NotificationFactory {
	return f.Sequence("message", func(index int) interface{} {
		return fmt.Sprintf("%s - Message %d", messagePrefix, index)
	})
}
