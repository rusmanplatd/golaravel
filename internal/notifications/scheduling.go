package notifications

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// ScheduledNotification represents a notification that is scheduled to be sent
type ScheduledNotification struct {
	ID           string                 `json:"id"`
	Notification channels.Notification  `json:"notification"`
	Recipient    channels.Recipient     `json:"recipient"`
	Channels     []string               `json:"channels"`
	ScheduledAt  time.Time              `json:"scheduled_at"`
	CreatedAt    time.Time              `json:"created_at"`
	Status       ScheduleStatus         `json:"status"`
	Attempts     int                    `json:"attempts"`
	LastError    string                 `json:"last_error,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// ScheduleStatus represents the status of a scheduled notification
type ScheduleStatus string

const (
	ScheduleStatusPending   ScheduleStatus = "pending"
	ScheduleStatusProcessed ScheduleStatus = "processed"
	ScheduleStatusFailed    ScheduleStatus = "failed"
	ScheduleStatusCancelled ScheduleStatus = "cancelled"
)

// NotificationScheduler handles scheduling and delayed sending of notifications
type NotificationScheduler struct {
	storage          ScheduleStorage
	manager          NotificationManagerInterface
	queue            queue.Queue
	logger           logger.Logger
	workers          int
	pollInterval     time.Duration
	maxRetries       int
	retryDelay       time.Duration
	running          bool
	stopChan         chan struct{}
	mu               sync.RWMutex
	processingTicker *time.Ticker
}

// ScheduleStorage interface for persisting scheduled notifications
type ScheduleStorage interface {
	Store(ctx context.Context, scheduled *ScheduledNotification) error
	Get(ctx context.Context, id string) (*ScheduledNotification, error)
	GetPending(ctx context.Context, before time.Time, limit int) ([]*ScheduledNotification, error)
	Update(ctx context.Context, scheduled *ScheduledNotification) error
	Delete(ctx context.Context, id string) error
	GetByRecipient(ctx context.Context, recipientID string) ([]*ScheduledNotification, error)
	GetByType(ctx context.Context, notificationType string) ([]*ScheduledNotification, error)
	Cleanup(ctx context.Context, before time.Time) error
}

// NotificationManagerInterface defines the interface for notification managers
type NotificationManagerInterface interface {
	SendVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error
}

// NewNotificationScheduler creates a new notification scheduler
func NewNotificationScheduler(storage ScheduleStorage, manager NotificationManagerInterface, queue queue.Queue, logger logger.Logger) *NotificationScheduler {
	return &NotificationScheduler{
		storage:      storage,
		manager:      manager,
		queue:        queue,
		logger:       logger,
		workers:      5,
		pollInterval: 30 * time.Second,
		maxRetries:   3,
		retryDelay:   5 * time.Minute,
		stopChan:     make(chan struct{}),
	}
}

// SetWorkers sets the number of worker goroutines
func (ns *NotificationScheduler) SetWorkers(workers int) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.workers = workers
}

// SetPollInterval sets the polling interval for checking scheduled notifications
func (ns *NotificationScheduler) SetPollInterval(interval time.Duration) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.pollInterval = interval
}

// SetMaxRetries sets the maximum number of retry attempts
func (ns *NotificationScheduler) SetMaxRetries(maxRetries int) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.maxRetries = maxRetries
}

// SetRetryDelay sets the delay between retry attempts
func (ns *NotificationScheduler) SetRetryDelay(delay time.Duration) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.retryDelay = delay
}

// Schedule schedules a notification to be sent at a specific time
func (ns *NotificationScheduler) Schedule(ctx context.Context, notification channels.Notification, recipient channels.Recipient, scheduledAt time.Time) (*ScheduledNotification, error) {
	return ns.ScheduleVia(ctx, notification, recipient, []string{}, scheduledAt)
}

// ScheduleVia schedules a notification to be sent via specific channels at a specific time
func (ns *NotificationScheduler) ScheduleVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string, scheduledAt time.Time) (*ScheduledNotification, error) {
	scheduled := &ScheduledNotification{
		ID:           fmt.Sprintf("scheduled_%d_%s", time.Now().UnixNano(), notification.GetID()),
		Notification: notification,
		Recipient:    recipient,
		Channels:     channelNames,
		ScheduledAt:  scheduledAt,
		CreatedAt:    time.Now(),
		Status:       ScheduleStatusPending,
		Attempts:     0,
		Metadata:     make(map[string]interface{}),
	}

	// Add context metadata
	if userID := ctx.Value("user_id"); userID != nil {
		scheduled.Metadata["user_id"] = userID
	}
	if locale := ctx.Value("locale"); locale != nil {
		scheduled.Metadata["locale"] = locale
	}

	if err := ns.storage.Store(ctx, scheduled); err != nil {
		ns.logger.Error("Failed to store scheduled notification",
			logger.String("scheduled_id", scheduled.ID),
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()),
			logger.ErrorField(err))
		return nil, err
	}

	ns.logger.Info("Notification scheduled",
		logger.String("scheduled_id", scheduled.ID),
		logger.String("notification_id", notification.GetID()),
		logger.String("recipient_id", recipient.GetID()),
		logger.Time("scheduled_at", scheduledAt))

	return scheduled, nil
}

// ScheduleIn schedules a notification to be sent after a specific duration
func (ns *NotificationScheduler) ScheduleIn(ctx context.Context, notification channels.Notification, recipient channels.Recipient, duration time.Duration) (*ScheduledNotification, error) {
	return ns.Schedule(ctx, notification, recipient, time.Now().Add(duration))
}

// ScheduleInVia schedules a notification to be sent via specific channels after a specific duration
func (ns *NotificationScheduler) ScheduleInVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string, duration time.Duration) (*ScheduledNotification, error) {
	return ns.ScheduleVia(ctx, notification, recipient, channelNames, time.Now().Add(duration))
}

// Cancel cancels a scheduled notification
func (ns *NotificationScheduler) Cancel(ctx context.Context, scheduledID string) error {
	scheduled, err := ns.storage.Get(ctx, scheduledID)
	if err != nil {
		return err
	}

	if scheduled.Status != ScheduleStatusPending {
		return fmt.Errorf("cannot cancel notification with status: %s", scheduled.Status)
	}

	scheduled.Status = ScheduleStatusCancelled
	if err := ns.storage.Update(ctx, scheduled); err != nil {
		return err
	}

	ns.logger.Info("Scheduled notification cancelled",
		logger.String("scheduled_id", scheduledID))

	return nil
}

// Reschedule reschedules a notification to a new time
func (ns *NotificationScheduler) Reschedule(ctx context.Context, scheduledID string, newScheduledAt time.Time) error {
	scheduled, err := ns.storage.Get(ctx, scheduledID)
	if err != nil {
		return err
	}

	if scheduled.Status != ScheduleStatusPending {
		return fmt.Errorf("cannot reschedule notification with status: %s", scheduled.Status)
	}

	scheduled.ScheduledAt = newScheduledAt
	if err := ns.storage.Update(ctx, scheduled); err != nil {
		return err
	}

	ns.logger.Info("Scheduled notification rescheduled",
		logger.String("scheduled_id", scheduledID),
		logger.Time("new_scheduled_at", newScheduledAt))

	return nil
}

// GetScheduled returns a scheduled notification by ID
func (ns *NotificationScheduler) GetScheduled(ctx context.Context, scheduledID string) (*ScheduledNotification, error) {
	return ns.storage.Get(ctx, scheduledID)
}

// GetScheduledForRecipient returns all scheduled notifications for a recipient
func (ns *NotificationScheduler) GetScheduledForRecipient(ctx context.Context, recipientID string) ([]*ScheduledNotification, error) {
	return ns.storage.GetByRecipient(ctx, recipientID)
}

// GetScheduledByType returns all scheduled notifications of a specific type
func (ns *NotificationScheduler) GetScheduledByType(ctx context.Context, notificationType string) ([]*ScheduledNotification, error) {
	return ns.storage.GetByType(ctx, notificationType)
}

// Start starts the notification scheduler
func (ns *NotificationScheduler) Start(ctx context.Context) error {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	if ns.running {
		return fmt.Errorf("scheduler is already running")
	}

	ns.running = true
	ns.processingTicker = time.NewTicker(ns.pollInterval)

	ns.logger.Info("Starting notification scheduler",
		logger.Int("workers", ns.workers),
		logger.Duration("poll_interval", ns.pollInterval))

	// Start worker goroutines
	for i := 0; i < ns.workers; i++ {
		go ns.worker(ctx, i)
	}

	// Start the main processing loop
	go ns.processLoop(ctx)

	return nil
}

// Stop stops the notification scheduler
func (ns *NotificationScheduler) Stop() error {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	if !ns.running {
		return fmt.Errorf("scheduler is not running")
	}

	ns.running = false
	close(ns.stopChan)

	if ns.processingTicker != nil {
		ns.processingTicker.Stop()
	}

	ns.logger.Info("Notification scheduler stopped")

	return nil
}

// IsRunning returns whether the scheduler is running
func (ns *NotificationScheduler) IsRunning() bool {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	return ns.running
}

// processLoop is the main processing loop that polls for scheduled notifications
func (ns *NotificationScheduler) processLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ns.stopChan:
			return
		case <-ns.processingTicker.C:
			ns.processScheduledNotifications(ctx)
		}
	}
}

// processScheduledNotifications processes scheduled notifications that are due
func (ns *NotificationScheduler) processScheduledNotifications(ctx context.Context) {
	// Get notifications that are due for processing
	scheduled, err := ns.storage.GetPending(ctx, time.Now(), 100)
	if err != nil {
		ns.logger.Error("Failed to get pending scheduled notifications", logger.ErrorField(err))
		return
	}

	if len(scheduled) == 0 {
		return
	}

	ns.logger.Debug("Processing scheduled notifications",
		logger.Int("count", len(scheduled)))

	// Process each scheduled notification
	for _, s := range scheduled {
		select {
		case <-ctx.Done():
			return
		case <-ns.stopChan:
			return
		default:
			if err := ns.processScheduledNotification(ctx, s); err != nil {
				ns.logger.Error("Failed to process scheduled notification",
					logger.String("scheduled_id", s.ID),
					logger.ErrorField(err))
			}
		}
	}
}

// processScheduledNotification processes a single scheduled notification
func (ns *NotificationScheduler) processScheduledNotification(ctx context.Context, scheduled *ScheduledNotification) error {
	// Check if notification is still pending
	if scheduled.Status != ScheduleStatusPending {
		return nil
	}

	// Create context with metadata
	notificationCtx := ctx
	for key, value := range scheduled.Metadata {
		notificationCtx = context.WithValue(notificationCtx, key, value)
	}

	// Try to send the notification
	var err error
	if len(scheduled.Channels) > 0 {
		err = ns.manager.SendVia(notificationCtx, scheduled.Notification, scheduled.Recipient, scheduled.Channels)
	} else {
		// Use default channels if none specified
		if manager, ok := ns.manager.(interface {
			Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error
		}); ok {
			err = manager.Send(notificationCtx, scheduled.Notification, scheduled.Recipient)
		} else {
			err = fmt.Errorf("manager does not support default Send method")
		}
	}

	scheduled.Attempts++

	if err != nil {
		scheduled.LastError = err.Error()

		// Check if we should retry
		if scheduled.Attempts < ns.maxRetries {
			// Schedule for retry
			scheduled.ScheduledAt = time.Now().Add(ns.retryDelay)
			if updateErr := ns.storage.Update(ctx, scheduled); updateErr != nil {
				ns.logger.Error("Failed to update scheduled notification for retry",
					logger.String("scheduled_id", scheduled.ID),
					logger.ErrorField(updateErr))
			}

			ns.logger.Warn("Scheduled notification failed, will retry",
				logger.String("scheduled_id", scheduled.ID),
				logger.Int("attempt", scheduled.Attempts),
				logger.Int("max_retries", ns.maxRetries),
				logger.Time("retry_at", scheduled.ScheduledAt),
				logger.ErrorField(err))
		} else {
			// Max retries reached, mark as failed
			scheduled.Status = ScheduleStatusFailed
			if updateErr := ns.storage.Update(ctx, scheduled); updateErr != nil {
				ns.logger.Error("Failed to update scheduled notification status to failed",
					logger.String("scheduled_id", scheduled.ID),
					logger.ErrorField(updateErr))
			}

			ns.logger.Error("Scheduled notification failed permanently",
				logger.String("scheduled_id", scheduled.ID),
				logger.Int("attempts", scheduled.Attempts),
				logger.ErrorField(err))
		}

		return err
	}

	// Success - mark as processed
	scheduled.Status = ScheduleStatusProcessed
	if updateErr := ns.storage.Update(ctx, scheduled); updateErr != nil {
		ns.logger.Error("Failed to update scheduled notification status to processed",
			logger.String("scheduled_id", scheduled.ID),
			logger.ErrorField(updateErr))
	}

	ns.logger.Info("Scheduled notification sent successfully",
		logger.String("scheduled_id", scheduled.ID),
		logger.String("notification_id", scheduled.Notification.GetID()),
		logger.String("recipient_id", scheduled.Recipient.GetID()),
		logger.Int("attempts", scheduled.Attempts))

	return nil
}

// worker is a worker goroutine that processes notifications from the queue
func (ns *NotificationScheduler) worker(ctx context.Context, workerID int) {
	ns.logger.Debug("Starting scheduler worker",
		logger.Int("worker_id", workerID))

	for {
		select {
		case <-ctx.Done():
			ns.logger.Debug("Scheduler worker stopping due to context cancellation",
				logger.Int("worker_id", workerID))
			return
		case <-ns.stopChan:
			ns.logger.Debug("Scheduler worker stopping",
				logger.Int("worker_id", workerID))
			return
		default:
			// Worker can be extended to process notifications from a queue
			// For now, the main processing is done in processLoop
			time.Sleep(1 * time.Second)
		}
	}
}

// Cleanup removes old processed/failed notifications
func (ns *NotificationScheduler) Cleanup(ctx context.Context, olderThan time.Duration) error {
	before := time.Now().Add(-olderThan)
	return ns.storage.Cleanup(ctx, before)
}

// SchedulerStats provides statistics about the scheduler
type SchedulerStats struct {
	PendingCount   int           `json:"pending_count"`
	ProcessedCount int           `json:"processed_count"`
	FailedCount    int           `json:"failed_count"`
	CancelledCount int           `json:"cancelled_count"`
	IsRunning      bool          `json:"is_running"`
	Workers        int           `json:"workers"`
	PollInterval   time.Duration `json:"poll_interval"`
	MaxRetries     int           `json:"max_retries"`
	RetryDelay     time.Duration `json:"retry_delay"`
}

// GetStats returns statistics about the scheduler
func (ns *NotificationScheduler) GetStats(ctx context.Context) (*SchedulerStats, error) {
	// This would require additional storage methods to get counts by status
	// For now, return basic stats
	ns.mu.RLock()
	defer ns.mu.RUnlock()

	return &SchedulerStats{
		IsRunning:    ns.running,
		Workers:      ns.workers,
		PollInterval: ns.pollInterval,
		MaxRetries:   ns.maxRetries,
		RetryDelay:   ns.retryDelay,
	}, nil
}

// ScheduleBuilder provides a fluent interface for scheduling notifications
type ScheduleBuilder struct {
	scheduler    *NotificationScheduler
	notification channels.Notification
	recipient    channels.Recipient
	channels     []string
	scheduledAt  *time.Time
	duration     *time.Duration
	metadata     map[string]interface{}
}

// NewScheduleBuilder creates a new schedule builder
func NewScheduleBuilder(scheduler *NotificationScheduler, notification channels.Notification, recipient channels.Recipient) *ScheduleBuilder {
	return &ScheduleBuilder{
		scheduler:    scheduler,
		notification: notification,
		recipient:    recipient,
		channels:     []string{},
		metadata:     make(map[string]interface{}),
	}
}

// Via sets the channels to send the notification through
func (sb *ScheduleBuilder) Via(channels ...string) *ScheduleBuilder {
	sb.channels = channels
	return sb
}

// At sets the specific time to send the notification
func (sb *ScheduleBuilder) At(scheduledAt time.Time) *ScheduleBuilder {
	sb.scheduledAt = &scheduledAt
	return sb
}

// In sets the duration after which to send the notification
func (sb *ScheduleBuilder) In(duration time.Duration) *ScheduleBuilder {
	sb.duration = &duration
	return sb
}

// WithMetadata adds metadata to the scheduled notification
func (sb *ScheduleBuilder) WithMetadata(key string, value interface{}) *ScheduleBuilder {
	sb.metadata[key] = value
	return sb
}

// Schedule schedules the notification
func (sb *ScheduleBuilder) Schedule(ctx context.Context) (*ScheduledNotification, error) {
	var scheduledAt time.Time

	if sb.scheduledAt != nil {
		scheduledAt = *sb.scheduledAt
	} else if sb.duration != nil {
		scheduledAt = time.Now().Add(*sb.duration)
	} else {
		return nil, fmt.Errorf("either At() or In() must be called to set the schedule time")
	}

	// Add metadata to context
	for key, value := range sb.metadata {
		ctx = context.WithValue(ctx, key, value)
	}

	if len(sb.channels) > 0 {
		return sb.scheduler.ScheduleVia(ctx, sb.notification, sb.recipient, sb.channels, scheduledAt)
	}

	return sb.scheduler.Schedule(ctx, sb.notification, sb.recipient, scheduledAt)
}

// RecurringSchedule represents a recurring notification schedule
type RecurringSchedule struct {
	ID           string                 `json:"id"`
	Notification channels.Notification  `json:"notification"`
	Recipient    channels.Recipient     `json:"recipient"`
	Channels     []string               `json:"channels"`
	CronExpr     string                 `json:"cron_expr"`
	NextRun      time.Time              `json:"next_run"`
	LastRun      *time.Time             `json:"last_run,omitempty"`
	IsActive     bool                   `json:"is_active"`
	CreatedAt    time.Time              `json:"created_at"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// RecurringScheduler handles recurring notifications
type RecurringScheduler struct {
	storage  RecurringStorage
	logger   logger.Logger
	running  bool
	stopChan chan struct{}
	mu       sync.RWMutex
}

// RecurringStorage interface for persisting recurring schedules
type RecurringStorage interface {
	Store(ctx context.Context, schedule *RecurringSchedule) error
	Get(ctx context.Context, id string) (*RecurringSchedule, error)
	GetActive(ctx context.Context) ([]*RecurringSchedule, error)
	Update(ctx context.Context, schedule *RecurringSchedule) error
	Delete(ctx context.Context, id string) error
}

// NewRecurringScheduler creates a new recurring scheduler
func NewRecurringScheduler(storage RecurringStorage, logger logger.Logger) *RecurringScheduler {
	return &RecurringScheduler{
		storage:  storage,
		logger:   logger,
		stopChan: make(chan struct{}),
	}
}

// ScheduleRecurring schedules a recurring notification
func (rs *RecurringScheduler) ScheduleRecurring(ctx context.Context, notification channels.Notification, recipient channels.Recipient, cronExpr string) (*RecurringSchedule, error) {
	// Parse cron expression to get next run time
	// This would require a cron library like github.com/robfig/cron
	nextRun := time.Now().Add(24 * time.Hour) // Placeholder

	schedule := &RecurringSchedule{
		ID:           fmt.Sprintf("recurring_%d", time.Now().UnixNano()),
		Notification: notification,
		Recipient:    recipient,
		Channels:     []string{},
		CronExpr:     cronExpr,
		NextRun:      nextRun,
		IsActive:     true,
		CreatedAt:    time.Now(),
		Metadata:     make(map[string]interface{}),
	}

	if err := rs.storage.Store(ctx, schedule); err != nil {
		return nil, err
	}

	rs.logger.Info("Recurring notification scheduled",
		logger.String("schedule_id", schedule.ID),
		logger.String("cron_expr", cronExpr),
		logger.Time("next_run", nextRun))

	return schedule, nil
}

// Common scheduling helpers

// ScheduleWelcomeEmail schedules a welcome email for new users
func ScheduleWelcomeEmail(scheduler *NotificationScheduler, userID, email string, delay time.Duration) error {
	ctx := context.Background()

	// Create a fake recipient for this example
	recipient := &FakeRecipient{
		id:     userID,
		routes: map[string]string{"mail": email},
	}

	notification := CreateTestWelcomeNotification("New User")

	_, err := scheduler.ScheduleIn(ctx, notification, recipient, delay)
	return err
}

// SchedulePasswordResetReminder schedules a password reset reminder
func SchedulePasswordResetReminder(scheduler *NotificationScheduler, userID, email, resetURL string, delay time.Duration) error {
	ctx := context.Background()

	// Create a fake recipient for this example
	recipient := &FakeRecipient{
		id:     userID,
		routes: map[string]string{"mail": email},
	}

	notification := CreateTestPasswordResetNotification(resetURL)

	_, err := scheduler.ScheduleIn(ctx, notification, recipient, delay)
	return err
}
