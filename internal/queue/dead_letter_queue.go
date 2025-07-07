package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeadLetterQueue represents a dead letter queue for failed jobs
type DeadLetterQueue interface {
	// Add a job to the dead letter queue
	Add(ctx context.Context, job *Job, reason string, metadata map[string]interface{}) error

	// Get jobs from the dead letter queue
	Get(ctx context.Context, limit int) ([]*DeadLetterJob, error)

	// Remove a job from the dead letter queue
	Remove(ctx context.Context, jobID string) error

	// Retry a job from the dead letter queue
	Retry(ctx context.Context, jobID string, targetQueue Queue) error

	// Purge all jobs from the dead letter queue
	Purge(ctx context.Context) error

	// Count jobs in the dead letter queue
	Count(ctx context.Context) (int64, error)

	// Get jobs with pagination
	GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error)
}

// DeadLetterJob represents a job in the dead letter queue
type DeadLetterJob struct {
	ID            string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	OriginalJobID string                 `json:"original_job_id" gorm:"type:char(26);index"`
	QueueName     string                 `json:"queue_name" gorm:"index"`
	JobType       string                 `json:"job_type" gorm:"index"`
	Payload       string                 `json:"payload" gorm:"type:text"`
	Attempts      int                    `json:"attempts"`
	MaxAttempts   int                    `json:"max_attempts"`
	FailureReason string                 `json:"failure_reason" gorm:"type:text"`
	LastError     string                 `json:"last_error" gorm:"type:text"`
	Metadata      map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	ExpiresAt     *time.Time             `json:"expires_at,omitempty" gorm:"index"`

	// Original job details
	OriginalJob *Job `json:"original_job,omitempty" gorm:"-"`
}

// DeadLetterJobPage represents a paginated response
type DeadLetterJobPage struct {
	Jobs       []*DeadLetterJob `json:"jobs"`
	NextCursor string           `json:"next_cursor,omitempty"`
	HasMore    bool             `json:"has_more"`
	Total      int64            `json:"total"`
}

// DeadLetterQueueConfig represents configuration for dead letter queue
type DeadLetterQueueConfig struct {
	Name                string        `json:"name"`
	StorageType         string        `json:"storage_type"` // "database", "redis", "memory"
	TTL                 time.Duration `json:"ttl"`          // Time to live for dead letter jobs
	MaxJobs             int           `json:"max_jobs"`     // Maximum number of jobs to keep
	AutoPurge           bool          `json:"auto_purge"`   // Automatically purge expired jobs
	PurgeInterval       time.Duration `json:"purge_interval"`
	NotificationEnabled bool          `json:"notification_enabled"`
	NotificationChannel string        `json:"notification_channel"`
}

// DatabaseDeadLetterQueue implements DeadLetterQueue using database storage
type DatabaseDeadLetterQueue struct {
	db     *gorm.DB
	config DeadLetterQueueConfig
}

// NewDatabaseDeadLetterQueue creates a new database-based dead letter queue
func NewDatabaseDeadLetterQueue(db *gorm.DB, config DeadLetterQueueConfig) *DatabaseDeadLetterQueue {
	return &DatabaseDeadLetterQueue{
		db:     db,
		config: config,
	}
}

func (d *DatabaseDeadLetterQueue) Add(ctx context.Context, job *Job, reason string, metadata map[string]interface{}) error {
	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.ID,
		QueueName:     job.Queue,
		JobType:       job.Type,
		Payload:       string(job.Payload),
		Attempts:      job.Attempts,
		MaxAttempts:   job.MaxAttempts,
		FailureReason: reason,
		LastError:     job.LastError,
		Metadata:      metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set expiration if TTL is configured
	if d.config.TTL > 0 {
		expiresAt := time.Now().Add(d.config.TTL)
		deadLetterJob.ExpiresAt = &expiresAt
	}

	// Check if we need to purge old jobs to maintain max limit
	if d.config.MaxJobs > 0 {
		if err := d.enforceMaxJobs(ctx); err != nil {
			return fmt.Errorf("failed to enforce max jobs limit: %w", err)
		}
	}

	if err := d.db.WithContext(ctx).Create(deadLetterJob).Error; err != nil {
		return fmt.Errorf("failed to add job to dead letter queue: %w", err)
	}

	return nil
}

func (d *DatabaseDeadLetterQueue) Get(ctx context.Context, limit int) ([]*DeadLetterJob, error) {
	var jobs []*DeadLetterJob

	query := d.db.WithContext(ctx).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("failed to get dead letter jobs: %w", err)
	}

	return jobs, nil
}

func (d *DatabaseDeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	result := d.db.WithContext(ctx).Delete(&DeadLetterJob{}, "id = ?", jobID)
	if result.Error != nil {
		return fmt.Errorf("failed to remove job from dead letter queue: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("job not found in dead letter queue: %s", jobID)
	}

	return nil
}

func (d *DatabaseDeadLetterQueue) Retry(ctx context.Context, jobID string, targetQueue Queue) error {
	// Get the dead letter job
	var deadLetterJob DeadLetterJob
	if err := d.db.WithContext(ctx).First(&deadLetterJob, "id = ?", jobID).Error; err != nil {
		return fmt.Errorf("failed to find dead letter job: %w", err)
	}

	// Create a new job from the dead letter job
	newJob := &Job{
		ID:          ulid.Make().String(),
		Type:        deadLetterJob.JobType,
		Queue:       deadLetterJob.QueueName,
		Payload:     []byte(deadLetterJob.Payload),
		Attempts:    0,
		MaxAttempts: deadLetterJob.MaxAttempts,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Add the job back to the target queue
	if err := targetQueue.Push(ctx, newJob); err != nil {
		return fmt.Errorf("failed to retry job: %w", err)
	}

	// Remove from dead letter queue
	if err := d.Remove(ctx, jobID); err != nil {
		return fmt.Errorf("failed to remove job from dead letter queue after retry: %w", err)
	}

	return nil
}

func (d *DatabaseDeadLetterQueue) Purge(ctx context.Context) error {
	result := d.db.WithContext(ctx).Delete(&DeadLetterJob{}, "1 = 1")
	if result.Error != nil {
		return fmt.Errorf("failed to purge dead letter queue: %w", result.Error)
	}

	return nil
}

func (d *DatabaseDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := d.db.WithContext(ctx).Model(&DeadLetterJob{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count dead letter jobs: %w", err)
	}

	return count, nil
}

func (d *DatabaseDeadLetterQueue) GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error) {
	var jobs []*DeadLetterJob

	query := d.db.WithContext(ctx).Order("created_at DESC")

	if cursor != "" {
		query = query.Where("id < ?", cursor)
	}

	if limit <= 0 {
		limit = 50
	}

	// Get one extra to check if there are more
	if err := query.Limit(limit + 1).Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("failed to get paginated dead letter jobs: %w", err)
	}

	hasMore := len(jobs) > limit
	if hasMore {
		jobs = jobs[:limit]
	}

	var nextCursor string
	if hasMore && len(jobs) > 0 {
		nextCursor = jobs[len(jobs)-1].ID
	}

	total, err := d.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	return &DeadLetterJobPage{
		Jobs:       jobs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Total:      total,
	}, nil
}

func (d *DatabaseDeadLetterQueue) enforceMaxJobs(ctx context.Context) error {
	count, err := d.Count(ctx)
	if err != nil {
		return err
	}

	if count >= int64(d.config.MaxJobs) {
		// Delete oldest jobs to make room
		jobsToDelete := count - int64(d.config.MaxJobs) + 1

		var oldestJobs []DeadLetterJob
		if err := d.db.WithContext(ctx).
			Order("created_at ASC").
			Limit(int(jobsToDelete)).
			Find(&oldestJobs).Error; err != nil {
			return fmt.Errorf("failed to find oldest jobs: %w", err)
		}

		var ids []string
		for _, job := range oldestJobs {
			ids = append(ids, job.ID)
		}

		if len(ids) > 0 {
			if err := d.db.WithContext(ctx).Delete(&DeadLetterJob{}, "id IN ?", ids).Error; err != nil {
				return fmt.Errorf("failed to delete oldest jobs: %w", err)
			}
		}
	}

	return nil
}

// RedisDeadLetterQueue implements DeadLetterQueue using Redis storage
type RedisDeadLetterQueue struct {
	client *redis.Client
	config DeadLetterQueueConfig
	key    string
}

// NewRedisDeadLetterQueue creates a new Redis-based dead letter queue
func NewRedisDeadLetterQueue(client *redis.Client, config DeadLetterQueueConfig) *RedisDeadLetterQueue {
	return &RedisDeadLetterQueue{
		client: client,
		config: config,
		key:    fmt.Sprintf("dead_letter_queue:%s", config.Name),
	}
}

func (r *RedisDeadLetterQueue) Add(ctx context.Context, job *Job, reason string, metadata map[string]interface{}) error {
	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.ID,
		QueueName:     job.Queue,
		JobType:       job.Type,
		Payload:       string(job.Payload),
		Attempts:      job.Attempts,
		MaxAttempts:   job.MaxAttempts,
		FailureReason: reason,
		LastError:     job.LastError,
		Metadata:      metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set expiration if TTL is configured
	if r.config.TTL > 0 {
		expiresAt := time.Now().Add(r.config.TTL)
		deadLetterJob.ExpiresAt = &expiresAt
	}

	// Serialize job
	jobData, err := json.Marshal(deadLetterJob)
	if err != nil {
		return fmt.Errorf("failed to serialize dead letter job: %w", err)
	}

	// Add to Redis sorted set with timestamp as score
	score := float64(time.Now().UnixNano())
	if err := r.client.ZAdd(ctx, r.key, redis.Z{
		Score:  score,
		Member: string(jobData),
	}).Err(); err != nil {
		return fmt.Errorf("failed to add job to Redis dead letter queue: %w", err)
	}

	// Enforce max jobs limit
	if r.config.MaxJobs > 0 {
		if err := r.enforceMaxJobs(ctx); err != nil {
			return fmt.Errorf("failed to enforce max jobs limit: %w", err)
		}
	}

	return nil
}

func (r *RedisDeadLetterQueue) Get(ctx context.Context, limit int) ([]*DeadLetterJob, error) {
	if limit <= 0 {
		limit = 50
	}

	// Get jobs from Redis sorted set (newest first)
	jobStrings, err := r.client.ZRevRange(ctx, r.key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get jobs from Redis: %w", err)
	}

	var jobs []*DeadLetterJob
	for _, jobString := range jobStrings {
		var job DeadLetterJob
		if err := json.Unmarshal([]byte(jobString), &job); err != nil {
			continue // Skip invalid jobs
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

func (r *RedisDeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	// Get all jobs to find the one with matching ID
	allJobs, err := r.client.ZRange(ctx, r.key, 0, -1).Result()
	if err != nil {
		return fmt.Errorf("failed to get all jobs: %w", err)
	}

	for _, jobString := range allJobs {
		var job DeadLetterJob
		if err := json.Unmarshal([]byte(jobString), &job); err != nil {
			continue
		}

		if job.ID == jobID {
			if err := r.client.ZRem(ctx, r.key, jobString).Err(); err != nil {
				return fmt.Errorf("failed to remove job from Redis: %w", err)
			}
			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue: %s", jobID)
}

func (r *RedisDeadLetterQueue) Retry(ctx context.Context, jobID string, targetQueue Queue) error {
	// Get all jobs to find the one with matching ID
	allJobs, err := r.client.ZRange(ctx, r.key, 0, -1).Result()
	if err != nil {
		return fmt.Errorf("failed to get all jobs: %w", err)
	}

	for _, jobString := range allJobs {
		var deadLetterJob DeadLetterJob
		if err := json.Unmarshal([]byte(jobString), &deadLetterJob); err != nil {
			continue
		}

		if deadLetterJob.ID == jobID {
			// Create a new job from the dead letter job
			newJob := &Job{
				ID:          ulid.Make().String(),
				Type:        deadLetterJob.JobType,
				Queue:       deadLetterJob.QueueName,
				Payload:     []byte(deadLetterJob.Payload),
				Attempts:    0,
				MaxAttempts: deadLetterJob.MaxAttempts,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			// Add the job back to the target queue
			if err := targetQueue.Push(ctx, newJob); err != nil {
				return fmt.Errorf("failed to retry job: %w", err)
			}

			// Remove from dead letter queue
			if err := r.client.ZRem(ctx, r.key, jobString).Err(); err != nil {
				return fmt.Errorf("failed to remove job from dead letter queue after retry: %w", err)
			}

			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue: %s", jobID)
}

func (r *RedisDeadLetterQueue) Purge(ctx context.Context) error {
	if err := r.client.Del(ctx, r.key).Err(); err != nil {
		return fmt.Errorf("failed to purge Redis dead letter queue: %w", err)
	}

	return nil
}

func (r *RedisDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	count, err := r.client.ZCard(ctx, r.key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to count Redis dead letter jobs: %w", err)
	}

	return count, nil
}

func (r *RedisDeadLetterQueue) GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error) {
	if limit <= 0 {
		limit = 50
	}

	// For Redis, we'll use offset-based pagination
	// In a real implementation, you might want to use cursor-based pagination
	offset := int64(0)
	if cursor != "" {
		if parsedOffset, err := json.Unmarshal([]byte(cursor), &offset); err == nil {
			_ = parsedOffset // Use the parsed offset
		}
	}

	// Get jobs from Redis sorted set (newest first)
	jobStrings, err := r.client.ZRevRange(ctx, r.key, offset, offset+int64(limit)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get paginated jobs from Redis: %w", err)
	}

	var jobs []*DeadLetterJob
	for _, jobString := range jobStrings {
		var job DeadLetterJob
		if err := json.Unmarshal([]byte(jobString), &job); err != nil {
			continue // Skip invalid jobs
		}
		jobs = append(jobs, &job)
	}

	// Check if there are more jobs
	total, err := r.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	hasMore := offset+int64(limit) < total
	var nextCursor string
	if hasMore {
		nextOffset := offset + int64(limit)
		nextCursorBytes, _ := json.Marshal(nextOffset)
		nextCursor = string(nextCursorBytes)
	}

	return &DeadLetterJobPage{
		Jobs:       jobs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Total:      total,
	}, nil
}

func (r *RedisDeadLetterQueue) enforceMaxJobs(ctx context.Context) error {
	count, err := r.Count(ctx)
	if err != nil {
		return err
	}

	if count > int64(r.config.MaxJobs) {
		// Remove oldest jobs (lowest scores)
		jobsToRemove := count - int64(r.config.MaxJobs)
		if err := r.client.ZRemRangeByRank(ctx, r.key, 0, jobsToRemove-1).Err(); err != nil {
			return fmt.Errorf("failed to remove oldest jobs: %w", err)
		}
	}

	return nil
}

// MemoryDeadLetterQueue implements DeadLetterQueue using in-memory storage
type MemoryDeadLetterQueue struct {
	jobs   []*DeadLetterJob
	config DeadLetterQueueConfig
}

// NewMemoryDeadLetterQueue creates a new memory-based dead letter queue
func NewMemoryDeadLetterQueue(config DeadLetterQueueConfig) *MemoryDeadLetterQueue {
	return &MemoryDeadLetterQueue{
		jobs:   make([]*DeadLetterJob, 0),
		config: config,
	}
}

func (m *MemoryDeadLetterQueue) Add(ctx context.Context, job *Job, reason string, metadata map[string]interface{}) error {
	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.ID,
		QueueName:     job.Queue,
		JobType:       job.Type,
		Payload:       string(job.Payload),
		Attempts:      job.Attempts,
		MaxAttempts:   job.MaxAttempts,
		FailureReason: reason,
		LastError:     job.LastError,
		Metadata:      metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set expiration if TTL is configured
	if m.config.TTL > 0 {
		expiresAt := time.Now().Add(m.config.TTL)
		deadLetterJob.ExpiresAt = &expiresAt
	}

	// Add to memory
	m.jobs = append(m.jobs, deadLetterJob)

	// Enforce max jobs limit
	if m.config.MaxJobs > 0 && len(m.jobs) > m.config.MaxJobs {
		// Remove oldest jobs
		m.jobs = m.jobs[len(m.jobs)-m.config.MaxJobs:]
	}

	return nil
}

func (m *MemoryDeadLetterQueue) Get(ctx context.Context, limit int) ([]*DeadLetterJob, error) {
	if limit <= 0 || limit > len(m.jobs) {
		limit = len(m.jobs)
	}

	// Return newest jobs first
	result := make([]*DeadLetterJob, limit)
	for i := 0; i < limit; i++ {
		result[i] = m.jobs[len(m.jobs)-1-i]
	}

	return result, nil
}

func (m *MemoryDeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	for i, job := range m.jobs {
		if job.ID == jobID {
			m.jobs = append(m.jobs[:i], m.jobs[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue: %s", jobID)
}

func (m *MemoryDeadLetterQueue) Retry(ctx context.Context, jobID string, targetQueue Queue) error {
	for i, deadLetterJob := range m.jobs {
		if deadLetterJob.ID == jobID {
			// Create a new job from the dead letter job
			newJob := &Job{
				ID:          ulid.Make().String(),
				Type:        deadLetterJob.JobType,
				Queue:       deadLetterJob.QueueName,
				Payload:     []byte(deadLetterJob.Payload),
				Attempts:    0,
				MaxAttempts: deadLetterJob.MaxAttempts,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			// Add the job back to the target queue
			if err := targetQueue.Push(ctx, newJob); err != nil {
				return fmt.Errorf("failed to retry job: %w", err)
			}

			// Remove from dead letter queue
			m.jobs = append(m.jobs[:i], m.jobs[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue: %s", jobID)
}

func (m *MemoryDeadLetterQueue) Purge(ctx context.Context) error {
	m.jobs = make([]*DeadLetterJob, 0)
	return nil
}

func (m *MemoryDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	return int64(len(m.jobs)), nil
}

func (m *MemoryDeadLetterQueue) GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error) {
	if limit <= 0 {
		limit = 50
	}

	offset := 0
	if cursor != "" {
		if parsedOffset, err := json.Unmarshal([]byte(cursor), &offset); err == nil {
			_ = parsedOffset // Use the parsed offset
		}
	}

	total := int64(len(m.jobs))

	// Calculate slice bounds
	start := offset
	end := offset + limit
	if end > len(m.jobs) {
		end = len(m.jobs)
	}

	if start >= len(m.jobs) {
		return &DeadLetterJobPage{
			Jobs:       []*DeadLetterJob{},
			NextCursor: "",
			HasMore:    false,
			Total:      total,
		}, nil
	}

	// Get jobs (newest first)
	jobs := make([]*DeadLetterJob, end-start)
	for i := start; i < end; i++ {
		jobs[i-start] = m.jobs[len(m.jobs)-1-i]
	}

	hasMore := end < len(m.jobs)
	var nextCursor string
	if hasMore {
		nextOffset := end
		nextCursorBytes, _ := json.Marshal(nextOffset)
		nextCursor = string(nextCursorBytes)
	}

	return &DeadLetterJobPage{
		Jobs:       jobs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Total:      total,
	}, nil
}

// DeadLetterQueueManager manages multiple dead letter queues
type DeadLetterQueueManager struct {
	queues map[string]DeadLetterQueue
	config map[string]DeadLetterQueueConfig
}

// NewDeadLetterQueueManager creates a new dead letter queue manager
func NewDeadLetterQueueManager() *DeadLetterQueueManager {
	return &DeadLetterQueueManager{
		queues: make(map[string]DeadLetterQueue),
		config: make(map[string]DeadLetterQueueConfig),
	}
}

// RegisterQueue registers a dead letter queue
func (m *DeadLetterQueueManager) RegisterQueue(name string, queue DeadLetterQueue, config DeadLetterQueueConfig) {
	m.queues[name] = queue
	m.config[name] = config
}

// GetQueue gets a dead letter queue by name
func (m *DeadLetterQueueManager) GetQueue(name string) DeadLetterQueue {
	return m.queues[name]
}

// GetDefaultQueue gets the default dead letter queue
func (m *DeadLetterQueueManager) GetDefaultQueue() DeadLetterQueue {
	return m.queues["default"]
}

// RouteJobToDeadLetter routes a failed job to the appropriate dead letter queue
func (m *DeadLetterQueueManager) RouteJobToDeadLetter(ctx context.Context, job *Job, reason string, metadata map[string]interface{}) error {
	// Determine which dead letter queue to use
	queueName := "default"
	if job.Queue != "" {
		queueName = job.Queue
	}

	// Check if there's a specific dead letter queue for this job queue
	dlqName := fmt.Sprintf("%s_dlq", queueName)
	if dlq := m.queues[dlqName]; dlq != nil {
		return dlq.Add(ctx, job, reason, metadata)
	}

	// Use default dead letter queue
	if defaultDLQ := m.GetDefaultQueue(); defaultDLQ != nil {
		return defaultDLQ.Add(ctx, job, reason, metadata)
	}

	return fmt.Errorf("no dead letter queue available for job: %s", job.ID)
}

// DeadLetterQueueWorker automatically processes expired jobs
type DeadLetterQueueWorker struct {
	manager  *DeadLetterQueueManager
	interval time.Duration
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewDeadLetterQueueWorker creates a new dead letter queue worker
func NewDeadLetterQueueWorker(manager *DeadLetterQueueManager, interval time.Duration) *DeadLetterQueueWorker {
	ctx, cancel := context.WithCancel(context.Background())

	return &DeadLetterQueueWorker{
		manager:  manager,
		interval: interval,
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start starts the dead letter queue worker
func (w *DeadLetterQueueWorker) Start() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.processExpiredJobs()
		}
	}
}

// Stop stops the dead letter queue worker
func (w *DeadLetterQueueWorker) Stop() {
	w.cancel()
}

func (w *DeadLetterQueueWorker) processExpiredJobs() {
	// Process expired jobs in all dead letter queues
	for name, queue := range w.manager.queues {
		config := w.manager.config[name]

		if config.AutoPurge {
			w.purgeExpiredJobs(queue, config)
		}
	}
}

func (w *DeadLetterQueueWorker) purgeExpiredJobs(queue DeadLetterQueue, config DeadLetterQueueConfig) {
	// Get all jobs and check for expiration
	jobs, err := queue.Get(w.ctx, 0) // Get all jobs
	if err != nil {
		return
	}

	now := time.Now()
	for _, job := range jobs {
		if job.ExpiresAt != nil && job.ExpiresAt.Before(now) {
			queue.Remove(w.ctx, job.ID)
		}
	}
}

// DeadLetterJobRetryPolicy defines retry policies for dead letter jobs
type DeadLetterJobRetryPolicy struct {
	MaxRetries      int           `json:"max_retries"`
	RetryInterval   time.Duration `json:"retry_interval"`
	BackoffStrategy string        `json:"backoff_strategy"` // "linear", "exponential", "fixed"
	MaxInterval     time.Duration `json:"max_interval"`
}

// DeadLetterJobAnalyzer analyzes patterns in dead letter jobs
type DeadLetterJobAnalyzer struct {
	queue DeadLetterQueue
}

// NewDeadLetterJobAnalyzer creates a new dead letter job analyzer
func NewDeadLetterJobAnalyzer(queue DeadLetterQueue) *DeadLetterJobAnalyzer {
	return &DeadLetterJobAnalyzer{
		queue: queue,
	}
}

// AnalyzeFailurePatterns analyzes failure patterns in dead letter jobs
func (a *DeadLetterJobAnalyzer) AnalyzeFailurePatterns(ctx context.Context) (*FailureAnalysis, error) {
	jobs, err := a.queue.Get(ctx, 0) // Get all jobs
	if err != nil {
		return nil, fmt.Errorf("failed to get dead letter jobs: %w", err)
	}

	analysis := &FailureAnalysis{
		TotalJobs:       len(jobs),
		FailureReasons:  make(map[string]int),
		JobTypes:        make(map[string]int),
		QueueNames:      make(map[string]int),
		FailureTimeline: make(map[string]int),
	}

	for _, job := range jobs {
		// Count failure reasons
		analysis.FailureReasons[job.FailureReason]++

		// Count job types
		analysis.JobTypes[job.JobType]++

		// Count queue names
		analysis.QueueNames[job.QueueName]++

		// Count failures by day
		day := job.CreatedAt.Format("2006-01-02")
		analysis.FailureTimeline[day]++
	}

	return analysis, nil
}

// FailureAnalysis represents analysis of failure patterns
type FailureAnalysis struct {
	TotalJobs       int            `json:"total_jobs"`
	FailureReasons  map[string]int `json:"failure_reasons"`
	JobTypes        map[string]int `json:"job_types"`
	QueueNames      map[string]int `json:"queue_names"`
	FailureTimeline map[string]int `json:"failure_timeline"`
}

// DeadLetterQueueNotifier sends notifications about dead letter queue events
type DeadLetterQueueNotifier struct {
	channels map[string]func(job *DeadLetterJob, event string)
}

// NewDeadLetterQueueNotifier creates a new dead letter queue notifier
func NewDeadLetterQueueNotifier() *DeadLetterQueueNotifier {
	return &DeadLetterQueueNotifier{
		channels: make(map[string]func(job *DeadLetterJob, event string)),
	}
}

// RegisterChannel registers a notification channel
func (n *DeadLetterQueueNotifier) RegisterChannel(name string, handler func(job *DeadLetterJob, event string)) {
	n.channels[name] = handler
}

// Notify sends a notification about a dead letter queue event
func (n *DeadLetterQueueNotifier) Notify(job *DeadLetterJob, event string) {
	for _, handler := range n.channels {
		go handler(job, event)
	}
}
