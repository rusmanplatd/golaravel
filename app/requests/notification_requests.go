package requests

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateNotificationRequest handles validation for creating notifications
type CreateNotificationRequest struct {
	UserID      string                 `json:"user_id" validate:"required,min=26,max=26"`
	Title       string                 `json:"title" validate:"required,min=1,max=255"`
	Message     string                 `json:"message" validate:"required,min=1,max=1000"`
	Type        string                 `json:"type" validate:"required,oneof=info success warning error system"`
	Channel     string                 `json:"channel,omitempty" validate:"max=50"`
	ActionURL   string                 `json:"action_url,omitempty" validate:"omitempty,url"`
	ActionText  string                 `json:"action_text,omitempty" validate:"max=50"`
	IconURL     string                 `json:"icon_url,omitempty" validate:"omitempty,url"`
	Priority    int                    `json:"priority,omitempty" validate:"min=0,max=10"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	RelatedType string                 `json:"related_type,omitempty" validate:"max=100"`
	RelatedID   string                 `json:"related_id,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *CreateNotificationRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate expiration date is in the future
	if r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration date must be in the future")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *CreateNotificationRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":      "required|exists:users,id",
		"title":        "required|min:1|max:255",
		"message":      "required|min:1|max:1000",
		"type":         "required|in:info,success,warning,error,system",
		"channel":      "max:50",
		"action_url":   "nullable|url",
		"action_text":  "max:50",
		"icon_url":     "nullable|url",
		"priority":     "min:0|max:10",
		"expires_at":   "nullable|date|after:now",
		"related_type": "max:100",
		"related_id":   "nullable|exists:related_table,id",
	}
}

// Messages returns custom validation messages
func (r *CreateNotificationRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required":  "The user ID field is required.",
		"user_id.exists":    "The selected user is invalid.",
		"title.required":    "The title field is required.",
		"title.min":         "The title must be at least 1 character.",
		"title.max":         "The title may not be greater than 255 characters.",
		"message.required":  "The message field is required.",
		"message.min":       "The message must be at least 1 character.",
		"message.max":       "The message may not be greater than 1000 characters.",
		"type.required":     "The type field is required.",
		"type.in":           "The type must be one of: info, success, warning, error, system.",
		"channel.max":       "The channel may not be greater than 50 characters.",
		"action_url.url":    "The action URL must be a valid URL.",
		"action_text.max":   "The action text may not be greater than 50 characters.",
		"icon_url.url":      "The icon URL must be a valid URL.",
		"priority.min":      "The priority must be at least 0.",
		"priority.max":      "The priority may not be greater than 10.",
		"expires_at.date":   "The expires at must be a valid date.",
		"expires_at.after":  "The expires at must be a date after now.",
		"related_type.max":  "The related type may not be greater than 100 characters.",
		"related_id.exists": "The selected related ID is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateNotificationRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-notifications' permission can create notifications
	return true // This would check for permission in real implementation
}

// UpdateNotificationRequest handles validation for updating notifications
type UpdateNotificationRequest struct {
	Title       string                 `json:"title" validate:"required,min=1,max=255"`
	Message     string                 `json:"message" validate:"required,min=1,max=1000"`
	Type        string                 `json:"type" validate:"required,oneof=info success warning error system"`
	Channel     string                 `json:"channel,omitempty" validate:"max=50"`
	ActionURL   string                 `json:"action_url,omitempty" validate:"omitempty,url"`
	ActionText  string                 `json:"action_text,omitempty" validate:"max=50"`
	IconURL     string                 `json:"icon_url,omitempty" validate:"omitempty,url"`
	Priority    int                    `json:"priority,omitempty" validate:"min=0,max=10"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	RelatedType string                 `json:"related_type,omitempty" validate:"max=100"`
	RelatedID   string                 `json:"related_id,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *UpdateNotificationRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate expiration date is in the future
	if r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration date must be in the future")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UpdateNotificationRequest) Rules() map[string]string {
	return map[string]string{
		"title":        "required|min:1|max:255",
		"message":      "required|min:1|max:1000",
		"type":         "required|in:info,success,warning,error,system",
		"channel":      "max:50",
		"action_url":   "nullable|url",
		"action_text":  "max:50",
		"icon_url":     "nullable|url",
		"priority":     "min:0|max:10",
		"expires_at":   "nullable|date|after:now",
		"related_type": "max:100",
		"related_id":   "nullable|exists:related_table,id",
	}
}

// Messages returns custom validation messages
func (r *UpdateNotificationRequest) Messages() map[string]string {
	return map[string]string{
		"title.required":    "The title field is required.",
		"title.min":         "The title must be at least 1 character.",
		"title.max":         "The title may not be greater than 255 characters.",
		"message.required":  "The message field is required.",
		"message.min":       "The message must be at least 1 character.",
		"message.max":       "The message may not be greater than 1000 characters.",
		"type.required":     "The type field is required.",
		"type.in":           "The type must be one of: info, success, warning, error, system.",
		"channel.max":       "The channel may not be greater than 50 characters.",
		"action_url.url":    "The action URL must be a valid URL.",
		"action_text.max":   "The action text may not be greater than 50 characters.",
		"icon_url.url":      "The icon URL must be a valid URL.",
		"priority.min":      "The priority must be at least 0.",
		"priority.max":      "The priority may not be greater than 10.",
		"expires_at.date":   "The expires at must be a valid date.",
		"expires_at.after":  "The expires at must be a date after now.",
		"related_type.max":  "The related type may not be greater than 100 characters.",
		"related_id.exists": "The selected related ID is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdateNotificationRequest) Authorize(c *gin.Context) bool {
	// Only users with 'update-notifications' permission can update notifications
	return true // This would check for permission in real implementation
}

// BulkNotificationRequest handles validation for creating bulk notifications
type BulkNotificationRequest struct {
	UserIDs     []string               `json:"user_ids" validate:"required,min=1,dive,min=26,max=26"`
	Title       string                 `json:"title" validate:"required,min=1,max=255"`
	Message     string                 `json:"message" validate:"required,min=1,max=1000"`
	Type        string                 `json:"type" validate:"required,oneof=info success warning error system"`
	Channel     string                 `json:"channel,omitempty" validate:"max=50"`
	ActionURL   string                 `json:"action_url,omitempty" validate:"omitempty,url"`
	ActionText  string                 `json:"action_text,omitempty" validate:"max=50"`
	IconURL     string                 `json:"icon_url,omitempty" validate:"omitempty,url"`
	Priority    int                    `json:"priority,omitempty" validate:"min=0,max=10"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	RelatedType string                 `json:"related_type,omitempty" validate:"max=100"`
	RelatedID   string                 `json:"related_id,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *BulkNotificationRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate expiration date is in the future
	if r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration date must be in the future")
	}

	// Validate maximum number of users
	if len(r.UserIDs) > 1000 {
		return fmt.Errorf("cannot send to more than 1000 users at once")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *BulkNotificationRequest) Rules() map[string]string {
	return map[string]string{
		"user_ids":     "required|array|min:1|max:1000",
		"user_ids.*":   "exists:users,id",
		"title":        "required|min:1|max:255",
		"message":      "required|min:1|max:1000",
		"type":         "required|in:info,success,warning,error,system",
		"channel":      "max:50",
		"action_url":   "nullable|url",
		"action_text":  "max:50",
		"icon_url":     "nullable|url",
		"priority":     "min:0|max:10",
		"expires_at":   "nullable|date|after:now",
		"related_type": "max:100",
		"related_id":   "nullable|exists:related_table,id",
	}
}

// Messages returns custom validation messages
func (r *BulkNotificationRequest) Messages() map[string]string {
	return map[string]string{
		"user_ids.required": "The user IDs field is required.",
		"user_ids.array":    "The user IDs must be an array.",
		"user_ids.min":      "At least one user ID is required.",
		"user_ids.max":      "Cannot send to more than 1000 users at once.",
		"user_ids.*.exists": "One or more selected users are invalid.",
		"title.required":    "The title field is required.",
		"title.min":         "The title must be at least 1 character.",
		"title.max":         "The title may not be greater than 255 characters.",
		"message.required":  "The message field is required.",
		"message.min":       "The message must be at least 1 character.",
		"message.max":       "The message may not be greater than 1000 characters.",
		"type.required":     "The type field is required.",
		"type.in":           "The type must be one of: info, success, warning, error, system.",
		"channel.max":       "The channel may not be greater than 50 characters.",
		"action_url.url":    "The action URL must be a valid URL.",
		"action_text.max":   "The action text may not be greater than 50 characters.",
		"icon_url.url":      "The icon URL must be a valid URL.",
		"priority.min":      "The priority must be at least 0.",
		"priority.max":      "The priority may not be greater than 10.",
		"expires_at.date":   "The expires at must be a valid date.",
		"expires_at.after":  "The expires at must be a date after now.",
		"related_type.max":  "The related type may not be greater than 100 characters.",
		"related_id.exists": "The selected related ID is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkNotificationRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-bulk-notifications' permission can create bulk notifications
	return true // This would check for permission in real implementation
}

// MarkNotificationRequest handles validation for marking notifications as read/unread
type MarkNotificationRequest struct {
	NotificationIDs []string `json:"notification_ids" validate:"required,min=1,dive,min=26,max=26"`
	Action          string   `json:"action" validate:"required,oneof=read unread archive unarchive"`
}

// Validate validates the request
func (r *MarkNotificationRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *MarkNotificationRequest) Rules() map[string]string {
	return map[string]string{
		"notification_ids":   "required|array|min:1",
		"notification_ids.*": "exists:notifications,id",
		"action":             "required|in:read,unread,archive,unarchive",
	}
}

// Messages returns custom validation messages
func (r *MarkNotificationRequest) Messages() map[string]string {
	return map[string]string{
		"notification_ids.required": "The notification IDs field is required.",
		"notification_ids.array":    "The notification IDs must be an array.",
		"notification_ids.min":      "At least one notification ID is required.",
		"notification_ids.*.exists": "One or more selected notifications are invalid.",
		"action.required":           "The action field is required.",
		"action.in":                 "The action must be one of: read, unread, archive, unarchive.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *MarkNotificationRequest) Authorize(c *gin.Context) bool {
	// Users can only mark their own notifications
	return true // This would check ownership in real implementation
}

// NotificationSearchRequest handles validation for searching notifications
type NotificationSearchRequest struct {
	Query     string   `json:"query,omitempty" validate:"max=100"`
	Types     []string `json:"types,omitempty" validate:"dive,oneof=info success warning error system"`
	Channels  []string `json:"channels,omitempty" validate:"dive,max=50"`
	Status    string   `json:"status,omitempty" validate:"omitempty,oneof=read unread archived"`
	Priority  int      `json:"priority,omitempty" validate:"omitempty,min=0,max=10"`
	DateFrom  string   `json:"date_from,omitempty" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	DateTo    string   `json:"date_to,omitempty" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	SortBy    string   `json:"sort_by,omitempty" validate:"omitempty,oneof=created_at priority title type"`
	SortOrder string   `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page      int      `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage   int      `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
}

// Validate validates the request
func (r *NotificationSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Set defaults
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PerPage == 0 {
		r.PerPage = 10
	}
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
	if r.SortOrder == "" {
		r.SortOrder = "desc"
	}

	// Validate date range
	if r.DateFrom != "" && r.DateTo != "" {
		dateFrom, err := time.Parse(time.RFC3339, r.DateFrom)
		if err != nil {
			return fmt.Errorf("invalid date_from format")
		}
		dateTo, err := time.Parse(time.RFC3339, r.DateTo)
		if err != nil {
			return fmt.Errorf("invalid date_to format")
		}
		if dateFrom.After(dateTo) {
			return fmt.Errorf("date_from must be before date_to")
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *NotificationSearchRequest) Rules() map[string]string {
	return map[string]string{
		"query":      "max:100",
		"types.*":    "in:info,success,warning,error,system",
		"channels.*": "max:50",
		"status":     "in:read,unread,archived",
		"priority":   "min:0|max:10",
		"date_from":  "date",
		"date_to":    "date|after_or_equal:date_from",
		"sort_by":    "in:created_at,priority,title,type",
		"sort_order": "in:asc,desc",
		"page":       "min:1",
		"per_page":   "min:1|max:100",
	}
}

// Messages returns custom validation messages
func (r *NotificationSearchRequest) Messages() map[string]string {
	return map[string]string{
		"query.max":              "The query may not be greater than 100 characters.",
		"types.*.in":             "Each type must be one of: info, success, warning, error, system.",
		"channels.*.max":         "Each channel may not be greater than 50 characters.",
		"status.in":              "The status must be one of: read, unread, archived.",
		"priority.min":           "The priority must be at least 0.",
		"priority.max":           "The priority may not be greater than 10.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"sort_by.in":             "The sort by field must be one of: created_at, priority, title, type.",
		"sort_order.in":          "The sort order must be either asc or desc.",
		"page.min":               "The page must be at least 1.",
		"per_page.min":           "The per page must be at least 1.",
		"per_page.max":           "The per page may not be greater than 100.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *NotificationSearchRequest) Authorize(c *gin.Context) bool {
	return true
}

// NotificationPreferenceRequest handles validation for updating notification preferences
type NotificationPreferenceRequest struct {
	Channel         string     `json:"channel" validate:"required,max=50"`
	EmailEnabled    bool       `json:"email_enabled"`
	PushEnabled     bool       `json:"push_enabled"`
	BrowserEnabled  bool       `json:"browser_enabled"`
	SlackEnabled    bool       `json:"slack_enabled"`
	QuietHoursStart *time.Time `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   *time.Time `json:"quiet_hours_end,omitempty"`
	Timezone        string     `json:"timezone,omitempty" validate:"omitempty,timezone"`
	DigestEnabled   bool       `json:"digest_enabled"`
	DigestFrequency string     `json:"digest_frequency,omitempty" validate:"omitempty,oneof=daily weekly monthly"`
}

// Validate validates the request
func (r *NotificationPreferenceRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate quiet hours
	if r.QuietHoursStart != nil && r.QuietHoursEnd != nil {
		if r.QuietHoursStart.After(*r.QuietHoursEnd) {
			return fmt.Errorf("quiet hours start must be before quiet hours end")
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *NotificationPreferenceRequest) Rules() map[string]string {
	return map[string]string{
		"channel":           "required|max:50",
		"email_enabled":     "boolean",
		"push_enabled":      "boolean",
		"browser_enabled":   "boolean",
		"slack_enabled":     "boolean",
		"quiet_hours_start": "nullable|date",
		"quiet_hours_end":   "nullable|date|after:quiet_hours_start",
		"timezone":          "nullable|timezone",
		"digest_enabled":    "boolean",
		"digest_frequency":  "nullable|in:daily,weekly,monthly",
	}
}

// Messages returns custom validation messages
func (r *NotificationPreferenceRequest) Messages() map[string]string {
	return map[string]string{
		"channel.required":        "The channel field is required.",
		"channel.max":             "The channel may not be greater than 50 characters.",
		"email_enabled.boolean":   "The email enabled field must be true or false.",
		"push_enabled.boolean":    "The push enabled field must be true or false.",
		"browser_enabled.boolean": "The browser enabled field must be true or false.",
		"slack_enabled.boolean":   "The slack enabled field must be true or false.",
		"quiet_hours_start.date":  "The quiet hours start must be a valid date.",
		"quiet_hours_end.date":    "The quiet hours end must be a valid date.",
		"quiet_hours_end.after":   "The quiet hours end must be after quiet hours start.",
		"timezone.timezone":       "The timezone must be a valid timezone.",
		"digest_enabled.boolean":  "The digest enabled field must be true or false.",
		"digest_frequency.in":     "The digest frequency must be one of: daily, weekly, monthly.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *NotificationPreferenceRequest) Authorize(c *gin.Context) bool {
	// Users can update their own preferences
	return true
}
