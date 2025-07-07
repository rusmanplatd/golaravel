package facades

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// Job facade provides static access to job functionality
var Job = &JobFacade{}

// JobFacade provides Laravel-like job methods
type JobFacade struct {
	container *container.Container
}

// SetContainer sets the container instance
func (f *JobFacade) SetContainer(c *container.Container) {
	f.container = c
}

// getQueueManager returns the queue manager instance
func (f *JobFacade) getQueueManager() *queue.QueueManager {
	if f.container == nil {
		return nil
	}

	managerInstance, err := f.container.Make("queue.manager")
	if err != nil {
		return nil
	}

	if manager, ok := managerInstance.(*queue.QueueManager); ok {
		return manager
	}

	return nil
}

// getQueue returns a queue instance
func (f *JobFacade) getQueue(queueName ...string) queue.Queue {
	manager := f.getQueueManager()
	if manager == nil {
		return nil
	}

	if len(queueName) > 0 && queueName[0] != "" {
		return manager.Get(queueName[0])
	}

	return manager.Default()
}

// JobDispatch dispatches a job to the default queue
func JobDispatch(job queue.Job) error {
	return JobDispatchOn("", job)
}

// JobDispatchOn dispatches a job to a specific queue
func JobDispatchOn(queueName string, job queue.Job) error {
	q := Job.getQueue(queueName)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	if queueName != "" {
		return q.PushOn(context.Background(), queueName, job)
	}

	return q.Push(context.Background(), job)
}

// JobDispatchAfter dispatches a job with a delay
func JobDispatchAfter(delay time.Duration, job queue.Job) error {
	return JobDispatchAfterOn("", delay, job)
}

// JobDispatchAfterOn dispatches a job to a specific queue with a delay
func JobDispatchAfterOn(queueName string, delay time.Duration, job queue.Job) error {
	q := Job.getQueue(queueName)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	if queueName != "" {
		return q.PushAfter(context.Background(), delay, job)
	}

	return q.Later(context.Background(), delay, job)
}

// JobDispatchNow dispatches a job immediately (synchronously)
func JobDispatchNow(job queue.Job) error {
	return job.Handle(context.Background())
}

// JobBulk dispatches multiple jobs to a queue
func JobBulk(jobs []queue.Job, queueName ...string) error {
	q := Job.getQueue(queueName...)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	queue := "default"
	if len(queueName) > 0 && queueName[0] != "" {
		queue = queueName[0]
	}

	return q.Bulk(context.Background(), jobs, queue)
}

// JobChain creates a job chain (sequential execution)
func JobChain(jobs ...queue.Job) *SimpleChain {
	return &SimpleChain{
		jobs:  jobs,
		queue: "default",
	}
}

// JobBatch creates a simple job batch (parallel execution)
func JobBatch(jobs ...queue.Job) *SimpleBatch {
	return &SimpleBatch{
		jobs:  jobs,
		queue: "default",
	}
}

// SimpleChain represents a chain of jobs to be executed sequentially
type SimpleChain struct {
	jobs  []queue.Job
	queue string
	delay time.Duration
}

// OnQueue sets the queue for the chain
func (c *SimpleChain) OnQueue(queueName string) *SimpleChain {
	c.queue = queueName
	return c
}

// Delay sets a delay before starting the chain
func (c *SimpleChain) Delay(delay time.Duration) *SimpleChain {
	c.delay = delay
	return c
}

// Dispatch dispatches the job chain
func (c *SimpleChain) Dispatch() error {
	if len(c.jobs) == 0 {
		return nil
	}

	// Create a chain job that executes jobs sequentially
	chainJob := &ChainJob{
		jobs: c.jobs,
	}
	chainJob.BaseJob.Queue = c.queue

	if c.delay > 0 {
		return JobDispatchAfterOn(c.queue, c.delay, chainJob)
	}

	return JobDispatchOn(c.queue, chainJob)
}

// SimpleBatch represents a simple batch of jobs to be executed in parallel
type SimpleBatch struct {
	jobs  []queue.Job
	queue string
	delay time.Duration
}

// OnQueue sets the queue for the batch
func (b *SimpleBatch) OnQueue(queueName string) *SimpleBatch {
	b.queue = queueName
	return b
}

// Delay sets a delay before starting the batch
func (b *SimpleBatch) Delay(delay time.Duration) *SimpleBatch {
	b.delay = delay
	return b
}

// Dispatch dispatches the job batch
func (b *SimpleBatch) Dispatch() error {
	if len(b.jobs) == 0 {
		return nil
	}

	// For batch, we just dispatch all jobs to the same queue
	if b.delay > 0 {
		// Dispatch all jobs with the same delay
		for _, job := range b.jobs {
			if err := JobDispatchAfterOn(b.queue, b.delay, job); err != nil {
				return err
			}
		}
		return nil
	}

	return JobBulk(b.jobs, b.queue)
}

// ChainJob implements a job that executes other jobs sequentially
type ChainJob struct {
	queue.BaseJob
	jobs []queue.Job
}

// Handle executes all jobs in the chain sequentially
func (c *ChainJob) Handle(ctx context.Context) error {
	for i, job := range c.jobs {
		if err := job.Handle(ctx); err != nil {
			return fmt.Errorf("chain job %d failed: %w", i, err)
		}
	}
	return nil
}

// Failed handles chain failure
func (c *ChainJob) Failed(ctx context.Context, err error) error {
	// Call failed on all jobs in the chain
	for _, job := range c.jobs {
		job.Failed(ctx, err)
	}
	return c.BaseJob.Failed(ctx, err)
}

// Queue Management Functions

// JobSize returns the size of a queue
func JobSize(queueName ...string) (int64, error) {
	q := Job.getQueue(queueName...)
	if q == nil {
		return 0, fmt.Errorf("queue not available")
	}

	queue := "default"
	if len(queueName) > 0 && queueName[0] != "" {
		queue = queueName[0]
	}

	return q.Size(context.Background(), queue)
}

// JobClear clears all jobs from a queue
func JobClear(queueName ...string) error {
	q := Job.getQueue(queueName...)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	queue := "default"
	if len(queueName) > 0 && queueName[0] != "" {
		queue = queueName[0]
	}

	return q.Clear(context.Background(), queue)
}

// JobRetry retries a failed job
func JobRetry(jobID string) error {
	q := Job.getQueue()
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	return q.Retry(context.Background(), jobID)
}

// JobDelete deletes a job
func JobDelete(jobID string) error {
	q := Job.getQueue()
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	return q.Delete(context.Background(), jobID)
}

// JobFailed gets failed jobs
func JobFailed(limit, offset int) ([]queue.JobData, error) {
	q := Job.getQueue()
	if q == nil {
		return nil, fmt.Errorf("queue not available")
	}

	return q.GetFailedJobs(context.Background(), limit, offset)
}

// JobPurgeFailedJobs purges failed jobs before a certain time
func JobPurgeFailedJobs(before time.Time) (int64, error) {
	q := Job.getQueue()
	if q == nil {
		return 0, fmt.Errorf("queue not available")
	}

	return q.PurgeFailedJobs(context.Background(), before)
}

// Enhanced Job Functions (if enhanced queue is available)

// JobDispatchWithPriority dispatches a job with priority
func JobDispatchWithPriority(job queue.Job, priority queue.JobPriority, queueName ...string) error {
	q := Job.getQueue(queueName...)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	// Check if it's an enhanced queue
	if enhancedQueue, ok := q.(queue.EnhancedQueue); ok {
		enhancedJob, ok := job.(queue.EnhancedJob)
		if !ok {
			// Convert to enhanced job
			enhancedJob = &queue.EnhancedBaseJob{
				BaseJob: queue.BaseJob{
					Name:       job.GetName(),
					Payload:    job.GetPayload(),
					Queue:      job.GetQueue(),
					Delay:      job.GetDelay(),
					MaxRetries: job.GetMaxRetries(),
					RetryDelay: job.GetRetryDelay(),
				},
				ID:        fmt.Sprintf("job_%d", time.Now().UnixNano()),
				Priority:  priority,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Status:    queue.JobStatusPending,
				Metadata:  make(map[string]interface{}),
			}
		}
		return enhancedQueue.PushWithPriority(context.Background(), enhancedJob, priority)
	}

	// Fallback to regular dispatch
	return JobDispatchOn(getQueueName(queueName...), job)
}

// JobDispatchWithTags dispatches a job with tags
func JobDispatchWithTags(job queue.Job, tags []string, queueName ...string) error {
	q := Job.getQueue(queueName...)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	// Check if it's an enhanced queue
	if enhancedQueue, ok := q.(queue.EnhancedQueue); ok {
		enhancedJob, ok := job.(queue.EnhancedJob)
		if !ok {
			// Convert to enhanced job
			enhancedJob = &queue.EnhancedBaseJob{
				BaseJob: queue.BaseJob{
					Name:       job.GetName(),
					Payload:    job.GetPayload(),
					Queue:      job.GetQueue(),
					Delay:      job.GetDelay(),
					MaxRetries: job.GetMaxRetries(),
					RetryDelay: job.GetRetryDelay(),
				},
				ID:        fmt.Sprintf("job_%d", time.Now().UnixNano()),
				Tags:      tags,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Status:    queue.JobStatusPending,
				Metadata:  make(map[string]interface{}),
			}
		}
		return enhancedQueue.PushWithTags(context.Background(), enhancedJob, tags)
	}

	// Fallback to regular dispatch
	return JobDispatchOn(getQueueName(queueName...), job)
}

// JobGetByStatus gets jobs by status (enhanced queues only)
func JobGetByStatus(status queue.JobStatus, limit, offset int, queueName ...string) ([]queue.EnhancedJob, error) {
	q := Job.getQueue(queueName...)
	if q == nil {
		return nil, fmt.Errorf("queue not available")
	}

	enhancedQueue, ok := q.(queue.EnhancedQueue)
	if !ok {
		return nil, fmt.Errorf("enhanced queue features not available")
	}

	return enhancedQueue.GetJobsByStatus(context.Background(), status, limit, offset)
}

// JobGetByTag gets jobs by tag (enhanced queues only)
func JobGetByTag(tag string, limit, offset int, queueName ...string) ([]queue.EnhancedJob, error) {
	q := Job.getQueue(queueName...)
	if q == nil {
		return nil, fmt.Errorf("queue not available")
	}

	enhancedQueue, ok := q.(queue.EnhancedQueue)
	if !ok {
		return nil, fmt.Errorf("enhanced queue features not available")
	}

	return enhancedQueue.GetJobsByTag(context.Background(), tag, limit, offset)
}

// JobCancel cancels a job (enhanced queues only)
func JobCancel(jobID string, queueName ...string) error {
	q := Job.getQueue(queueName...)
	if q == nil {
		return fmt.Errorf("queue not available")
	}

	enhancedQueue, ok := q.(queue.EnhancedQueue)
	if !ok {
		return fmt.Errorf("enhanced queue features not available")
	}

	return enhancedQueue.CancelJob(context.Background(), jobID)
}

// JobStats gets queue statistics (enhanced queues only)
func JobStats(queueName ...string) (*queue.QueueStats, error) {
	q := Job.getQueue(queueName...)
	if q == nil {
		return nil, fmt.Errorf("queue not available")
	}

	enhancedQueue, ok := q.(queue.EnhancedQueue)
	if !ok {
		return nil, fmt.Errorf("enhanced queue features not available")
	}

	queue := getQueueName(queueName...)
	return enhancedQueue.GetJobStats(context.Background(), queue)
}

// JobGetDelayed gets delayed jobs (enhanced queues only)
func JobGetDelayed(queueName ...string) ([]queue.EnhancedJob, error) {
	q := Job.getQueue(queueName...)
	if q == nil {
		return nil, fmt.Errorf("queue not available")
	}

	enhancedQueue, ok := q.(queue.EnhancedQueue)
	if !ok {
		return nil, fmt.Errorf("enhanced queue features not available")
	}

	queue := getQueueName(queueName...)
	return enhancedQueue.GetDelayedJobs(context.Background(), queue)
}

// Convenience Functions

// JobCreate creates a function job
func JobCreate(name string, payload interface{}, handler func(ctx context.Context, payload interface{}) error) queue.Job {
	return queue.NewFunctionJob(name, payload, handler)
}

// Batch Management Functions

// JobCreateBatch creates a new batch builder
func JobCreateBatch() *queue.BatchBuilder {
	return queue.NewBatchBuilder()
}

// JobCreateBatchWithJobs creates a batch with the given jobs
func JobCreateBatchWithJobs(name string, jobs []queue.Job) *queue.BatchBuilder {
	return queue.NewBatchBuilder().Name(name).AddJobs(jobs)
}

// JobDispatchBatch dispatches a batch of jobs
func JobDispatchBatch(ctx context.Context, batch *queue.JobBatch) (*queue.JobBatch, error) {
	manager := Job.getBatchManager()
	if manager == nil {
		return nil, fmt.Errorf("batch manager not available")
	}

	return manager.Dispatch(ctx, batch)
}

// JobGetBatch retrieves a batch by ID
func JobGetBatch(ctx context.Context, batchID string) (*queue.JobBatch, error) {
	manager := Job.getBatchManager()
	if manager == nil {
		return nil, fmt.Errorf("batch manager not available")
	}

	return manager.GetBatch(ctx, batchID)
}

// JobCancelBatch cancels a batch
func JobCancelBatch(ctx context.Context, batchID string) error {
	manager := Job.getBatchManager()
	if manager == nil {
		return fmt.Errorf("batch manager not available")
	}

	return manager.CancelBatch(ctx, batchID)
}

// JobDeleteBatch deletes a batch
func JobDeleteBatch(ctx context.Context, batchID string) error {
	manager := Job.getBatchManager()
	if manager == nil {
		return fmt.Errorf("batch manager not available")
	}

	return manager.DeleteBatch(ctx, batchID)
}

// JobListBatches lists batches with pagination
func JobListBatches(ctx context.Context, limit, offset int) ([]*queue.JobBatch, error) {
	manager := Job.getBatchManager()
	if manager == nil {
		return nil, fmt.Errorf("batch manager not available")
	}

	return manager.ListBatches(ctx, limit, offset)
}

// getBatchManager returns the batch manager instance
func (f *JobFacade) getBatchManager() *queue.BatchManager {
	if f.container == nil {
		return nil
	}

	managerInstance, err := f.container.Make("queue.batch_manager")
	if err != nil {
		return nil
	}

	if manager, ok := managerInstance.(*queue.BatchManager); ok {
		return manager
	}

	return nil
}

// JobCreateWithOptions creates a job with options
func JobCreateWithOptions(name string, payload interface{}, handler func(ctx context.Context, payload interface{}) error, options JobOptions) queue.Job {
	job := &queue.FunctionJob{
		BaseJob: queue.BaseJob{
			Name:       name,
			Payload:    payload,
			Queue:      options.Queue,
			Delay:      options.Delay,
			MaxRetries: options.MaxRetries,
			RetryDelay: options.RetryDelay,
		},
		HandlerFunc: handler,
		FailedFunc:  options.FailedHandler,
	}

	return job
}

// JobOptions represents job creation options
type JobOptions struct {
	Queue         string
	Delay         time.Duration
	MaxRetries    int
	RetryDelay    time.Duration
	FailedHandler func(ctx context.Context, payload interface{}, err error) error
}

// Helper functions

func getQueueName(queueName ...string) string {
	if len(queueName) > 0 && queueName[0] != "" {
		return queueName[0]
	}
	return "default"
}

// Laravel-like Dispatch Methods

// DispatchableJob interface for jobs that can dispatch themselves
type DispatchableJob interface {
	queue.Job
	Dispatch() error
	DispatchOn(queueName string) error
	DispatchAfter(delay time.Duration) error
	DispatchNow() error
}

// MakeDispatchable makes a job dispatchable
func MakeDispatchable(job queue.Job) DispatchableJob {
	return &dispatchableJob{Job: job}
}

type dispatchableJob struct {
	queue.Job
}

func (d *dispatchableJob) Dispatch() error {
	return JobDispatch(d.Job)
}

func (d *dispatchableJob) DispatchOn(queueName string) error {
	return JobDispatchOn(queueName, d.Job)
}

func (d *dispatchableJob) DispatchAfter(delay time.Duration) error {
	return JobDispatchAfter(delay, d.Job)
}

func (d *dispatchableJob) DispatchNow() error {
	return JobDispatchNow(d.Job)
}
