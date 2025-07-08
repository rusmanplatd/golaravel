package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// BatchStatus represents the status of a job batch
type BatchStatus string

const (
	BatchStatusPending    BatchStatus = "pending"
	BatchStatusProcessing BatchStatus = "processing"
	BatchStatusCompleted  BatchStatus = "completed"
	BatchStatusFailed     BatchStatus = "failed"
	BatchStatusCancelled  BatchStatus = "cancelled"
)

// JobBatch represents a batch of jobs
type JobBatch struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	TotalJobs        int                    `json:"total_jobs"`
	PendingJobs      int                    `json:"pending_jobs"`
	ProcessedJobs    int                    `json:"processed_jobs"`
	FailedJobs       int                    `json:"failed_jobs"`
	CancelledJobs    int                    `json:"cancelled_jobs"`
	Status           BatchStatus            `json:"status"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	CompletedAt      *time.Time             `json:"completed_at,omitempty"`
	CancelledAt      *time.Time             `json:"cancelled_at,omitempty"`
	FailedAt         *time.Time             `json:"failed_at,omitempty"`
	Options          BatchOptions           `json:"options"`
	Jobs             []BatchJob             `json:"jobs"`
	Metadata         map[string]interface{} `json:"metadata"`
	AllowFailures    bool                   `json:"allow_failures"`
	FailureThreshold int                    `json:"failure_threshold"`
	mutex            sync.RWMutex
	onProgressFunc   func(*JobBatch)
	onCompletedFunc  func(*JobBatch)
	onFailedFunc     func(*JobBatch, error)
	onCancelledFunc  func(*JobBatch)
}

// BatchJob represents a job within a batch
type BatchJob struct {
	ID          string                 `json:"id"`
	BatchID     string                 `json:"batch_id"`
	JobName     string                 `json:"job_name"`
	JobPayload  map[string]interface{} `json:"job_payload"`
	Status      JobStatus              `json:"status"`
	Queue       string                 `json:"queue"`
	Attempts    int                    `json:"attempts"`
	MaxRetries  int                    `json:"max_retries"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	FailedAt    *time.Time             `json:"failed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// BatchOptions represents options for job batches
type BatchOptions struct {
	AllowFailures    bool          `json:"allow_failures"`
	FailureThreshold int           `json:"failure_threshold"`
	Timeout          time.Duration `json:"timeout"`
	RetryDelay       time.Duration `json:"retry_delay"`
	MaxRetries       int           `json:"max_retries"`
	OnProgress       string        `json:"on_progress,omitempty"`
	OnCompleted      string        `json:"on_completed,omitempty"`
	OnFailed         string        `json:"on_failed,omitempty"`
	OnCancelled      string        `json:"on_cancelled,omitempty"`
	CancelOnFailure  bool          `json:"cancel_on_failure"`
	DeleteOnComplete bool          `json:"delete_on_complete"`
	Tags             []string      `json:"tags"`
	Queue            string        `json:"queue"`
}

// BatchBuilder helps build job batches
type BatchBuilder struct {
	name            string
	jobs            []Job
	options         BatchOptions
	onProgressFunc  func(*JobBatch)
	onCompletedFunc func(*JobBatch)
	onFailedFunc    func(*JobBatch, error)
	onCancelledFunc func(*JobBatch)
}

// NewBatchBuilder creates a new batch builder
func NewBatchBuilder() *BatchBuilder {
	return &BatchBuilder{
		jobs: make([]Job, 0),
		options: BatchOptions{
			AllowFailures:    false,
			FailureThreshold: 0,
			Timeout:          30 * time.Minute,
			RetryDelay:       time.Minute,
			MaxRetries:       3,
			CancelOnFailure:  true,
			DeleteOnComplete: false,
			Queue:            "default",
		},
	}
}

// Name sets the batch name
func (b *BatchBuilder) Name(name string) *BatchBuilder {
	b.name = name
	return b
}

// Add adds a job to the batch
func (b *BatchBuilder) Add(job Job) *BatchBuilder {
	b.jobs = append(b.jobs, job)
	return b
}

// AddJobs adds multiple jobs to the batch
func (b *BatchBuilder) AddJobs(jobs []Job) *BatchBuilder {
	b.jobs = append(b.jobs, jobs...)
	return b
}

// AllowFailures allows the batch to continue even if some jobs fail
func (b *BatchBuilder) AllowFailures(threshold int) *BatchBuilder {
	b.options.AllowFailures = true
	b.options.FailureThreshold = threshold
	b.options.CancelOnFailure = false
	return b
}

// OnQueue sets the queue for the batch
func (b *BatchBuilder) OnQueue(queue string) *BatchBuilder {
	b.options.Queue = queue
	return b
}

// WithTimeout sets the batch timeout
func (b *BatchBuilder) WithTimeout(timeout time.Duration) *BatchBuilder {
	b.options.Timeout = timeout
	return b
}

// WithRetry sets retry options
func (b *BatchBuilder) WithRetry(maxRetries int, delay time.Duration) *BatchBuilder {
	b.options.MaxRetries = maxRetries
	b.options.RetryDelay = delay
	return b
}

// WithTags adds tags to the batch
func (b *BatchBuilder) WithTags(tags []string) *BatchBuilder {
	b.options.Tags = tags
	return b
}

// OnProgress sets a callback for progress updates
func (b *BatchBuilder) OnProgress(callback func(*JobBatch)) *BatchBuilder {
	b.onProgressFunc = callback
	return b
}

// OnCompleted sets a callback for batch completion
func (b *BatchBuilder) OnCompleted(callback func(*JobBatch)) *BatchBuilder {
	b.onCompletedFunc = callback
	return b
}

// OnFailed sets a callback for batch failure
func (b *BatchBuilder) OnFailed(callback func(*JobBatch, error)) *BatchBuilder {
	b.onFailedFunc = callback
	return b
}

// OnCancelled sets a callback for batch cancellation
func (b *BatchBuilder) OnCancelled(callback func(*JobBatch)) *BatchBuilder {
	b.onCancelledFunc = callback
	return b
}

// DeleteWhenCompleted deletes the batch when completed
func (b *BatchBuilder) DeleteWhenCompleted() *BatchBuilder {
	b.options.DeleteOnComplete = true
	return b
}

// Build creates the job batch
func (b *BatchBuilder) Build() *JobBatch {
	batch := &JobBatch{
		ID:               ulid.Make().String(),
		Name:             b.name,
		TotalJobs:        len(b.jobs),
		PendingJobs:      len(b.jobs),
		ProcessedJobs:    0,
		FailedJobs:       0,
		CancelledJobs:    0,
		Status:           BatchStatusPending,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		Options:          b.options,
		Jobs:             make([]BatchJob, 0, len(b.jobs)),
		Metadata:         make(map[string]interface{}),
		AllowFailures:    b.options.AllowFailures,
		FailureThreshold: b.options.FailureThreshold,
		onProgressFunc:   b.onProgressFunc,
		onCompletedFunc:  b.onCompletedFunc,
		onFailedFunc:     b.onFailedFunc,
		onCancelledFunc:  b.onCancelledFunc,
	}

	// Convert jobs to batch jobs
	for _, job := range b.jobs {
		batchJob := BatchJob{
			ID:         ulid.Make().String(),
			BatchID:    batch.ID,
			JobName:    job.GetName(),
			JobPayload: convertPayloadToMap(job.GetPayload()),
			Status:     JobStatusPending,
			Queue:      job.GetQueue(),
			Attempts:   0,
			MaxRetries: job.GetMaxRetries(),
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
			Metadata:   make(map[string]interface{}),
		}
		batch.Jobs = append(batch.Jobs, batchJob)
	}

	return batch
}

// Dispatch dispatches the batch to the queue
func (b *BatchBuilder) Dispatch(ctx context.Context, batchManager *BatchManager) (*JobBatch, error) {
	batch := b.Build()
	return batchManager.Dispatch(ctx, batch)
}

// BatchManager manages job batches
type BatchManager struct {
	queue    Queue
	store    BatchStore
	registry *JobRegistry
	mutex    sync.RWMutex
}

// NewBatchManager creates a new batch manager
func NewBatchManager(queue Queue, store BatchStore, registry *JobRegistry) *BatchManager {
	return &BatchManager{
		queue:    queue,
		store:    store,
		registry: registry,
	}
}

// Dispatch dispatches a batch of jobs
func (m *BatchManager) Dispatch(ctx context.Context, batch *JobBatch) (*JobBatch, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Store the batch
	if err := m.store.StoreBatch(ctx, batch); err != nil {
		return nil, fmt.Errorf("failed to store batch: %w", err)
	}

	// Dispatch individual jobs with batch ID
	for i, batchJob := range batch.Jobs {
		// Create a wrapped job that updates batch progress
		wrappedJob := &BatchedJob{
			JobID:        batchJob.ID,
			BatchID:      batch.ID,
			OriginalJob:  m.createJobFromBatchJob(&batchJob),
			BatchManager: m,
		}

		// Push to queue
		if err := m.queue.Push(ctx, wrappedJob); err != nil {
			// Mark this job as failed
			batch.Jobs[i].Status = JobStatusFailed
			batch.Jobs[i].Error = err.Error()
			batch.Jobs[i].FailedAt = &batch.Jobs[i].UpdatedAt
			batch.FailedJobs++
			batch.PendingJobs--
			continue
		}

		// Mark job as queued
		batch.Jobs[i].Status = JobStatusPending
	}

	// Update batch status
	if batch.FailedJobs > 0 && !batch.AllowFailures {
		batch.Status = BatchStatusFailed
		now := time.Now()
		batch.FailedAt = &now
	} else if batch.PendingJobs == 0 && batch.ProcessedJobs == 0 {
		batch.Status = BatchStatusFailed
		now := time.Now()
		batch.FailedAt = &now
	} else {
		batch.Status = BatchStatusProcessing
	}

	batch.UpdatedAt = time.Now()

	// Update stored batch
	if err := m.store.UpdateBatch(ctx, batch); err != nil {
		return nil, fmt.Errorf("failed to update batch: %w", err)
	}

	return batch, nil
}

// GetBatch retrieves a batch by ID
func (m *BatchManager) GetBatch(ctx context.Context, batchID string) (*JobBatch, error) {
	return m.store.GetBatch(ctx, batchID)
}

// CancelBatch cancels a batch
func (m *BatchManager) CancelBatch(ctx context.Context, batchID string) error {
	batch, err := m.store.GetBatch(ctx, batchID)
	if err != nil {
		return err
	}

	if batch.Status == BatchStatusCompleted || batch.Status == BatchStatusCancelled {
		return fmt.Errorf("batch already completed or cancelled")
	}

	batch.Status = BatchStatusCancelled
	now := time.Now()
	batch.CancelledAt = &now
	batch.UpdatedAt = now

	// Cancel pending jobs
	for i, job := range batch.Jobs {
		if job.Status == JobStatusPending || job.Status == JobStatusProcessing {
			batch.Jobs[i].Status = JobStatusCanceled
			batch.Jobs[i].UpdatedAt = now
			batch.CancelledJobs++
			if job.Status == JobStatusPending {
				batch.PendingJobs--
			}
		}
	}

	// Update stored batch
	if err := m.store.UpdateBatch(ctx, batch); err != nil {
		return err
	}

	// Call cancelled callback
	if batch.onCancelledFunc != nil {
		go batch.onCancelledFunc(batch)
	}

	return nil
}

// DeleteBatch deletes a batch
func (m *BatchManager) DeleteBatch(ctx context.Context, batchID string) error {
	return m.store.DeleteBatch(ctx, batchID)
}

// ListBatches lists batches with pagination
func (m *BatchManager) ListBatches(ctx context.Context, limit, offset int) ([]*JobBatch, error) {
	return m.store.ListBatches(ctx, limit, offset)
}

// UpdateJobProgress updates the progress of a job in a batch
func (m *BatchManager) UpdateJobProgress(ctx context.Context, batchID, jobID string, status JobStatus, err error) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	batch, batchErr := m.store.GetBatch(ctx, batchID)
	if batchErr != nil {
		return batchErr
	}

	// Find and update the job
	jobFound := false
	for i, job := range batch.Jobs {
		if job.ID == jobID {
			jobFound = true
			oldStatus := job.Status
			batch.Jobs[i].Status = status
			batch.Jobs[i].UpdatedAt = time.Now()

			// Update counters based on status change
			switch oldStatus {
			case JobStatusPending:
				batch.PendingJobs--
			case JobStatusProcessing:
				// No change to pending jobs
			}

			switch status {
			case JobStatusProcessing:
				now := time.Now()
				batch.Jobs[i].StartedAt = &now
			case JobStatusCompleted:
				batch.ProcessedJobs++
				now := time.Now()
				batch.Jobs[i].CompletedAt = &now
			case JobStatusFailed:
				batch.FailedJobs++
				now := time.Now()
				batch.Jobs[i].FailedAt = &now
				if err != nil {
					batch.Jobs[i].Error = err.Error()
				}
			case JobStatusCanceled:
				batch.CancelledJobs++
			}

			batch.Jobs[i].Attempts++
			break
		}
	}

	if !jobFound {
		return fmt.Errorf("job not found in batch")
	}

	// Check if batch is complete or failed
	totalCompleted := batch.ProcessedJobs + batch.FailedJobs + batch.CancelledJobs

	if totalCompleted >= batch.TotalJobs {
		// Batch is complete
		if batch.FailedJobs > 0 && (!batch.AllowFailures || batch.FailedJobs > batch.FailureThreshold) {
			batch.Status = BatchStatusFailed
			now := time.Now()
			batch.FailedAt = &now

			// Call failed callback
			if batch.onFailedFunc != nil {
				go batch.onFailedFunc(batch, fmt.Errorf("batch failed with %d failed jobs", batch.FailedJobs))
			}
		} else {
			batch.Status = BatchStatusCompleted
			now := time.Now()
			batch.CompletedAt = &now

			// Call completed callback
			if batch.onCompletedFunc != nil {
				go batch.onCompletedFunc(batch)
			}

			// Delete if requested
			if batch.Options.DeleteOnComplete {
				go func() {
					time.Sleep(1 * time.Second) // Small delay to allow callbacks to complete
					m.DeleteBatch(context.Background(), batch.ID)
				}()
			}
		}
	} else {
		// Call progress callback
		if batch.onProgressFunc != nil {
			go batch.onProgressFunc(batch)
		}
	}

	batch.UpdatedAt = time.Now()

	// Update stored batch
	return m.store.UpdateBatch(ctx, batch)
}

// Helper methods

func (m *BatchManager) createJobFromBatchJob(batchJob *BatchJob) Job {
	// Try to create job from registry
	if job, err := m.registry.Create(batchJob.JobName); err == nil {
		// Set job properties
		if baseJob, ok := job.(*BaseJob); ok {
			baseJob.Name = batchJob.JobName
			baseJob.Payload = batchJob.JobPayload
			baseJob.Queue = batchJob.Queue
			baseJob.MaxRetries = batchJob.MaxRetries
		}
		return job
	}

	// Fallback to function job
	return NewFunctionJob(batchJob.JobName, batchJob.JobPayload, func(ctx context.Context, payload interface{}) error {
		return fmt.Errorf("job handler not found for: %s", batchJob.JobName)
	})
}

func convertPayloadToMap(payload interface{}) map[string]interface{} {
	if payload == nil {
		return make(map[string]interface{})
	}

	if m, ok := payload.(map[string]interface{}); ok {
		return m
	}

	// Try to convert via JSON
	data, err := json.Marshal(payload)
	if err != nil {
		return map[string]interface{}{"data": payload}
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return map[string]interface{}{"data": payload}
	}

	return result
}

// BatchedJob wraps a job to provide batch functionality
type BatchedJob struct {
	JobID        string
	BatchID      string
	OriginalJob  Job
	BatchManager *BatchManager
}

// Handle executes the original job and updates batch progress
func (bj *BatchedJob) Handle(ctx context.Context) error {
	// Update status to processing
	bj.BatchManager.UpdateJobProgress(ctx, bj.BatchID, bj.JobID, JobStatusProcessing, nil)

	// Execute original job
	err := bj.OriginalJob.Handle(ctx)

	// Update status based on result
	if err != nil {
		bj.BatchManager.UpdateJobProgress(ctx, bj.BatchID, bj.JobID, JobStatusFailed, err)
		return err
	}

	bj.BatchManager.UpdateJobProgress(ctx, bj.BatchID, bj.JobID, JobStatusCompleted, nil)
	return nil
}

// Failed handles job failure
func (bj *BatchedJob) Failed(ctx context.Context, err error) error {
	bj.BatchManager.UpdateJobProgress(ctx, bj.BatchID, bj.JobID, JobStatusFailed, err)
	return bj.OriginalJob.Failed(ctx, err)
}

// Implement other Job interface methods by delegating to OriginalJob
func (bj *BatchedJob) GetID() string                       { return bj.JobID }
func (bj *BatchedJob) GetName() string                     { return bj.OriginalJob.GetName() }
func (bj *BatchedJob) GetPayload() interface{}             { return bj.OriginalJob.GetPayload() }
func (bj *BatchedJob) GetQueue() string                    { return bj.OriginalJob.GetQueue() }
func (bj *BatchedJob) GetDelay() time.Duration             { return bj.OriginalJob.GetDelay() }
func (bj *BatchedJob) GetTimeout() time.Duration           { return bj.OriginalJob.GetTimeout() }
func (bj *BatchedJob) GetCreatedAt() time.Time             { return bj.OriginalJob.GetCreatedAt() }
func (bj *BatchedJob) GetUpdatedAt() time.Time             { return bj.OriginalJob.GetUpdatedAt() }
func (bj *BatchedJob) GetMaxRetries() int                  { return bj.OriginalJob.GetMaxRetries() }
func (bj *BatchedJob) GetRetryDelay() time.Duration        { return bj.OriginalJob.GetRetryDelay() }
func (bj *BatchedJob) GetAttempts() int                    { return bj.OriginalJob.GetAttempts() }
func (bj *BatchedJob) IncrementAttempts()                  { bj.OriginalJob.IncrementAttempts() }
func (bj *BatchedJob) GetStatus() string                   { return bj.OriginalJob.GetStatus() }
func (bj *BatchedJob) SetStatus(status string)             { bj.OriginalJob.SetStatus(status) }
func (bj *BatchedJob) GetPriority() int                    { return bj.OriginalJob.GetPriority() }
func (bj *BatchedJob) GetTags() []string                   { return bj.OriginalJob.GetTags() }
func (bj *BatchedJob) GetMetadata() map[string]interface{} { return bj.OriginalJob.GetMetadata() }
func (bj *BatchedJob) SetMetadata(key string, value interface{}) {
	bj.OriginalJob.SetMetadata(key, value)
}
func (bj *BatchedJob) ShouldRetry(attempt int, err error) bool {
	return bj.OriginalJob.ShouldRetry(attempt, err)
}

// Add missing methods for the unified Job interface
func (bj *BatchedJob) CanRetry() bool {
	return bj.OriginalJob.CanRetry()
}

func (bj *BatchedJob) GetNextRetryAt() time.Time {
	return bj.OriginalJob.GetNextRetryAt()
}

func (bj *BatchedJob) GetJobStatus() JobStatus {
	return bj.OriginalJob.GetJobStatus()
}

func (bj *BatchedJob) SetJobStatus(status JobStatus) {
	bj.OriginalJob.SetJobStatus(status)
}

// BatchStore interface for persisting batch data
type BatchStore interface {
	StoreBatch(ctx context.Context, batch *JobBatch) error
	GetBatch(ctx context.Context, batchID string) (*JobBatch, error)
	UpdateBatch(ctx context.Context, batch *JobBatch) error
	DeleteBatch(ctx context.Context, batchID string) error
	ListBatches(ctx context.Context, limit, offset int) ([]*JobBatch, error)
	PruneBatches(ctx context.Context, before time.Time) (int64, error)
}

// Convenience functions for creating batches

// Batch creates a new batch builder
func Batch() *BatchBuilder {
	return NewBatchBuilder()
}

// BatchJobs creates a batch with the given jobs
func BatchJobs(name string, jobs []Job) *BatchBuilder {
	return NewBatchBuilder().Name(name).AddJobs(jobs)
}
