package models

import (
	"encoding/json"
	"time"
)

// ActivityLog represents an activity log entry
type ActivityLog struct {
	BaseModel
	LogName     string  `json:"log_name" gorm:"index"`
	Description string  `json:"description"`
	SubjectType string  `json:"subject_type" gorm:"index"`
	SubjectID   *string `json:"subject_id" gorm:"type:char(26);index"`
	CauserType  string  `json:"causer_type" gorm:"index"`
	CauserID    *string `json:"causer_id" gorm:"type:char(26);index"`
	Properties  JSON    `json:"properties" gorm:"type:jsonb"`
	Event       string  `json:"event" gorm:"index"`
	BatchID     *string `json:"batch_id,omitempty" gorm:"type:char(26);index"`
}

// TableName returns the table name for the ActivityLog model
func (ActivityLog) TableName() string {
	return "activity_logs"
}

// JSON is a custom type for handling JSON data in GORM
type JSON map[string]interface{}

// Scan implements the Scanner interface for database/sql
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = make(map[string]interface{})
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}

	return json.Unmarshal(bytes, j)
}

// Value implements the driver Valuer interface
func (j JSON) Value() (interface{}, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// GetProperty gets a property value from the activity log
func (a *ActivityLog) GetProperty(key string) interface{} {
	if a.Properties == nil {
		return nil
	}
	return a.Properties[key]
}

// SetProperty sets a property value in the activity log
func (a *ActivityLog) SetProperty(key string, value interface{}) {
	if a.Properties == nil {
		a.Properties = make(map[string]interface{})
	}
	a.Properties[key] = value
}

// GetOldAttributes gets the old attributes from properties
func (a *ActivityLog) GetOldAttributes() map[string]interface{} {
	old, ok := a.GetProperty("old").(map[string]interface{})
	if !ok {
		return make(map[string]interface{})
	}
	return old
}

// GetNewAttributes gets the new attributes from properties
func (a *ActivityLog) GetNewAttributes() map[string]interface{} {
	new, ok := a.GetProperty("attributes").(map[string]interface{})
	if !ok {
		return make(map[string]interface{})
	}
	return new
}

// GetChanges gets the changes between old and new attributes
func (a *ActivityLog) GetChanges() map[string]interface{} {
	changes := make(map[string]interface{})
	old := a.GetOldAttributes()
	new := a.GetNewAttributes()

	// Find changed fields
	for key, newValue := range new {
		if oldValue, exists := old[key]; !exists || oldValue != newValue {
			changes[key] = map[string]interface{}{
				"old": oldValue,
				"new": newValue,
			}
		}
	}

	// Find deleted fields
	for key, oldValue := range old {
		if _, exists := new[key]; !exists {
			changes[key] = map[string]interface{}{
				"old": oldValue,
				"new": nil,
			}
		}
	}

	return changes
}

// ActivityLogFilter represents filters for querying activity logs
type ActivityLogFilter struct {
	LogName     *string
	SubjectType *string
	SubjectID   *string
	CauserType  *string
	CauserID    *string
	Event       *string
	BatchID     *string
	DateFrom    *time.Time
	DateTo      *time.Time
}

// ActivityLogSummary represents a summary of activity logs
type ActivityLogSummary struct {
	LogName     string    `json:"log_name"`
	Event       string    `json:"event"`
	Count       int64     `json:"count"`
	LastOccured time.Time `json:"last_occurred"`
}
