package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// NotificationType represents different types of notifications
type NotificationType string

const (
	NotificationTypeInfo    NotificationType = "info"
	NotificationTypeSuccess NotificationType = "success"
	NotificationTypeWarning NotificationType = "warning"
	NotificationTypeError   NotificationType = "error"
	NotificationTypeSystem  NotificationType = "system"
)

// NotificationStatus represents the status of a notification
type NotificationStatus string

const (
	NotificationStatusUnread   NotificationStatus = "unread"
	NotificationStatusRead     NotificationStatus = "read"
	NotificationStatusArchived NotificationStatus = "archived"
)

// Notification represents a notification in the system
type Notification struct {
	BaseModel

	// Recipient information
	UserID string `json:"user_id" gorm:"type:char(26);index;not null"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Notification content
	Title   string                 `json:"title" gorm:"not null"`
	Message string                 `json:"message" gorm:"type:text;not null"`
	Type    NotificationType       `json:"type" gorm:"type:varchar(20);not null;default:'info'"`
	Status  NotificationStatus     `json:"status" gorm:"type:varchar(20);not null;default:'unread'"`
	Data    map[string]interface{} `json:"data,omitempty" gorm:"type:jsonb"`

	// Metadata
	Channel    string     `json:"channel" gorm:"index"` // Channel for grouping notifications
	ActionURL  string     `json:"action_url,omitempty"`
	ActionText string     `json:"action_text,omitempty"`
	IconURL    string     `json:"icon_url,omitempty"`
	Priority   int        `json:"priority" gorm:"default:0"` // Higher number = higher priority
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`

	// Tracking
	ReadAt     *time.Time `json:"read_at,omitempty"`
	ArchivedAt *time.Time `json:"archived_at,omitempty"`

	// Related entity (optional)
	RelatedType string `json:"related_type,omitempty" gorm:"index"`
	RelatedID   string `json:"related_id,omitempty" gorm:"type:char(26);index"`
}

// BeforeCreate hook to generate ULID
func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == "" {
		n.ID = ulid.Make().String()
	}
	return nil
}

// IsRead checks if the notification has been read
func (n *Notification) IsRead() bool {
	return n.Status == NotificationStatusRead
}

// IsExpired checks if the notification has expired
func (n *Notification) IsExpired() bool {
	if n.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*n.ExpiresAt)
}

// MarkAsRead marks the notification as read
func (n *Notification) MarkAsRead() {
	now := time.Now()
	n.Status = NotificationStatusRead
	n.ReadAt = &now
}

// MarkAsArchived marks the notification as archived
func (n *Notification) MarkAsArchived() {
	now := time.Now()
	n.Status = NotificationStatusArchived
	n.ArchivedAt = &now
}

// GetBroadcastChannels returns the channels to broadcast this notification to
func (n *Notification) GetBroadcastChannels() []string {
	channels := []string{
		"private-user." + n.UserID,
		"private-notifications." + n.UserID,
	}

	if n.Channel != "" {
		channels = append(channels, "private-channel."+n.Channel+"."+n.UserID)
	}

	return channels
}

// ToMap converts the notification to a map for broadcasting
func (n *Notification) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           n.ID,
		"user_id":      n.UserID,
		"title":        n.Title,
		"message":      n.Message,
		"type":         n.Type,
		"status":       n.Status,
		"data":         n.Data,
		"channel":      n.Channel,
		"action_url":   n.ActionURL,
		"action_text":  n.ActionText,
		"icon_url":     n.IconURL,
		"priority":     n.Priority,
		"expires_at":   n.ExpiresAt,
		"read_at":      n.ReadAt,
		"archived_at":  n.ArchivedAt,
		"related_type": n.RelatedType,
		"related_id":   n.RelatedID,
		"created_at":   n.CreatedAt,
		"updated_at":   n.UpdatedAt,
	}
}

// NotificationTemplate represents a reusable notification template
type NotificationTemplate struct {
	BaseModel

	Name       string                 `json:"name" gorm:"unique;not null"`
	Title      string                 `json:"title" gorm:"not null"`
	Message    string                 `json:"message" gorm:"type:text;not null"`
	Type       NotificationType       `json:"type" gorm:"type:varchar(20);not null;default:'info'"`
	Channel    string                 `json:"channel"`
	ActionURL  string                 `json:"action_url,omitempty"`
	ActionText string                 `json:"action_text,omitempty"`
	IconURL    string                 `json:"icon_url,omitempty"`
	Priority   int                    `json:"priority" gorm:"default:0"`
	Variables  map[string]interface{} `json:"variables,omitempty" gorm:"type:jsonb"`
	IsActive   bool                   `json:"is_active" gorm:"default:true"`
}

// BeforeCreate hook to generate ULID
func (nt *NotificationTemplate) BeforeCreate(tx *gorm.DB) error {
	if nt.ID == "" {
		nt.ID = ulid.Make().String()
	}
	return nil
}

// NotificationPreference represents user preferences for notifications
type NotificationPreference struct {
	BaseModel

	UserID string `json:"user_id" gorm:"type:char(26);index;not null"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Preferences
	Channel        string `json:"channel" gorm:"index;not null"`
	EmailEnabled   bool   `json:"email_enabled" gorm:"default:true"`
	PushEnabled    bool   `json:"push_enabled" gorm:"default:true"`
	BrowserEnabled bool   `json:"browser_enabled" gorm:"default:true"`
	SlackEnabled   bool   `json:"slack_enabled" gorm:"default:false"`

	// Timing preferences
	QuietHoursStart *time.Time `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   *time.Time `json:"quiet_hours_end,omitempty"`
	Timezone        string     `json:"timezone" gorm:"default:'UTC'"`

	// Frequency settings
	DigestEnabled   bool   `json:"digest_enabled" gorm:"default:false"`
	DigestFrequency string `json:"digest_frequency" gorm:"default:'daily'"` // daily, weekly, monthly
}

// BeforeCreate hook to generate ULID
func (np *NotificationPreference) BeforeCreate(tx *gorm.DB) error {
	if np.ID == "" {
		np.ID = ulid.Make().String()
	}
	return nil
}

// IsInQuietHours checks if the current time is within quiet hours
func (np *NotificationPreference) IsInQuietHours() bool {
	if np.QuietHoursStart == nil || np.QuietHoursEnd == nil {
		return false
	}

	now := time.Now()
	start := np.QuietHoursStart
	end := np.QuietHoursEnd

	// Handle cases where quiet hours span midnight
	if start.After(*end) {
		return now.After(*start) || now.Before(*end)
	}

	return now.After(*start) && now.Before(*end)
}

// NotificationDelivery tracks delivery attempts for notifications
type NotificationDelivery struct {
	BaseModel

	NotificationID string        `json:"notification_id" gorm:"type:char(26);index;not null"`
	Notification   *Notification `json:"notification,omitempty" gorm:"foreignKey:NotificationID"`

	Channel       string     `json:"channel" gorm:"not null"` // email, push, browser, slack, etc.
	Status        string     `json:"status" gorm:"not null"`  // pending, sent, failed, delivered
	DeliveredAt   *time.Time `json:"delivered_at,omitempty"`
	FailedAt      *time.Time `json:"failed_at,omitempty"`
	Error         string     `json:"error,omitempty"`
	Attempts      int        `json:"attempts" gorm:"default:0"`
	MaxAttempts   int        `json:"max_attempts" gorm:"default:3"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`

	// Delivery metadata
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`
}

// BeforeCreate hook to generate ULID
func (nd *NotificationDelivery) BeforeCreate(tx *gorm.DB) error {
	if nd.ID == "" {
		nd.ID = ulid.Make().String()
	}
	return nil
}

// CanRetry checks if the delivery can be retried
func (nd *NotificationDelivery) CanRetry() bool {
	return nd.Attempts < nd.MaxAttempts && nd.Status == "failed"
}

// MarkAsDelivered marks the delivery as successful
func (nd *NotificationDelivery) MarkAsDelivered() {
	now := time.Now()
	nd.Status = "delivered"
	nd.DeliveredAt = &now
}

// MarkAsFailed marks the delivery as failed
func (nd *NotificationDelivery) MarkAsFailed(err error) {
	now := time.Now()
	nd.Status = "failed"
	nd.FailedAt = &now
	nd.Attempts++

	if err != nil {
		nd.Error = err.Error()
	}

	// Calculate next attempt time (exponential backoff)
	if nd.CanRetry() {
		backoff := time.Duration(nd.Attempts*nd.Attempts) * time.Minute
		nextAttempt := now.Add(backoff)
		nd.NextAttemptAt = &nextAttempt
	}
}
