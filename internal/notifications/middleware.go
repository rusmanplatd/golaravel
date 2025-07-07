package notifications

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// NotificationMiddleware represents a middleware function for notifications
type NotificationMiddleware func(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error

// MiddlewareNext represents the next function in the middleware chain
type MiddlewareNext func() error

// MiddlewareStack manages a stack of notification middlewares
type MiddlewareStack struct {
	middlewares []NotificationMiddleware
	logger      logger.Logger
}

// NewMiddlewareStack creates a new middleware stack
func NewMiddlewareStack(logger logger.Logger) *MiddlewareStack {
	return &MiddlewareStack{
		middlewares: make([]NotificationMiddleware, 0),
		logger:      logger,
	}
}

// Add adds a middleware to the stack
func (ms *MiddlewareStack) Add(middleware NotificationMiddleware) {
	ms.middlewares = append(ms.middlewares, middleware)
}

// Execute executes the middleware stack
func (ms *MiddlewareStack) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, final func() error) error {
	if len(ms.middlewares) == 0 {
		return final()
	}

	// Create the middleware chain
	var executeMiddleware func(int) error
	executeMiddleware = func(index int) error {
		if index >= len(ms.middlewares) {
			return final()
		}

		middleware := ms.middlewares[index]
		next := func() error {
			return executeMiddleware(index + 1)
		}

		return middleware(ctx, notification, recipient, next)
	}

	return executeMiddleware(0)
}

// FilterMiddleware filters notifications based on conditions
type FilterMiddleware struct {
	name      string
	condition func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool
	logger    logger.Logger
}

// NewFilterMiddleware creates a new filter middleware
func NewFilterMiddleware(name string, condition func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool, logger logger.Logger) *FilterMiddleware {
	return &FilterMiddleware{
		name:      name,
		condition: condition,
		logger:    logger,
	}
}

// Execute executes the filter middleware
func (fm *FilterMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	if !fm.condition(ctx, notification, recipient) {
		fm.logger.Debug("Notification filtered out",
			logger.String("filter", fm.name),
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()))
		return nil // Skip this notification
	}

	return next()
}

// TransformMiddleware transforms notifications
type TransformMiddleware struct {
	name        string
	transformer func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (channels.Notification, error)
	logger      logger.Logger
}

// NewTransformMiddleware creates a new transform middleware
func NewTransformMiddleware(name string, transformer func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (channels.Notification, error), logger logger.Logger) *TransformMiddleware {
	return &TransformMiddleware{
		name:        name,
		transformer: transformer,
		logger:      logger,
	}
}

// Execute executes the transform middleware
func (tm *TransformMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	transformedNotification, err := tm.transformer(ctx, notification, recipient)
	if err != nil {
		tm.logger.Error("Notification transformation failed",
			logger.String("transformer", tm.name),
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()),
			logger.ErrorField(err))
		return err
	}

	// Replace the notification in context for subsequent middlewares
	// Note: This requires the context to support notification replacement
	ctx = context.WithValue(ctx, "transformed_notification", transformedNotification)

	return next()
}

// LoggingMiddleware logs notification sending
type LoggingMiddleware struct {
	logger logger.Logger
	level  LogLevel
}

// LogLevel represents logging levels
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(logger logger.Logger, level LogLevel) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: logger,
		level:  level,
	}
}

// Execute executes the logging middleware
func (lm *LoggingMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	start := time.Now()

	// Log before sending
	lm.logMessage("Sending notification",
		logger.String("notification_id", notification.GetID()),
		logger.String("notification_type", notification.GetType()),
		logger.String("recipient_id", recipient.GetID()),
		logger.String("title", notification.GetTitle()))

	err := next()
	duration := time.Since(start)

	// Log after sending
	if err != nil {
		lm.logger.Error("Notification sending failed",
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()),
			logger.Duration("duration", duration),
			logger.ErrorField(err))
	} else {
		lm.logMessage("Notification sent successfully",
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()),
			logger.Duration("duration", duration))
	}

	return err
}

// logMessage logs a message at the configured level
func (lm *LoggingMiddleware) logMessage(msg string, fields ...logger.Field) {
	switch lm.level {
	case LogLevelDebug:
		lm.logger.Debug(msg, fields...)
	case LogLevelInfo:
		lm.logger.Info(msg, fields...)
	case LogLevelWarn:
		lm.logger.Warn(msg, fields...)
	case LogLevelError:
		lm.logger.Error(msg, fields...)
	default:
		lm.logger.Info(msg, fields...)
	}
}

// RateLimitingMiddleware applies rate limiting to notifications
type RateLimitingMiddleware struct {
	limiter *RateLimiter
	limit   *RateLimit
	logger  logger.Logger
}

// NewRateLimitingMiddleware creates a new rate limiting middleware
func NewRateLimitingMiddleware(limiter *RateLimiter, limit *RateLimit, logger logger.Logger) *RateLimitingMiddleware {
	return &RateLimitingMiddleware{
		limiter: limiter,
		limit:   limit,
		logger:  logger,
	}
}

// Execute executes the rate limiting middleware
func (rlm *RateLimitingMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	if err := rlm.limiter.Wait(ctx, rlm.limit); err != nil {
		rlm.logger.Warn("Rate limit exceeded",
			logger.String("notification_id", notification.GetID()),
			logger.String("recipient_id", recipient.GetID()),
			logger.ErrorField(err))
		return err
	}

	return next()
}

// ValidationMiddleware validates notifications and recipients
type ValidationMiddleware struct {
	validators []NotificationValidator
	logger     logger.Logger
}

// NotificationValidator validates notifications
type NotificationValidator interface {
	Validate(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error
	GetName() string
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware(logger logger.Logger, validators ...NotificationValidator) *ValidationMiddleware {
	return &ValidationMiddleware{
		validators: validators,
		logger:     logger,
	}
}

// Execute executes the validation middleware
func (vm *ValidationMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	for _, validator := range vm.validators {
		if err := validator.Validate(ctx, notification, recipient); err != nil {
			vm.logger.Error("Notification validation failed",
				logger.String("validator", validator.GetName()),
				logger.String("notification_id", notification.GetID()),
				logger.String("recipient_id", recipient.GetID()),
				logger.ErrorField(err))
			return fmt.Errorf("validation failed (%s): %w", validator.GetName(), err)
		}
	}

	return next()
}

// ContentFilterMiddleware filters content based on rules
type ContentFilterMiddleware struct {
	rules  []ContentRule
	logger logger.Logger
}

// ContentRule defines content filtering rules
type ContentRule interface {
	Apply(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (allowed bool, reason string)
	GetName() string
}

// NewContentFilterMiddleware creates a new content filter middleware
func NewContentFilterMiddleware(logger logger.Logger, rules ...ContentRule) *ContentFilterMiddleware {
	return &ContentFilterMiddleware{
		rules:  rules,
		logger: logger,
	}
}

// Execute executes the content filter middleware
func (cfm *ContentFilterMiddleware) Execute(ctx context.Context, notification channels.Notification, recipient channels.Recipient, next MiddlewareNext) error {
	for _, rule := range cfm.rules {
		allowed, reason := rule.Apply(ctx, notification, recipient)
		if !allowed {
			cfm.logger.Warn("Notification blocked by content filter",
				logger.String("rule", rule.GetName()),
				logger.String("reason", reason),
				logger.String("notification_id", notification.GetID()),
				logger.String("recipient_id", recipient.GetID()))
			return nil // Block the notification
		}
	}

	return next()
}

// Common validators

// RequiredFieldsValidator validates that required fields are present
type RequiredFieldsValidator struct {
	requiredFields []string
}

// NewRequiredFieldsValidator creates a new required fields validator
func NewRequiredFieldsValidator(fields ...string) *RequiredFieldsValidator {
	return &RequiredFieldsValidator{
		requiredFields: fields,
	}
}

// Validate validates required fields
func (rfv *RequiredFieldsValidator) Validate(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	for _, field := range rfv.requiredFields {
		switch field {
		case "title":
			if notification.GetTitle() == "" {
				return fmt.Errorf("title is required")
			}
		case "message":
			if notification.GetMessage() == "" {
				return fmt.Errorf("message is required")
			}
		case "recipient_id":
			if recipient.GetID() == "" {
				return fmt.Errorf("recipient ID is required")
			}
		}
	}
	return nil
}

// GetName returns the validator name
func (rfv *RequiredFieldsValidator) GetName() string {
	return "required_fields"
}

// ContentLengthValidator validates content length
type ContentLengthValidator struct {
	maxTitleLength   int
	maxMessageLength int
}

// NewContentLengthValidator creates a new content length validator
func NewContentLengthValidator(maxTitle, maxMessage int) *ContentLengthValidator {
	return &ContentLengthValidator{
		maxTitleLength:   maxTitle,
		maxMessageLength: maxMessage,
	}
}

// Validate validates content length
func (clv *ContentLengthValidator) Validate(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	if len(notification.GetTitle()) > clv.maxTitleLength {
		return fmt.Errorf("title too long: %d characters (max %d)", len(notification.GetTitle()), clv.maxTitleLength)
	}

	if len(notification.GetMessage()) > clv.maxMessageLength {
		return fmt.Errorf("message too long: %d characters (max %d)", len(notification.GetMessage()), clv.maxMessageLength)
	}

	return nil
}

// GetName returns the validator name
func (clv *ContentLengthValidator) GetName() string {
	return "content_length"
}

// Common content rules

// ProfanityFilterRule filters profanity from notifications
type ProfanityFilterRule struct {
	bannedWords []string
}

// NewProfanityFilterRule creates a new profanity filter rule
func NewProfanityFilterRule(bannedWords ...string) *ProfanityFilterRule {
	return &ProfanityFilterRule{
		bannedWords: bannedWords,
	}
}

// Apply applies the profanity filter
func (pfr *ProfanityFilterRule) Apply(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (bool, string) {
	content := strings.ToLower(notification.GetTitle() + " " + notification.GetMessage())

	for _, word := range pfr.bannedWords {
		if strings.Contains(content, strings.ToLower(word)) {
			return false, fmt.Sprintf("contains banned word: %s", word)
		}
	}

	return true, ""
}

// GetName returns the rule name
func (pfr *ProfanityFilterRule) GetName() string {
	return "profanity_filter"
}

// SpamFilterRule filters spam notifications
type SpamFilterRule struct {
	spamKeywords []string
	threshold    int
}

// NewSpamFilterRule creates a new spam filter rule
func NewSpamFilterRule(threshold int, keywords ...string) *SpamFilterRule {
	return &SpamFilterRule{
		spamKeywords: keywords,
		threshold:    threshold,
	}
}

// Apply applies the spam filter
func (sfr *SpamFilterRule) Apply(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (bool, string) {
	content := strings.ToLower(notification.GetTitle() + " " + notification.GetMessage())
	score := 0

	for _, keyword := range sfr.spamKeywords {
		if strings.Contains(content, strings.ToLower(keyword)) {
			score++
		}
	}

	if score >= sfr.threshold {
		return false, fmt.Sprintf("spam score too high: %d (threshold: %d)", score, sfr.threshold)
	}

	return true, ""
}

// GetName returns the rule name
func (sfr *SpamFilterRule) GetName() string {
	return "spam_filter"
}

// Common middleware factories

// CreateQuietHoursFilter creates a filter for quiet hours
func CreateQuietHoursFilter(logger logger.Logger) NotificationMiddleware {
	return NewFilterMiddleware(
		"quiet_hours",
		func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool {
			return !recipient.IsInQuietHours()
		},
		logger,
	).Execute
}

// CreateChannelEnabledFilter creates a filter for enabled channels
func CreateChannelEnabledFilter(channel string, logger logger.Logger) NotificationMiddleware {
	return NewFilterMiddleware(
		"channel_enabled",
		func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool {
			return recipient.IsChannelEnabled(channel)
		},
		logger,
	).Execute
}

// CreatePriorityFilter creates a filter based on notification priority
func CreatePriorityFilter(minPriority int, logger logger.Logger) NotificationMiddleware {
	return NewFilterMiddleware(
		"priority_filter",
		func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool {
			return notification.GetPriority() >= minPriority
		},
		logger,
	).Execute
}

// CreateNotificationTypeFilter creates a filter based on notification type
func CreateNotificationTypeFilter(allowedTypes []string, logger logger.Logger) NotificationMiddleware {
	return NewFilterMiddleware(
		"type_filter",
		func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) bool {
			notificationType := notification.GetType()
			for _, allowedType := range allowedTypes {
				if notificationType == allowedType {
					return true
				}
			}
			return false
		},
		logger,
	).Execute
}

// CreatePersonalizationTransformer creates a transformer for personalization
func CreatePersonalizationTransformer(logger logger.Logger) NotificationMiddleware {
	return NewTransformMiddleware(
		"personalization",
		func(ctx context.Context, notification channels.Notification, recipient channels.Recipient) (channels.Notification, error) {
			// Get recipient preferences
			preferences := recipient.GetPreferences()

			// Create a personalized copy of the notification
			data := notification.GetData()
			if data == nil {
				data = make(map[string]interface{})
			}

			// Add recipient-specific data
			data["recipient_name"] = preferences["name"]
			data["recipient_locale"] = preferences["locale"]
			data["recipient_timezone"] = preferences["timezone"]

			// Create new notification with personalized data
			personalizedNotification := NewBaseNotification(
				notification.GetID(),
				notification.GetType(),
				notification.GetTitle(),
				notification.GetMessage(),
				data,
				[]string{}, // Will be set by the manager
				notification.GetPriority(),
				notification.ShouldQueue(),
				notification.GetDelay(),
			)

			return personalizedNotification, nil
		},
		logger,
	).Execute
}

// MiddlewareManager manages notification middlewares
type MiddlewareManager struct {
	globalStack   *MiddlewareStack
	channelStacks map[string]*MiddlewareStack
	logger        logger.Logger
}

// NewMiddlewareManager creates a new middleware manager
func NewMiddlewareManager(logger logger.Logger) *MiddlewareManager {
	return &MiddlewareManager{
		globalStack:   NewMiddlewareStack(logger),
		channelStacks: make(map[string]*MiddlewareStack),
		logger:        logger,
	}
}

// AddGlobalMiddleware adds a global middleware
func (mm *MiddlewareManager) AddGlobalMiddleware(middleware NotificationMiddleware) {
	mm.globalStack.Add(middleware)
}

// AddChannelMiddleware adds a channel-specific middleware
func (mm *MiddlewareManager) AddChannelMiddleware(channel string, middleware NotificationMiddleware) {
	if mm.channelStacks[channel] == nil {
		mm.channelStacks[channel] = NewMiddlewareStack(mm.logger)
	}
	mm.channelStacks[channel].Add(middleware)
}

// ExecuteMiddlewares executes middlewares for a notification
func (mm *MiddlewareManager) ExecuteMiddlewares(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channel string, final func() error) error {
	// Execute global middlewares first
	return mm.globalStack.Execute(ctx, notification, recipient, func() error {
		// Then execute channel-specific middlewares
		if channelStack, exists := mm.channelStacks[channel]; exists {
			return channelStack.Execute(ctx, notification, recipient, final)
		}
		return final()
	})
}

// SetupDefaultMiddlewares sets up common middleware configurations
func (mm *MiddlewareManager) SetupDefaultMiddlewares() {
	// Add global logging middleware
	mm.AddGlobalMiddleware(NewLoggingMiddleware(mm.logger, LogLevelInfo).Execute)

	// Add global validation middleware
	validators := []NotificationValidator{
		NewRequiredFieldsValidator("title", "message", "recipient_id"),
		NewContentLengthValidator(100, 1000),
	}
	mm.AddGlobalMiddleware(NewValidationMiddleware(mm.logger, validators...).Execute)

	// Add global content filter middleware
	rules := []ContentRule{
		NewProfanityFilterRule("spam", "scam", "fraud"),
		NewSpamFilterRule(3, "urgent", "limited time", "act now", "free money"),
	}
	mm.AddGlobalMiddleware(NewContentFilterMiddleware(mm.logger, rules...).Execute)

	// Add quiet hours filter
	mm.AddGlobalMiddleware(CreateQuietHoursFilter(mm.logger))

	// Add personalization transformer
	mm.AddGlobalMiddleware(CreatePersonalizationTransformer(mm.logger))

	// Add channel-specific rate limiting
	strictLimit := StrictRateLimit()
	limiter := NewRateLimiter()

	// Rate limit SMS more strictly
	mm.AddChannelMiddleware("sms", NewRateLimitingMiddleware(limiter, strictLimit, mm.logger).Execute)

	// Rate limit email less strictly
	emailLimit := DefaultRateLimit()
	mm.AddChannelMiddleware("mail", NewRateLimitingMiddleware(limiter, emailLimit, mm.logger).Execute)
}
