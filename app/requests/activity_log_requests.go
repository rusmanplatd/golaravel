package requests

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateActivityLogRequest handles validation for creating activity logs
type CreateActivityLogRequest struct {
	LogName     string                 `json:"log_name" validate:"required,min=1,max=100"`
	Description string                 `json:"description" validate:"required,min=1,max=500"`
	SubjectType string                 `json:"subject_type" validate:"required,min=1,max=100"`
	SubjectID   string                 `json:"subject_id" validate:"required,min=26,max=26"`
	CauserType  string                 `json:"causer_type,omitempty" validate:"omitempty,min=1,max=100"`
	CauserID    string                 `json:"causer_id,omitempty" validate:"omitempty,min=26,max=26"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Event       string                 `json:"event" validate:"required,min=1,max=100"`
	BatchID     string                 `json:"batch_id,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *CreateActivityLogRequest) Validate(c *gin.Context) error {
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
func (r *CreateActivityLogRequest) Rules() map[string]string {
	return map[string]string{
		"log_name":     "required|min:1|max:100",
		"description":  "required|min:1|max:500",
		"subject_type": "required|min:1|max:100",
		"subject_id":   "required|exists:dynamic,id",
		"causer_type":  "nullable|min:1|max:100",
		"causer_id":    "nullable|exists:dynamic,id",
		"properties":   "nullable|json",
		"event":        "required|min:1|max:100",
		"batch_id":     "nullable|exists:activity_logs,batch_id",
	}
}

// Messages returns custom validation messages
func (r *CreateActivityLogRequest) Messages() map[string]string {
	return map[string]string{
		"log_name.required":     "The log name field is required.",
		"log_name.min":          "The log name must be at least 1 character.",
		"log_name.max":          "The log name may not be greater than 100 characters.",
		"description.required":  "The description field is required.",
		"description.min":       "The description must be at least 1 character.",
		"description.max":       "The description may not be greater than 500 characters.",
		"subject_type.required": "The subject type field is required.",
		"subject_type.min":      "The subject type must be at least 1 character.",
		"subject_type.max":      "The subject type may not be greater than 100 characters.",
		"subject_id.required":   "The subject ID field is required.",
		"subject_id.exists":     "The selected subject is invalid.",
		"causer_type.min":       "The causer type must be at least 1 character.",
		"causer_type.max":       "The causer type may not be greater than 100 characters.",
		"causer_id.exists":      "The selected causer is invalid.",
		"properties.json":       "The properties must be valid JSON.",
		"event.required":        "The event field is required.",
		"event.min":             "The event must be at least 1 character.",
		"event.max":             "The event may not be greater than 100 characters.",
		"batch_id.exists":       "The selected batch is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateActivityLogRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-activity-logs' permission can create activity logs
	return true // This would check for permission in real implementation
}

// BulkCreateActivityLogRequest handles validation for bulk creating activity logs
type BulkCreateActivityLogRequest struct {
	Activities []ActivityLogCreate `json:"activities" validate:"required,min=1,max=100,dive"`
	BatchID    string              `json:"batch_id,omitempty" validate:"omitempty,min=26,max=26"`
}

type ActivityLogCreate struct {
	LogName     string                 `json:"log_name" validate:"required,min=1,max=100"`
	Description string                 `json:"description" validate:"required,min=1,max=500"`
	SubjectType string                 `json:"subject_type" validate:"required,min=1,max=100"`
	SubjectID   string                 `json:"subject_id" validate:"required,min=26,max=26"`
	CauserType  string                 `json:"causer_type,omitempty" validate:"omitempty,min=1,max=100"`
	CauserID    string                 `json:"causer_id,omitempty" validate:"omitempty,min=26,max=26"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Event       string                 `json:"event" validate:"required,min=1,max=100"`
}

// Validate validates the request
func (r *BulkCreateActivityLogRequest) Validate(c *gin.Context) error {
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
func (r *BulkCreateActivityLogRequest) Rules() map[string]string {
	return map[string]string{
		"activities":                "required|array|min:1|max:100",
		"activities.*.log_name":     "required|min:1|max:100",
		"activities.*.description":  "required|min:1|max:500",
		"activities.*.subject_type": "required|min:1|max:100",
		"activities.*.subject_id":   "required|exists:dynamic,id",
		"activities.*.causer_type":  "nullable|min:1|max:100",
		"activities.*.causer_id":    "nullable|exists:dynamic,id",
		"activities.*.properties":   "nullable|json",
		"activities.*.event":        "required|min:1|max:100",
		"batch_id":                  "nullable|exists:activity_logs,batch_id",
	}
}

// Messages returns custom validation messages
func (r *BulkCreateActivityLogRequest) Messages() map[string]string {
	return map[string]string{
		"activities.required":                "The activities field is required.",
		"activities.array":                   "The activities must be an array.",
		"activities.min":                     "At least one activity is required.",
		"activities.max":                     "Cannot create more than 100 activities at once.",
		"activities.*.log_name.required":     "Each activity log name is required.",
		"activities.*.log_name.min":          "Each activity log name must be at least 1 character.",
		"activities.*.log_name.max":          "Each activity log name may not be greater than 100 characters.",
		"activities.*.description.required":  "Each activity description is required.",
		"activities.*.description.min":       "Each activity description must be at least 1 character.",
		"activities.*.description.max":       "Each activity description may not be greater than 500 characters.",
		"activities.*.subject_type.required": "Each activity subject type is required.",
		"activities.*.subject_type.min":      "Each activity subject type must be at least 1 character.",
		"activities.*.subject_type.max":      "Each activity subject type may not be greater than 100 characters.",
		"activities.*.subject_id.required":   "Each activity subject ID is required.",
		"activities.*.subject_id.exists":     "Each selected subject is invalid.",
		"activities.*.causer_type.min":       "Each activity causer type must be at least 1 character.",
		"activities.*.causer_type.max":       "Each activity causer type may not be greater than 100 characters.",
		"activities.*.causer_id.exists":      "Each selected causer is invalid.",
		"activities.*.properties.json":       "Each activity properties must be valid JSON.",
		"activities.*.event.required":        "Each activity event is required.",
		"activities.*.event.min":             "Each activity event must be at least 1 character.",
		"activities.*.event.max":             "Each activity event may not be greater than 100 characters.",
		"batch_id.exists":                    "The selected batch is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkCreateActivityLogRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-activity-logs' permission can create activity logs
	return true // This would check for permission in real implementation
}

// ActivityLogSearchRequest handles validation for searching activity logs
type ActivityLogSearchRequest struct {
	Query       string    `json:"query,omitempty" validate:"max=100"`
	LogName     string    `json:"log_name,omitempty" validate:"max=100"`
	Description string    `json:"description,omitempty" validate:"max=500"`
	SubjectType string    `json:"subject_type,omitempty" validate:"max=100"`
	SubjectID   string    `json:"subject_id,omitempty" validate:"omitempty,min=26,max=26"`
	CauserType  string    `json:"causer_type,omitempty" validate:"max=100"`
	CauserID    string    `json:"causer_id,omitempty" validate:"omitempty,min=26,max=26"`
	Event       string    `json:"event,omitempty" validate:"max=100"`
	BatchID     string    `json:"batch_id,omitempty" validate:"omitempty,min=26,max=26"`
	DateFrom    time.Time `json:"date_from,omitempty"`
	DateTo      time.Time `json:"date_to,omitempty"`
	SortBy      string    `json:"sort_by,omitempty" validate:"omitempty,oneof=log_name description subject_type subject_id causer_type causer_id event created_at"`
	SortOrder   string    `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page        int       `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage     int       `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
	Cursor      string    `json:"cursor,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *ActivityLogSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate date range
	if !r.DateFrom.IsZero() && !r.DateTo.IsZero() && r.DateFrom.After(r.DateTo) {
		return fmt.Errorf("date_from must be before date_to")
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

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *ActivityLogSearchRequest) Rules() map[string]string {
	return map[string]string{
		"query":        "max:100",
		"log_name":     "max:100",
		"description":  "max:500",
		"subject_type": "max:100",
		"subject_id":   "nullable|exists:dynamic,id",
		"causer_type":  "max:100",
		"causer_id":    "nullable|exists:dynamic,id",
		"event":        "max:100",
		"batch_id":     "nullable|exists:activity_logs,batch_id",
		"date_from":    "date",
		"date_to":      "date|after_or_equal:date_from",
		"sort_by":      "in:log_name,description,subject_type,subject_id,causer_type,causer_id,event,created_at",
		"sort_order":   "in:asc,desc",
		"page":         "min:1",
		"per_page":     "min:1|max:100",
		"cursor":       "nullable|exists:activity_logs,id",
	}
}

// Messages returns custom validation messages
func (r *ActivityLogSearchRequest) Messages() map[string]string {
	return map[string]string{
		"query.max":              "The query may not be greater than 100 characters.",
		"log_name.max":           "The log name may not be greater than 100 characters.",
		"description.max":        "The description may not be greater than 500 characters.",
		"subject_type.max":       "The subject type may not be greater than 100 characters.",
		"subject_id.exists":      "The selected subject is invalid.",
		"causer_type.max":        "The causer type may not be greater than 100 characters.",
		"causer_id.exists":       "The selected causer is invalid.",
		"event.max":              "The event may not be greater than 100 characters.",
		"batch_id.exists":        "The selected batch is invalid.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"sort_by.in":             "The sort by field must be one of: log_name, description, subject_type, subject_id, causer_type, causer_id, event, created_at.",
		"sort_order.in":          "The sort order must be either asc or desc.",
		"page.min":               "The page must be at least 1.",
		"per_page.min":           "The per page must be at least 1.",
		"per_page.max":           "The per page may not be greater than 100.",
		"cursor.exists":          "The selected cursor is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *ActivityLogSearchRequest) Authorize(c *gin.Context) bool {
	// Only users with 'view-activity-logs' permission can search activity logs
	return true // This would check for permission in real implementation
}

// ActivityLogStatsRequest handles validation for activity log statistics
type ActivityLogStatsRequest struct {
	LogName     string    `json:"log_name,omitempty" validate:"max=100"`
	SubjectType string    `json:"subject_type,omitempty" validate:"max=100"`
	SubjectID   string    `json:"subject_id,omitempty" validate:"omitempty,min=26,max=26"`
	CauserType  string    `json:"causer_type,omitempty" validate:"max=100"`
	CauserID    string    `json:"causer_id,omitempty" validate:"omitempty,min=26,max=26"`
	Event       string    `json:"event,omitempty" validate:"max=100"`
	DateFrom    time.Time `json:"date_from,omitempty"`
	DateTo      time.Time `json:"date_to,omitempty"`
	GroupBy     string    `json:"group_by,omitempty" validate:"omitempty,oneof=log_name subject_type causer_type event hour day week month year"`
	Timezone    string    `json:"timezone,omitempty" validate:"omitempty,timezone"`
}

// Validate validates the request
func (r *ActivityLogStatsRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate date range
	if !r.DateFrom.IsZero() && !r.DateTo.IsZero() && r.DateFrom.After(r.DateTo) {
		return fmt.Errorf("date_from must be before date_to")
	}

	// Set defaults
	if r.GroupBy == "" {
		r.GroupBy = "day"
	}
	if r.Timezone == "" {
		r.Timezone = "UTC"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *ActivityLogStatsRequest) Rules() map[string]string {
	return map[string]string{
		"log_name":     "max:100",
		"subject_type": "max:100",
		"subject_id":   "nullable|exists:dynamic,id",
		"causer_type":  "max:100",
		"causer_id":    "nullable|exists:dynamic,id",
		"event":        "max:100",
		"date_from":    "date",
		"date_to":      "date|after_or_equal:date_from",
		"group_by":     "in:log_name,subject_type,causer_type,event,hour,day,week,month,year",
		"timezone":     "timezone",
	}
}

// Messages returns custom validation messages
func (r *ActivityLogStatsRequest) Messages() map[string]string {
	return map[string]string{
		"log_name.max":           "The log name may not be greater than 100 characters.",
		"subject_type.max":       "The subject type may not be greater than 100 characters.",
		"subject_id.exists":      "The selected subject is invalid.",
		"causer_type.max":        "The causer type may not be greater than 100 characters.",
		"causer_id.exists":       "The selected causer is invalid.",
		"event.max":              "The event may not be greater than 100 characters.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"group_by.in":            "The group by field must be one of: log_name, subject_type, causer_type, event, hour, day, week, month, year.",
		"timezone.timezone":      "The timezone must be a valid timezone.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *ActivityLogStatsRequest) Authorize(c *gin.Context) bool {
	// Only users with 'view-activity-logs' permission can view statistics
	return true // This would check for permission in real implementation
}

// ActivityLogCleanupRequest handles validation for activity log cleanup
type ActivityLogCleanupRequest struct {
	OlderThan int      `json:"older_than" validate:"required,min=1"`
	Unit      string   `json:"unit" validate:"required,oneof=days weeks months years"`
	LogNames  []string `json:"log_names,omitempty" validate:"dive,min=1,max=100"`
	Events    []string `json:"events,omitempty" validate:"dive,min=1,max=100"`
	DryRun    bool     `json:"dry_run"`
	BatchSize int      `json:"batch_size,omitempty" validate:"omitempty,min=1,max=1000"`
}

// Validate validates the request
func (r *ActivityLogCleanupRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Set defaults
	if r.BatchSize == 0 {
		r.BatchSize = 100
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *ActivityLogCleanupRequest) Rules() map[string]string {
	return map[string]string{
		"older_than":  "required|min:1",
		"unit":        "required|in:days,weeks,months,years",
		"log_names.*": "min:1|max:100",
		"events.*":    "min:1|max:100",
		"dry_run":     "boolean",
		"batch_size":  "min:1|max:1000",
	}
}

// Messages returns custom validation messages
func (r *ActivityLogCleanupRequest) Messages() map[string]string {
	return map[string]string{
		"older_than.required": "The older than field is required.",
		"older_than.min":      "The older than must be at least 1.",
		"unit.required":       "The unit field is required.",
		"unit.in":             "The unit must be one of: days, weeks, months, years.",
		"log_names.*.min":     "Each log name must be at least 1 character.",
		"log_names.*.max":     "Each log name may not be greater than 100 characters.",
		"events.*.min":        "Each event must be at least 1 character.",
		"events.*.max":        "Each event may not be greater than 100 characters.",
		"dry_run.boolean":     "The dry run field must be true or false.",
		"batch_size.min":      "The batch size must be at least 1.",
		"batch_size.max":      "The batch size may not be greater than 1000.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *ActivityLogCleanupRequest) Authorize(c *gin.Context) bool {
	// Only users with 'cleanup-activity-logs' permission can cleanup activity logs
	return true // This would check for permission in real implementation
}

// ActivityLogExportRequest handles validation for activity log export
type ActivityLogExportRequest struct {
	Format      string    `json:"format" validate:"required,oneof=csv json xlsx"`
	LogName     string    `json:"log_name,omitempty" validate:"max=100"`
	SubjectType string    `json:"subject_type,omitempty" validate:"max=100"`
	SubjectID   string    `json:"subject_id,omitempty" validate:"omitempty,min=26,max=26"`
	CauserType  string    `json:"causer_type,omitempty" validate:"max=100"`
	CauserID    string    `json:"causer_id,omitempty" validate:"omitempty,min=26,max=26"`
	Event       string    `json:"event,omitempty" validate:"max=100"`
	DateFrom    time.Time `json:"date_from,omitempty"`
	DateTo      time.Time `json:"date_to,omitempty"`
	Columns     []string  `json:"columns,omitempty" validate:"dive,oneof=id log_name description subject_type subject_id causer_type causer_id properties event batch_id created_at"`
	Limit       int       `json:"limit,omitempty" validate:"omitempty,min=1,max=10000"`
}

// Validate validates the request
func (r *ActivityLogExportRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate date range
	if !r.DateFrom.IsZero() && !r.DateTo.IsZero() && r.DateFrom.After(r.DateTo) {
		return fmt.Errorf("date_from must be before date_to")
	}

	// Set defaults
	if r.Limit == 0 {
		r.Limit = 1000
	}
	if len(r.Columns) == 0 {
		r.Columns = []string{"id", "log_name", "description", "subject_type", "subject_id", "causer_type", "causer_id", "event", "created_at"}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *ActivityLogExportRequest) Rules() map[string]string {
	return map[string]string{
		"format":       "required|in:csv,json,xlsx",
		"log_name":     "max:100",
		"subject_type": "max:100",
		"subject_id":   "nullable|exists:dynamic,id",
		"causer_type":  "max:100",
		"causer_id":    "nullable|exists:dynamic,id",
		"event":        "max:100",
		"date_from":    "date",
		"date_to":      "date|after_or_equal:date_from",
		"columns.*":    "in:id,log_name,description,subject_type,subject_id,causer_type,causer_id,properties,event,batch_id,created_at",
		"limit":        "min:1|max:10000",
	}
}

// Messages returns custom validation messages
func (r *ActivityLogExportRequest) Messages() map[string]string {
	return map[string]string{
		"format.required":        "The format field is required.",
		"format.in":              "The format must be one of: csv, json, xlsx.",
		"log_name.max":           "The log name may not be greater than 100 characters.",
		"subject_type.max":       "The subject type may not be greater than 100 characters.",
		"subject_id.exists":      "The selected subject is invalid.",
		"causer_type.max":        "The causer type may not be greater than 100 characters.",
		"causer_id.exists":       "The selected causer is invalid.",
		"event.max":              "The event may not be greater than 100 characters.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"columns.*.in":           "Each column must be one of: id, log_name, description, subject_type, subject_id, causer_type, causer_id, properties, event, batch_id, created_at.",
		"limit.min":              "The limit must be at least 1.",
		"limit.max":              "The limit may not be greater than 10000.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *ActivityLogExportRequest) Authorize(c *gin.Context) bool {
	// Only users with 'export-activity-logs' permission can export activity logs
	return true // This would check for permission in real implementation
}
