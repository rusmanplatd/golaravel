package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// ActivityLogResource represents an activity log API resource
type ActivityLogResource struct {
	*resources.BaseJsonResource
}

// NewActivityLogResource creates a new activity log resource
func NewActivityLogResource(activityLog *models.ActivityLog) *ActivityLogResource {
	return &ActivityLogResource{
		BaseJsonResource: resources.NewJsonResource(activityLog),
	}
}

// ToArray converts the activity log resource to an array
func (alr *ActivityLogResource) ToArray(ctx *gin.Context) map[string]interface{} {
	activityLog, ok := alr.GetResource().(*models.ActivityLog)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":           activityLog.ID,
		"log_name":     activityLog.LogName,
		"description":  activityLog.Description,
		"subject_type": activityLog.SubjectType,
		"subject_id":   activityLog.SubjectID,
		"causer_type":  activityLog.CauserType,
		"causer_id":    activityLog.CauserID,
		"properties":   activityLog.Properties,
		"event":        activityLog.Event,
		"batch_id":     activityLog.BatchID,
		"created_at":   activityLog.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":   activityLog.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"causer":  alr.whenLoaded("causer", alr.getCauser(ctx, activityLog)),
		"subject": alr.whenLoaded("subject", alr.getSubject(ctx, activityLog)),

		// Admin-only attributes
		"created_by": alr.whenAdmin(ctx, activityLog.CreatedBy),
		"updated_by": alr.whenAdmin(ctx, activityLog.UpdatedBy),
		"deleted_at": alr.whenAdmin(ctx, alr.formatDate(activityLog.DeletedAt)),
		"deleted_by": alr.whenAdmin(ctx, activityLog.DeletedBy),
	}
}

// With adds additional data to the resource
func (alr *ActivityLogResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "activity_log",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (alr *ActivityLogResource) formatDate(date interface{}) interface{} {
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
func (alr *ActivityLogResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (alr *ActivityLogResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getCauser gets the causer of the activity
func (alr *ActivityLogResource) getCauser(ctx *gin.Context, activityLog *models.ActivityLog) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getSubject gets the subject of the activity
func (alr *ActivityLogResource) getSubject(ctx *gin.Context, activityLog *models.ActivityLog) interface{} {
	// This would typically be loaded from the database
	return nil
}

// ActivityLogCollection represents a collection of activity log resources
type ActivityLogCollection struct {
	*resources.BaseResourceCollection
}

// NewActivityLogCollection creates a new activity log collection
func NewActivityLogCollection(activityLogs []*models.ActivityLog) *ActivityLogCollection {
	return &ActivityLogCollection{
		BaseResourceCollection: resources.NewResourceCollection(activityLogs),
	}
}

// CollectResource processes each activity log in the collection
func (alc *ActivityLogCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if activityLog, ok := resource.(*models.ActivityLog); ok {
		return NewActivityLogResource(activityLog)
	}
	return resources.NewJsonResource(resource)
}

// ActivityLogPaginatedCollection represents a paginated collection of activity log resources
type ActivityLogPaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewActivityLogPaginatedCollection creates a new paginated activity log collection
func NewActivityLogPaginatedCollection(activityLogs []*models.ActivityLog, pagination *resources.PaginationMeta) *ActivityLogPaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(activityLogs, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if activityLog, ok := resource.(*models.ActivityLog); ok {
			return NewActivityLogResource(activityLog)
		}
		return resources.NewJsonResource(resource)
	})

	return &ActivityLogPaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// PublicActivityLogResource represents a public activity log resource (limited data)
type PublicActivityLogResource struct {
	*resources.BaseJsonResource
}

// NewPublicActivityLogResource creates a new public activity log resource
func NewPublicActivityLogResource(activityLog *models.ActivityLog) *PublicActivityLogResource {
	return &PublicActivityLogResource{
		BaseJsonResource: resources.NewJsonResource(activityLog),
	}
}

// ToArray converts the public activity log resource to an array
func (palr *PublicActivityLogResource) ToArray(ctx *gin.Context) map[string]interface{} {
	activityLog, ok := palr.GetResource().(*models.ActivityLog)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":          activityLog.ID,
		"description": activityLog.Description,
		"event":       activityLog.Event,
		"created_at":  activityLog.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Factory functions for easy resource creation

// MakeActivityLogResource creates an activity log resource
func MakeActivityLogResource(activityLog *models.ActivityLog) resources.JsonResource {
	return NewActivityLogResource(activityLog)
}

// MakePublicActivityLogResource creates a public activity log resource
func MakePublicActivityLogResource(activityLog *models.ActivityLog) resources.JsonResource {
	return NewPublicActivityLogResource(activityLog)
}

// MakeActivityLogCollection creates an activity log collection
func MakeActivityLogCollection(activityLogs []*models.ActivityLog) resources.ResourceCollection {
	return NewActivityLogCollection(activityLogs)
}

// MakeActivityLogPaginatedCollection creates a paginated activity log collection
func MakeActivityLogPaginatedCollection(activityLogs []*models.ActivityLog, pagination *resources.PaginationMeta) *ActivityLogPaginatedCollection {
	return NewActivityLogPaginatedCollection(activityLogs, pagination)
}
