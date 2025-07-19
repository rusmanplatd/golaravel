package queue

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// JobEvent represents a job-related event
type JobEvent interface {
	GetName() string
	GetJob() Job
	GetTimestamp() time.Time
	GetMetadata() map[string]interface{}
}

// BaseJobEvent provides a base implementation for job events
type BaseJobEvent struct {
	Name      string                 `json:"name"`
	Job       Job                    `json:"job"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// GetName returns the event name
func (e *BaseJobEvent) GetName() string {
	return e.Name
}

// GetJob returns the job associated with the event
func (e *BaseJobEvent) GetJob() Job {
	return e.Job
}

// GetTimestamp returns when the event occurred
func (e *BaseJobEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

// GetMetadata returns the event metadata
func (e *BaseJobEvent) GetMetadata() map[string]interface{} {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	return e.Metadata
}

// Specific Job Events

// JobStartedEvent is dispatched when a job starts processing
type JobStartedEvent struct {
	BaseJobEvent
	WorkerID  string `json:"worker_id"`
	QueueName string `json:"queue_name"`
}

// NewJobStartedEvent creates a new job started event
func NewJobStartedEvent(job Job, workerID, queueName string) *JobStartedEvent {
	return &JobStartedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.started",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:  workerID,
		QueueName: queueName,
	}
}

// JobCompletedEvent is dispatched when a job completes successfully
type JobCompletedEvent struct {
	BaseJobEvent
	WorkerID  string        `json:"worker_id"`
	QueueName string        `json:"queue_name"`
	Duration  time.Duration `json:"duration"`
	Result    interface{}   `json:"result,omitempty"`
}

// NewJobCompletedEvent creates a new job completed event
func NewJobCompletedEvent(job Job, workerID, queueName string, duration time.Duration, result interface{}) *JobCompletedEvent {
	return &JobCompletedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.completed",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:  workerID,
		QueueName: queueName,
		Duration:  duration,
		Result:    result,
	}
}

// JobFailedEvent is dispatched when a job fails
type JobFailedEvent struct {
	BaseJobEvent
	WorkerID  string        `json:"worker_id"`
	QueueName string        `json:"queue_name"`
	Duration  time.Duration `json:"duration"`
	Error     error         `json:"error"`
	Attempts  int           `json:"attempts"`
	WillRetry bool          `json:"will_retry"`
}

// NewJobFailedEvent creates a new job failed event
func NewJobFailedEvent(job Job, workerID, queueName string, duration time.Duration, err error, attempts int, willRetry bool) *JobFailedEvent {
	return &JobFailedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.failed",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:  workerID,
		QueueName: queueName,
		Duration:  duration,
		Error:     err,
		Attempts:  attempts,
		WillRetry: willRetry,
	}
}

// JobRetryingEvent is dispatched when a job is being retried
type JobRetryingEvent struct {
	BaseJobEvent
	WorkerID  string        `json:"worker_id"`
	QueueName string        `json:"queue_name"`
	Attempts  int           `json:"attempts"`
	Delay     time.Duration `json:"delay"`
	LastError error         `json:"last_error"`
}

// NewJobRetryingEvent creates a new job retrying event
func NewJobRetryingEvent(job Job, workerID, queueName string, attempts int, delay time.Duration, lastError error) *JobRetryingEvent {
	return &JobRetryingEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.retrying",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:  workerID,
		QueueName: queueName,
		Attempts:  attempts,
		Delay:     delay,
		LastError: lastError,
	}
}

// JobTimeoutEvent is dispatched when a job times out
type JobTimeoutEvent struct {
	BaseJobEvent
	WorkerID  string        `json:"worker_id"`
	QueueName string        `json:"queue_name"`
	Duration  time.Duration `json:"duration"`
	Timeout   time.Duration `json:"timeout"`
}

// NewJobTimeoutEvent creates a new job timeout event
func NewJobTimeoutEvent(job Job, workerID, queueName string, duration, timeout time.Duration) *JobTimeoutEvent {
	return &JobTimeoutEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.timeout",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:  workerID,
		QueueName: queueName,
		Duration:  duration,
		Timeout:   timeout,
	}
}

// JobProgressEvent is dispatched when a job reports progress
type JobProgressEvent struct {
	BaseJobEvent
	WorkerID   string      `json:"worker_id"`
	QueueName  string      `json:"queue_name"`
	Progress   int         `json:"progress"`  // 0-100
	Total      int         `json:"total"`     // Total items to process
	Processed  int         `json:"processed"` // Items processed so far
	Message    string      `json:"message"`   // Progress message
	CustomData interface{} `json:"custom_data,omitempty"`
}

// NewJobProgressEvent creates a new job progress event
func NewJobProgressEvent(job Job, workerID, queueName string, progress, total, processed int, message string, customData interface{}) *JobProgressEvent {
	return &JobProgressEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "job.progress",
			Job:       job,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		WorkerID:   workerID,
		QueueName:  queueName,
		Progress:   progress,
		Total:      total,
		Processed:  processed,
		Message:    message,
		CustomData: customData,
	}
}

// Batch Events

// BatchStartedEvent is dispatched when a batch starts processing
type BatchStartedEvent struct {
	BaseJobEvent
	BatchID   string `json:"batch_id"`
	TotalJobs int    `json:"total_jobs"`
}

// NewBatchStartedEvent creates a new batch started event
func NewBatchStartedEvent(batch *JobBatch) *BatchStartedEvent {
	return &BatchStartedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "batch.started",
			Job:       nil, // Batch events don't have a single job
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		BatchID:   batch.ID,
		TotalJobs: batch.TotalJobs,
	}
}

// BatchCompletedEvent is dispatched when a batch completes
type BatchCompletedEvent struct {
	BaseJobEvent
	BatchID       string        `json:"batch_id"`
	TotalJobs     int           `json:"total_jobs"`
	ProcessedJobs int           `json:"processed_jobs"`
	FailedJobs    int           `json:"failed_jobs"`
	Duration      time.Duration `json:"duration"`
}

// NewBatchCompletedEvent creates a new batch completed event
func NewBatchCompletedEvent(batch *JobBatch, duration time.Duration) *BatchCompletedEvent {
	return &BatchCompletedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "batch.completed",
			Job:       nil,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		BatchID:       batch.ID,
		TotalJobs:     batch.TotalJobs,
		ProcessedJobs: batch.ProcessedJobs,
		FailedJobs:    batch.FailedJobs,
		Duration:      duration,
	}
}

// BatchFailedEvent is dispatched when a batch fails
type BatchFailedEvent struct {
	BaseJobEvent
	BatchID       string        `json:"batch_id"`
	TotalJobs     int           `json:"total_jobs"`
	ProcessedJobs int           `json:"processed_jobs"`
	FailedJobs    int           `json:"failed_jobs"`
	Duration      time.Duration `json:"duration"`
	Error         error         `json:"error"`
}

// NewBatchFailedEvent creates a new batch failed event
func NewBatchFailedEvent(batch *JobBatch, duration time.Duration, err error) *BatchFailedEvent {
	return &BatchFailedEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "batch.failed",
			Job:       nil,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		BatchID:       batch.ID,
		TotalJobs:     batch.TotalJobs,
		ProcessedJobs: batch.ProcessedJobs,
		FailedJobs:    batch.FailedJobs,
		Duration:      duration,
		Error:         err,
	}
}

// BatchProgressEvent is dispatched when a batch reports progress
type BatchProgressEvent struct {
	BaseJobEvent
	BatchID       string  `json:"batch_id"`
	TotalJobs     int     `json:"total_jobs"`
	ProcessedJobs int     `json:"processed_jobs"`
	FailedJobs    int     `json:"failed_jobs"`
	Progress      float64 `json:"progress"` // 0.0 - 1.0
}

// NewBatchProgressEvent creates a new batch progress event
func NewBatchProgressEvent(batch *JobBatch) *BatchProgressEvent {
	progress := 0.0
	if batch.TotalJobs > 0 {
		progress = float64(batch.ProcessedJobs+batch.FailedJobs) / float64(batch.TotalJobs)
	}

	return &BatchProgressEvent{
		BaseJobEvent: BaseJobEvent{
			Name:      "batch.progress",
			Job:       nil,
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		},
		BatchID:       batch.ID,
		TotalJobs:     batch.TotalJobs,
		ProcessedJobs: batch.ProcessedJobs,
		FailedJobs:    batch.FailedJobs,
		Progress:      progress,
	}
}

// Event Listener Interface

// JobEventListener handles job events
type JobEventListener interface {
	Handle(ctx context.Context, event JobEvent) error
}

// JobEventListenerFunc is a function type that implements JobEventListener
type JobEventListenerFunc func(ctx context.Context, event JobEvent) error

// Handle implements JobEventListener interface
func (f JobEventListenerFunc) Handle(ctx context.Context, event JobEvent) error {
	return f(ctx, event)
}

// EventDispatchError represents an error that occurred during event dispatching
type EventDispatchError struct {
	EventName string  `json:"event_name"`
	Errors    []error `json:"errors"`
	Message   string  `json:"message"`
}

// Error implements the error interface
func (e *EventDispatchError) Error() string {
	return e.Message
}

// Unwrap returns the underlying errors
func (e *EventDispatchError) Unwrap() []error {
	return e.Errors
}

// Job Event Dispatcher

// JobEventDispatcher manages job event dispatching
type JobEventDispatcher struct {
	listeners map[string][]JobEventListener
}

// NewJobEventDispatcher creates a new job event dispatcher
func NewJobEventDispatcher() *JobEventDispatcher {
	return &JobEventDispatcher{
		listeners: make(map[string][]JobEventListener),
	}
}

// Listen registers a listener for an event
func (d *JobEventDispatcher) Listen(eventName string, listener JobEventListener) {
	if d.listeners[eventName] == nil {
		d.listeners[eventName] = make([]JobEventListener, 0)
	}
	d.listeners[eventName] = append(d.listeners[eventName], listener)
}

// ListenFunc registers a listener function for an event
func (d *JobEventDispatcher) ListenFunc(eventName string, fn JobEventListenerFunc) {
	d.Listen(eventName, fn)
}

// Dispatch dispatches an event to all registered listeners
func (d *JobEventDispatcher) Dispatch(ctx context.Context, event JobEvent) error {
	listeners := d.listeners[event.GetName()]
	if len(listeners) == 0 {
		return nil
	}

	var errs []error

	// Dispatch the event to all listeners, collecting errors
	for _, listener := range listeners {
		if err := listener.Handle(ctx, event); err != nil {
			// Collect the error but continue with other listeners
			// This is the Laravel-style approach - continue processing but track failures
			errs = append(errs, fmt.Errorf("listener error for event %s: %w", event.GetName(), err))
		}
	}

	// If we collected any errors, combine them into a single error
	if len(errs) > 0 {
		// Create a combined error message
		var errMsgs []string
		for _, err := range errs {
			errMsgs = append(errMsgs, err.Error())
		}

		// Create a structured error with all the individual errors
		return &EventDispatchError{
			EventName: event.GetName(),
			Errors:    errs,
			Message: fmt.Sprintf("failed to dispatch event %s to %d listeners: %s",
				event.GetName(), len(errs), strings.Join(errMsgs, "; ")),
		}
	}

	return nil
}

// Built-in Event Listeners

// LoggingEventListener logs job events
type LoggingEventListener struct {
	Logger Logger
}

// Handle implements JobEventListener
func (l *LoggingEventListener) Handle(ctx context.Context, event JobEvent) error {
	if l.Logger == nil {
		return nil
	}

	switch e := event.(type) {
	case *JobStartedEvent:
		l.Logger.Info("Job started",
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
		)
	case *JobCompletedEvent:
		l.Logger.Info("Job completed",
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
			"duration", e.Duration,
		)
	case *JobFailedEvent:
		l.Logger.Error("Job failed", e.Error,
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
			"duration", e.Duration,
			"attempts", e.Attempts,
			"will_retry", e.WillRetry,
		)
	case *JobRetryingEvent:
		l.Logger.Info("Job retrying",
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
			"attempts", e.Attempts,
			"delay", e.Delay,
		)
	case *JobTimeoutEvent:
		l.Logger.Error("Job timeout", nil,
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
			"duration", e.Duration,
			"timeout", e.Timeout,
		)
	case *JobProgressEvent:
		l.Logger.Info("Job progress",
			"event", e.GetName(),
			"job_name", e.Job.GetName(),
			"worker_id", e.WorkerID,
			"queue_name", e.QueueName,
			"progress", e.Progress,
			"processed", e.Processed,
			"total", e.Total,
			"message", e.Message,
		)
	default:
		l.Logger.Info("Job event",
			"event", event.GetName(),
			"timestamp", event.GetTimestamp(),
		)
	}

	return nil
}

// MetricsEventListener collects metrics from job events
type MetricsEventListener struct {
	Collector MetricsCollector
}

// Handle implements JobEventListener
func (l *MetricsEventListener) Handle(ctx context.Context, event JobEvent) error {
	if l.Collector == nil {
		return nil
	}

	switch e := event.(type) {
	case *JobStartedEvent:
		l.Collector.IncrementJobsQueued(e.QueueName, e.Job.GetName())

	case *JobCompletedEvent:
		l.Collector.IncrementJobsProcessed(e.QueueName, e.Job.GetName())
		l.Collector.RecordJobDuration(e.QueueName, e.Job.GetName(), e.Duration)

	case *JobFailedEvent:
		l.Collector.IncrementJobsFailed(e.QueueName, e.Job.GetName())
		l.Collector.RecordJobDuration(e.QueueName, e.Job.GetName(), e.Duration)

	case *JobRetryingEvent:
		l.Collector.IncrementJobsRetried(e.QueueName, e.Job.GetName())

	case *JobTimeoutEvent:
		// Record as custom metric since there's no specific timeout metric
		labels := map[string]string{
			"queue_name": e.QueueName,
			"job_type":   e.Job.GetName(),
		}
		l.Collector.RecordCustomMetric("job_timeout_total", 1, labels)
		l.Collector.RecordCustomMetric("job_timeout_duration_seconds", e.Duration.Seconds(), labels)

	case *BatchStartedEvent:
		// Record as custom metrics for batch events
		labels := map[string]string{
			"batch_id": e.BatchID,
		}
		l.Collector.RecordCustomMetric("batch_started_total", 1, labels)
		l.Collector.RecordCustomMetric("batch_total_jobs", float64(e.TotalJobs), labels)

	case *BatchCompletedEvent:
		labels := map[string]string{
			"batch_id": e.BatchID,
		}
		l.Collector.RecordCustomMetric("batch_completed_total", 1, labels)
		l.Collector.RecordCustomMetric("batch_duration_seconds", e.Duration.Seconds(), labels)
		l.Collector.RecordCustomMetric("batch_processed_jobs", float64(e.ProcessedJobs), labels)
		l.Collector.RecordCustomMetric("batch_failed_jobs", float64(e.FailedJobs), labels)

	case *BatchFailedEvent:
		labels := map[string]string{
			"batch_id": e.BatchID,
		}
		l.Collector.RecordCustomMetric("batch_failed_total", 1, labels)
		l.Collector.RecordCustomMetric("batch_duration_seconds", e.Duration.Seconds(), labels)
	}

	return nil
}

// EventAwareWorker extends Worker with event dispatching
type EventAwareWorker struct {
	*Worker
	dispatcher *JobEventDispatcher
	workerID   string
}

// NewEventAwareWorker creates a new worker with event dispatching
func NewEventAwareWorker(queue Queue, queueName string, dispatcher *JobEventDispatcher) *EventAwareWorker {
	return &EventAwareWorker{
		Worker:     NewWorker(queue, queueName),
		dispatcher: dispatcher,
		workerID:   generateWorkerID(),
	}
}

// SetEventDispatcher sets the event dispatcher
func (w *EventAwareWorker) SetEventDispatcher(dispatcher *JobEventDispatcher) {
	w.dispatcher = dispatcher
}

// processJob processes a single job with event dispatching
func (w *EventAwareWorker) processJob(ctx context.Context) error {
	// Pop job from queue
	job, err := w.queue.Pop(ctx, w.queueName)
	if err != nil {
		return err
	}

	if job == nil {
		return nil // No job available
	}

	// Dispatch job started event
	if w.dispatcher != nil {
		startedEvent := NewJobStartedEvent(job, w.workerID, w.queueName)
		w.dispatcher.Dispatch(ctx, startedEvent)
	}

	start := time.Now()

	// Process the job
	err = w.jobHandler.Handle(ctx, job)
	duration := time.Since(start)

	if err != nil {
		w.failed++

		// Check if job will be retried
		attempts := getJobAttempts(job)
		willRetry := job.ShouldRetry(attempts+1, err)

		// Dispatch job failed event
		if w.dispatcher != nil {
			failedEvent := NewJobFailedEvent(job, w.workerID, w.queueName, duration, err, attempts, willRetry)
			w.dispatcher.Dispatch(ctx, failedEvent)
		}

		// Handle job failure
		if err := w.jobHandler.Failed(ctx, job, err); err != nil {
			return fmt.Errorf("failed to handle job failure: %w", err)
		}

		// Mark job as failed in queue
		if err := w.queue.Failed(ctx, job, err); err != nil {
			return fmt.Errorf("failed to mark job as failed: %w", err)
		}

		return err
	}

	w.processed++

	// Dispatch job completed event
	if w.dispatcher != nil {
		completedEvent := NewJobCompletedEvent(job, w.workerID, w.queueName, duration, nil)
		w.dispatcher.Dispatch(ctx, completedEvent)
	}

	return nil
}

// Helper function to generate worker ID
func generateWorkerID() string {
	return fmt.Sprintf("worker_%d", time.Now().UnixNano())
}

// ProgressReporter allows jobs to report progress
type ProgressReporter interface {
	ReportProgress(ctx context.Context, progress, total, processed int, message string, customData interface{}) error
}

// DefaultProgressReporter implements ProgressReporter
type DefaultProgressReporter struct {
	job        Job
	workerID   string
	queueName  string
	dispatcher *JobEventDispatcher
}

// NewDefaultProgressReporter creates a new progress reporter
func NewDefaultProgressReporter(job Job, workerID, queueName string, dispatcher *JobEventDispatcher) *DefaultProgressReporter {
	return &DefaultProgressReporter{
		job:        job,
		workerID:   workerID,
		queueName:  queueName,
		dispatcher: dispatcher,
	}
}

// ReportProgress reports job progress
func (r *DefaultProgressReporter) ReportProgress(ctx context.Context, progress, total, processed int, message string, customData interface{}) error {
	if r.dispatcher == nil {
		return nil
	}

	progressEvent := NewJobProgressEvent(r.job, r.workerID, r.queueName, progress, total, processed, message, customData)
	return r.dispatcher.Dispatch(ctx, progressEvent)
}

// ProgressAwareJob extends Job interface with progress reporting
type ProgressAwareJob interface {
	Job
	HandleWithProgress(ctx context.Context, reporter ProgressReporter) error
}
