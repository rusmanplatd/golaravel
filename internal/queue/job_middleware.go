package queue

import (
	"context"
	"fmt"
	"time"
)

// JobMiddleware represents a middleware that can process jobs
type JobMiddleware interface {
	Handle(ctx context.Context, job Job, next JobHandler) error
}

// JobMiddlewareFunc is a function type that implements JobMiddleware
type JobMiddlewareFunc func(ctx context.Context, job Job, next JobHandler) error

// Handle implements JobMiddleware interface
func (f JobMiddlewareFunc) Handle(ctx context.Context, job Job, next JobHandler) error {
	return f(ctx, job, next)
}

// JobMiddlewareStack manages a stack of job middleware
type JobMiddlewareStack struct {
	middleware []JobMiddleware
}

// NewJobMiddlewareStack creates a new middleware stack
func NewJobMiddlewareStack() *JobMiddlewareStack {
	return &JobMiddlewareStack{
		middleware: make([]JobMiddleware, 0),
	}
}

// Use adds middleware to the stack
func (s *JobMiddlewareStack) Use(middleware JobMiddleware) {
	s.middleware = append(s.middleware, middleware)
}

// UseFunc adds a middleware function to the stack
func (s *JobMiddlewareStack) UseFunc(fn JobMiddlewareFunc) {
	s.middleware = append(s.middleware, fn)
}

// Handle processes a job through all middleware
func (s *JobMiddlewareStack) Handle(ctx context.Context, job Job, handler JobHandler) error {
	if len(s.middleware) == 0 {
		return handler.Handle(ctx, job)
	}

	// Create a chain of middleware
	var chain JobHandler
	chain = &middlewareHandler{
		handler: handler,
		stack:   s.middleware,
		index:   0,
	}

	return chain.Handle(ctx, job)
}

// middlewareHandler implements JobHandler and manages middleware execution
type middlewareHandler struct {
	handler JobHandler
	stack   []JobMiddleware
	index   int
}

// Handle executes the middleware chain
func (h *middlewareHandler) Handle(ctx context.Context, job Job) error {
	if h.index >= len(h.stack) {
		return h.handler.Handle(ctx, job)
	}

	middleware := h.stack[h.index]
	next := &middlewareHandler{
		handler: h.handler,
		stack:   h.stack,
		index:   h.index + 1,
	}

	return middleware.Handle(ctx, job, next)
}

// Failed handles job failure through middleware
func (h *middlewareHandler) Failed(ctx context.Context, job Job, err error) error {
	return h.handler.Failed(ctx, job, err)
}

// Built-in Middleware

// LoggingMiddleware logs job execution
type LoggingMiddleware struct {
	Logger Logger
}

// Logger interface for logging
type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, err error, fields ...interface{})
}

// Handle implements JobMiddleware
func (m *LoggingMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	start := time.Now()

	if m.Logger != nil {
		m.Logger.Info("Job started",
			"job_name", job.GetName(),
			"job_queue", job.GetQueue(),
			"job_attempts", getJobAttempts(job),
		)
	}

	err := next.Handle(ctx, job)
	duration := time.Since(start)

	if err != nil {
		if m.Logger != nil {
			m.Logger.Error("Job failed", err,
				"job_name", job.GetName(),
				"job_queue", job.GetQueue(),
				"duration", duration,
				"job_attempts", getJobAttempts(job),
			)
		}
	} else {
		if m.Logger != nil {
			m.Logger.Info("Job completed",
				"job_name", job.GetName(),
				"job_queue", job.GetQueue(),
				"duration", duration,
				"job_attempts", getJobAttempts(job),
			)
		}
	}

	return err
}

// TimeoutMiddleware adds timeout to job execution
type TimeoutMiddleware struct {
	Timeout time.Duration
}

// Handle implements JobMiddleware
func (m *TimeoutMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	timeout := m.Timeout

	// Use job-specific timeout if available
	if enhancedJob, ok := job.(EnhancedJob); ok {
		if jobTimeout := enhancedJob.GetTimeout(); jobTimeout > 0 {
			timeout = jobTimeout
		}
	}

	if timeout == 0 {
		timeout = 30 * time.Second // Default timeout
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- next.Handle(timeoutCtx, job)
	}()

	select {
	case err := <-done:
		return err
	case <-timeoutCtx.Done():
		return fmt.Errorf("job timed out after %v", timeout)
	}
}

// RetryMiddleware handles job retries with exponential backoff
type RetryMiddleware struct {
	MaxRetries int
	BaseDelay  time.Duration
}

// Handle implements JobMiddleware
func (m *RetryMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	maxRetries := m.MaxRetries
	if maxRetries == 0 {
		maxRetries = job.GetMaxRetries()
	}

	baseDelay := m.BaseDelay
	if baseDelay == 0 {
		baseDelay = job.GetRetryDelay()
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := next.Handle(ctx, job)
		if err == nil {
			return nil
		}

		// Check if we should retry
		if attempt >= maxRetries || !job.ShouldRetry(attempt+1, err) {
			return err
		}

		// Calculate delay with exponential backoff
		delay := time.Duration(attempt+1) * baseDelay
		if delay > 5*time.Minute {
			delay = 5 * time.Minute // Cap at 5 minutes
		}

		// Wait before retry
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			// Continue to next attempt
		}

		// Increment attempts if job supports it
		if enhancedJob, ok := job.(EnhancedJob); ok {
			enhancedJob.IncrementAttempts()
		}
	}

	return fmt.Errorf("job failed after %d attempts", maxRetries+1)
}

// MetricsMiddleware collects job execution metrics
type MetricsMiddleware struct {
	Collector MetricsCollector
}

// MetricsCollector interface for collecting queue metrics
type MetricsCollector interface {
	// Job metrics
	IncrementJobsQueued(queueName, jobType string)
	IncrementJobsProcessed(queueName, jobType string)
	IncrementJobsFailed(queueName, jobType string)
	IncrementJobsRetried(queueName, jobType string)

	// Timing metrics
	RecordJobDuration(queueName, jobType string, duration time.Duration)
	RecordJobWaitTime(queueName, jobType string, duration time.Duration)
	RecordQueueProcessingTime(queueName string, duration time.Duration)

	// Queue size metrics
	SetQueueSize(queueName string, size int64)
	SetActiveWorkers(queueName string, count int64)
	SetFailedJobs(queueName string, count int64)

	// Throughput metrics
	RecordThroughput(queueName string, jobsPerSecond float64)

	// Error metrics
	IncrementErrors(queueName, errorType string)

	// Custom metrics
	RecordCustomMetric(name string, value float64, labels map[string]string)

	// Legacy methods for backward compatibility
	IncrementCounter(name string, tags map[string]string)
	RecordDuration(name string, duration time.Duration, tags map[string]string)
	RecordGauge(name string, value float64, tags map[string]string)
}

// Handle implements JobMiddleware
func (m *MetricsMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	if m.Collector == nil {
		return next.Handle(ctx, job)
	}

	start := time.Now()
	tags := map[string]string{
		"job_name":  job.GetName(),
		"job_queue": job.GetQueue(),
	}

	m.Collector.IncrementCounter("job.started", tags)

	err := next.Handle(ctx, job)
	duration := time.Since(start)

	m.Collector.RecordDuration("job.duration", duration, tags)

	if err != nil {
		tags["status"] = "failed"
		m.Collector.IncrementCounter("job.failed", tags)
	} else {
		tags["status"] = "completed"
		m.Collector.IncrementCounter("job.completed", tags)
	}

	return err
}

// AuthMiddleware provides authentication context for jobs
type AuthMiddleware struct {
	AuthProvider AuthProvider
}

// AuthProvider interface for authentication
type AuthProvider interface {
	GetUserContext(ctx context.Context, userID string) (context.Context, error)
}

// Handle implements JobMiddleware
func (m *AuthMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	if m.AuthProvider == nil {
		return next.Handle(ctx, job)
	}

	// Try to get user ID from job metadata
	var userID string
	if enhancedJob, ok := job.(EnhancedJob); ok {
		if metadata := enhancedJob.GetMetadata(); metadata != nil {
			if uid, exists := metadata["user_id"]; exists {
				if uidStr, ok := uid.(string); ok {
					userID = uidStr
				}
			}
		}
	}

	if userID == "" {
		return next.Handle(ctx, job)
	}

	// Get authenticated context
	authCtx, err := m.AuthProvider.GetUserContext(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user context: %w", err)
	}

	return next.Handle(authCtx, job)
}

// RateLimitMiddleware provides rate limiting for jobs
type RateLimitMiddleware struct {
	RateLimiter RateLimiter
}

// RateLimiter interface for rate limiting
type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, error)
	Wait(ctx context.Context, key string) error
	Reset(ctx context.Context, key string) error
	GetInfo(ctx context.Context, key string) (*RateLimitInfo, error)
}

// RateLimitInfo provides information about rate limit status
type RateLimitInfo struct {
	Key        string        `json:"key"`
	Limit      int           `json:"limit"`
	Remaining  int           `json:"remaining"`
	ResetTime  time.Time     `json:"reset_time"`
	RetryAfter time.Duration `json:"retry_after"`
	WindowSize time.Duration `json:"window_size"`
	Algorithm  string        `json:"algorithm"`
}

// Handle implements JobMiddleware
func (m *RateLimitMiddleware) Handle(ctx context.Context, job Job, next JobHandler) error {
	if m.RateLimiter == nil {
		return next.Handle(ctx, job)
	}

	// Create rate limit key based on job name and queue
	key := fmt.Sprintf("job:%s:%s", job.GetQueue(), job.GetName())

	// Check if we can proceed
	allowed, err := m.RateLimiter.Allow(ctx, key)
	if err != nil {
		return fmt.Errorf("rate limit check failed: %w", err)
	}

	if !allowed {
		// Wait for rate limit to allow
		if err := m.RateLimiter.Wait(ctx, key); err != nil {
			return fmt.Errorf("rate limit wait failed: %w", err)
		}
	}

	return next.Handle(ctx, job)
}

// Helper functions

// getJobAttempts safely gets job attempts
func getJobAttempts(job Job) int {
	if enhancedJob, ok := job.(EnhancedJob); ok {
		return enhancedJob.GetAttempts()
	}

	// Try to get from BaseJob
	if baseJob, ok := job.(*BaseJob); ok {
		return baseJob.Attempts
	}

	return 0
}

// MiddlewareWorker extends Worker with middleware support
type MiddlewareWorker struct {
	*Worker
	middlewareStack *JobMiddlewareStack
}

// NewMiddlewareWorker creates a new worker with middleware support
func NewMiddlewareWorker(queue Queue, queueName string) *MiddlewareWorker {
	return &MiddlewareWorker{
		Worker:          NewWorker(queue, queueName),
		middlewareStack: NewJobMiddlewareStack(),
	}
}

// Use adds middleware to the worker
func (w *MiddlewareWorker) Use(middleware JobMiddleware) {
	w.middlewareStack.Use(middleware)
}

// UseFunc adds a middleware function to the worker
func (w *MiddlewareWorker) UseFunc(fn JobMiddlewareFunc) {
	w.middlewareStack.UseFunc(fn)
}

// SetJobHandler sets the job handler with middleware support
func (w *MiddlewareWorker) SetJobHandler(handler JobHandler) *MiddlewareWorker {
	// Wrap the handler with middleware
	wrappedHandler := &middlewareJobHandler{
		handler: handler,
		stack:   w.middlewareStack,
	}
	w.Worker.SetJobHandler(wrappedHandler)
	return w
}

// middlewareJobHandler wraps a JobHandler with middleware
type middlewareJobHandler struct {
	handler JobHandler
	stack   *JobMiddlewareStack
}

// Handle processes job through middleware
func (h *middlewareJobHandler) Handle(ctx context.Context, job Job) error {
	return h.stack.Handle(ctx, job, h.handler)
}

// Failed handles job failure
func (h *middlewareJobHandler) Failed(ctx context.Context, job Job, err error) error {
	return h.handler.Failed(ctx, job, err)
}
