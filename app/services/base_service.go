package services

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// BaseServiceInterface defines common service methods
type BaseServiceInterface interface {
	SetDB(db *database.Database)
	SetLogger(logger logger.Logger)
	SetContext(ctx context.Context)
	GetDB() *database.Database
	GetLogger() logger.Logger
	GetContext() context.Context
}

// BaseService provides common functionality for all services
type BaseService struct {
	db     *database.Database
	logger logger.Logger
	ctx    context.Context
}

// NewBaseService creates a new base service instance
func NewBaseService(db *database.Database, logger logger.Logger) *BaseService {
	return &BaseService{
		db:     db,
		logger: logger,
		ctx:    context.Background(),
	}
}

// SetDB sets the database instance
func (s *BaseService) SetDB(db *database.Database) {
	s.db = db
}

// SetLogger sets the logger instance
func (s *BaseService) SetLogger(logger logger.Logger) {
	s.logger = logger
}

// SetContext sets the context
func (s *BaseService) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// GetDB returns the database instance
func (s *BaseService) GetDB() *database.Database {
	return s.db
}

// GetLogger returns the logger instance
func (s *BaseService) GetLogger() logger.Logger {
	return s.logger
}

// GetContext returns the context
func (s *BaseService) GetContext() context.Context {
	return s.ctx
}

// Transaction executes a function within a database transaction
func (s *BaseService) Transaction(fn func(*gorm.DB) error) error {
	if s.db == nil {
		return errors.New("database not initialized")
	}
	return s.db.Transaction(fn)
}

// LogInfo logs an info message
func (s *BaseService) LogInfo(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Info(message, fields...)
	}
}

// LogError logs an error message
func (s *BaseService) LogError(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Error(message, fields...)
	}
}

// LogWarning logs a warning message
func (s *BaseService) LogWarning(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Warn(message, fields...)
	}
}

// LogDebug logs a debug message
func (s *BaseService) LogDebug(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Debug(message, fields...)
	}
}

// WithContext returns a new service instance with the given context
func (s *BaseService) WithContext(ctx context.Context) *BaseService {
	return &BaseService{
		db:     s.db,
		logger: s.logger,
		ctx:    ctx,
	}
}

// HandleError handles and logs errors consistently
func (s *BaseService) HandleError(err error, message string, fields ...logger.Field) error {
	if err == nil {
		return nil
	}

	// Add error to fields
	errorFields := append(fields, logger.ErrorField(err))
	s.LogError(message, errorFields...)

	return fmt.Errorf("%s: %w", message, err)
}

// ValidateRequired validates that required fields are not empty
func (s *BaseService) ValidateRequired(fields map[string]interface{}) error {
	var missingFields []string

	for name, value := range fields {
		if value == nil {
			missingFields = append(missingFields, name)
			continue
		}

		switch v := value.(type) {
		case string:
			if v == "" {
				missingFields = append(missingFields, name)
			}
		case *string:
			if v == nil || *v == "" {
				missingFields = append(missingFields, name)
			}
		}
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("required fields are missing: %v", missingFields)
	}

	return nil
}
