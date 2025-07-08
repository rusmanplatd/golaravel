package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/redis/go-redis/v9"
)

// RedisQueue implements a Redis-backed queue
type RedisQueue struct {
	client    *redis.Client
	keyPrefix string
	mutex     sync.RWMutex
}

// NewRedisQueue creates a new Redis queue
func NewRedisQueue(client *redis.Client, keyPrefix string) *RedisQueue {
	if keyPrefix == "" {
		keyPrefix = "queue"
	}
	return &RedisQueue{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// Push pushes a job to the default queue
func (q *RedisQueue) Push(ctx context.Context, job Job) error {
	return q.PushOn(ctx, job.GetQueue(), job)
}

// PushOn pushes a job to a specific queue
func (q *RedisQueue) PushOn(ctx context.Context, queue string, job Job) error {
	jobData, err := q.serializeJob(job)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %w", err)
	}

	queueKey := q.getQueueKey(queue)

	// Add job to queue
	if err := q.client.LPush(ctx, queueKey, jobData).Err(); err != nil {
		return fmt.Errorf("failed to push job to queue: %w", err)
	}

	// Track job in jobs hash
	jobID := q.generateJobID()
	jobKey := q.getJobKey(jobID)

	if err := q.client.HSet(ctx, jobKey, map[string]interface{}{
		"id":           jobID,
		"queue":        queue,
		"name":         job.GetName(),
		"payload":      jobData,
		"status":       "pending",
		"attempts":     0,
		"max_retries":  job.GetMaxRetries(),
		"created_at":   time.Now().Unix(),
		"available_at": time.Now().Add(job.GetDelay()).Unix(),
	}).Err(); err != nil {
		return fmt.Errorf("failed to store job data: %w", err)
	}

	// Set expiration for job data (24 hours)
	q.client.Expire(ctx, jobKey, 24*time.Hour)

	return nil
}

// PushAfter pushes a job with a delay
func (q *RedisQueue) PushAfter(ctx context.Context, delay time.Duration, job Job) error {
	jobData, err := q.serializeJob(job)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %w", err)
	}

	// Add to delayed jobs sorted set
	delayedKey := q.getDelayedKey(job.GetQueue())
	availableAt := time.Now().Add(delay)

	if err := q.client.ZAdd(ctx, delayedKey, redis.Z{
		Score:  float64(availableAt.Unix()),
		Member: jobData,
	}).Err(); err != nil {
		return fmt.Errorf("failed to push delayed job: %w", err)
	}

	// Track job in jobs hash
	jobID := q.generateJobID()
	jobKey := q.getJobKey(jobID)

	if err := q.client.HSet(ctx, jobKey, map[string]interface{}{
		"id":           jobID,
		"queue":        job.GetQueue(),
		"name":         job.GetName(),
		"payload":      jobData,
		"status":       "delayed",
		"attempts":     0,
		"max_retries":  job.GetMaxRetries(),
		"created_at":   time.Now().Unix(),
		"available_at": availableAt.Unix(),
	}).Err(); err != nil {
		return fmt.Errorf("failed to store delayed job data: %w", err)
	}

	// Set expiration for job data
	q.client.Expire(ctx, jobKey, 24*time.Hour)

	return nil
}

// Pop pops a job from the queue
func (q *RedisQueue) Pop(ctx context.Context, queue string) (Job, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	// First, move any ready delayed jobs to the main queue
	if err := q.moveDelayedJobsToQueue(ctx, queue); err != nil {
		return nil, fmt.Errorf("failed to move delayed jobs: %w", err)
	}

	// Pop from main queue
	queueKey := q.getQueueKey(queue)
	result, err := q.client.BRPop(ctx, 1*time.Second, queueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No jobs available
		}
		return nil, fmt.Errorf("failed to pop job from queue: %w", err)
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid redis response")
	}

	jobData := result[1]
	job, err := q.deserializeJob(jobData)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize job: %w", err)
	}

	// Mark job as processing
	jobID := q.generateJobID()
	jobKey := q.getJobKey(jobID)
	processingKey := q.getProcessingKey(queue)

	// Move to processing set
	if err := q.client.SAdd(ctx, processingKey, jobID).Err(); err != nil {
		return nil, fmt.Errorf("failed to mark job as processing: %w", err)
	}

	// Update job status
	if err := q.client.HSet(ctx, jobKey, map[string]interface{}{
		"status":       "processing",
		"processed_at": time.Now().Unix(),
	}).Err(); err != nil {
		return nil, fmt.Errorf("failed to update job status: %w", err)
	}

	return job, nil
}

// Later schedules a job for later execution
func (q *RedisQueue) Later(ctx context.Context, delay time.Duration, job Job) error {
	return q.PushAfter(ctx, delay, job)
}

// Bulk pushes multiple jobs to a queue
func (q *RedisQueue) Bulk(ctx context.Context, jobs []Job, queue string) error {
	if len(jobs) == 0 {
		return nil
	}

	pipe := q.client.Pipeline()
	queueKey := q.getQueueKey(queue)

	for _, job := range jobs {
		jobData, err := q.serializeJob(job)
		if err != nil {
			return fmt.Errorf("failed to serialize job: %w", err)
		}

		pipe.LPush(ctx, queueKey, jobData)

		// Track job in jobs hash
		jobID := q.generateJobID()
		jobKey := q.getJobKey(jobID)

		pipe.HSet(ctx, jobKey, map[string]interface{}{
			"id":           jobID,
			"queue":        queue,
			"name":         job.GetName(),
			"payload":      jobData,
			"status":       "pending",
			"attempts":     0,
			"max_retries":  job.GetMaxRetries(),
			"created_at":   time.Now().Unix(),
			"available_at": time.Now().Add(job.GetDelay()).Unix(),
		})

		pipe.Expire(ctx, jobKey, 24*time.Hour)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to bulk push jobs: %w", err)
	}

	return nil
}

// Size returns the queue size
func (q *RedisQueue) Size(ctx context.Context, queue string) (int64, error) {
	queueKey := q.getQueueKey(queue)
	size, err := q.client.LLen(ctx, queueKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get queue size: %w", err)
	}
	return size, nil
}

// Clear clears all jobs from a queue
func (q *RedisQueue) Clear(ctx context.Context, queue string) error {
	queueKey := q.getQueueKey(queue)
	delayedKey := q.getDelayedKey(queue)
	processingKey := q.getProcessingKey(queue)
	failedKey := q.getFailedKey(queue)

	pipe := q.client.Pipeline()
	pipe.Del(ctx, queueKey)
	pipe.Del(ctx, delayedKey)
	pipe.Del(ctx, processingKey)
	pipe.Del(ctx, failedKey)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to clear queue: %w", err)
	}

	return nil
}

// Failed marks a job as failed
func (q *RedisQueue) Failed(ctx context.Context, job Job, err error) error {
	jobID := q.generateJobID()
	jobKey := q.getJobKey(jobID)
	failedKey := q.getFailedKey(job.GetQueue())

	// Move to failed set
	if err := q.client.SAdd(ctx, failedKey, jobID).Err(); err != nil {
		return fmt.Errorf("failed to mark job as failed: %w", err)
	}

	// Update job status
	if err := q.client.HSet(ctx, jobKey, map[string]interface{}{
		"status":    "failed",
		"failed_at": time.Now().Unix(),
		"error":     err.Error(),
	}).Err(); err != nil {
		return fmt.Errorf("failed to update failed job status: %w", err)
	}

	return nil
}

// Retry retries a failed job
func (q *RedisQueue) Retry(ctx context.Context, jobID string) error {
	jobKey := q.getJobKey(jobID)

	// Get job data
	jobData, err := q.client.HGetAll(ctx, jobKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get job data: %w", err)
	}

	if len(jobData) == 0 {
		return fmt.Errorf("job not found: %s", jobID)
	}

	queue := jobData["queue"]
	queueKey := q.getQueueKey(queue)
	failedKey := q.getFailedKey(queue)

	// Remove from failed set
	if err := q.client.SRem(ctx, failedKey, jobID).Err(); err != nil {
		return fmt.Errorf("failed to remove job from failed set: %w", err)
	}

	// Add back to queue
	payload := jobData["payload"]
	if err := q.client.LPush(ctx, queueKey, payload).Err(); err != nil {
		return fmt.Errorf("failed to retry job: %w", err)
	}

	// Update job status
	if err := q.client.HSet(ctx, jobKey, map[string]interface{}{
		"status":    "pending",
		"failed_at": "",
		"error":     "",
	}).Err(); err != nil {
		return fmt.Errorf("failed to update retried job status: %w", err)
	}

	return nil
}

// Delete deletes a job
func (q *RedisQueue) Delete(ctx context.Context, jobID string) error {
	jobKey := q.getJobKey(jobID)

	// Get job data to find queue
	jobData, err := q.client.HGetAll(ctx, jobKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get job data: %w", err)
	}

	if len(jobData) == 0 {
		return fmt.Errorf("job not found: %s", jobID)
	}

	queue := jobData["queue"]
	failedKey := q.getFailedKey(queue)
	processingKey := q.getProcessingKey(queue)

	pipe := q.client.Pipeline()
	pipe.Del(ctx, jobKey)
	pipe.SRem(ctx, failedKey, jobID)
	pipe.SRem(ctx, processingKey, jobID)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	return nil
}

// GetFailedJobs returns failed jobs
func (q *RedisQueue) GetFailedJobs(ctx context.Context, limit, offset int) ([]JobData, error) {
	// Get all failed job IDs across all queues
	pattern := q.keyPrefix + ":*:failed"
	keys, err := q.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get failed job keys: %w", err)
	}

	var allJobIDs []string
	for _, key := range keys {
		jobIDs, err := q.client.SMembers(ctx, key).Result()
		if err != nil {
			continue
		}
		allJobIDs = append(allJobIDs, jobIDs...)
	}

	// Apply pagination
	start := offset
	end := offset + limit
	if start >= len(allJobIDs) {
		return []JobData{}, nil
	}
	if end > len(allJobIDs) {
		end = len(allJobIDs)
	}

	var failedJobs []JobData
	for _, jobID := range allJobIDs[start:end] {
		jobKey := q.getJobKey(jobID)
		jobData, err := q.client.HGetAll(ctx, jobKey).Result()
		if err != nil {
			continue
		}

		if len(jobData) == 0 {
			continue
		}

		// Convert to JobData
		failedJob := JobData{
			ID:    jobID,
			Name:  jobData["name"],
			Queue: jobData["queue"],
			Error: jobData["error"],
		}

		if attempts, err := strconv.Atoi(jobData["attempts"]); err == nil {
			failedJob.Attempts = attempts
		}

		if maxRetries, err := strconv.Atoi(jobData["max_retries"]); err == nil {
			failedJob.MaxRetries = maxRetries
		}

		if createdAt, err := strconv.ParseInt(jobData["created_at"], 10, 64); err == nil {
			failedJob.CreatedAt = time.Unix(createdAt, 0)
		}

		if failedAt, err := strconv.ParseInt(jobData["failed_at"], 10, 64); err == nil {
			failedTime := time.Unix(failedAt, 0)
			failedJob.FailedAt = &failedTime
		}

		failedJobs = append(failedJobs, failedJob)
	}

	return failedJobs, nil
}

// PurgeFailedJobs purges failed jobs before a certain time
func (q *RedisQueue) PurgeFailedJobs(ctx context.Context, before time.Time) (int64, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	pipe := q.client.Pipeline()

	// Get all failed job keys that are older than the specified time
	pattern := q.keyPrefix + ":failed:*"
	keys, err := q.client.Keys(ctx, pattern).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get failed job keys: %w", err)
	}

	count := int64(0)
	for _, key := range keys {
		// Get job creation time
		createdAtStr, err := q.client.HGet(ctx, key, "created_at").Result()
		if err != nil {
			continue
		}

		createdAt, err := strconv.ParseInt(createdAtStr, 10, 64)
		if err != nil {
			continue
		}

		if time.Unix(createdAt, 0).Before(before) {
			pipe.Del(ctx, key)
			count++
		}
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to purge failed jobs: %w", err)
	}

	return count, nil
}

// Priority and metadata operations
func (q *RedisQueue) PushWithPriority(ctx context.Context, job Job, priority JobPriority) error {
	// Redis doesn't have built-in priority queues, so we'll use multiple queues
	priorityQueue := fmt.Sprintf("%s:priority:%d", job.GetQueue(), int(priority))
	return q.PushOn(ctx, priorityQueue, job)
}

func (q *RedisQueue) PushWithDelay(ctx context.Context, job Job, delay time.Duration) error {
	return q.PushAfter(ctx, delay, job)
}

func (q *RedisQueue) PushWithTags(ctx context.Context, job Job, tags []string) error {
	// For now, just push to regular queue - tags could be stored in job metadata
	return q.Push(ctx, job)
}

func (q *RedisQueue) PopWithPriority(ctx context.Context, queue string) (Job, error) {
	// Try priority queues first (highest to lowest)
	priorities := []JobPriority{PriorityCritical, PriorityHigh, PriorityNormal, PriorityLow}

	for _, priority := range priorities {
		priorityQueue := fmt.Sprintf("%s:priority:%d", queue, int(priority))
		job, err := q.Pop(ctx, priorityQueue)
		if err != nil {
			return nil, err
		}
		if job != nil {
			return job, nil
		}
	}

	// Fallback to regular queue
	return q.Pop(ctx, queue)
}

// Advanced query operations
func (q *RedisQueue) GetJobsByStatus(ctx context.Context, status JobStatus, limit, offset int) ([]Job, error) {
	// This is a simplified implementation - in a real scenario, you'd want to use Redis search or maintain status indexes
	return []Job{}, nil
}

func (q *RedisQueue) GetJobsByTag(ctx context.Context, tag string, limit, offset int) ([]Job, error) {
	// This is a simplified implementation - in a real scenario, you'd want to maintain tag indexes
	return []Job{}, nil
}

func (q *RedisQueue) CancelJob(ctx context.Context, jobID string) error {
	jobKey := q.getJobKey(jobID)

	return q.client.HSet(ctx, jobKey, map[string]interface{}{
		"status":     string(JobStatusCanceled),
		"updated_at": time.Now().Unix(),
	}).Err()
}

func (q *RedisQueue) RetryJob(ctx context.Context, jobID string) error {
	return q.Retry(ctx, jobID)
}

func (q *RedisQueue) GetJobStats(ctx context.Context, queue string) (*QueueStats, error) {
	queueKey := q.getQueueKey(queue)
	delayedKey := q.getDelayedKey(queue)
	processingKey := q.getProcessingKey(queue)
	failedKey := q.getFailedKey(queue)

	pipe := q.client.Pipeline()
	pendingCmd := pipe.LLen(ctx, queueKey)
	delayedCmd := pipe.ZCard(ctx, delayedKey)
	processingCmd := pipe.SCard(ctx, processingKey)
	failedCmd := pipe.SCard(ctx, failedKey)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get queue stats: %w", err)
	}

	pending, _ := pendingCmd.Result()
	delayed, _ := delayedCmd.Result()
	processing, _ := processingCmd.Result()
	failed, _ := failedCmd.Result()

	return &QueueStats{
		QueueName:  queue,
		Pending:    pending,
		Processing: processing,
		Completed:  0, // Would need to track this separately
		Failed:     failed,
		Delayed:    delayed,
		TotalJobs:  pending + processing + failed + delayed,
		LastJobAt:  time.Now(), // Would need to track this
		Throughput: 0,          // Would need to calculate this
	}, nil
}

func (q *RedisQueue) PurgeQueue(ctx context.Context, queue string) error {
	return q.Clear(ctx, queue)
}

func (q *RedisQueue) GetQueueSize(ctx context.Context, queue string) (int64, error) {
	return q.Size(ctx, queue)
}

func (q *RedisQueue) GetDelayedJobs(ctx context.Context, queue string) ([]Job, error) {
	delayedKey := q.getDelayedKey(queue)

	// Get all delayed jobs
	results, err := q.client.ZRangeWithScores(ctx, delayedKey, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get delayed jobs: %w", err)
	}

	jobs := make([]Job, 0, len(results))
	for _, result := range results {
		jobData, ok := result.Member.(string)
		if !ok {
			continue
		}

		job, err := q.deserializeJob(jobData)
		if err != nil {
			continue
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

// Helper methods

// moveDelayedJobsToQueue moves ready delayed jobs to the main queue
func (q *RedisQueue) moveDelayedJobsToQueue(ctx context.Context, queue string) error {
	delayedKey := q.getDelayedKey(queue)
	queueKey := q.getQueueKey(queue)

	// Get jobs that are ready to be processed
	now := float64(time.Now().Unix())
	jobs, err := q.client.ZRangeByScore(ctx, delayedKey, &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%.0f", now),
	}).Result()

	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		return nil
	}

	pipe := q.client.Pipeline()

	// Move jobs to main queue and remove from delayed set
	for _, job := range jobs {
		pipe.LPush(ctx, queueKey, job)
		pipe.ZRem(ctx, delayedKey, job)
	}

	_, err = pipe.Exec(ctx)
	return err
}

// serializeJob serializes a job to JSON
func (q *RedisQueue) serializeJob(job Job) (string, error) {
	jobData := map[string]interface{}{
		"name":        job.GetName(),
		"payload":     job.GetPayload(),
		"queue":       job.GetQueue(),
		"delay":       job.GetDelay().Seconds(),
		"max_retries": job.GetMaxRetries(),
		"retry_delay": job.GetRetryDelay().Seconds(),
	}

	data, err := json.Marshal(jobData)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// deserializeJob deserializes a job from JSON
func (q *RedisQueue) deserializeJob(data string) (Job, error) {
	var jobData map[string]interface{}
	if err := json.Unmarshal([]byte(data), &jobData); err != nil {
		return nil, err
	}

	job := &BaseJob{
		Name:    jobData["name"].(string),
		Payload: jobData["payload"],
		Queue:   jobData["queue"].(string),
	}

	if delay, ok := jobData["delay"].(float64); ok {
		job.Delay = time.Duration(delay) * time.Second
	}

	if maxRetries, ok := jobData["max_retries"].(float64); ok {
		job.MaxRetries = int(maxRetries)
	}

	if retryDelay, ok := jobData["retry_delay"].(float64); ok {
		job.RetryDelay = time.Duration(retryDelay) * time.Second
	}

	return job, nil
}

// generateJobID generates a unique job ID
func (q *RedisQueue) generateJobID() string {
	return ulid.Make().String()
}

// Key generation methods
func (q *RedisQueue) getQueueKey(queue string) string {
	return fmt.Sprintf("%s:%s", q.keyPrefix, queue)
}

func (q *RedisQueue) getDelayedKey(queue string) string {
	return fmt.Sprintf("%s:%s:delayed", q.keyPrefix, queue)
}

func (q *RedisQueue) getProcessingKey(queue string) string {
	return fmt.Sprintf("%s:%s:processing", q.keyPrefix, queue)
}

func (q *RedisQueue) getFailedKey(queue string) string {
	return fmt.Sprintf("%s:%s:failed", q.keyPrefix, queue)
}

func (q *RedisQueue) getJobKey(jobID string) string {
	return fmt.Sprintf("%s:jobs:%s", q.keyPrefix, jobID)
}

// RedisQueueConfig represents Redis queue configuration
type RedisQueueConfig struct {
	Host         string        `mapstructure:"host"`
	Port         string        `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	KeyPrefix    string        `mapstructure:"key_prefix"`
	MaxRetries   int           `mapstructure:"max_retries"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	MaxConnAge   time.Duration `mapstructure:"max_conn_age"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// NewRedisClient creates a new Redis client with the given configuration
func NewRedisClient(config RedisQueueConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", config.Host, config.Port),
		Password:     config.Password,
		DB:           config.DB,
		PoolSize:     config.PoolSize,
		MinIdleConns: config.MinIdleConns,
		// MaxConnAge and IdleTimeout are not supported in this version of go-redis
	})
}
