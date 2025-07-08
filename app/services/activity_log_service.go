package services

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ActivityLogServiceInterface defines the contract for activity log management
type ActivityLogServiceInterface interface {
	BaseServiceInterface

	// Core logging methods
	Log(description string) *ActivityBuilder
	LogActivity(ctx context.Context, log *models.ActivityLog) error
	LogWithSubject(ctx context.Context, description string, subject interface{}) error
	LogWithCauser(ctx context.Context, description string, causer interface{}) error
	LogWithProperties(ctx context.Context, description string, properties map[string]interface{}) error
	LogEvent(ctx context.Context, event string, subject interface{}, causer interface{}, properties map[string]interface{}) error

	// Batch operations
	LogBatch(ctx context.Context, logs []*models.ActivityLog) error
	StartBatch(ctx context.Context) (string, error)
	EndBatch(ctx context.Context, batchID string) error

	// Retrieval methods
	GetActivityLogs(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error)
	GetActivityLogByID(ctx context.Context, id string) (*models.ActivityLog, error)
	GetActivityLogsBySubject(ctx context.Context, subjectType, subjectID string, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByCauser(ctx context.Context, causerType, causerID string, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByEvent(ctx context.Context, event string, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByLogName(ctx context.Context, logName string, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByBatch(ctx context.Context, batchID string, page, limit int) (*repositories.PaginationResult, error)

	// Search and filtering
	SearchActivityLogs(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error)
	FilterActivityLogs(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByUser(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error)
	GetActivityLogsByModel(ctx context.Context, modelType string, page, limit int) (*repositories.PaginationResult, error)

	// Statistics and analytics
	GetActivityLogStats(ctx context.Context) (map[string]interface{}, error)
	GetActivityLogStatsByEvent(ctx context.Context) (map[string]interface{}, error)
	GetActivityLogStatsByUser(ctx context.Context) (map[string]interface{}, error)
	GetActivityLogStatsByModel(ctx context.Context) (map[string]interface{}, error)
	GetActivityLogStatsByDate(ctx context.Context, days int) (map[string]interface{}, error)
	GetTopActiveUsers(ctx context.Context, limit int) ([]map[string]interface{}, error)
	GetTopEvents(ctx context.Context, limit int) ([]map[string]interface{}, error)
	GetUserActivitySummary(ctx context.Context, userID string, days int) (map[string]interface{}, error)

	// Cleanup and maintenance
	CleanupOldLogs(ctx context.Context, olderThan time.Duration) (int64, error)
	CleanupLogsByEvent(ctx context.Context, event string, olderThan time.Duration) (int64, error)
	CleanupLogsByUser(ctx context.Context, userID string, olderThan time.Duration) (int64, error)
	PurgeAllLogs(ctx context.Context) (int64, error)

	// Export functionality
	ExportActivityLogs(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error)
	ExportUserActivity(ctx context.Context, userID string, format string, days int) (interface{}, error)

	// Audit trail methods
	GetAuditTrail(ctx context.Context, subjectType, subjectID string) ([]*models.ActivityLog, error)
	GetChangeHistory(ctx context.Context, subjectType, subjectID string) ([]*models.ActivityLog, error)
	GetSecurityEvents(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetFailedLoginAttempts(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetPermissionChanges(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)

	// Utility methods
	GetLogNames(ctx context.Context) ([]string, error)
	GetEvents(ctx context.Context) ([]string, error)
	GetSubjectTypes(ctx context.Context) ([]string, error)
	GetCauserTypes(ctx context.Context) ([]string, error)
}

// ActivityBuilder provides a fluent interface for building activity logs
type ActivityBuilder struct {
	log     *models.ActivityLog
	service *ActivityLogService
}

// ActivityLogService implements activity log management
type ActivityLogService struct {
	*BaseService
	activityLogRepo repositories.ActivityLogRepositoryInterface
	validator       *validator.Validate
}

// NewActivityLogService creates a new activity log service
func NewActivityLogService(
	db *database.Database,
	logger logger.Logger,
	activityLogRepo repositories.ActivityLogRepositoryInterface,
) ActivityLogServiceInterface {
	return &ActivityLogService{
		BaseService:     NewBaseService(db, logger),
		activityLogRepo: activityLogRepo,
		validator:       validator.New(),
	}
}

// Log creates a new activity builder
func (s *ActivityLogService) Log(description string) *ActivityBuilder {
	return &ActivityBuilder{
		log: &models.ActivityLog{
			Description: description,
			LogName:     "default",
		},
		service: s,
	}
}

// Activity builder methods
func (b *ActivityBuilder) PerformOn(subject interface{}) *ActivityBuilder {
	if subject != nil {
		b.log.SubjectType = fmt.Sprintf("%T", subject)
		if model, ok := subject.(models.BaseModel); ok {
			b.log.SubjectID = model.ID
		}
	}
	return b
}

func (b *ActivityBuilder) CausedBy(causer interface{}) *ActivityBuilder {
	if causer != nil {
		b.log.CauserType = fmt.Sprintf("%T", causer)
		if model, ok := causer.(models.BaseModel); ok {
			b.log.CauserID = helpers.StringPtr(model.ID)
		}
	}
	return b
}

func (b *ActivityBuilder) WithProperties(properties map[string]interface{}) *ActivityBuilder {
	b.log.Properties = properties
	return b
}

func (b *ActivityBuilder) InLog(logName string) *ActivityBuilder {
	b.log.LogName = logName
	return b
}

func (b *ActivityBuilder) WithEvent(event string) *ActivityBuilder {
	b.log.Event = event
	return b
}

func (b *ActivityBuilder) InBatch(batchID string) *ActivityBuilder {
	b.log.BatchID = &batchID
	return b
}

func (b *ActivityBuilder) Save() error {
	return b.service.LogActivity(context.Background(), b.log)
}

// Core logging methods
func (s *ActivityLogService) LogActivity(ctx context.Context, log *models.ActivityLog) error {
	if err := s.validator.Struct(log); err != nil {
		return s.HandleError(err, "validation failed for activity log")
	}

	if err := s.activityLogRepo.Create(log); err != nil {
		return s.HandleError(err, "failed to create activity log")
	}

	s.LogInfo("Activity logged successfully", logger.String("description", log.Description))
	return nil
}

func (s *ActivityLogService) LogWithSubject(ctx context.Context, description string, subject interface{}) error {
	return s.Log(description).PerformOn(subject).Save()
}

func (s *ActivityLogService) LogWithCauser(ctx context.Context, description string, causer interface{}) error {
	return s.Log(description).CausedBy(causer).Save()
}

func (s *ActivityLogService) LogWithProperties(ctx context.Context, description string, properties map[string]interface{}) error {
	return s.Log(description).WithProperties(properties).Save()
}

func (s *ActivityLogService) LogEvent(ctx context.Context, event string, subject interface{}, causer interface{}, properties map[string]interface{}) error {
	return s.Log(event).
		PerformOn(subject).
		CausedBy(causer).
		WithProperties(properties).
		WithEvent(event).
		Save()
}

// Batch operations
func (s *ActivityLogService) LogBatch(ctx context.Context, logs []*models.ActivityLog) error {
	// Convert to slice of models.ActivityLog for the repository
	logSlice := make([]models.ActivityLog, len(logs))
	for i, log := range logs {
		logSlice[i] = *log
	}
	return s.activityLogRepo.CreateBatch(logSlice)
}

func (s *ActivityLogService) StartBatch(ctx context.Context) (string, error) {
	// Generate a new batch ID using ULID
	batchID := ulid.Make().String()
	return batchID, nil
}

func (s *ActivityLogService) EndBatch(ctx context.Context, batchID string) error {
	// Mark batch as completed - this could update a batch status table if needed
	return nil
}

// Retrieval methods
func (s *ActivityLogService) GetActivityLogs(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogs(map[string]interface{}{}, page, limit)
}

func (s *ActivityLogService) GetActivityLogsPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsWithCursor(map[string]interface{}{}, cursor, limit)
}

func (s *ActivityLogService) GetActivityLogByID(ctx context.Context, id string) (*models.ActivityLog, error) {
	return s.activityLogRepo.GetActivityLogByID(id)
}

func (s *ActivityLogService) GetActivityLogsBySubject(ctx context.Context, subjectType, subjectID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsBySubject(subjectType, subjectID, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByCauser(ctx context.Context, causerType, causerID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsByCauser(causerType, causerID, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByEvent(ctx context.Context, event string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsByEvent(event, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByLogName(ctx context.Context, logName string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsByLogName(logName, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByBatch(ctx context.Context, batchID string, page, limit int) (*repositories.PaginationResult, error) {
	logs, err := s.activityLogRepo.GetActivityLogsByBatch(batchID)
	if err != nil {
		return nil, err
	}

	// Convert to pagination result
	total := int64(len(logs))
	return &repositories.PaginationResult{
		Data:        logs,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        1,
		To:          int(total),
	}, nil
}

// Search and filtering
func (s *ActivityLogService) SearchActivityLogs(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.SearchActivityLogs(query, map[string]interface{}{}, page, limit)
}

func (s *ActivityLogService) FilterActivityLogs(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogs(filters, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsByDateRange(startDate, endDate, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByUser(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.activityLogRepo.GetActivityLogsByUser(userID, page, limit)
}

func (s *ActivityLogService) GetActivityLogsByModel(ctx context.Context, modelType string, page, limit int) (*repositories.PaginationResult, error) {
	filters := map[string]interface{}{
		"subject_type": modelType,
	}
	return s.activityLogRepo.GetActivityLogs(filters, page, limit)
}

// Statistics and analytics
func (s *ActivityLogService) GetActivityLogStats(ctx context.Context) (map[string]interface{}, error) {
	stats, err := s.activityLogRepo.GetActivityLogStats(map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	// Convert to map
	return map[string]interface{}{
		"total_logs":      stats.TotalLogs,
		"logs_by_name":    stats.LogsByName,
		"logs_by_event":   stats.LogsByEvent,
		"logs_by_subject": stats.LogsBySubject,
		"logs_by_causer":  stats.LogsByCauser,
		"recent_activity": stats.RecentActivity,
		"time_range":      stats.TimeRange,
	}, nil
}

func (s *ActivityLogService) GetActivityLogStatsByEvent(ctx context.Context) (map[string]interface{}, error) {
	counts, err := s.activityLogRepo.GetActivityCountByEvent()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"by_event": counts}, nil
}

func (s *ActivityLogService) GetActivityLogStatsByUser(ctx context.Context) (map[string]interface{}, error) {
	// This would need to be implemented in the repository
	return map[string]interface{}{}, nil
}

func (s *ActivityLogService) GetActivityLogStatsByModel(ctx context.Context) (map[string]interface{}, error) {
	counts, err := s.activityLogRepo.GetActivityCountBySubject()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"by_subject_type": counts}, nil
}

func (s *ActivityLogService) GetActivityLogStatsByDate(ctx context.Context, days int) (map[string]interface{}, error) {
	// This would need to be implemented in the repository
	return map[string]interface{}{}, nil
}

func (s *ActivityLogService) GetTopActiveUsers(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	// This would need to be implemented in the repository
	return []map[string]interface{}{}, nil
}

func (s *ActivityLogService) GetTopEvents(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	// This would need to be implemented in the repository
	return []map[string]interface{}{}, nil
}

func (s *ActivityLogService) GetUserActivitySummary(ctx context.Context, userID string, days int) (map[string]interface{}, error) {
	startDate := time.Now().AddDate(0, 0, -days)
	endDate := time.Now()
	return s.activityLogRepo.GetUserActivitySummary(userID, startDate, endDate)
}

// Cleanup and maintenance
func (s *ActivityLogService) CleanupOldLogs(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	return s.activityLogRepo.CleanupOldLogs(cutoff)
}

func (s *ActivityLogService) CleanupLogsByEvent(ctx context.Context, event string, olderThan time.Duration) (int64, error) {
	// This would need to be implemented in the repository
	return 0, nil
}

func (s *ActivityLogService) CleanupLogsByUser(ctx context.Context, userID string, olderThan time.Duration) (int64, error) {
	// This would need to be implemented in the repository
	return 0, nil
}

func (s *ActivityLogService) PurgeAllLogs(ctx context.Context) (int64, error) {
	// This would need to be implemented in the repository
	return 0, nil
}

// Export functionality
func (s *ActivityLogService) ExportActivityLogs(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error) {
	// This would need to be implemented
	return nil, nil
}

func (s *ActivityLogService) ExportUserActivity(ctx context.Context, userID string, format string, days int) (interface{}, error) {
	// This would need to be implemented
	return nil, nil
}

// Audit trail methods
func (s *ActivityLogService) GetAuditTrail(ctx context.Context, subjectType, subjectID string) ([]*models.ActivityLog, error) {
	result, err := s.activityLogRepo.GetActivityLogsBySubject(subjectType, subjectID, 1, 1000)
	if err != nil {
		return nil, err
	}

	logs := make([]*models.ActivityLog, len(result.Data.([]models.ActivityLog)))
	for i, log := range result.Data.([]models.ActivityLog) {
		logs[i] = &log
	}
	return logs, nil
}

func (s *ActivityLogService) GetChangeHistory(ctx context.Context, subjectType, subjectID string) ([]*models.ActivityLog, error) {
	return s.GetAuditTrail(ctx, subjectType, subjectID)
}

func (s *ActivityLogService) GetSecurityEvents(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	filters := map[string]interface{}{
		"log_name": "security",
	}
	return s.activityLogRepo.GetActivityLogs(filters, page, limit)
}

func (s *ActivityLogService) GetFailedLoginAttempts(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	filters := map[string]interface{}{
		"event": "login_failed",
	}
	return s.activityLogRepo.GetActivityLogs(filters, page, limit)
}

func (s *ActivityLogService) GetPermissionChanges(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	filters := map[string]interface{}{
		"log_name": "permissions",
	}
	return s.activityLogRepo.GetActivityLogs(filters, page, limit)
}

// Utility methods
func (s *ActivityLogService) GetLogNames(ctx context.Context) ([]string, error) {
	return s.activityLogRepo.GetLogNamesList()
}

func (s *ActivityLogService) GetEvents(ctx context.Context) ([]string, error) {
	return s.activityLogRepo.GetEventsList()
}

func (s *ActivityLogService) GetSubjectTypes(ctx context.Context) ([]string, error) {
	return s.activityLogRepo.GetSubjectTypesList()
}

func (s *ActivityLogService) GetCauserTypes(ctx context.Context) ([]string, error) {
	return s.activityLogRepo.GetCauserTypesList()
}
