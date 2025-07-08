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

// DatabaseQueue implements a database-backed queue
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
	job, ok := job.(Job)
	if !ok {
		// Convert regular job to job
		job = q.convertToJob(job)
	}

	return q.pushJob(ctx, job)
}

// PushOn pushes a job to a specific queue
func (q *DatabaseQueue) PushOn(ctx context.Context, queue string, job Job) error {
	job, ok := job.(Job)
	if !ok {
		job = q.convertToJob(job)
	}

	// Set the queue
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Queue = queue
	}

	return q.pushJob(ctx, job)
}

// PushAfter pushes a job with a delay
func (q *DatabaseQueue) PushAfter(ctx context.Context, delay time.Duration, job Job) error {
	job, ok := job.(Job)
	if !ok {
		job = q.convertToJob(job)
	}

	// Set the delay
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Delay = delay
	}

	return q.pushJob(ctx, job)
}

// PushWithPriority pushes a job with a specific priority
func (q *DatabaseQueue) PushWithPriority(ctx context.Context, job Job, priority JobPriority) error {
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Priority = int(priority)
	}
	return q.pushJob(ctx, job)
}

// PushWithDelay pushes a job with a delay
func (q *DatabaseQueue) PushWithDelay(ctx context.Context, job Job, delay time.Duration) error {
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Delay = delay
	}
	return q.pushJob(ctx, job)
}

// PushWithTags pushes a job with tags
func (q *DatabaseQueue) PushWithTags(ctx context.Context, job Job, tags []string) error {
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Tags = tags
	}
	return q.pushJob(ctx, job)
}

// pushJob pushes an job to the database
func (q *DatabaseQueue) pushJob(ctx context.Context, job Job) error {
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
	job, err := q.PopWithPriority(ctx, queue)
	if err != nil {
		return nil, err
	}
	return job, nil
}

// PopWithPriority pops a job with priority consideration
func (q *DatabaseQueue) PopWithPriority(ctx context.Context, queue string) (Job, error) {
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
		job, ok := job.(Job)
		if !ok {
			job = q.convertToJob(job)
		}

		// Set queue
		if baseJob, ok := job.(*BaseJob); ok {
			baseJob.Queue = queue
		}

		// Serialize data
		payloadBytes, _ := json.Marshal(job.GetPayload())
		tagsBytes, _ := json.Marshal(job.GetTags())
		metadataBytes, _ := json.Marshal(job.GetMetadata())

		record := JobRecord{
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
	job, ok := job.(Job)
	if !ok {
		return fmt.Errorf("job must implement Job interface")
	}

	now := time.Now()

	return q.db.WithContext(ctx).
		Table(q.tableName).
		Where("id = ?", job.GetID()).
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
func (q *DatabaseQueue) GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]Job, error) {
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

	var jobs []Job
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
func (q *DatabaseQueue) GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]Job, error) {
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

	var jobs []Job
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
			"status":     JobStatusCanceled,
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
func (q *DatabaseQueue) GetDelayedJobs(ctx context.Context, queue string) ([]Job, error) {
	var records []JobRecord

	err := q.db.WithContext(ctx).
		Table(q.tableName).
		Where("queue = ? AND status = ? AND available_at > ?", queue, JobStatusPending, time.Now()).
		Order("available_at ASC").
		Find(&records).Error

	if err != nil {
		return nil, err
	}

	var jobs []Job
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

// convertToJob converts a regular job to an job
func (q *DatabaseQueue) convertToJob(job Job) Job {
	// If it's already a BaseJob, return as is
	if baseJob, ok := job.(*BaseJob); ok {
		return baseJob
	}

	// Create a new BaseJob from the job interface
	return &BaseJob{
		ID:         job.GetID(),
		Name:       job.GetName(),
		Queue:      job.GetQueue(),
		Payload:    job.GetPayload(),
		Priority:   job.GetPriority(),
		Tags:       job.GetTags(),
		Metadata:   job.GetMetadata(),
		Delay:      job.GetDelay(),
		Timeout:    job.GetTimeout(),
		MaxRetries: job.GetMaxRetries(),
		RetryDelay: job.GetRetryDelay(),
		Attempts:   job.GetAttempts(),
		Status:     job.GetStatus(),
		CreatedAt:  job.GetCreatedAt(),
		UpdatedAt:  job.GetUpdatedAt(),
	}
}

// recordToJob converts a database record to an job
func (q *DatabaseQueue) recordToJob(record *JobRecord) (Job, error) {
	var payload interface{}
	if record.Payload != "" {
		if err := json.Unmarshal([]byte(record.Payload), &payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal job payload: %w", err)
		}
	}

	var tags []string
	if record.Tags != "" {
		if err := json.Unmarshal([]byte(record.Tags), &tags); err != nil {
			return nil, fmt.Errorf("failed to unmarshal job tags: %w", err)
		}
	}

	var metadata map[string]interface{}
	if record.Metadata != "" {
		if err := json.Unmarshal([]byte(record.Metadata), &metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal job metadata: %w", err)
		}
	}

	return &BaseJob{
		ID:          record.ID,
		Name:        record.Name,
		Queue:       record.Queue,
		Payload:     payload,
		Priority:    record.Priority,
		Tags:        tags,
		Metadata:    metadata,
		Timeout:     time.Duration(record.Timeout) * time.Second,
		MaxRetries:  record.MaxRetries,
		Attempts:    record.Attempts,
		Status:      record.Status,
		CreatedAt:   record.CreatedAt,
		UpdatedAt:   record.UpdatedAt,
		FailedAt:    record.FailedAt,
		ProcessedAt: record.ProcessedAt,
	}, nil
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
	workers     []*Worker
	queue       Queue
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
func NewWorkerPool(queue Queue, queueName string, workerCount int) *WorkerPool {
	return &WorkerPool{
		workers:     make([]*Worker, 0, workerCount),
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
		worker := NewWorker(p.queue, p.queueName)
		p.workers = append(p.workers, worker)

		go func(w *Worker) {
			if err := w.Start(ctx); err != nil {
				log.Printf("Worker error: %v", err)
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

	// Count active/idle workers - simplified since we removed the worker
	stats.ActiveWorkers = len(p.workers) // Assume all are active for now
	stats.IdleWorkers = 0

	return &stats
}
