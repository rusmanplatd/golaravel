package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	eventspkg "github.com/rusman-plat-d/golaravel/internal/events"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/queue"
	"gorm.io/gorm"
)

// NotificationServiceInterface defines the contract for notification service
type NotificationServiceInterface interface {
	// Core notification methods
	Send(ctx context.Context, notification *models.Notification) error
	SendToUser(ctx context.Context, userID, title, message string, notificationType models.NotificationType, data map[string]interface{}) error
	SendToUsers(ctx context.Context, userIDs []string, title, message string, notificationType models.NotificationType, data map[string]interface{}) error
	SendFromTemplate(ctx context.Context, templateName, userID string, variables map[string]interface{}) error

	// Bulk operations
	BulkSend(ctx context.Context, notifications []*models.Notification) error
	BulkSendToUsers(ctx context.Context, userIDs []string, title, message string, notificationType models.NotificationType, data map[string]interface{}) error

	// Notification management
	MarkAsRead(ctx context.Context, notificationID, userID string) error
	MarkAsArchived(ctx context.Context, notificationID, userID string) error
	MarkAllAsRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, notificationID, userID string) error

	// Retrieval methods
	GetUserNotifications(ctx context.Context, userID string, limit, offset int) ([]*models.Notification, error)
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	GetNotificationsByChannel(ctx context.Context, userID, channel string, limit, offset int) ([]*models.Notification, error)

	// Template management
	CreateTemplate(ctx context.Context, template *models.NotificationTemplate) error
	UpdateTemplate(ctx context.Context, template *models.NotificationTemplate) error
	DeleteTemplate(ctx context.Context, templateID string) error
	GetTemplate(ctx context.Context, name string) (*models.NotificationTemplate, error)

	// Preference management
	GetUserPreferences(ctx context.Context, userID string) ([]*models.NotificationPreference, error)
	UpdateUserPreference(ctx context.Context, preference *models.NotificationPreference) error

	// Delivery tracking
	TrackDelivery(ctx context.Context, notificationID, channel, status string, metadata map[string]interface{}) error
	GetDeliveryStatus(ctx context.Context, notificationID string) ([]*models.NotificationDelivery, error)

	// Real-time features
	BroadcastNotification(ctx context.Context, notification *models.Notification) error
	BroadcastToChannel(ctx context.Context, channel string, data map[string]interface{}) error

	// Cleanup and maintenance
	CleanupExpiredNotifications(ctx context.Context) (int64, error)
	CleanupOldNotifications(ctx context.Context, olderThan time.Duration) (int64, error)
}

// NotificationService implements the NotificationServiceInterface
type NotificationService struct {
	db           *gorm.DB
	broadcaster  broadcasting.Broadcaster
	dispatcher   eventspkg.Dispatcher
	queueManager *queue.QueueManager
	logger       logger.Logger
}

// NewNotificationService creates a new notification service
func NewNotificationService(db *gorm.DB, broadcaster broadcasting.Broadcaster, dispatcher eventspkg.Dispatcher, queueManager *queue.QueueManager, logger logger.Logger) NotificationServiceInterface {
	return &NotificationService{
		db:           db,
		broadcaster:  broadcaster,
		dispatcher:   dispatcher,
		queueManager: queueManager,
		logger:       logger,
	}
}

// Send sends a notification
func (s *NotificationService) Send(ctx context.Context, notification *models.Notification) error {
	// Save notification to database
	if err := s.db.WithContext(ctx).Create(notification).Error; err != nil {
		return fmt.Errorf("failed to save notification: %w", err)
	}

	// Broadcast in real-time
	if err := s.BroadcastNotification(ctx, notification); err != nil {
		s.logger.Error("Failed to broadcast notification",
			logger.String("notification_id", notification.ID),
			logger.ErrorField(err))
		// Don't fail the entire operation if broadcasting fails
	}

	// Dispatch notification sent event
	event := events.NewNotificationSentEvent(
		notification.ID,
		notification.UserID,
		notification.Title,
		notification.Message,
		string(notification.Type),
		notification.Data,
	)

	if err := s.dispatcher.Dispatch(ctx, event); err != nil {
		s.logger.Error("Failed to dispatch notification sent event",
			logger.String("notification_id", notification.ID),
			logger.ErrorField(err))
	}

	return nil
}

// SendToUser sends a notification to a specific user
func (s *NotificationService) SendToUser(ctx context.Context, userID, title, message string, notificationType models.NotificationType, data map[string]interface{}) error {
	notification := &models.Notification{
		UserID:  userID,
		Title:   title,
		Message: message,
		Type:    notificationType,
		Status:  models.NotificationStatusUnread,
		Data:    data,
	}

	return s.Send(ctx, notification)
}

// SendToUsers sends a notification to multiple users
func (s *NotificationService) SendToUsers(ctx context.Context, userIDs []string, title, message string, notificationType models.NotificationType, data map[string]interface{}) error {
	notifications := make([]*models.Notification, len(userIDs))

	for i, userID := range userIDs {
		notifications[i] = &models.Notification{
			UserID:  userID,
			Title:   title,
			Message: message,
			Type:    notificationType,
			Status:  models.NotificationStatusUnread,
			Data:    data,
		}
	}

	return s.BulkSend(ctx, notifications)
}

// SendFromTemplate sends a notification using a template
func (s *NotificationService) SendFromTemplate(ctx context.Context, templateName, userID string, variables map[string]interface{}) error {
	template, err := s.GetTemplate(ctx, templateName)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	// Replace variables in title and message
	title := s.replaceVariables(template.Title, variables)
	message := s.replaceVariables(template.Message, variables)
	actionURL := s.replaceVariables(template.ActionURL, variables)
	actionText := s.replaceVariables(template.ActionText, variables)

	notification := &models.Notification{
		UserID:     userID,
		Title:      title,
		Message:    message,
		Type:       template.Type,
		Status:     models.NotificationStatusUnread,
		Data:       variables,
		Channel:    template.Channel,
		ActionURL:  actionURL,
		ActionText: actionText,
		IconURL:    template.IconURL,
		Priority:   template.Priority,
	}

	return s.Send(ctx, notification)
}

// BulkSend sends multiple notifications
func (s *NotificationService) BulkSend(ctx context.Context, notifications []*models.Notification) error {
	// Save all notifications to database
	if err := s.db.WithContext(ctx).CreateInBatches(notifications, 100).Error; err != nil {
		return fmt.Errorf("failed to save notifications: %w", err)
	}

	// Broadcast each notification
	for _, notification := range notifications {
		if err := s.BroadcastNotification(ctx, notification); err != nil {
			s.logger.Error("Failed to broadcast notification",
				logger.String("notification_id", notification.ID),
				logger.ErrorField(err))
		}

		// Dispatch notification sent event
		event := events.NewNotificationSentEvent(
			notification.ID,
			notification.UserID,
			notification.Title,
			notification.Message,
			string(notification.Type),
			notification.Data,
		)

		if err := s.dispatcher.Dispatch(ctx, event); err != nil {
			s.logger.Error("Failed to dispatch notification sent event",
				logger.String("notification_id", notification.ID),
				logger.ErrorField(err))
		}
	}

	return nil
}

// BulkSendToUsers sends a notification to multiple users
func (s *NotificationService) BulkSendToUsers(ctx context.Context, userIDs []string, title, message string, notificationType models.NotificationType, data map[string]interface{}) error {
	return s.SendToUsers(ctx, userIDs, title, message, notificationType, data)
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID, userID string) error {
	var notification models.Notification

	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", notificationID, userID).First(&notification).Error
	if err != nil {
		return fmt.Errorf("failed to find notification: %w", err)
	}

	if notification.IsRead() {
		return nil // Already read
	}

	notification.MarkAsRead()

	if err := s.db.WithContext(ctx).Save(&notification).Error; err != nil {
		return fmt.Errorf("failed to update notification: %w", err)
	}

	// Broadcast notification read event
	readEvent := broadcasting.NewBaseBroadcastEvent(
		"notification.read",
		[]string{"private-user." + userID},
		map[string]interface{}{
			"notification_id": notificationID,
			"user_id":         userID,
			"read_at":         notification.ReadAt,
		},
	)

	if err := s.broadcaster.Broadcast(readEvent); err != nil {
		s.logger.Error("Failed to broadcast notification read event",
			logger.String("notification_id", notificationID),
			logger.ErrorField(err))
	}

	return nil
}

// MarkAsArchived marks a notification as archived
func (s *NotificationService) MarkAsArchived(ctx context.Context, notificationID, userID string) error {
	var notification models.Notification

	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", notificationID, userID).First(&notification).Error
	if err != nil {
		return fmt.Errorf("failed to find notification: %w", err)
	}

	notification.MarkAsArchived()

	if err := s.db.WithContext(ctx).Save(&notification).Error; err != nil {
		return fmt.Errorf("failed to update notification: %w", err)
	}

	// Broadcast notification archived event
	archivedEvent := broadcasting.NewBaseBroadcastEvent(
		"notification.archived",
		[]string{"private-user." + userID},
		map[string]interface{}{
			"notification_id": notificationID,
			"user_id":         userID,
			"archived_at":     notification.ArchivedAt,
		},
	)

	if err := s.broadcaster.Broadcast(archivedEvent); err != nil {
		s.logger.Error("Failed to broadcast notification archived event",
			logger.String("notification_id", notificationID),
			logger.ErrorField(err))
	}

	return nil
}

// MarkAllAsRead marks all notifications for a user as read
func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID string) error {
	now := time.Now()

	result := s.db.WithContext(ctx).Model(&models.Notification{}).
		Where("user_id = ? AND status = ?", userID, models.NotificationStatusUnread).
		Updates(map[string]interface{}{
			"status":  models.NotificationStatusRead,
			"read_at": now,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to mark all notifications as read: %w", result.Error)
	}

	// Broadcast all notifications read event
	allReadEvent := broadcasting.NewBaseBroadcastEvent(
		"notifications.all_read",
		[]string{"private-user." + userID},
		map[string]interface{}{
			"user_id":      userID,
			"marked_count": result.RowsAffected,
			"marked_at":    now,
		},
	)

	if err := s.broadcaster.Broadcast(allReadEvent); err != nil {
		s.logger.Error("Failed to broadcast all notifications read event",
			logger.String("user_id", userID),
			logger.ErrorField(err))
	}

	return nil
}

// Delete deletes a notification
func (s *NotificationService) Delete(ctx context.Context, notificationID, userID string) error {
	result := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", notificationID, userID).Delete(&models.Notification{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete notification: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("notification not found")
	}

	// Broadcast notification deleted event
	deletedEvent := broadcasting.NewBaseBroadcastEvent(
		"notification.deleted",
		[]string{"private-user." + userID},
		map[string]interface{}{
			"notification_id": notificationID,
			"user_id":         userID,
			"deleted_at":      time.Now(),
		},
	)

	if err := s.broadcaster.Broadcast(deletedEvent); err != nil {
		s.logger.Error("Failed to broadcast notification deleted event",
			logger.String("notification_id", notificationID),
			logger.ErrorField(err))
	}

	return nil
}

// GetUserNotifications retrieves notifications for a user
func (s *NotificationService) GetUserNotifications(ctx context.Context, userID string, limit, offset int) ([]*models.Notification, error) {
	var notifications []*models.Notification

	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get user notifications: %w", err)
	}

	return notifications, nil
}

// GetUnreadCount gets the count of unread notifications for a user
func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64

	err := s.db.WithContext(ctx).Model(&models.Notification{}).
		Where("user_id = ? AND status = ?", userID, models.NotificationStatusUnread).
		Count(&count).Error

	if err != nil {
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}

	return count, nil
}

// GetNotificationsByChannel retrieves notifications for a user by channel
func (s *NotificationService) GetNotificationsByChannel(ctx context.Context, userID, channel string, limit, offset int) ([]*models.Notification, error) {
	var notifications []*models.Notification

	err := s.db.WithContext(ctx).
		Where("user_id = ? AND channel = ?", userID, channel).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get notifications by channel: %w", err)
	}

	return notifications, nil
}

// CreateTemplate creates a new notification template
func (s *NotificationService) CreateTemplate(ctx context.Context, template *models.NotificationTemplate) error {
	if err := s.db.WithContext(ctx).Create(template).Error; err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	return nil
}

// UpdateTemplate updates a notification template
func (s *NotificationService) UpdateTemplate(ctx context.Context, template *models.NotificationTemplate) error {
	if err := s.db.WithContext(ctx).Save(template).Error; err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	return nil
}

// DeleteTemplate deletes a notification template
func (s *NotificationService) DeleteTemplate(ctx context.Context, templateID string) error {
	result := s.db.WithContext(ctx).Delete(&models.NotificationTemplate{}, "id = ?", templateID)

	if result.Error != nil {
		return fmt.Errorf("failed to delete template: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("template not found")
	}

	return nil
}

// GetTemplate retrieves a notification template by name
func (s *NotificationService) GetTemplate(ctx context.Context, name string) (*models.NotificationTemplate, error) {
	var template models.NotificationTemplate

	err := s.db.WithContext(ctx).Where("name = ? AND is_active = ?", name, true).First(&template).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	return &template, nil
}

// GetUserPreferences retrieves user notification preferences
func (s *NotificationService) GetUserPreferences(ctx context.Context, userID string) ([]*models.NotificationPreference, error) {
	var preferences []*models.NotificationPreference

	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&preferences).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	return preferences, nil
}

// UpdateUserPreference updates user notification preference
func (s *NotificationService) UpdateUserPreference(ctx context.Context, preference *models.NotificationPreference) error {
	if err := s.db.WithContext(ctx).Save(preference).Error; err != nil {
		return fmt.Errorf("failed to update user preference: %w", err)
	}

	return nil
}

// TrackDelivery tracks notification delivery
func (s *NotificationService) TrackDelivery(ctx context.Context, notificationID, channel, status string, metadata map[string]interface{}) error {
	delivery := &models.NotificationDelivery{
		NotificationID: notificationID,
		Channel:        channel,
		Status:         status,
		Metadata:       metadata,
	}

	if status == "delivered" {
		delivery.MarkAsDelivered()
	}

	if err := s.db.WithContext(ctx).Create(delivery).Error; err != nil {
		return fmt.Errorf("failed to track delivery: %w", err)
	}

	return nil
}

// GetDeliveryStatus retrieves delivery status for a notification
func (s *NotificationService) GetDeliveryStatus(ctx context.Context, notificationID string) ([]*models.NotificationDelivery, error) {
	var deliveries []*models.NotificationDelivery

	err := s.db.WithContext(ctx).Where("notification_id = ?", notificationID).Find(&deliveries).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery status: %w", err)
	}

	return deliveries, nil
}

// BroadcastNotification broadcasts a notification in real-time
func (s *NotificationService) BroadcastNotification(ctx context.Context, notification *models.Notification) error {
	broadcastEvent := broadcasting.NewBaseBroadcastEvent(
		"notification.received",
		notification.GetBroadcastChannels(),
		notification.ToMap(),
	)

	return s.broadcaster.Broadcast(broadcastEvent)
}

// BroadcastToChannel broadcasts data to a specific channel
func (s *NotificationService) BroadcastToChannel(ctx context.Context, channel string, data map[string]interface{}) error {
	broadcastEvent := broadcasting.NewBaseBroadcastEvent(
		"channel.message",
		[]string{channel},
		data,
	)

	return s.broadcaster.Broadcast(broadcastEvent)
}

// CleanupExpiredNotifications removes expired notifications
func (s *NotificationService) CleanupExpiredNotifications(ctx context.Context) (int64, error) {
	result := s.db.WithContext(ctx).Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Delete(&models.Notification{})

	if result.Error != nil {
		return 0, fmt.Errorf("failed to cleanup expired notifications: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// CleanupOldNotifications removes old notifications
func (s *NotificationService) CleanupOldNotifications(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)

	result := s.db.WithContext(ctx).Where("created_at < ?", cutoff).Delete(&models.Notification{})

	if result.Error != nil {
		return 0, fmt.Errorf("failed to cleanup old notifications: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// replaceVariables replaces template variables in a string
func (s *NotificationService) replaceVariables(template string, variables map[string]interface{}) string {
	result := template

	for key, value := range variables {
		placeholder := fmt.Sprintf("{{%s}}", key)
		replacement := fmt.Sprintf("%v", value)
		result = strings.ReplaceAll(result, placeholder, replacement)
	}

	return result
}
