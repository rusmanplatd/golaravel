package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// JobProgress represents job progress information
type JobProgress struct {
	JobID        string                 `json:"job_id"`
	JobName      string                 `json:"job_name"`
	Queue        string                 `json:"queue"`
	Percentage   float64                `json:"percentage"`
	Current      int64                  `json:"current"`
	Total        int64                  `json:"total"`
	Message      string                 `json:"message"`
	Stage        string                 `json:"stage"`
	StartedAt    time.Time              `json:"started_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	EstimatedETA *time.Time             `json:"estimated_eta,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	Steps        []ProgressStep         `json:"steps"`
	CurrentStep  int                    `json:"current_step"`
	Error        string                 `json:"error,omitempty"`
}

// ProgressStep represents a step in job progress
type ProgressStep struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Status      ProgressStepStatus     `json:"status"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration"`
	Progress    float64                `json:"progress"`
	Metadata    map[string]interface{} `json:"metadata"`
	Error       string                 `json:"error,omitempty"`
}

// ProgressStepStatus represents the status of a progress step
type ProgressStepStatus string

const (
	ProgressStepPending   ProgressStepStatus = "pending"
	ProgressStepRunning   ProgressStepStatus = "running"
	ProgressStepCompleted ProgressStepStatus = "completed"
	ProgressStepFailed    ProgressStepStatus = "failed"
	ProgressStepSkipped   ProgressStepStatus = "skipped"
)

// ProgressTracker interface for tracking job progress
type ProgressTracker interface {
	StartProgress(ctx context.Context, jobID, jobName, queue string) error
	UpdateProgress(ctx context.Context, jobID string, progress JobProgress) error
	SetPercentage(ctx context.Context, jobID string, percentage float64) error
	SetCurrent(ctx context.Context, jobID string, current, total int64) error
	SetMessage(ctx context.Context, jobID string, message string) error
	SetStage(ctx context.Context, jobID string, stage string) error
	SetETA(ctx context.Context, jobID string, eta time.Time) error
	SetMetadata(ctx context.Context, jobID string, metadata map[string]interface{}) error
	AddStep(ctx context.Context, jobID string, step ProgressStep) error
	UpdateStep(ctx context.Context, jobID string, stepIndex int, step ProgressStep) error
	CompleteStep(ctx context.Context, jobID string, stepIndex int) error
	FailStep(ctx context.Context, jobID string, stepIndex int, err error) error
	GetProgress(ctx context.Context, jobID string) (*JobProgress, error)
	CompleteProgress(ctx context.Context, jobID string) error
	FailProgress(ctx context.Context, jobID string, err error) error
	DeleteProgress(ctx context.Context, jobID string) error
	ListProgress(ctx context.Context, queue string) ([]JobProgress, error)
}

// MemoryProgressTracker implements in-memory progress tracking
type MemoryProgressTracker struct {
	progress map[string]*JobProgress
	mutex    sync.RWMutex
}

// NewMemoryProgressTracker creates a new memory progress tracker
func NewMemoryProgressTracker() *MemoryProgressTracker {
	return &MemoryProgressTracker{
		progress: make(map[string]*JobProgress),
	}
}

// StartProgress starts tracking progress for a job
func (t *MemoryProgressTracker) StartProgress(ctx context.Context, jobID, jobName, queue string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	now := time.Now()
	t.progress[jobID] = &JobProgress{
		JobID:       jobID,
		JobName:     jobName,
		Queue:       queue,
		Percentage:  0.0,
		Current:     0,
		Total:       0,
		Message:     "Starting job",
		Stage:       "initialization",
		StartedAt:   now,
		UpdatedAt:   now,
		Metadata:    make(map[string]interface{}),
		Steps:       make([]ProgressStep, 0),
		CurrentStep: -1,
	}

	return nil
}

// UpdateProgress updates job progress
func (t *MemoryProgressTracker) UpdateProgress(ctx context.Context, jobID string, progress JobProgress) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if _, exists := t.progress[jobID]; !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.UpdatedAt = time.Now()
	t.progress[jobID] = &progress

	return nil
}

// SetPercentage sets job completion percentage
func (t *MemoryProgressTracker) SetPercentage(ctx context.Context, jobID string, percentage float64) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Percentage = percentage
	progress.UpdatedAt = time.Now()

	// Calculate ETA if we have enough data
	if percentage > 0 && progress.StartedAt.Before(time.Now()) {
		elapsed := time.Since(progress.StartedAt)
		totalTime := time.Duration(float64(elapsed) / (percentage / 100.0))
		eta := progress.StartedAt.Add(totalTime)
		progress.EstimatedETA = &eta
	}

	return nil
}

// SetCurrent sets current and total values
func (t *MemoryProgressTracker) SetCurrent(ctx context.Context, jobID string, current, total int64) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Current = current
	progress.Total = total
	progress.UpdatedAt = time.Now()

	// Calculate percentage
	if total > 0 {
		progress.Percentage = float64(current) / float64(total) * 100.0
	}

	return nil
}

// SetMessage sets progress message
func (t *MemoryProgressTracker) SetMessage(ctx context.Context, jobID string, message string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Message = message
	progress.UpdatedAt = time.Now()

	return nil
}

// SetStage sets progress stage
func (t *MemoryProgressTracker) SetStage(ctx context.Context, jobID string, stage string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Stage = stage
	progress.UpdatedAt = time.Now()

	return nil
}

// SetETA sets estimated time of arrival
func (t *MemoryProgressTracker) SetETA(ctx context.Context, jobID string, eta time.Time) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.EstimatedETA = &eta
	progress.UpdatedAt = time.Now()

	return nil
}

// SetMetadata sets progress metadata
func (t *MemoryProgressTracker) SetMetadata(ctx context.Context, jobID string, metadata map[string]interface{}) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Metadata = metadata
	progress.UpdatedAt = time.Now()

	return nil
}

// AddStep adds a progress step
func (t *MemoryProgressTracker) AddStep(ctx context.Context, jobID string, step ProgressStep) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	step.Status = ProgressStepPending
	if step.Metadata == nil {
		step.Metadata = make(map[string]interface{})
	}

	progress.Steps = append(progress.Steps, step)
	progress.UpdatedAt = time.Now()

	return nil
}

// UpdateStep updates a progress step
func (t *MemoryProgressTracker) UpdateStep(ctx context.Context, jobID string, stepIndex int, step ProgressStep) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	progress.Steps[stepIndex] = step
	progress.UpdatedAt = time.Now()

	return nil
}

// CompleteStep completes a progress step
func (t *MemoryProgressTracker) CompleteStep(ctx context.Context, jobID string, stepIndex int) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	now := time.Now()
	step := &progress.Steps[stepIndex]
	step.Status = ProgressStepCompleted
	step.CompletedAt = &now
	step.Progress = 100.0

	if step.StartedAt != nil {
		step.Duration = now.Sub(*step.StartedAt)
	}

	progress.CurrentStep = stepIndex
	progress.UpdatedAt = now

	return nil
}

// FailStep fails a progress step
func (t *MemoryProgressTracker) FailStep(ctx context.Context, jobID string, stepIndex int, err error) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	now := time.Now()
	step := &progress.Steps[stepIndex]
	step.Status = ProgressStepFailed
	step.CompletedAt = &now
	step.Error = err.Error()

	if step.StartedAt != nil {
		step.Duration = now.Sub(*step.StartedAt)
	}

	progress.CurrentStep = stepIndex
	progress.UpdatedAt = now
	progress.Error = err.Error()

	return nil
}

// GetProgress gets job progress
func (t *MemoryProgressTracker) GetProgress(ctx context.Context, jobID string) (*JobProgress, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return nil, fmt.Errorf("progress not found for job: %s", jobID)
	}

	// Return a copy to avoid race conditions
	progressCopy := *progress
	progressCopy.Steps = make([]ProgressStep, len(progress.Steps))
	copy(progressCopy.Steps, progress.Steps)

	return &progressCopy, nil
}

// CompleteProgress completes job progress
func (t *MemoryProgressTracker) CompleteProgress(ctx context.Context, jobID string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Percentage = 100.0
	progress.Message = "Job completed"
	progress.UpdatedAt = time.Now()

	return nil
}

// FailProgress fails job progress
func (t *MemoryProgressTracker) FailProgress(ctx context.Context, jobID string, err error) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	progress, exists := t.progress[jobID]
	if !exists {
		return fmt.Errorf("progress not found for job: %s", jobID)
	}

	progress.Message = "Job failed"
	progress.Error = err.Error()
	progress.UpdatedAt = time.Now()

	return nil
}

// DeleteProgress deletes job progress
func (t *MemoryProgressTracker) DeleteProgress(ctx context.Context, jobID string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	delete(t.progress, jobID)
	return nil
}

// ListProgress lists progress for jobs in a queue
func (t *MemoryProgressTracker) ListProgress(ctx context.Context, queue string) ([]JobProgress, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	var result []JobProgress
	for _, progress := range t.progress {
		if queue == "" || progress.Queue == queue {
			// Return a copy to avoid race conditions
			progressCopy := *progress
			progressCopy.Steps = make([]ProgressStep, len(progress.Steps))
			copy(progressCopy.Steps, progress.Steps)
			result = append(result, progressCopy)
		}
	}

	return result, nil
}

// RedisProgressTracker implements Redis-based progress tracking
type RedisProgressTracker struct {
	client *redis.Client
	prefix string
	ttl    time.Duration
}

// NewRedisProgressTracker creates a new Redis progress tracker
func NewRedisProgressTracker(client *redis.Client, prefix string, ttl time.Duration) *RedisProgressTracker {
	if prefix == "" {
		prefix = "job_progress"
	}
	if ttl == 0 {
		ttl = 24 * time.Hour
	}

	return &RedisProgressTracker{
		client: client,
		prefix: prefix,
		ttl:    ttl,
	}
}

// StartProgress starts tracking progress for a job
func (t *RedisProgressTracker) StartProgress(ctx context.Context, jobID, jobName, queue string) error {
	now := time.Now()
	progress := &JobProgress{
		JobID:       jobID,
		JobName:     jobName,
		Queue:       queue,
		Percentage:  0.0,
		Current:     0,
		Total:       0,
		Message:     "Starting job",
		Stage:       "initialization",
		StartedAt:   now,
		UpdatedAt:   now,
		Metadata:    make(map[string]interface{}),
		Steps:       make([]ProgressStep, 0),
		CurrentStep: -1,
	}

	data, err := json.Marshal(progress)
	if err != nil {
		return fmt.Errorf("failed to marshal progress: %w", err)
	}

	key := t.getKey(jobID)
	return t.client.Set(ctx, key, data, t.ttl).Err()
}

// UpdateProgress updates job progress
func (t *RedisProgressTracker) UpdateProgress(ctx context.Context, jobID string, progress JobProgress) error {
	progress.UpdatedAt = time.Now()

	data, err := json.Marshal(progress)
	if err != nil {
		return fmt.Errorf("failed to marshal progress: %w", err)
	}

	key := t.getKey(jobID)
	return t.client.Set(ctx, key, data, t.ttl).Err()
}

// SetPercentage sets job completion percentage
func (t *RedisProgressTracker) SetPercentage(ctx context.Context, jobID string, percentage float64) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Percentage = percentage
	progress.UpdatedAt = time.Now()

	// Calculate ETA if we have enough data
	if percentage > 0 && progress.StartedAt.Before(time.Now()) {
		elapsed := time.Since(progress.StartedAt)
		totalTime := time.Duration(float64(elapsed) / (percentage / 100.0))
		eta := progress.StartedAt.Add(totalTime)
		progress.EstimatedETA = &eta
	}

	return t.UpdateProgress(ctx, jobID, *progress)
}

// SetCurrent sets current and total values
func (t *RedisProgressTracker) SetCurrent(ctx context.Context, jobID string, current, total int64) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Current = current
	progress.Total = total
	progress.UpdatedAt = time.Now()

	// Calculate percentage
	if total > 0 {
		progress.Percentage = float64(current) / float64(total) * 100.0
	}

	return t.UpdateProgress(ctx, jobID, *progress)
}

// SetMessage sets progress message
func (t *RedisProgressTracker) SetMessage(ctx context.Context, jobID string, message string) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Message = message
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// SetStage sets progress stage
func (t *RedisProgressTracker) SetStage(ctx context.Context, jobID string, stage string) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Stage = stage
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// SetETA sets estimated time of arrival
func (t *RedisProgressTracker) SetETA(ctx context.Context, jobID string, eta time.Time) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.EstimatedETA = &eta
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// SetMetadata sets progress metadata
func (t *RedisProgressTracker) SetMetadata(ctx context.Context, jobID string, metadata map[string]interface{}) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Metadata = metadata
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// AddStep adds a progress step
func (t *RedisProgressTracker) AddStep(ctx context.Context, jobID string, step ProgressStep) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	step.Status = ProgressStepPending
	if step.Metadata == nil {
		step.Metadata = make(map[string]interface{})
	}

	progress.Steps = append(progress.Steps, step)
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// UpdateStep updates a progress step
func (t *RedisProgressTracker) UpdateStep(ctx context.Context, jobID string, stepIndex int, step ProgressStep) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	progress.Steps[stepIndex] = step
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// CompleteStep completes a progress step
func (t *RedisProgressTracker) CompleteStep(ctx context.Context, jobID string, stepIndex int) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	now := time.Now()
	step := &progress.Steps[stepIndex]
	step.Status = ProgressStepCompleted
	step.CompletedAt = &now
	step.Progress = 100.0

	if step.StartedAt != nil {
		step.Duration = now.Sub(*step.StartedAt)
	}

	progress.CurrentStep = stepIndex
	progress.UpdatedAt = now

	return t.UpdateProgress(ctx, jobID, *progress)
}

// FailStep fails a progress step
func (t *RedisProgressTracker) FailStep(ctx context.Context, jobID string, stepIndex int, err error) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	if stepIndex < 0 || stepIndex >= len(progress.Steps) {
		return fmt.Errorf("step index out of range: %d", stepIndex)
	}

	now := time.Now()
	step := &progress.Steps[stepIndex]
	step.Status = ProgressStepFailed
	step.CompletedAt = &now
	step.Error = err.Error()

	if step.StartedAt != nil {
		step.Duration = now.Sub(*step.StartedAt)
	}

	progress.CurrentStep = stepIndex
	progress.UpdatedAt = now
	progress.Error = err.Error()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// GetProgress gets job progress
func (t *RedisProgressTracker) GetProgress(ctx context.Context, jobID string) (*JobProgress, error) {
	key := t.getKey(jobID)
	data, err := t.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("progress not found for job: %s", jobID)
		}
		return nil, fmt.Errorf("failed to get progress: %w", err)
	}

	var progress JobProgress
	if err := json.Unmarshal([]byte(data), &progress); err != nil {
		return nil, fmt.Errorf("failed to unmarshal progress: %w", err)
	}

	return &progress, nil
}

// CompleteProgress completes job progress
func (t *RedisProgressTracker) CompleteProgress(ctx context.Context, jobID string) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Percentage = 100.0
	progress.Message = "Job completed"
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// FailProgress fails job progress
func (t *RedisProgressTracker) FailProgress(ctx context.Context, jobID string, err error) error {
	progress, err := t.GetProgress(ctx, jobID)
	if err != nil {
		return err
	}

	progress.Message = "Job failed"
	progress.Error = err.Error()
	progress.UpdatedAt = time.Now()

	return t.UpdateProgress(ctx, jobID, *progress)
}

// DeleteProgress deletes job progress
func (t *RedisProgressTracker) DeleteProgress(ctx context.Context, jobID string) error {
	key := t.getKey(jobID)
	return t.client.Del(ctx, key).Err()
}

// ListProgress lists progress for jobs in a queue
func (t *RedisProgressTracker) ListProgress(ctx context.Context, queue string) ([]JobProgress, error) {
	pattern := t.prefix + ":*"
	keys, err := t.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get progress keys: %w", err)
	}

	var result []JobProgress
	for _, key := range keys {
		data, err := t.client.Get(ctx, key).Result()
		if err != nil {
			continue // Skip failed keys
		}

		var progress JobProgress
		if err := json.Unmarshal([]byte(data), &progress); err != nil {
			continue // Skip invalid data
		}

		if queue == "" || progress.Queue == queue {
			result = append(result, progress)
		}
	}

	return result, nil
}

// getKey generates Redis key for job progress
func (t *RedisProgressTracker) getKey(jobID string) string {
	return fmt.Sprintf("%s:%s", t.prefix, jobID)
}

// ProgressReportingJob interface for jobs that support progress reporting
type ProgressReportingJob interface {
	Job
	SetProgressTracker(tracker ProgressTracker)
	ReportProgress(ctx context.Context, percentage float64, message string) error
}

// BaseProgressReportingJob implements basic progress reporting
type BaseProgressReportingJob struct {
	*BaseJob
	progressTracker ProgressTracker
}

// NewBaseProgressReportingJob creates a new base progress reporting job
func NewBaseProgressReportingJob(baseJob *BaseJob) *BaseProgressReportingJob {
	return &BaseProgressReportingJob{
		BaseJob: baseJob,
	}
}

// SetProgressTracker sets the progress tracker
func (j *BaseProgressReportingJob) SetProgressTracker(tracker ProgressTracker) {
	j.progressTracker = tracker
}

// ReportProgress reports job progress
func (j *BaseProgressReportingJob) ReportProgress(ctx context.Context, percentage float64, message string) error {
	if j.progressTracker == nil {
		return fmt.Errorf("progress tracker not set")
	}

	if err := j.progressTracker.SetPercentage(ctx, j.ID, percentage); err != nil {
		return err
	}

	return j.progressTracker.SetMessage(ctx, j.ID, message)
}

// ProgressAwareWorker extends Worker with progress tracking
type ProgressAwareWorker struct {
	*Worker
	progressTracker ProgressTracker
}

// NewProgressAwareWorker creates a new progress-aware worker
func NewProgressAwareWorker(queue Queue, queueName string, progressTracker ProgressTracker) *ProgressAwareWorker {
	return &ProgressAwareWorker{
		Worker:          NewWorker(queue, queueName),
		progressTracker: progressTracker,
	}
}

// processJob processes a single job with progress tracking
func (w *ProgressAwareWorker) processJob(ctx context.Context) error {
	// Pop job from queue
	job, err := w.queue.Pop(ctx, w.queueName)
	if err != nil {
		return err
	}

	if job == nil {
		time.Sleep(w.sleep)
		return nil // No job available
	}

	// Start progress tracking
	if err := w.progressTracker.StartProgress(ctx, job.GetID(), job.GetName(), job.GetQueue()); err != nil {
		// Log error but continue processing
		fmt.Printf("Failed to start progress tracking: %v\n", err)
	}

	// Set progress tracker if job supports it
	if progressJob, ok := job.(ProgressReportingJob); ok {
		progressJob.SetProgressTracker(w.progressTracker)
	}

	// Create timeout context for job processing
	jobCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

	// Process the job
	if err := w.jobHandler.Handle(jobCtx, job); err != nil {
		w.failed++

		// Report progress failure
		if progressErr := w.progressTracker.FailProgress(ctx, job.GetID(), err); progressErr != nil {
			fmt.Printf("Failed to report progress failure: %v\n", progressErr)
		}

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

	// Complete progress tracking
	if err := w.progressTracker.CompleteProgress(ctx, job.GetID()); err != nil {
		fmt.Printf("Failed to complete progress tracking: %v\n", err)
	}

	w.processed++
	return nil
}

// ProgressBuilder provides a fluent interface for building progress
type ProgressBuilder struct {
	progress *JobProgress
}

// NewProgressBuilder creates a new progress builder
func NewProgressBuilder(jobID, jobName, queue string) *ProgressBuilder {
	return &ProgressBuilder{
		progress: &JobProgress{
			JobID:       jobID,
			JobName:     jobName,
			Queue:       queue,
			Percentage:  0.0,
			Current:     0,
			Total:       0,
			Message:     "",
			Stage:       "",
			StartedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Metadata:    make(map[string]interface{}),
			Steps:       make([]ProgressStep, 0),
			CurrentStep: -1,
		},
	}
}

// WithPercentage sets the percentage
func (b *ProgressBuilder) WithPercentage(percentage float64) *ProgressBuilder {
	b.progress.Percentage = percentage
	return b
}

// WithCurrent sets current and total values
func (b *ProgressBuilder) WithCurrent(current, total int64) *ProgressBuilder {
	b.progress.Current = current
	b.progress.Total = total
	if total > 0 {
		b.progress.Percentage = float64(current) / float64(total) * 100.0
	}
	return b
}

// WithMessage sets the message
func (b *ProgressBuilder) WithMessage(message string) *ProgressBuilder {
	b.progress.Message = message
	return b
}

// WithStage sets the stage
func (b *ProgressBuilder) WithStage(stage string) *ProgressBuilder {
	b.progress.Stage = stage
	return b
}

// WithETA sets the estimated time of arrival
func (b *ProgressBuilder) WithETA(eta time.Time) *ProgressBuilder {
	b.progress.EstimatedETA = &eta
	return b
}

// WithMetadata sets metadata
func (b *ProgressBuilder) WithMetadata(metadata map[string]interface{}) *ProgressBuilder {
	b.progress.Metadata = metadata
	return b
}

// AddStep adds a progress step
func (b *ProgressBuilder) AddStep(name, description string) *ProgressBuilder {
	step := ProgressStep{
		Name:        name,
		Description: description,
		Status:      ProgressStepPending,
		Progress:    0.0,
		Metadata:    make(map[string]interface{}),
	}
	b.progress.Steps = append(b.progress.Steps, step)
	return b
}

// Build builds the progress
func (b *ProgressBuilder) Build() *JobProgress {
	b.progress.UpdatedAt = time.Now()
	return b.progress
}

// ProgressMonitor monitors job progress
type ProgressMonitor struct {
	tracker  ProgressTracker
	interval time.Duration
	stopChan chan struct{}
	mutex    sync.RWMutex
}

// NewProgressMonitor creates a new progress monitor
func NewProgressMonitor(tracker ProgressTracker, interval time.Duration) *ProgressMonitor {
	return &ProgressMonitor{
		tracker:  tracker,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// Start starts monitoring progress
func (m *ProgressMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.monitorProgress(ctx)
		}
	}
}

// Stop stops monitoring progress
func (m *ProgressMonitor) Stop() {
	close(m.stopChan)
}

// monitorProgress monitors and reports progress
func (m *ProgressMonitor) monitorProgress(ctx context.Context) {
	progressList, err := m.tracker.ListProgress(ctx, "")
	if err != nil {
		fmt.Printf("Failed to list progress: %v\n", err)
		return
	}

	for _, progress := range progressList {
		// Check for stale progress (no updates for too long)
		if time.Since(progress.UpdatedAt) > 5*time.Minute {
			fmt.Printf("Stale progress detected for job %s\n", progress.JobID)
		}

		// Check for ETA accuracy
		if progress.EstimatedETA != nil && progress.EstimatedETA.Before(time.Now()) && progress.Percentage < 100 {
			fmt.Printf("ETA passed for job %s, recalculating\n", progress.JobID)
		}
	}
}

// ProgressError represents a progress-related error
type ProgressError struct {
	JobID     string
	Operation string
	Err       error
}

// NewProgressError creates a new progress error
func NewProgressError(jobID, operation string, err error) *ProgressError {
	return &ProgressError{
		JobID:     jobID,
		Operation: operation,
		Err:       err,
	}
}

// Error implements the error interface
func (e *ProgressError) Error() string {
	return fmt.Sprintf("progress error for job %s during %s: %v", e.JobID, e.Operation, e.Err)
}

// Unwrap returns the underlying error
func (e *ProgressError) Unwrap() error {
	return e.Err
}
