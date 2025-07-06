package channels

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"gorm.io/gorm"
)

// DatabaseChannel handles database notifications
type DatabaseChannel struct {
	db          *gorm.DB
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      DatabaseChannelConfig
}

// DatabaseChannelConfig represents configuration for the database channel
type DatabaseChannelConfig struct {
	Table   string `json:"table"`
	Cleanup bool   `json:"cleanup"` // Whether to cleanup old notifications
}

// DatabaseNotification represents a notification stored in database
type DatabaseNotification struct {
	ID          string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	UserID      string                 `json:"user_id" gorm:"type:char(26);index;not null"`
	Type        string                 `json:"type" gorm:"not null"`
	Title       string                 `json:"title" gorm:"not null"`
	Message     string                 `json:"message" gorm:"type:text;not null"`
	Data        map[string]interface{} `json:"data" gorm:"type:jsonb"`
	Channel     string                 `json:"channel" gorm:"index"`
	ActionURL   string                 `json:"action_url"`
	ActionText  string                 `json:"action_text"`
	IconURL     string                 `json:"icon_url"`
	Priority    int                    `json:"priority" gorm:"default:0"`
	ReadAt      *time.Time             `json:"read_at"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	RelatedType string                 `json:"related_type" gorm:"index"`
	RelatedID   string                 `json:"related_id" gorm:"type:char(26);index"`
}

// TableName returns the table name for the database notification
func (DatabaseNotification) TableName() string {
	return "notifications"
}

// NewDatabaseChannel creates a new database channel
func NewDatabaseChannel(db *gorm.DB, logger logger.Logger, config DatabaseChannelConfig) *DatabaseChannel {
	if config.Table == "" {
		config.Table = "notifications"
	}

	return &DatabaseChannel{
		db:          db,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send stores the notification in the database
func (c *DatabaseChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has database notifications enabled
	if !recipient.IsChannelEnabled("database") {
		c.logger.Debug("Database channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to database format
	dbData, err := notification.ToDatabase()
	if err != nil {
		return fmt.Errorf("failed to convert notification to database format: %w", err)
	}

	// Create database notification record
	dbNotification := &DatabaseNotification{
		ID:        notification.GetID(),
		UserID:    recipient.GetID(),
		Type:      notification.GetType(),
		Title:     notification.GetTitle(),
		Message:   notification.GetMessage(),
		Data:      notification.GetData(),
		Priority:  notification.GetPriority(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Extract additional fields from database data if present
	if title, ok := dbData["title"].(string); ok && title != "" {
		dbNotification.Title = title
	}
	if message, ok := dbData["message"].(string); ok && message != "" {
		dbNotification.Message = message
	}
	if channel, ok := dbData["channel"].(string); ok {
		dbNotification.Channel = channel
	}
	if actionURL, ok := dbData["action_url"].(string); ok {
		dbNotification.ActionURL = actionURL
	}
	if actionText, ok := dbData["action_text"].(string); ok {
		dbNotification.ActionText = actionText
	}
	if iconURL, ok := dbData["icon_url"].(string); ok {
		dbNotification.IconURL = iconURL
	}
	if relatedType, ok := dbData["related_type"].(string); ok {
		dbNotification.RelatedType = relatedType
	}
	if relatedID, ok := dbData["related_id"].(string); ok {
		dbNotification.RelatedID = relatedID
	}

	// Save to database
	if err := c.db.WithContext(ctx).Create(dbNotification).Error; err != nil {
		c.logger.Error("Failed to save database notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()),
			logger.ErrorField(err))
		return fmt.Errorf("failed to save notification to database: %w", err)
	}

	c.logger.Info("Database notification saved successfully",
		logger.String("recipient_id", recipient.GetID()),
		logger.String("notification_id", notification.GetID()),
		logger.String("title", dbNotification.Title))

	return nil
}

// GetName returns the channel name
func (c *DatabaseChannel) GetName() string {
	return "database"
}

// ShouldQueue returns whether notifications should be queued
func (c *DatabaseChannel) ShouldQueue() bool {
	return false // Database operations are usually fast
}

// GetRetryPolicy returns the retry policy
func (c *DatabaseChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive database notifications
func (c *DatabaseChannel) ValidateRecipient(recipient Recipient) error {
	if recipient.GetID() == "" {
		return fmt.Errorf("recipient has no ID")
	}
	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *DatabaseChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}

// MarkAsRead marks a notification as read
func (c *DatabaseChannel) MarkAsRead(ctx context.Context, notificationID string) error {
	now := time.Now()
	return c.db.WithContext(ctx).
		Model(&DatabaseNotification{}).
		Where("id = ?", notificationID).
		Update("read_at", now).Error
}

// MarkAllAsRead marks all notifications as read for a user
func (c *DatabaseChannel) MarkAllAsRead(ctx context.Context, userID string) error {
	now := time.Now()
	return c.db.WithContext(ctx).
		Model(&DatabaseNotification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", now).Error
}

// GetUserNotifications retrieves notifications for a user
func (c *DatabaseChannel) GetUserNotifications(ctx context.Context, userID string, limit, offset int) ([]DatabaseNotification, error) {
	var notifications []DatabaseNotification

	err := c.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	return notifications, err
}

// GetUnreadCount gets the count of unread notifications for a user
func (c *DatabaseChannel) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := c.db.WithContext(ctx).
		Model(&DatabaseNotification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&count).Error

	return count, err
}

// DeleteNotification deletes a notification
func (c *DatabaseChannel) DeleteNotification(ctx context.Context, notificationID string) error {
	return c.db.WithContext(ctx).
		Delete(&DatabaseNotification{}, "id = ?", notificationID).Error
}

// CleanupOldNotifications removes old notifications
func (c *DatabaseChannel) CleanupOldNotifications(ctx context.Context, olderThan time.Duration) (int64, error) {
	if !c.config.Cleanup {
		return 0, nil
	}

	cutoff := time.Now().Add(-olderThan)
	result := c.db.WithContext(ctx).
		Delete(&DatabaseNotification{}, "created_at < ?", cutoff)

	return result.RowsAffected, result.Error
}
