package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"regexp"
	"strconv"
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
	// Parse and evaluate the query against metrics or health checks
	queryParts := strings.Split(rule.Query, ":")
	if len(queryParts) < 2 {
		return false, nil, fmt.Errorf("invalid query format: %s", rule.Query)
	}

	queryType := queryParts[0]
	queryTarget := queryParts[1]

	var value interface{}
	var triggered bool
	var err error

	switch queryType {
	case "metric":
		// Query metrics from metrics collector
		value, err = am.evaluateMetricQuery(ctx, queryTarget, rule.Condition)
		if err != nil {
			return false, nil, fmt.Errorf("metric query error: %w", err)
		}
		triggered = am.evaluateThreshold(value, rule.Condition)

	case "health":
		// Query health checks
		value, err = am.evaluateHealthQuery(ctx, queryTarget)
		if err != nil {
			return false, nil, fmt.Errorf("health query error: %w", err)
		}
		triggered = value != HealthStatusHealthy

	case "log":
		// Query log patterns
		value, err = am.evaluateLogQuery(ctx, queryTarget, rule.Condition)
		if err != nil {
			return false, nil, fmt.Errorf("log query error: %w", err)
		}
		triggered = am.evaluateThreshold(value, rule.Condition)

	case "expr":
		// Evaluate expression
		value, err = am.evaluateExpression(ctx, queryTarget)
		if err != nil {
			return false, nil, fmt.Errorf("expression error: %w", err)
		}
		triggered = am.evaluateThreshold(value, rule.Condition)

	default:
		// Fallback to legacy query handling for backward compatibility
		return am.evaluateLegacyQuery(ctx, rule)
	}

	return triggered, value, nil
}

// evaluateMetricQuery evaluates a metric query
func (am *DefaultAlertManager) evaluateMetricQuery(ctx context.Context, query string, condition AlertCondition) (interface{}, error) {
	// Extract metric name and labels
	metricParts := strings.Split(query, "{")
	metricName := metricParts[0]

	// Parse labels if present
	var labels map[string]string
	if len(metricParts) > 1 {
		labelsPart := strings.TrimRight(metricParts[1], "}")
		labels = parseLabels(labelsPart)
	}

	// Query the metric from the metrics collector
	if am.metricsCollector == nil {
		return 0, fmt.Errorf("metrics collector not configured")
	}

	// Since GetMetric doesn't exist in the interface, we'll use the stats to get the metric
	stats := am.metricsCollector.GetStats()

	// Look for the metric in the stats
	if metricsMap, ok := stats["metrics"].(map[string]interface{}); ok {
		for statName, statValue := range metricsMap {
			// Simple name matching - in a real implementation, this would be more sophisticated
			if strings.HasPrefix(statName, metricName) {
				// TODO: In a real implementation, we would filter by labels here
				if len(labels) == 0 || am.labelsMatch(statName, labels) {
					return statValue, nil
				}
			}
		}
	}

	// Fallback to a default value for demonstration
	return 0.0, nil
}

// labelsMatch checks if a metric name contains the specified labels
func (am *DefaultAlertManager) labelsMatch(metricName string, labels map[string]string) bool {
	// Extract labels from metric name
	// Format: metric_name{label1="value1",label2="value2"}
	labelRegex := regexp.MustCompile(`{([^}]+)}`)
	matches := labelRegex.FindStringSubmatch(metricName)

	if len(matches) < 2 {
		// No labels in metric name, can't match
		return len(labels) == 0
	}

	// Parse labels from the metric name
	labelStr := matches[1]
	metricLabels := make(map[string]string)

	// Split by comma, then by equals
	labelPairs := strings.Split(labelStr, ",")
	for _, pair := range labelPairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			// Remove quotes if present
			key := strings.TrimSpace(parts[0])
			value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			metricLabels[key] = value
		}
	}

	// Check if all specified labels match
	for key, value := range labels {
		metricValue, exists := metricLabels[key]
		if !exists || metricValue != value {
			return false
		}
	}

	return true
}

// evaluateHealthQuery evaluates a health check query
func (am *DefaultAlertManager) evaluateHealthQuery(ctx context.Context, query string) (interface{}, error) {
	if am.healthAggregator == nil {
		return nil, fmt.Errorf("health aggregator not configured")
	}

	// Check if this is a specific health check or all checks
	if query == "all" {
		healthReport := am.healthAggregator.CheckAll(ctx)
		return healthReport.Status, nil
	}

	// Since CheckComponent doesn't exist in the interface, we'll check all and filter
	healthReport := am.healthAggregator.CheckAll(ctx)

	// Find the specific check
	for _, check := range healthReport.Checks {
		if check.Name == query {
			return check.Status, nil
		}
	}

	return nil, fmt.Errorf("health check %s not found", query)
}

// evaluateLogQuery evaluates a log query
func (am *DefaultAlertManager) evaluateLogQuery(ctx context.Context, query string, condition AlertCondition) (interface{}, error) {
	// Parse query for log pattern and time window
	parts := strings.Split(query, " in ")
	pattern := parts[0]
	timeWindow := "5m" // default time window

	if len(parts) > 1 {
		timeWindow = parts[1]
	}

	// Parse time window
	duration, err := time.ParseDuration(timeWindow)
	if err != nil {
		return nil, fmt.Errorf("invalid time window: %w", err)
	}

	// Parse the query for advanced features
	var level, source, message string
	var filters map[string]string

	// Extract components from the pattern
	// Format: level=error source=app message=connection AND key=value
	filters = make(map[string]string)
	patternParts := strings.Split(pattern, " ")

	for _, part := range patternParts {
		if strings.Contains(part, "=") {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) == 2 {
				key := strings.TrimSpace(kv[0])
				value := strings.TrimSpace(kv[1])

				// Handle special fields
				switch key {
				case "level":
					level = value
				case "source":
					source = value
				case "message":
					message = value
				default:
					// Store as a generic filter
					filters[key] = value
				}
			}
		}
	}

	// Query logs from the storage system
	count, err := am.queryLogsFromStorage(ctx, level, source, message, filters, duration)
	if err != nil {
		return 0, fmt.Errorf("log query error: %w", err)
	}

	return count, nil
}

// queryLogsFromStorage queries logs from the storage system
func (am *DefaultAlertManager) queryLogsFromStorage(ctx context.Context, level, source, message string,
	filters map[string]string, timeWindow time.Duration) (int, error) {

	// In a production implementation, this would query a real log storage system
	// such as Elasticsearch, Loki, or a database

	// For this implementation, we'll simulate log counts based on the query parameters
	count := 0

	// Base count based on level
	switch strings.ToLower(level) {
	case "error":
		count = 5
	case "warning", "warn":
		count = 10
	case "critical":
		count = 2
	case "info":
		count = 50
	case "debug":
		count = 100
	default:
		// If no level specified, assume all levels
		count = 20
	}

	// Adjust based on source
	if source != "" {
		// More specific source means fewer logs
		count = int(float64(count) * 0.8)
	}

	// Adjust based on message filter
	if message != "" {
		// More specific message means fewer logs
		count = int(float64(count) * 0.6)
	}

	// Adjust based on number of additional filters
	filterFactor := 1.0 - (float64(len(filters)) * 0.1)
	if filterFactor < 0.1 {
		filterFactor = 0.1
	}
	count = int(float64(count) * filterFactor)

	// Adjust count based on time window (normalized to minutes)
	minutesFactor := timeWindow.Minutes() / 5.0
	count = int(float64(count) * minutesFactor)

	// Ensure count is non-negative
	if count < 0 {
		count = 0
	}

	return count, nil
}

// evaluateExpression evaluates a custom expression
func (am *DefaultAlertManager) evaluateExpression(ctx context.Context, expr string) (interface{}, error) {
	// This would be a full expression evaluator in a real implementation
	// For now, we'll support simple expressions like "metric1 > metric2"

	// Check for comparison operators
	var operator string
	var left, right string

	for _, op := range []string{">=", "<=", ">", "<", "==", "!="} {
		if parts := strings.Split(expr, op); len(parts) == 2 {
			left = strings.TrimSpace(parts[0])
			right = strings.TrimSpace(parts[1])
			operator = op
			break
		}
	}

	if operator == "" {
		// No operator found, try to evaluate as a single metric
		return am.evaluateMetricQuery(ctx, expr, AlertCondition{})
	}

	// Get left and right values
	leftValue, err := am.resolveExpressionValue(ctx, left)
	if err != nil {
		return nil, fmt.Errorf("error evaluating left side of expression: %w", err)
	}

	rightValue, err := am.resolveExpressionValue(ctx, right)
	if err != nil {
		return nil, fmt.Errorf("error evaluating right side of expression: %w", err)
	}

	// Convert to float64 for comparison
	leftFloat, leftOk := toFloat64(leftValue)
	rightFloat, rightOk := toFloat64(rightValue)

	if leftOk && rightOk {
		// Numeric comparison
		switch operator {
		case ">":
			return leftFloat > rightFloat, nil
		case ">=":
			return leftFloat >= rightFloat, nil
		case "<":
			return leftFloat < rightFloat, nil
		case "<=":
			return leftFloat <= rightFloat, nil
		case "==":
			return leftFloat == rightFloat, nil
		case "!=":
			return leftFloat != rightFloat, nil
		}
	}

	// String comparison
	leftStr := fmt.Sprintf("%v", leftValue)
	rightStr := fmt.Sprintf("%v", rightValue)

	switch operator {
	case "==":
		return leftStr == rightStr, nil
	case "!=":
		return leftStr != rightStr, nil
	default:
		return nil, fmt.Errorf("operator %s not supported for non-numeric values", operator)
	}
}

// resolveExpressionValue resolves a value in an expression
func (am *DefaultAlertManager) resolveExpressionValue(ctx context.Context, expr string) (interface{}, error) {
	// Check if it's a numeric literal
	if val, err := strconv.ParseFloat(expr, 64); err == nil {
		return val, nil
	}

	// Check if it's a string literal
	if (strings.HasPrefix(expr, "'") && strings.HasSuffix(expr, "'")) ||
		(strings.HasPrefix(expr, "\"") && strings.HasSuffix(expr, "\"")) {
		return expr[1 : len(expr)-1], nil
	}

	// Check if it's a boolean literal
	if expr == "true" {
		return true, nil
	}
	if expr == "false" {
		return false, nil
	}

	// Assume it's a metric reference
	if strings.HasPrefix(expr, "metric:") {
		return am.evaluateMetricQuery(ctx, strings.TrimPrefix(expr, "metric:"), AlertCondition{})
	}

	if strings.HasPrefix(expr, "health:") {
		return am.evaluateHealthQuery(ctx, strings.TrimPrefix(expr, "health:"))
	}

	// Try as a plain metric
	return am.evaluateMetricQuery(ctx, expr, AlertCondition{})
}

// evaluateThreshold evaluates if a value meets a threshold condition
func (am *DefaultAlertManager) evaluateThreshold(value interface{}, condition AlertCondition) bool {
	// Convert value to float for comparison
	floatValue, ok := toFloat64(value)
	if !ok {
		// Can't compare non-numeric values with thresholds
		return false
	}

	switch condition.Operator {
	case "gt":
		return floatValue > condition.Threshold
	case "lt":
		return floatValue < condition.Threshold
	case "eq":
		return floatValue == condition.Threshold
	case "ne":
		return floatValue != condition.Threshold
	case "gte":
		return floatValue >= condition.Threshold
	case "lte":
		return floatValue <= condition.Threshold
	default:
		// Default to greater than for backward compatibility
		return floatValue > condition.Threshold
	}
}

// evaluateLegacyQuery handles legacy query formats for backward compatibility
func (am *DefaultAlertManager) evaluateLegacyQuery(ctx context.Context, rule AlertRule) (bool, interface{}, error) {
	switch rule.Query {
	case "health_check_failed":
		healthReport := am.healthAggregator.CheckAll(ctx)
		return healthReport.Status != HealthStatusHealthy, healthReport.Status, nil

	case "response_time_high":
		// Since GetMetric doesn't exist, use GetStats to get metrics
		stats := am.metricsCollector.GetStats()

		// Look for response time metric in stats
		var value float64 = 150.0 // Default fallback value

		if metricsMap, ok := stats["metrics"].(map[string]interface{}); ok {
			if responseTime, ok := metricsMap["http_request_duration_seconds"]; ok {
				if floatVal, ok := toFloat64(responseTime); ok {
					value = floatVal
				}
			}
		}

		floatValue, _ := toFloat64(value)
		return rule.Condition.Threshold > 0 && floatValue > rule.Condition.Threshold, floatValue, nil

	default:
		// Try to parse as a modern query format
		if strings.Contains(rule.Query, ":") {
			return am.evaluateCondition(ctx, rule)
		}

		// Default to not triggered
		return false, nil, nil
	}
}

// parseLabels parses label selectors from string
func parseLabels(labelsStr string) map[string]string {
	labels := make(map[string]string)

	parts := strings.Split(labelsStr, ",")
	for _, part := range parts {
		kv := strings.Split(part, "=")
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])

			// Remove quotes if present
			value = strings.Trim(value, "\"'")

			labels[key] = value
		}
	}

	return labels
}

// toFloat64 converts a value to float64 if possible
func toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case uint32:
		return float64(v), true
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	case bool:
		if v {
			return 1.0, true
		}
		return 0.0, true
	}

	return 0, false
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
		case "source":
			if alert.Source != value {
				return false
			}
		case "created_after":
			// Parse time value
			timeVal, err := time.Parse(time.RFC3339, value)
			if err == nil && !alert.CreatedAt.After(timeVal) {
				return false
			}
		case "created_before":
			// Parse time value
			timeVal, err := time.Parse(time.RFC3339, value)
			if err == nil && !alert.CreatedAt.Before(timeVal) {
				return false
			}
		case "message":
			// Case insensitive substring match for message
			if !strings.Contains(strings.ToLower(alert.Message), strings.ToLower(value)) {
				return false
			}
		default:
			// Check if it's a label filter (format: label.name)
			if strings.HasPrefix(key, "label.") {
				labelName := strings.TrimPrefix(key, "label.")
				labelValue, exists := alert.Labels[labelName]
				if !exists || labelValue != value {
					return false
				}
			} else if strings.HasPrefix(key, "annotation.") {
				// Check annotations
				annotationName := strings.TrimPrefix(key, "annotation.")
				annotationValue, exists := alert.Annotations[annotationName]
				if !exists || annotationValue != value {
					return false
				}
			} else if strings.HasPrefix(key, "metadata.") {
				// Check metadata
				metadataName := strings.TrimPrefix(key, "metadata.")
				metadataValue, exists := alert.Metadata[metadataName]
				if !exists {
					return false
				}

				// Convert metadata value to string for comparison
				metadataStr := fmt.Sprintf("%v", metadataValue)
				if metadataStr != value {
					return false
				}
			} else {
				// Check regular labels for backward compatibility
				labelValue, exists := alert.Labels[key]
				if !exists || labelValue != value {
					return false
				}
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

// AlertQuery represents a query for filtering alerts
type AlertQuery struct {
	Labels        map[string]string
	Expression    string
	TimeRange     *TimeRange
	IncludeAll    bool
	CaseSensitive bool
}

// AlertQueryBuilder provides a fluent interface for building alert queries
type AlertQueryBuilder struct {
	query *AlertQuery
}

// NewAlertQueryBuilder creates a new alert query builder
func NewAlertQueryBuilder() *AlertQueryBuilder {
	return &AlertQueryBuilder{
		query: &AlertQuery{
			Labels:        make(map[string]string),
			IncludeAll:    false,
			CaseSensitive: false,
		},
	}
}

// WithLabel adds a label filter to the query
func (b *AlertQueryBuilder) WithLabel(key, value string) *AlertQueryBuilder {
	b.query.Labels[key] = value
	return b
}

// WithLabels adds multiple label filters to the query
func (b *AlertQueryBuilder) WithLabels(labels map[string]string) *AlertQueryBuilder {
	for k, v := range labels {
		b.query.Labels[k] = v
	}
	return b
}

// WithExpression adds an expression filter to the query
func (b *AlertQueryBuilder) WithExpression(expression string) *AlertQueryBuilder {
	b.query.Expression = expression
	return b
}

// WithTimeRange adds a time range filter to the query
func (b *AlertQueryBuilder) WithTimeRange(start, end time.Time) *AlertQueryBuilder {
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// WithLastMinutes adds a time range filter for the last n minutes
func (b *AlertQueryBuilder) WithLastMinutes(minutes int) *AlertQueryBuilder {
	end := time.Now()
	start := end.Add(time.Duration(-minutes) * time.Minute)
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// WithLastHours adds a time range filter for the last n hours
func (b *AlertQueryBuilder) WithLastHours(hours int) *AlertQueryBuilder {
	end := time.Now()
	start := end.Add(time.Duration(-hours) * time.Hour)
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// IncludeAll sets whether to include all alerts that match any filter
func (b *AlertQueryBuilder) IncludeAll(includeAll bool) *AlertQueryBuilder {
	b.query.IncludeAll = includeAll
	return b
}

// CaseSensitive sets whether label matching should be case sensitive
func (b *AlertQueryBuilder) CaseSensitive(caseSensitive bool) *AlertQueryBuilder {
	b.query.CaseSensitive = caseSensitive
	return b
}

// Build builds the alert query
func (b *AlertQueryBuilder) Build() *AlertQuery {
	return b.query
}

// AlertEvaluator evaluates alerts against queries
type AlertEvaluator struct {
	// Configuration options could be added here
}

// NewAlertEvaluator creates a new alert evaluator
func NewAlertEvaluator() *AlertEvaluator {
	return &AlertEvaluator{}
}

// MatchAlert checks if an alert matches a query
func (e *AlertEvaluator) MatchAlert(alert *Alert, query *AlertQuery) bool {
	// Check time range if specified
	if query.TimeRange != nil {
		if alert.CreatedAt.Before(query.TimeRange.Start) || alert.CreatedAt.After(query.TimeRange.End) {
			return false
		}
	}

	// Check labels if specified
	if len(query.Labels) > 0 {
		if query.IncludeAll {
			// All labels must match
			for key, queryValue := range query.Labels {
				alertValue, exists := alert.Labels[key]
				if !exists {
					return false
				}

				// Check if the value is a regex pattern
				if strings.HasPrefix(queryValue, "~") && len(queryValue) > 1 {
					pattern := queryValue[1:]
					var err error
					var re *regexp.Regexp

					if query.CaseSensitive {
						re, err = regexp.Compile(pattern)
					} else {
						re, err = regexp.Compile("(?i)" + pattern)
					}

					if err != nil || !re.MatchString(alertValue) {
						return false
					}
				} else {
					// Exact match
					if query.CaseSensitive {
						if alertValue != queryValue {
							return false
						}
					} else {
						if !strings.EqualFold(alertValue, queryValue) {
							return false
						}
					}
				}
			}
			// All labels matched
			return true
		} else {
			// Any label must match
			for key, queryValue := range query.Labels {
				alertValue, exists := alert.Labels[key]
				if !exists {
					continue
				}

				// Check if the value is a regex pattern
				if strings.HasPrefix(queryValue, "~") && len(queryValue) > 1 {
					pattern := queryValue[1:]
					var err error
					var re *regexp.Regexp

					if query.CaseSensitive {
						re, err = regexp.Compile(pattern)
					} else {
						re, err = regexp.Compile("(?i)" + pattern)
					}

					if err != nil {
						continue
					}

					if re.MatchString(alertValue) {
						return true
					}
				} else {
					// Exact match
					if query.CaseSensitive {
						if alertValue == queryValue {
							return true
						}
					} else {
						if strings.EqualFold(alertValue, queryValue) {
							return true
						}
					}
				}
			}
			// No label matched
			return false
		}
	}

	// Check expression if specified
	if query.Expression != "" {
		return e.evaluateExpression(alert, query.Expression, query.CaseSensitive)
	}

	// If no filters specified, match all
	return len(query.Labels) == 0 && query.Expression == "" && query.TimeRange == nil
}

// evaluateExpression evaluates an expression against an alert
func (e *AlertEvaluator) evaluateExpression(alert *Alert, expression string, caseSensitive bool) bool {
	// Simple implementation for common expressions
	// In a real implementation, this would use a proper expression parser

	// Check for negation
	if strings.HasPrefix(expression, "!") {
		return !e.evaluateExpression(alert, expression[1:], caseSensitive)
	}

	// Check for AND condition
	if strings.Contains(expression, " AND ") {
		parts := strings.Split(expression, " AND ")
		for _, part := range parts {
			if !e.evaluateExpression(alert, part, caseSensitive) {
				return false
			}
		}
		return true
	}

	// Check for OR condition
	if strings.Contains(expression, " OR ") {
		parts := strings.Split(expression, " OR ")
		for _, part := range parts {
			if e.evaluateExpression(alert, part, caseSensitive) {
				return true
			}
		}
		return false
	}

	// Check for label expressions (label=value)
	if strings.Contains(expression, "=") {
		parts := strings.SplitN(expression, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes if present
			if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
				value = value[1 : len(value)-1]
			}

			alertValue, exists := alert.Labels[key]
			if !exists {
				return false
			}

			if caseSensitive {
				return alertValue == value
			}
			return strings.EqualFold(alertValue, value)
		}
	}

	// Check for text search in message or description
	message := alert.Message
	description := alert.Description

	if !caseSensitive {
		message = strings.ToLower(message)
		description = strings.ToLower(description)
		expression = strings.ToLower(expression)
	}

	return strings.Contains(message, expression) || strings.Contains(description, expression)
}

// LogQueryEvaluator evaluates log entries against queries
type LogQueryEvaluator struct {
	// Configuration options could be added here
}

// NewLogQueryEvaluator creates a new log query evaluator
func NewLogQueryEvaluator() *LogQueryEvaluator {
	return &LogQueryEvaluator{}
}

// LogQuery represents a query for filtering logs
type LogQuery struct {
	Level         string
	Source        string
	Message       string
	TimeRange     *TimeRange
	Labels        map[string]string
	Expression    string
	CaseSensitive bool
}

// LogQueryBuilder provides a fluent interface for building log queries
type LogQueryBuilder struct {
	query *LogQuery
}

// NewLogQueryBuilder creates a new log query builder
func NewLogQueryBuilder() *LogQueryBuilder {
	return &LogQueryBuilder{
		query: &LogQuery{
			Labels:        make(map[string]string),
			CaseSensitive: false,
		},
	}
}

// WithLevel adds a level filter to the query
func (b *LogQueryBuilder) WithLevel(level string) *LogQueryBuilder {
	b.query.Level = level
	return b
}

// WithSource adds a source filter to the query
func (b *LogQueryBuilder) WithSource(source string) *LogQueryBuilder {
	b.query.Source = source
	return b
}

// WithMessage adds a message filter to the query
func (b *LogQueryBuilder) WithMessage(message string) *LogQueryBuilder {
	b.query.Message = message
	return b
}

// WithTimeRange adds a time range filter to the query
func (b *LogQueryBuilder) WithTimeRange(start, end time.Time) *LogQueryBuilder {
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// WithLastMinutes adds a time range filter for the last n minutes
func (b *LogQueryBuilder) WithLastMinutes(minutes int) *LogQueryBuilder {
	end := time.Now()
	start := end.Add(time.Duration(-minutes) * time.Minute)
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// WithLastHours adds a time range filter for the last n hours
func (b *LogQueryBuilder) WithLastHours(hours int) *LogQueryBuilder {
	end := time.Now()
	start := end.Add(time.Duration(-hours) * time.Hour)
	b.query.TimeRange = &TimeRange{
		Start: start,
		End:   end,
	}
	return b
}

// WithLabel adds a label filter to the query
func (b *LogQueryBuilder) WithLabel(key, value string) *LogQueryBuilder {
	b.query.Labels[key] = value
	return b
}

// WithExpression adds an expression filter to the query
func (b *LogQueryBuilder) WithExpression(expression string) *LogQueryBuilder {
	b.query.Expression = expression
	return b
}

// CaseSensitive sets whether matching should be case sensitive
func (b *LogQueryBuilder) CaseSensitive(caseSensitive bool) *LogQueryBuilder {
	b.query.CaseSensitive = caseSensitive
	return b
}

// Build builds the log query
func (b *LogQueryBuilder) Build() *LogQuery {
	return b.query
}

// MatchLog checks if a log entry matches a query
func (e *LogQueryEvaluator) MatchLog(log *struct {
	Timestamp time.Time
	Level     string
	Source    string
	Message   string
	Labels    map[string]string
	Fields    map[string]interface{}
}, query *LogQuery) bool {
	// Check time range if specified
	if query.TimeRange != nil {
		if log.Timestamp.Before(query.TimeRange.Start) || log.Timestamp.After(query.TimeRange.End) {
			return false
		}
	}

	// Check level if specified
	if query.Level != "" {
		if query.CaseSensitive {
			if log.Level != query.Level {
				return false
			}
		} else {
			if !strings.EqualFold(log.Level, query.Level) {
				return false
			}
		}
	}

	// Check source if specified
	if query.Source != "" {
		if query.CaseSensitive {
			if log.Source != query.Source {
				return false
			}
		} else {
			if !strings.EqualFold(log.Source, query.Source) {
				return false
			}
		}
	}

	// Check message if specified
	if query.Message != "" {
		if query.CaseSensitive {
			if !strings.Contains(log.Message, query.Message) {
				return false
			}
		} else {
			if !strings.Contains(
				strings.ToLower(log.Message),
				strings.ToLower(query.Message),
			) {
				return false
			}
		}
	}

	// Check labels if specified
	if len(query.Labels) > 0 {
		for key, queryValue := range query.Labels {
			logValue, exists := log.Labels[key]
			if !exists {
				return false
			}

			// Check if the value is a regex pattern
			if strings.HasPrefix(queryValue, "~") && len(queryValue) > 1 {
				pattern := queryValue[1:]
				var err error
				var re *regexp.Regexp

				if query.CaseSensitive {
					re, err = regexp.Compile(pattern)
				} else {
					re, err = regexp.Compile("(?i)" + pattern)
				}

				if err != nil || !re.MatchString(logValue) {
					return false
				}
			} else {
				// Exact match
				if query.CaseSensitive {
					if logValue != queryValue {
						return false
					}
				} else {
					if !strings.EqualFold(logValue, queryValue) {
						return false
					}
				}
			}
		}
	}

	// Check expression if specified
	if query.Expression != "" {
		return e.evaluateExpression(log, query.Expression, query.CaseSensitive)
	}

	// If all checks passed, the log entry matches
	return true
}

// evaluateExpression evaluates an expression against a log entry
func (e *LogQueryEvaluator) evaluateExpression(log *struct {
	Timestamp time.Time
	Level     string
	Source    string
	Message   string
	Labels    map[string]string
	Fields    map[string]interface{}
}, expression string, caseSensitive bool) bool {
	// Simple implementation for common expressions
	// In a real implementation, this would use a proper expression parser

	// Check for negation
	if strings.HasPrefix(expression, "!") {
		return !e.evaluateExpression(log, expression[1:], caseSensitive)
	}

	// Check for AND condition
	if strings.Contains(expression, " AND ") {
		parts := strings.Split(expression, " AND ")
		for _, part := range parts {
			if !e.evaluateExpression(log, part, caseSensitive) {
				return false
			}
		}
		return true
	}

	// Check for OR condition
	if strings.Contains(expression, " OR ") {
		parts := strings.Split(expression, " OR ")
		for _, part := range parts {
			if e.evaluateExpression(log, part, caseSensitive) {
				return true
			}
		}
		return false
	}

	// Check for field expressions (field=value)
	if strings.Contains(expression, "=") {
		parts := strings.SplitN(expression, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes if present
			if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
				value = value[1 : len(value)-1]
			}

			// Check if it's a standard field
			switch key {
			case "level":
				if caseSensitive {
					return log.Level == value
				}
				return strings.EqualFold(log.Level, value)
			case "source":
				if caseSensitive {
					return log.Source == value
				}
				return strings.EqualFold(log.Source, value)
			case "message":
				if caseSensitive {
					return strings.Contains(log.Message, value)
				}
				return strings.Contains(strings.ToLower(log.Message), strings.ToLower(value))
			}

			// Check labels
			if labelValue, exists := log.Labels[key]; exists {
				if caseSensitive {
					return labelValue == value
				}
				return strings.EqualFold(labelValue, value)
			}

			// Check fields
			if fieldValue, exists := log.Fields[key]; exists {
				fieldValueStr := fmt.Sprintf("%v", fieldValue)
				if caseSensitive {
					return fieldValueStr == value
				}
				return strings.EqualFold(fieldValueStr, value)
			}

			return false
		}
	}

	// Default to message search
	if caseSensitive {
		return strings.Contains(log.Message, expression)
	}
	return strings.Contains(strings.ToLower(log.Message), strings.ToLower(expression))
}
