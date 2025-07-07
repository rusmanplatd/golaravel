package notifications

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// BatchedNotification represents a notification that can be batched
type BatchedNotification struct {
	ID           string                 `json:"id"`
	Notification channels.Notification  `json:"notification"`
	Recipient    channels.Recipient     `json:"recipient"`
	Channels     []string               `json:"channels"`
	Priority     int                    `json:"priority"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
}

// NotificationBatch represents a batch of notifications
type NotificationBatch struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Notifications []*BatchedNotification `json:"notifications"`
	Status        BatchStatus            `json:"status"`
	Progress      BatchProgress          `json:"progress"`
	Options       BatchOptions           `json:"options"`
	CreatedAt     time.Time              `json:"created_at"`
	StartedAt     *time.Time             `json:"started_at,omitempty"`
	FinishedAt    *time.Time             `json:"finished_at,omitempty"`
	FailedAt      *time.Time             `json:"failed_at,omitempty"`
	CancelledAt   *time.Time             `json:"cancelled_at,omitempty"`
	mu            sync.RWMutex           `json:"-"`
}

// BatchStatus represents the status of a notification batch
type BatchStatus string

const (
	BatchStatusPending   BatchStatus = "pending"
	BatchStatusRunning   BatchStatus = "running"
	BatchStatusCompleted BatchStatus = "completed"
	BatchStatusFailed    BatchStatus = "failed"
	BatchStatusCancelled BatchStatus = "cancelled"
)

// BatchProgress tracks the progress of a batch
type BatchProgress struct {
	Total      int `json:"total"`
	Processed  int `json:"processed"`
	Successful int `json:"successful"`
	Failed     int `json:"failed"`
	Cancelled  int `json:"cancelled"`
}

// BatchOptions configures batch behavior
type BatchOptions struct {
	AllowFailures     bool          `json:"allow_failures"`     // Continue on individual failures
	MaxConcurrency    int           `json:"max_concurrency"`    // Max concurrent notifications
	RateLimit         *RateLimit    `json:"rate_limit"`         // Rate limiting configuration
	RetryFailures     bool          `json:"retry_failures"`     // Retry failed notifications
	MaxRetries        int           `json:"max_retries"`        // Max retry attempts
	RetryDelay        time.Duration `json:"retry_delay"`        // Delay between retries
	Timeout           time.Duration `json:"timeout"`            // Overall batch timeout
	NotificationDelay time.Duration `json:"notification_delay"` // Delay between notifications
}

// RateLimit defines rate limiting parameters
type RateLimit struct {
	MaxPerSecond int           `json:"max_per_second"`
	MaxPerMinute int           `json:"max_per_minute"`
	MaxPerHour   int           `json:"max_per_hour"`
	MaxPerDay    int           `json:"max_per_day"`
	Window       time.Duration `json:"window"`
}

// BatchManager manages notification batches
type BatchManager struct {
	batches   map[string]*NotificationBatch
	manager   *NotificationManager
	logger    logger.Logger
	mu        sync.RWMutex
	limiter   *RateLimiter
	semaphore chan struct{} // For concurrency control
}

// NewBatchManager creates a new batch manager
func NewBatchManager(manager *NotificationManager, logger logger.Logger, maxConcurrency int) *BatchManager {
	return &BatchManager{
		batches:   make(map[string]*NotificationBatch),
		manager:   manager,
		logger:    logger,
		limiter:   NewRateLimiter(),
		semaphore: make(chan struct{}, maxConcurrency),
	}
}

// CreateBatch creates a new notification batch
func (bm *BatchManager) CreateBatch(name string, options BatchOptions) *NotificationBatch {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	batchID := generateBatchID()
	batch := &NotificationBatch{
		ID:            batchID,
		Name:          name,
		Notifications: make([]*BatchedNotification, 0),
		Status:        BatchStatusPending,
		Progress:      BatchProgress{},
		Options:       options,
		CreatedAt:     time.Now(),
	}

	bm.batches[batchID] = batch
	return batch
}

// AddToBatch adds a notification to a batch
func (bm *BatchManager) AddToBatch(batchID string, notification channels.Notification, recipient channels.Recipient, channels []string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	batch, exists := bm.batches[batchID]
	if !exists {
		return fmt.Errorf("batch %s not found", batchID)
	}

	if batch.Status != BatchStatusPending {
		return fmt.Errorf("cannot add to batch %s with status %s", batchID, batch.Status)
	}

	batchedNotification := &BatchedNotification{
		ID:           generateNotificationID(),
		Notification: notification,
		Recipient:    recipient,
		Channels:     channels,
		Priority:     notification.GetPriority(),
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now(),
	}

	batch.Notifications = append(batch.Notifications, batchedNotification)
	batch.Progress.Total = len(batch.Notifications)

	return nil
}

// ExecuteBatch executes a notification batch
func (bm *BatchManager) ExecuteBatch(ctx context.Context, batchID string) error {
	bm.mu.Lock()
	batch, exists := bm.batches[batchID]
	if !exists {
		bm.mu.Unlock()
		return fmt.Errorf("batch %s not found", batchID)
	}

	if batch.Status != BatchStatusPending {
		bm.mu.Unlock()
		return fmt.Errorf("batch %s is not in pending status", batchID)
	}

	// Mark batch as running
	batch.Status = BatchStatusRunning
	now := time.Now()
	batch.StartedAt = &now
	bm.mu.Unlock()

	// Set up timeout context
	batchCtx := ctx
	if batch.Options.Timeout > 0 {
		var cancel context.CancelFunc
		batchCtx, cancel = context.WithTimeout(ctx, batch.Options.Timeout)
		defer cancel()
	}

	// Execute notifications
	err := bm.executeBatchNotifications(batchCtx, batch)

	// Update batch status
	bm.mu.Lock()
	defer bm.mu.Unlock()

	finishedAt := time.Now()
	batch.FinishedAt = &finishedAt

	if err != nil {
		batch.Status = BatchStatusFailed
		batch.FailedAt = &finishedAt
		bm.logger.Error("Batch execution failed",
			logger.String("batch_id", batchID),
			logger.ErrorField(err))
	} else {
		batch.Status = BatchStatusCompleted
		bm.logger.Info("Batch execution completed",
			logger.String("batch_id", batchID),
			logger.Int("total", batch.Progress.Total),
			logger.Int("successful", batch.Progress.Successful),
			logger.Int("failed", batch.Progress.Failed))
	}

	return err
}

// executeBatchNotifications executes all notifications in a batch
func (bm *BatchManager) executeBatchNotifications(ctx context.Context, batch *NotificationBatch) error {
	var wg sync.WaitGroup
	errors := make(chan error, len(batch.Notifications))

	for _, batchedNotification := range batch.Notifications {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Apply rate limiting
		if batch.Options.RateLimit != nil {
			if err := bm.limiter.Wait(ctx, batch.Options.RateLimit); err != nil {
				return fmt.Errorf("rate limit error: %w", err)
			}
		}

		// Apply notification delay
		if batch.Options.NotificationDelay > 0 {
			time.Sleep(batch.Options.NotificationDelay)
		}

		// Acquire semaphore for concurrency control
		bm.semaphore <- struct{}{}

		wg.Add(1)
		go func(bn *BatchedNotification) {
			defer wg.Done()
			defer func() { <-bm.semaphore }()

			err := bm.executeBatchedNotification(ctx, batch, bn)
			if err != nil {
				errors <- err
			}
		}(batchedNotification)
	}

	wg.Wait()
	close(errors)

	// Collect errors
	var combinedErrors []error
	for err := range errors {
		combinedErrors = append(combinedErrors, err)
	}

	// Check if we should fail the entire batch
	if len(combinedErrors) > 0 && !batch.Options.AllowFailures {
		return fmt.Errorf("batch failed with %d errors", len(combinedErrors))
	}

	return nil
}

// executeBatchedNotification executes a single batched notification
func (bm *BatchManager) executeBatchedNotification(ctx context.Context, batch *NotificationBatch, bn *BatchedNotification) error {
	var lastErr error
	maxRetries := 1

	if batch.Options.RetryFailures {
		maxRetries = batch.Options.MaxRetries
		if maxRetries <= 0 {
			maxRetries = 3
		}
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if attempt > 1 && batch.Options.RetryDelay > 0 {
			time.Sleep(batch.Options.RetryDelay)
		}

		var err error
		if len(bn.Channels) > 0 {
			err = bm.manager.SendVia(ctx, bn.Notification, bn.Recipient, bn.Channels)
		} else {
			err = bm.manager.Send(ctx, bn.Notification, bn.Recipient)
		}

		if err == nil {
			// Success
			batch.mu.Lock()
			batch.Progress.Processed++
			batch.Progress.Successful++
			batch.mu.Unlock()

			bm.logger.Debug("Batched notification sent successfully",
				logger.String("batch_id", batch.ID),
				logger.String("notification_id", bn.ID),
				logger.String("recipient_id", bn.Recipient.GetID()))
			return nil
		}

		lastErr = err
		bm.logger.Debug("Batched notification failed",
			logger.String("batch_id", batch.ID),
			logger.String("notification_id", bn.ID),
			logger.String("recipient_id", bn.Recipient.GetID()),
			logger.Int("attempt", attempt),
			logger.ErrorField(err))
	}

	// All attempts failed
	batch.mu.Lock()
	batch.Progress.Processed++
	batch.Progress.Failed++
	batch.mu.Unlock()

	return fmt.Errorf("notification %s failed after %d attempts: %w", bn.ID, maxRetries, lastErr)
}

// GetBatch retrieves a batch by ID
func (bm *BatchManager) GetBatch(batchID string) (*NotificationBatch, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	batch, exists := bm.batches[batchID]
	if !exists {
		return nil, fmt.Errorf("batch %s not found", batchID)
	}

	return batch, nil
}

// CancelBatch cancels a running batch
func (bm *BatchManager) CancelBatch(batchID string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	batch, exists := bm.batches[batchID]
	if !exists {
		return fmt.Errorf("batch %s not found", batchID)
	}

	if batch.Status != BatchStatusRunning {
		return fmt.Errorf("cannot cancel batch %s with status %s", batchID, batch.Status)
	}

	batch.Status = BatchStatusCancelled
	now := time.Now()
	batch.CancelledAt = &now

	return nil
}

// ListBatches returns all batches
func (bm *BatchManager) ListBatches() []*NotificationBatch {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	batches := make([]*NotificationBatch, 0, len(bm.batches))
	for _, batch := range bm.batches {
		batches = append(batches, batch)
	}

	return batches
}

// CleanupBatches removes old completed batches
func (bm *BatchManager) CleanupBatches(olderThan time.Duration) int {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	cutoff := time.Now().Add(-olderThan)
	removed := 0

	for batchID, batch := range bm.batches {
		if batch.Status == BatchStatusCompleted || batch.Status == BatchStatusFailed {
			if batch.CreatedAt.Before(cutoff) {
				delete(bm.batches, batchID)
				removed++
			}
		}
	}

	return removed
}

// RateLimiter implements rate limiting for notifications
type RateLimiter struct {
	counters map[string]*RateCounter
	mu       sync.RWMutex
}

// RateCounter tracks rate limiting counters
type RateCounter struct {
	Count     int           `json:"count"`
	ResetTime time.Time     `json:"reset_time"`
	Window    time.Duration `json:"window"`
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		counters: make(map[string]*RateCounter),
	}
}

// Wait waits if rate limit is exceeded
func (rl *RateLimiter) Wait(ctx context.Context, limit *RateLimit) error {
	if limit == nil {
		return nil
	}

	// Check each rate limit
	checks := []struct {
		max    int
		window time.Duration
		key    string
	}{
		{limit.MaxPerSecond, time.Second, "second"},
		{limit.MaxPerMinute, time.Minute, "minute"},
		{limit.MaxPerHour, time.Hour, "hour"},
		{limit.MaxPerDay, 24 * time.Hour, "day"},
	}

	for _, check := range checks {
		if check.max <= 0 {
			continue
		}

		if err := rl.checkAndWait(ctx, check.key, check.max, check.window); err != nil {
			return err
		}
	}

	return nil
}

// checkAndWait checks a specific rate limit and waits if necessary
func (rl *RateLimiter) checkAndWait(ctx context.Context, key string, max int, window time.Duration) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	counter, exists := rl.counters[key]

	if !exists || now.After(counter.ResetTime) {
		// Create new counter or reset expired counter
		rl.counters[key] = &RateCounter{
			Count:     1,
			ResetTime: now.Add(window),
			Window:    window,
		}
		return nil
	}

	if counter.Count >= max {
		// Rate limit exceeded, calculate wait time
		waitTime := counter.ResetTime.Sub(now)
		if waitTime > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(waitTime):
				// Reset counter after waiting
				rl.counters[key] = &RateCounter{
					Count:     1,
					ResetTime: time.Now().Add(window),
					Window:    window,
				}
				return nil
			}
		}
	}

	// Increment counter
	counter.Count++
	return nil
}

// BatchBuilder helps build notification batches
type BatchBuilder struct {
	manager *BatchManager
	batch   *NotificationBatch
}

// NewBatchBuilder creates a new batch builder
func (bm *BatchManager) NewBuilder(name string) *BatchBuilder {
	options := BatchOptions{
		AllowFailures:     true,
		MaxConcurrency:    10,
		RetryFailures:     true,
		MaxRetries:        3,
		RetryDelay:        time.Second,
		NotificationDelay: 100 * time.Millisecond,
	}

	batch := bm.CreateBatch(name, options)

	return &BatchBuilder{
		manager: bm,
		batch:   batch,
	}
}

// WithOptions sets batch options
func (bb *BatchBuilder) WithOptions(options BatchOptions) *BatchBuilder {
	bb.batch.Options = options
	return bb
}

// WithRateLimit sets rate limiting
func (bb *BatchBuilder) WithRateLimit(limit *RateLimit) *BatchBuilder {
	bb.batch.Options.RateLimit = limit
	return bb
}

// WithConcurrency sets max concurrency
func (bb *BatchBuilder) WithConcurrency(max int) *BatchBuilder {
	bb.batch.Options.MaxConcurrency = max
	return bb
}

// WithRetries sets retry configuration
func (bb *BatchBuilder) WithRetries(maxRetries int, delay time.Duration) *BatchBuilder {
	bb.batch.Options.RetryFailures = true
	bb.batch.Options.MaxRetries = maxRetries
	bb.batch.Options.RetryDelay = delay
	return bb
}

// Add adds a notification to the batch
func (bb *BatchBuilder) Add(notification channels.Notification, recipient channels.Recipient, channels []string) *BatchBuilder {
	bb.manager.AddToBatch(bb.batch.ID, notification, recipient, channels)
	return bb
}

// AddMany adds multiple notifications to the batch
func (bb *BatchBuilder) AddMany(notifications []channels.Notification, recipients []channels.Recipient, channels []string) *BatchBuilder {
	for i, notification := range notifications {
		if i < len(recipients) {
			bb.manager.AddToBatch(bb.batch.ID, notification, recipients[i], channels)
		}
	}
	return bb
}

// Execute executes the batch
func (bb *BatchBuilder) Execute(ctx context.Context) error {
	return bb.manager.ExecuteBatch(ctx, bb.batch.ID)
}

// GetBatch returns the batch
func (bb *BatchBuilder) GetBatch() *NotificationBatch {
	return bb.batch
}

// Helper functions

// generateBatchID generates a unique batch ID
func generateBatchID() string {
	return fmt.Sprintf("batch_%d", time.Now().UnixNano())
}

// DefaultRateLimit returns a sensible default rate limit
func DefaultRateLimit() *RateLimit {
	return &RateLimit{
		MaxPerSecond: 10,
		MaxPerMinute: 100,
		MaxPerHour:   1000,
		MaxPerDay:    10000,
		Window:       time.Minute,
	}
}

// StrictRateLimit returns a strict rate limit for sensitive notifications
func StrictRateLimit() *RateLimit {
	return &RateLimit{
		MaxPerSecond: 1,
		MaxPerMinute: 10,
		MaxPerHour:   100,
		MaxPerDay:    1000,
		Window:       time.Minute,
	}
}

// GetProgress returns the current progress of a batch
func (batch *NotificationBatch) GetProgress() BatchProgress {
	batch.mu.RLock()
	defer batch.mu.RUnlock()
	return batch.Progress
}

// GetProgressPercentage returns the progress as a percentage
func (batch *NotificationBatch) GetProgressPercentage() float64 {
	batch.mu.RLock()
	defer batch.mu.RUnlock()

	if batch.Progress.Total == 0 {
		return 0
	}

	return float64(batch.Progress.Processed) / float64(batch.Progress.Total) * 100
}

// IsCompleted checks if the batch is completed
func (batch *NotificationBatch) IsCompleted() bool {
	batch.mu.RLock()
	defer batch.mu.RUnlock()
	return batch.Status == BatchStatusCompleted
}

// IsFailed checks if the batch has failed
func (batch *NotificationBatch) IsFailed() bool {
	batch.mu.RLock()
	defer batch.mu.RUnlock()
	return batch.Status == BatchStatusFailed
}

// IsRunning checks if the batch is currently running
func (batch *NotificationBatch) IsRunning() bool {
	batch.mu.RLock()
	defer batch.mu.RUnlock()
	return batch.Status == BatchStatusRunning
}
