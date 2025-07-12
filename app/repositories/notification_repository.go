package repositories

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// NotificationRepositoryInterface defines the interface for notification repository
type NotificationRepositoryInterface interface {
	BaseRepositoryInterface

	// Core CRUD operations
	CreateNotification(notification *models.Notification) error
	GetNotificationByID(id string) (*models.Notification, error)
	UpdateNotification(notification *models.Notification) error
	DeleteNotification(id string) error

	// Query operations
	GetNotifications(filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	GetNotificationsWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error)
	GetUserNotifications(userID string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	GetUnreadNotifications(userID string, page, perPage int) (*PaginationResult, error)
	GetReadNotifications(userID string, page, perPage int) (*PaginationResult, error)
	GetNotificationsByType(notificationType string, page, perPage int) (*PaginationResult, error)
	GetNotificationsByChannel(channel string, page, perPage int) (*PaginationResult, error)
	GetNotificationsByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error)

	// Read/Unread operations
	MarkAsRead(notificationID string, userID string) error
	MarkAsUnread(notificationID string, userID string) error
	MarkAllAsRead(userID string) error
	MarkAllAsUnread(userID string) error
	MarkMultipleAsRead(notificationIDs []string, userID string) error
	MarkMultipleAsUnread(notificationIDs []string, userID string) error

	// Count operations
	GetUnreadCount(userID string) (int64, error)
	GetReadCount(userID string) (int64, error)
	GetTotalCount(userID string) (int64, error)
	GetCountByType(userID string, notificationType string) (int64, error)
	GetCountByChannel(userID string, channel string) (int64, error)

	// Statistics and analytics
	GetNotificationStats(filters map[string]interface{}) (map[string]interface{}, error)
	GetUserNotificationStats(userID string) (map[string]interface{}, error)
	GetNotificationTypeStats() (map[string]int64, error)
	GetNotificationChannelStats() (map[string]int64, error)
	GetNotificationTrendStats(days int) ([]map[string]interface{}, error)

	// Batch operations
	CreateNotifications(notifications []models.Notification) error
	DeleteNotifications(notificationIDs []string) error
	MarkNotificationsAsRead(notificationIDs []string) error
	MarkNotificationsAsUnread(notificationIDs []string) error

	// Search operations
	SearchNotifications(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	SearchUserNotifications(userID string, query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error)

	// Cleanup operations
	CleanupOldNotifications(olderThan time.Time) (int64, error)
	CleanupReadNotifications(userID string, olderThan time.Time) (int64, error)
	CleanupNotificationsByType(notificationType string, olderThan time.Time) (int64, error)

	// Advanced queries
	GetRecentNotifications(userID string, limit int) ([]models.Notification, error)
	GetNotificationsByPriority(priority string, page, perPage int) (*PaginationResult, error)
	GetScheduledNotifications() ([]models.Notification, error)
	GetFailedNotifications() ([]models.Notification, error)

	// Delivery tracking
	MarkAsDelivered(notificationID string, channel string) error
	MarkAsFailed(notificationID string, channel string, reason string) error
	GetDeliveryStats(notificationID string) (map[string]interface{}, error)

	// User preferences
	GetUserNotificationPreferences(userID string) (map[string]interface{}, error)
	UpdateUserNotificationPreferences(userID string, preferences map[string]interface{}) error
}

// NotificationRepository implements the notification repository interface
type NotificationRepository struct {
	*BaseRepository
}

// NewNotificationRepository creates a new notification repository instance
func NewNotificationRepository(db *database.Database) NotificationRepositoryInterface {
	return &NotificationRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// CreateNotification creates a new notification
func (r *NotificationRepository) CreateNotification(notification *models.Notification) error {
	return r.Create(notification)
}

// GetNotificationByID retrieves a notification by ID
func (r *NotificationRepository) GetNotificationByID(id string) (*models.Notification, error) {
	var notification models.Notification
	err := r.GetDB().Preload("User").Where("id = ?", id).First(&notification).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// UpdateNotification updates an existing notification
func (r *NotificationRepository) UpdateNotification(notification *models.Notification) error {
	return r.Update(notification)
}

// DeleteNotification deletes a notification by ID
func (r *NotificationRepository) DeleteNotification(id string) error {
	return r.Delete(id)
}

// GetNotifications retrieves notifications with filters and pagination
func (r *NotificationRepository) GetNotifications(filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.Notification{}).Preload("User")

	// Apply filters
	query = r.applyFilters(query, filters)

	// Order by created_at descending
	query = query.Order("created_at DESC")

	var notifications []models.Notification

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Find(&notifications).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        notifications,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// GetNotificationsWithCursor retrieves notifications with cursor-based pagination
func (r *NotificationRepository) GetNotificationsWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.Notification{}).Preload("User")

	// Apply filters
	query = r.applyFilters(query, filters)

	// Apply cursor
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Order and limit
	query = query.Order("id ASC").Limit(limit + 1)

	var notifications []models.Notification
	if err := query.Find(&notifications).Error; err != nil {
		return nil, err
	}

	hasMore := len(notifications) > limit
	if hasMore {
		notifications = notifications[:limit]
	}

	var nextCursor *string
	if hasMore && len(notifications) > 0 {
		nextCursor = &notifications[len(notifications)-1].ID
	}

	return &CursorPaginationResult{
		Data:       notifications,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetUserNotifications retrieves notifications for a specific user
func (r *NotificationRepository) GetUserNotifications(userID string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	if filters == nil {
		filters = make(map[string]interface{})
	}
	filters["user_id"] = userID
	return r.GetNotifications(filters, page, perPage)
}

// GetUnreadNotifications retrieves unread notifications for a user
func (r *NotificationRepository) GetUnreadNotifications(userID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"user_id": userID,
		"is_read": false,
	}
	return r.GetNotifications(filters, page, perPage)
}

// GetReadNotifications retrieves read notifications for a user
func (r *NotificationRepository) GetReadNotifications(userID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"user_id": userID,
		"is_read": true,
	}
	return r.GetNotifications(filters, page, perPage)
}

// GetNotificationsByType retrieves notifications by type
func (r *NotificationRepository) GetNotificationsByType(notificationType string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"type": notificationType,
	}
	return r.GetNotifications(filters, page, perPage)
}

// GetNotificationsByChannel retrieves notifications by channel
func (r *NotificationRepository) GetNotificationsByChannel(channel string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"channel": channel,
	}
	return r.GetNotifications(filters, page, perPage)
}

// GetNotificationsByDateRange retrieves notifications within a date range
func (r *NotificationRepository) GetNotificationsByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"date_from": from,
		"date_to":   to,
	}
	return r.GetNotifications(filters, page, perPage)
}

// MarkAsRead marks a notification as read
func (r *NotificationRepository) MarkAsRead(notificationID string, userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	now := time.Now()
	return db.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// MarkAsUnread marks a notification as unread
func (r *NotificationRepository) MarkAsUnread(notificationID string, userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Updates(map[string]interface{}{
			"is_read": false,
			"read_at": nil,
		}).Error
}

// MarkAllAsRead marks all notifications as read for a user
func (r *NotificationRepository) MarkAllAsRead(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	now := time.Now()
	return db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// MarkAllAsUnread marks all notifications as unread for a user
func (r *NotificationRepository) MarkAllAsUnread(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = true", userID).
		Updates(map[string]interface{}{
			"is_read": false,
			"read_at": nil,
		}).Error
}

// MarkMultipleAsRead marks multiple notifications as read
func (r *NotificationRepository) MarkMultipleAsRead(notificationIDs []string, userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	now := time.Now()
	return db.Model(&models.Notification{}).
		Where("id IN ? AND user_id = ?", notificationIDs, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// MarkMultipleAsUnread marks multiple notifications as unread
func (r *NotificationRepository) MarkMultipleAsUnread(notificationIDs []string, userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Notification{}).
		Where("id IN ? AND user_id = ?", notificationIDs, userID).
		Updates(map[string]interface{}{
			"is_read": false,
			"read_at": nil,
		}).Error
}

// GetUnreadCount retrieves the count of unread notifications for a user
func (r *NotificationRepository) GetUnreadCount(userID string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Count(&count).Error
	return count, err
}

// GetReadCount retrieves the count of read notifications for a user
func (r *NotificationRepository) GetReadCount(userID string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = true", userID).
		Count(&count).Error
	return count, err
}

// GetTotalCount retrieves the total count of notifications for a user
func (r *NotificationRepository) GetTotalCount(userID string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

// GetCountByType retrieves the count of notifications by type for a user
func (r *NotificationRepository) GetCountByType(userID string, notificationType string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND type = ?", userID, notificationType).
		Count(&count).Error
	return count, err
}

// GetCountByChannel retrieves the count of notifications by channel for a user
func (r *NotificationRepository) GetCountByChannel(userID string, channel string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND channel = ?", userID, channel).
		Count(&count).Error
	return count, err
}

// GetNotificationStats retrieves notification statistics
func (r *NotificationRepository) GetNotificationStats(filters map[string]interface{}) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.Notification{})
	query = r.applyFilters(query, filters)

	var stats struct {
		Total  int64 `json:"total"`
		Read   int64 `json:"read"`
		Unread int64 `json:"unread"`
	}

	// Get total count
	if err := query.Count(&stats.Total).Error; err != nil {
		return nil, err
	}

	// Get read count
	if err := query.Where("is_read = true").Count(&stats.Read).Error; err != nil {
		return nil, err
	}

	// Get unread count
	if err := query.Where("is_read = false").Count(&stats.Unread).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total":  stats.Total,
		"read":   stats.Read,
		"unread": stats.Unread,
	}, nil
}

// GetUserNotificationStats retrieves notification statistics for a specific user
func (r *NotificationRepository) GetUserNotificationStats(userID string) (map[string]interface{}, error) {
	filters := map[string]interface{}{
		"user_id": userID,
	}
	return r.GetNotificationStats(filters)
}

// GetNotificationTypeStats retrieves notification statistics by type
func (r *NotificationRepository) GetNotificationTypeStats() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Type  string `json:"type"`
		Count int64  `json:"count"`
	}

	err := db.Model(&models.Notification{}).
		Select("type, COUNT(*) as count").
		Group("type").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int64)
	for _, result := range results {
		stats[result.Type] = result.Count
	}
	return stats, nil
}

// GetNotificationChannelStats retrieves notification statistics by channel
func (r *NotificationRepository) GetNotificationChannelStats() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Channel string `json:"channel"`
		Count   int64  `json:"count"`
	}

	err := db.Model(&models.Notification{}).
		Select("channel, COUNT(*) as count").
		Group("channel").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int64)
	for _, result := range results {
		stats[result.Channel] = result.Count
	}
	return stats, nil
}

// GetNotificationTrendStats retrieves notification trend statistics
func (r *NotificationRepository) GetNotificationTrendStats(days int) ([]map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}

	err := db.Model(&models.Notification{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -days)).
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	trends := make([]map[string]interface{}, len(results))
	for i, result := range results {
		trends[i] = map[string]interface{}{
			"date":  result.Date,
			"count": result.Count,
		}
	}
	return trends, nil
}

// CreateNotifications creates multiple notifications in a batch
func (r *NotificationRepository) CreateNotifications(notifications []models.Notification) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.CreateInBatches(notifications, 100).Error
}

// DeleteNotifications deletes multiple notifications
func (r *NotificationRepository) DeleteNotifications(notificationIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("id IN ?", notificationIDs).Delete(&models.Notification{}).Error
}

// MarkNotificationsAsRead marks multiple notifications as read
func (r *NotificationRepository) MarkNotificationsAsRead(notificationIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	now := time.Now()
	return db.Model(&models.Notification{}).
		Where("id IN ?", notificationIDs).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// MarkNotificationsAsUnread marks multiple notifications as unread
func (r *NotificationRepository) MarkNotificationsAsUnread(notificationIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Notification{}).
		Where("id IN ?", notificationIDs).
		Updates(map[string]interface{}{
			"is_read": false,
			"read_at": nil,
		}).Error
}

// SearchNotifications searches notifications by title or content
func (r *NotificationRepository) SearchNotifications(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	dbQuery := db.Model(&models.Notification{}).Preload("User")

	// Apply search query
	if query != "" {
		dbQuery = dbQuery.Where("title ILIKE ? OR content ILIKE ? OR data::text ILIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%")
	}

	// Apply filters
	dbQuery = r.applyFilters(dbQuery, filters)

	// Order by created_at descending
	dbQuery = dbQuery.Order("created_at DESC")

	var notifications []models.Notification

	// Get total count
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := dbQuery.Offset(offset).Limit(perPage).Find(&notifications).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        notifications,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// SearchUserNotifications searches notifications for a specific user
func (r *NotificationRepository) SearchUserNotifications(userID string, query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	if filters == nil {
		filters = make(map[string]interface{})
	}
	filters["user_id"] = userID
	return r.SearchNotifications(query, filters, page, perPage)
}

// CleanupOldNotifications removes notifications older than the specified time
func (r *NotificationRepository) CleanupOldNotifications(olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("created_at < ?", olderThan).Delete(&models.Notification{})
	return result.RowsAffected, result.Error
}

// CleanupReadNotifications removes read notifications older than the specified time for a user
func (r *NotificationRepository) CleanupReadNotifications(userID string, olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("user_id = ? AND is_read = true AND created_at < ?", userID, olderThan).Delete(&models.Notification{})
	return result.RowsAffected, result.Error
}

// CleanupNotificationsByType removes notifications by type older than the specified time
func (r *NotificationRepository) CleanupNotificationsByType(notificationType string, olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("type = ? AND created_at < ?", notificationType, olderThan).Delete(&models.Notification{})
	return result.RowsAffected, result.Error
}

// GetRecentNotifications retrieves recent notifications for a user
func (r *NotificationRepository) GetRecentNotifications(userID string, limit int) ([]models.Notification, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var notifications []models.Notification
	err := db.Preload("User").Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Find(&notifications).Error
	return notifications, err
}

// GetNotificationsByPriority retrieves notifications by priority
func (r *NotificationRepository) GetNotificationsByPriority(priority string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"priority": priority,
	}
	return r.GetNotifications(filters, page, perPage)
}

// GetScheduledNotifications retrieves scheduled notifications
func (r *NotificationRepository) GetScheduledNotifications() ([]models.Notification, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	// For now, return notifications that haven't been delivered yet
	// TODO: In a real implementation, you'd have a scheduled_at field or use a job queue
	var notifications []models.Notification
	err := db.Where("created_at > ?", time.Now().Add(-24*time.Hour)).Find(&notifications).Error
	return notifications, err
}

// GetFailedNotifications retrieves failed notifications
func (r *NotificationRepository) GetFailedNotifications() ([]models.Notification, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	// Get notifications that have failed deliveries
	var notifications []models.Notification
	err := db.Joins("JOIN notification_deliveries ON notifications.id = notification_deliveries.notification_id").
		Where("notification_deliveries.status = ?", "failed").
		Find(&notifications).Error
	return notifications, err
}

// MarkAsDelivered marks a notification as delivered for a specific channel
func (r *NotificationRepository) MarkAsDelivered(notificationID string, channel string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Create or update delivery record
	delivery := models.NotificationDelivery{
		NotificationID: notificationID,
		Channel:        channel,
		Status:         "delivered",
	}
	delivery.MarkAsDelivered()

	return db.Save(&delivery).Error
}

// MarkAsFailed marks a notification as failed for a specific channel
func (r *NotificationRepository) MarkAsFailed(notificationID string, channel string, reason string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Create or update delivery record
	delivery := models.NotificationDelivery{
		NotificationID: notificationID,
		Channel:        channel,
		Status:         "failed",
		Error:          reason,
	}

	// Create a dummy error for the MarkAsFailed method
	err := fmt.Errorf("%s", reason)
	delivery.MarkAsFailed(err)

	return db.Save(&delivery).Error
}

// GetDeliveryStats retrieves delivery statistics for a notification
func (r *NotificationRepository) GetDeliveryStats(notificationID string) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var notification models.Notification
	err := db.Where("id = ?", notificationID).First(&notification).Error
	if err != nil {
		return nil, err
	}

	// Get delivery information from NotificationDelivery table
	var deliveries []models.NotificationDelivery
	err = db.Where("notification_id = ?", notificationID).Find(&deliveries).Error
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"id":         notification.ID,
		"created_at": notification.CreatedAt,
		"channel":    notification.Channel,
		"is_read":    notification.IsRead(),
		"read_at":    notification.ReadAt,
		"status":     notification.Status,
		"deliveries": deliveries,
	}

	return stats, nil
}

// GetUserNotificationPreferences retrieves notification preferences for a user
func (r *NotificationRepository) GetUserNotificationPreferences(userID string) (map[string]interface{}, error) {
	// This would typically involve a separate user_notification_preferences table
	// For now, return a placeholder
	return map[string]interface{}{
		"user_id": userID,
		"email":   true,
		"push":    true,
		"sms":     false,
	}, nil
}

// UpdateUserNotificationPreferences updates notification preferences for a user
func (r *NotificationRepository) UpdateUserNotificationPreferences(userID string, preferences map[string]interface{}) error {
	// This would typically involve a separate user_notification_preferences table
	// For now, return nil (no-op)
	return nil
}

// applyFilters applies filters to the query
func (r *NotificationRepository) applyFilters(query *gorm.DB, filters map[string]interface{}) *gorm.DB {
	for key, value := range filters {
		switch key {
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "type":
			query = query.Where("type = ?", value)
		case "channel":
			query = query.Where("channel = ?", value)
		case "priority":
			query = query.Where("priority = ?", value)
		case "is_read":
			query = query.Where("is_read = ?", value)
		case "date_from":
			query = query.Where("created_at >= ?", value)
		case "date_to":
			query = query.Where("created_at <= ?", value)
		case "scheduled":
			// For now, treat all notifications as potentially scheduled
			// TODO: In a real implementation, you'd have a scheduled_at field
			continue
		case "failed":
			if value.(bool) {
				// Join with delivery table to check for failures
				query = query.Joins("JOIN notification_deliveries ON notifications.id = notification_deliveries.notification_id").
					Where("notification_deliveries.status = ?", "failed")
			}
		}
	}
	return query
}
