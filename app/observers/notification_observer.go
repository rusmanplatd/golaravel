package observers

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// NotificationObserver handles notification model events
type NotificationObserver struct {
	*BaseObserver
}

// NewNotificationObserver creates a new notification observer
func NewNotificationObserver(db *gorm.DB) *NotificationObserver {
	return &NotificationObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// BeforeCreate is called before creating a notification
func (o *NotificationObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	if notification.ID == "" {
		notification.ID = ulid.Make().String()
	}

	now := time.Now()
	notification.CreatedAt = now
	notification.UpdatedAt = now

	return nil
}

// AfterCreate is called after creating a notification
func (o *NotificationObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	o.LogActivity(notification, "created", fmt.Sprintf("Notification created: %s", notification.Title), map[string]interface{}{
		"notification_id": notification.ID,
		"title":           notification.Title,
		"type":            notification.Type,
		"recipient_id":    notification.UserID,
	})

	return nil
}

// BeforeUpdate is called before updating a notification
func (o *NotificationObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	notification.UpdatedAt = time.Now()
	return nil
}

// AfterUpdate is called after updating a notification
func (o *NotificationObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	o.LogActivity(notification, "updated", fmt.Sprintf("Notification updated: %s", notification.Title), map[string]interface{}{
		"notification_id": notification.ID,
		"title":           notification.Title,
	})

	return nil
}

// BeforeDelete is called before deleting a notification
func (o *NotificationObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	o.LogActivity(notification, "deleting", fmt.Sprintf("Notification being deleted: %s", notification.Title), map[string]interface{}{
		"notification_id": notification.ID,
		"title":           notification.Title,
	})

	return nil
}

// AfterDelete is called after deleting a notification
func (o *NotificationObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	notification, ok := model.(*models.Notification)
	if !ok {
		return fmt.Errorf("expected *models.Notification, got %T", model)
	}

	o.LogActivity(notification, "deleted", fmt.Sprintf("Notification deleted: %s", notification.Title), map[string]interface{}{
		"notification_id": notification.ID,
		"title":           notification.Title,
	})

	return nil
}
