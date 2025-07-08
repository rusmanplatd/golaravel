package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// NotificationResource represents a notification API resource
type NotificationResource struct {
	*resources.BaseJsonResource
}

// NewNotificationResource creates a new notification resource
func NewNotificationResource(notification *models.Notification) *NotificationResource {
	return &NotificationResource{
		BaseJsonResource: resources.NewJsonResource(notification),
	}
}

// ToArray converts the notification resource to an array
func (nr *NotificationResource) ToArray(ctx *gin.Context) map[string]interface{} {
	notification, ok := nr.GetResource().(*models.Notification)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":           notification.ID,
		"type":         notification.Type,
		"status":       notification.Status,
		"user_id":      notification.UserID,
		"title":        notification.Title,
		"message":      notification.Message,
		"data":         notification.Data,
		"channel":      notification.Channel,
		"priority":     notification.Priority,
		"action_url":   notification.ActionURL,
		"action_text":  notification.ActionText,
		"icon_url":     notification.IconURL,
		"expires_at":   nr.formatDate(notification.ExpiresAt),
		"is_read":      notification.IsRead(),
		"is_expired":   notification.IsExpired(),
		"read_at":      nr.formatDate(notification.ReadAt),
		"archived_at":  nr.formatDate(notification.ArchivedAt),
		"related_type": notification.RelatedType,
		"related_id":   notification.RelatedID,
		"created_at":   notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":   notification.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"user":       nr.whenLoaded("user", nr.getUser(ctx, notification)),
		"deliveries": nr.whenLoaded("deliveries", nr.getDeliveries(ctx, notification)),
		"template":   nr.whenLoaded("template", nr.getTemplate(ctx, notification)),

		// Admin-only attributes
		"created_by": nr.whenAdmin(ctx, notification.CreatedBy),
		"updated_by": nr.whenAdmin(ctx, notification.UpdatedBy),
		"deleted_at": nr.whenAdmin(ctx, nr.formatDate(notification.DeletedAt)),
		"deleted_by": nr.whenAdmin(ctx, notification.DeletedBy),
	}
}

// With adds additional data to the resource
func (nr *NotificationResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "notification",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (nr *NotificationResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (nr *NotificationResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (nr *NotificationResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getUser gets notification user
func (nr *NotificationResource) getUser(ctx *gin.Context, notification *models.Notification) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getDeliveries gets notification deliveries
func (nr *NotificationResource) getDeliveries(ctx *gin.Context, notification *models.Notification) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getTemplate gets notification template
func (nr *NotificationResource) getTemplate(ctx *gin.Context, notification *models.Notification) interface{} {
	// This would typically be loaded from the database
	return nil
}

// NotificationCollection represents a collection of notification resources
type NotificationCollection struct {
	*resources.BaseResourceCollection
}

// NewNotificationCollection creates a new notification collection
func NewNotificationCollection(notifications []*models.Notification) *NotificationCollection {
	return &NotificationCollection{
		BaseResourceCollection: resources.NewResourceCollection(notifications),
	}
}

// CollectResource processes each notification in the collection
func (nc *NotificationCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if notification, ok := resource.(*models.Notification); ok {
		return NewNotificationResource(notification)
	}
	return resources.NewJsonResource(resource)
}

// NotificationPaginatedCollection represents a paginated collection of notification resources
type NotificationPaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewNotificationPaginatedCollection creates a new paginated notification collection
func NewNotificationPaginatedCollection(notifications []*models.Notification, pagination *resources.PaginationMeta) *NotificationPaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(notifications, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if notification, ok := resource.(*models.Notification); ok {
			return NewNotificationResource(notification)
		}
		return resources.NewJsonResource(resource)
	})

	return &NotificationPaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// PublicNotificationResource represents a public notification resource (limited data)
type PublicNotificationResource struct {
	*resources.BaseJsonResource
}

// NewPublicNotificationResource creates a new public notification resource
func NewPublicNotificationResource(notification *models.Notification) *PublicNotificationResource {
	return &PublicNotificationResource{
		BaseJsonResource: resources.NewJsonResource(notification),
	}
}

// ToArray converts the public notification resource to an array
func (pnr *PublicNotificationResource) ToArray(ctx *gin.Context) map[string]interface{} {
	notification, ok := pnr.GetResource().(*models.Notification)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":         notification.ID,
		"title":      notification.Title,
		"message":    notification.Message,
		"priority":   notification.Priority,
		"type":       notification.Type,
		"icon_url":   notification.IconURL,
		"is_read":    notification.IsRead(),
		"created_at": notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// NotificationDeliveryResource represents a notification delivery resource
type NotificationDeliveryResource struct {
	*resources.BaseJsonResource
}

// NewNotificationDeliveryResource creates a new notification delivery resource
func NewNotificationDeliveryResource(delivery *models.NotificationDelivery) *NotificationDeliveryResource {
	return &NotificationDeliveryResource{
		BaseJsonResource: resources.NewJsonResource(delivery),
	}
}

// ToArray converts the notification delivery resource to an array
func (ndr *NotificationDeliveryResource) ToArray(ctx *gin.Context) map[string]interface{} {
	delivery, ok := ndr.GetResource().(*models.NotificationDelivery)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":              delivery.ID,
		"notification_id": delivery.NotificationID,
		"channel":         delivery.Channel,
		"status":          delivery.Status,
		"delivered_at":    ndr.formatDate(delivery.DeliveredAt),
		"failed_at":       ndr.formatDate(delivery.FailedAt),
		"attempts":        delivery.Attempts,
		"max_attempts":    delivery.MaxAttempts,
		"next_attempt_at": ndr.formatDate(delivery.NextAttemptAt),
		"error":           delivery.Error,
		"metadata":        delivery.Metadata,
		"can_retry":       delivery.CanRetry(),
		"created_at":      delivery.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":      delivery.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"notification": ndr.whenLoaded("notification", ndr.getNotification(ctx, delivery)),
	}
}

// formatDate formats a date pointer
func (ndr *NotificationDeliveryResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (ndr *NotificationDeliveryResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// getNotification gets the notification
func (ndr *NotificationDeliveryResource) getNotification(ctx *gin.Context, delivery *models.NotificationDelivery) interface{} {
	// This would typically be loaded from the database
	return nil
}

// Factory functions for easy resource creation

// MakeNotificationResource creates a notification resource
func MakeNotificationResource(notification *models.Notification) resources.JsonResource {
	return NewNotificationResource(notification)
}

// MakePublicNotificationResource creates a public notification resource
func MakePublicNotificationResource(notification *models.Notification) resources.JsonResource {
	return NewPublicNotificationResource(notification)
}

// MakeNotificationDeliveryResource creates a notification delivery resource
func MakeNotificationDeliveryResource(delivery *models.NotificationDelivery) resources.JsonResource {
	return NewNotificationDeliveryResource(delivery)
}

// MakeNotificationCollection creates a notification collection
func MakeNotificationCollection(notifications []*models.Notification) resources.ResourceCollection {
	return NewNotificationCollection(notifications)
}

// MakeNotificationPaginatedCollection creates a paginated notification collection
func MakeNotificationPaginatedCollection(notifications []*models.Notification, pagination *resources.PaginationMeta) *NotificationPaginatedCollection {
	return NewNotificationPaginatedCollection(notifications, pagination)
}
