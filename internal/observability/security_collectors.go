package observability

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// InMemorySecurityEventCollector implements SecurityEventCollector using in-memory storage
type InMemorySecurityEventCollector struct {
	events          []SecurityEvent
	mutex           sync.RWMutex
	maxEvents       int
	retentionPeriod time.Duration
}

// NewInMemorySecurityEventCollector creates a new in-memory security event collector
func NewInMemorySecurityEventCollector(retentionPeriod time.Duration) (*InMemorySecurityEventCollector, error) {
	collector := &InMemorySecurityEventCollector{
		events:          make([]SecurityEvent, 0),
		maxEvents:       10000, // Default limit
		retentionPeriod: retentionPeriod,
	}

	// Start cleanup routine
	go collector.cleanupRoutine()

	return collector, nil
}

func (c *InMemorySecurityEventCollector) CollectAuthenticationEvent(event AuthenticationEvent) error {
	return c.addEvent(event.SecurityEvent)
}

func (c *InMemorySecurityEventCollector) CollectAuthorizationEvent(event AuthorizationEvent) error {
	return c.addEvent(event.SecurityEvent)
}

func (c *InMemorySecurityEventCollector) CollectAccessEvent(event AccessEvent) error {
	return c.addEvent(event.SecurityEvent)
}

func (c *InMemorySecurityEventCollector) CollectSecurityEvent(event SecurityEvent) error {
	return c.addEvent(event)
}

func (c *InMemorySecurityEventCollector) addEvent(event SecurityEvent) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Add event
	c.events = append(c.events, event)

	// Maintain size limit
	if len(c.events) > c.maxEvents {
		// Remove oldest events
		c.events = c.events[len(c.events)-c.maxEvents:]
	}

	return nil
}

func (c *InMemorySecurityEventCollector) GetEvents(filter SecurityEventFilter) ([]SecurityEvent, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var filtered []SecurityEvent

	for _, event := range c.events {
		if c.matchesFilter(event, filter) {
			filtered = append(filtered, event)
		}
	}

	// Sort by timestamp (newest first)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.After(filtered[j].Timestamp)
	})

	// Apply limit and offset
	start := filter.Offset
	if start > len(filtered) {
		start = len(filtered)
	}

	end := start + filter.Limit
	if filter.Limit == 0 || end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], nil
}

func (c *InMemorySecurityEventCollector) GetStats() SecurityEventStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := SecurityEventStats{
		TotalEvents:            int64(len(c.events)),
		EventsByType:           make(map[SecurityEventType]int64),
		EventsByStatus:         make(map[SecurityEventStatus]int64),
		EventsByRisk:           make(map[RiskLevel]int64),
		EventsBySeverity:       make(map[SeverityLevel]int64),
		TopUsers:               make([]UserEventStats, 0),
		TopIPs:                 make([]IPEventStats, 0),
		FailedAuthAttempts:     0,
		SuccessfulAuthAttempts: 0,
		BlockedRequests:        0,
		AnomaliesDetected:      0,
		ThreatsDetected:        0,
		LastUpdated:            time.Now(),
	}

	userCounts := make(map[string]int64)
	ipCounts := make(map[string]int64)

	for _, event := range c.events {
		// Count by type
		stats.EventsByType[event.Type]++

		// Count by status
		stats.EventsByStatus[event.Status]++

		// Count by risk
		stats.EventsByRisk[event.Risk]++

		// Count by severity
		stats.EventsBySeverity[event.Severity]++

		// Count authentication events
		if event.Type == EventTypeAuthentication {
			if event.Status == EventStatusSuccess {
				stats.SuccessfulAuthAttempts++
			} else {
				stats.FailedAuthAttempts++
			}
		}

		// Count blocked requests
		if event.Status == EventStatusBlocked {
			stats.BlockedRequests++
		}

		// Count anomalies and threats
		if event.Type == EventTypeAnomaly {
			stats.AnomaliesDetected++
		}
		if event.Type == EventTypeThreat {
			stats.ThreatsDetected++
		}

		// Count by user
		if event.UserID != "" {
			userCounts[event.UserID]++
		}

		// Count by IP
		if event.IPAddress != "" {
			ipCounts[event.IPAddress]++
		}
	}

	// Create top users list
	for userID, count := range userCounts {
		stats.TopUsers = append(stats.TopUsers, UserEventStats{
			UserID:     userID,
			EventCount: count,
			RiskScore:  c.calculateUserRiskScore(userID),
			LastSeen:   c.getLastSeenTime(userID),
		})
	}

	// Sort and limit top users
	sort.Slice(stats.TopUsers, func(i, j int) bool {
		return stats.TopUsers[i].EventCount > stats.TopUsers[j].EventCount
	})
	if len(stats.TopUsers) > 10 {
		stats.TopUsers = stats.TopUsers[:10]
	}

	// Create top IPs list
	for ip, count := range ipCounts {
		stats.TopIPs = append(stats.TopIPs, IPEventStats{
			IPAddress:  ip,
			EventCount: count,
			RiskScore:  c.calculateIPRiskScore(ip),
			LastSeen:   c.getLastSeenTimeForIP(ip),
		})
	}

	// Sort and limit top IPs
	sort.Slice(stats.TopIPs, func(i, j int) bool {
		return stats.TopIPs[i].EventCount > stats.TopIPs[j].EventCount
	})
	if len(stats.TopIPs) > 10 {
		stats.TopIPs = stats.TopIPs[:10]
	}

	return stats
}

func (c *InMemorySecurityEventCollector) matchesFilter(event SecurityEvent, filter SecurityEventFilter) bool {
	// Check time range
	if !filter.TimeRange.Start.IsZero() && event.Timestamp.Before(filter.TimeRange.Start) {
		return false
	}
	if !filter.TimeRange.End.IsZero() && event.Timestamp.After(filter.TimeRange.End) {
		return false
	}

	// Check types
	if len(filter.Types) > 0 {
		found := false
		for _, t := range filter.Types {
			if event.Type == t {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check statuses
	if len(filter.Statuses) > 0 {
		found := false
		for _, s := range filter.Statuses {
			if event.Status == s {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check user IDs
	if len(filter.UserIDs) > 0 {
		found := false
		for _, uid := range filter.UserIDs {
			if event.UserID == uid {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check IP addresses
	if len(filter.IPAddresses) > 0 {
		found := false
		for _, ip := range filter.IPAddresses {
			if event.IPAddress == ip {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check risk levels
	if len(filter.RiskLevels) > 0 {
		found := false
		for _, risk := range filter.RiskLevels {
			if event.Risk == risk {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

func (c *InMemorySecurityEventCollector) calculateUserRiskScore(userID string) float64 {
	// Simple risk calculation based on event patterns
	var totalRisk float64
	var eventCount int

	for _, event := range c.events {
		if event.UserID == userID {
			eventCount++
			switch event.Risk {
			case RiskLevelLow:
				totalRisk += 0.25
			case RiskLevelMedium:
				totalRisk += 0.5
			case RiskLevelHigh:
				totalRisk += 0.75
			case RiskLevelCritical:
				totalRisk += 1.0
			}
		}
	}

	if eventCount == 0 {
		return 0
	}

	return totalRisk / float64(eventCount)
}

func (c *InMemorySecurityEventCollector) calculateIPRiskScore(ip string) float64 {
	// Simple risk calculation based on event patterns
	var totalRisk float64
	var eventCount int

	for _, event := range c.events {
		if event.IPAddress == ip {
			eventCount++
			switch event.Risk {
			case RiskLevelLow:
				totalRisk += 0.25
			case RiskLevelMedium:
				totalRisk += 0.5
			case RiskLevelHigh:
				totalRisk += 0.75
			case RiskLevelCritical:
				totalRisk += 1.0
			}
		}
	}

	if eventCount == 0 {
		return 0
	}

	return totalRisk / float64(eventCount)
}

func (c *InMemorySecurityEventCollector) getLastSeenTime(userID string) time.Time {
	var lastSeen time.Time
	for _, event := range c.events {
		if event.UserID == userID && event.Timestamp.After(lastSeen) {
			lastSeen = event.Timestamp
		}
	}
	return lastSeen
}

func (c *InMemorySecurityEventCollector) getLastSeenTimeForIP(ip string) time.Time {
	var lastSeen time.Time
	for _, event := range c.events {
		if event.IPAddress == ip && event.Timestamp.After(lastSeen) {
			lastSeen = event.Timestamp
		}
	}
	return lastSeen
}

func (c *InMemorySecurityEventCollector) cleanupRoutine() {
	ticker := time.NewTicker(time.Hour) // Cleanup every hour
	defer ticker.Stop()

	for range ticker.C {
		c.cleanup()
	}
}

func (c *InMemorySecurityEventCollector) cleanup() {
	if c.retentionPeriod == 0 {
		return
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	cutoff := time.Now().Add(-c.retentionPeriod)
	var filtered []SecurityEvent

	for _, event := range c.events {
		if event.Timestamp.After(cutoff) {
			filtered = append(filtered, event)
		}
	}

	c.events = filtered
}

// StatisticalAnomalyDetector implements AnomalyDetector using statistical methods
type StatisticalAnomalyDetector struct {
	threshold float64
	baseline  map[string]float64
	mutex     sync.RWMutex
	trained   bool
}

// NewStatisticalAnomalyDetector creates a new statistical anomaly detector
func NewStatisticalAnomalyDetector(threshold float64) *StatisticalAnomalyDetector {
	return &StatisticalAnomalyDetector{
		threshold: threshold,
		baseline:  make(map[string]float64),
	}
}

func (d *StatisticalAnomalyDetector) DetectAnomalies(events []SecurityEvent) ([]AnomalyAlert, error) {
	var alerts []AnomalyAlert

	for _, event := range events {
		if anomalous, err := d.IsAnomalous(event); err == nil && anomalous {
			score, _ := d.GetAnomalyScore(event)
			alert := AnomalyAlert{
				ID:          event.ID + "_anomaly",
				Type:        "statistical_anomaly",
				Score:       score,
				Threshold:   d.threshold,
				Event:       event,
				Patterns:    d.getAnomalousPatterns(event),
				Description: "Statistical anomaly detected",
				Timestamp:   time.Now(),
			}
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

func (d *StatisticalAnomalyDetector) TrainModel(events []SecurityEvent) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// Simple training: calculate baseline frequencies
	patterns := make(map[string]int)
	total := len(events)

	for _, event := range events {
		// Create patterns for different event characteristics
		patterns[fmt.Sprintf("type:%s", event.Type)]++
		patterns[fmt.Sprintf("status:%s", event.Status)]++
		patterns[fmt.Sprintf("risk:%s", event.Risk)]++
		patterns[fmt.Sprintf("hour:%d", event.Timestamp.Hour())]++
		patterns[fmt.Sprintf("day:%s", event.Timestamp.Weekday().String())]++

		if event.UserID != "" {
			patterns[fmt.Sprintf("user:%s", event.UserID)]++
		}

		if event.IPAddress != "" {
			patterns[fmt.Sprintf("ip:%s", event.IPAddress)]++
		}
	}

	// Convert counts to probabilities
	d.baseline = make(map[string]float64)
	for pattern, count := range patterns {
		d.baseline[pattern] = float64(count) / float64(total)
	}

	d.trained = true
	return nil
}

func (d *StatisticalAnomalyDetector) GetAnomalyScore(event SecurityEvent) (float64, error) {
	if !d.trained {
		return 0, fmt.Errorf("model not trained")
	}

	d.mutex.RLock()
	defer d.mutex.RUnlock()

	// Calculate anomaly score based on pattern probabilities
	patterns := []string{
		fmt.Sprintf("type:%s", event.Type),
		fmt.Sprintf("status:%s", event.Status),
		fmt.Sprintf("risk:%s", event.Risk),
		fmt.Sprintf("hour:%d", event.Timestamp.Hour()),
		fmt.Sprintf("day:%s", event.Timestamp.Weekday().String()),
	}

	if event.UserID != "" {
		patterns = append(patterns, fmt.Sprintf("user:%s", event.UserID))
	}

	if event.IPAddress != "" {
		patterns = append(patterns, fmt.Sprintf("ip:%s", event.IPAddress))
	}

	var totalScore float64
	var validPatterns int

	for _, pattern := range patterns {
		if prob, exists := d.baseline[pattern]; exists {
			// Lower probability = higher anomaly score
			score := 1.0 - prob
			totalScore += score
			validPatterns++
		}
	}

	if validPatterns == 0 {
		return 1.0, nil // Unknown patterns are highly anomalous
	}

	return totalScore / float64(validPatterns), nil
}

func (d *StatisticalAnomalyDetector) IsAnomalous(event SecurityEvent) (bool, error) {
	score, err := d.GetAnomalyScore(event)
	if err != nil {
		return false, err
	}

	return score > d.threshold, nil
}

func (d *StatisticalAnomalyDetector) getAnomalousPatterns(event SecurityEvent) []string {
	var patterns []string

	// This would identify which specific patterns are anomalous
	// For simplicity, just return some generic patterns
	patterns = append(patterns, "unusual_timing")
	patterns = append(patterns, "rare_event_type")

	return patterns
}

// RuleBasedThreatDetector implements ThreatDetector using predefined rules
type RuleBasedThreatDetector struct {
	threshold float64
	rules     []ThreatRule
	mutex     sync.RWMutex
}

type ThreatRule struct {
	ID          string
	Name        string
	Pattern     string
	ThreatType  string
	Level       ThreatLevel
	Score       float64
	Description string
	MITRE       MITREMapping
}

// NewRuleBasedThreatDetector creates a new rule-based threat detector
func NewRuleBasedThreatDetector(threshold float64) *RuleBasedThreatDetector {
	detector := &RuleBasedThreatDetector{
		threshold: threshold,
		rules:     make([]ThreatRule, 0),
	}

	// Add default rules
	detector.addDefaultRules()

	return detector
}

func (d *RuleBasedThreatDetector) DetectThreats(events []SecurityEvent) ([]ThreatAlert, error) {
	var alerts []ThreatAlert

	for _, event := range events {
		if threat, level, err := d.IsThreat(event); err == nil && threat {
			score, _ := d.GetThreatScore(event)
			alert := ThreatAlert{
				ID:          event.ID + "_threat",
				Type:        "rule_based_threat",
				Level:       level,
				Score:       score,
				Event:       event,
				Indicators:  d.getThreatIndicators(event),
				Description: "Rule-based threat detected",
				Timestamp:   time.Now(),
			}
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

func (d *RuleBasedThreatDetector) IsThreat(event SecurityEvent) (bool, ThreatLevel, error) {
	score, err := d.GetThreatScore(event)
	if err != nil {
		return false, ThreatLevelLow, err
	}

	if score < d.threshold {
		return false, ThreatLevelLow, nil
	}

	// Determine threat level based on score
	level := ThreatLevelLow
	switch {
	case score >= 0.9:
		level = ThreatLevelCritical
	case score >= 0.7:
		level = ThreatLevelHigh
	case score >= 0.5:
		level = ThreatLevelMedium
	}

	return true, level, nil
}

func (d *RuleBasedThreatDetector) GetThreatScore(event SecurityEvent) (float64, error) {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	var maxScore float64

	for _, rule := range d.rules {
		if d.matchesRule(event, rule) {
			if rule.Score > maxScore {
				maxScore = rule.Score
			}
		}
	}

	return maxScore, nil
}

func (d *RuleBasedThreatDetector) UpdateThreatIntelligence(data ThreatIntelligenceData) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// Update rules based on threat intelligence
	for _, signature := range data.Signatures {
		rule := ThreatRule{
			ID:          signature.ID,
			Name:        signature.Name,
			Pattern:     signature.Pattern,
			ThreatType:  signature.Type,
			Level:       d.severityToThreatLevel(signature.Severity),
			Score:       0.8, // Default score
			Description: signature.Description,
		}

		d.rules = append(d.rules, rule)
	}

	return nil
}

func (d *RuleBasedThreatDetector) matchesRule(event SecurityEvent, rule ThreatRule) bool {
	// Simple pattern matching - in production, this would be more sophisticated
	switch rule.Pattern {
	case "multiple_failed_auth":
		return event.Type == EventTypeAuthentication && event.Status == EventStatusFailure
	case "privilege_escalation":
		return event.Type == EventTypeAuthorization && event.Status == EventStatusFailure &&
			strings.Contains(strings.ToLower(event.Action), "admin")
	case "suspicious_ip":
		return event.Risk == RiskLevelHigh || event.Risk == RiskLevelCritical
	case "brute_force":
		return event.Type == EventTypeAuthentication && event.Status == EventStatusFailure &&
			event.Risk == RiskLevelHigh
	case "data_exfiltration":
		return event.Type == EventTypeAccess && event.Status == EventStatusSuccess &&
			strings.Contains(strings.ToLower(event.Resource), "download")
	default:
		return false
	}
}

func (d *RuleBasedThreatDetector) getThreatIndicators(event SecurityEvent) []string {
	var indicators []string

	// Extract threat indicators from the event
	if event.Risk == RiskLevelHigh || event.Risk == RiskLevelCritical {
		indicators = append(indicators, "high_risk_activity")
	}

	if event.Type == EventTypeAuthentication && event.Status == EventStatusFailure {
		indicators = append(indicators, "authentication_failure")
	}

	if strings.Contains(strings.ToLower(event.UserAgent), "bot") {
		indicators = append(indicators, "automated_activity")
	}

	return indicators
}

func (d *RuleBasedThreatDetector) addDefaultRules() {
	defaultRules := []ThreatRule{
		{
			ID:          "auth_brute_force",
			Name:        "Authentication Brute Force",
			Pattern:     "brute_force",
			ThreatType:  "credential_stuffing",
			Level:       ThreatLevelHigh,
			Score:       0.8,
			Description: "Multiple failed authentication attempts detected",
			MITRE: MITREMapping{
				TacticID:      "TA0006",
				TacticName:    "Credential Access",
				TechniqueID:   "T1110",
				TechniqueName: "Brute Force",
			},
		},
		{
			ID:          "privilege_escalation",
			Name:        "Privilege Escalation Attempt",
			Pattern:     "privilege_escalation",
			ThreatType:  "privilege_escalation",
			Level:       ThreatLevelCritical,
			Score:       0.9,
			Description: "Attempt to access privileged resources detected",
			MITRE: MITREMapping{
				TacticID:      "TA0004",
				TacticName:    "Privilege Escalation",
				TechniqueID:   "T1068",
				TechniqueName: "Exploitation for Privilege Escalation",
			},
		},
		{
			ID:          "suspicious_ip",
			Name:        "Suspicious IP Activity",
			Pattern:     "suspicious_ip",
			ThreatType:  "reconnaissance",
			Level:       ThreatLevelMedium,
			Score:       0.6,
			Description: "Activity from suspicious IP address detected",
			MITRE: MITREMapping{
				TacticID:      "TA0043",
				TacticName:    "Reconnaissance",
				TechniqueID:   "T1595",
				TechniqueName: "Active Scanning",
			},
		},
		{
			ID:          "data_exfiltration",
			Name:        "Potential Data Exfiltration",
			Pattern:     "data_exfiltration",
			ThreatType:  "exfiltration",
			Level:       ThreatLevelHigh,
			Score:       0.8,
			Description: "Potential data exfiltration activity detected",
			MITRE: MITREMapping{
				TacticID:      "TA0010",
				TacticName:    "Exfiltration",
				TechniqueID:   "T1041",
				TechniqueName: "Exfiltration Over C2 Channel",
			},
		},
	}

	d.rules = append(d.rules, defaultRules...)
}

func (d *RuleBasedThreatDetector) severityToThreatLevel(severity SeverityLevel) ThreatLevel {
	switch severity {
	case SeverityLevelCritical:
		return ThreatLevelCritical
	case SeverityLevelError:
		return ThreatLevelHigh
	case SeverityLevelWarning:
		return ThreatLevelMedium
	default:
		return ThreatLevelLow
	}
}

// InMemorySecurityRateLimiter implements SecurityRateLimiter using in-memory storage
type InMemorySecurityRateLimiter struct {
	attempts        map[string]map[string][]time.Time
	locks           map[string]map[string]time.Time
	maxAttempts     int
	lockoutDuration time.Duration
	mutex           sync.RWMutex
}

// NewInMemorySecurityRateLimiter creates a new in-memory security rate limiter
func NewInMemorySecurityRateLimiter(maxAttempts int, lockoutDuration time.Duration) *InMemorySecurityRateLimiter {
	limiter := &InMemorySecurityRateLimiter{
		attempts:        make(map[string]map[string][]time.Time),
		locks:           make(map[string]map[string]time.Time),
		maxAttempts:     maxAttempts,
		lockoutDuration: lockoutDuration,
	}

	// Start cleanup routine
	go limiter.cleanupRoutine()

	return limiter
}

func (r *InMemorySecurityRateLimiter) IsAllowed(identifier string, action string) (bool, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	// Check if locked
	if lockTime, exists := r.locks[identifier]; exists {
		if actionLocks, actionExists := lockTime[action]; actionExists {
			if time.Now().Before(actionLocks) {
				return false, nil
			}
		}
	}

	// Check attempt count
	if attempts, exists := r.attempts[identifier]; exists {
		if actionAttempts, actionExists := attempts[action]; actionExists {
			// Count recent attempts (within last hour)
			cutoff := time.Now().Add(-time.Hour)
			recentAttempts := 0
			for _, attemptTime := range actionAttempts {
				if attemptTime.After(cutoff) {
					recentAttempts++
				}
			}

			return recentAttempts < r.maxAttempts, nil
		}
	}

	return true, nil
}

func (r *InMemorySecurityRateLimiter) RecordAttempt(identifier string, action string, success bool) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Initialize maps if needed
	if r.attempts[identifier] == nil {
		r.attempts[identifier] = make(map[string][]time.Time)
	}

	// Record attempt
	r.attempts[identifier][action] = append(r.attempts[identifier][action], time.Now())

	// If failed attempt, check if we should lock
	if !success {
		failedAttempts := 0
		cutoff := time.Now().Add(-time.Hour)

		for _, attemptTime := range r.attempts[identifier][action] {
			if attemptTime.After(cutoff) {
				failedAttempts++
			}
		}

		if failedAttempts >= r.maxAttempts {
			r.LockIdentifier(identifier, action, r.lockoutDuration)
		}
	}

	return nil
}

func (r *InMemorySecurityRateLimiter) GetFailedAttempts(identifier string, action string) (int, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if attempts, exists := r.attempts[identifier]; exists {
		if actionAttempts, actionExists := attempts[action]; actionExists {
			// Count recent failed attempts
			cutoff := time.Now().Add(-time.Hour)
			failedCount := 0
			for _, attemptTime := range actionAttempts {
				if attemptTime.After(cutoff) {
					failedCount++
				}
			}
			return failedCount, nil
		}
	}

	return 0, nil
}

func (r *InMemorySecurityRateLimiter) IsLocked(identifier string, action string) (bool, time.Duration, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if locks, exists := r.locks[identifier]; exists {
		if lockTime, actionExists := locks[action]; actionExists {
			if time.Now().Before(lockTime) {
				remaining := time.Until(lockTime)
				return true, remaining, nil
			}
		}
	}

	return false, 0, nil
}

func (r *InMemorySecurityRateLimiter) LockIdentifier(identifier string, action string, duration time.Duration) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.locks[identifier] == nil {
		r.locks[identifier] = make(map[string]time.Time)
	}

	r.locks[identifier][action] = time.Now().Add(duration)
	return nil
}

func (r *InMemorySecurityRateLimiter) UnlockIdentifier(identifier string, action string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if locks, exists := r.locks[identifier]; exists {
		delete(locks, action)
		if len(locks) == 0 {
			delete(r.locks, identifier)
		}
	}

	return nil
}

func (r *InMemorySecurityRateLimiter) cleanupRoutine() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		r.cleanup()
	}
}

func (r *InMemorySecurityRateLimiter) cleanup() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-24 * time.Hour) // Keep 24 hours of history

	// Clean up old attempts
	for identifier, actions := range r.attempts {
		for action, attempts := range actions {
			var filtered []time.Time
			for _, attemptTime := range attempts {
				if attemptTime.After(cutoff) {
					filtered = append(filtered, attemptTime)
				}
			}

			if len(filtered) == 0 {
				delete(actions, action)
			} else {
				r.attempts[identifier][action] = filtered
			}
		}

		if len(actions) == 0 {
			delete(r.attempts, identifier)
		}
	}

	// Clean up expired locks
	for identifier, actions := range r.locks {
		for action, lockTime := range actions {
			if now.After(lockTime) {
				delete(actions, action)
			}
		}

		if len(actions) == 0 {
			delete(r.locks, identifier)
		}
	}
}

// BasicIPReputationChecker implements IPReputationChecker with basic functionality
type BasicIPReputationChecker struct {
	reputations map[string]IPReputation
	blacklist   map[string]bool
	whitelist   map[string]bool
	mutex       sync.RWMutex
}

// NewBasicIPReputationChecker creates a new basic IP reputation checker
func NewBasicIPReputationChecker() *BasicIPReputationChecker {
	checker := &BasicIPReputationChecker{
		reputations: make(map[string]IPReputation),
		blacklist:   make(map[string]bool),
		whitelist:   make(map[string]bool),
	}

	// Add some default entries
	checker.addDefaults()

	return checker
}

func (c *BasicIPReputationChecker) CheckReputation(ip string) (IPReputation, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if reputation, exists := c.reputations[ip]; exists {
		return reputation, nil
	}

	// Default reputation for unknown IPs
	return IPReputation{
		Score:       0.5,
		Category:    "unknown",
		Blacklisted: false,
		Trusted:     false,
		Sources:     []string{"default"},
		LastUpdated: time.Now(),
	}, nil
}

func (c *BasicIPReputationChecker) IsBlacklisted(ip string) (bool, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.blacklist[ip], nil
}

func (c *BasicIPReputationChecker) IsTrusted(ip string) (bool, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.whitelist[ip], nil
}

func (c *BasicIPReputationChecker) UpdateReputation(ip string, reputation IPReputation) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.reputations[ip] = reputation

	if reputation.Blacklisted {
		c.blacklist[ip] = true
	}

	if reputation.Trusted {
		c.whitelist[ip] = true
	}

	return nil
}

func (c *BasicIPReputationChecker) addDefaults() {
	// Add some common malicious IPs (these would come from threat intelligence)
	maliciousIPs := []string{
		"192.168.1.100", // Example malicious IP
		"10.0.0.100",    // Example malicious IP
	}

	for _, ip := range maliciousIPs {
		c.blacklist[ip] = true
		c.reputations[ip] = IPReputation{
			Score:       0.9,
			Category:    "malicious",
			Blacklisted: true,
			Trusted:     false,
			Sources:     []string{"threat_intelligence"},
			LastUpdated: time.Now(),
		}
	}

	// Add some trusted IPs
	trustedIPs := []string{
		"127.0.0.1", // Localhost
		"::1",       // IPv6 localhost
	}

	for _, ip := range trustedIPs {
		c.whitelist[ip] = true
		c.reputations[ip] = IPReputation{
			Score:       0.1,
			Category:    "trusted",
			Blacklisted: false,
			Trusted:     true,
			Sources:     []string{"internal"},
			LastUpdated: time.Now(),
		}
	}
}
