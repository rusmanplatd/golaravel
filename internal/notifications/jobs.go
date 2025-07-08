package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// SendNotificationJob represents a job to send a notification
type SendNotificationJob struct {
	ID               string                 `json:"id"`
	NotificationID   string                 `json:"notification_id"`
	RecipientID      string                 `json:"recipient_id"`
	ChannelName      string                 `json:"channel_name"`
	NotificationData map[string]interface{} `json:"notification_data"`
	RecipientData    map[string]interface{} `json:"recipient_data"`
	Attempts         int                    `json:"attempts"`
	MaxAttempts      int                    `json:"max_attempts"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	ScheduledAt      time.Time              `json:"scheduled_at"`
	LastError        string                 `json:"last_error"`
	Status           string                 `json:"status"`
	Priority         int                    `json:"priority"`
	Tags             []string               `json:"tags"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// GetName returns the job name
func (j *SendNotificationJob) GetName() string {
	return "send_notification"
}

// GetPayload returns the job payload
func (j *SendNotificationJob) GetPayload() interface{} {
	return map[string]interface{}{
		"notification_id":   j.NotificationID,
		"recipient_id":      j.RecipientID,
		"channel_name":      j.ChannelName,
		"notification_data": j.NotificationData,
		"recipient_data":    j.RecipientData,
		"metadata":          j.Metadata,
	}
}

// GetQueue returns the queue name
func (j *SendNotificationJob) GetQueue() string {
	return "notifications"
}

// GetDelay returns the delay before processing
func (j *SendNotificationJob) GetDelay() time.Duration {
	if j.ScheduledAt.IsZero() {
		return 0
	}
	return time.Until(j.ScheduledAt)
}

// GetMaxRetries returns the maximum number of retries
func (j *SendNotificationJob) GetMaxRetries() int {
	if j.MaxAttempts == 0 {
		return 3
	}
	return j.MaxAttempts
}

// GetRetryDelay returns the delay between retries
func (j *SendNotificationJob) GetRetryDelay() time.Duration {
	return time.Minute
}

// ShouldRetry determines if the job should be retried
func (j *SendNotificationJob) ShouldRetry(attempt int, err error) bool {
	return attempt < j.GetMaxRetries()
}

// Failed is called when a job fails permanently
func (j *SendNotificationJob) Failed(ctx context.Context, err error) error {
	j.LastError = err.Error()
	// Log the failure or perform cleanup
	return nil
}

// GetJobType returns the job type
func (j *SendNotificationJob) GetJobType() string {
	return "send_notification"
}

// GetID returns the job ID
func (j *SendNotificationJob) GetID() string {
	return j.ID
}

// Handle processes the notification job
func (j *SendNotificationJob) Handle(ctx context.Context) error {
	j.Attempts++

	// Get notification manager from context or dependency injection
	manager, ok := ctx.Value("notification_manager").(*NotificationManager)
	if !ok {
		return fmt.Errorf("notification manager not found in context")
	}

	// Reconstruct notification and recipient from stored data
	notification, err := j.reconstructNotification()
	if err != nil {
		return fmt.Errorf("failed to reconstruct notification: %w", err)
	}

	recipient, err := j.reconstructRecipient()
	if err != nil {
		return fmt.Errorf("failed to reconstruct recipient: %w", err)
	}

	// Get the channel
	channel, exists := manager.channels.Get(j.ChannelName)
	if !exists {
		return fmt.Errorf("channel %s not found", j.ChannelName)
	}

	// Send the notification
	err = manager.sendThroughChannel(ctx, notification, recipient, channel)
	if err != nil {
		j.LastError = err.Error()

		// Check if we should retry
		if j.ShouldRetry(j.Attempts, err) {
			// Calculate retry delay
			retryPolicy := channel.GetRetryPolicy()
			delay := retryPolicy.CalculateDelay(j.Attempts)
			j.ScheduledAt = time.Now().Add(delay)

			// Re-queue the job
			if queueManager, ok := ctx.Value("queue_manager").(queue.Queue); ok {
				return queueManager.Push(ctx, j)
			}
		}

		return fmt.Errorf("notification failed after %d attempts: %w", j.Attempts, err)
	}

	return nil
}

// reconstructNotification recreates the notification from stored data
func (j *SendNotificationJob) reconstructNotification() (channels.Notification, error) {
	notification := &BaseNotification{
		id:       j.NotificationID,
		priority: 0,
		queue:    true,
	}

	// Extract data from stored notification data
	if notType, ok := j.NotificationData["type"].(string); ok {
		notification.notType = notType
	}
	if title, ok := j.NotificationData["title"].(string); ok {
		notification.title = title
	}
	if message, ok := j.NotificationData["message"].(string); ok {
		notification.message = message
	}
	if data, ok := j.NotificationData["data"].(map[string]interface{}); ok {
		notification.data = data
	}
	if priority, ok := j.NotificationData["priority"].(float64); ok {
		notification.priority = int(priority)
	}
	if channels, ok := j.NotificationData["channels"].([]interface{}); ok {
		notification.channels = make([]string, len(channels))
		for i, ch := range channels {
			if chStr, ok := ch.(string); ok {
				notification.channels[i] = chStr
			}
		}
	}

	return notification, nil
}

// reconstructRecipient recreates the recipient from stored data
func (j *SendNotificationJob) reconstructRecipient() (channels.Recipient, error) {
	recipient := &BaseRecipient{
		id: j.RecipientID,
	}

	// Extract data from stored recipient data
	if routes, ok := j.RecipientData["routes"].(map[string]interface{}); ok {
		recipient.routes = make(map[string]string)
		for channel, route := range routes {
			if routeStr, ok := route.(string); ok {
				recipient.routes[channel] = routeStr
			}
		}
	}

	if preferences, ok := j.RecipientData["preferences"].(map[string]interface{}); ok {
		recipient.preferences = preferences
	}

	if channels, ok := j.RecipientData["enabled_channels"].([]interface{}); ok {
		recipient.enabledChannels = make([]string, len(channels))
		for i, ch := range channels {
			if chStr, ok := ch.(string); ok {
				recipient.enabledChannels[i] = chStr
			}
		}
	}

	return recipient, nil
}

// Serialize converts the job to JSON
func (j *SendNotificationJob) Serialize() ([]byte, error) {
	return json.Marshal(j)
}

// Deserialize creates a job from JSON
func (j *SendNotificationJob) Deserialize(data []byte) error {
	return json.Unmarshal(data, j)
}

// GetAttempts returns the number of attempts
func (j *SendNotificationJob) GetAttempts() int {
	return j.Attempts
}

// IncrementAttempts increments the attempt counter
func (j *SendNotificationJob) IncrementAttempts() {
	j.Attempts++
	j.UpdatedAt = time.Now()
}

// GetTimeout returns the job timeout
func (j *SendNotificationJob) GetTimeout() time.Duration {
	return 30 * time.Second // Default timeout
}

// GetCreatedAt returns the creation timestamp
func (j *SendNotificationJob) GetCreatedAt() time.Time {
	return j.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (j *SendNotificationJob) GetUpdatedAt() time.Time {
	return j.UpdatedAt
}

// GetStatus returns the job status
func (j *SendNotificationJob) GetStatus() string {
	if j.Status == "" {
		return "pending"
	}
	return j.Status
}

// SetStatus sets the job status
func (j *SendNotificationJob) SetStatus(status string) {
	j.Status = status
	j.UpdatedAt = time.Now()
}

// GetPriority returns the job priority
func (j *SendNotificationJob) GetPriority() int {
	return j.Priority
}

// GetTags returns the job tags
func (j *SendNotificationJob) GetTags() []string {
	if j.Tags == nil {
		return []string{}
	}
	return j.Tags
}

// GetMetadata returns the job metadata
func (j *SendNotificationJob) GetMetadata() map[string]interface{} {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	return j.Metadata
}

// SetMetadata sets a metadata key-value pair
func (j *SendNotificationJob) SetMetadata(key string, value interface{}) {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	j.Metadata[key] = value
	j.UpdatedAt = time.Now()
}

// Add missing methods for the unified Job interface
func (j *SendNotificationJob) CanRetry() bool {
	return j.Attempts < j.GetMaxRetries()
}

func (j *SendNotificationJob) GetNextRetryAt() time.Time {
	delay := j.GetRetryDelay()
	// Exponential backoff
	backoffDelay := time.Duration(j.Attempts) * delay
	return time.Now().Add(backoffDelay)
}

func (j *SendNotificationJob) GetJobStatus() queue.JobStatus {
	return queue.JobStatus(j.Status)
}

func (j *SendNotificationJob) SetJobStatus(status queue.JobStatus) {
	j.Status = string(status)
	j.UpdatedAt = time.Now()
}

// BulkNotificationJob represents a job to send notifications to multiple recipients
type BulkNotificationJob struct {
	ID               string                   `json:"id"`
	NotificationData map[string]interface{}   `json:"notification_data"`
	RecipientIDs     []string                 `json:"recipient_ids"`
	Channels         []string                 `json:"channels"`
	Attempts         int                      `json:"attempts"`
	MaxAttempts      int                      `json:"max_attempts"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
	ScheduledAt      time.Time                `json:"scheduled_at"`
	Status           string                   `json:"status"`
	Priority         int                      `json:"priority"`
	Tags             []string                 `json:"tags"`
	Results          []BulkNotificationResult `json:"results"`
	Metadata         map[string]interface{}   `json:"metadata"`
}

// BulkNotificationResult represents the result of sending to one recipient
type BulkNotificationResult struct {
	RecipientID string    `json:"recipient_id"`
	Success     bool      `json:"success"`
	Error       string    `json:"error"`
	SentAt      time.Time `json:"sent_at"`
}

// GetName returns the job name
func (j *BulkNotificationJob) GetName() string {
	return "bulk_notification"
}

// GetPayload returns the job payload
func (j *BulkNotificationJob) GetPayload() interface{} {
	return map[string]interface{}{
		"notification_data": j.NotificationData,
		"recipient_ids":     j.RecipientIDs,
		"channels":          j.Channels,
		"metadata":          j.Metadata,
	}
}

// GetQueue returns the queue name
func (j *BulkNotificationJob) GetQueue() string {
	return "notifications"
}

// GetMaxRetries returns the maximum number of retries
func (j *BulkNotificationJob) GetMaxRetries() int {
	if j.MaxAttempts == 0 {
		return 3
	}
	return j.MaxAttempts
}

// GetRetryDelay returns the delay between retries
func (j *BulkNotificationJob) GetRetryDelay() time.Duration {
	return time.Minute
}

// ShouldRetry determines if the job should be retried
func (j *BulkNotificationJob) ShouldRetry(attempt int, err error) bool {
	return attempt < j.GetMaxRetries()
}

// Failed is called when a job fails permanently
func (j *BulkNotificationJob) Failed(ctx context.Context, err error) error {
	// Log the failure or perform cleanup
	return nil
}

// GetJobType returns the job type
func (j *BulkNotificationJob) GetJobType() string {
	return "bulk_notification"
}

// GetID returns the job ID
func (j *BulkNotificationJob) GetID() string {
	return j.ID
}

// GetDelay returns the delay before processing
func (j *BulkNotificationJob) GetDelay() time.Duration {
	if j.ScheduledAt.IsZero() {
		return 0
	}
	return time.Until(j.ScheduledAt)
}

// Handle processes the bulk notification job
func (j *BulkNotificationJob) Handle(ctx context.Context) error {
	j.Attempts++

	// Get notification manager from context
	manager, ok := ctx.Value("notification_manager").(*NotificationManager)
	if !ok {
		return fmt.Errorf("notification manager not found in context")
	}

	// Reconstruct notification
	notification, err := j.reconstructNotification()
	if err != nil {
		return fmt.Errorf("failed to reconstruct notification: %w", err)
	}

	// Process each recipient
	j.Results = make([]BulkNotificationResult, 0, len(j.RecipientIDs))

	for _, recipientID := range j.RecipientIDs {
		result := BulkNotificationResult{
			RecipientID: recipientID,
			SentAt:      time.Now(),
		}

		// Create a basic recipient (in real implementation, you'd fetch from database)
		recipient := &BaseRecipient{id: recipientID}

		// Send notification
		err := manager.SendNowVia(ctx, notification, recipient, j.Channels)
		if err != nil {
			result.Success = false
			result.Error = err.Error()
		} else {
			result.Success = true
		}

		j.Results = append(j.Results, result)
	}

	// Check if we had any failures and should retry
	failedCount := 0
	for _, result := range j.Results {
		if !result.Success {
			failedCount++
		}
	}

	if failedCount > 0 && j.ShouldRetry(j.Attempts, fmt.Errorf("bulk notification failed")) {
		// Re-queue only the failed recipients
		failedRecipients := make([]string, 0, failedCount)
		for _, result := range j.Results {
			if !result.Success {
				failedRecipients = append(failedRecipients, result.RecipientID)
			}
		}
		j.RecipientIDs = failedRecipients

		// Add delay for retry
		j.ScheduledAt = time.Now().Add(time.Duration(j.Attempts*j.Attempts) * time.Minute)

		// Re-queue the job
		if queueManager, ok := ctx.Value("queue_manager").(queue.Queue); ok {
			return queueManager.Push(ctx, j)
		}
	}

	if failedCount > 0 {
		return fmt.Errorf("bulk notification failed for %d out of %d recipients", failedCount, len(j.Results))
	}

	return nil
}

// reconstructNotification recreates the notification from stored data
func (j *BulkNotificationJob) reconstructNotification() (channels.Notification, error) {
	notification := &BaseNotification{
		priority: 0,
		queue:    true,
	}

	// Extract data from stored notification data
	if id, ok := j.NotificationData["id"].(string); ok {
		notification.id = id
	}
	if notType, ok := j.NotificationData["type"].(string); ok {
		notification.notType = notType
	}
	if title, ok := j.NotificationData["title"].(string); ok {
		notification.title = title
	}
	if message, ok := j.NotificationData["message"].(string); ok {
		notification.message = message
	}
	if data, ok := j.NotificationData["data"].(map[string]interface{}); ok {
		notification.data = data
	}
	if priority, ok := j.NotificationData["priority"].(float64); ok {
		notification.priority = int(priority)
	}

	notification.channels = j.Channels

	return notification, nil
}

// Serialize converts the job to JSON
func (j *BulkNotificationJob) Serialize() ([]byte, error) {
	return json.Marshal(j)
}

// Deserialize creates a job from JSON
func (j *BulkNotificationJob) Deserialize(data []byte) error {
	return json.Unmarshal(data, j)
}

// GetAttempts returns the number of attempts
func (j *BulkNotificationJob) GetAttempts() int {
	return j.Attempts
}

// IncrementAttempts increments the attempt counter
func (j *BulkNotificationJob) IncrementAttempts() {
	j.Attempts++
	j.UpdatedAt = time.Now()
}

// GetTimeout returns the job timeout
func (j *BulkNotificationJob) GetTimeout() time.Duration {
	return 60 * time.Second // Default timeout for bulk jobs
}

// GetCreatedAt returns the creation timestamp
func (j *BulkNotificationJob) GetCreatedAt() time.Time {
	return j.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (j *BulkNotificationJob) GetUpdatedAt() time.Time {
	return j.UpdatedAt
}

// GetStatus returns the job status
func (j *BulkNotificationJob) GetStatus() string {
	if j.Status == "" {
		return "pending"
	}
	return j.Status
}

// SetStatus sets the job status
func (j *BulkNotificationJob) SetStatus(status string) {
	j.Status = status
	j.UpdatedAt = time.Now()
}

// GetPriority returns the job priority
func (j *BulkNotificationJob) GetPriority() int {
	return j.Priority
}

// GetTags returns the job tags
func (j *BulkNotificationJob) GetTags() []string {
	if j.Tags == nil {
		return []string{}
	}
	return j.Tags
}

// GetMetadata returns the job metadata
func (j *BulkNotificationJob) GetMetadata() map[string]interface{} {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	return j.Metadata
}

// SetMetadata sets a metadata key-value pair
func (j *BulkNotificationJob) SetMetadata(key string, value interface{}) {
	if j.Metadata == nil {
		j.Metadata = make(map[string]interface{})
	}
	j.Metadata[key] = value
	j.UpdatedAt = time.Now()
}

// Add missing methods for the unified Job interface
func (j *BulkNotificationJob) CanRetry() bool {
	return j.Attempts < j.GetMaxRetries()
}

func (j *BulkNotificationJob) GetNextRetryAt() time.Time {
	delay := j.GetRetryDelay()
	// Exponential backoff
	backoffDelay := time.Duration(j.Attempts) * delay
	return time.Now().Add(backoffDelay)
}

func (j *BulkNotificationJob) GetJobStatus() queue.JobStatus {
	return queue.JobStatus(j.Status)
}

func (j *BulkNotificationJob) SetJobStatus(status queue.JobStatus) {
	j.Status = string(status)
	j.UpdatedAt = time.Now()
}

// BaseRecipient provides a basic implementation of the Recipient interface
type BaseRecipient struct {
	id              string
	routes          map[string]string
	preferences     map[string]interface{}
	enabledChannels []string
	quietHours      *QuietHours
}

// NewBaseRecipient creates a new BaseRecipient
func NewBaseRecipient(id string, routes map[string]string, preferences map[string]interface{}, enabledChannels []string) *BaseRecipient {
	return &BaseRecipient{
		id:              id,
		routes:          routes,
		preferences:     preferences,
		enabledChannels: enabledChannels,
	}
}

// QuietHours represents quiet hours configuration
type QuietHours struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Timezone string    `json:"timezone"`
}

// GetID returns the recipient ID
func (r *BaseRecipient) GetID() string {
	return r.id
}

// GetRouteFor returns the route for a specific channel
func (r *BaseRecipient) GetRouteFor(channel string) string {
	if r.routes == nil {
		return ""
	}
	return r.routes[channel]
}

// GetPreferences returns the recipient's preferences
func (r *BaseRecipient) GetPreferences() map[string]interface{} {
	return r.preferences
}

// IsChannelEnabled checks if a channel is enabled for this recipient
func (r *BaseRecipient) IsChannelEnabled(channel string) bool {
	if r.enabledChannels == nil {
		return true // Default to enabled
	}

	for _, enabled := range r.enabledChannels {
		if enabled == channel {
			return true
		}
	}
	return false
}

// IsInQuietHours checks if the recipient is currently in quiet hours
func (r *BaseRecipient) IsInQuietHours() bool {
	if r.quietHours == nil {
		return false
	}

	now := time.Now()

	// Convert to recipient's timezone if specified
	if r.quietHours.Timezone != "" {
		if loc, err := time.LoadLocation(r.quietHours.Timezone); err == nil {
			now = now.In(loc)
		}
	}

	start := r.quietHours.Start
	end := r.quietHours.End

	// Handle cases where quiet hours span midnight
	if start.After(end) {
		return now.After(start) || now.Before(end)
	}

	return now.After(start) && now.Before(end)
}

// NotificationJobFactory creates notification jobs
type NotificationJobFactory struct {
	logger logger.Logger
}

// NewNotificationJobFactory creates a new job factory
func NewNotificationJobFactory(logger logger.Logger) *NotificationJobFactory {
	return &NotificationJobFactory{
		logger: logger,
	}
}

// CreateSendJob creates a send notification job
func (f *NotificationJobFactory) CreateSendJob(
	notification channels.Notification,
	recipient channels.Recipient,
	channelName string,
	maxAttempts int,
) *SendNotificationJob {
	job := &SendNotificationJob{
		ID:             fmt.Sprintf("send_%s_%d", notification.GetID(), time.Now().UnixNano()),
		NotificationID: notification.GetID(),
		RecipientID:    recipient.GetID(),
		ChannelName:    channelName,
		Attempts:       0,
		MaxAttempts:    maxAttempts,
		CreatedAt:      time.Now(),
		Metadata:       make(map[string]interface{}),
	}

	// Serialize notification data
	job.NotificationData = map[string]interface{}{
		"id":       notification.GetID(),
		"type":     notification.GetType(),
		"title":    notification.GetTitle(),
		"message":  notification.GetMessage(),
		"data":     notification.GetData(),
		"priority": notification.GetPriority(),
	}

	// Serialize recipient data
	job.RecipientData = map[string]interface{}{
		"id":          recipient.GetID(),
		"preferences": recipient.GetPreferences(),
		"routes": map[string]string{
			"mail":  recipient.GetRouteFor("mail"),
			"slack": recipient.GetRouteFor("slack"),
			"sms":   recipient.GetRouteFor("sms"),
		},
	}

	// Add delay if specified
	if delay := notification.GetDelay(); delay > 0 {
		job.ScheduledAt = time.Now().Add(delay)
	}

	return job
}

// CreateBulkJob creates a bulk notification job
func (f *NotificationJobFactory) CreateBulkJob(
	notification channels.Notification,
	recipientIDs []string,
	channels []string,
	maxAttempts int,
) *BulkNotificationJob {
	job := &BulkNotificationJob{
		ID:           fmt.Sprintf("bulk_%s_%d", notification.GetID(), time.Now().UnixNano()),
		RecipientIDs: recipientIDs,
		Channels:     channels,
		Attempts:     0,
		MaxAttempts:  maxAttempts,
		CreatedAt:    time.Now(),
		Results:      make([]BulkNotificationResult, 0),
		Metadata:     make(map[string]interface{}),
	}

	// Serialize notification data
	job.NotificationData = map[string]interface{}{
		"id":       notification.GetID(),
		"type":     notification.GetType(),
		"title":    notification.GetTitle(),
		"message":  notification.GetMessage(),
		"data":     notification.GetData(),
		"priority": notification.GetPriority(),
	}

	// Add delay if specified
	if delay := notification.GetDelay(); delay > 0 {
		job.ScheduledAt = time.Now().Add(delay)
	}

	return job
}
