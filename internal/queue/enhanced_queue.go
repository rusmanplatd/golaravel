package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusRetrying   JobStatus = "retrying"
	JobStatusCancelled  JobStatus = "cancelled"
)

// JobPriority represents job priority levels
type JobPriority int

const (
	PriorityLow      JobPriority = 1
	PriorityNormal   JobPriority = 5
	PriorityHigh     JobPriority = 10
	PriorityCritical JobPriority = 15
)

// EnhancedJob represents an enhanced job interface
type EnhancedJob interface {
	Job
	CanRetry() bool
	GetNextRetryAt() time.Time
	GetEnhancedStatus() JobStatus
	SetEnhancedStatus(status JobStatus)
}

// EnhancedBaseJob provides an enhanced base implementation
type EnhancedBaseJob struct {
	BaseJob
	ID        string                 `json:"id"`
	Priority  JobPriority            `json:"priority"`
	Tags      []string               `json:"tags"`
	Timeout   time.Duration          `json:"timeout"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Status    JobStatus              `json:"status"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// GetID returns the job ID
func (j *EnhancedBaseJob) GetID() string {
	return j.ID
}

// GetPriority returns the job priority
func (j *EnhancedBaseJob) GetPriority() int {
	return int(j.Priority)
}

// GetTags returns the job tags
func (j *EnhancedBaseJob) GetTags() []string {
	return j.Tags
}

// GetTimeout returns the job timeout
func (j *EnhancedBaseJob) GetTimeout() time.Duration {
	if j.Timeout == 0 {
		return 30 * time.Second
	}
	return j.Timeout
}

// GetCreatedAt returns when the job was created
func (j *EnhancedBaseJob) GetCreatedAt() time.Time {
	return j.CreatedAt
}

// GetUpdatedAt returns when the job was last updated
func (j *EnhancedBaseJob) GetUpdatedAt() time.Time {
	return j.UpdatedAt
}

// GetStatus returns the job status (from Job interface)
func (j *EnhancedBaseJob) GetStatus() string {
	return string(j.Status)
}

// SetStatus sets the job status (from Job interface)
func (j *EnhancedBaseJob) SetStatus(status string) {
	j.Status = JobStatus(status)
	j.UpdatedAt = time.Now()
}

// GetEnhancedStatus returns the job status as JobStatus
func (j *EnhancedBaseJob) GetEnhancedStatus() JobStatus {
	return j.Status
}

// SetEnhancedStatus sets the job status as JobStatus
func (j *EnhancedBaseJob) SetEnhancedStatus(status JobStatus) {
	j.Status = status
	j.UpdatedAt = time.Now()
}

// GetAttempts returns the number of attempts
func (j *EnhancedBaseJob) GetAttempts() int {
	return j.Attempts
}

// IncrementAttempts increments the attempt count
func (j *EnhancedBaseJob) IncrementAttempts() {
	j.Attempts++
	j.UpdatedAt = time.Now()
}

// CanRetry checks if the job can be retried
func (j *EnhancedBaseJob) CanRetry() bool {
	return j.Attempts < j.GetMaxRetries()
}

// GetNextRetryAt returns when the job should be retried next
func (j *EnhancedBaseJob) GetNextRetryAt() time.Time {
	delay := j.GetRetryDelay()
	// Exponential backoff
	backoffDelay := time.Duration(j.Attempts) * delay
	return time.Now().Add(backoffDelay)
}

// GetMetadata returns the job metadata
func (j *EnhancedBaseJob) GetMetadata() map[string]interface{} {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	return j.Metadata
}

// SetMetadata sets a metadata value
func (j *EnhancedBaseJob) SetMetadata(key string, value interface{}) {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	j.Metadata[key] = value
	j.UpdatedAt = time.Now()
}

// EnhancedQueue represents an enhanced queue interface
type EnhancedQueue interface {
	Queue
	PushWithPriority(ctx context.Context, job EnhancedJob, priority JobPriority) error
	PushWithDelay(ctx context.Context, job EnhancedJob, delay time.Duration) error
	PushWithTags(ctx context.Context, job EnhancedJob, tags []string) error
	PopWithPriority(ctx context.Context, queue string) (EnhancedJob, error)
	GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]EnhancedJob, error)
	GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]EnhancedJob, error)
	CancelJob(ctx context.Context, jobID string) error
	RetryJob(ctx context.Context, jobID string) error
	GetJobStats(ctx context.Context, queue string) (*QueueStats, error)
	PurgeQueue(ctx context.Context, queue string) error
	GetQueueSize(ctx context.Context, queue string) (int64, error)
	GetDelayedJobs(ctx context.Context, queue string) ([]EnhancedJob, error)
}

// QueueStats represents queue statistics
type QueueStats struct {
	QueueName  string    `json:"queue_name"`
	Pending    int64     `json:"pending"`
	Processing int64     `json:"processing"`
	Completed  int64     `json:"completed"`
	Failed     int64     `json:"failed"`
	Delayed    int64     `json:"delayed"`
	TotalJobs  int64     `json:"total_jobs"`
	LastJobAt  time.Time `json:"last_job_at"`
	Throughput float64   `json:"throughput"` // jobs per minute
}

// DatabaseQueue implements an enhanced database-backed queue
type DatabaseQueue struct {
	db        *gorm.DB
	tableName string
	mutex     sync.RWMutex
}

// NewDatabaseQueue creates a new database queue
func NewDatabaseQueue(db *gorm.DB, tableName string) *DatabaseQueue {
	return &DatabaseQueue{
		db:        db,
		tableName: tableName,
	}
}

// JobRecord represents a job record in the database
type JobRecord struct {
	ID          string     `gorm:"primaryKey;type:char(26)" json:"id"`
	Queue       string     `gorm:"index" json:"queue"`
	Name        string     `gorm:"index" json:"name"`
	Payload     string     `gorm:"type:text" json:"payload"`
	Priority    int        `gorm:"index" json:"priority"`
	Status      string     `gorm:"index" json:"status"`
	Attempts    int        `json:"attempts"`
	MaxRetries  int        `json:"max_retries"`
	Timeout     int64      `json:"timeout"`                   // seconds
	Tags        string     `json:"tags"`                      // JSON array
	Metadata    string     `gorm:"type:text" json:"metadata"` // JSON object
	CreatedAt   time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	AvailableAt time.Time  `gorm:"index" json:"available_at"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	FailedAt    *time.Time `json:"failed_at,omitempty"`
	Error       string     `gorm:"type:text" json:"error,omitempty"`
}

// Push pushes a job to the queue
func (q *DatabaseQueue) Push(ctx context.Context, job Job) error {
	enhancedJob, ok := job.(EnhancedJob)
	if !ok {
		// Convert regular job to enhanced job
		enhancedJob = q.convertToEnhancedJob(job)
	}

	return q.pushEnhancedJob(ctx, enhancedJob)
}

// PushOn pushes a job to a specific queue
func (q *DatabaseQueue) PushOn(ctx context.Context, queue string, job Job) error {
	enhancedJob, ok := job.(EnhancedJob)
	if !ok {
		enhancedJob = q.convertToEnhancedJob(job)
	}

	// Set the queue
	if baseJob, ok := enhancedJob.(*EnhancedBaseJob); ok {
		baseJob.Queue = queue
	}

	return q.pushEnhancedJob(ctx, enhancedJob)
}

// PushAfter pushes a job with a delay
func (q *DatabaseQueue) PushAfter(ctx context.Context, delay time.Duration, job Job) error {
	enhancedJob, ok := job.(EnhancedJob)
	if !ok {
		enhancedJob = q.convertToEnhancedJob(job)
	}

	// Set the delay
	if baseJob, ok := enhancedJob.(*EnhancedBaseJob); ok {
		baseJob.Delay = delay
	}

	return q.pushEnhancedJob(ctx, enhancedJob)
}

// PushWithPriority pushes a job with a specific priority
func (q *DatabaseQueue) PushWithPriority(ctx context.Context, job EnhancedJob, priority JobPriority) error {
	if baseJob, ok := job.(*EnhancedBaseJob); ok {
		baseJob.Priority = priority
	}
	return q.pushEnhancedJob(ctx, job)
}

// PushWithDelay pushes a job with a delay
func (q *DatabaseQueue) PushWithDelay(ctx context.Context, job EnhancedJob, delay time.Duration) error {
	if baseJob, ok := job.(*EnhancedBaseJob); ok {
		baseJob.Delay = delay
	}
	return q.pushEnhancedJob(ctx, job)
}

// PushWithTags pushes a job with tags
func (q *DatabaseQueue) PushWithTags(ctx context.Context, job EnhancedJob, tags []string) error {
	if baseJob, ok := job.(*EnhancedBaseJob); ok {
		baseJob.Tags = tags
	}
	return q.pushEnhancedJob(ctx, job)
}

// pushEnhancedJob pushes an enhanced job to the database
func (q *DatabaseQueue) pushEnhancedJob(ctx context.Context, job EnhancedJob) error {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	// Serialize payload
	payloadBytes, err := json.Marshal(job.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to serialize job payload: %w", err)
	}

	// Serialize tags
	tagsBytes, err := json.Marshal(job.GetTags())
	if err != nil {
		return fmt.Errorf("failed to serialize job tags: %w", err)
	}

	// Serialize metadata
	metadataBytes, err := json.Marshal(job.GetMetadata())
	if err != nil {
		return fmt.Errorf("failed to serialize job metadata: %w", err)
	}

	record := &JobRecord{
		ID:          job.GetID(),
		Queue:       job.GetQueue(),
		Name:        job.GetName(),
		Payload:     string(payloadBytes),
		Priority:    int(job.GetPriority()),
		Status:      string(job.GetStatus()),
		Attempts:    job.GetAttempts(),
		MaxRetries:  job.GetMaxRetries(),
		Timeout:     int64(job.GetTimeout().Seconds()),
		Tags:        string(tagsBytes),
		Metadata:    string(metadataBytes),
		CreatedAt:   job.GetCreatedAt(),
		UpdatedAt:   job.GetUpdatedAt(),
		AvailableAt: time.Now().Add(job.GetDelay()),
	}

	return q.db.WithContext(ctx).Table(q.tableName).Create(record).Error
}

// Pop pops a job from the queue
func (q *DatabaseQueue) Pop(ctx context.Context, queue string) (Job, error) {
	enhancedJob, err := q.PopWithPriority(ctx, queue)
	if err != nil {
		return nil, err
	}
	return enhancedJob, nil
}

// PopWithPriority pops a job with priority consideration
func (q *DatabaseQueue) PopWithPriority(ctx context.Context, queue string) (EnhancedJob, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	var record JobRecord

	// Find the next available job with highest priority
	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ? AND available_at <= ?", queue, JobStatusPending, time.Now()).
		Order("priority DESC, created_at ASC").
		First(&record).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // No jobs available
		}
		return nil, err
	}

	// Mark as processing
	record.Status = string(JobStatusProcessing)
	record.UpdatedAt = time.Now()
	record.ProcessedAt = &record.UpdatedAt

	if err := q.db.WithContext(ctx).Table(q.tableName).Save(&record).Error; err != nil {
		return nil, err
	}

	// Convert back to job
	return q.recordToJob(&record)
}

// Later schedules a job for later execution
func (q *DatabaseQueue) Later(ctx context.Context, delay time.Duration, job Job) error {
	return q.PushAfter(ctx, delay, job)
}

// Bulk pushes multiple jobs
func (q *DatabaseQueue) Bulk(ctx context.Context, jobs []Job, queue string) error {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	var records []JobRecord

	for _, job := range jobs {
		enhancedJob, ok := job.(EnhancedJob)
		if !ok {
			enhancedJob = q.convertToEnhancedJob(job)
		}

		// Set queue
		if baseJob, ok := enhancedJob.(*EnhancedBaseJob); ok {
			baseJob.Queue = queue
		}

		// Serialize data
		payloadBytes, _ := json.Marshal(enhancedJob.GetPayload())
		tagsBytes, _ := json.Marshal(enhancedJob.GetTags())
		metadataBytes, _ := json.Marshal(enhancedJob.GetMetadata())

		record := JobRecord{
			ID:          enhancedJob.GetID(),
			Queue:       enhancedJob.GetQueue(),
			Name:        enhancedJob.GetName(),
			Payload:     string(payloadBytes),
			Priority:    int(enhancedJob.GetPriority()),
			Status:      string(enhancedJob.GetStatus()),
			Attempts:    enhancedJob.GetAttempts(),
			MaxRetries:  enhancedJob.GetMaxRetries(),
			Timeout:     int64(enhancedJob.GetTimeout().Seconds()),
			Tags:        string(tagsBytes),
			Metadata:    string(metadataBytes),
			CreatedAt:   enhancedJob.GetCreatedAt(),
			UpdatedAt:   enhancedJob.GetUpdatedAt(),
			AvailableAt: time.Now().Add(enhancedJob.GetDelay()),
		}

		records = append(records, record)
	}

	return q.db.WithContext(ctx).Table(q.tableName).CreateInBatches(records, 100).Error
}

// Size returns the queue size
func (q *DatabaseQueue) Size(ctx context.Context, queue string) (int64, error) {
	var count int64
	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ?", queue, JobStatusPending).
		Count(&count).Error
	return count, err
}

// Clear clears all jobs from a queue
func (q *DatabaseQueue) Clear(ctx context.Context, queue string) error {
	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ?", queue).
		Delete(&JobRecord{}).Error
}

// Failed marks a job as failed
func (q *DatabaseQueue) Failed(ctx context.Context, job Job, err error) error {
	enhancedJob, ok := job.(EnhancedJob)
	if !ok {
		return fmt.Errorf("job must implement EnhancedJob interface")
	}

	now := time.Now()

	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("id = ?", enhancedJob.GetID()).
		Updates(map[string]interface{}{
			"status":     JobStatusFailed,
			"updated_at": now,
			"failed_at":  now,
			"error":      err.Error(),
		}).Error
}

// Retry retries a failed job
func (q *DatabaseQueue) Retry(ctx context.Context, jobID string) error {
	return q.RetryJob(ctx, jobID)
}

// Delete deletes a job
func (q *DatabaseQueue) Delete(ctx context.Context, jobID string) error {
	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("id = ?", jobID).
		Delete(&JobRecord{}).Error
}

// GetFailedJobs returns failed jobs
func (q *DatabaseQueue) GetFailedJobs(ctx context.Context, limit, offset int) ([]JobData, error) {
	var records []JobRecord

	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("status = ?", JobStatusFailed).
		Order("failed_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error

	if err != nil {
		return nil, err
	}

	var jobs []JobData
	for _, record := range records {
		jobs = append(jobs, q.recordToJobData(&record))
	}

	return jobs, nil
}

// PurgeFailedJobs purges failed jobs
func (q *DatabaseQueue) PurgeFailedJobs(ctx context.Context, before time.Time) (int64, error) {
	result := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("status = ? AND failed_at < ?", JobStatusFailed, before).
		Delete(&JobRecord{})

	return result.RowsAffected, result.Error
}

// GetJobsByStatus returns jobs by status
func (q *DatabaseQueue) GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]EnhancedJob, error) {
	var records []JobRecord

	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("status = ?", status).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error

	if err != nil {
		return nil, err
	}

	var jobs []EnhancedJob
	for _, record := range records {
		job, err := q.recordToJob(&record)
		if err != nil {
			continue
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// GetJobsByTag returns jobs by tag
func (q *DatabaseQueue) GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]EnhancedJob, error) {
	var records []JobRecord

	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("tags LIKE ?", fmt.Sprintf("%%%s%%", tag)).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error

	if err != nil {
		return nil, err
	}

	var jobs []EnhancedJob
	for _, record := range records {
		job, err := q.recordToJob(&record)
		if err != nil {
			continue
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// CancelJob cancels a job
func (q *DatabaseQueue) CancelJob(ctx context.Context, jobID string) error {
	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("id = ? AND status IN (?)", jobID, []string{string(JobStatusPending), string(JobStatusProcessing)}).
		Updates(map[string]interface{}{
			"status":     JobStatusCancelled,
			"updated_at": time.Now(),
		}).Error
}

// RetryJob retries a job
func (q *DatabaseQueue) RetryJob(ctx context.Context, jobID string) error {
	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("id = ? AND status = ?", jobID, JobStatusFailed).
		Updates(map[string]interface{}{
			"status":       JobStatusPending,
			"updated_at":   time.Now(),
			"available_at": time.Now(),
			"failed_at":    nil,
			"error":        "",
		}).Error
}

// GetJobStats returns queue statistics
func (q *DatabaseQueue) GetJobStats(ctx context.Context, queue string) (*QueueStats, error) {
	stats := &QueueStats{
		QueueName: queue,
	}

	// Count jobs by status
	statusCounts := make(map[string]int64)
	rows, err := q.db.WithContext(ctx).
		Table(q.tableName).
		Select("status, COUNT(*) as count").
		Where("queue = ?", queue).
		Group("status").
		Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			continue
		}
		statusCounts[status] = count
	}

	stats.Pending = statusCounts[string(JobStatusPending)]
	stats.Processing = statusCounts[string(JobStatusProcessing)]
	stats.Completed = statusCounts[string(JobStatusCompleted)]
	stats.Failed = statusCounts[string(JobStatusFailed)]

	// Count delayed jobs
	err = q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ? AND available_at > ?", queue, JobStatusPending, time.Now()).
		Count(&stats.Delayed).Error

	if err != nil {
		return nil, err
	}

	stats.TotalJobs = stats.Pending + stats.Processing + stats.Completed + stats.Failed

	// Get last job time
	var lastJob JobRecord
	err = q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ?", queue).
		Order("created_at DESC").
		First(&lastJob).Error

	if err == nil {
		stats.LastJobAt = lastJob.CreatedAt
	}

	// Calculate throughput (jobs completed in last hour)
	var completedLastHour int64
	oneHourAgo := time.Now().Add(-time.Hour)
	err = q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ? AND processed_at > ?", queue, JobStatusCompleted, oneHourAgo).
		Count(&completedLastHour).Error

	if err == nil {
		stats.Throughput = float64(completedLastHour) // jobs per hour
	}

	return stats, nil
}

// PurgeQueue purges all jobs from a queue
func (q *DatabaseQueue) PurgeQueue(ctx context.Context, queue string) error {
	return q.Clear(ctx, queue)
}

// GetQueueSize returns the queue size
func (q *DatabaseQueue) GetQueueSize(ctx context.Context, queue string) (int64, error) {
	return q.Size(ctx, queue)
}

// GetDelayedJobs returns delayed jobs
func (q *DatabaseQueue) GetDelayedJobs(ctx context.Context, queue string) ([]EnhancedJob, error) {
	var records []JobRecord

	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ? AND available_at > ?", queue, JobStatusPending, time.Now()).
		Order("available_at ASC").
		Find(&records).Error

	if err != nil {
		return nil, err
	}

	var jobs []EnhancedJob
	for _, record := range records {
		job, err := q.recordToJob(&record)
		if err != nil {
			continue
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// Helper methods

// convertToEnhancedJob converts a regular job to an enhanced job
func (q *DatabaseQueue) convertToEnhancedJob(job Job) EnhancedJob {
	return &EnhancedBaseJob{
		BaseJob: BaseJob{
			Name:       job.GetName(),
			Payload:    job.GetPayload(),
			Queue:      job.GetQueue(),
			Delay:      job.GetDelay(),
			MaxRetries: job.GetMaxRetries(),
			RetryDelay: job.GetRetryDelay(),
		},
		ID:        generateJobID(),
		Priority:  PriorityNormal,
		Tags:      []string{},
		Timeout:   30 * time.Second,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Status:    JobStatusPending,
		Metadata:  make(map[string]interface{}),
	}
}

// recordToJob converts a database record to an enhanced job
func (q *DatabaseQueue) recordToJob(record *JobRecord) (EnhancedJob, error) {
	// Deserialize payload
	var payload interface{}
	if err := json.Unmarshal([]byte(record.Payload), &payload); err != nil {
		return nil, err
	}

	// Deserialize tags
	var tags []string
	if record.Tags != "" {
		if err := json.Unmarshal([]byte(record.Tags), &tags); err != nil {
			tags = []string{}
		}
	}

	// Deserialize metadata
	var metadata map[string]interface{}
	if record.Metadata != "" {
		if err := json.Unmarshal([]byte(record.Metadata), &metadata); err != nil {
			metadata = make(map[string]interface{})
		}
	}

	job := &EnhancedBaseJob{
		BaseJob: BaseJob{
			Name:       record.Name,
			Payload:    payload,
			Queue:      record.Queue,
			MaxRetries: record.MaxRetries,
			Attempts:   record.Attempts,
		},
		ID:        record.ID,
		Priority:  JobPriority(record.Priority),
		Tags:      tags,
		Timeout:   time.Duration(record.Timeout) * time.Second,
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
		Status:    JobStatus(record.Status),
		Metadata:  metadata,
	}

	return job, nil
}

// recordToJobData converts a database record to job data
func (q *DatabaseQueue) recordToJobData(record *JobRecord) JobData {
	var payload map[string]interface{}
	json.Unmarshal([]byte(record.Payload), &payload)

	return JobData{
		ID:          record.ID,
		Name:        record.Name,
		Queue:       record.Queue,
		Payload:     payload,
		Attempts:    record.Attempts,
		MaxRetries:  record.MaxRetries,
		RetryDelay:  time.Duration(record.Timeout) * time.Second,
		CreatedAt:   record.CreatedAt,
		AvailableAt: record.AvailableAt,
		ProcessedAt: record.ProcessedAt,
		FailedAt:    record.FailedAt,
		Error:       record.Error,
	}
}

// generateJobID generates a unique job ID
func generateJobID() string {
	return fmt.Sprintf("job_%d_%d", time.Now().Unix(), time.Now().Nanosecond())
}

// WorkerPool manages multiple workers
type WorkerPool struct {
	workers     []*EnhancedWorker
	queue       EnhancedQueue
	queueName   string
	workerCount int
	stopChan    chan struct{}
	doneChan    chan struct{}
	stats       *WorkerPoolStats
	mutex       sync.RWMutex
}

// WorkerPoolStats represents worker pool statistics
type WorkerPoolStats struct {
	TotalWorkers   int           `json:"total_workers"`
	ActiveWorkers  int           `json:"active_workers"`
	IdleWorkers    int           `json:"idle_workers"`
	ProcessedJobs  int64         `json:"processed_jobs"`
	FailedJobs     int64         `json:"failed_jobs"`
	AverageJobTime time.Duration `json:"average_job_time"`
	Uptime         time.Duration `json:"uptime"`
	StartedAt      time.Time     `json:"started_at"`
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(queue EnhancedQueue, queueName string, workerCount int) *WorkerPool {
	return &WorkerPool{
		workers:     make([]*EnhancedWorker, 0, workerCount),
		queue:       queue,
		queueName:   queueName,
		workerCount: workerCount,
		stopChan:    make(chan struct{}),
		doneChan:    make(chan struct{}),
		stats: &WorkerPoolStats{
			TotalWorkers: workerCount,
			StartedAt:    time.Now(),
		},
	}
}

// Start starts the worker pool
func (p *WorkerPool) Start(ctx context.Context) error {
	defer close(p.doneChan)

	// Start workers
	for i := 0; i < p.workerCount; i++ {
		worker := NewEnhancedWorker(p.queue, p.queueName, fmt.Sprintf("worker-%d", i))
		worker.SetStats(p.stats)
		p.workers = append(p.workers, worker)

		go func(w *EnhancedWorker) {
			if err := w.Start(ctx); err != nil {
				log.Printf("Worker %s error: %v", w.GetName(), err)
			}
		}(worker)
	}

	// Wait for stop signal
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.stopChan:
		return nil
	}
}

// Stop stops the worker pool
func (p *WorkerPool) Stop() {
	close(p.stopChan)

	// Stop all workers
	for _, worker := range p.workers {
		worker.Stop()
	}

	<-p.doneChan
}

// GetStats returns worker pool statistics
func (p *WorkerPool) GetStats() *WorkerPoolStats {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := *p.stats
	stats.Uptime = time.Since(stats.StartedAt)

	// Count active/idle workers
	for _, worker := range p.workers {
		if worker.IsActive() {
			stats.ActiveWorkers++
		} else {
			stats.IdleWorkers++
		}
	}

	return &stats
}

// EnhancedWorker represents an enhanced worker
type EnhancedWorker struct {
	*Worker
	name     string
	isActive bool
	stats    *WorkerPoolStats
	mutex    sync.RWMutex
}

// NewEnhancedWorker creates a new enhanced worker
func NewEnhancedWorker(queue EnhancedQueue, queueName, name string) *EnhancedWorker {
	baseWorker := NewWorker(queue, queueName)
	return &EnhancedWorker{
		Worker: baseWorker,
		name:   name,
	}
}

// SetStats sets the worker pool stats reference
func (w *EnhancedWorker) SetStats(stats *WorkerPoolStats) {
	w.stats = stats
}

// GetName returns the worker name
func (w *EnhancedWorker) GetName() string {
	return w.name
}

// IsActive returns whether the worker is active
func (w *EnhancedWorker) IsActive() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.isActive
}

// setActive sets the worker active status
func (w *EnhancedWorker) setActive(active bool) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.isActive = active
}

// Start starts the enhanced worker
func (w *EnhancedWorker) Start(ctx context.Context) error {
	return w.Worker.Start(ctx)
}

// processJob processes a job with enhanced tracking
func (w *EnhancedWorker) processJob(ctx context.Context) error {
	w.setActive(true)
	defer w.setActive(false)

	startTime := time.Now()

	// Process the job using base worker logic
	err := w.Worker.processJob(ctx)

	// Update stats
	if w.stats != nil {
		duration := time.Since(startTime)
		if err != nil {
			w.stats.FailedJobs++
		} else {
			w.stats.ProcessedJobs++
		}

		// Update average job time (simple moving average)
		if w.stats.AverageJobTime == 0 {
			w.stats.AverageJobTime = duration
		} else {
			w.stats.AverageJobTime = (w.stats.AverageJobTime + duration) / 2
		}
	}

	return err
}
