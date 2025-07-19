package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeadLetterQueue interface for managing failed jobs
type DeadLetterQueue interface {
	// Add a job to the dead letter queue
	Add(ctx context.Context, job Job, reason string, metadata map[string]interface{}) error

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

func (d *DatabaseDeadLetterQueue) Add(ctx context.Context, job Job, reason string, metadata map[string]interface{}) error {
	// Serialize payload to string
	payloadBytes, err := json.Marshal(job.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to serialize job payload: %w", err)
	}

	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.GetID(),
		QueueName:     job.GetQueue(),
		JobType:       job.GetName(),
		Payload:       string(payloadBytes),
		Attempts:      job.GetAttempts(),
		MaxAttempts:   job.GetMaxRetries(),
		FailureReason: reason,
		LastError:     "", // Will be set by caller if needed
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
	var payload interface{}
	if err := json.Unmarshal([]byte(deadLetterJob.Payload), &payload); err != nil {
		return fmt.Errorf("failed to deserialize job payload: %w", err)
	}

	newJob := &BaseJob{
		ID:         ulid.Make().String(),
		Name:       deadLetterJob.JobType,
		Queue:      deadLetterJob.QueueName,
		Payload:    payload,
		Attempts:   0,
		MaxRetries: deadLetterJob.MaxAttempts,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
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
	key := "dead_letter_queue:" + config.Name
	return &RedisDeadLetterQueue{
		client: client,
		config: config,
		key:    key,
	}
}

func (r *RedisDeadLetterQueue) Add(ctx context.Context, job Job, reason string, metadata map[string]interface{}) error {
	// Serialize payload to string
	payloadBytes, err := json.Marshal(job.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to serialize job payload: %w", err)
	}

	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.GetID(),
		QueueName:     job.GetQueue(),
		JobType:       job.GetName(),
		Payload:       string(payloadBytes),
		Attempts:      job.GetAttempts(),
		MaxAttempts:   job.GetMaxRetries(),
		FailureReason: reason,
		LastError:     "",
		Metadata:      metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set expiration if TTL is configured
	if r.config.TTL > 0 {
		expiresAt := time.Now().Add(r.config.TTL)
		deadLetterJob.ExpiresAt = &expiresAt
	}

	// Serialize job to JSON
	jobBytes, err := json.Marshal(deadLetterJob)
	if err != nil {
		return fmt.Errorf("failed to serialize dead letter job: %w", err)
	}

	// Add to Redis sorted set with score as timestamp for ordering
	score := float64(time.Now().UnixNano())
	if err := r.client.ZAdd(ctx, r.key, redis.Z{
		Score:  score,
		Member: deadLetterJob.ID,
	}).Err(); err != nil {
		return fmt.Errorf("failed to add job ID to Redis sorted set: %w", err)
	}

	// Store job data in Redis hash
	jobKey := r.key + ":job:" + deadLetterJob.ID
	if err := r.client.Set(ctx, jobKey, jobBytes, r.config.TTL).Err(); err != nil {
		return fmt.Errorf("failed to store job data in Redis: %w", err)
	}

	// Enforce max jobs limit if configured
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

	// Get job IDs from sorted set (newest first)
	jobIDs, err := r.client.ZRevRange(ctx, r.key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get job IDs from Redis: %w", err)
	}

	jobs := make([]*DeadLetterJob, 0, len(jobIDs))
	for _, id := range jobIDs {
		jobKey := r.key + ":job:" + id
		jobData, err := r.client.Get(ctx, jobKey).Result()
		if err != nil {
			if err == redis.Nil {
				// Job data expired or deleted, skip
				continue
			}
			return nil, fmt.Errorf("failed to get job data from Redis: %w", err)
		}

		var job DeadLetterJob
		if err := json.Unmarshal([]byte(jobData), &job); err != nil {
			return nil, fmt.Errorf("failed to deserialize job data: %w", err)
		}

		jobs = append(jobs, &job)
	}

	return jobs, nil
}

func (r *RedisDeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	// Remove from sorted set
	if err := r.client.ZRem(ctx, r.key, jobID).Err(); err != nil {
		return fmt.Errorf("failed to remove job ID from Redis sorted set: %w", err)
	}

	// Remove job data
	jobKey := r.key + ":job:" + jobID
	if err := r.client.Del(ctx, jobKey).Err(); err != nil {
		return fmt.Errorf("failed to remove job data from Redis: %w", err)
	}

	return nil
}

func (r *RedisDeadLetterQueue) Retry(ctx context.Context, jobID string, targetQueue Queue) error {
	// Get job data
	jobKey := r.key + ":job:" + jobID
	jobData, err := r.client.Get(ctx, jobKey).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("job not found in dead letter queue: %s", jobID)
		}
		return fmt.Errorf("failed to get job data from Redis: %w", err)
	}

	var deadLetterJob DeadLetterJob
	if err := json.Unmarshal([]byte(jobData), &deadLetterJob); err != nil {
		return fmt.Errorf("failed to deserialize job data: %w", err)
	}

	// Create a new job from the dead letter job
	var payload interface{}
	if err := json.Unmarshal([]byte(deadLetterJob.Payload), &payload); err != nil {
		return fmt.Errorf("failed to deserialize job payload: %w", err)
	}

	newJob := &BaseJob{
		ID:         ulid.Make().String(),
		Name:       deadLetterJob.JobType,
		Queue:      deadLetterJob.QueueName,
		Payload:    payload,
		Attempts:   0,
		MaxRetries: deadLetterJob.MaxAttempts,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Add the job back to the target queue
	if err := targetQueue.Push(ctx, newJob); err != nil {
		return fmt.Errorf("failed to retry job: %w", err)
	}

	// Remove from dead letter queue
	if err := r.Remove(ctx, jobID); err != nil {
		return fmt.Errorf("failed to remove job from dead letter queue after retry: %w", err)
	}

	return nil
}

func (r *RedisDeadLetterQueue) Purge(ctx context.Context) error {
	// Get all job IDs
	jobIDs, err := r.client.ZRange(ctx, r.key, 0, -1).Result()
	if err != nil {
		return fmt.Errorf("failed to get job IDs from Redis: %w", err)
	}

	// Delete all job data
	for _, id := range jobIDs {
		jobKey := r.key + ":job:" + id
		if err := r.client.Del(ctx, jobKey).Err(); err != nil {
			return fmt.Errorf("failed to delete job data from Redis: %w", err)
		}
	}

	// Delete the sorted set
	if err := r.client.Del(ctx, r.key).Err(); err != nil {
		return fmt.Errorf("failed to delete job sorted set from Redis: %w", err)
	}

	return nil
}

func (r *RedisDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	count, err := r.client.ZCard(ctx, r.key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to count jobs in Redis: %w", err)
	}

	return count, nil
}

func (r *RedisDeadLetterQueue) GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error) {
	if limit <= 0 {
		limit = 50
	}

	// Get one extra to check if there are more
	var start, stop int64
	if cursor == "" {
		// First page
		start = 0
		stop = int64(limit)
	} else {
		// Get rank of cursor
		rank, err := r.client.ZRevRank(ctx, r.key, cursor).Result()
		if err != nil {
			if err == redis.Nil {
				return &DeadLetterJobPage{
					Jobs:       []*DeadLetterJob{},
					NextCursor: "",
					HasMore:    false,
					Total:      0,
				}, nil
			}
			return nil, fmt.Errorf("failed to get rank of cursor: %w", err)
		}
		start = rank + 1
		stop = start + int64(limit)
	}

	// Get job IDs
	jobIDs, err := r.client.ZRevRange(ctx, r.key, start, stop).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get job IDs from Redis: %w", err)
	}

	hasMore := len(jobIDs) > limit
	if hasMore {
		jobIDs = jobIDs[:limit]
	}

	// Get job data
	jobs := make([]*DeadLetterJob, 0, len(jobIDs))
	for _, id := range jobIDs {
		jobKey := r.key + ":job:" + id
		jobData, err := r.client.Get(ctx, jobKey).Result()
		if err != nil {
			if err == redis.Nil {
				// Job data expired or deleted, skip
				continue
			}
			return nil, fmt.Errorf("failed to get job data from Redis: %w", err)
		}

		var job DeadLetterJob
		if err := json.Unmarshal([]byte(jobData), &job); err != nil {
			return nil, fmt.Errorf("failed to deserialize job data: %w", err)
		}

		jobs = append(jobs, &job)
	}

	var nextCursor string
	if hasMore && len(jobs) > 0 {
		nextCursor = jobs[len(jobs)-1].ID
	}

	total, err := r.Count(ctx)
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

func (r *RedisDeadLetterQueue) enforceMaxJobs(ctx context.Context) error {
	count, err := r.Count(ctx)
	if err != nil {
		return err
	}

	if count >= int64(r.config.MaxJobs) {
		// Delete oldest jobs to make room
		jobsToDelete := count - int64(r.config.MaxJobs) + 1

		// Get oldest job IDs
		oldestJobIDs, err := r.client.ZRange(ctx, r.key, 0, jobsToDelete-1).Result()
		if err != nil {
			return fmt.Errorf("failed to get oldest job IDs: %w", err)
		}

		// Delete job data and IDs
		for _, id := range oldestJobIDs {
			jobKey := r.key + ":job:" + id
			if err := r.client.Del(ctx, jobKey).Err(); err != nil {
				return fmt.Errorf("failed to delete job data: %w", err)
			}
		}

		// Remove from sorted set
		if len(oldestJobIDs) > 0 {
			if err := r.client.ZRem(ctx, r.key, oldestJobIDs).Err(); err != nil {
				return fmt.Errorf("failed to remove job IDs from sorted set: %w", err)
			}
		}
	}

	return nil
}

// MemoryDeadLetterQueue implements DeadLetterQueue using in-memory storage
type MemoryDeadLetterQueue struct {
	jobs   []*DeadLetterJob
	config DeadLetterQueueConfig
	mutex  sync.RWMutex
}

// NewMemoryDeadLetterQueue creates a new in-memory dead letter queue
func NewMemoryDeadLetterQueue(config DeadLetterQueueConfig) *MemoryDeadLetterQueue {
	return &MemoryDeadLetterQueue{
		jobs:   make([]*DeadLetterJob, 0),
		config: config,
	}
}

func (m *MemoryDeadLetterQueue) Add(ctx context.Context, job Job, reason string, metadata map[string]interface{}) error {
	// Serialize payload to string
	payloadBytes, err := json.Marshal(job.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to serialize job payload: %w", err)
	}

	deadLetterJob := &DeadLetterJob{
		ID:            ulid.Make().String(),
		OriginalJobID: job.GetID(),
		QueueName:     job.GetQueue(),
		JobType:       job.GetName(),
		Payload:       string(payloadBytes),
		Attempts:      job.GetAttempts(),
		MaxAttempts:   job.GetMaxRetries(),
		FailureReason: reason,
		LastError:     "",
		Metadata:      metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set expiration if TTL is configured
	if m.config.TTL > 0 {
		expiresAt := time.Now().Add(m.config.TTL)
		deadLetterJob.ExpiresAt = &expiresAt
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Enforce max jobs limit if configured
	if m.config.MaxJobs > 0 && len(m.jobs) >= m.config.MaxJobs {
		// Remove oldest job
		m.jobs = m.jobs[1:]
	}

	// Add job to list (newest at the end)
	m.jobs = append(m.jobs, deadLetterJob)

	return nil
}

func (m *MemoryDeadLetterQueue) Get(ctx context.Context, limit int) ([]*DeadLetterJob, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Clean expired jobs
	m.cleanExpiredJobs()

	if limit <= 0 || limit > len(m.jobs) {
		limit = len(m.jobs)
	}

	// Return newest jobs first
	result := make([]*DeadLetterJob, 0, limit)
	for i := len(m.jobs) - 1; i >= 0 && len(result) < limit; i-- {
		result = append(result, m.jobs[i])
	}

	return result, nil
}

func (m *MemoryDeadLetterQueue) Remove(ctx context.Context, jobID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i, job := range m.jobs {
		if job.ID == jobID {
			// Remove job
			m.jobs = append(m.jobs[:i], m.jobs[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue: %s", jobID)
}

func (m *MemoryDeadLetterQueue) Retry(ctx context.Context, jobID string, targetQueue Queue) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	var deadLetterJob *DeadLetterJob
	var jobIndex int

	// Find job
	for i, job := range m.jobs {
		if job.ID == jobID {
			deadLetterJob = job
			jobIndex = i
			break
		}
	}

	if deadLetterJob == nil {
		return fmt.Errorf("job not found in dead letter queue: %s", jobID)
	}

	// Create a new job from the dead letter job
	var payload interface{}
	if err := json.Unmarshal([]byte(deadLetterJob.Payload), &payload); err != nil {
		return fmt.Errorf("failed to deserialize job payload: %w", err)
	}

	newJob := &BaseJob{
		ID:         ulid.Make().String(),
		Name:       deadLetterJob.JobType,
		Queue:      deadLetterJob.QueueName,
		Payload:    payload,
		Attempts:   0,
		MaxRetries: deadLetterJob.MaxAttempts,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Add the job back to the target queue
	if err := targetQueue.Push(ctx, newJob); err != nil {
		return fmt.Errorf("failed to retry job: %w", err)
	}

	// Remove from dead letter queue
	m.jobs = append(m.jobs[:jobIndex], m.jobs[jobIndex+1:]...)

	return nil
}

func (m *MemoryDeadLetterQueue) Purge(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.jobs = make([]*DeadLetterJob, 0)
	return nil
}

func (m *MemoryDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Clean expired jobs
	m.cleanExpiredJobs()

	return int64(len(m.jobs)), nil
}

func (m *MemoryDeadLetterQueue) GetPaginated(ctx context.Context, cursor string, limit int) (*DeadLetterJobPage, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Clean expired jobs
	m.cleanExpiredJobs()

	if limit <= 0 {
		limit = 50
	}

	// Find cursor position
	var startIndex int
	if cursor != "" {
		found := false
		for i, job := range m.jobs {
			if job.ID == cursor {
				startIndex = i - 1 // Start from the job before cursor
				found = true
				break
			}
		}
		if !found {
			// Cursor not found, start from the end
			startIndex = len(m.jobs) - 1
		}
	} else {
		// No cursor, start from the end
		startIndex = len(m.jobs) - 1
	}

	// Get jobs
	jobs := make([]*DeadLetterJob, 0, limit)
	for i := startIndex; i >= 0 && len(jobs) < limit; i-- {
		jobs = append(jobs, m.jobs[i])
	}

	hasMore := startIndex-len(jobs) >= 0
	var nextCursor string
	if hasMore && len(jobs) > 0 {
		nextCursor = jobs[len(jobs)-1].ID
	}

	return &DeadLetterJobPage{
		Jobs:       jobs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Total:      int64(len(m.jobs)),
	}, nil
}

// cleanExpiredJobs removes expired jobs from the queue
func (m *MemoryDeadLetterQueue) cleanExpiredJobs() {
	now := time.Now()
	var validJobs []*DeadLetterJob

	for _, job := range m.jobs {
		if job.ExpiresAt == nil || job.ExpiresAt.After(now) {
			validJobs = append(validJobs, job)
		}
	}

	if len(validJobs) < len(m.jobs) {
		m.jobs = validJobs
	}
}

// DeadLetterQueueManager manages multiple dead letter queues
type DeadLetterQueueManager struct {
	queues map[string]DeadLetterQueue
	config map[string]DeadLetterQueueConfig
	mutex  sync.RWMutex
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
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.queues[name] = queue
	m.config[name] = config
}

// GetQueue returns a dead letter queue by name
func (m *DeadLetterQueueManager) GetQueue(name string) DeadLetterQueue {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.queues[name]
}

// GetDefaultQueue returns the default dead letter queue
func (m *DeadLetterQueueManager) GetDefaultQueue() DeadLetterQueue {
	return m.GetQueue("default")
}

// RouteJobToDeadLetter routes a job to the appropriate dead letter queue
func (m *DeadLetterQueueManager) RouteJobToDeadLetter(ctx context.Context, job Job, reason string, metadata map[string]interface{}) error {
	// For now, use default queue - can be enhanced with routing logic
	queue := m.GetDefaultQueue()
	if queue == nil {
		return fmt.Errorf("no default dead letter queue configured")
	}

	return queue.Add(ctx, job, reason, metadata)
}

// Additional types for analysis and monitoring
type FailureAnalysis struct {
	TotalJobs       int            `json:"total_jobs"`
	FailureReasons  map[string]int `json:"failure_reasons"`
	JobTypes        map[string]int `json:"job_types"`
	QueueNames      map[string]int `json:"queue_names"`
	FailureTimeline map[string]int `json:"failure_timeline"`
}

type DeadLetterJobRetryPolicy struct {
	MaxRetries      int           `json:"max_retries"`
	RetryInterval   time.Duration `json:"retry_interval"`
	BackoffStrategy string        `json:"backoff_strategy"` // "linear", "exponential", "fixed"
	MaxInterval     time.Duration `json:"max_interval"`
}
