package activity

import (
	"reflect"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// ActivityLoggerInterface defines the activity logger contract
type ActivityLoggerInterface interface {
	Log(description string) *ActivityBuilder
}

// ActivityLogger implements activity logging functionality
type ActivityLogger struct {
	db *database.Database
}

// NewActivityLogger creates a new activity logger instance
func NewActivityLogger(db *database.Database) ActivityLoggerInterface {
	return &ActivityLogger{
		db: db,
	}
}

// ActivityBuilder builds activity log entries
type ActivityBuilder struct {
	logger      *ActivityLogger
	description string
	logName     string
	event       string
	subject     interface{}
	causer      interface{}
	properties  map[string]interface{}
	batchID     *string
}

// Log starts building an activity log entry
func (l *ActivityLogger) Log(description string) *ActivityBuilder {
	return &ActivityBuilder{
		logger:      l,
		description: description,
		logName:     "default",
		properties:  make(map[string]interface{}),
	}
}

// PerformOn sets the subject of the activity
func (b *ActivityBuilder) PerformOn(subject interface{}) *ActivityBuilder {
	b.subject = subject
	return b
}

// CausedBy sets the causer of the activity
func (b *ActivityBuilder) CausedBy(causer interface{}) *ActivityBuilder {
	b.causer = causer
	return b
}

// WithProperties sets custom properties for the activity
func (b *ActivityBuilder) WithProperties(properties map[string]interface{}) *ActivityBuilder {
	for key, value := range properties {
		b.properties[key] = value
	}
	return b
}

// InLog sets the log name for the activity
func (b *ActivityBuilder) InLog(logName string) *ActivityBuilder {
	b.logName = logName
	return b
}

// WithEvent sets the event name for the activity
func (b *ActivityBuilder) WithEvent(event string) *ActivityBuilder {
	b.event = event
	return b
}

// InBatch sets the batch ID for the activity
func (b *ActivityBuilder) InBatch(batchID string) *ActivityBuilder {
	b.batchID = &batchID
	return b
}

// Save persists the activity log entry
func (b *ActivityBuilder) Save() error {
	activityLog := &models.ActivityLog{
		LogName:     b.logName,
		Description: b.description,
		Event:       b.event,
		Properties:  b.properties,
		BatchID:     b.batchID,
	}

	// Set subject information
	if b.subject != nil {
		subjectType, subjectID := extractModelInfo(b.subject)
		activityLog.SubjectType = subjectType
		activityLog.SubjectID = subjectID
	}

	// Set causer information
	if b.causer != nil {
		causerType, causerID := extractModelInfo(b.causer)
		activityLog.CauserType = causerType
		activityLog.CauserID = causerID
	}

	return b.logger.db.Default().Create(activityLog).Error
}

// extractModelInfo extracts type and ID from a model
func extractModelInfo(model interface{}) (string, *string) {
	v := reflect.ValueOf(model)
	t := reflect.TypeOf(model)

	// Dereference pointer if necessary
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}

	// Get model type name
	modelType := t.Name()

	// Try to get ID field
	idField := v.FieldByName("ID")
	if !idField.IsValid() {
		// Try BaseModel.ID
		baseField := v.FieldByName("BaseModel")
		if baseField.IsValid() {
			idField = baseField.FieldByName("ID")
		}
	}

	var modelID *string
	if idField.IsValid() && idField.CanInterface() {
		if id, ok := idField.Interface().(string); ok && id != "" {
			modelID = &id
		}
	}

	return modelType, modelID
}

// ActivityLogService provides higher-level activity logging functionality
type ActivityLogService struct {
	logger ActivityLoggerInterface
	db     *database.Database
}

// NewActivityLogService creates a new activity log service
func NewActivityLogService(db *database.Database) *ActivityLogService {
	return &ActivityLogService{
		logger: NewActivityLogger(db),
		db:     db,
	}
}

// LogModelCreated logs when a model is created
func (s *ActivityLogService) LogModelCreated(model interface{}, causer interface{}) error {
	attributes := extractModelAttributes(model)

	return s.logger.
		Log("created").
		PerformOn(model).
		CausedBy(causer).
		WithEvent("created").
		WithProperties(map[string]interface{}{
			"attributes": attributes,
		}).
		Save()
}

// LogModelUpdated logs when a model is updated
func (s *ActivityLogService) LogModelUpdated(model interface{}, oldAttributes map[string]interface{}, causer interface{}) error {
	newAttributes := extractModelAttributes(model)

	return s.logger.
		Log("updated").
		PerformOn(model).
		CausedBy(causer).
		WithEvent("updated").
		WithProperties(map[string]interface{}{
			"old":        oldAttributes,
			"attributes": newAttributes,
		}).
		Save()
}

// LogModelDeleted logs when a model is deleted
func (s *ActivityLogService) LogModelDeleted(model interface{}, causer interface{}) error {
	attributes := extractModelAttributes(model)

	return s.logger.
		Log("deleted").
		PerformOn(model).
		CausedBy(causer).
		WithEvent("deleted").
		WithProperties(map[string]interface{}{
			"attributes": attributes,
		}).
		Save()
}

// LogCustomActivity logs a custom activity
func (s *ActivityLogService) LogCustomActivity(description, event string, subject, causer interface{}, properties map[string]interface{}) error {
	builder := s.logger.
		Log(description).
		WithEvent(event)

	if subject != nil {
		builder = builder.PerformOn(subject)
	}

	if causer != nil {
		builder = builder.CausedBy(causer)
	}

	if properties != nil {
		builder = builder.WithProperties(properties)
	}

	return builder.Save()
}

// LogUserLogin logs user login activity
func (s *ActivityLogService) LogUserLogin(user interface{}, properties map[string]interface{}) error {
	return s.logger.
		Log("logged in").
		PerformOn(user).
		CausedBy(user).
		WithEvent("login").
		InLog("auth").
		WithProperties(properties).
		Save()
}

// LogUserLogout logs user logout activity
func (s *ActivityLogService) LogUserLogout(user interface{}, properties map[string]interface{}) error {
	return s.logger.
		Log("logged out").
		PerformOn(user).
		CausedBy(user).
		WithEvent("logout").
		InLog("auth").
		WithProperties(properties).
		Save()
}

// LogPasswordChange logs password change activity
func (s *ActivityLogService) LogPasswordChange(user interface{}, causer interface{}) error {
	return s.logger.
		Log("password changed").
		PerformOn(user).
		CausedBy(causer).
		WithEvent("password_changed").
		InLog("auth").
		Save()
}

// LogRoleAssigned logs role assignment activity
func (s *ActivityLogService) LogRoleAssigned(user interface{}, role interface{}, causer interface{}) error {
	return s.logger.
		Log("role assigned").
		PerformOn(user).
		CausedBy(causer).
		WithEvent("role_assigned").
		InLog("roles").
		WithProperties(map[string]interface{}{
			"role": extractModelAttributes(role),
		}).
		Save()
}

// LogRoleRemoved logs role removal activity
func (s *ActivityLogService) LogRoleRemoved(user interface{}, role interface{}, causer interface{}) error {
	return s.logger.
		Log("role removed").
		PerformOn(user).
		CausedBy(causer).
		WithEvent("role_removed").
		InLog("roles").
		WithProperties(map[string]interface{}{
			"role": extractModelAttributes(role),
		}).
		Save()
}

// GetActivityLogs retrieves activity logs with optional filters
func (s *ActivityLogService) GetActivityLogs(filter *models.ActivityLogFilter, limit, offset int) ([]models.ActivityLog, int64, error) {
	query := s.db.Default().Model(&models.ActivityLog{})

	// Apply filters
	if filter != nil {
		if filter.LogName != nil {
			query = query.Where("log_name = ?", *filter.LogName)
		}
		if filter.SubjectType != nil {
			query = query.Where("subject_type = ?", *filter.SubjectType)
		}
		if filter.SubjectID != nil {
			query = query.Where("subject_id = ?", *filter.SubjectID)
		}
		if filter.CauserType != nil {
			query = query.Where("causer_type = ?", *filter.CauserType)
		}
		if filter.CauserID != nil {
			query = query.Where("causer_id = ?", *filter.CauserID)
		}
		if filter.Event != nil {
			query = query.Where("event = ?", *filter.Event)
		}
		if filter.BatchID != nil {
			query = query.Where("batch_id = ?", *filter.BatchID)
		}
		if filter.DateFrom != nil {
			query = query.Where("created_at >= ?", *filter.DateFrom)
		}
		if filter.DateTo != nil {
			query = query.Where("created_at <= ?", *filter.DateTo)
		}
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get results
	var logs []models.ActivityLog
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error
	return logs, total, err
}

// GetActivitySummary gets activity summary statistics
func (s *ActivityLogService) GetActivitySummary(filter *models.ActivityLogFilter) ([]models.ActivityLogSummary, error) {
	query := s.db.Default().Model(&models.ActivityLog{}).
		Select("log_name, event, COUNT(*) as count, MAX(created_at) as last_occurred").
		Group("log_name, event")

	// Apply filters
	if filter != nil {
		if filter.LogName != nil {
			query = query.Where("log_name = ?", *filter.LogName)
		}
		if filter.DateFrom != nil {
			query = query.Where("created_at >= ?", *filter.DateFrom)
		}
		if filter.DateTo != nil {
			query = query.Where("created_at <= ?", *filter.DateTo)
		}
	}

	var summary []models.ActivityLogSummary
	err := query.Order("count DESC").Find(&summary).Error
	return summary, err
}

// CleanOldLogs removes activity logs older than the specified duration
func (s *ActivityLogService) CleanOldLogs(olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result := s.db.Default().Where("created_at < ?", cutoff).Delete(&models.ActivityLog{})
	return result.RowsAffected, result.Error
}

// StartBatch starts a new activity batch
func (s *ActivityLogService) StartBatch() string {
	return ulid.Make().String()
}

// extractModelAttributes extracts all attributes from a model using reflection
func extractModelAttributes(model interface{}) map[string]interface{} {
	attributes := make(map[string]interface{})

	v := reflect.ValueOf(model)
	t := reflect.TypeOf(model)

	// Dereference pointer if necessary
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Skip unexported fields
		if !field.CanInterface() {
			continue
		}

		// Skip certain fields
		fieldName := fieldType.Name
		if fieldName == "Password" || strings.HasSuffix(fieldName, "Token") {
			continue
		}

		// Get field value
		attributes[strings.ToLower(fieldName)] = field.Interface()
	}

	return attributes
}
