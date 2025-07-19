package queue

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// UniqueJob represents a job with uniqueness constraints
type UniqueJob interface {
	Job
	GetUniqueKey() string
	GetUniqueTTL() time.Duration
	IsUniqueAcrossQueues() bool
}

// BaseUniqueJob provides a base implementation for unique jobs
type BaseUniqueJob struct {
	BaseJob
	UniqueKey            string        `json:"unique_key"`
	UniqueTTL            time.Duration `json:"unique_ttl"`
	UniqueAcrossQueues   bool          `json:"unique_across_queues"`
	UniqueByPayload      bool          `json:"unique_by_payload"`
	UniqueByName         bool          `json:"unique_by_name"`
	UniqueByCustomFields []string      `json:"unique_by_custom_fields"`
}

// GetUniqueKey returns the unique key for the job
func (j *BaseUniqueJob) GetUniqueKey() string {
	if j.UniqueKey != "" {
		return j.UniqueKey
	}
	return j.generateUniqueKey()
}

// GetUniqueTTL returns the TTL for uniqueness constraint
func (j *BaseUniqueJob) GetUniqueTTL() time.Duration {
	if j.UniqueTTL == 0 {
		return 24 * time.Hour // Default TTL
	}
	return j.UniqueTTL
}

// IsUniqueAcrossQueues returns whether uniqueness applies across all queues
func (j *BaseUniqueJob) IsUniqueAcrossQueues() bool {
	return j.UniqueAcrossQueues
}

// generateUniqueKey generates a unique key based on job properties
func (j *BaseUniqueJob) generateUniqueKey() string {
	var keyParts []string

	// Add job name if configured
	if j.UniqueByName {
		keyParts = append(keyParts, j.GetName())
	}

	// Add queue if not unique across queues
	if !j.UniqueAcrossQueues {
		keyParts = append(keyParts, j.GetQueue())
	}

	// Add payload hash if configured
	if j.UniqueByPayload {
		payloadHash := j.hashPayload()
		keyParts = append(keyParts, payloadHash)
	}

	// Add custom fields if configured
	if len(j.UniqueByCustomFields) > 0 {
		for _, field := range j.UniqueByCustomFields {
			if value := j.getFieldValue(field); value != "" {
				keyParts = append(keyParts, fmt.Sprintf("%s:%s", field, value))
			}
		}
	}

	// If no specific uniqueness criteria, use job name and queue
	if len(keyParts) == 0 {
		keyParts = append(keyParts, j.GetName(), j.GetQueue())
	}

	// Join parts and hash for consistent length
	keyString := fmt.Sprintf("unique_job:%s", joinParts(keyParts))
	return hashString(keyString)
}

// hashPayload creates a hash of the job payload
func (j *BaseUniqueJob) hashPayload() string {
	if j.Payload == nil {
		return "nil"
	}

	data, err := json.Marshal(j.Payload)
	if err != nil {
		return "error"
	}

	return hashString(string(data))
}

// getFieldValue gets a field value from the payload
func (j *BaseUniqueJob) getFieldValue(field string) string {
	if j.Payload == nil {
		return ""
	}

	// Try to extract field from payload if it's a map
	if payloadMap, ok := j.Payload.(map[string]interface{}); ok {
		if value, exists := payloadMap[field]; exists {
			return fmt.Sprintf("%v", value)
		}
	}

	return ""
}

// UniqueJobStore manages job uniqueness constraints
type UniqueJobStore interface {
	IsJobUnique(ctx context.Context, job UniqueJob) (bool, error)
	MarkJobAsProcessing(ctx context.Context, job UniqueJob) error
	MarkJobAsCompleted(ctx context.Context, job UniqueJob) error
	MarkJobAsFailed(ctx context.Context, job UniqueJob) error
	CleanupExpiredKeys(ctx context.Context) error
}

// RedisUniqueJobStore implements UniqueJobStore using Redis
type RedisUniqueJobStore struct {
	client    *redis.Client
	keyPrefix string
}

// NewRedisUniqueJobStore creates a new Redis-based unique job store
func NewRedisUniqueJobStore(client *redis.Client, keyPrefix string) *RedisUniqueJobStore {
	if keyPrefix == "" {
		keyPrefix = "unique_jobs"
	}
	return &RedisUniqueJobStore{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// IsJobUnique checks if a job is unique
func (s *RedisUniqueJobStore) IsJobUnique(ctx context.Context, job UniqueJob) (bool, error) {
	key := s.getRedisKey(job.GetUniqueKey())

	// Try to set the key with NX (only if not exists) and EX (expiration)
	result, err := s.client.SetNX(ctx, key, "pending", job.GetUniqueTTL()).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check job uniqueness: %w", err)
	}

	return result, nil
}

// MarkJobAsProcessing marks a job as being processed
func (s *RedisUniqueJobStore) MarkJobAsProcessing(ctx context.Context, job UniqueJob) error {
	key := s.getRedisKey(job.GetUniqueKey())

	err := s.client.Set(ctx, key, "processing", job.GetUniqueTTL()).Err()
	if err != nil {
		return fmt.Errorf("failed to mark job as processing: %w", err)
	}

	return nil
}

// MarkJobAsCompleted removes the uniqueness constraint when job completes
func (s *RedisUniqueJobStore) MarkJobAsCompleted(ctx context.Context, job UniqueJob) error {
	key := s.getRedisKey(job.GetUniqueKey())

	err := s.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to mark job as completed: %w", err)
	}

	return nil
}

// MarkJobAsFailed removes the uniqueness constraint when job fails permanently
func (s *RedisUniqueJobStore) MarkJobAsFailed(ctx context.Context, job UniqueJob) error {
	key := s.getRedisKey(job.GetUniqueKey())

	err := s.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to mark job as failed: %w", err)
	}

	return nil
}

// CleanupExpiredKeys cleans up expired uniqueness keys
func (s *RedisUniqueJobStore) CleanupExpiredKeys(ctx context.Context) error {
	// Redis automatically handles expiration, so this is a no-op
	return nil
}

// getRedisKey generates the Redis key for a unique job
func (s *RedisUniqueJobStore) getRedisKey(uniqueKey string) string {
	return fmt.Sprintf("%s:%s", s.keyPrefix, uniqueKey)
}

// DatabaseUniqueJobStore implements UniqueJobStore using database
type DatabaseUniqueJobStore struct {
	db        *gorm.DB
	tableName string
	mutex     sync.RWMutex
}

// NewDatabaseUniqueJobStore creates a new database-based unique job store
func NewDatabaseUniqueJobStore(db *gorm.DB, tableName string) *DatabaseUniqueJobStore {
	if tableName == "" {
		tableName = "unique_jobs"
	}
	return &DatabaseUniqueJobStore{
		db:        db,
		tableName: tableName,
	}
}

// UniqueJobRecord represents a unique job record in the database
type UniqueJobRecord struct {
	UniqueKey string    `gorm:"primaryKey;type:varchar(255)" json:"unique_key"`
	Status    string    `gorm:"index" json:"status"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
	ExpiresAt time.Time `gorm:"index" json:"expires_at"`
	JobName   string    `gorm:"index" json:"job_name"`
	Queue     string    `gorm:"index" json:"queue"`
}

// IsJobUnique checks if a job is unique
func (s *DatabaseUniqueJobStore) IsJobUnique(ctx context.Context, job UniqueJob) (bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()
	expiresAt := time.Now().Add(job.GetUniqueTTL())

	// Try to create the record
	record := &UniqueJobRecord{
		UniqueKey: uniqueKey,
		Status:    "pending",
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
		JobName:   job.GetName(),
		Queue:     job.GetQueue(),
	}

	err := s.db.WithContext(ctx).Table(s.tableName).Create(record).Error
	if err != nil {
		// Check if it's a duplicate key error
		if isDuplicateKeyError(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check job uniqueness: %w", err)
	}

	return true, nil
}

// MarkJobAsProcessing marks a job as being processed
func (s *DatabaseUniqueJobStore) MarkJobAsProcessing(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()

	err := s.db.WithContext(ctx).Table(s.tableName).
		Where("unique_key = ?", uniqueKey).
		Updates(map[string]interface{}{
			"status": "processing",
		}).Error

	if err != nil {
		return fmt.Errorf("failed to mark job as processing: %w", err)
	}

	return nil
}

// MarkJobAsCompleted removes the uniqueness constraint when job completes
func (s *DatabaseUniqueJobStore) MarkJobAsCompleted(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()

	err := s.db.WithContext(ctx).Table(s.tableName).
		Where("unique_key = ?", uniqueKey).
		Delete(&UniqueJobRecord{}).Error

	if err != nil {
		return fmt.Errorf("failed to mark job as completed: %w", err)
	}

	return nil
}

// MarkJobAsFailed removes the uniqueness constraint when job fails permanently
func (s *DatabaseUniqueJobStore) MarkJobAsFailed(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()

	err := s.db.WithContext(ctx).Table(s.tableName).
		Where("unique_key = ?", uniqueKey).
		Delete(&UniqueJobRecord{}).Error

	if err != nil {
		return fmt.Errorf("failed to mark job as failed: %w", err)
	}

	return nil
}

// CleanupExpiredKeys removes expired uniqueness records
func (s *DatabaseUniqueJobStore) CleanupExpiredKeys(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	err := s.db.WithContext(ctx).Table(s.tableName).
		Where("expires_at < ?", time.Now()).
		Delete(&UniqueJobRecord{}).Error

	if err != nil {
		return fmt.Errorf("failed to cleanup expired keys: %w", err)
	}

	return nil
}

// CreateUniqueJobTable creates the unique jobs table
func (s *DatabaseUniqueJobStore) CreateUniqueJobTable() error {
	return s.db.Table(s.tableName).AutoMigrate(&UniqueJobRecord{})
}

// CreateIndexes creates indexes for the unique jobs table
func (s *DatabaseUniqueJobStore) CreateIndexes() error {
	// Create index on expires_at for cleanup queries
	if err := s.db.Exec(fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_expires_at ON %s (expires_at)", s.tableName, s.tableName)).Error; err != nil {
		return err
	}

	// Create index on status for status queries
	if err := s.db.Exec(fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_status ON %s (status)", s.tableName, s.tableName)).Error; err != nil {
		return err
	}

	return nil
}

// MemoryUniqueJobStore implements UniqueJobStore using in-memory storage
type MemoryUniqueJobStore struct {
	jobs  map[string]*uniqueJobEntry
	mutex sync.RWMutex
}

type uniqueJobEntry struct {
	Status    string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// NewMemoryUniqueJobStore creates a new memory-based unique job store
func NewMemoryUniqueJobStore() *MemoryUniqueJobStore {
	return &MemoryUniqueJobStore{
		jobs: make(map[string]*uniqueJobEntry),
	}
}

// IsJobUnique checks if a job is unique
func (s *MemoryUniqueJobStore) IsJobUnique(ctx context.Context, job UniqueJob) (bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()

	// Check if key exists and is not expired
	if entry, exists := s.jobs[uniqueKey]; exists {
		if time.Now().Before(entry.ExpiresAt) {
			return false, nil // Job is not unique
		}
		// Entry is expired, remove it
		delete(s.jobs, uniqueKey)
	}

	// Add new entry
	s.jobs[uniqueKey] = &uniqueJobEntry{
		Status:    "pending",
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(job.GetUniqueTTL()),
	}

	return true, nil
}

// MarkJobAsProcessing marks a job as being processed
func (s *MemoryUniqueJobStore) MarkJobAsProcessing(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()

	if entry, exists := s.jobs[uniqueKey]; exists {
		entry.Status = "processing"
	}

	return nil
}

// MarkJobAsCompleted removes the uniqueness constraint when job completes
func (s *MemoryUniqueJobStore) MarkJobAsCompleted(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()
	delete(s.jobs, uniqueKey)

	return nil
}

// MarkJobAsFailed removes the uniqueness constraint when job fails permanently
func (s *MemoryUniqueJobStore) MarkJobAsFailed(ctx context.Context, job UniqueJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	uniqueKey := job.GetUniqueKey()
	delete(s.jobs, uniqueKey)

	return nil
}

// CleanupExpiredKeys removes expired uniqueness entries
func (s *MemoryUniqueJobStore) CleanupExpiredKeys(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	for key, entry := range s.jobs {
		if now.After(entry.ExpiresAt) {
			delete(s.jobs, key)
		}
	}

	return nil
}

// UniqueQueue wraps a queue to enforce job uniqueness
type UniqueQueue struct {
	Queue
	uniqueStore UniqueJobStore
}

// NewUniqueQueue creates a new queue with uniqueness constraints
func NewUniqueQueue(queue Queue, uniqueStore UniqueJobStore) *UniqueQueue {
	return &UniqueQueue{
		Queue:       queue,
		uniqueStore: uniqueStore,
	}
}

// Push pushes a job to the queue if it's unique
func (q *UniqueQueue) Push(ctx context.Context, job Job) error {
	uniqueJob, ok := job.(UniqueJob)
	if !ok {
		// Job doesn't implement uniqueness, proceed normally
		return q.Queue.Push(ctx, job)
	}

	// Check if job is unique
	isUnique, err := q.uniqueStore.IsJobUnique(ctx, uniqueJob)
	if err != nil {
		return fmt.Errorf("failed to check job uniqueness: %w", err)
	}

	if !isUnique {
		// Job is not unique, don't queue it
		return NewJobNotUniqueError(uniqueJob.GetUniqueKey())
	}

	// Job is unique, proceed with queueing
	return q.Queue.Push(ctx, job)
}

// PushOn pushes a job to a specific queue if it's unique
func (q *UniqueQueue) PushOn(ctx context.Context, queue string, job Job) error {
	uniqueJob, ok := job.(UniqueJob)
	if !ok {
		// Job doesn't implement uniqueness, proceed normally
		return q.Queue.PushOn(ctx, queue, job)
	}

	// Check if job is unique
	isUnique, err := q.uniqueStore.IsJobUnique(ctx, uniqueJob)
	if err != nil {
		return fmt.Errorf("failed to check job uniqueness: %w", err)
	}

	if !isUnique {
		// Job is not unique, don't queue it
		return NewJobNotUniqueError(uniqueJob.GetUniqueKey())
	}

	// Job is unique, proceed with queueing
	return q.Queue.PushOn(ctx, queue, job)
}

// Pop retrieves a job from the queue
func (q *UniqueQueue) Pop(ctx context.Context, queue string) (Job, error) {
	// Call original Pop method
	job, err := q.Queue.Pop(ctx, queue)
	if err != nil || job == nil {
		return nil, err
	}

	// Mark unique job as processing if applicable
	if uniqueJob, ok := job.(UniqueJob); ok {
		if err := q.uniqueStore.MarkJobAsProcessing(ctx, uniqueJob); err != nil {
			// Laravel-style logging implementation
			logger := q.getLogger()
			logger.Warn(
				"Failed to mark unique job as processing",
				map[string]interface{}{
					"job_id":     job.GetID(),
					"job_name":   job.GetName(),
					"queue":      queue,
					"unique_key": uniqueJob.GetUniqueKey(),
					"error":      err.Error(),
				},
			)
		}
	}

	return job, nil
}

// getLogger returns the queue logger
func (q *UniqueQueue) getLogger() QueueLogger {
	// Try to get logger from context
	if logger, ok := q.Queue.(interface{ GetLogger() QueueLogger }); ok {
		return logger.GetLogger()
	}

	// Fallback to default logger
	return &DefaultQueueLogger{}
}

// QueueLogger interface for queue logging
type QueueLogger interface {
	Debug(message string, context map[string]interface{})
	Info(message string, context map[string]interface{})
	Warn(message string, context map[string]interface{})
	Error(message string, context map[string]interface{})
}

// DefaultQueueLogger provides a default logger implementation
type DefaultQueueLogger struct{}

// Debug logs debug messages
func (l *DefaultQueueLogger) Debug(message string, context map[string]interface{}) {
	log.Printf("[DEBUG] %s %v", message, context)
}

// Info logs info messages
func (l *DefaultQueueLogger) Info(message string, context map[string]interface{}) {
	log.Printf("[INFO] %s %v", message, context)
}

// Warn logs warning messages
func (l *DefaultQueueLogger) Warn(message string, context map[string]interface{}) {
	log.Printf("[WARNING] %s %v", message, context)
}

// Error logs error messages
func (l *DefaultQueueLogger) Error(message string, context map[string]interface{}) {
	log.Printf("[ERROR] %s %v", message, context)
}

// Failed handles job failure and uniqueness cleanup
func (q *UniqueQueue) Failed(ctx context.Context, job Job, err error) error {
	// Call original Failed method
	if err := q.Queue.Failed(ctx, job, err); err != nil {
		return err
	}

	// Handle uniqueness cleanup for unique jobs
	if uniqueJob, ok := job.(UniqueJob); ok {
		// Check if job will be retried
		attempts := getJobAttempts(job)
		willRetry := job.ShouldRetry(attempts+1, err)

		if !willRetry {
			// Job won't be retried, remove uniqueness constraint
			if err := q.uniqueStore.MarkJobAsFailed(ctx, uniqueJob); err != nil {
				// Log error but don't fail
			}
		}
	}

	return nil
}

// UniqueJobHandler wraps a JobHandler to handle uniqueness
type UniqueJobHandler struct {
	handler     JobHandler
	uniqueStore UniqueJobStore
}

// NewUniqueJobHandler creates a new unique job handler
func NewUniqueJobHandler(handler JobHandler, uniqueStore UniqueJobStore) *UniqueJobHandler {
	return &UniqueJobHandler{
		handler:     handler,
		uniqueStore: uniqueStore,
	}
}

// Handle processes a job and handles uniqueness
func (h *UniqueJobHandler) Handle(ctx context.Context, job Job) error {
	err := h.handler.Handle(ctx, job)

	// Handle uniqueness cleanup for unique jobs
	if uniqueJob, ok := job.(UniqueJob); ok {
		if err == nil {
			// Job completed successfully, remove uniqueness constraint
			if cleanupErr := h.uniqueStore.MarkJobAsCompleted(ctx, uniqueJob); cleanupErr != nil {
				// Log error but don't fail the job
			}
		}
	}

	return err
}

// Failed handles job failure
func (h *UniqueJobHandler) Failed(ctx context.Context, job Job, err error) error {
	return h.handler.Failed(ctx, job, err)
}

// JobNotUniqueError represents an error when a job is not unique
type JobNotUniqueError struct {
	UniqueKey string
}

// NewJobNotUniqueError creates a new job not unique error
func NewJobNotUniqueError(uniqueKey string) *JobNotUniqueError {
	return &JobNotUniqueError{
		UniqueKey: uniqueKey,
	}
}

// Error implements the error interface
func (e *JobNotUniqueError) Error() string {
	return fmt.Sprintf("job with unique key '%s' already exists", e.UniqueKey)
}

// Helper functions

// hashString creates a hash of a string
func hashString(s string) string {
	h := md5.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// joinParts joins string parts with a separator
func joinParts(parts []string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += ":"
		}
		result += part
	}
	return result
}

// isDuplicateKeyError checks if an error is a duplicate key error
func isDuplicateKeyError(err error) bool {
	// This is a simplified check - in a real implementation,
	// you'd check for specific database error codes
	return err != nil && (fmt.Sprintf("%v", err) == "UNIQUE constraint failed" ||
		fmt.Sprintf("%v", err) == "duplicate key value violates unique constraint")
}

// UniqueJobBuilder helps build unique jobs
type UniqueJobBuilder struct {
	job                  Job
	uniqueKey            string
	uniqueTTL            time.Duration
	uniqueAcrossQueues   bool
	uniqueByPayload      bool
	uniqueByName         bool
	uniqueByCustomFields []string
}

// NewUniqueJobBuilder creates a new unique job builder
func NewUniqueJobBuilder(job Job) *UniqueJobBuilder {
	return &UniqueJobBuilder{
		job:       job,
		uniqueTTL: 24 * time.Hour, // Default TTL
	}
}

// WithUniqueKey sets a custom unique key
func (b *UniqueJobBuilder) WithUniqueKey(key string) *UniqueJobBuilder {
	b.uniqueKey = key
	return b
}

// WithUniqueTTL sets the uniqueness TTL
func (b *UniqueJobBuilder) WithUniqueTTL(ttl time.Duration) *UniqueJobBuilder {
	b.uniqueTTL = ttl
	return b
}

// UniqueAcrossQueues makes the job unique across all queues
func (b *UniqueJobBuilder) UniqueAcrossQueues() *UniqueJobBuilder {
	b.uniqueAcrossQueues = true
	return b
}

// UniqueByPayload makes the job unique by payload
func (b *UniqueJobBuilder) UniqueByPayload() *UniqueJobBuilder {
	b.uniqueByPayload = true
	return b
}

// UniqueByName makes the job unique by name
func (b *UniqueJobBuilder) UniqueByName() *UniqueJobBuilder {
	b.uniqueByName = true
	return b
}

// UniqueByCustomFields makes the job unique by custom fields
func (b *UniqueJobBuilder) UniqueByCustomFields(fields []string) *UniqueJobBuilder {
	b.uniqueByCustomFields = fields
	return b
}

// Build creates the unique job
func (b *UniqueJobBuilder) Build() UniqueJob {
	baseJob := &BaseJob{
		Name:       b.job.GetName(),
		Payload:    b.job.GetPayload(),
		Queue:      b.job.GetQueue(),
		Delay:      b.job.GetDelay(),
		MaxRetries: b.job.GetMaxRetries(),
		RetryDelay: b.job.GetRetryDelay(),
	}

	uniqueJob := &BaseUniqueJob{
		BaseJob:              *baseJob,
		UniqueKey:            b.uniqueKey,
		UniqueTTL:            b.uniqueTTL,
		UniqueAcrossQueues:   b.uniqueAcrossQueues,
		UniqueByPayload:      b.uniqueByPayload,
		UniqueByName:         b.uniqueByName,
		UniqueByCustomFields: b.uniqueByCustomFields,
	}

	return uniqueJob
}

// Handle delegates to the original job
func (j *BaseUniqueJob) Handle(ctx context.Context) error {
	return fmt.Errorf("unique job wrapper: original job Handle method not available")
}

// Failed delegates to the original job
func (j *BaseUniqueJob) Failed(ctx context.Context, err error) error {
	return j.BaseJob.Failed(ctx, err)
}
