package requests

import (
	"fmt"
	"net"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateSessionRequest handles validation for creating sessions
type CreateSessionRequest struct {
	UserID            string    `json:"user_id" validate:"required,min=26,max=26"`
	IPAddress         string    `json:"ip_address" validate:"required,ip"`
	UserAgent         string    `json:"user_agent" validate:"required,max=1000"`
	DeviceType        string    `json:"device_type" validate:"required,oneof=desktop mobile tablet tv unknown"`
	Platform          string    `json:"platform" validate:"required,max=100"`
	Browser           string    `json:"browser" validate:"required,max=100"`
	Location          string    `json:"location,omitempty" validate:"max=200"`
	IsSecure          bool      `json:"is_secure"`
	RememberToken     string    `json:"remember_token,omitempty" validate:"omitempty,min=32,max=255"`
	ExpiresAt         time.Time `json:"expires_at" validate:"required"`
	DeviceFingerprint string    `json:"device_fingerprint,omitempty" validate:"omitempty,min=32,max=255"`
}

// Validate validates the request
func (r *CreateSessionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate IP address format
	if net.ParseIP(r.IPAddress) == nil {
		return fmt.Errorf("invalid IP address format")
	}

	// Validate expiration time
	if r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration time must be in the future")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *CreateSessionRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":            "required|exists:users,id",
		"ip_address":         "required|ip",
		"user_agent":         "required|max:1000",
		"device_type":        "required|in:desktop,mobile,tablet,tv,unknown",
		"platform":           "required|max:100",
		"browser":            "required|max:100",
		"location":           "max:200",
		"is_secure":          "boolean",
		"remember_token":     "nullable|min:32|max:255",
		"expires_at":         "required|date|after:now",
		"device_fingerprint": "nullable|min:32|max:255",
	}
}

// Messages returns custom validation messages
func (r *CreateSessionRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required":       "The user ID field is required.",
		"user_id.exists":         "The selected user is invalid.",
		"ip_address.required":    "The IP address field is required.",
		"ip_address.ip":          "The IP address must be a valid IP address.",
		"user_agent.required":    "The user agent field is required.",
		"user_agent.max":         "The user agent may not be greater than 1000 characters.",
		"device_type.required":   "The device type field is required.",
		"device_type.in":         "The device type must be one of: desktop, mobile, tablet, tv, unknown.",
		"platform.required":      "The platform field is required.",
		"platform.max":           "The platform may not be greater than 100 characters.",
		"browser.required":       "The browser field is required.",
		"browser.max":            "The browser may not be greater than 100 characters.",
		"location.max":           "The location may not be greater than 200 characters.",
		"is_secure.boolean":      "The is secure field must be true or false.",
		"remember_token.min":     "The remember token must be at least 32 characters.",
		"remember_token.max":     "The remember token may not be greater than 255 characters.",
		"expires_at.required":    "The expires at field is required.",
		"expires_at.date":        "The expires at must be a valid date.",
		"expires_at.after":       "The expires at must be after now.",
		"device_fingerprint.min": "The device fingerprint must be at least 32 characters.",
		"device_fingerprint.max": "The device fingerprint may not be greater than 255 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateSessionRequest) Authorize(c *gin.Context) bool {
	// Only authenticated users can create sessions
	return true // This would check for authentication in real implementation
}

// UpdateSessionRequest handles validation for updating sessions
type UpdateSessionRequest struct {
	IPAddress         string    `json:"ip_address,omitempty" validate:"omitempty,ip"`
	UserAgent         string    `json:"user_agent,omitempty" validate:"omitempty,max=1000"`
	DeviceType        string    `json:"device_type,omitempty" validate:"omitempty,oneof=desktop mobile tablet tv unknown"`
	Platform          string    `json:"platform,omitempty" validate:"omitempty,max=100"`
	Browser           string    `json:"browser,omitempty" validate:"omitempty,max=100"`
	Location          string    `json:"location,omitempty" validate:"omitempty,max=200"`
	IsSecure          *bool     `json:"is_secure,omitempty"`
	LastActivity      time.Time `json:"last_activity,omitempty"`
	ExpiresAt         time.Time `json:"expires_at,omitempty"`
	DeviceFingerprint string    `json:"device_fingerprint,omitempty" validate:"omitempty,min=32,max=255"`
}

// Validate validates the request
func (r *UpdateSessionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate IP address format if provided
	if r.IPAddress != "" {
		if net.ParseIP(r.IPAddress) == nil {
			return fmt.Errorf("invalid IP address format")
		}
	}

	// Validate expiration time if provided
	if !r.ExpiresAt.IsZero() && r.ExpiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration time must be in the future")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UpdateSessionRequest) Rules() map[string]string {
	return map[string]string{
		"ip_address":         "ip",
		"user_agent":         "max:1000",
		"device_type":        "in:desktop,mobile,tablet,tv,unknown",
		"platform":           "max:100",
		"browser":            "max:100",
		"location":           "max:200",
		"is_secure":          "boolean",
		"last_activity":      "date",
		"expires_at":         "date|after:now",
		"device_fingerprint": "nullable|min:32|max:255",
	}
}

// Messages returns custom validation messages
func (r *UpdateSessionRequest) Messages() map[string]string {
	return map[string]string{
		"ip_address.ip":          "The IP address must be a valid IP address.",
		"user_agent.max":         "The user agent may not be greater than 1000 characters.",
		"device_type.in":         "The device type must be one of: desktop, mobile, tablet, tv, unknown.",
		"platform.max":           "The platform may not be greater than 100 characters.",
		"browser.max":            "The browser may not be greater than 100 characters.",
		"location.max":           "The location may not be greater than 200 characters.",
		"is_secure.boolean":      "The is secure field must be true or false.",
		"last_activity.date":     "The last activity must be a valid date.",
		"expires_at.date":        "The expires at must be a valid date.",
		"expires_at.after":       "The expires at must be after now.",
		"device_fingerprint.min": "The device fingerprint must be at least 32 characters.",
		"device_fingerprint.max": "The device fingerprint may not be greater than 255 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdateSessionRequest) Authorize(c *gin.Context) bool {
	// Only session owners or admins can update sessions
	return true // This would check for ownership or admin permission in real implementation
}

// SessionSearchRequest handles validation for searching sessions
type SessionSearchRequest struct {
	UserID           string    `json:"user_id,omitempty" validate:"omitempty,min=26,max=26"`
	IPAddress        string    `json:"ip_address,omitempty" validate:"omitempty,ip"`
	DeviceType       string    `json:"device_type,omitempty" validate:"omitempty,oneof=desktop mobile tablet tv unknown"`
	Platform         string    `json:"platform,omitempty" validate:"omitempty,max=100"`
	Browser          string    `json:"browser,omitempty" validate:"omitempty,max=100"`
	Location         string    `json:"location,omitempty" validate:"omitempty,max=200"`
	Status           string    `json:"status,omitempty" validate:"omitempty,oneof=active expired revoked suspended"`
	IsSecure         *bool     `json:"is_secure,omitempty"`
	DateFrom         time.Time `json:"date_from,omitempty"`
	DateTo           time.Time `json:"date_to,omitempty"`
	LastActivityFrom time.Time `json:"last_activity_from,omitempty"`
	LastActivityTo   time.Time `json:"last_activity_to,omitempty"`
	SortBy           string    `json:"sort_by,omitempty" validate:"omitempty,oneof=user_id ip_address device_type platform browser location status last_activity expires_at created_at"`
	SortOrder        string    `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page             int       `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage          int       `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
	Cursor           string    `json:"cursor,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *SessionSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate IP address format if provided
	if r.IPAddress != "" {
		if net.ParseIP(r.IPAddress) == nil {
			return fmt.Errorf("invalid IP address format")
		}
	}

	// Validate date ranges
	if !r.DateFrom.IsZero() && !r.DateTo.IsZero() && r.DateFrom.After(r.DateTo) {
		return fmt.Errorf("date_from must be before date_to")
	}

	if !r.LastActivityFrom.IsZero() && !r.LastActivityTo.IsZero() && r.LastActivityFrom.After(r.LastActivityTo) {
		return fmt.Errorf("last_activity_from must be before last_activity_to")
	}

	// Set defaults
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PerPage == 0 {
		r.PerPage = 10
	}
	if r.SortBy == "" {
		r.SortBy = "last_activity"
	}
	if r.SortOrder == "" {
		r.SortOrder = "desc"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *SessionSearchRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":            "nullable|exists:users,id",
		"ip_address":         "ip",
		"device_type":        "in:desktop,mobile,tablet,tv,unknown",
		"platform":           "max:100",
		"browser":            "max:100",
		"location":           "max:200",
		"status":             "in:active,expired,revoked,suspended",
		"is_secure":          "boolean",
		"date_from":          "date",
		"date_to":            "date|after_or_equal:date_from",
		"last_activity_from": "date",
		"last_activity_to":   "date|after_or_equal:last_activity_from",
		"sort_by":            "in:user_id,ip_address,device_type,platform,browser,location,status,last_activity,expires_at,created_at",
		"sort_order":         "in:asc,desc",
		"page":               "min:1",
		"per_page":           "min:1|max:100",
		"cursor":             "nullable|exists:sessions,id",
	}
}

// Messages returns custom validation messages
func (r *SessionSearchRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.exists":                  "The selected user is invalid.",
		"ip_address.ip":                   "The IP address must be a valid IP address.",
		"device_type.in":                  "The device type must be one of: desktop, mobile, tablet, tv, unknown.",
		"platform.max":                    "The platform may not be greater than 100 characters.",
		"browser.max":                     "The browser may not be greater than 100 characters.",
		"location.max":                    "The location may not be greater than 200 characters.",
		"status.in":                       "The status must be one of: active, expired, revoked, suspended.",
		"is_secure.boolean":               "The is secure field must be true or false.",
		"date_from.date":                  "The date from must be a valid date.",
		"date_to.date":                    "The date to must be a valid date.",
		"date_to.after_or_equal":          "The date to must be after or equal to date from.",
		"last_activity_from.date":         "The last activity from must be a valid date.",
		"last_activity_to.date":           "The last activity to must be a valid date.",
		"last_activity_to.after_or_equal": "The last activity to must be after or equal to last activity from.",
		"sort_by.in":                      "The sort by field must be one of: user_id, ip_address, device_type, platform, browser, location, status, last_activity, expires_at, created_at.",
		"sort_order.in":                   "The sort order must be either asc or desc.",
		"page.min":                        "The page must be at least 1.",
		"per_page.min":                    "The per page must be at least 1.",
		"per_page.max":                    "The per page may not be greater than 100.",
		"cursor.exists":                   "The selected cursor is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *SessionSearchRequest) Authorize(c *gin.Context) bool {
	// Only users with 'view-sessions' permission can search sessions
	return true // This would check for permission in real implementation
}

// BulkSessionActionRequest handles validation for bulk session actions
type BulkSessionActionRequest struct {
	SessionIDs []string `json:"session_ids" validate:"required,min=1,max=100,dive,min=26,max=26"`
	Action     string   `json:"action" validate:"required,oneof=revoke suspend activate delete extend"`
	Reason     string   `json:"reason,omitempty" validate:"omitempty,max=500"`
	ExtendBy   int      `json:"extend_by,omitempty" validate:"omitempty,min=1,max=8760"` // Max 1 year in hours
}

// Validate validates the request
func (r *BulkSessionActionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate extend_by is required when action is extend
	if r.Action == "extend" && r.ExtendBy == 0 {
		return fmt.Errorf("extend_by is required when action is extend")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *BulkSessionActionRequest) Rules() map[string]string {
	return map[string]string{
		"session_ids":   "required|array|min:1|max:100",
		"session_ids.*": "required|exists:sessions,id",
		"action":        "required|in:revoke,suspend,activate,delete,extend",
		"reason":        "max:500",
		"extend_by":     "required_if:action,extend|min:1|max:8760",
	}
}

// Messages returns custom validation messages
func (r *BulkSessionActionRequest) Messages() map[string]string {
	return map[string]string{
		"session_ids.required":   "The session IDs field is required.",
		"session_ids.array":      "The session IDs must be an array.",
		"session_ids.min":        "At least one session ID is required.",
		"session_ids.max":        "Cannot process more than 100 sessions at once.",
		"session_ids.*.required": "Each session ID is required.",
		"session_ids.*.exists":   "Each selected session is invalid.",
		"action.required":        "The action field is required.",
		"action.in":              "The action must be one of: revoke, suspend, activate, delete, extend.",
		"reason.max":             "The reason may not be greater than 500 characters.",
		"extend_by.required_if":  "The extend by field is required when action is extend.",
		"extend_by.min":          "The extend by must be at least 1 hour.",
		"extend_by.max":          "The extend by may not be greater than 8760 hours (1 year).",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkSessionActionRequest) Authorize(c *gin.Context) bool {
	// Only users with 'manage-sessions' permission can perform bulk actions
	return true // This would check for permission in real implementation
}

// SessionCleanupRequest handles validation for session cleanup
type SessionCleanupRequest struct {
	CleanupType string   `json:"cleanup_type" validate:"required,oneof=expired inactive old all"`
	OlderThan   int      `json:"older_than,omitempty" validate:"omitempty,min=1"`
	Unit        string   `json:"unit,omitempty" validate:"omitempty,oneof=hours days weeks months"`
	InactiveFor int      `json:"inactive_for,omitempty" validate:"omitempty,min=1"`
	DryRun      bool     `json:"dry_run"`
	BatchSize   int      `json:"batch_size,omitempty" validate:"omitempty,min=1,max=1000"`
	UserIDs     []string `json:"user_ids,omitempty" validate:"dive,min=26,max=26"`
}

// Validate validates the request
func (r *SessionCleanupRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate required fields based on cleanup type
	switch r.CleanupType {
	case "old":
		if r.OlderThan == 0 || r.Unit == "" {
			return fmt.Errorf("older_than and unit are required for old cleanup type")
		}
	case "inactive":
		if r.InactiveFor == 0 || r.Unit == "" {
			return fmt.Errorf("inactive_for and unit are required for inactive cleanup type")
		}
	}

	// Set defaults
	if r.BatchSize == 0 {
		r.BatchSize = 100
	}
	if r.Unit == "" && (r.CleanupType == "old" || r.CleanupType == "inactive") {
		r.Unit = "days"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *SessionCleanupRequest) Rules() map[string]string {
	return map[string]string{
		"cleanup_type": "required|in:expired,inactive,old,all",
		"older_than":   "required_if:cleanup_type,old|min:1",
		"unit":         "required_if:cleanup_type,old,inactive|in:hours,days,weeks,months",
		"inactive_for": "required_if:cleanup_type,inactive|min:1",
		"dry_run":      "boolean",
		"batch_size":   "min:1|max:1000",
		"user_ids.*":   "exists:users,id",
	}
}

// Messages returns custom validation messages
func (r *SessionCleanupRequest) Messages() map[string]string {
	return map[string]string{
		"cleanup_type.required":    "The cleanup type field is required.",
		"cleanup_type.in":          "The cleanup type must be one of: expired, inactive, old, all.",
		"older_than.required_if":   "The older than field is required when cleanup type is old.",
		"older_than.min":           "The older than must be at least 1.",
		"unit.required_if":         "The unit field is required when cleanup type is old or inactive.",
		"unit.in":                  "The unit must be one of: hours, days, weeks, months.",
		"inactive_for.required_if": "The inactive for field is required when cleanup type is inactive.",
		"inactive_for.min":         "The inactive for must be at least 1.",
		"dry_run.boolean":          "The dry run field must be true or false.",
		"batch_size.min":           "The batch size must be at least 1.",
		"batch_size.max":           "The batch size may not be greater than 1000.",
		"user_ids.*.exists":        "Each selected user is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *SessionCleanupRequest) Authorize(c *gin.Context) bool {
	// Only users with 'cleanup-sessions' permission can cleanup sessions
	return true // This would check for permission in real implementation
}

// SessionStatsRequest handles validation for session statistics
type SessionStatsRequest struct {
	UserID   string    `json:"user_id,omitempty" validate:"omitempty,min=26,max=26"`
	DateFrom time.Time `json:"date_from,omitempty"`
	DateTo   time.Time `json:"date_to,omitempty"`
	GroupBy  string    `json:"group_by,omitempty" validate:"omitempty,oneof=device_type platform browser location status hour day week month year"`
	Timezone string    `json:"timezone,omitempty" validate:"omitempty,timezone"`
}

// Validate validates the request
func (r *SessionStatsRequest) Validate(c *gin.Context) error {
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
func (r *SessionStatsRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":   "nullable|exists:users,id",
		"date_from": "date",
		"date_to":   "date|after_or_equal:date_from",
		"group_by":  "in:device_type,platform,browser,location,status,hour,day,week,month,year",
		"timezone":  "timezone",
	}
}

// Messages returns custom validation messages
func (r *SessionStatsRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.exists":         "The selected user is invalid.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"group_by.in":            "The group by field must be one of: device_type, platform, browser, location, status, hour, day, week, month, year.",
		"timezone.timezone":      "The timezone must be a valid timezone.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *SessionStatsRequest) Authorize(c *gin.Context) bool {
	// Only users with 'view-session-stats' permission can view statistics
	return true // This would check for permission in real implementation
}

// DeviceManagementRequest handles validation for device management
type DeviceManagementRequest struct {
	UserID            string `json:"user_id" validate:"required,min=26,max=26"`
	DeviceFingerprint string `json:"device_fingerprint" validate:"required,min=32,max=255"`
	Action            string `json:"action" validate:"required,oneof=trust untrust block unblock"`
	Reason            string `json:"reason,omitempty" validate:"omitempty,max=500"`
}

// Validate validates the request
func (r *DeviceManagementRequest) Validate(c *gin.Context) error {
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
func (r *DeviceManagementRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":            "required|exists:users,id",
		"device_fingerprint": "required|min:32|max:255",
		"action":             "required|in:trust,untrust,block,unblock",
		"reason":             "max:500",
	}
}

// Messages returns custom validation messages
func (r *DeviceManagementRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required":            "The user ID field is required.",
		"user_id.exists":              "The selected user is invalid.",
		"device_fingerprint.required": "The device fingerprint field is required.",
		"device_fingerprint.min":      "The device fingerprint must be at least 32 characters.",
		"device_fingerprint.max":      "The device fingerprint may not be greater than 255 characters.",
		"action.required":             "The action field is required.",
		"action.in":                   "The action must be one of: trust, untrust, block, unblock.",
		"reason.max":                  "The reason may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *DeviceManagementRequest) Authorize(c *gin.Context) bool {
	// Only users with 'manage-devices' permission can manage devices
	return true // This would check for permission in real implementation
}
