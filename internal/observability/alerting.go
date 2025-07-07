package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// AlertLevel represents the severity level of an alert
type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelCritical AlertLevel = "critical"
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusActive   AlertStatus = "active"
	AlertStatusResolved AlertStatus = "resolved"
	AlertStatusSilenced AlertStatus = "silenced"
)

// Alert represents an alert instance
type Alert struct {
	ID          string                 `json:"id"`
	RuleID      string                 `json:"rule_id"`
	RuleName    string                 `json:"rule_name"`
	Level       AlertLevel             `json:"level"`
	Status      AlertStatus            `json:"status"`
	Message     string                 `json:"message"`
	Description string                 `json:"description"`
	Source      string                 `json:"source"`
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]string      `json:"annotations"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
	SilencedAt  *time.Time             `json:"silenced_at,omitempty"`
	SilenceID   string                 `json:"silence_id,omitempty"`
	Count       int                    `json:"count"`
	LastFired   time.Time              `json:"last_fired"`
}

// AlertRule defines conditions for triggering alerts
type AlertRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Enabled     bool              `json:"enabled"`
	Level       AlertLevel        `json:"level"`
	Query       string            `json:"query"`
	Condition   AlertCondition    `json:"condition"`
	Duration    time.Duration     `json:"duration"`
	Interval    time.Duration     `json:"interval"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Channels    []string          `json:"channels"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	LastRun     *time.Time        `json:"last_run,omitempty"`
	NextRun     *time.Time        `json:"next_run,omitempty"`
}

// AlertCondition defines the condition for triggering an alert
type AlertCondition struct {
	Type      string      `json:"type"`      // "threshold", "change", "absence"
	Operator  string      `json:"operator"`  // "gt", "lt", "eq", "ne", "gte", "lte"
	Value     interface{} `json:"value"`     // threshold value
	Threshold float64     `json:"threshold"` // for numeric comparisons
}

// AlertSilence represents a silence rule
type AlertSilence struct {
	ID        string         `json:"id"`
	Matchers  []AlertMatcher `json:"matchers"`
	Comment   string         `json:"comment"`
	CreatedBy string         `json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	StartsAt  time.Time      `json:"starts_at"`
	EndsAt    time.Time      `json:"ends_at"`
	Status    AlertStatus    `json:"status"`
}

// AlertMatcher defines criteria for matching alerts
type AlertMatcher struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	IsRegex bool   `json:"is_regex"`
	IsEqual bool   `json:"is_equal"`
}

// NotificationChannel defines how alerts are sent
type NotificationChannel interface {
	Name() string
	Send(ctx context.Context, alert Alert) error
	Test(ctx context.Context) error
	Close() error
}

// AlertManager manages alert rules, notifications, and silences
type AlertManager interface {
	AddRule(rule AlertRule) error
	RemoveRule(ruleID string) error
	GetRule(ruleID string) (*AlertRule, error)
	ListRules() []AlertRule
	UpdateRule(rule AlertRule) error

	AddChannel(channel NotificationChannel) error
	RemoveChannel(name string) error
	GetChannel(name string) NotificationChannel
	ListChannels() []string

	CreateSilence(silence AlertSilence) error
	RemoveSilence(silenceID string) error
	GetSilence(silenceID string) (*AlertSilence, error)
	ListSilences() []AlertSilence

	GetAlert(alertID string) (*Alert, error)
	ListAlerts(filters map[string]string) []Alert
	ResolveAlert(alertID string) error

	Start(ctx context.Context) error
	Stop() error
}

// DefaultAlertManager implements AlertManager
type DefaultAlertManager struct {
	rules        map[string]AlertRule
	channels     map[string]NotificationChannel
	silences     map[string]AlertSilence
	alerts       map[string]Alert
	activeAlerts map[string]Alert

	metricsCollector MetricsCollector
	healthAggregator HealthAggregator

	mu       sync.RWMutex
	stopChan chan struct{}
	running  bool

	config AlertManagerConfig
}

// AlertManagerConfig configures the alert manager
type AlertManagerConfig struct {
	EvaluationInterval time.Duration
	RetentionPeriod    time.Duration
	MaxAlerts          int
	GroupWait          time.Duration
	GroupInterval      time.Duration
	RepeatInterval     time.Duration
}

// NewDefaultAlertManager creates a new default alert manager
func NewDefaultAlertManager(
	metricsCollector MetricsCollector,
	healthAggregator HealthAggregator,
	config AlertManagerConfig,
) *DefaultAlertManager {
	if config.EvaluationInterval == 0 {
		config.EvaluationInterval = 30 * time.Second
	}
	if config.RetentionPeriod == 0 {
		config.RetentionPeriod = 24 * time.Hour
	}
	if config.MaxAlerts == 0 {
		config.MaxAlerts = 1000
	}
	if config.GroupWait == 0 {
		config.GroupWait = 10 * time.Second
	}
	if config.GroupInterval == 0 {
		config.GroupInterval = 5 * time.Minute
	}
	if config.RepeatInterval == 0 {
		config.RepeatInterval = 12 * time.Hour
	}

	return &DefaultAlertManager{
		rules:            make(map[string]AlertRule),
		channels:         make(map[string]NotificationChannel),
		silences:         make(map[string]AlertSilence),
		alerts:           make(map[string]Alert),
		activeAlerts:     make(map[string]Alert),
		metricsCollector: metricsCollector,
		healthAggregator: healthAggregator,
		config:           config,
	}
}

// AddRule adds an alert rule
func (am *DefaultAlertManager) AddRule(rule AlertRule) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if rule.ID == "" {
		rule.ID = ulid.Make().String()
	}

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	am.rules[rule.ID] = rule
	return nil
}

// RemoveRule removes an alert rule
func (am *DefaultAlertManager) RemoveRule(ruleID string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	delete(am.rules, ruleID)
	return nil
}

// GetRule gets an alert rule
func (am *DefaultAlertManager) GetRule(ruleID string) (*AlertRule, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	rule, exists := am.rules[ruleID]
	if !exists {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	return &rule, nil
}

// ListRules lists all alert rules
func (am *DefaultAlertManager) ListRules() []AlertRule {
	am.mu.RLock()
	defer am.mu.RUnlock()

	rules := make([]AlertRule, 0, len(am.rules))
	for _, rule := range am.rules {
		rules = append(rules, rule)
	}

	return rules
}

// UpdateRule updates an alert rule
func (am *DefaultAlertManager) UpdateRule(rule AlertRule) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.rules[rule.ID]; !exists {
		return fmt.Errorf("rule not found: %s", rule.ID)
	}

	rule.UpdatedAt = time.Now()
	am.rules[rule.ID] = rule
	return nil
}

// AddChannel adds a notification channel
func (am *DefaultAlertManager) AddChannel(channel NotificationChannel) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.channels[channel.Name()] = channel
	return nil
}

// RemoveChannel removes a notification channel
func (am *DefaultAlertManager) RemoveChannel(name string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if channel, exists := am.channels[name]; exists {
		channel.Close()
		delete(am.channels, name)
	}

	return nil
}

// GetChannel gets a notification channel
func (am *DefaultAlertManager) GetChannel(name string) NotificationChannel {
	am.mu.RLock()
	defer am.mu.RUnlock()

	return am.channels[name]
}

// ListChannels lists all notification channels
func (am *DefaultAlertManager) ListChannels() []string {
	am.mu.RLock()
	defer am.mu.RUnlock()

	channels := make([]string, 0, len(am.channels))
	for name := range am.channels {
		channels = append(channels, name)
	}

	return channels
}

// CreateSilence creates an alert silence
func (am *DefaultAlertManager) CreateSilence(silence AlertSilence) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if silence.ID == "" {
		silence.ID = ulid.Make().String()
	}

	silence.CreatedAt = time.Now()
	silence.UpdatedAt = time.Now()
	silence.Status = AlertStatusActive

	am.silences[silence.ID] = silence
	return nil
}

// RemoveSilence removes an alert silence
func (am *DefaultAlertManager) RemoveSilence(silenceID string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	delete(am.silences, silenceID)
	return nil
}

// GetSilence gets an alert silence
func (am *DefaultAlertManager) GetSilence(silenceID string) (*AlertSilence, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	silence, exists := am.silences[silenceID]
	if !exists {
		return nil, fmt.Errorf("silence not found: %s", silenceID)
	}

	return &silence, nil
}

// ListSilences lists all alert silences
func (am *DefaultAlertManager) ListSilences() []AlertSilence {
	am.mu.RLock()
	defer am.mu.RUnlock()

	silences := make([]AlertSilence, 0, len(am.silences))
	for _, silence := range am.silences {
		silences = append(silences, silence)
	}

	return silences
}

// GetAlert gets an alert
func (am *DefaultAlertManager) GetAlert(alertID string) (*Alert, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return nil, fmt.Errorf("alert not found: %s", alertID)
	}

	return &alert, nil
}

// ListAlerts lists alerts with optional filters
func (am *DefaultAlertManager) ListAlerts(filters map[string]string) []Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make([]Alert, 0, len(am.alerts))
	for _, alert := range am.alerts {
		if am.matchesFilters(alert, filters) {
			alerts = append(alerts, alert)
		}
	}

	return alerts
}

// ResolveAlert resolves an alert
func (am *DefaultAlertManager) ResolveAlert(alertID string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert not found: %s", alertID)
	}

	now := time.Now()
	alert.Status = AlertStatusResolved
	alert.ResolvedAt = &now
	alert.UpdatedAt = now

	am.alerts[alertID] = alert
	delete(am.activeAlerts, alertID)

	return nil
}

// Start starts the alert manager
func (am *DefaultAlertManager) Start(ctx context.Context) error {
	am.mu.Lock()
	if am.running {
		am.mu.Unlock()
		return nil
	}
	am.running = true
	am.stopChan = make(chan struct{})
	am.mu.Unlock()

	go am.evaluationLoop(ctx)
	go am.cleanupLoop(ctx)

	return nil
}

// Stop stops the alert manager
func (am *DefaultAlertManager) Stop() error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if !am.running {
		return nil
	}

	am.running = false
	close(am.stopChan)

	// Close all channels
	for _, channel := range am.channels {
		channel.Close()
	}

	return nil
}

// evaluationLoop runs the rule evaluation loop
func (am *DefaultAlertManager) evaluationLoop(ctx context.Context) {
	ticker := time.NewTicker(am.config.EvaluationInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-am.stopChan:
			return
		case <-ticker.C:
			am.evaluateRules(ctx)
		}
	}
}

// cleanupLoop runs the cleanup loop
func (am *DefaultAlertManager) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-am.stopChan:
			return
		case <-ticker.C:
			am.cleanup()
		}
	}
}

// evaluateRules evaluates all alert rules
func (am *DefaultAlertManager) evaluateRules(ctx context.Context) {
	am.mu.RLock()
	rules := make([]AlertRule, 0, len(am.rules))
	for _, rule := range am.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	am.mu.RUnlock()

	for _, rule := range rules {
		am.evaluateRule(ctx, rule)
	}
}

// evaluateRule evaluates a single alert rule
func (am *DefaultAlertManager) evaluateRule(ctx context.Context, rule AlertRule) {
	now := time.Now()

	// Check if it's time to run this rule
	if rule.NextRun != nil && now.Before(*rule.NextRun) {
		return
	}

	// Update rule execution time
	am.mu.Lock()
	rule.LastRun = &now
	nextRun := now.Add(rule.Interval)
	rule.NextRun = &nextRun
	am.rules[rule.ID] = rule
	am.mu.Unlock()

	// Evaluate the rule condition
	triggered, value, err := am.evaluateCondition(ctx, rule)
	if err != nil {
		// Log error but don't create alert
		return
	}

	if triggered {
		am.createOrUpdateAlert(rule, value)
	} else {
		am.resolveRuleAlerts(rule.ID)
	}
}

// evaluateCondition evaluates a rule condition
func (am *DefaultAlertManager) evaluateCondition(ctx context.Context, rule AlertRule) (bool, interface{}, error) {
	// This is a simplified implementation
	// In a real implementation, you would parse the query and evaluate it
	// against the metrics collector or health aggregator

	switch rule.Query {
	case "health_check_failed":
		healthReport := am.healthAggregator.CheckAll(ctx)
		return healthReport.Status != HealthStatusHealthy, healthReport.Status, nil

	case "response_time_high":
		// Mock evaluation - in real implementation, query metrics
		return rule.Condition.Threshold > 0 && 150.0 > rule.Condition.Threshold, 150.0, nil

	default:
		// Default to not triggered
		return false, nil, nil
	}
}

// createOrUpdateAlert creates or updates an alert
func (am *DefaultAlertManager) createOrUpdateAlert(rule AlertRule, value interface{}) {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Look for existing alert for this rule
	var existingAlert *Alert
	for _, alert := range am.activeAlerts {
		if alert.RuleID == rule.ID {
			existingAlert = &alert
			break
		}
	}

	now := time.Now()

	if existingAlert != nil {
		// Update existing alert
		existingAlert.Count++
		existingAlert.LastFired = now
		existingAlert.UpdatedAt = now
		existingAlert.Metadata["value"] = value

		am.alerts[existingAlert.ID] = *existingAlert
		am.activeAlerts[existingAlert.ID] = *existingAlert
	} else {
		// Create new alert
		alert := Alert{
			ID:          ulid.Make().String(),
			RuleID:      rule.ID,
			RuleName:    rule.Name,
			Level:       rule.Level,
			Status:      AlertStatusActive,
			Message:     am.buildAlertMessage(rule, value),
			Description: rule.Description,
			Source:      "alert_manager",
			Labels:      rule.Labels,
			Annotations: rule.Annotations,
			Metadata:    map[string]interface{}{"value": value},
			CreatedAt:   now,
			UpdatedAt:   now,
			Count:       1,
			LastFired:   now,
		}

		// Check if alert should be silenced
		if !am.isAlertSilenced(alert) {
			am.alerts[alert.ID] = alert
			am.activeAlerts[alert.ID] = alert

			// Send notifications
			go am.sendNotifications(context.Background(), alert, rule)
		}
	}
}

// resolveRuleAlerts resolves all alerts for a rule
func (am *DefaultAlertManager) resolveRuleAlerts(ruleID string) {
	am.mu.Lock()
	defer am.mu.Unlock()

	now := time.Now()

	for alertID, alert := range am.activeAlerts {
		if alert.RuleID == ruleID {
			alert.Status = AlertStatusResolved
			alert.ResolvedAt = &now
			alert.UpdatedAt = now

			am.alerts[alertID] = alert
			delete(am.activeAlerts, alertID)
		}
	}
}

// buildAlertMessage builds the alert message
func (am *DefaultAlertManager) buildAlertMessage(rule AlertRule, value interface{}) string {
	message := rule.Name
	if rule.Annotations["summary"] != "" {
		message = rule.Annotations["summary"]
	}

	// Replace template variables
	message = strings.ReplaceAll(message, "{{.Value}}", fmt.Sprintf("%v", value))
	message = strings.ReplaceAll(message, "{{.RuleName}}", rule.Name)

	return message
}

// isAlertSilenced checks if an alert is silenced
func (am *DefaultAlertManager) isAlertSilenced(alert Alert) bool {
	now := time.Now()

	for _, silence := range am.silences {
		if silence.Status != AlertStatusActive {
			continue
		}

		if now.Before(silence.StartsAt) || now.After(silence.EndsAt) {
			continue
		}

		if am.alertMatchesSilence(alert, silence) {
			return true
		}
	}

	return false
}

// alertMatchesSilence checks if an alert matches a silence
func (am *DefaultAlertManager) alertMatchesSilence(alert Alert, silence AlertSilence) bool {
	for _, matcher := range silence.Matchers {
		labelValue, exists := alert.Labels[matcher.Name]
		if !exists {
			return false
		}

		if matcher.IsEqual {
			if labelValue != matcher.Value {
				return false
			}
		} else {
			if labelValue == matcher.Value {
				return false
			}
		}
	}

	return true
}

// sendNotifications sends notifications for an alert
func (am *DefaultAlertManager) sendNotifications(ctx context.Context, alert Alert, rule AlertRule) {
	am.mu.RLock()
	channels := make([]NotificationChannel, 0, len(rule.Channels))
	for _, channelName := range rule.Channels {
		if channel, exists := am.channels[channelName]; exists {
			channels = append(channels, channel)
		}
	}
	am.mu.RUnlock()

	for _, channel := range channels {
		go func(ch NotificationChannel) {
			if err := ch.Send(ctx, alert); err != nil {
				// Log error but don't fail
			}
		}(channel)
	}
}

// matchesFilters checks if an alert matches the provided filters
func (am *DefaultAlertManager) matchesFilters(alert Alert, filters map[string]string) bool {
	if len(filters) == 0 {
		return true
	}

	for key, value := range filters {
		switch key {
		case "status":
			if string(alert.Status) != value {
				return false
			}
		case "level":
			if string(alert.Level) != value {
				return false
			}
		case "rule_id":
			if alert.RuleID != value {
				return false
			}
		default:
			// Check labels
			if labelValue, exists := alert.Labels[key]; !exists || labelValue != value {
				return false
			}
		}
	}

	return true
}

// cleanup removes old alerts and silences
func (am *DefaultAlertManager) cleanup() {
	am.mu.Lock()
	defer am.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-am.config.RetentionPeriod)

	// Remove old resolved alerts
	for alertID, alert := range am.alerts {
		if alert.Status == AlertStatusResolved && alert.UpdatedAt.Before(cutoff) {
			delete(am.alerts, alertID)
		}
	}

	// Remove expired silences
	for silenceID, silence := range am.silences {
		if now.After(silence.EndsAt) {
			delete(am.silences, silenceID)
		}
	}

	// Limit total alerts
	if len(am.alerts) > am.config.MaxAlerts {
		// Remove oldest alerts
		type alertWithTime struct {
			id   string
			time time.Time
		}

		var alertTimes []alertWithTime
		for id, alert := range am.alerts {
			if alert.Status == AlertStatusResolved {
				alertTimes = append(alertTimes, alertWithTime{id: id, time: alert.UpdatedAt})
			}
		}

		// Sort by time and remove oldest
		if len(alertTimes) > 0 {
			// Simple bubble sort for demonstration
			for i := 0; i < len(alertTimes)-1; i++ {
				for j := 0; j < len(alertTimes)-i-1; j++ {
					if alertTimes[j].time.After(alertTimes[j+1].time) {
						alertTimes[j], alertTimes[j+1] = alertTimes[j+1], alertTimes[j]
					}
				}
			}

			excess := len(am.alerts) - am.config.MaxAlerts
			for i := 0; i < excess && i < len(alertTimes); i++ {
				delete(am.alerts, alertTimes[i].id)
			}
		}
	}
}

// Common notification channels

// EmailChannel sends alerts via email
type EmailChannel struct {
	name     string
	smtpHost string
	smtpPort int
	username string
	password string
	from     string
	to       []string
	subject  string
}

// NewEmailChannel creates a new email notification channel
func NewEmailChannel(name, smtpHost string, smtpPort int, username, password, from string, to []string) *EmailChannel {
	return &EmailChannel{
		name:     name,
		smtpHost: smtpHost,
		smtpPort: smtpPort,
		username: username,
		password: password,
		from:     from,
		to:       to,
		subject:  "Alert Notification",
	}
}

// Name returns the channel name
func (ec *EmailChannel) Name() string {
	return ec.name
}

// Send sends an alert via email
func (ec *EmailChannel) Send(ctx context.Context, alert Alert) error {
	auth := smtp.PlainAuth("", ec.username, ec.password, ec.smtpHost)

	body := fmt.Sprintf(`
Subject: %s - %s
From: %s
To: %s

Alert: %s
Level: %s
Status: %s
Message: %s
Description: %s
Created: %s
Source: %s

Labels:
%s

Annotations:
%s
`, ec.subject, alert.RuleName, ec.from, strings.Join(ec.to, ", "),
		alert.RuleName, alert.Level, alert.Status, alert.Message, alert.Description,
		alert.CreatedAt.Format(time.RFC3339), alert.Source,
		formatMap(alert.Labels), formatMap(alert.Annotations))

	addr := fmt.Sprintf("%s:%d", ec.smtpHost, ec.smtpPort)
	return smtp.SendMail(addr, auth, ec.from, ec.to, []byte(body))
}

// Test tests the email channel
func (ec *EmailChannel) Test(ctx context.Context) error {
	testAlert := Alert{
		ID:          "test",
		RuleName:    "Test Alert",
		Level:       AlertLevelInfo,
		Status:      AlertStatusActive,
		Message:     "This is a test alert",
		Description: "Test notification channel",
		CreatedAt:   time.Now(),
		Source:      "test",
		Labels:      map[string]string{"test": "true"},
		Annotations: map[string]string{"summary": "Test notification"},
	}

	return ec.Send(ctx, testAlert)
}

// Close closes the email channel
func (ec *EmailChannel) Close() error {
	return nil
}

// WebhookChannel sends alerts via HTTP webhook
type WebhookChannel struct {
	name    string
	url     string
	method  string
	headers map[string]string
	client  *http.Client
}

// NewWebhookChannel creates a new webhook notification channel
func NewWebhookChannel(name, url string, options ...WebhookOption) *WebhookChannel {
	channel := &WebhookChannel{
		name:    name,
		url:     url,
		method:  "POST",
		headers: make(map[string]string),
		client:  &http.Client{Timeout: 30 * time.Second},
	}

	for _, option := range options {
		option(channel)
	}

	return channel
}

// WebhookOption configures a webhook channel
type WebhookOption func(*WebhookChannel)

// WithWebhookMethod sets the HTTP method
func WithWebhookMethod(method string) WebhookOption {
	return func(wc *WebhookChannel) {
		wc.method = method
	}
}

// WithWebhookHeaders sets HTTP headers
func WithWebhookHeaders(headers map[string]string) WebhookOption {
	return func(wc *WebhookChannel) {
		for k, v := range headers {
			wc.headers[k] = v
		}
	}
}

// Name returns the channel name
func (wc *WebhookChannel) Name() string {
	return wc.name
}

// Send sends an alert via webhook
func (wc *WebhookChannel) Send(ctx context.Context, alert Alert) error {
	payload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("failed to marshal alert: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, wc.method, wc.url, strings.NewReader(string(payload)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range wc.headers {
		req.Header.Set(k, v)
	}

	resp, err := wc.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}

// Test tests the webhook channel
func (wc *WebhookChannel) Test(ctx context.Context) error {
	testAlert := Alert{
		ID:          "test",
		RuleName:    "Test Alert",
		Level:       AlertLevelInfo,
		Status:      AlertStatusActive,
		Message:     "This is a test alert",
		Description: "Test notification channel",
		CreatedAt:   time.Now(),
		Source:      "test",
		Labels:      map[string]string{"test": "true"},
		Annotations: map[string]string{"summary": "Test notification"},
	}

	return wc.Send(ctx, testAlert)
}

// Close closes the webhook channel
func (wc *WebhookChannel) Close() error {
	return nil
}

// SlackChannel sends alerts to Slack
type SlackChannel struct {
	name       string
	webhookURL string
	channel    string
	username   string
	iconEmoji  string
	client     *http.Client
}

// NewSlackChannel creates a new Slack notification channel
func NewSlackChannel(name, webhookURL, channel string) *SlackChannel {
	return &SlackChannel{
		name:       name,
		webhookURL: webhookURL,
		channel:    channel,
		username:   "AlertManager",
		iconEmoji:  ":warning:",
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

// Name returns the channel name
func (sc *SlackChannel) Name() string {
	return sc.name
}

// Send sends an alert to Slack
func (sc *SlackChannel) Send(ctx context.Context, alert Alert) error {
	color := "good"
	if alert.Level == AlertLevelWarning {
		color = "warning"
	} else if alert.Level == AlertLevelCritical {
		color = "danger"
	}

	payload := map[string]interface{}{
		"channel":    sc.channel,
		"username":   sc.username,
		"icon_emoji": sc.iconEmoji,
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"title": fmt.Sprintf("Alert: %s", alert.RuleName),
				"text":  alert.Message,
				"fields": []map[string]interface{}{
					{"title": "Level", "value": string(alert.Level), "short": true},
					{"title": "Status", "value": string(alert.Status), "short": true},
					{"title": "Source", "value": alert.Source, "short": true},
					{"title": "Created", "value": alert.CreatedAt.Format(time.RFC3339), "short": true},
				},
				"footer": "GoLaravel Alert Manager",
				"ts":     alert.CreatedAt.Unix(),
			},
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", sc.webhookURL, strings.NewReader(string(payloadBytes)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := sc.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send to Slack: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("Slack returned status %d", resp.StatusCode)
	}

	return nil
}

// Test tests the Slack channel
func (sc *SlackChannel) Test(ctx context.Context) error {
	testAlert := Alert{
		ID:          "test",
		RuleName:    "Test Alert",
		Level:       AlertLevelInfo,
		Status:      AlertStatusActive,
		Message:     "This is a test alert",
		Description: "Test notification channel",
		CreatedAt:   time.Now(),
		Source:      "test",
		Labels:      map[string]string{"test": "true"},
		Annotations: map[string]string{"summary": "Test notification"},
	}

	return sc.Send(ctx, testAlert)
}

// Close closes the Slack channel
func (sc *SlackChannel) Close() error {
	return nil
}

// Helper function to format maps
func formatMap(m map[string]string) string {
	var parts []string
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("  %s: %s", k, v))
	}
	return strings.Join(parts, "\n")
}
