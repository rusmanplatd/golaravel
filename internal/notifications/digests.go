package notifications

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// DigestNotification represents a digest of multiple notifications
type DigestNotification struct {
	ID            string                 `json:"id"`
	RecipientID   string                 `json:"recipient_id"`
	DigestType    string                 `json:"digest_type"`
	Frequency     DigestFrequency        `json:"frequency"`
	Notifications []DigestEntry          `json:"notifications"`
	CreatedAt     time.Time              `json:"created_at"`
	ScheduledAt   time.Time              `json:"scheduled_at"`
	SentAt        *time.Time             `json:"sent_at,omitempty"`
	Status        DigestStatus           `json:"status"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// DigestEntry represents a single notification in a digest
type DigestEntry struct {
	NotificationID   string                 `json:"notification_id"`
	NotificationType string                 `json:"notification_type"`
	Title            string                 `json:"title"`
	Message          string                 `json:"message"`
	Data             map[string]interface{} `json:"data"`
	Priority         int                    `json:"priority"`
	CreatedAt        time.Time              `json:"created_at"`
}

// DigestFrequency represents how often digests are sent
type DigestFrequency string

const (
	DigestFrequencyHourly  DigestFrequency = "hourly"
	DigestFrequencyDaily   DigestFrequency = "daily"
	DigestFrequencyWeekly  DigestFrequency = "weekly"
	DigestFrequencyMonthly DigestFrequency = "monthly"
	DigestFrequencyCustom  DigestFrequency = "custom"
)

// DigestStatus represents the status of a digest
type DigestStatus string

const (
	DigestStatusPending   DigestStatus = "pending"
	DigestStatusSent      DigestStatus = "sent"
	DigestStatusFailed    DigestStatus = "failed"
	DigestStatusCancelled DigestStatus = "cancelled"
)

// DigestRule defines rules for grouping notifications into digests
type DigestRule struct {
	ID                string                                                                                           `json:"id"`
	Name              string                                                                                           `json:"name"`
	RecipientID       string                                                                                           `json:"recipient_id"`
	NotificationTypes []string                                                                                         `json:"notification_types"`
	Frequency         DigestFrequency                                                                                  `json:"frequency"`
	CustomInterval    time.Duration                                                                                    `json:"custom_interval,omitempty"`
	MinNotifications  int                                                                                              `json:"min_notifications"`
	MaxNotifications  int                                                                                              `json:"max_notifications"`
	GroupBy           []string                                                                                         `json:"group_by"`
	SortBy            string                                                                                           `json:"sort_by"`
	SortOrder         string                                                                                           `json:"sort_order"`
	Template          string                                                                                           `json:"template"`
	Channels          []string                                                                                         `json:"channels"`
	IsActive          bool                                                                                             `json:"is_active"`
	CreatedAt         time.Time                                                                                        `json:"created_at"`
	Condition         func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool `json:"-"`
}

// NotificationDigestManager manages notification digests and bundling
type NotificationDigestManager struct {
	storage         DigestStorage
	ruleStorage     DigestRuleStorage
	scheduler       *NotificationScheduler
	manager         NotificationManagerInterface
	logger          logger.Logger
	digestTemplates map[string]DigestTemplate
	running         bool
	stopChan        chan struct{}
	mu              sync.RWMutex
}

// DigestStorage interface for persisting digests
type DigestStorage interface {
	Store(ctx context.Context, digest *DigestNotification) error
	Get(ctx context.Context, id string) (*DigestNotification, error)
	GetPending(ctx context.Context, before time.Time) ([]*DigestNotification, error)
	Update(ctx context.Context, digest *DigestNotification) error
	Delete(ctx context.Context, id string) error
	GetByRecipient(ctx context.Context, recipientID string) ([]*DigestNotification, error)
}

// DigestRuleStorage interface for persisting digest rules
type DigestRuleStorage interface {
	Store(ctx context.Context, rule *DigestRule) error
	Get(ctx context.Context, id string) (*DigestRule, error)
	GetActive(ctx context.Context) ([]*DigestRule, error)
	GetByRecipient(ctx context.Context, recipientID string) ([]*DigestRule, error)
	Update(ctx context.Context, rule *DigestRule) error
	Delete(ctx context.Context, id string) error
}

// DigestTemplate interface for rendering digest notifications
type DigestTemplate interface {
	Render(ctx context.Context, digest *DigestNotification, recipient channels.Recipient) (channels.Notification, error)
	GetName() string
	GetSupportedChannels() []string
}

// PendingDigestEntry represents a notification waiting to be added to a digest
type PendingDigestEntry struct {
	Notification channels.Notification
	Recipient    channels.Recipient
	ReceivedAt   time.Time
	RuleID       string
}

// NewNotificationDigestManager creates a new digest manager
func NewNotificationDigestManager(storage DigestStorage, ruleStorage DigestRuleStorage, scheduler *NotificationScheduler, manager NotificationManagerInterface, logger logger.Logger) *NotificationDigestManager {
	return &NotificationDigestManager{
		storage:         storage,
		ruleStorage:     ruleStorage,
		scheduler:       scheduler,
		manager:         manager,
		logger:          logger,
		digestTemplates: make(map[string]DigestTemplate),
		stopChan:        make(chan struct{}),
	}
}

// RegisterTemplate registers a digest template
func (ndm *NotificationDigestManager) RegisterTemplate(template DigestTemplate) {
	ndm.mu.Lock()
	defer ndm.mu.Unlock()
	ndm.digestTemplates[template.GetName()] = template
}

// CreateDigestRule creates a new digest rule
func (ndm *NotificationDigestManager) CreateDigestRule(ctx context.Context, rule *DigestRule) error {
	rule.ID = fmt.Sprintf("rule_%d", time.Now().UnixNano())
	rule.CreatedAt = time.Now()
	rule.IsActive = true

	if err := ndm.ruleStorage.Store(ctx, rule); err != nil {
		return err
	}

	ndm.logger.Info("Digest rule created",
		logger.String("rule_id", rule.ID),
		logger.String("name", rule.Name),
		logger.String("recipient_id", rule.RecipientID),
		logger.String("frequency", string(rule.Frequency)))

	return nil
}

// UpdateDigestRule updates an existing digest rule
func (ndm *NotificationDigestManager) UpdateDigestRule(ctx context.Context, rule *DigestRule) error {
	return ndm.ruleStorage.Update(ctx, rule)
}

// DeleteDigestRule deletes a digest rule
func (ndm *NotificationDigestManager) DeleteDigestRule(ctx context.Context, ruleID string) error {
	return ndm.ruleStorage.Delete(ctx, ruleID)
}

// GetDigestRules returns all digest rules for a recipient
func (ndm *NotificationDigestManager) GetDigestRules(ctx context.Context, recipientID string) ([]*DigestRule, error) {
	return ndm.ruleStorage.GetByRecipient(ctx, recipientID)
}

// ProcessNotificationForDigest processes a notification to see if it should be added to a digest
func (ndm *NotificationDigestManager) ProcessNotificationForDigest(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	// Get active rules for this recipient
	rules, err := ndm.ruleStorage.GetByRecipient(ctx, recipient.GetID())
	if err != nil {
		return err
	}

	// Check each rule to see if this notification matches
	for _, rule := range rules {
		if !rule.IsActive {
			continue
		}

		if ndm.matchesRule(ctx, notification, recipient, rule) {
			if err := ndm.addToDigest(ctx, notification, recipient, rule); err != nil {
				ndm.logger.Error("Failed to add notification to digest",
					logger.String("rule_id", rule.ID),
					logger.String("notification_id", notification.GetID()),
					logger.String("recipient_id", recipient.GetID()),
					logger.ErrorField(err))
			}
		}
	}

	return nil
}

// matchesRule checks if a notification matches a digest rule
func (ndm *NotificationDigestManager) matchesRule(ctx context.Context, notification channels.Notification, recipient channels.Recipient, rule *DigestRule) bool {
	// Check notification type
	if len(rule.NotificationTypes) > 0 {
		matches := false
		for _, notType := range rule.NotificationTypes {
			if notification.GetType() == notType {
				matches = true
				break
			}
		}
		if !matches {
			return false
		}
	}

	// Check custom condition if provided
	if rule.Condition != nil {
		return rule.Condition(ctx, notification, recipient)
	}

	return true
}

// addToDigest adds a notification to a digest
func (ndm *NotificationDigestManager) addToDigest(ctx context.Context, notification channels.Notification, recipient channels.Recipient, rule *DigestRule) error {
	// Find or create a digest for this rule and time period
	digest, err := ndm.findOrCreateDigest(ctx, recipient, rule)
	if err != nil {
		return err
	}

	// Add notification to digest
	entry := DigestEntry{
		NotificationID:   notification.GetID(),
		NotificationType: notification.GetType(),
		Title:            notification.GetTitle(),
		Message:          notification.GetMessage(),
		Data:             notification.GetData(),
		Priority:         notification.GetPriority(),
		CreatedAt:        time.Now(),
	}

	digest.Notifications = append(digest.Notifications, entry)

	// Sort notifications if specified
	if rule.SortBy != "" {
		ndm.sortDigestEntries(digest.Notifications, rule.SortBy, rule.SortOrder)
	}

	// Limit number of notifications if specified
	if rule.MaxNotifications > 0 && len(digest.Notifications) > rule.MaxNotifications {
		digest.Notifications = digest.Notifications[:rule.MaxNotifications]
	}

	// Update digest
	if err := ndm.storage.Update(ctx, digest); err != nil {
		return err
	}

	ndm.logger.Debug("Notification added to digest",
		logger.String("digest_id", digest.ID),
		logger.String("notification_id", notification.GetID()),
		logger.String("recipient_id", recipient.GetID()),
		logger.Int("total_notifications", len(digest.Notifications)))

	return nil
}

// findOrCreateDigest finds an existing digest or creates a new one
func (ndm *NotificationDigestManager) findOrCreateDigest(ctx context.Context, recipient channels.Recipient, rule *DigestRule) (*DigestNotification, error) {
	// Calculate the digest period based on frequency
	now := time.Now()
	var digestPeriod time.Time

	switch rule.Frequency {
	case DigestFrequencyHourly:
		digestPeriod = now.Truncate(time.Hour)
	case DigestFrequencyDaily:
		digestPeriod = now.Truncate(24 * time.Hour)
	case DigestFrequencyWeekly:
		// Start of week (Monday)
		days := int(now.Weekday())
		if days == 0 {
			days = 7
		}
		digestPeriod = now.AddDate(0, 0, -days+1).Truncate(24 * time.Hour)
	case DigestFrequencyMonthly:
		digestPeriod = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	case DigestFrequencyCustom:
		if rule.CustomInterval > 0 {
			digestPeriod = now.Truncate(rule.CustomInterval)
		} else {
			digestPeriod = now.Truncate(time.Hour)
		}
	default:
		digestPeriod = now.Truncate(time.Hour)
	}

	// Try to find existing digest for this period
	digests, err := ndm.storage.GetByRecipient(ctx, recipient.GetID())
	if err != nil {
		return nil, err
	}

	for _, digest := range digests {
		if digest.Status == DigestStatusPending &&
			digest.DigestType == rule.ID &&
			digest.ScheduledAt.Equal(digestPeriod) {
			return digest, nil
		}
	}

	// Create new digest
	digest := &DigestNotification{
		ID:            fmt.Sprintf("digest_%d_%s", time.Now().UnixNano(), rule.ID),
		RecipientID:   recipient.GetID(),
		DigestType:    rule.ID,
		Frequency:     rule.Frequency,
		Notifications: make([]DigestEntry, 0),
		CreatedAt:     now,
		ScheduledAt:   ndm.calculateNextSendTime(digestPeriod, rule.Frequency, rule.CustomInterval),
		Status:        DigestStatusPending,
		Metadata:      make(map[string]interface{}),
	}

	if err := ndm.storage.Store(ctx, digest); err != nil {
		return nil, err
	}

	ndm.logger.Info("New digest created",
		logger.String("digest_id", digest.ID),
		logger.String("rule_id", rule.ID),
		logger.String("recipient_id", recipient.GetID()),
		logger.Time("scheduled_at", digest.ScheduledAt))

	return digest, nil
}

// calculateNextSendTime calculates when a digest should be sent
func (ndm *NotificationDigestManager) calculateNextSendTime(digestPeriod time.Time, frequency DigestFrequency, customInterval time.Duration) time.Time {
	switch frequency {
	case DigestFrequencyHourly:
		return digestPeriod.Add(time.Hour)
	case DigestFrequencyDaily:
		return digestPeriod.Add(24 * time.Hour)
	case DigestFrequencyWeekly:
		return digestPeriod.Add(7 * 24 * time.Hour)
	case DigestFrequencyMonthly:
		return digestPeriod.AddDate(0, 1, 0)
	case DigestFrequencyCustom:
		if customInterval > 0 {
			return digestPeriod.Add(customInterval)
		}
		return digestPeriod.Add(time.Hour)
	default:
		return digestPeriod.Add(time.Hour)
	}
}

// sortDigestEntries sorts digest entries based on the specified criteria
func (ndm *NotificationDigestManager) sortDigestEntries(entries []DigestEntry, sortBy, sortOrder string) {
	sort.Slice(entries, func(i, j int) bool {
		var less bool

		switch sortBy {
		case "created_at":
			less = entries[i].CreatedAt.Before(entries[j].CreatedAt)
		case "priority":
			less = entries[i].Priority < entries[j].Priority
		case "type":
			less = entries[i].NotificationType < entries[j].NotificationType
		case "title":
			less = entries[i].Title < entries[j].Title
		default:
			less = entries[i].CreatedAt.Before(entries[j].CreatedAt)
		}

		if sortOrder == "desc" {
			return !less
		}
		return less
	})
}

// ProcessPendingDigests processes all pending digests that are ready to be sent
func (ndm *NotificationDigestManager) ProcessPendingDigests(ctx context.Context) error {
	digests, err := ndm.storage.GetPending(ctx, time.Now())
	if err != nil {
		return err
	}

	for _, digest := range digests {
		if err := ndm.sendDigest(ctx, digest); err != nil {
			ndm.logger.Error("Failed to send digest",
				logger.String("digest_id", digest.ID),
				logger.String("recipient_id", digest.RecipientID),
				logger.ErrorField(err))
		}
	}

	return nil
}

// sendDigest sends a digest notification
func (ndm *NotificationDigestManager) sendDigest(ctx context.Context, digest *DigestNotification) error {
	// Get the rule for this digest
	rule, err := ndm.ruleStorage.Get(ctx, digest.DigestType)
	if err != nil {
		return err
	}

	// Check if we have minimum notifications required
	if rule.MinNotifications > 0 && len(digest.Notifications) < rule.MinNotifications {
		ndm.logger.Debug("Digest skipped - not enough notifications",
			logger.String("digest_id", digest.ID),
			logger.Int("notification_count", len(digest.Notifications)),
			logger.Int("min_required", rule.MinNotifications))
		return nil
	}

	// Get recipient (this would need to be implemented based on your recipient storage)
	recipient, err := ndm.getRecipient(ctx, digest.RecipientID)
	if err != nil {
		return err
	}

	// Render digest using template
	template, exists := ndm.digestTemplates[rule.Template]
	if !exists {
		template = ndm.digestTemplates["default"]
	}

	if template == nil {
		return fmt.Errorf("no template found for digest")
	}

	notification, err := template.Render(ctx, digest, recipient)
	if err != nil {
		return err
	}

	// Send the digest notification
	channels := rule.Channels
	if len(channels) == 0 {
		channels = []string{"mail"} // Default to email
	}

	if err := ndm.manager.SendVia(ctx, notification, recipient, channels); err != nil {
		digest.Status = DigestStatusFailed
		ndm.storage.Update(ctx, digest)
		return err
	}

	// Mark digest as sent
	now := time.Now()
	digest.Status = DigestStatusSent
	digest.SentAt = &now
	if err := ndm.storage.Update(ctx, digest); err != nil {
		return err
	}

	ndm.logger.Info("Digest sent successfully",
		logger.String("digest_id", digest.ID),
		logger.String("recipient_id", digest.RecipientID),
		logger.Int("notification_count", len(digest.Notifications)))

	return nil
}

// getRecipient retrieves a recipient by ID (placeholder implementation)
func (ndm *NotificationDigestManager) getRecipient(ctx context.Context, recipientID string) (channels.Recipient, error) {
	// This would need to be implemented based on your recipient storage
	return NewFakeRecipient(recipientID), nil
}

// Start starts the digest processing
func (ndm *NotificationDigestManager) Start(ctx context.Context) error {
	ndm.mu.Lock()
	defer ndm.mu.Unlock()

	if ndm.running {
		return fmt.Errorf("digest manager is already running")
	}

	ndm.running = true

	// Start processing loop
	go ndm.processLoop(ctx)

	ndm.logger.Info("Notification digest manager started")
	return nil
}

// Stop stops the digest processing
func (ndm *NotificationDigestManager) Stop() error {
	ndm.mu.Lock()
	defer ndm.mu.Unlock()

	if !ndm.running {
		return fmt.Errorf("digest manager is not running")
	}

	ndm.running = false
	close(ndm.stopChan)

	ndm.logger.Info("Notification digest manager stopped")
	return nil
}

// processLoop is the main processing loop
func (ndm *NotificationDigestManager) processLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute) // Check every 5 minutes
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ndm.stopChan:
			return
		case <-ticker.C:
			if err := ndm.ProcessPendingDigests(ctx); err != nil {
				ndm.logger.Error("Failed to process pending digests", logger.ErrorField(err))
			}
		}
	}
}

// DefaultDigestTemplate is a basic digest template
type DefaultDigestTemplate struct {
	name string
}

// NewDefaultDigestTemplate creates a new default digest template
func NewDefaultDigestTemplate() *DefaultDigestTemplate {
	return &DefaultDigestTemplate{
		name: "default",
	}
}

// Render renders a digest notification
func (dt *DefaultDigestTemplate) Render(ctx context.Context, digest *DigestNotification, recipient channels.Recipient) (channels.Notification, error) {
	// Build digest content
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("You have %d new notifications:\n\n", len(digest.Notifications)))

	for i, entry := range digest.Notifications {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, entry.Title))
		if entry.Message != "" {
			sb.WriteString(fmt.Sprintf("   %s\n", entry.Message))
		}
		sb.WriteString("\n")
	}

	title := fmt.Sprintf("Digest: %d notifications", len(digest.Notifications))

	// Create notification
	notification := NewBaseNotification(
		digest.ID,
		"digest",
		title,
		sb.String(),
		map[string]interface{}{
			"digest_id":          digest.ID,
			"notification_count": len(digest.Notifications),
			"frequency":          digest.Frequency,
		},
		[]string{},
		1,
		false,
		0,
	)

	return notification, nil
}

// GetName returns the template name
func (dt *DefaultDigestTemplate) GetName() string {
	return dt.name
}

// GetSupportedChannels returns supported channels
func (dt *DefaultDigestTemplate) GetSupportedChannels() []string {
	return []string{"mail", "sms", "slack"}
}

// EmailDigestTemplate is a specialized template for email digests
type EmailDigestTemplate struct {
	name string
}

// NewEmailDigestTemplate creates a new email digest template
func NewEmailDigestTemplate() *EmailDigestTemplate {
	return &EmailDigestTemplate{
		name: "email",
	}
}

// Render renders an email digest notification
func (edt *EmailDigestTemplate) Render(ctx context.Context, digest *DigestNotification, recipient channels.Recipient) (channels.Notification, error) {
	// Build HTML email content
	var sb strings.Builder
	sb.WriteString("<html><body>")
	sb.WriteString(fmt.Sprintf("<h2>You have %d new notifications</h2>", len(digest.Notifications)))
	sb.WriteString("<ul>")

	for _, entry := range digest.Notifications {
		sb.WriteString("<li>")
		sb.WriteString(fmt.Sprintf("<strong>%s</strong>", entry.Title))
		if entry.Message != "" {
			sb.WriteString(fmt.Sprintf("<br>%s", entry.Message))
		}
		sb.WriteString(fmt.Sprintf("<br><small>%s</small>", entry.CreatedAt.Format("2006-01-02 15:04:05")))
		sb.WriteString("</li>")
	}

	sb.WriteString("</ul>")
	sb.WriteString("</body></html>")

	title := fmt.Sprintf("Digest: %d notifications", len(digest.Notifications))

	// Create notification with HTML content
	notification := NewBaseNotification(
		digest.ID,
		"digest",
		title,
		sb.String(),
		map[string]interface{}{
			"digest_id":          digest.ID,
			"notification_count": len(digest.Notifications),
			"frequency":          digest.Frequency,
			"html_content":       sb.String(),
		},
		[]string{},
		1,
		false,
		0,
	)

	return notification, nil
}

// GetName returns the template name
func (edt *EmailDigestTemplate) GetName() string {
	return edt.name
}

// GetSupportedChannels returns supported channels
func (edt *EmailDigestTemplate) GetSupportedChannels() []string {
	return []string{"mail"}
}

// DigestBuilder provides a fluent interface for creating digest rules
type DigestBuilder struct {
	rule *DigestRule
}

// NewDigestBuilder creates a new digest builder
func NewDigestBuilder(name, recipientID string) *DigestBuilder {
	return &DigestBuilder{
		rule: &DigestRule{
			Name:              name,
			RecipientID:       recipientID,
			NotificationTypes: []string{},
			Frequency:         DigestFrequencyDaily,
			MinNotifications:  1,
			MaxNotifications:  50,
			GroupBy:           []string{},
			SortBy:            "created_at",
			SortOrder:         "desc",
			Template:          "default",
			Channels:          []string{"mail"},
			IsActive:          true,
		},
	}
}

// ForTypes sets the notification types to include in the digest
func (db *DigestBuilder) ForTypes(types ...string) *DigestBuilder {
	db.rule.NotificationTypes = types
	return db
}

// WithFrequency sets the digest frequency
func (db *DigestBuilder) WithFrequency(frequency DigestFrequency) *DigestBuilder {
	db.rule.Frequency = frequency
	return db
}

// WithCustomInterval sets a custom interval for digest frequency
func (db *DigestBuilder) WithCustomInterval(interval time.Duration) *DigestBuilder {
	db.rule.Frequency = DigestFrequencyCustom
	db.rule.CustomInterval = interval
	return db
}

// WithMinNotifications sets the minimum number of notifications required
func (db *DigestBuilder) WithMinNotifications(min int) *DigestBuilder {
	db.rule.MinNotifications = min
	return db
}

// WithMaxNotifications sets the maximum number of notifications to include
func (db *DigestBuilder) WithMaxNotifications(max int) *DigestBuilder {
	db.rule.MaxNotifications = max
	return db
}

// SortBy sets the sorting criteria
func (db *DigestBuilder) SortBy(field, order string) *DigestBuilder {
	db.rule.SortBy = field
	db.rule.SortOrder = order
	return db
}

// WithTemplate sets the digest template
func (db *DigestBuilder) WithTemplate(template string) *DigestBuilder {
	db.rule.Template = template
	return db
}

// ViaChannels sets the channels to send digests through
func (db *DigestBuilder) ViaChannels(channels ...string) *DigestBuilder {
	db.rule.Channels = channels
	return db
}

// WithCondition sets a custom condition for including notifications
func (db *DigestBuilder) WithCondition(condition func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool) *DigestBuilder {
	db.rule.Condition = condition
	return db
}

// Build returns the digest rule
func (db *DigestBuilder) Build() *DigestRule {
	return db.rule
}

// Common digest helpers

// CreateDailyDigestRule creates a daily digest rule
func CreateDailyDigestRule(recipientID string, notificationTypes []string) *DigestRule {
	return NewDigestBuilder("Daily Digest", recipientID).
		ForTypes(notificationTypes...).
		WithFrequency(DigestFrequencyDaily).
		WithMinNotifications(1).
		WithMaxNotifications(20).
		SortBy("priority", "desc").
		Build()
}

// CreateWeeklyDigestRule creates a weekly digest rule
func CreateWeeklyDigestRule(recipientID string, notificationTypes []string) *DigestRule {
	return NewDigestBuilder("Weekly Digest", recipientID).
		ForTypes(notificationTypes...).
		WithFrequency(DigestFrequencyWeekly).
		WithMinNotifications(5).
		WithMaxNotifications(50).
		SortBy("created_at", "desc").
		Build()
}

// CreateHighPriorityDigestRule creates a digest rule for high priority notifications
func CreateHighPriorityDigestRule(recipientID string) *DigestRule {
	return NewDigestBuilder("High Priority Digest", recipientID).
		WithFrequency(DigestFrequencyHourly).
		WithMinNotifications(1).
		WithMaxNotifications(10).
		SortBy("priority", "desc").
		WithCondition(func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool {
			return notification.GetPriority() >= 3
		}).
		Build()
}
