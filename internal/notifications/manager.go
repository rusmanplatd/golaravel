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

// NotificationManager manages the sending of notifications through various channels
type NotificationManager struct {
	mu           sync.RWMutex
	channels     *channels.ChannelManager
	queue        queue.Queue
	logger       logger.Logger
	config       *NotificationConfig
	middlewares  []Middleware
	interceptors []Interceptor
}

// NotificationConfig represents configuration for the notification system
type NotificationConfig struct {
	DefaultChannels []string                        `json:"default_channels"`
	Channels        map[string]ChannelConfig        `json:"channels"`
	Queue           QueueConfig                     `json:"queue"`
	Retry           RetryConfig                     `json:"retry"`
	RateLimit       RateLimitConfig                 `json:"rate_limit"`
	Templates       map[string]NotificationTemplate `json:"templates"`
}

// ChannelConfig represents channel-specific configuration
type ChannelConfig struct {
	Enabled  bool                   `json:"enabled"`
	Settings map[string]interface{} `json:"settings"`
}

// QueueConfig represents queue configuration
type QueueConfig struct {
	Enabled    bool   `json:"enabled"`
	Connection string `json:"connection"`
	Queue      string `json:"queue"`
	Delay      int    `json:"delay"` // seconds
}

// RetryConfig represents retry configuration
type RetryConfig struct {
	MaxAttempts int    `json:"max_attempts"`
	BaseDelay   int    `json:"base_delay"` // seconds
	MaxDelay    int    `json:"max_delay"`  // seconds
	Backoff     string `json:"backoff"`    // fixed, linear, exponential
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	Enabled    bool `json:"enabled"`
	MaxPerHour int  `json:"max_per_hour"`
	MaxPerDay  int  `json:"max_per_day"`
}

// NotificationTemplate represents a notification template
type NotificationTemplate struct {
	Name     string                 `json:"name"`
	Channels []string               `json:"channels"`
	Subject  string                 `json:"subject"`
	Body     string                 `json:"body"`
	Data     map[string]interface{} `json:"data"`
}

// Middleware represents notification middleware
type Middleware func(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next func() error) error

// Interceptor represents notification interceptor
type Interceptor func(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channel string) error

// NewNotificationManager creates a new notification manager
func NewNotificationManager(logger logger.Logger, config *NotificationConfig) *NotificationManager {
	return &NotificationManager{
		channels:     channels.NewChannelManager(),
		logger:       logger,
		config:       config,
		middlewares:  make([]Middleware, 0),
		interceptors: make([]Interceptor, 0),
	}
}

// RegisterChannel registers a notification channel
func (nm *NotificationManager) RegisterChannel(channel channels.Channel) {
	nm.channels.Register(channel)
	nm.logger.Info("Notification channel registered",
		logger.String("channel", channel.GetName()))
}

// SetQueue sets the queue for async notifications
func (nm *NotificationManager) SetQueue(queue queue.Queue) {
	nm.queue = queue
}

// AddMiddleware adds a middleware to the notification pipeline
func (nm *NotificationManager) AddMiddleware(middleware Middleware) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.middlewares = append(nm.middlewares, middleware)
}

// AddInterceptor adds an interceptor to the notification pipeline
func (nm *NotificationManager) AddInterceptor(interceptor Interceptor) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.interceptors = append(nm.interceptors, interceptor)
}

// Send sends a notification to a recipient
func (nm *NotificationManager) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	return nm.SendVia(ctx, notification, recipient, nm.getChannelsForNotification(notification))
}

// SendVia sends a notification via specific channels
func (nm *NotificationManager) SendVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	// Apply middleware
	return nm.applyMiddleware(ctx, notification, recipient, func() error {
		return nm.sendThroughChannels(ctx, notification, recipient, channelNames)
	})
}

// SendNow sends a notification immediately, bypassing queue
func (nm *NotificationManager) SendNow(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	return nm.SendNowVia(ctx, notification, recipient, nm.getChannelsForNotification(notification))
}

// SendNowVia sends a notification immediately via specific channels
func (nm *NotificationManager) SendNowVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	// Apply middleware
	return nm.applyMiddleware(ctx, notification, recipient, func() error {
		return nm.sendThroughChannelsNow(ctx, notification, recipient, channelNames)
	})
}

// Broadcast sends a notification to multiple recipients
func (nm *NotificationManager) Broadcast(ctx context.Context, notification channels.Notification, recipients []channels.Recipient) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(recipients))

	for _, recipient := range recipients {
		wg.Add(1)
		go func(r channels.Recipient) {
			defer wg.Done()
			if err := nm.Send(ctx, notification, r); err != nil {
				errChan <- fmt.Errorf("failed to send to %s: %w", r.GetID(), err)
			}
		}(recipient)
	}

	wg.Wait()
	close(errChan)

	// Collect any errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("broadcast failed with %d errors: %v", len(errors), errors)
	}

	return nil
}

// SendFromTemplate sends a notification using a template
func (nm *NotificationManager) SendFromTemplate(ctx context.Context, templateName string, recipient channels.Recipient, data map[string]interface{}) error {
	template, exists := nm.config.Templates[templateName]
	if !exists {
		return fmt.Errorf("template %s not found", templateName)
	}

	// Create notification from template
	notification := &BaseNotification{
		id:       generateNotificationID(),
		notType:  templateName,
		title:    template.Subject,
		message:  template.Body,
		data:     mergeData(template.Data, data),
		channels: template.Channels,
	}

	return nm.Send(ctx, notification, recipient)
}

// getChannelsForNotification returns the channels for a notification
func (nm *NotificationManager) getChannelsForNotification(notification channels.Notification) []string {
	// Check if notification specifies channels
	if channelNames := nm.getNotificationChannels(notification); len(channelNames) > 0 {
		return channelNames
	}

	// Use default channels
	return nm.config.DefaultChannels
}

// getNotificationChannels extracts channels from notification
func (nm *NotificationManager) getNotificationChannels(notification channels.Notification) []string {
	// This would need to be implemented based on your notification interface
	// For now, return empty slice
	return []string{}
}

// sendThroughChannels sends notification through specified channels
func (nm *NotificationManager) sendThroughChannels(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	for _, channelName := range channelNames {
		channel, exists := nm.channels.Get(channelName)
		if !exists {
			nm.logger.Warn("Channel not found",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()))
			continue
		}

		// Check if channel is enabled
		if !nm.isChannelEnabled(channelName) {
			nm.logger.Debug("Channel disabled",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()))
			continue
		}

		// Apply interceptors
		if err := nm.applyInterceptors(ctx, notification, recipient, channelName); err != nil {
			nm.logger.Error("Interceptor failed",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()),
				logger.ErrorField(err))
			continue
		}

		// Validate recipient for this channel
		if err := channel.ValidateRecipient(recipient); err != nil {
			nm.logger.Warn("Recipient validation failed",
				logger.String("channel", channelName),
				logger.String("recipient_id", recipient.GetID()),
				logger.ErrorField(err))
			continue
		}

		// Check if should queue
		if nm.shouldQueue(notification, channel) {
			if err := nm.queueNotification(ctx, notification, recipient, channelName); err != nil {
				nm.logger.Error("Failed to queue notification",
					logger.String("channel", channelName),
					logger.String("notification_id", notification.GetID()),
					logger.ErrorField(err))
				return err
			}
		} else {
			if err := nm.sendThroughChannel(ctx, notification, recipient, channel); err != nil {
				nm.logger.Error("Failed to send notification",
					logger.String("channel", channelName),
					logger.String("notification_id", notification.GetID()),
					logger.ErrorField(err))
				return err
			}
		}
	}

	return nil
}

// sendThroughChannelsNow sends notification immediately through specified channels
func (nm *NotificationManager) sendThroughChannelsNow(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	for _, channelName := range channelNames {
		channel, exists := nm.channels.Get(channelName)
		if !exists {
			nm.logger.Warn("Channel not found",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()))
			continue
		}

		// Check if channel is enabled
		if !nm.isChannelEnabled(channelName) {
			nm.logger.Debug("Channel disabled",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()))
			continue
		}

		// Apply interceptors
		if err := nm.applyInterceptors(ctx, notification, recipient, channelName); err != nil {
			nm.logger.Error("Interceptor failed",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()),
				logger.ErrorField(err))
			continue
		}

		// Validate recipient for this channel
		if err := channel.ValidateRecipient(recipient); err != nil {
			nm.logger.Warn("Recipient validation failed",
				logger.String("channel", channelName),
				logger.String("recipient_id", recipient.GetID()),
				logger.ErrorField(err))
			continue
		}

		if err := nm.sendThroughChannel(ctx, notification, recipient, channel); err != nil {
			nm.logger.Error("Failed to send notification",
				logger.String("channel", channelName),
				logger.String("notification_id", notification.GetID()),
				logger.ErrorField(err))
			return err
		}
	}

	return nil
}

// sendThroughChannel sends notification through a specific channel
func (nm *NotificationManager) sendThroughChannel(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channel channels.Channel) error {
	startTime := time.Now()

	err := channel.Send(ctx, notification, recipient)

	duration := time.Since(startTime)
	nm.logger.Info("Notification sent",
		logger.String("channel", channel.GetName()),
		logger.String("notification_id", notification.GetID()),
		logger.String("recipient_id", recipient.GetID()),
		logger.Duration("duration", duration),
		logger.Bool("success", err == nil))

	return err
}

// shouldQueue determines if a notification should be queued
func (nm *NotificationManager) shouldQueue(notification channels.Notification, channel channels.Channel) bool {
	if !nm.config.Queue.Enabled || nm.queue == nil {
		return false
	}

	return notification.ShouldQueue() && channel.ShouldQueue()
}

// queueNotification queues a notification for later processing
func (nm *NotificationManager) queueNotification(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelName string) error {
	job := &NotificationJob{
		NotificationID: notification.GetID(),
		RecipientID:    recipient.GetID(),
		ChannelName:    channelName,
		Notification:   notification,
		Recipient:      recipient,
		Attempts:       0,
		MaxAttempts:    nm.config.Retry.MaxAttempts,
		CreatedAt:      time.Now(),
	}

	// Add delay if specified
	if delay := notification.GetDelay(); delay > 0 {
		job.ScheduledAt = time.Now().Add(delay)
	} else if nm.config.Queue.Delay > 0 {
		job.ScheduledAt = time.Now().Add(time.Duration(nm.config.Queue.Delay) * time.Second)
	}

	return nm.queue.Push(ctx, job)
}

// isChannelEnabled checks if a channel is enabled
func (nm *NotificationManager) isChannelEnabled(channelName string) bool {
	if config, exists := nm.config.Channels[channelName]; exists {
		return config.Enabled
	}
	return true // Default to enabled if not configured
}

// applyMiddleware applies middleware to the notification pipeline
func (nm *NotificationManager) applyMiddleware(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next func() error) error {
	nm.mu.RLock()
	middlewares := make([]Middleware, len(nm.middlewares))
	copy(middlewares, nm.middlewares)
	nm.mu.RUnlock()

	// Create middleware chain
	handler := next
	for i := len(middlewares) - 1; i >= 0; i-- {
		middleware := middlewares[i]
		currentHandler := handler
		handler = func() error {
			return middleware(ctx, notification, recipient, currentHandler)
		}
	}

	return handler()
}

// applyInterceptors applies interceptors to the notification
func (nm *NotificationManager) applyInterceptors(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelName string) error {
	nm.mu.RLock()
	interceptors := make([]Interceptor, len(nm.interceptors))
	copy(interceptors, nm.interceptors)
	nm.mu.RUnlock()

	for _, interceptor := range interceptors {
		if err := interceptor(ctx, notification, recipient, channelName); err != nil {
			return err
		}
	}

	return nil
}

// GetChannels returns all registered channels
func (nm *NotificationManager) GetChannels() map[string]channels.Channel {
	return nm.channels.GetAll()
}

// GetChannelNames returns all registered channel names
func (nm *NotificationManager) GetChannelNames() []string {
	return nm.channels.GetNames()
}

// NotificationJob represents a queued notification job
type NotificationJob struct {
	ID             string                 `json:"id"`
	NotificationID string                 `json:"notification_id"`
	RecipientID    string                 `json:"recipient_id"`
	ChannelName    string                 `json:"channel_name"`
	Notification   channels.Notification  `json:"notification"`
	Recipient      channels.Recipient     `json:"recipient"`
	Attempts       int                    `json:"attempts"`
	MaxAttempts    int                    `json:"max_attempts"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	ScheduledAt    time.Time              `json:"scheduled_at"`
	LastError      string                 `json:"last_error"`
	Status         string                 `json:"status"`
	Priority       int                    `json:"priority"`
	Tags           []string               `json:"tags"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// GetID returns the job ID
func (job *NotificationJob) GetID() string {
	return job.ID
}

// GetAttempts returns the number of attempts
func (job *NotificationJob) GetAttempts() int {
	return job.Attempts
}

// IncrementAttempts increments the attempt counter
func (job *NotificationJob) IncrementAttempts() {
	job.Attempts++
	job.UpdatedAt = time.Now()
}

// GetTimeout returns the job timeout
func (job *NotificationJob) GetTimeout() time.Duration {
	return 30 * time.Second // Default timeout
}

// GetCreatedAt returns the creation timestamp
func (job *NotificationJob) GetCreatedAt() time.Time {
	return job.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (job *NotificationJob) GetUpdatedAt() time.Time {
	return job.UpdatedAt
}

// GetStatus returns the job status
func (job *NotificationJob) GetStatus() string {
	if job.Status == "" {
		return "pending"
	}
	return job.Status
}

// SetStatus sets the job status
func (job *NotificationJob) SetStatus(status string) {
	job.Status = status
	job.UpdatedAt = time.Now()
}

// GetPriority returns the job priority
func (job *NotificationJob) GetPriority() int {
	return job.Priority
}

// GetTags returns the job tags
func (job *NotificationJob) GetTags() []string {
	if job.Tags == nil {
		return []string{}
	}
	return job.Tags
}

// GetMetadata returns the job metadata
func (job *NotificationJob) GetMetadata() map[string]interface{} {
	if job.Metadata == nil {
		job.Metadata = make(map[string]interface{})
	}
	return job.Metadata
}

// SetMetadata sets a metadata key-value pair
func (job *NotificationJob) SetMetadata(key string, value interface{}) {
	if job.Metadata == nil {
		job.Metadata = make(map[string]interface{})
	}
	job.Metadata[key] = value
	job.UpdatedAt = time.Now()
}

// GetName returns the job name
func (job *NotificationJob) GetName() string {
	return "notification"
}

// GetPayload returns the job payload
func (job *NotificationJob) GetPayload() interface{} {
	return map[string]interface{}{
		"notification_id": job.NotificationID,
		"recipient_id":    job.RecipientID,
		"channel_name":    job.ChannelName,
	}
}

// GetQueue returns the queue name
func (job *NotificationJob) GetQueue() string {
	return "notifications"
}

// GetDelay returns the delay before processing
func (job *NotificationJob) GetDelay() time.Duration {
	if job.ScheduledAt.IsZero() {
		return 0
	}
	return time.Until(job.ScheduledAt)
}

// GetMaxRetries returns the maximum number of retries
func (job *NotificationJob) GetMaxRetries() int {
	if job.MaxAttempts == 0 {
		return 3
	}
	return job.MaxAttempts
}

// GetRetryDelay returns the delay between retries
func (job *NotificationJob) GetRetryDelay() time.Duration {
	return time.Minute
}

// ShouldRetry determines if the job should be retried
func (job *NotificationJob) ShouldRetry(attempt int, err error) bool {
	return attempt < job.GetMaxRetries()
}

// Failed is called when a job fails permanently
func (job *NotificationJob) Failed(ctx context.Context, err error) error {
	job.LastError = err.Error()
	// Log the failure or perform cleanup
	return nil
}

// Handle processes the notification job
func (job *NotificationJob) Handle(ctx context.Context) error {
	job.Attempts++

	// Get notification manager from context
	nm, ok := ctx.Value("notification_manager").(*NotificationManager)
	if !ok {
		return fmt.Errorf("notification manager not found in context")
	}

	channel, exists := nm.channels.Get(job.ChannelName)
	if !exists {
		return fmt.Errorf("channel %s not found", job.ChannelName)
	}

	err := nm.sendThroughChannel(ctx, job.Notification, job.Recipient, channel)
	if err != nil {
		job.LastError = err.Error()

		// Check if we should retry
		if job.ShouldRetry(job.Attempts, err) {
			// Calculate retry delay
			retryPolicy := channel.GetRetryPolicy()
			delay := retryPolicy.CalculateDelay(job.Attempts)
			job.ScheduledAt = time.Now().Add(delay)

			// Re-queue the job
			return nm.queue.Push(ctx, job)
		}

		return fmt.Errorf("notification failed after %d attempts: %w", job.Attempts, err)
	}

	return nil
}

// Add missing methods for the unified Job interface
func (job *NotificationJob) CanRetry() bool {
	return job.Attempts < job.GetMaxRetries()
}

func (job *NotificationJob) GetNextRetryAt() time.Time {
	delay := job.GetRetryDelay()
	// Exponential backoff
	backoffDelay := time.Duration(job.Attempts) * delay
	return time.Now().Add(backoffDelay)
}

func (job *NotificationJob) GetJobStatus() queue.JobStatus {
	return queue.JobStatus(job.Status)
}

func (job *NotificationJob) SetJobStatus(status queue.JobStatus) {
	job.Status = string(status)
	job.UpdatedAt = time.Now()
}

// BaseNotification provides a base implementation for notifications
type BaseNotification struct {
	id       string
	notType  string
	title    string
	message  string
	data     map[string]interface{}
	channels []string
	priority int
	queue    bool
	delay    time.Duration
}

// GetID returns the notification ID
func (n *BaseNotification) GetID() string {
	return n.id
}

// GetType returns the notification type
func (n *BaseNotification) GetType() string {
	return n.notType
}

// GetTitle returns the notification title
func (n *BaseNotification) GetTitle() string {
	return n.title
}

// GetMessage returns the notification message
func (n *BaseNotification) GetMessage() string {
	return n.message
}

// GetData returns the notification data
func (n *BaseNotification) GetData() map[string]interface{} {
	return n.data
}

// GetPriority returns the notification priority
func (n *BaseNotification) GetPriority() int {
	return n.priority
}

// ShouldQueue returns whether the notification should be queued
func (n *BaseNotification) ShouldQueue() bool {
	return n.queue
}

// GetDelay returns the delay before sending
func (n *BaseNotification) GetDelay() time.Duration {
	return n.delay
}

// ToMail converts to mail message (default implementation)
func (n *BaseNotification) ToMail() (*channels.MailMessage, error) {
	return &channels.MailMessage{
		Subject: n.title,
		Body:    n.message,
		Data:    n.data,
	}, nil
}

// ToSlack converts to Slack message (default implementation)
func (n *BaseNotification) ToSlack() (*channels.SlackMessage, error) {
	return &channels.SlackMessage{
		Text: fmt.Sprintf("*%s*\n%s", n.title, n.message),
	}, nil
}

// ToWebhook converts to webhook message (default implementation)
func (n *BaseNotification) ToWebhook() (*channels.WebhookMessage, error) {
	return &channels.WebhookMessage{
		Method: "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: map[string]interface{}{
			"title":   n.title,
			"message": n.message,
			"data":    n.data,
		},
	}, nil
}

// ToPush converts to push message (default implementation)
func (n *BaseNotification) ToPush() (*channels.PushMessage, error) {
	return &channels.PushMessage{
		Title: n.title,
		Body:  n.message,
		Data:  n.data,
	}, nil
}

// ToSMS converts to SMS message (default implementation)
func (n *BaseNotification) ToSMS() (*channels.SMSMessage, error) {
	return &channels.SMSMessage{
		Body: fmt.Sprintf("%s: %s", n.title, n.message),
	}, nil
}

// ToDatabase converts to database data (default implementation)
func (n *BaseNotification) ToDatabase() (map[string]interface{}, error) {
	return map[string]interface{}{
		"id":      n.id,
		"type":    n.notType,
		"title":   n.title,
		"message": n.message,
		"data":    n.data,
	}, nil
}

// Helper functions

// generateNotificationID generates a unique notification ID
func generateNotificationID() string {
	return fmt.Sprintf("notif_%d", time.Now().UnixNano())
}

// NewBaseNotification creates a new BaseNotification
func NewBaseNotification(id, notType, title, message string, data map[string]interface{}, channels []string, priority int, queue bool, delay time.Duration) *BaseNotification {
	return &BaseNotification{
		id:       id,
		notType:  notType,
		title:    title,
		message:  message,
		data:     data,
		channels: channels,
		priority: priority,
		queue:    queue,
		delay:    delay,
	}
}

// mergeData merges two data maps
func mergeData(base, additional map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Copy base data
	for k, v := range base {
		result[k] = v
	}

	// Override with additional data
	for k, v := range additional {
		result[k] = v
	}

	return result
}
