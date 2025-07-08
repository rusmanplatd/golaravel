package activity

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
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
		if causerID != "" {
			activityLog.CauserID = helpers.StringPtr(causerID)
		}
	}

	return b.logger.db.Default().Create(activityLog).Error
}

// extractModelInfo extracts type and ID from a model
func extractModelInfo(model interface{}) (string, string) {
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

	var modelID string
	if idField.IsValid() && idField.CanInterface() {
		if id, ok := idField.Interface().(string); ok && id != "" {
			modelID = id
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
		if filter.LogName != nil && *filter.LogName != "" {
			query = query.Where("log_name = ?", *filter.LogName)
		}
		if filter.SubjectType != nil && *filter.SubjectType != "" {
			query = query.Where("subject_type = ?", *filter.SubjectType)
		}
		if filter.CauserType != nil && *filter.CauserType != "" {
			query = query.Where("causer_type = ?", *filter.CauserType)
		}
		if filter.Event != nil && *filter.Event != "" {
			query = query.Where("event = ?", *filter.Event)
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
		if filter.LogName != nil && *filter.LogName != "" {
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

// GetLogNames returns all unique log names
func (s *ActivityLogService) GetLogNames() ([]string, error) {
	var logNames []string
	err := s.db.Default().Model(&models.ActivityLog{}).
		Distinct("log_name").
		Pluck("log_name", &logNames).Error
	return logNames, err
}

// GetEvents returns all unique events
func (s *ActivityLogService) GetEvents() ([]string, error) {
	var events []string
	err := s.db.Default().Model(&models.ActivityLog{}).
		Distinct("event").
		Pluck("event", &events).Error
	return events, err
}

// GetSubjectTypes returns all unique subject types
func (s *ActivityLogService) GetSubjectTypes() ([]string, error) {
	var subjectTypes []string
	err := s.db.Default().Model(&models.ActivityLog{}).
		Distinct("subject_type").
		Pluck("subject_type", &subjectTypes).Error
	return subjectTypes, err
}

// GetStats returns activity statistics
func (s *ActivityLogService) GetStats(period string, filters map[string]interface{}) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total activities
	var totalCount int64
	query := s.db.Default().Model(&models.ActivityLog{})

	// Apply period filter
	if period != "" {
		var startDate time.Time
		now := time.Now()

		switch period {
		case "today":
			startDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		case "week":
			startDate = now.AddDate(0, 0, -7)
		case "month":
			startDate = now.AddDate(0, -1, 0)
		case "year":
			startDate = now.AddDate(-1, 0, 0)
		}

		if !startDate.IsZero() {
			query = query.Where("created_at >= ?", startDate)
		}
	}

	// Apply additional filters
	if filters != nil {
		if logName, ok := filters["log_name"].(string); ok && logName != "" {
			query = query.Where("log_name = ?", logName)
		}
		if event, ok := filters["event"].(string); ok && event != "" {
			query = query.Where("event = ?", event)
		}
	}

	query.Count(&totalCount)
	stats["total_activities"] = totalCount

	// Activities by log name
	var logNameStats []struct {
		LogName string `json:"log_name"`
		Count   int64  `json:"count"`
	}
	s.db.Default().Model(&models.ActivityLog{}).
		Select("log_name, COUNT(*) as count").
		Group("log_name").
		Order("count DESC").
		Limit(10).
		Find(&logNameStats)
	stats["by_log_name"] = logNameStats

	// Activities by event
	var eventStats []struct {
		Event string `json:"event"`
		Count int64  `json:"count"`
	}
	s.db.Default().Model(&models.ActivityLog{}).
		Select("event, COUNT(*) as count").
		Group("event").
		Order("count DESC").
		Limit(10).
		Find(&eventStats)
	stats["by_event"] = eventStats

	return stats, nil
}

// Export exports activity logs in specified format
func (s *ActivityLogService) Export(format string, filters map[string]interface{}) ([]byte, error) {
	// Get activities with filters
	filter := &models.ActivityLogFilter{}
	if filters != nil {
		if logName, ok := filters["log_name"].(string); ok && logName != "" {
			filter.LogName = &logName
		}
		if event, ok := filters["event"].(string); ok && event != "" {
			filter.Event = &event
		}
	}

	activities, _, err := s.GetActivityLogs(filter, 1000, 0) // Limit to 1000 for export
	if err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return json.Marshal(activities)
	case "csv":
		// Simple CSV export
		var csv strings.Builder
		csv.WriteString("ID,Log Name,Description,Event,Subject Type,Subject ID,Causer Type,Causer ID,Created At\n")
		for _, activity := range activities {
			causerID := ""
			if activity.CauserID != nil {
				causerID = *activity.CauserID
			}
			csv.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
				activity.ID,
				activity.LogName,
				activity.Description,
				activity.Event,
				activity.SubjectType,
				activity.SubjectID,
				activity.CauserType,
				causerID,
				activity.CreatedAt.Format("2006-01-02 15:04:05"),
			))
		}
		return []byte(csv.String()), nil
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

// CleanOld removes old activity logs
func (s *ActivityLogService) CleanOld(days int, logName string) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -days)
	query := s.db.Default().Where("created_at < ?", cutoff)

	if logName != "" {
		query = query.Where("log_name = ?", logName)
	}

	result := query.Delete(&models.ActivityLog{})
	return result.RowsAffected, result.Error
}

// Helper function to handle string values (not needed anymore since we use string directly)
func stringOrEmpty(s string) string {
	return s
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
