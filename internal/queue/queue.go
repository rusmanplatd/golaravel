package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Job represents a job that can be queued
type Job interface {
	Handle(ctx context.Context) error
	Failed(ctx context.Context, err error) error
	GetName() string
	GetPayload() interface{}
	GetQueue() string
	GetDelay() time.Duration
	GetMaxRetries() int
	GetRetryDelay() time.Duration
	ShouldRetry(attempt int, err error) bool
}

// BaseJob provides a base implementation for jobs
type BaseJob struct {
	Name        string        `json:"name"`
	Payload     interface{}   `json:"payload"`
	Queue       string        `json:"queue"`
	Delay       time.Duration `json:"delay"`
	MaxRetries  int           `json:"max_retries"`
	RetryDelay  time.Duration `json:"retry_delay"`
	Attempts    int           `json:"attempts"`
	FailedAt    *time.Time    `json:"failed_at,omitempty"`
	ProcessedAt *time.Time    `json:"processed_at,omitempty"`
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

// ShouldRetry determines if the job should be retried
func (j *BaseJob) ShouldRetry(attempt int, err error) bool {
	return attempt < j.GetMaxRetries()
}

// Handle is a default implementation that should be overridden
func (j *BaseJob) Handle(ctx context.Context) error {
	return fmt.Errorf("job %s does not implement Handle method", j.Name)
}

// Failed is called when a job fails permanently
func (j *BaseJob) Failed(ctx context.Context, err error) error {
	now := time.Now()
	j.FailedAt = &now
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

// Scheduler schedules jobs to run at specific times
type Scheduler struct {
	queue    Queue
	jobs     map[string]*ScheduledJob
	stopChan chan struct{}
	doneChan chan struct{}
}

// ScheduledJob represents a scheduled job
type ScheduledJob struct {
	Job         Job
	Cron        string
	NextRun     time.Time
	LastRun     *time.Time
	IsRecurring bool
}

// NewScheduler creates a new scheduler
func NewScheduler(queue Queue) *Scheduler {
	return &Scheduler{
		queue:    queue,
		jobs:     make(map[string]*ScheduledJob),
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}
}

// Schedule schedules a job to run at a specific time
func (s *Scheduler) Schedule(name string, job Job, runAt time.Time) {
	s.jobs[name] = &ScheduledJob{
		Job:         job,
		NextRun:     runAt,
		IsRecurring: false,
	}
}

// ScheduleRecurring schedules a job to run repeatedly
func (s *Scheduler) ScheduleRecurring(name string, job Job, cron string) error {
	// Simple cron parsing - in a real implementation, use a cron library
	nextRun := time.Now().Add(time.Hour) // Placeholder

	s.jobs[name] = &ScheduledJob{
		Job:         job,
		Cron:        cron,
		NextRun:     nextRun,
		IsRecurring: true,
	}

	return nil
}

// Start starts the scheduler
func (s *Scheduler) Start(ctx context.Context) error {
	defer close(s.doneChan)

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.stopChan:
			return nil
		case <-ticker.C:
			s.runDueJobs(ctx)
		}
	}
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	close(s.stopChan)
	<-s.doneChan
}

// runDueJobs runs jobs that are due
func (s *Scheduler) runDueJobs(ctx context.Context) {
	now := time.Now()

	for name, scheduledJob := range s.jobs {
		if now.After(scheduledJob.NextRun) {
			// Run the job
			if err := s.queue.Push(ctx, scheduledJob.Job); err != nil {
				// Log error
				continue
			}

			// Update last run
			scheduledJob.LastRun = &now

			// Schedule next run if recurring
			if scheduledJob.IsRecurring {
				// Simple recurring logic - in a real implementation, use proper cron parsing
				scheduledJob.NextRun = now.Add(time.Hour)
			} else {
				// Remove one-time job
				delete(s.jobs, name)
			}
		}
	}
}

// Remove removes a scheduled job
func (s *Scheduler) Remove(name string) {
	delete(s.jobs, name)
}

// GetJobs returns all scheduled jobs
func (s *Scheduler) GetJobs() map[string]*ScheduledJob {
	jobs := make(map[string]*ScheduledJob)
	for name, job := range s.jobs {
		jobs[name] = job
	}
	return jobs
}
