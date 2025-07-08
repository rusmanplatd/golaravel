package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// ActivityLog represents an activity log entry in the system (Spatie-like)
type ActivityLog struct {
	BaseModel

	// Log information
	LogName     string `json:"log_name" gorm:"index"`
	Description string `json:"description" gorm:"not null"`

	// Subject information (the model being acted upon)
	SubjectType string `json:"subject_type" gorm:"index"`
	SubjectID   string `json:"subject_id" gorm:"type:char(26);index"`

	// Causer information (who performed the action)
	CauserType string  `json:"causer_type" gorm:"index"`
	CauserID   *string `json:"causer_id,omitempty" gorm:"type:char(26);index"`

	// Additional data
	Properties map[string]interface{} `json:"properties" gorm:"type:jsonb"`
	Event      string                 `json:"event" gorm:"index"`
	BatchID    *string                `json:"batch_id,omitempty" gorm:"type:char(26);index"`
}

// TableName returns the table name for the ActivityLog model
func (ActivityLog) TableName() string {
	return "activity_logs"
}

// BeforeCreate hook to generate ULID for new records
func (al *ActivityLog) BeforeCreate(tx *gorm.DB) error {
	if al.ID == "" {
		al.ID = ulid.Make().String()
	}
	return nil
}

// IsForSubject checks if the activity log is for a specific subject
func (al *ActivityLog) IsForSubject(subjectType, subjectID string) bool {
	return al.SubjectType == subjectType && al.SubjectID == subjectID
}

// IsCausedBy checks if the activity log was caused by a specific causer
func (al *ActivityLog) IsCausedBy(causerType, causerID string) bool {
	if al.CauserID == nil {
		return causerID == ""
	}
	return al.CauserType == causerType && *al.CauserID == causerID
}

// IsInLog checks if the activity log is in a specific log
func (al *ActivityLog) IsInLog(logName string) bool {
	return al.LogName == logName
}

// IsEvent checks if the activity log is for a specific event
func (al *ActivityLog) IsEvent(event string) bool {
	return al.Event == event
}

// IsInBatch checks if the activity log is part of a batch
func (al *ActivityLog) IsInBatch(batchID string) bool {
	return al.BatchID != nil && *al.BatchID == batchID
}

// GetProperty gets a property from the properties JSON
func (al *ActivityLog) GetProperty(key string) interface{} {
	if al.Properties == nil {
		return nil
	}
	return al.Properties[key]
}

// SetProperty sets a property in the properties JSON
func (al *ActivityLog) SetProperty(key string, value interface{}) {
	if al.Properties == nil {
		al.Properties = make(map[string]interface{})
	}
	al.Properties[key] = value
}

// HasProperty checks if a property exists
func (al *ActivityLog) HasProperty(key string) bool {
	if al.Properties == nil {
		return false
	}
	_, exists := al.Properties[key]
	return exists
}

// ActivityLogFilter represents filters for activity logs
type ActivityLogFilter struct {
	LogName     *string    `json:"log_name,omitempty"`
	SubjectType *string    `json:"subject_type,omitempty"`
	SubjectID   *string    `json:"subject_id,omitempty"`
	CauserType  *string    `json:"causer_type,omitempty"`
	CauserID    *string    `json:"causer_id,omitempty"`
	Event       *string    `json:"event,omitempty"`
	BatchID     *string    `json:"batch_id,omitempty"`
	DateFrom    *time.Time `json:"date_from,omitempty"`
	DateTo      *time.Time `json:"date_to,omitempty"`
}

// ActivityLogSummary represents a summary of activity logs
type ActivityLogSummary struct {
	LogName     string    `json:"log_name"`
	Event       string    `json:"event"`
	Count       int64     `json:"count"`
	LastOccured time.Time `json:"last_occured"`
}

// ActivityLogMetric represents metrics for activity logs
type ActivityLogMetric struct {
	Date         string `json:"date"`
	LogName      string `json:"log_name"`
	Event        string `json:"event"`
	Count        int64  `json:"count"`
	UniqueUsers  int64  `json:"unique_users"`
	UniqueModels int64  `json:"unique_models"`
}

// ActivityLogStats represents statistics for activity logs
type ActivityLogStats struct {
	TotalLogs         int64                    `json:"total_logs"`
	LogsByName        map[string]int64         `json:"logs_by_name"`
	LogsByEvent       map[string]int64         `json:"logs_by_event"`
	LogsBySubject     map[string]int64         `json:"logs_by_subject"`
	LogsByCauser      map[string]int64         `json:"logs_by_causer"`
	TimeRange         map[string]interface{}   `json:"time_range"`
	RecentActivity    []ActivityLog            `json:"recent_activity"`
	DailyActivities   []ActivityLogMetric      `json:"daily_activities"`
	WeeklyActivities  []ActivityLogMetric      `json:"weekly_activities"`
	MonthlyActivities []ActivityLogMetric      `json:"monthly_activities"`
	TopUsers          []map[string]interface{} `json:"top_users"`
}

// Common activity log constants
const (
	// Log names
	LogNameDefault  = "default"
	LogNameAuth     = "auth"
	LogNameAdmin    = "admin"
	LogNameSecurity = "security"
	LogNameAPI      = "api"
	LogNameSystem   = "system"

	// Common events
	EventCreated  = "created"
	EventUpdated  = "updated"
	EventDeleted  = "deleted"
	EventRestored = "restored"
	EventViewed   = "viewed"
	EventLogin    = "login"
	EventLogout   = "logout"
	EventExported = "exported"
	EventImported = "imported"

	// Causer types
	CauserTypeUser   = "User"
	CauserTypeSystem = "System"
	CauserTypeAPI    = "API"
	CauserTypeAdmin  = "Admin"

	// Subject types
	SubjectTypeUser         = "User"
	SubjectTypeRole         = "Role"
	SubjectTypePermission   = "Permission"
	SubjectTypeNotification = "Notification"
	SubjectTypeFile         = "File"
	SubjectTypeSetting      = "Setting"
)

// Helper functions for creating activity logs
func NewActivityLog(logName, description string) *ActivityLog {
	return &ActivityLog{
		LogName:     logName,
		Description: description,
		Properties:  make(map[string]interface{}),
	}
}

func NewActivityLogWithEvent(logName, description, event string) *ActivityLog {
	return &ActivityLog{
		LogName:     logName,
		Description: description,
		Event:       event,
		Properties:  make(map[string]interface{}),
	}
}
