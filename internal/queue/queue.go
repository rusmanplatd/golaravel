package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusCanceled   JobStatus = "canceled"
	JobStatusDelayed    JobStatus = "delayed"
)

// JobPriority represents job priority levels
type JobPriority int

const (
	PriorityLow      JobPriority = 1
	PriorityNormal   JobPriority = 5
	PriorityHigh     JobPriority = 10
	PriorityCritical JobPriority = 15
)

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

// Job represents a job that can be queued - unified interface
type Job interface {
	// Core job methods
	Handle(ctx context.Context) error
	Failed(ctx context.Context, err error) error

	// Job identification and metadata
	GetID() string
	GetName() string
	GetQueue() string
	GetPayload() interface{}

	// Timing and delays
	GetDelay() time.Duration
	GetTimeout() time.Duration
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time

	// Retry logic
	GetMaxRetries() int
	GetRetryDelay() time.Duration
	GetAttempts() int
	IncrementAttempts()
	ShouldRetry(attempt int, err error) bool
	CanRetry() bool
	GetNextRetryAt() time.Time

	// Status and priority
	GetStatus() string
	SetStatus(status string)
	GetJobStatus() JobStatus
	SetJobStatus(status JobStatus)
	GetPriority() int

	// Additional metadata
	GetTags() []string
	GetMetadata() map[string]interface{}
	SetMetadata(key string, value interface{})
}

// BaseJob provides a base implementation for jobs with Laravel-style patterns
type BaseJob struct {
	ID       string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	Name     string                 `json:"name" gorm:"index"`
	Queue    string                 `json:"queue" gorm:"index"`
	Payload  interface{}            `json:"payload" gorm:"type:jsonb"`
	Status   string                 `json:"status" gorm:"index"`
	Priority int                    `json:"priority" gorm:"index;default:0"`
	Tags     []string               `json:"tags" gorm:"type:jsonb"`
	Metadata map[string]interface{} `json:"metadata" gorm:"type:jsonb"`

	// Timing fields
	Delay   time.Duration `json:"delay"`
	Timeout time.Duration `json:"timeout"`

	// Retry fields
	MaxRetries int           `json:"max_retries" gorm:"default:3"`
	RetryDelay time.Duration `json:"retry_delay"`
	Attempts   int           `json:"attempts" gorm:"default:0"`

	// Audit fields (Laravel-style)
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	FailedAt    *time.Time `json:"failed_at,omitempty"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
}

// BeforeCreate hook for GORM to generate ULID
func (j *BaseJob) BeforeCreate(tx *gorm.DB) error {
	if j.ID == "" {
		j.ID = ulid.Make().String()
	}
	if j.CreatedAt.IsZero() {
		j.CreatedAt = time.Now()
	}
	if j.UpdatedAt.IsZero() {
		j.UpdatedAt = time.Now()
	}
	if j.Status == "" {
		j.Status = "pending"
	}
	if j.Queue == "" {
		j.Queue = "default"
	}
	if j.MaxRetries == 0 {
		j.MaxRetries = 3
	}
	if j.RetryDelay == 0 {
		j.RetryDelay = time.Minute
	}
	if j.Timeout == 0 {
		j.Timeout = 30 * time.Second
	}
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	return nil
}

// BeforeUpdate hook for GORM to update timestamp
func (j *BaseJob) BeforeUpdate(tx *gorm.DB) error {
	j.UpdatedAt = time.Now()
	return nil
}

// Implement Job interface methods

// GetID returns the job ID
func (j *BaseJob) GetID() string {
	return j.ID
}

// GetName returns the job name
func (j *BaseJob) GetName() string {
	return j.Name
}

// GetPayload returns the job payload
func (j *BaseJob) GetPayload() interface{} {
	return j.Payload
}

// GetQueue returns the queue name
func (j *BaseJob) GetQueue() string {
	if j.Queue == "" {
		return "default"
	}
	return j.Queue
}

// GetDelay returns the delay before processing
func (j *BaseJob) GetDelay() time.Duration {
	return j.Delay
}

// GetTimeout returns the job timeout
func (j *BaseJob) GetTimeout() time.Duration {
	if j.Timeout == 0 {
		return 30 * time.Second
	}
	return j.Timeout
}

// GetCreatedAt returns the creation timestamp
func (j *BaseJob) GetCreatedAt() time.Time {
	return j.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (j *BaseJob) GetUpdatedAt() time.Time {
	return j.UpdatedAt
}

// GetMaxRetries returns the maximum number of retries
func (j *BaseJob) GetMaxRetries() int {
	if j.MaxRetries == 0 {
		return 3
	}
	return j.MaxRetries
}

// GetRetryDelay returns the delay between retries
func (j *BaseJob) GetRetryDelay() time.Duration {
	if j.RetryDelay == 0 {
		return time.Minute
	}
	return j.RetryDelay
}

// GetAttempts returns the number of attempts
func (j *BaseJob) GetAttempts() int {
	return j.Attempts
}

// IncrementAttempts increments the attempt counter
func (j *BaseJob) IncrementAttempts() {
	j.Attempts++
	j.UpdatedAt = time.Now()
}

// ShouldRetry determines if the job should be retried
func (j *BaseJob) ShouldRetry(attempt int, err error) bool {
	return attempt < j.GetMaxRetries()
}

// GetStatus returns the job status
func (j *BaseJob) GetStatus() string {
	if j.Status == "" {
		return "pending"
	}
	return j.Status
}

// SetStatus sets the job status
func (j *BaseJob) SetStatus(status string) {
	j.Status = status
	j.UpdatedAt = time.Now()
}

// GetPriority returns the job priority
func (j *BaseJob) GetPriority() int {
	return j.Priority
}

// GetTags returns the job tags
func (j *BaseJob) GetTags() []string {
	if j.Tags == nil {
		return []string{}
	}
	return j.Tags
}

// GetMetadata returns the job metadata
func (j *BaseJob) GetMetadata() map[string]interface{} {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	return j.Metadata
}

// SetMetadata sets a metadata key-value pair
func (j *BaseJob) SetMetadata(key string, value interface{}) {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	j.Metadata[key] = value
	j.UpdatedAt = time.Now()
}

// CanRetry checks if the job can be retried
func (j *BaseJob) CanRetry() bool {
	return j.Attempts < j.GetMaxRetries()
}

// GetNextRetryAt returns when the job should be retried next
func (j *BaseJob) GetNextRetryAt() time.Time {
	delay := j.GetRetryDelay()
	// Exponential backoff
	backoffDelay := time.Duration(j.Attempts) * delay
	return time.Now().Add(backoffDelay)
}

// GetJobStatus returns the job status as JobStatus
func (j *BaseJob) GetJobStatus() JobStatus {
	return JobStatus(j.Status)
}

// SetJobStatus sets the job status as JobStatus
func (j *BaseJob) SetJobStatus(status JobStatus) {
	j.Status = string(status)
	j.UpdatedAt = time.Now()
}

// Handle is a default implementation that should be overridden
func (j *BaseJob) Handle(ctx context.Context) error {
	return fmt.Errorf("job %s does not implement Handle method", j.Name)
}

// Failed is called when a job fails permanently
func (j *BaseJob) Failed(ctx context.Context, err error) error {
	now := time.Now()
	j.FailedAt = &now
	j.Status = "failed"
	j.UpdatedAt = now
	return nil
}

// FunctionJob wraps a function as a job
type FunctionJob struct {
	BaseJob
	HandlerFunc func(ctx context.Context, payload interface{}) error
	FailedFunc  func(ctx context.Context, payload interface{}, err error) error
}

// Handle executes the handler function
func (f *FunctionJob) Handle(ctx context.Context) error {
	return f.HandlerFunc(ctx, f.Payload)
}

// Failed executes the failed function
func (f *FunctionJob) Failed(ctx context.Context, err error) error {
	if f.FailedFunc != nil {
		return f.FailedFunc(ctx, f.Payload, err)
	}
	return f.BaseJob.Failed(ctx, err)
}

// NewFunctionJob creates a new function job
func NewFunctionJob(name string, payload interface{}, handler func(ctx context.Context, payload interface{}) error) Job {
	return &FunctionJob{
		BaseJob: BaseJob{
			Name:       name,
			Payload:    payload,
			Queue:      "default",
			MaxRetries: 3,
			RetryDelay: time.Minute,
		},
		HandlerFunc: handler,
	}
}

// JobData represents serialized job data
type JobData struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Queue       string                 `json:"queue"`
	Payload     map[string]interface{} `json:"payload"`
	Attempts    int                    `json:"attempts"`
	MaxRetries  int                    `json:"max_retries"`
	RetryDelay  time.Duration          `json:"retry_delay"`
	Delay       time.Duration          `json:"delay"`
	CreatedAt   time.Time              `json:"created_at"`
	AvailableAt time.Time              `json:"available_at"`
	ProcessedAt *time.Time             `json:"processed_at,omitempty"`
	FailedAt    *time.Time             `json:"failed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

// Queue represents a job queue
type Queue interface {
	Push(ctx context.Context, job Job) error
	PushOn(ctx context.Context, queue string, job Job) error
	PushAfter(ctx context.Context, delay time.Duration, job Job) error
	Pop(ctx context.Context, queue string) (Job, error)
	Later(ctx context.Context, delay time.Duration, job Job) error
	Bulk(ctx context.Context, jobs []Job, queue string) error
	Size(ctx context.Context, queue string) (int64, error)
	Clear(ctx context.Context, queue string) error
	Failed(ctx context.Context, job Job, err error) error
	Retry(ctx context.Context, jobID string) error
	Delete(ctx context.Context, jobID string) error
	GetFailedJobs(ctx context.Context, limit, offset int) ([]JobData, error)
	PurgeFailedJobs(ctx context.Context, before time.Time) (int64, error)

	// Priority and metadata operations
	PushWithPriority(ctx context.Context, job Job, priority JobPriority) error
	PushWithDelay(ctx context.Context, job Job, delay time.Duration) error
	PushWithTags(ctx context.Context, job Job, tags []string) error
	PopWithPriority(ctx context.Context, queue string) (Job, error)

	// Advanced query operations
	GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]Job, error)
	GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]Job, error)
	GetDelayedJobs(ctx context.Context, queue string) ([]Job, error)

	// Management operations
	CancelJob(ctx context.Context, jobID string) error
	RetryJob(ctx context.Context, jobID string) error
	GetJobStats(ctx context.Context, queue string) (*QueueStats, error)
	PurgeQueue(ctx context.Context, queue string) error
	GetQueueSize(ctx context.Context, queue string) (int64, error)
}

// QueueManager manages multiple queues
type QueueManager struct {
	queues       map[string]Queue
	defaultQueue string
}

// NewQueueManager creates a new queue manager
func NewQueueManager(defaultQueue string) *QueueManager {
	return &QueueManager{
		queues:       make(map[string]Queue),
		defaultQueue: defaultQueue,
	}
}

// Register registers a queue
func (m *QueueManager) Register(name string, queue Queue) {
	m.queues[name] = queue
}

// Get returns a queue by name
func (m *QueueManager) Get(name string) Queue {
	if name == "" {
		name = m.defaultQueue
	}

	if queue, exists := m.queues[name]; exists {
		return queue
	}

	return nil
}

// Default returns the default queue
func (m *QueueManager) Default() Queue {
	return m.Get(m.defaultQueue)
}

// Worker processes jobs from a queue
type Worker struct {
	queue      Queue
	queueName  string
	timeout    time.Duration
	sleep      time.Duration
	maxJobs    int
	processed  int64
	failed     int64
	stopChan   chan struct{}
	doneChan   chan struct{}
	jobHandler JobHandler
}

// JobHandler handles job processing
type JobHandler interface {
	Handle(ctx context.Context, job Job) error
	Failed(ctx context.Context, job Job, err error) error
}

// DefaultJobHandler provides default job handling
type DefaultJobHandler struct{}

// Handle processes a job
func (h *DefaultJobHandler) Handle(ctx context.Context, job Job) error {
	return job.Handle(ctx)
}

// Failed handles job failure
func (h *DefaultJobHandler) Failed(ctx context.Context, job Job, err error) error {
	return job.Failed(ctx, err)
}

// NewWorker creates a new worker
func NewWorker(queue Queue, queueName string) *Worker {
	return &Worker{
		queue:      queue,
		queueName:  queueName,
		timeout:    30 * time.Second,
		sleep:      time.Second,
		maxJobs:    0, // 0 means unlimited
		stopChan:   make(chan struct{}),
		doneChan:   make(chan struct{}),
		jobHandler: &DefaultJobHandler{},
	}
}

// SetTimeout sets the job timeout
func (w *Worker) SetTimeout(timeout time.Duration) *Worker {
	w.timeout = timeout
	return w
}

// SetSleep sets the sleep duration between jobs
func (w *Worker) SetSleep(sleep time.Duration) *Worker {
	w.sleep = sleep
	return w
}

// SetMaxJobs sets the maximum number of jobs to process
func (w *Worker) SetMaxJobs(maxJobs int) *Worker {
	w.maxJobs = maxJobs
	return w
}

// SetJobHandler sets the job handler
func (w *Worker) SetJobHandler(handler JobHandler) *Worker {
	w.jobHandler = handler
	return w
}

// Start starts the worker
func (w *Worker) Start(ctx context.Context) error {
	defer close(w.doneChan)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.stopChan:
			return nil
		default:
			if w.maxJobs > 0 && w.processed >= int64(w.maxJobs) {
				return nil
			}

			if err := w.processJob(ctx); err != nil {
				// Log error but continue processing
				time.Sleep(w.sleep)
				continue
			}
		}
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	close(w.stopChan)
	<-w.doneChan
}

// processJob processes a single job
func (w *Worker) processJob(ctx context.Context) error {
	// Create timeout context for job processing
	jobCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

	// Pop job from queue
	job, err := w.queue.Pop(jobCtx, w.queueName)
	if err != nil {
		// No job available, sleep and continue
		time.Sleep(w.sleep)
		return nil
	}

	// Process the job
	if err := w.jobHandler.Handle(jobCtx, job); err != nil {
		w.failed++

		// Handle job failure
		if err := w.jobHandler.Failed(jobCtx, job, err); err != nil {
			return fmt.Errorf("failed to handle job failure: %w", err)
		}

		// Mark job as failed in queue
		if err := w.queue.Failed(jobCtx, job, err); err != nil {
			return fmt.Errorf("failed to mark job as failed: %w", err)
		}

		return err
	}

	w.processed++
	return nil
}

// GetStats returns worker statistics
func (w *Worker) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"queue":     w.queueName,
		"processed": w.processed,
		"failed":    w.failed,
		"timeout":   w.timeout,
		"sleep":     w.sleep,
		"max_jobs":  w.maxJobs,
	}
}

// SyncQueue implements a synchronous queue (immediate execution)
type SyncQueue struct{}

// NewSyncQueue creates a new synchronous queue
func NewSyncQueue() Queue {
	return &SyncQueue{}
}

// Push executes the job immediately
func (q *SyncQueue) Push(ctx context.Context, job Job) error {
	return job.Handle(ctx)
}

// PushOn executes the job immediately (ignores queue name)
func (q *SyncQueue) PushOn(ctx context.Context, queue string, job Job) error {
	return q.Push(ctx, job)
}

// PushAfter waits for the delay then executes the job
func (q *SyncQueue) PushAfter(ctx context.Context, delay time.Duration, job Job) error {
	time.Sleep(delay)
	return q.Push(ctx, job)
}

// Pop is not supported for sync queue
func (q *SyncQueue) Pop(ctx context.Context, queue string) (Job, error) {
	return nil, fmt.Errorf("pop not supported for sync queue")
}

// Later waits for the delay then executes the job
func (q *SyncQueue) Later(ctx context.Context, delay time.Duration, job Job) error {
	return q.PushAfter(ctx, delay, job)
}

// Bulk executes all jobs immediately
func (q *SyncQueue) Bulk(ctx context.Context, jobs []Job, queue string) error {
	for _, job := range jobs {
		if err := q.Push(ctx, job); err != nil {
			return err
		}
	}
	return nil
}

// Size always returns 0 for sync queue
func (q *SyncQueue) Size(ctx context.Context, queue string) (int64, error) {
	return 0, nil
}

// Clear is a no-op for sync queue
func (q *SyncQueue) Clear(ctx context.Context, queue string) error {
	return nil
}

// Failed calls the job's failed method
func (q *SyncQueue) Failed(ctx context.Context, job Job, err error) error {
	return job.Failed(ctx, err)
}

// Retry is not supported for sync queue
func (q *SyncQueue) Retry(ctx context.Context, jobID string) error {
	return fmt.Errorf("retry not supported for sync queue")
}

// Delete is not supported for sync queue
func (q *SyncQueue) Delete(ctx context.Context, jobID string) error {
	return fmt.Errorf("delete not supported for sync queue")
}

// GetFailedJobs returns empty slice for sync queue
func (q *SyncQueue) GetFailedJobs(ctx context.Context, limit, offset int) ([]JobData, error) {
	return []JobData{}, nil
}

// PurgeFailedJobs returns 0 for sync queue
func (q *SyncQueue) PurgeFailedJobs(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

// Priority and metadata operations
func (q *SyncQueue) PushWithPriority(ctx context.Context, job Job, priority JobPriority) error {
	return q.Push(ctx, job)
}

func (q *SyncQueue) PushWithDelay(ctx context.Context, job Job, delay time.Duration) error {
	return q.PushAfter(ctx, delay, job)
}

func (q *SyncQueue) PushWithTags(ctx context.Context, job Job, tags []string) error {
	return q.Push(ctx, job)
}

func (q *SyncQueue) PopWithPriority(ctx context.Context, queue string) (Job, error) {
	return q.Pop(ctx, queue)
}

// Advanced query operations
func (q *SyncQueue) GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]Job, error) {
	return []Job{}, nil
}

func (q *SyncQueue) GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]Job, error) {
	return []Job{}, nil
}

func (q *SyncQueue) GetDelayedJobs(ctx context.Context, queue string) ([]Job, error) {
	return []Job{}, nil
}

// Management operations
func (q *SyncQueue) CancelJob(ctx context.Context, jobID string) error {
	return nil
}

func (q *SyncQueue) RetryJob(ctx context.Context, jobID string) error {
	return nil
}

func (q *SyncQueue) GetJobStats(ctx context.Context, queue string) (*QueueStats, error) {
	return &QueueStats{
		QueueName: queue,
	}, nil
}

func (q *SyncQueue) PurgeQueue(ctx context.Context, queue string) error {
	return nil
}

func (q *SyncQueue) GetQueueSize(ctx context.Context, queue string) (int64, error) {
	return 0, nil
}

// Config represents queue configuration
type Config struct {
	Driver     string      `mapstructure:"driver"`
	Connection string      `mapstructure:"connection"`
	Queue      string      `mapstructure:"queue"`
	Retry      RetryConfig `mapstructure:"retry"`
	Redis      RedisConfig `mapstructure:"redis"`
	Database   DBConfig    `mapstructure:"database"`
}

// RetryConfig represents retry configuration
type RetryConfig struct {
	Times int           `mapstructure:"times"`
	Delay time.Duration `mapstructure:"delay"`
}

// RedisConfig represents Redis queue configuration
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// DBConfig represents database queue configuration
type DBConfig struct {
	Connection string `mapstructure:"connection"`
	Table      string `mapstructure:"table"`
}

// JobRegistry manages job types for deserialization
type JobRegistry struct {
	jobs map[string]func() Job
}

// NewJobRegistry creates a new job registry
func NewJobRegistry() *JobRegistry {
	return &JobRegistry{
		jobs: make(map[string]func() Job),
	}
}

// Register registers a job type
func (r *JobRegistry) Register(name string, factory func() Job) {
	r.jobs[name] = factory
}

// Create creates a job instance by name
func (r *JobRegistry) Create(name string) (Job, error) {
	if factory, exists := r.jobs[name]; exists {
		return factory(), nil
	}
	return nil, fmt.Errorf("unknown job type: %s", name)
}

// Serialize serializes a job to JSON
func (r *JobRegistry) Serialize(job Job) ([]byte, error) {
	data := JobData{
		Name:        job.GetName(),
		Queue:       job.GetQueue(),
		MaxRetries:  job.GetMaxRetries(),
		RetryDelay:  job.GetRetryDelay(),
		Delay:       job.GetDelay(),
		CreatedAt:   time.Now(),
		AvailableAt: time.Now().Add(job.GetDelay()),
	}

	// Serialize payload
	if payload := job.GetPayload(); payload != nil {
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize job payload: %w", err)
		}

		var payloadMap map[string]interface{}
		if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
			return nil, fmt.Errorf("failed to convert payload to map: %w", err)
		}

		data.Payload = payloadMap
	}

	return json.Marshal(data)
}

// Deserialize deserializes a job from JSON
func (r *JobRegistry) Deserialize(data []byte) (Job, error) {
	var jobData JobData
	if err := json.Unmarshal(data, &jobData); err != nil {
		return nil, fmt.Errorf("failed to deserialize job data: %w", err)
	}

	job, err := r.Create(jobData.Name)
	if err != nil {
		return nil, err
	}

	// Set job properties
	if baseJob, ok := job.(*BaseJob); ok {
		baseJob.Name = jobData.Name
		baseJob.Queue = jobData.Queue
		baseJob.Payload = jobData.Payload
		baseJob.MaxRetries = jobData.MaxRetries
		baseJob.RetryDelay = jobData.RetryDelay
		baseJob.Delay = jobData.Delay
		baseJob.Attempts = jobData.Attempts
		baseJob.ProcessedAt = jobData.ProcessedAt
		baseJob.FailedAt = jobData.FailedAt
	}

	return job, nil
}
