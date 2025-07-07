package queue

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// JobScheduler manages scheduled and recurring jobs
type JobScheduler struct {
	cron         *cron.Cron
	queueManager *QueueManager
	storage      SchedulerStorage

	// Scheduled jobs
	scheduledJobs map[string]*ScheduledJob
	mutex         sync.RWMutex

	// Configuration
	config *SchedulerConfig

	// Context for cancellation
	ctx    context.Context
	cancel context.CancelFunc
}

// ScheduledJob represents a scheduled job
type ScheduledJob struct {
	ID             string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	Name           string                 `json:"name" gorm:"index"`
	Description    string                 `json:"description"`
	CronExpression string                 `json:"cron_expression" gorm:"index"`
	JobType        string                 `json:"job_type"`
	QueueName      string                 `json:"queue_name"`
	Payload        []byte                 `json:"payload" gorm:"type:bytea"`
	Timezone       string                 `json:"timezone"`
	Status         ScheduleStatus         `json:"status" gorm:"index"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	LastRunAt      *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt      *time.Time             `json:"next_run_at,omitempty" gorm:"index"`
	RunCount       int64                  `json:"run_count"`
	FailureCount   int64                  `json:"failure_count"`
	MaxRuns        *int64                 `json:"max_runs,omitempty"`
	StartDate      *time.Time             `json:"start_date,omitempty"`
	EndDate        *time.Time             `json:"end_date,omitempty"`
	Metadata       map[string]interface{} `json:"metadata" gorm:"type:jsonb"`

	// Runtime
	cronEntryID cron.EntryID  `json:"-" gorm:"-"`
	schedule    cron.Schedule `json:"-" gorm:"-"`
}

// ScheduleStatus represents the status of a scheduled job
type ScheduleStatus string

const (
	ScheduleStatusActive   ScheduleStatus = "active"
	ScheduleStatusInactive ScheduleStatus = "inactive"
	ScheduleStatusPaused   ScheduleStatus = "paused"
	ScheduleStatusExpired  ScheduleStatus = "expired"
	ScheduleStatusFailed   ScheduleStatus = "failed"
)

// SchedulerConfig represents scheduler configuration
type SchedulerConfig struct {
	DefaultTimezone   string        `json:"default_timezone"`
	MaxConcurrentJobs int           `json:"max_concurrent_jobs"`
	JobTimeout        time.Duration `json:"job_timeout"`
	RetryFailedJobs   bool          `json:"retry_failed_jobs"`
	MaxRetries        int           `json:"max_retries"`
	RetryDelay        time.Duration `json:"retry_delay"`
	CleanupInterval   time.Duration `json:"cleanup_interval"`
	KeepCompletedJobs time.Duration `json:"keep_completed_jobs"`
	EnableMetrics     bool          `json:"enable_metrics"`
	NotifyOnFailure   bool          `json:"notify_on_failure"`
	PersistSchedules  bool          `json:"persist_schedules"`
}

// NewJobScheduler creates a new job scheduler
func NewJobScheduler(queueManager *QueueManager, storage SchedulerStorage, config *SchedulerConfig) *JobScheduler {
	if config == nil {
		config = &SchedulerConfig{
			DefaultTimezone:   "UTC",
			MaxConcurrentJobs: 10,
			JobTimeout:        30 * time.Minute,
			RetryFailedJobs:   true,
			MaxRetries:        3,
			RetryDelay:        5 * time.Minute,
			CleanupInterval:   1 * time.Hour,
			KeepCompletedJobs: 24 * time.Hour,
			EnableMetrics:     true,
			NotifyOnFailure:   true,
			PersistSchedules:  true,
		}
	}

	// Parse timezone
	location, err := time.LoadLocation(config.DefaultTimezone)
	if err != nil {
		location = time.UTC
	}

	// Create cron scheduler with timezone support
	cronScheduler := cron.New(
		cron.WithLocation(location),
		cron.WithSeconds(), // Support seconds in cron expressions
		cron.WithChain(
			cron.Recover(cron.DefaultLogger),
			cron.DelayIfStillRunning(cron.DefaultLogger),
		),
	)

	ctx, cancel := context.WithCancel(context.Background())

	scheduler := &JobScheduler{
		cron:          cronScheduler,
		queueManager:  queueManager,
		storage:       storage,
		scheduledJobs: make(map[string]*ScheduledJob),
		config:        config,
		ctx:           ctx,
		cancel:        cancel,
	}

	return scheduler
}

// Start starts the job scheduler
func (s *JobScheduler) Start() error {
	// Load existing scheduled jobs from storage
	if s.config.PersistSchedules {
		if err := s.loadScheduledJobs(); err != nil {
			return fmt.Errorf("failed to load scheduled jobs: %w", err)
		}
	}

	// Start cron scheduler
	s.cron.Start()

	// Start cleanup routine
	go s.cleanupRoutine()

	return nil
}

// Stop stops the job scheduler
func (s *JobScheduler) Stop() {
	s.cancel()

	// Stop cron scheduler
	ctx := s.cron.Stop()
	<-ctx.Done()
}

// ScheduleJob schedules a new job
func (s *JobScheduler) ScheduleJob(scheduledJob *ScheduledJob) error {
	// Validate cron expression
	schedule, err := cron.ParseStandard(scheduledJob.CronExpression)
	if err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// Set defaults
	if scheduledJob.ID == "" {
		scheduledJob.ID = ulid.Make().String()
	}

	if scheduledJob.Status == "" {
		scheduledJob.Status = ScheduleStatusActive
	}

	if scheduledJob.Timezone == "" {
		scheduledJob.Timezone = s.config.DefaultTimezone
	}

	scheduledJob.CreatedAt = time.Now()
	scheduledJob.UpdatedAt = time.Now()
	scheduledJob.schedule = schedule

	// Calculate next run time
	now := time.Now()
	if scheduledJob.StartDate != nil && scheduledJob.StartDate.After(now) {
		now = *scheduledJob.StartDate
	}

	nextRun := schedule.Next(now)
	scheduledJob.NextRunAt = &nextRun

	// Check if job should be scheduled (not expired)
	if scheduledJob.EndDate != nil && nextRun.After(*scheduledJob.EndDate) {
		scheduledJob.Status = ScheduleStatusExpired
		return fmt.Errorf("job would expire before first run")
	}

	// Add to cron scheduler if active
	if scheduledJob.Status == ScheduleStatusActive {
		entryID := s.cron.Schedule(schedule, cron.FuncJob(func() {
			s.executeScheduledJob(scheduledJob.ID)
		}))
		scheduledJob.cronEntryID = entryID
	}

	// Store in memory
	s.mutex.Lock()
	s.scheduledJobs[scheduledJob.ID] = scheduledJob
	s.mutex.Unlock()

	// Persist to storage
	if s.config.PersistSchedules {
		if err := s.storage.SaveScheduledJob(s.ctx, scheduledJob); err != nil {
			return fmt.Errorf("failed to persist scheduled job: %w", err)
		}
	}

	return nil
}

// ScheduleJobWithCron schedules a job with a cron expression
func (s *JobScheduler) ScheduleJobWithCron(name, cronExpr, jobType, queueName string, payload []byte) (*ScheduledJob, error) {
	scheduledJob := &ScheduledJob{
		Name:           name,
		CronExpression: cronExpr,
		JobType:        jobType,
		QueueName:      queueName,
		Payload:        payload,
		Metadata:       make(map[string]interface{}),
	}

	if err := s.ScheduleJob(scheduledJob); err != nil {
		return nil, err
	}

	return scheduledJob, nil
}

// ScheduleJobAt schedules a job to run at a specific time
func (s *JobScheduler) ScheduleJobAt(name string, runAt time.Time, jobType, queueName string, payload []byte) (*ScheduledJob, error) {
	// Convert time to cron expression
	cronExpr := fmt.Sprintf("%d %d %d %d %d %d",
		runAt.Second(),
		runAt.Minute(),
		runAt.Hour(),
		runAt.Day(),
		int(runAt.Month()),
		runAt.Year(),
	)

	return s.ScheduleJobWithCron(name, cronExpr, jobType, queueName, payload)
}

// ScheduleRecurringJob schedules a recurring job
func (s *JobScheduler) ScheduleRecurringJob(name, cronExpr, jobType, queueName string, payload []byte, options *RecurringJobOptions) (*ScheduledJob, error) {
	scheduledJob := &ScheduledJob{
		Name:           name,
		CronExpression: cronExpr,
		JobType:        jobType,
		QueueName:      queueName,
		Payload:        payload,
		Metadata:       make(map[string]interface{}),
	}

	if options != nil {
		scheduledJob.MaxRuns = options.MaxRuns
		scheduledJob.StartDate = options.StartDate
		scheduledJob.EndDate = options.EndDate
		scheduledJob.Timezone = options.Timezone

		if options.Metadata != nil {
			scheduledJob.Metadata = options.Metadata
		}
	}

	if err := s.ScheduleJob(scheduledJob); err != nil {
		return nil, err
	}

	return scheduledJob, nil
}

// RecurringJobOptions represents options for recurring jobs
type RecurringJobOptions struct {
	MaxRuns   *int64                 `json:"max_runs,omitempty"`
	StartDate *time.Time             `json:"start_date,omitempty"`
	EndDate   *time.Time             `json:"end_date,omitempty"`
	Timezone  string                 `json:"timezone,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// UnscheduleJob removes a scheduled job
func (s *JobScheduler) UnscheduleJob(jobID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return fmt.Errorf("scheduled job not found: %s", jobID)
	}

	// Remove from cron scheduler
	if scheduledJob.cronEntryID != 0 {
		s.cron.Remove(scheduledJob.cronEntryID)
	}

	// Remove from memory
	delete(s.scheduledJobs, jobID)

	// Remove from storage
	if s.config.PersistSchedules {
		if err := s.storage.DeleteScheduledJob(s.ctx, jobID); err != nil {
			return fmt.Errorf("failed to delete scheduled job from storage: %w", err)
		}
	}

	return nil
}

// PauseJob pauses a scheduled job
func (s *JobScheduler) PauseJob(jobID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return fmt.Errorf("scheduled job not found: %s", jobID)
	}

	if scheduledJob.Status == ScheduleStatusPaused {
		return nil // Already paused
	}

	// Remove from cron scheduler
	if scheduledJob.cronEntryID != 0 {
		s.cron.Remove(scheduledJob.cronEntryID)
		scheduledJob.cronEntryID = 0
	}

	// Update status
	scheduledJob.Status = ScheduleStatusPaused
	scheduledJob.UpdatedAt = time.Now()

	// Update storage
	if s.config.PersistSchedules {
		if err := s.storage.SaveScheduledJob(s.ctx, scheduledJob); err != nil {
			return fmt.Errorf("failed to update scheduled job: %w", err)
		}
	}

	return nil
}

// ResumeJob resumes a paused scheduled job
func (s *JobScheduler) ResumeJob(jobID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return fmt.Errorf("scheduled job not found: %s", jobID)
	}

	if scheduledJob.Status != ScheduleStatusPaused {
		return fmt.Errorf("job is not paused")
	}

	// Add back to cron scheduler
	entryID := s.cron.Schedule(scheduledJob.schedule, cron.FuncJob(func() {
		s.executeScheduledJob(scheduledJob.ID)
	}))
	scheduledJob.cronEntryID = entryID

	// Update status
	scheduledJob.Status = ScheduleStatusActive
	scheduledJob.UpdatedAt = time.Now()

	// Calculate next run time
	nextRun := scheduledJob.schedule.Next(time.Now())
	scheduledJob.NextRunAt = &nextRun

	// Update storage
	if s.config.PersistSchedules {
		if err := s.storage.SaveScheduledJob(s.ctx, scheduledJob); err != nil {
			return fmt.Errorf("failed to update scheduled job: %w", err)
		}
	}

	return nil
}

// GetScheduledJob gets a scheduled job by ID
func (s *JobScheduler) GetScheduledJob(jobID string) (*ScheduledJob, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return nil, fmt.Errorf("scheduled job not found: %s", jobID)
	}

	// Return a copy
	jobCopy := *scheduledJob
	return &jobCopy, nil
}

// ListScheduledJobs lists all scheduled jobs
func (s *JobScheduler) ListScheduledJobs(filter *ScheduleFilter) ([]*ScheduledJob, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var jobs []*ScheduledJob
	for _, job := range s.scheduledJobs {
		if filter == nil || s.matchesFilter(job, filter) {
			jobCopy := *job
			jobs = append(jobs, &jobCopy)
		}
	}

	// Sort by next run time
	sort.Slice(jobs, func(i, j int) bool {
		if jobs[i].NextRunAt == nil {
			return false
		}
		if jobs[j].NextRunAt == nil {
			return true
		}
		return jobs[i].NextRunAt.Before(*jobs[j].NextRunAt)
	})

	// Apply limit
	if filter != nil && filter.Limit > 0 && len(jobs) > filter.Limit {
		jobs = jobs[:filter.Limit]
	}

	return jobs, nil
}

// ScheduleFilter represents filter criteria for scheduled jobs
type ScheduleFilter struct {
	Status    []ScheduleStatus `json:"status,omitempty"`
	QueueName string           `json:"queue_name,omitempty"`
	JobType   string           `json:"job_type,omitempty"`
	Name      string           `json:"name,omitempty"`
	Limit     int              `json:"limit,omitempty"`
}

func (s *JobScheduler) matchesFilter(job *ScheduledJob, filter *ScheduleFilter) bool {
	if len(filter.Status) > 0 {
		found := false
		for _, status := range filter.Status {
			if job.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if filter.QueueName != "" && job.QueueName != filter.QueueName {
		return false
	}

	if filter.JobType != "" && job.JobType != filter.JobType {
		return false
	}

	if filter.Name != "" && job.Name != filter.Name {
		return false
	}

	return true
}

// GetNextRuns gets the next N scheduled runs
func (s *JobScheduler) GetNextRuns(limit int) ([]*ScheduledRun, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var runs []*ScheduledRun
	for _, job := range s.scheduledJobs {
		if job.Status == ScheduleStatusActive && job.NextRunAt != nil {
			runs = append(runs, &ScheduledRun{
				JobID:     job.ID,
				JobName:   job.Name,
				QueueName: job.QueueName,
				JobType:   job.JobType,
				RunAt:     *job.NextRunAt,
			})
		}
	}

	// Sort by run time
	sort.Slice(runs, func(i, j int) bool {
		return runs[i].RunAt.Before(runs[j].RunAt)
	})

	// Apply limit
	if limit > 0 && len(runs) > limit {
		runs = runs[:limit]
	}

	return runs, nil
}

// ScheduledRun represents a scheduled job run
type ScheduledRun struct {
	JobID     string    `json:"job_id"`
	JobName   string    `json:"job_name"`
	QueueName string    `json:"queue_name"`
	JobType   string    `json:"job_type"`
	RunAt     time.Time `json:"run_at"`
}

func (s *JobScheduler) executeScheduledJob(jobID string) {
	s.mutex.Lock()
	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		s.mutex.Unlock()
		return
	}

	// Create a copy for execution
	jobCopy := *scheduledJob
	s.mutex.Unlock()

	// Check if job should still run
	now := time.Now()

	// Check end date
	if jobCopy.EndDate != nil && now.After(*jobCopy.EndDate) {
		s.expireJob(jobID)
		return
	}

	// Check max runs
	if jobCopy.MaxRuns != nil && jobCopy.RunCount >= *jobCopy.MaxRuns {
		s.expireJob(jobID)
		return
	}

	// Create job instance
	job := &Job{
		ID:          ulid.Make().String(),
		Type:        jobCopy.JobType,
		Queue:       jobCopy.QueueName,
		Payload:     jobCopy.Payload,
		Attempts:    0,
		MaxAttempts: s.config.MaxRetries + 1,
		CreatedAt:   now,
		UpdatedAt:   now,
		Context: map[string]interface{}{
			"scheduled_job_id": jobID,
			"scheduled_run":    true,
		},
	}

	// Add metadata
	if jobCopy.Metadata != nil {
		if job.Context == nil {
			job.Context = make(map[string]interface{})
		}
		job.Context["scheduled_job_metadata"] = jobCopy.Metadata
	}

	// Get queue
	queue := s.queueManager.Get(jobCopy.QueueName)
	if queue == nil {
		s.handleJobFailure(jobID, fmt.Errorf("queue not found: %s", jobCopy.QueueName))
		return
	}

	// Push job to queue
	if err := queue.Push(s.ctx, job); err != nil {
		s.handleJobFailure(jobID, fmt.Errorf("failed to push job to queue: %w", err))
		return
	}

	// Update scheduled job
	s.updateJobAfterRun(jobID)
}

func (s *JobScheduler) updateJobAfterRun(jobID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return
	}

	// Update run statistics
	now := time.Now()
	scheduledJob.LastRunAt = &now
	scheduledJob.RunCount++
	scheduledJob.UpdatedAt = now

	// Calculate next run time
	if scheduledJob.schedule != nil {
		nextRun := scheduledJob.schedule.Next(now)

		// Check if next run is within bounds
		if scheduledJob.EndDate != nil && nextRun.After(*scheduledJob.EndDate) {
			scheduledJob.Status = ScheduleStatusExpired
			scheduledJob.NextRunAt = nil

			// Remove from cron scheduler
			if scheduledJob.cronEntryID != 0 {
				s.cron.Remove(scheduledJob.cronEntryID)
				scheduledJob.cronEntryID = 0
			}
		} else if scheduledJob.MaxRuns != nil && scheduledJob.RunCount >= *scheduledJob.MaxRuns {
			scheduledJob.Status = ScheduleStatusExpired
			scheduledJob.NextRunAt = nil

			// Remove from cron scheduler
			if scheduledJob.cronEntryID != 0 {
				s.cron.Remove(scheduledJob.cronEntryID)
				scheduledJob.cronEntryID = 0
			}
		} else {
			scheduledJob.NextRunAt = &nextRun
		}
	}

	// Update storage
	if s.config.PersistSchedules {
		if err := s.storage.SaveScheduledJob(s.ctx, scheduledJob); err != nil {
			// Log error (in a real implementation, use proper logging)
			fmt.Printf("Failed to update scheduled job after run: %v\n", err)
		}
	}
}

func (s *JobScheduler) handleJobFailure(jobID string, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return
	}

	// Update failure count
	scheduledJob.FailureCount++
	scheduledJob.UpdatedAt = time.Now()

	// Check if job should be disabled after too many failures
	if scheduledJob.FailureCount >= int64(s.config.MaxRetries) {
		scheduledJob.Status = ScheduleStatusFailed

		// Remove from cron scheduler
		if scheduledJob.cronEntryID != 0 {
			s.cron.Remove(scheduledJob.cronEntryID)
			scheduledJob.cronEntryID = 0
		}
	}

	// Update storage
	if s.config.PersistSchedules {
		if saveErr := s.storage.SaveScheduledJob(s.ctx, scheduledJob); saveErr != nil {
			// Log error (in a real implementation, use proper logging)
			fmt.Printf("Failed to update scheduled job after failure: %v\n", saveErr)
		}
	}

	// Log error (in a real implementation, use proper logging)
	fmt.Printf("Scheduled job %s failed: %v\n", jobID, err)
}

func (s *JobScheduler) expireJob(jobID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	scheduledJob, exists := s.scheduledJobs[jobID]
	if !exists {
		return
	}

	// Update status
	scheduledJob.Status = ScheduleStatusExpired
	scheduledJob.UpdatedAt = time.Now()
	scheduledJob.NextRunAt = nil

	// Remove from cron scheduler
	if scheduledJob.cronEntryID != 0 {
		s.cron.Remove(scheduledJob.cronEntryID)
		scheduledJob.cronEntryID = 0
	}

	// Update storage
	if s.config.PersistSchedules {
		if err := s.storage.SaveScheduledJob(s.ctx, scheduledJob); err != nil {
			// Log error (in a real implementation, use proper logging)
			fmt.Printf("Failed to update expired scheduled job: %v\n", err)
		}
	}
}

func (s *JobScheduler) loadScheduledJobs() error {
	jobs, err := s.storage.LoadScheduledJobs(s.ctx)
	if err != nil {
		return fmt.Errorf("failed to load scheduled jobs from storage: %w", err)
	}

	for _, job := range jobs {
		// Parse cron expression
		schedule, err := cron.ParseStandard(job.CronExpression)
		if err != nil {
			// Log error and skip invalid job
			fmt.Printf("Invalid cron expression for job %s: %v\n", job.ID, err)
			continue
		}

		job.schedule = schedule

		// Add to memory
		s.scheduledJobs[job.ID] = job

		// Add to cron scheduler if active
		if job.Status == ScheduleStatusActive {
			entryID := s.cron.Schedule(schedule, cron.FuncJob(func() {
				s.executeScheduledJob(job.ID)
			}))
			job.cronEntryID = entryID

			// Update next run time
			nextRun := schedule.Next(time.Now())
			job.NextRunAt = &nextRun
		}
	}

	return nil
}

func (s *JobScheduler) cleanupRoutine() {
	ticker := time.NewTicker(s.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.cleanup()
		}
	}
}

func (s *JobScheduler) cleanup() {
	// Clean up expired and completed jobs
	cutoff := time.Now().Add(-s.config.KeepCompletedJobs)

	s.mutex.Lock()
	var toDelete []string

	for jobID, job := range s.scheduledJobs {
		if job.Status == ScheduleStatusExpired && job.UpdatedAt.Before(cutoff) {
			toDelete = append(toDelete, jobID)
		}
	}

	// Remove from memory
	for _, jobID := range toDelete {
		delete(s.scheduledJobs, jobID)
	}
	s.mutex.Unlock()

	// Remove from storage
	if s.config.PersistSchedules && len(toDelete) > 0 {
		for _, jobID := range toDelete {
			if err := s.storage.DeleteScheduledJob(s.ctx, jobID); err != nil {
				// Log error (in a real implementation, use proper logging)
				fmt.Printf("Failed to delete expired scheduled job %s: %v\n", jobID, err)
			}
		}
	}
}

// SchedulerStorage interface for persisting scheduled jobs
type SchedulerStorage interface {
	SaveScheduledJob(ctx context.Context, job *ScheduledJob) error
	LoadScheduledJobs(ctx context.Context) ([]*ScheduledJob, error)
	DeleteScheduledJob(ctx context.Context, jobID string) error
	GetScheduledJob(ctx context.Context, jobID string) (*ScheduledJob, error)
}

// DatabaseSchedulerStorage implements SchedulerStorage using database
type DatabaseSchedulerStorage struct {
	db *gorm.DB
}

// NewDatabaseSchedulerStorage creates a new database scheduler storage
func NewDatabaseSchedulerStorage(db *gorm.DB) *DatabaseSchedulerStorage {
	return &DatabaseSchedulerStorage{db: db}
}

func (s *DatabaseSchedulerStorage) SaveScheduledJob(ctx context.Context, job *ScheduledJob) error {
	return s.db.WithContext(ctx).Save(job).Error
}

func (s *DatabaseSchedulerStorage) LoadScheduledJobs(ctx context.Context) ([]*ScheduledJob, error) {
	var jobs []*ScheduledJob
	if err := s.db.WithContext(ctx).Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (s *DatabaseSchedulerStorage) DeleteScheduledJob(ctx context.Context, jobID string) error {
	return s.db.WithContext(ctx).Delete(&ScheduledJob{}, "id = ?", jobID).Error
}

func (s *DatabaseSchedulerStorage) GetScheduledJob(ctx context.Context, jobID string) (*ScheduledJob, error) {
	var job ScheduledJob
	if err := s.db.WithContext(ctx).First(&job, "id = ?", jobID).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

// MemorySchedulerStorage implements SchedulerStorage using memory
type MemorySchedulerStorage struct {
	jobs  map[string]*ScheduledJob
	mutex sync.RWMutex
}

// NewMemorySchedulerStorage creates a new memory scheduler storage
func NewMemorySchedulerStorage() *MemorySchedulerStorage {
	return &MemorySchedulerStorage{
		jobs: make(map[string]*ScheduledJob),
	}
}

func (s *MemorySchedulerStorage) SaveScheduledJob(ctx context.Context, job *ScheduledJob) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Create a copy
	jobCopy := *job
	s.jobs[job.ID] = &jobCopy

	return nil
}

func (s *MemorySchedulerStorage) LoadScheduledJobs(ctx context.Context) ([]*ScheduledJob, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var jobs []*ScheduledJob
	for _, job := range s.jobs {
		jobCopy := *job
		jobs = append(jobs, &jobCopy)
	}

	return jobs, nil
}

func (s *MemorySchedulerStorage) DeleteScheduledJob(ctx context.Context, jobID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.jobs, jobID)
	return nil
}

func (s *MemorySchedulerStorage) GetScheduledJob(ctx context.Context, jobID string) (*ScheduledJob, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	job, exists := s.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("scheduled job not found: %s", jobID)
	}

	jobCopy := *job
	return &jobCopy, nil
}

// ScheduleBuilder provides a fluent interface for building scheduled jobs
type ScheduleBuilder struct {
	job *ScheduledJob
}

// NewScheduleBuilder creates a new schedule builder
func NewScheduleBuilder(name, jobType string) *ScheduleBuilder {
	return &ScheduleBuilder{
		job: &ScheduledJob{
			ID:       ulid.Make().String(),
			Name:     name,
			JobType:  jobType,
			Status:   ScheduleStatusActive,
			Metadata: make(map[string]interface{}),
		},
	}
}

// WithDescription sets the job description
func (b *ScheduleBuilder) WithDescription(description string) *ScheduleBuilder {
	b.job.Description = description
	return b
}

// WithCron sets the cron expression
func (b *ScheduleBuilder) WithCron(cronExpr string) *ScheduleBuilder {
	b.job.CronExpression = cronExpr
	return b
}

// WithQueue sets the queue name
func (b *ScheduleBuilder) WithQueue(queueName string) *ScheduleBuilder {
	b.job.QueueName = queueName
	return b
}

// WithPayload sets the job payload
func (b *ScheduleBuilder) WithPayload(payload []byte) *ScheduleBuilder {
	b.job.Payload = payload
	return b
}

// WithTimezone sets the timezone
func (b *ScheduleBuilder) WithTimezone(timezone string) *ScheduleBuilder {
	b.job.Timezone = timezone
	return b
}

// WithMaxRuns sets the maximum number of runs
func (b *ScheduleBuilder) WithMaxRuns(maxRuns int64) *ScheduleBuilder {
	b.job.MaxRuns = &maxRuns
	return b
}

// WithStartDate sets the start date
func (b *ScheduleBuilder) WithStartDate(startDate time.Time) *ScheduleBuilder {
	b.job.StartDate = &startDate
	return b
}

// WithEndDate sets the end date
func (b *ScheduleBuilder) WithEndDate(endDate time.Time) *ScheduleBuilder {
	b.job.EndDate = &endDate
	return b
}

// WithMetadata sets metadata
func (b *ScheduleBuilder) WithMetadata(metadata map[string]interface{}) *ScheduleBuilder {
	b.job.Metadata = metadata
	return b
}

// Build builds the scheduled job
func (b *ScheduleBuilder) Build() *ScheduledJob {
	return b.job
}

// Helper functions for common cron expressions

// EveryMinute returns a cron expression for every minute
func EveryMinute() string {
	return "* * * * *"
}

// EveryHour returns a cron expression for every hour
func EveryHour() string {
	return "0 * * * *"
}

// Daily returns a cron expression for daily at specified hour and minute
func Daily(hour, minute int) string {
	return fmt.Sprintf("%d %d * * *", minute, hour)
}

// Weekly returns a cron expression for weekly on specified day, hour, and minute
func Weekly(day, hour, minute int) string {
	return fmt.Sprintf("%d %d * * %d", minute, hour, day)
}

// Monthly returns a cron expression for monthly on specified day, hour, and minute
func Monthly(day, hour, minute int) string {
	return fmt.Sprintf("%d %d %d * *", minute, hour, day)
}

// Yearly returns a cron expression for yearly on specified month, day, hour, and minute
func Yearly(month, day, hour, minute int) string {
	return fmt.Sprintf("%d %d %d %d *", minute, hour, day, month)
}

// EveryNMinutes returns a cron expression for every N minutes
func EveryNMinutes(n int) string {
	return fmt.Sprintf("*/%d * * * *", n)
}

// EveryNHours returns a cron expression for every N hours
func EveryNHours(n int) string {
	return fmt.Sprintf("0 */%d * * *", n)
}

// EveryNDays returns a cron expression for every N days at specified hour and minute
func EveryNDays(n, hour, minute int) string {
	return fmt.Sprintf("%d %d */%d * *", minute, hour, n)
}
