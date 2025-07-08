package repositories

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// ActivityLogRepositoryInterface defines the interface for activity log repository
type ActivityLogRepositoryInterface interface {
	BaseRepositoryInterface

	// Core CRUD operations
	CreateActivityLog(log *models.ActivityLog) error
	GetActivityLogByID(id string) (*models.ActivityLog, error)
	UpdateActivityLog(log *models.ActivityLog) error
	DeleteActivityLog(id string) error

	// Query operations
	GetActivityLogs(filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	GetActivityLogsWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error)
	GetActivityLogsBySubject(subjectType, subjectID string, page, perPage int) (*PaginationResult, error)
	GetActivityLogsByCauser(causerType, causerID string, page, perPage int) (*PaginationResult, error)
	GetActivityLogsByLogName(logName string, page, perPage int) (*PaginationResult, error)
	GetActivityLogsByEvent(event string, page, perPage int) (*PaginationResult, error)
	GetActivityLogsByBatch(batchID string) ([]models.ActivityLog, error)
	GetActivityLogsByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error)

	// Statistics and analytics
	GetActivityLogStats(filters map[string]interface{}) (*models.ActivityLogStats, error)
	GetLogNamesList() ([]string, error)
	GetEventsList() ([]string, error)
	GetSubjectTypesList() ([]string, error)
	GetCauserTypesList() ([]string, error)
	GetRecentActivity(limit int) ([]models.ActivityLog, error)
	GetActivityCountByLogName() (map[string]int64, error)
	GetActivityCountByEvent() (map[string]int64, error)
	GetActivityCountBySubject() (map[string]int64, error)
	GetActivityCountByCauser() (map[string]int64, error)

	// Batch operations
	CreateBatch(logs []models.ActivityLog) error
	GetBatchInfo(batchID string) (map[string]interface{}, error)
	DeleteBatch(batchID string) error

	// Cleanup operations
	CleanupOldLogs(olderThan time.Time) (int64, error)
	CleanupByLogName(logName string, olderThan time.Time) (int64, error)

	// Advanced queries
	SearchActivityLogs(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	GetActivityLogsByUser(userID string, page, perPage int) (*PaginationResult, error)
	GetUserActivitySummary(userID string, from, to time.Time) (map[string]interface{}, error)
}

// ActivityLogRepository implements the activity log repository interface
type ActivityLogRepository struct {
	*BaseRepository
}

// NewActivityLogRepository creates a new activity log repository instance
func NewActivityLogRepository(db *database.Database) ActivityLogRepositoryInterface {
	return &ActivityLogRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// CreateActivityLog creates a new activity log
func (r *ActivityLogRepository) CreateActivityLog(log *models.ActivityLog) error {
	return r.Create(log)
}

// GetActivityLogByID retrieves an activity log by ID
func (r *ActivityLogRepository) GetActivityLogByID(id string) (*models.ActivityLog, error) {
	var log models.ActivityLog
	err := r.FindByID(id, &log)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

// UpdateActivityLog updates an existing activity log
func (r *ActivityLogRepository) UpdateActivityLog(log *models.ActivityLog) error {
	return r.Update(log)
}

// DeleteActivityLog deletes an activity log by ID
func (r *ActivityLogRepository) DeleteActivityLog(id string) error {
	return r.Delete(id)
}

// GetActivityLogs retrieves activity logs with filters and pagination
func (r *ActivityLogRepository) GetActivityLogs(filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.ActivityLog{})

	// Apply filters
	query = r.applyFilters(query, filters)

	// Order by created_at descending
	query = query.Order("created_at DESC")

	var logs []models.ActivityLog

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Find(&logs).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        logs,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// GetActivityLogsWithCursor retrieves activity logs with cursor-based pagination
func (r *ActivityLogRepository) GetActivityLogsWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.ActivityLog{})

	// Apply filters
	query = r.applyFilters(query, filters)

	// Apply cursor
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Order and limit
	query = query.Order("id ASC").Limit(limit + 1)

	var logs []models.ActivityLog
	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}

	hasMore := len(logs) > limit
	if hasMore {
		logs = logs[:limit]
	}

	var nextCursor *string
	if hasMore && len(logs) > 0 {
		nextCursor = &logs[len(logs)-1].ID
	}

	return &CursorPaginationResult{
		Data:       logs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetActivityLogsBySubject retrieves activity logs for a specific subject
func (r *ActivityLogRepository) GetActivityLogsBySubject(subjectType, subjectID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"subject_type": subjectType,
		"subject_id":   subjectID,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetActivityLogsByCauser retrieves activity logs for a specific causer
func (r *ActivityLogRepository) GetActivityLogsByCauser(causerType, causerID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"causer_type": causerType,
		"causer_id":   causerID,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetActivityLogsByLogName retrieves activity logs by log name
func (r *ActivityLogRepository) GetActivityLogsByLogName(logName string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"log_name": logName,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetActivityLogsByEvent retrieves activity logs by event type
func (r *ActivityLogRepository) GetActivityLogsByEvent(event string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"event": event,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetActivityLogsByBatch retrieves activity logs by batch ID
func (r *ActivityLogRepository) GetActivityLogsByBatch(batchID string) ([]models.ActivityLog, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var logs []models.ActivityLog
	err := db.Where("batch_id = ?", batchID).Order("created_at ASC").Find(&logs).Error
	return logs, err
}

// GetActivityLogsByDateRange retrieves activity logs within a date range
func (r *ActivityLogRepository) GetActivityLogsByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"date_from": from,
		"date_to":   to,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetActivityLogStats retrieves activity log statistics
func (r *ActivityLogRepository) GetActivityLogStats(filters map[string]interface{}) (*models.ActivityLogStats, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	stats := &models.ActivityLogStats{
		LogsByName:    make(map[string]int64),
		LogsByEvent:   make(map[string]int64),
		LogsBySubject: make(map[string]int64),
		LogsByCauser:  make(map[string]int64),
		TimeRange:     make(map[string]interface{}),
	}

	query := db.Model(&models.ActivityLog{})
	query = r.applyFilters(query, filters)

	// Total count
	if err := query.Count(&stats.TotalLogs).Error; err != nil {
		return nil, err
	}

	// Get recent activity
	recentLogs := make([]models.ActivityLog, 0)
	if err := query.Order("created_at DESC").Limit(10).Find(&recentLogs).Error; err != nil {
		return nil, err
	}
	stats.RecentActivity = recentLogs

	// Get counts by log name
	logNameCounts, err := r.GetActivityCountByLogName()
	if err != nil {
		return nil, err
	}
	stats.LogsByName = logNameCounts

	// Get counts by event
	eventCounts, err := r.GetActivityCountByEvent()
	if err != nil {
		return nil, err
	}
	stats.LogsByEvent = eventCounts

	// Get counts by subject
	subjectCounts, err := r.GetActivityCountBySubject()
	if err != nil {
		return nil, err
	}
	stats.LogsBySubject = subjectCounts

	// Get counts by causer
	causerCounts, err := r.GetActivityCountByCauser()
	if err != nil {
		return nil, err
	}
	stats.LogsByCauser = causerCounts

	// Get time range
	var minTime, maxTime time.Time
	if err := query.Select("MIN(created_at) as min_time, MAX(created_at) as max_time").
		Scan(&struct {
			MinTime time.Time `json:"min_time"`
			MaxTime time.Time `json:"max_time"`
		}{MinTime: minTime, MaxTime: maxTime}).Error; err != nil {
		return nil, err
	}
	stats.TimeRange["from"] = minTime
	stats.TimeRange["to"] = maxTime

	return stats, nil
}

// GetLogNamesList retrieves a list of unique log names
func (r *ActivityLogRepository) GetLogNamesList() ([]string, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var logNames []string
	err := db.Model(&models.ActivityLog{}).
		Distinct("log_name").
		Where("log_name IS NOT NULL AND log_name != ''").
		Order("log_name ASC").
		Pluck("log_name", &logNames).Error
	return logNames, err
}

// GetEventsList retrieves a list of unique events
func (r *ActivityLogRepository) GetEventsList() ([]string, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var events []string
	err := db.Model(&models.ActivityLog{}).
		Distinct("event").
		Where("event IS NOT NULL AND event != ''").
		Order("event ASC").
		Pluck("event", &events).Error
	return events, err
}

// GetSubjectTypesList retrieves a list of unique subject types
func (r *ActivityLogRepository) GetSubjectTypesList() ([]string, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var subjectTypes []string
	err := db.Model(&models.ActivityLog{}).
		Distinct("subject_type").
		Where("subject_type IS NOT NULL AND subject_type != ''").
		Order("subject_type ASC").
		Pluck("subject_type", &subjectTypes).Error
	return subjectTypes, err
}

// GetCauserTypesList retrieves a list of unique causer types
func (r *ActivityLogRepository) GetCauserTypesList() ([]string, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var causerTypes []string
	err := db.Model(&models.ActivityLog{}).
		Distinct("causer_type").
		Where("causer_type IS NOT NULL AND causer_type != ''").
		Order("causer_type ASC").
		Pluck("causer_type", &causerTypes).Error
	return causerTypes, err
}

// GetRecentActivity retrieves recent activity logs
func (r *ActivityLogRepository) GetRecentActivity(limit int) ([]models.ActivityLog, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var logs []models.ActivityLog
	err := db.Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

// GetActivityCountByLogName retrieves activity count grouped by log name
func (r *ActivityLogRepository) GetActivityCountByLogName() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		LogName string `json:"log_name"`
		Count   int64  `json:"count"`
	}

	err := db.Model(&models.ActivityLog{}).
		Select("log_name, COUNT(*) as count").
		Group("log_name").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.LogName] = result.Count
	}
	return counts, nil
}

// GetActivityCountByEvent retrieves activity count grouped by event
func (r *ActivityLogRepository) GetActivityCountByEvent() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Event string `json:"event"`
		Count int64  `json:"count"`
	}

	err := db.Model(&models.ActivityLog{}).
		Select("event, COUNT(*) as count").
		Group("event").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.Event] = result.Count
	}
	return counts, nil
}

// GetActivityCountBySubject retrieves activity count grouped by subject type
func (r *ActivityLogRepository) GetActivityCountBySubject() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		SubjectType string `json:"subject_type"`
		Count       int64  `json:"count"`
	}

	err := db.Model(&models.ActivityLog{}).
		Select("subject_type, COUNT(*) as count").
		Group("subject_type").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.SubjectType] = result.Count
	}
	return counts, nil
}

// GetActivityCountByCauser retrieves activity count grouped by causer type
func (r *ActivityLogRepository) GetActivityCountByCauser() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		CauserType string `json:"causer_type"`
		Count      int64  `json:"count"`
	}

	err := db.Model(&models.ActivityLog{}).
		Select("causer_type, COUNT(*) as count").
		Group("causer_type").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.CauserType] = result.Count
	}
	return counts, nil
}

// CreateBatch creates multiple activity logs in a batch
func (r *ActivityLogRepository) CreateBatch(logs []models.ActivityLog) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.CreateInBatches(logs, 100).Error
}

// GetBatchInfo retrieves information about a batch
func (r *ActivityLogRepository) GetBatchInfo(batchID string) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var result struct {
		Count    int64     `json:"count"`
		FirstLog time.Time `json:"first_log"`
		LastLog  time.Time `json:"last_log"`
		LogNames string    `json:"log_names"`
		Events   string    `json:"events"`
	}

	err := db.Model(&models.ActivityLog{}).
		Select("COUNT(*) as count, MIN(created_at) as first_log, MAX(created_at) as last_log, GROUP_CONCAT(DISTINCT log_name) as log_names, GROUP_CONCAT(DISTINCT event) as events").
		Where("batch_id = ?", batchID).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"batch_id":  batchID,
		"count":     result.Count,
		"first_log": result.FirstLog,
		"last_log":  result.LastLog,
		"log_names": result.LogNames,
		"events":    result.Events,
	}, nil
}

// DeleteBatch deletes all activity logs in a batch
func (r *ActivityLogRepository) DeleteBatch(batchID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("batch_id = ?", batchID).Delete(&models.ActivityLog{}).Error
}

// CleanupOldLogs removes activity logs older than the specified time
func (r *ActivityLogRepository) CleanupOldLogs(olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("created_at < ?", olderThan).Delete(&models.ActivityLog{})
	return result.RowsAffected, result.Error
}

// CleanupByLogName removes activity logs by log name older than the specified time
func (r *ActivityLogRepository) CleanupByLogName(logName string, olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("log_name = ? AND created_at < ?", logName, olderThan).Delete(&models.ActivityLog{})
	return result.RowsAffected, result.Error
}

// SearchActivityLogs searches activity logs by description or properties
func (r *ActivityLogRepository) SearchActivityLogs(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	dbQuery := db.Model(&models.ActivityLog{})

	// Apply search query
	if query != "" {
		dbQuery = dbQuery.Where("description ILIKE ? OR properties::text ILIKE ?", "%"+query+"%", "%"+query+"%")
	}

	// Apply filters
	dbQuery = r.applyFilters(dbQuery, filters)

	// Order by created_at descending
	dbQuery = dbQuery.Order("created_at DESC")

	var logs []models.ActivityLog

	// Get total count
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := dbQuery.Offset(offset).Limit(perPage).Find(&logs).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        logs,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// GetActivityLogsByUser retrieves activity logs for a specific user
func (r *ActivityLogRepository) GetActivityLogsByUser(userID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"causer_type": models.CauserTypeUser,
		"causer_id":   userID,
	}
	return r.GetActivityLogs(filters, page, perPage)
}

// GetUserActivitySummary retrieves activity summary for a specific user
func (r *ActivityLogRepository) GetUserActivitySummary(userID string, from, to time.Time) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.ActivityLog{}).
		Where("causer_type = ? AND causer_id = ?", models.CauserTypeUser, userID).
		Where("created_at BETWEEN ? AND ?", from, to)

	var summary struct {
		TotalLogs    int64     `json:"total_logs"`
		UniqueEvents int64     `json:"unique_events"`
		FirstLog     time.Time `json:"first_log"`
		LastLog      time.Time `json:"last_log"`
	}

	err := query.Select("COUNT(*) as total_logs, COUNT(DISTINCT event) as unique_events, MIN(created_at) as first_log, MAX(created_at) as last_log").
		Scan(&summary).Error
	if err != nil {
		return nil, err
	}

	// Get event breakdown
	var eventCounts []struct {
		Event string `json:"event"`
		Count int64  `json:"count"`
	}
	err = query.Select("event, COUNT(*) as count").
		Group("event").
		Order("count DESC").
		Scan(&eventCounts).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"user_id":       userID,
		"period":        map[string]interface{}{"from": from, "to": to},
		"total_logs":    summary.TotalLogs,
		"unique_events": summary.UniqueEvents,
		"first_log":     summary.FirstLog,
		"last_log":      summary.LastLog,
		"event_counts":  eventCounts,
	}, nil
}

// applyFilters applies filters to the query
func (r *ActivityLogRepository) applyFilters(query *gorm.DB, filters map[string]interface{}) *gorm.DB {
	for key, value := range filters {
		switch key {
		case "log_name":
			query = query.Where("log_name = ?", value)
		case "subject_type":
			query = query.Where("subject_type = ?", value)
		case "subject_id":
			query = query.Where("subject_id = ?", value)
		case "causer_type":
			query = query.Where("causer_type = ?", value)
		case "causer_id":
			query = query.Where("causer_id = ?", value)
		case "event":
			query = query.Where("event = ?", value)
		case "batch_id":
			query = query.Where("batch_id = ?", value)
		case "date_from":
			query = query.Where("created_at >= ?", value)
		case "date_to":
			query = query.Where("created_at <= ?", value)
		}
	}
	return query
}
