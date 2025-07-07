package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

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

// RateLimitConfig represents rate limit configuration
type RateLimitConfig struct {
	Limit      int           `json:"limit"`       // Number of requests allowed
	Window     time.Duration `json:"window"`      // Time window
	Algorithm  string        `json:"algorithm"`   // Rate limiting algorithm
	BurstLimit int           `json:"burst_limit"` // Burst limit for token bucket
}

// Common rate limit algorithms
const (
	AlgorithmTokenBucket   = "token_bucket"
	AlgorithmSlidingWindow = "sliding_window"
	AlgorithmFixedWindow   = "fixed_window"
)

// TokenBucketRateLimiter implements token bucket algorithm
type TokenBucketRateLimiter struct {
	buckets map[string]*tokenBucket
	mutex   sync.RWMutex
	config  RateLimitConfig
}

type tokenBucket struct {
	tokens     int
	capacity   int
	refillRate float64
	lastRefill time.Time
	mutex      sync.Mutex
}

// NewTokenBucketRateLimiter creates a new token bucket rate limiter
func NewTokenBucketRateLimiter(config RateLimitConfig) *TokenBucketRateLimiter {
	if config.Algorithm == "" {
		config.Algorithm = AlgorithmTokenBucket
	}
	if config.BurstLimit == 0 {
		config.BurstLimit = config.Limit
	}

	return &TokenBucketRateLimiter{
		buckets: make(map[string]*tokenBucket),
		config:  config,
	}
}

// Allow checks if a request is allowed
func (r *TokenBucketRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	bucket := r.getBucket(key)
	bucket.mutex.Lock()
	defer bucket.mutex.Unlock()

	// Refill tokens
	r.refillBucket(bucket)

	if bucket.tokens > 0 {
		bucket.tokens--
		return true, nil
	}

	return false, nil
}

// Wait waits until a request can be allowed
func (r *TokenBucketRateLimiter) Wait(ctx context.Context, key string) error {
	for {
		allowed, err := r.Allow(ctx, key)
		if err != nil {
			return err
		}

		if allowed {
			return nil
		}

		// Calculate wait time
		bucket := r.getBucket(key)
		waitTime := time.Duration(float64(time.Second) / bucket.refillRate)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
			// Continue loop
		}
	}
}

// Reset resets the rate limit for a key
func (r *TokenBucketRateLimiter) Reset(ctx context.Context, key string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.buckets, key)
	return nil
}

// GetInfo returns rate limit information
func (r *TokenBucketRateLimiter) GetInfo(ctx context.Context, key string) (*RateLimitInfo, error) {
	bucket := r.getBucket(key)
	bucket.mutex.Lock()
	defer bucket.mutex.Unlock()

	r.refillBucket(bucket)

	nextRefill := time.Duration(float64(time.Second) / bucket.refillRate)

	return &RateLimitInfo{
		Key:        key,
		Limit:      bucket.capacity,
		Remaining:  bucket.tokens,
		ResetTime:  bucket.lastRefill.Add(nextRefill),
		RetryAfter: nextRefill,
		WindowSize: r.config.Window,
		Algorithm:  r.config.Algorithm,
	}, nil
}

// getBucket gets or creates a token bucket for a key
func (r *TokenBucketRateLimiter) getBucket(key string) *tokenBucket {
	r.mutex.RLock()
	bucket, exists := r.buckets[key]
	r.mutex.RUnlock()

	if exists {
		return bucket
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Double-check after acquiring write lock
	if bucket, exists := r.buckets[key]; exists {
		return bucket
	}

	// Create new bucket
	refillRate := float64(r.config.Limit) / r.config.Window.Seconds()
	bucket = &tokenBucket{
		tokens:     r.config.BurstLimit,
		capacity:   r.config.BurstLimit,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}

	r.buckets[key] = bucket
	return bucket
}

// refillBucket refills tokens in the bucket
func (r *TokenBucketRateLimiter) refillBucket(bucket *tokenBucket) {
	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	tokensToAdd := int(elapsed * bucket.refillRate)

	if tokensToAdd > 0 {
		bucket.tokens += tokensToAdd
		if bucket.tokens > bucket.capacity {
			bucket.tokens = bucket.capacity
		}
		bucket.lastRefill = now
	}
}

// SlidingWindowRateLimiter implements sliding window algorithm
type SlidingWindowRateLimiter struct {
	windows map[string]*slidingWindow
	mutex   sync.RWMutex
	config  RateLimitConfig
}

type slidingWindow struct {
	requests []time.Time
	mutex    sync.Mutex
}

// NewSlidingWindowRateLimiter creates a new sliding window rate limiter
func NewSlidingWindowRateLimiter(config RateLimitConfig) *SlidingWindowRateLimiter {
	if config.Algorithm == "" {
		config.Algorithm = AlgorithmSlidingWindow
	}

	return &SlidingWindowRateLimiter{
		windows: make(map[string]*slidingWindow),
		config:  config,
	}
}

// Allow checks if a request is allowed
func (r *SlidingWindowRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	window := r.getWindow(key)
	window.mutex.Lock()
	defer window.mutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.config.Window)

	// Remove old requests
	validRequests := make([]time.Time, 0)
	for _, req := range window.requests {
		if req.After(cutoff) {
			validRequests = append(validRequests, req)
		}
	}
	window.requests = validRequests

	// Check if we can allow this request
	if len(window.requests) < r.config.Limit {
		window.requests = append(window.requests, now)
		return true, nil
	}

	return false, nil
}

// Wait waits until a request can be allowed
func (r *SlidingWindowRateLimiter) Wait(ctx context.Context, key string) error {
	for {
		allowed, err := r.Allow(ctx, key)
		if err != nil {
			return err
		}

		if allowed {
			return nil
		}

		// Calculate wait time based on oldest request
		window := r.getWindow(key)
		window.mutex.Lock()
		if len(window.requests) > 0 {
			oldestRequest := window.requests[0]
			waitTime := r.config.Window - time.Since(oldestRequest)
			window.mutex.Unlock()

			if waitTime > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(waitTime):
					// Continue loop
				}
			}
		} else {
			window.mutex.Unlock()
			// Should not happen, but just in case
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// Reset resets the rate limit for a key
func (r *SlidingWindowRateLimiter) Reset(ctx context.Context, key string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.windows, key)
	return nil
}

// GetInfo returns rate limit information
func (r *SlidingWindowRateLimiter) GetInfo(ctx context.Context, key string) (*RateLimitInfo, error) {
	window := r.getWindow(key)
	window.mutex.Lock()
	defer window.mutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.config.Window)

	// Count valid requests
	validCount := 0
	var oldestRequest time.Time
	for _, req := range window.requests {
		if req.After(cutoff) {
			validCount++
			if oldestRequest.IsZero() || req.Before(oldestRequest) {
				oldestRequest = req
			}
		}
	}

	remaining := r.config.Limit - validCount
	if remaining < 0 {
		remaining = 0
	}

	var retryAfter time.Duration
	if remaining == 0 && !oldestRequest.IsZero() {
		retryAfter = r.config.Window - time.Since(oldestRequest)
	}

	return &RateLimitInfo{
		Key:        key,
		Limit:      r.config.Limit,
		Remaining:  remaining,
		ResetTime:  oldestRequest.Add(r.config.Window),
		RetryAfter: retryAfter,
		WindowSize: r.config.Window,
		Algorithm:  r.config.Algorithm,
	}, nil
}

// getWindow gets or creates a sliding window for a key
func (r *SlidingWindowRateLimiter) getWindow(key string) *slidingWindow {
	r.mutex.RLock()
	window, exists := r.windows[key]
	r.mutex.RUnlock()

	if exists {
		return window
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Double-check after acquiring write lock
	if window, exists := r.windows[key]; exists {
		return window
	}

	// Create new window
	window = &slidingWindow{
		requests: make([]time.Time, 0),
	}

	r.windows[key] = window
	return window
}

// RedisRateLimiter implements rate limiting using Redis
type RedisRateLimiter struct {
	client *redis.Client
	config RateLimitConfig
	prefix string
}

// NewRedisRateLimiter creates a new Redis-based rate limiter
func NewRedisRateLimiter(client *redis.Client, config RateLimitConfig, prefix string) *RedisRateLimiter {
	if prefix == "" {
		prefix = "rate_limit"
	}
	if config.Algorithm == "" {
		config.Algorithm = AlgorithmFixedWindow
	}

	return &RedisRateLimiter{
		client: client,
		config: config,
		prefix: prefix,
	}
}

// Allow checks if a request is allowed using Redis
func (r *RedisRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	redisKey := r.getRedisKey(key)

	switch r.config.Algorithm {
	case AlgorithmFixedWindow:
		return r.allowFixedWindow(ctx, redisKey)
	case AlgorithmSlidingWindow:
		return r.allowSlidingWindow(ctx, redisKey)
	case AlgorithmTokenBucket:
		return r.allowTokenBucket(ctx, redisKey)
	default:
		return r.allowFixedWindow(ctx, redisKey)
	}
}

// allowFixedWindow implements fixed window algorithm in Redis
func (r *RedisRateLimiter) allowFixedWindow(ctx context.Context, key string) (bool, error) {
	now := time.Now()
	window := now.Truncate(r.config.Window)
	windowKey := fmt.Sprintf("%s:%d", key, window.Unix())

	pipe := r.client.Pipeline()
	incr := pipe.Incr(ctx, windowKey)
	pipe.Expire(ctx, windowKey, r.config.Window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("redis rate limit check failed: %w", err)
	}

	count := incr.Val()
	return count <= int64(r.config.Limit), nil
}

// allowSlidingWindow implements sliding window algorithm in Redis
func (r *RedisRateLimiter) allowSlidingWindow(ctx context.Context, key string) (bool, error) {
	now := time.Now()
	cutoff := now.Add(-r.config.Window)

	pipe := r.client.Pipeline()

	// Remove old entries
	pipe.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%.0f", float64(cutoff.UnixNano())))

	// Count current entries
	count := pipe.ZCard(ctx, key)

	// Add current request if under limit
	pipe.ZAdd(ctx, key, &redis.Z{
		Score:  float64(now.UnixNano()),
		Member: now.UnixNano(),
	})

	// Set expiration
	pipe.Expire(ctx, key, r.config.Window)

	results, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("redis sliding window check failed: %w", err)
	}

	currentCount := results[1].(*redis.IntCmd).Val()

	// If we exceeded the limit, remove the request we just added
	if currentCount > int64(r.config.Limit) {
		r.client.ZRem(ctx, key, now.UnixNano())
		return false, nil
	}

	return true, nil
}

// allowTokenBucket implements token bucket algorithm in Redis
func (r *RedisRateLimiter) allowTokenBucket(ctx context.Context, key string) (bool, error) {
	script := `
		local key = KEYS[1]
		local capacity = tonumber(ARGV[1])
		local refill_rate = tonumber(ARGV[2])
		local window = tonumber(ARGV[3])
		local now = tonumber(ARGV[4])
		
		local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
		local tokens = tonumber(bucket[1]) or capacity
		local last_refill = tonumber(bucket[2]) or now
		
		-- Calculate tokens to add
		local elapsed = (now - last_refill) / 1000000000
		local tokens_to_add = math.floor(elapsed * refill_rate)
		
		if tokens_to_add > 0 then
			tokens = math.min(capacity, tokens + tokens_to_add)
			last_refill = now
		end
		
		-- Check if we can consume a token
		if tokens > 0 then
			tokens = tokens - 1
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, window)
			return 1
		else
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, window)
			return 0
		end
	`

	refillRate := float64(r.config.Limit) / r.config.Window.Seconds()

	result, err := r.client.Eval(ctx, script, []string{key},
		r.config.BurstLimit,
		refillRate,
		int(r.config.Window.Seconds()),
		time.Now().UnixNano()).Result()

	if err != nil {
		return false, fmt.Errorf("redis token bucket check failed: %w", err)
	}

	return result.(int64) == 1, nil
}

// Wait waits until a request can be allowed
func (r *RedisRateLimiter) Wait(ctx context.Context, key string) error {
	for {
		allowed, err := r.Allow(ctx, key)
		if err != nil {
			return err
		}

		if allowed {
			return nil
		}

		// Wait based on algorithm
		var waitTime time.Duration
		switch r.config.Algorithm {
		case AlgorithmTokenBucket:
			refillRate := float64(r.config.Limit) / r.config.Window.Seconds()
			waitTime = time.Duration(float64(time.Second) / refillRate)
		default:
			waitTime = time.Second // Default wait time
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
			// Continue loop
		}
	}
}

// Reset resets the rate limit for a key
func (r *RedisRateLimiter) Reset(ctx context.Context, key string) error {
	redisKey := r.getRedisKey(key)
	return r.client.Del(ctx, redisKey).Err()
}

// GetInfo returns rate limit information
func (r *RedisRateLimiter) GetInfo(ctx context.Context, key string) (*RateLimitInfo, error) {
	redisKey := r.getRedisKey(key)

	switch r.config.Algorithm {
	case AlgorithmFixedWindow:
		return r.getFixedWindowInfo(ctx, redisKey, key)
	case AlgorithmSlidingWindow:
		return r.getSlidingWindowInfo(ctx, redisKey, key)
	case AlgorithmTokenBucket:
		return r.getTokenBucketInfo(ctx, redisKey, key)
	default:
		return r.getFixedWindowInfo(ctx, redisKey, key)
	}
}

// getFixedWindowInfo gets info for fixed window algorithm
func (r *RedisRateLimiter) getFixedWindowInfo(ctx context.Context, redisKey, key string) (*RateLimitInfo, error) {
	now := time.Now()
	window := now.Truncate(r.config.Window)
	windowKey := fmt.Sprintf("%s:%d", redisKey, window.Unix())

	count, err := r.client.Get(ctx, windowKey).Int()
	if err != nil && err != redis.Nil {
		return nil, err
	}

	remaining := r.config.Limit - count
	if remaining < 0 {
		remaining = 0
	}

	resetTime := window.Add(r.config.Window)
	retryAfter := time.Until(resetTime)
	if retryAfter < 0 {
		retryAfter = 0
	}

	return &RateLimitInfo{
		Key:        key,
		Limit:      r.config.Limit,
		Remaining:  remaining,
		ResetTime:  resetTime,
		RetryAfter: retryAfter,
		WindowSize: r.config.Window,
		Algorithm:  r.config.Algorithm,
	}, nil
}

// getSlidingWindowInfo gets info for sliding window algorithm
func (r *RedisRateLimiter) getSlidingWindowInfo(ctx context.Context, redisKey, key string) (*RateLimitInfo, error) {
	now := time.Now()
	cutoff := now.Add(-r.config.Window)

	count, err := r.client.ZCount(ctx, redisKey, fmt.Sprintf("%.0f", float64(cutoff.UnixNano())), "+inf").Result()
	if err != nil {
		return nil, err
	}

	remaining := r.config.Limit - int(count)
	if remaining < 0 {
		remaining = 0
	}

	// Get oldest entry for retry calculation
	var retryAfter time.Duration
	if remaining == 0 {
		oldest, err := r.client.ZRange(ctx, redisKey, 0, 0).Result()
		if err == nil && len(oldest) > 0 {
			// Parse timestamp from member
			if oldestTime, err := time.Parse("2006-01-02T15:04:05.999999999Z07:00", oldest[0]); err == nil {
				retryAfter = r.config.Window - time.Since(oldestTime)
				if retryAfter < 0 {
					retryAfter = 0
				}
			}
		}
	}

	return &RateLimitInfo{
		Key:        key,
		Limit:      r.config.Limit,
		Remaining:  remaining,
		ResetTime:  now.Add(retryAfter),
		RetryAfter: retryAfter,
		WindowSize: r.config.Window,
		Algorithm:  r.config.Algorithm,
	}, nil
}

// getTokenBucketInfo gets info for token bucket algorithm
func (r *RedisRateLimiter) getTokenBucketInfo(ctx context.Context, redisKey, key string) (*RateLimitInfo, error) {
	bucket, err := r.client.HMGet(ctx, redisKey, "tokens", "last_refill").Result()
	if err != nil {
		return nil, err
	}

	tokens := r.config.BurstLimit
	if bucket[0] != nil {
		if t, ok := bucket[0].(string); ok {
			if parsed, err := time.Parse(time.RFC3339Nano, t); err == nil {
				tokens = int(parsed.Unix()) // This is a simplified parsing
			}
		}
	}

	refillRate := float64(r.config.Limit) / r.config.Window.Seconds()
	nextRefill := time.Duration(float64(time.Second) / refillRate)

	return &RateLimitInfo{
		Key:        key,
		Limit:      r.config.BurstLimit,
		Remaining:  tokens,
		ResetTime:  time.Now().Add(nextRefill),
		RetryAfter: nextRefill,
		WindowSize: r.config.Window,
		Algorithm:  r.config.Algorithm,
	}, nil
}

// getRedisKey generates the Redis key for rate limiting
func (r *RedisRateLimiter) getRedisKey(key string) string {
	return fmt.Sprintf("%s:%s", r.prefix, key)
}

// JobRateLimitManager manages rate limits for jobs
type JobRateLimitManager struct {
	limiters map[string]RateLimiter
	configs  map[string]RateLimitConfig
	mutex    sync.RWMutex
}

// NewJobRateLimitManager creates a new job rate limit manager
func NewJobRateLimitManager() *JobRateLimitManager {
	return &JobRateLimitManager{
		limiters: make(map[string]RateLimiter),
		configs:  make(map[string]RateLimitConfig),
	}
}

// AddRateLimit adds a rate limit for a specific scope
func (m *JobRateLimitManager) AddRateLimit(scope string, config RateLimitConfig, limiter RateLimiter) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.configs[scope] = config
	m.limiters[scope] = limiter
}

// CheckRateLimit checks rate limits for a job
func (m *JobRateLimitManager) CheckRateLimit(ctx context.Context, job Job) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Check different scopes in order of specificity
	scopes := []string{
		fmt.Sprintf("job:%s:%s", job.GetQueue(), job.GetName()), // Specific job type in queue
		fmt.Sprintf("job:%s", job.GetName()),                    // Specific job type globally
		fmt.Sprintf("queue:%s", job.GetQueue()),                 // Queue-wide limit
		"global",                                                // Global limit
	}

	for _, scope := range scopes {
		if limiter, exists := m.limiters[scope]; exists {
			allowed, err := limiter.Allow(ctx, scope)
			if err != nil {
				return fmt.Errorf("rate limit check failed for scope %s: %w", scope, err)
			}

			if !allowed {
				return NewRateLimitExceededError(scope, m.configs[scope])
			}
		}
	}

	return nil
}

// WaitForRateLimit waits for rate limits to allow processing
func (m *JobRateLimitManager) WaitForRateLimit(ctx context.Context, job Job) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Check different scopes in order of specificity
	scopes := []string{
		fmt.Sprintf("job:%s:%s", job.GetQueue(), job.GetName()),
		fmt.Sprintf("job:%s", job.GetName()),
		fmt.Sprintf("queue:%s", job.GetQueue()),
		"global",
	}

	for _, scope := range scopes {
		if limiter, exists := m.limiters[scope]; exists {
			if err := limiter.Wait(ctx, scope); err != nil {
				return fmt.Errorf("rate limit wait failed for scope %s: %w", scope, err)
			}
		}
	}

	return nil
}

// RateLimitExceededError represents a rate limit exceeded error
type RateLimitExceededError struct {
	Scope  string
	Config RateLimitConfig
}

// NewRateLimitExceededError creates a new rate limit exceeded error
func NewRateLimitExceededError(scope string, config RateLimitConfig) *RateLimitExceededError {
	return &RateLimitExceededError{
		Scope:  scope,
		Config: config,
	}
}

// Error implements the error interface
func (e *RateLimitExceededError) Error() string {
	return fmt.Sprintf("rate limit exceeded for scope '%s': %d requests per %v",
		e.Scope, e.Config.Limit, e.Config.Window)
}

// RateLimitedQueue wraps a queue with rate limiting
type RateLimitedQueue struct {
	Queue
	rateLimitManager *JobRateLimitManager
}

// NewRateLimitedQueue creates a new rate-limited queue
func NewRateLimitedQueue(queue Queue, rateLimitManager *JobRateLimitManager) *RateLimitedQueue {
	return &RateLimitedQueue{
		Queue:            queue,
		rateLimitManager: rateLimitManager,
	}
}

// Pop pops a job from the queue with rate limiting
func (q *RateLimitedQueue) Pop(ctx context.Context, queue string) (Job, error) {
	job, err := q.Queue.Pop(ctx, queue)
	if err != nil {
		return nil, err
	}

	if job == nil {
		return nil, nil
	}

	// Check rate limits
	if err := q.rateLimitManager.CheckRateLimit(ctx, job); err != nil {
		// Rate limit exceeded, put job back or delay it
		// For now, we'll just return the error
		return nil, err
	}

	return job, nil
}

// RateLimitedWorker extends Worker with rate limiting
type RateLimitedWorker struct {
	*Worker
	rateLimitManager *JobRateLimitManager
}

// NewRateLimitedWorker creates a new rate-limited worker
func NewRateLimitedWorker(queue Queue, queueName string, rateLimitManager *JobRateLimitManager) *RateLimitedWorker {
	return &RateLimitedWorker{
		Worker:           NewWorker(queue, queueName),
		rateLimitManager: rateLimitManager,
	}
}

// processJob processes a single job with rate limiting
func (w *RateLimitedWorker) processJob(ctx context.Context) error {
	// Pop job from queue
	job, err := w.queue.Pop(ctx, w.queueName)
	if err != nil {
		return err
	}

	if job == nil {
		time.Sleep(w.sleep)
		return nil // No job available
	}

	// Wait for rate limits to allow processing
	if err := w.rateLimitManager.WaitForRateLimit(ctx, job); err != nil {
		// Put job back or handle rate limit error
		return fmt.Errorf("rate limit wait failed: %w", err)
	}

	// Create timeout context for job processing
	jobCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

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
