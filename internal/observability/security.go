package observability

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
)

// SecurityMonitor provides comprehensive security monitoring
type SecurityMonitor struct {
	config              SecurityConfig
	eventCollector      SecurityEventCollector
	anomalyDetector     AnomalyDetector
	threatDetector      ThreatDetector
	rateLimiter         SecurityRateLimiter
	ipReputationChecker IPReputationChecker
	mutex               sync.RWMutex
	stats               SecurityStats
}

// SecurityConfig configures security monitoring
type SecurityConfig struct {
	Enabled                     bool          `json:"enabled"`
	CollectAuthenticationEvents bool          `json:"collect_authentication_events"`
	CollectAuthorizationEvents  bool          `json:"collect_authorization_events"`
	CollectAccessPatterns       bool          `json:"collect_access_patterns"`
	CollectSecurityEvents       bool          `json:"collect_security_events"`
	AnomalyDetection            bool          `json:"anomaly_detection"`
	ThreatDetection             bool          `json:"threat_detection"`
	IPReputationChecking        bool          `json:"ip_reputation_checking"`
	RateLimitingEnabled         bool          `json:"rate_limiting_enabled"`
	MaxFailedAttempts           int           `json:"max_failed_attempts"`
	LockoutDuration             time.Duration `json:"lockout_duration"`
	AnomalyThreshold            float64       `json:"anomaly_threshold"`
	ThreatThreshold             float64       `json:"threat_threshold"`
	RetentionPeriod             time.Duration `json:"retention_period"`
	AlertOnSuspiciousActivity   bool          `json:"alert_on_suspicious_activity"`
}

// SecurityEventCollector collects and stores security events
type SecurityEventCollector interface {
	CollectAuthenticationEvent(event AuthenticationEvent) error
	CollectAuthorizationEvent(event AuthorizationEvent) error
	CollectAccessEvent(event AccessEvent) error
	CollectSecurityEvent(event SecurityEvent) error
	GetEvents(filter SecurityEventFilter) ([]SecurityEvent, error)
	GetStats() SecurityEventStats
}

// AnomalyDetector detects anomalous security patterns
type AnomalyDetector interface {
	DetectAnomalies(events []SecurityEvent) ([]AnomalyAlert, error)
	TrainModel(events []SecurityEvent) error
	GetAnomalyScore(event SecurityEvent) (float64, error)
	IsAnomalous(event SecurityEvent) (bool, error)
}

// ThreatDetector detects security threats
type ThreatDetector interface {
	DetectThreats(events []SecurityEvent) ([]ThreatAlert, error)
	IsThreat(event SecurityEvent) (bool, ThreatLevel, error)
	GetThreatScore(event SecurityEvent) (float64, error)
	UpdateThreatIntelligence(data ThreatIntelligenceData) error
}

// SecurityRateLimiter provides rate limiting for security events
type SecurityRateLimiter interface {
	IsAllowed(identifier string, action string) (bool, error)
	RecordAttempt(identifier string, action string, success bool) error
	GetFailedAttempts(identifier string, action string) (int, error)
	IsLocked(identifier string, action string) (bool, time.Duration, error)
	LockIdentifier(identifier string, action string, duration time.Duration) error
	UnlockIdentifier(identifier string, action string) error
}

// IPReputationChecker checks IP reputation
type IPReputationChecker interface {
	CheckReputation(ip string) (IPReputation, error)
	IsBlacklisted(ip string) (bool, error)
	IsTrusted(ip string) (bool, error)
	UpdateReputation(ip string, reputation IPReputation) error
}

// Security event types
type SecurityEventType string

const (
	EventTypeAuthentication SecurityEventType = "authentication"
	EventTypeAuthorization  SecurityEventType = "authorization"
	EventTypeAccess         SecurityEventType = "access"
	EventTypeSecurity       SecurityEventType = "security"
	EventTypeAnomaly        SecurityEventType = "anomaly"
	EventTypeThreat         SecurityEventType = "threat"
)

// Security event status
type SecurityEventStatus string

const (
	EventStatusSuccess    SecurityEventStatus = "success"
	EventStatusFailure    SecurityEventStatus = "failure"
	EventStatusSuspicious SecurityEventStatus = "suspicious"
	EventStatusBlocked    SecurityEventStatus = "blocked"
)

// Base security event
type SecurityEvent struct {
	ID          string                 `json:"id"`
	Type        SecurityEventType      `json:"type"`
	Status      SecurityEventStatus    `json:"status"`
	Timestamp   time.Time              `json:"timestamp"`
	UserID      string                 `json:"user_id,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	IPAddress   string                 `json:"ip_address"`
	UserAgent   string                 `json:"user_agent"`
	Resource    string                 `json:"resource,omitempty"`
	Action      string                 `json:"action"`
	Details     map[string]interface{} `json:"details"`
	Risk        RiskLevel              `json:"risk"`
	Severity    SeverityLevel          `json:"severity"`
	Location    GeoLocation            `json:"location,omitempty"`
	DeviceInfo  DeviceInfo             `json:"device_info,omitempty"`
	Context     SecurityContext        `json:"context,omitempty"`
	Fingerprint string                 `json:"fingerprint"`
}

// Authentication event
type AuthenticationEvent struct {
	SecurityEvent
	AuthMethod     string `json:"auth_method"`
	Success        bool   `json:"success"`
	FailureReason  string `json:"failure_reason,omitempty"`
	TokenID        string `json:"token_id,omitempty"`
	ClientID       string `json:"client_id,omitempty"`
	Scopes         string `json:"scopes,omitempty"`
	MFAUsed        bool   `json:"mfa_used"`
	NewDevice      bool   `json:"new_device"`
	SuspiciousFlag bool   `json:"suspicious_flag"`
}

// Authorization event
type AuthorizationEvent struct {
	SecurityEvent
	Permission      string                 `json:"permission"`
	Roles           []string               `json:"roles"`
	Granted         bool                   `json:"granted"`
	DenialReason    string                 `json:"denial_reason,omitempty"`
	PolicyEvaluated string                 `json:"policy_evaluated,omitempty"`
	ContextData     map[string]interface{} `json:"context_data,omitempty"`
}

// Access event
type AccessEvent struct {
	SecurityEvent
	Method        string            `json:"method"`
	URL           string            `json:"url"`
	StatusCode    int               `json:"status_code"`
	ResponseTime  time.Duration     `json:"response_time"`
	BytesSent     int64             `json:"bytes_sent"`
	BytesReceived int64             `json:"bytes_received"`
	Headers       map[string]string `json:"headers,omitempty"`
	QueryParams   map[string]string `json:"query_params,omitempty"`
	Referrer      string            `json:"referrer,omitempty"`
}

// Risk and severity levels
type RiskLevel string
type SeverityLevel string
type ThreatLevel string

const (
	RiskLevelLow      RiskLevel = "low"
	RiskLevelMedium   RiskLevel = "medium"
	RiskLevelHigh     RiskLevel = "high"
	RiskLevelCritical RiskLevel = "critical"

	SeverityLevelInfo     SeverityLevel = "info"
	SeverityLevelWarning  SeverityLevel = "warning"
	SeverityLevelError    SeverityLevel = "error"
	SeverityLevelCritical SeverityLevel = "critical"

	ThreatLevelLow      ThreatLevel = "low"
	ThreatLevelMedium   ThreatLevel = "medium"
	ThreatLevelHigh     ThreatLevel = "high"
	ThreatLevelCritical ThreatLevel = "critical"
)

// Supporting types
type GeoLocation struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	ISP       string  `json:"isp"`
	ASN       string  `json:"asn"`
}

type DeviceInfo struct {
	Type          string `json:"type"`
	OS            string `json:"os"`
	Browser       string `json:"browser"`
	Version       string `json:"version"`
	Mobile        bool   `json:"mobile"`
	Fingerprint   string `json:"fingerprint"`
	TrustedDevice bool   `json:"trusted_device"`
}

type SecurityContext struct {
	RequestID     string            `json:"request_id"`
	TraceID       string            `json:"trace_id"`
	SpanID        string            `json:"span_id"`
	CorrelationID string            `json:"correlation_id"`
	Environment   string            `json:"environment"`
	Service       string            `json:"service"`
	Version       string            `json:"version"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

type IPReputation struct {
	Score       float64           `json:"score"`
	Category    string            `json:"category"`
	Blacklisted bool              `json:"blacklisted"`
	Trusted     bool              `json:"trusted"`
	Sources     []string          `json:"sources"`
	LastUpdated time.Time         `json:"last_updated"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type AnomalyAlert struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Score       float64                `json:"score"`
	Threshold   float64                `json:"threshold"`
	Event       SecurityEvent          `json:"event"`
	Patterns    []string               `json:"patterns"`
	Description string                 `json:"description"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type ThreatAlert struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Level       ThreatLevel            `json:"level"`
	Score       float64                `json:"score"`
	Event       SecurityEvent          `json:"event"`
	Indicators  []string               `json:"indicators"`
	Description string                 `json:"description"`
	Timestamp   time.Time              `json:"timestamp"`
	MITRE       MITREMapping           `json:"mitre,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type MITREMapping struct {
	TacticID       string `json:"tactic_id"`
	TacticName     string `json:"tactic_name"`
	TechniqueID    string `json:"technique_id"`
	TechniqueName  string `json:"technique_name"`
	SubTechniqueID string `json:"sub_technique_id,omitempty"`
}

type ThreatIntelligenceData struct {
	IOCs        []IOC             `json:"iocs"`
	Signatures  []ThreatSignature `json:"signatures"`
	Reputation  []IPReputation    `json:"reputation"`
	LastUpdated time.Time         `json:"last_updated"`
}

type IOC struct {
	Type        string    `json:"type"`
	Value       string    `json:"value"`
	Confidence  float64   `json:"confidence"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

type ThreatSignature struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Pattern     string            `json:"pattern"`
	Type        string            `json:"type"`
	Severity    SeverityLevel     `json:"severity"`
	Description string            `json:"description"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Filter and stats types
type SecurityEventFilter struct {
	Types       []SecurityEventType   `json:"types,omitempty"`
	Statuses    []SecurityEventStatus `json:"statuses,omitempty"`
	UserIDs     []string              `json:"user_ids,omitempty"`
	IPAddresses []string              `json:"ip_addresses,omitempty"`
	TimeRange   TimeRange             `json:"time_range"`
	RiskLevels  []RiskLevel           `json:"risk_levels,omitempty"`
	Limit       int                   `json:"limit"`
	Offset      int                   `json:"offset"`
}

type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type SecurityEventStats struct {
	TotalEvents            int64                         `json:"total_events"`
	EventsByType           map[SecurityEventType]int64   `json:"events_by_type"`
	EventsByStatus         map[SecurityEventStatus]int64 `json:"events_by_status"`
	EventsByRisk           map[RiskLevel]int64           `json:"events_by_risk"`
	EventsBySeverity       map[SeverityLevel]int64       `json:"events_by_severity"`
	TopUsers               []UserEventStats              `json:"top_users"`
	TopIPs                 []IPEventStats                `json:"top_ips"`
	FailedAuthAttempts     int64                         `json:"failed_auth_attempts"`
	SuccessfulAuthAttempts int64                         `json:"successful_auth_attempts"`
	BlockedRequests        int64                         `json:"blocked_requests"`
	AnomaliesDetected      int64                         `json:"anomalies_detected"`
	ThreatsDetected        int64                         `json:"threats_detected"`
	LastUpdated            time.Time                     `json:"last_updated"`
}

type UserEventStats struct {
	UserID     string    `json:"user_id"`
	EventCount int64     `json:"event_count"`
	RiskScore  float64   `json:"risk_score"`
	LastSeen   time.Time `json:"last_seen"`
}

type IPEventStats struct {
	IPAddress  string       `json:"ip_address"`
	EventCount int64        `json:"event_count"`
	RiskScore  float64      `json:"risk_score"`
	Reputation IPReputation `json:"reputation"`
	LastSeen   time.Time    `json:"last_seen"`
}

type SecurityStats struct {
	EventsCollected       int64     `json:"events_collected"`
	AnomaliesDetected     int64     `json:"anomalies_detected"`
	ThreatsDetected       int64     `json:"threats_detected"`
	BlockedRequests       int64     `json:"blocked_requests"`
	FailedAuthentications int64     `json:"failed_authentications"`
	SuspiciousActivities  int64     `json:"suspicious_activities"`
	LastEventTime         time.Time `json:"last_event_time"`
	LastAnomalyTime       time.Time `json:"last_anomaly_time"`
	LastThreatTime        time.Time `json:"last_threat_time"`
}

// NewSecurityMonitor creates a new security monitor
func NewSecurityMonitor(config SecurityConfig) (*SecurityMonitor, error) {
	monitor := &SecurityMonitor{
		config: config,
		stats:  SecurityStats{},
	}

	// Initialize components
	if config.Enabled {
		// Create event collector
		eventCollector, err := NewInMemorySecurityEventCollector(config.RetentionPeriod)
		if err != nil {
			return nil, fmt.Errorf("failed to create event collector: %w", err)
		}
		monitor.eventCollector = eventCollector

		// Create anomaly detector
		if config.AnomalyDetection {
			anomalyDetector := NewStatisticalAnomalyDetector(config.AnomalyThreshold)
			monitor.anomalyDetector = anomalyDetector
		}

		// Create threat detector
		if config.ThreatDetection {
			threatDetector := NewRuleBasedThreatDetector(config.ThreatThreshold)
			monitor.threatDetector = threatDetector
		}

		// Create rate limiter
		if config.RateLimitingEnabled {
			rateLimiter := NewInMemorySecurityRateLimiter(config.MaxFailedAttempts, config.LockoutDuration)
			monitor.rateLimiter = rateLimiter
		}

		// Create IP reputation checker
		if config.IPReputationChecking {
			ipChecker := NewBasicIPReputationChecker()
			monitor.ipReputationChecker = ipChecker
		}
	}

	return monitor, nil
}

// Middleware methods
func (sm *SecurityMonitor) AuthenticationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !sm.config.Enabled || !sm.config.CollectAuthenticationEvents {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		// Collect authentication event after request
		go sm.collectAuthenticationEvent(c, start)
	}
}

func (sm *SecurityMonitor) AuthorizationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !sm.config.Enabled || !sm.config.CollectAuthorizationEvents {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		// Collect authorization event after request
		go sm.collectAuthorizationEvent(c, start)
	}
}

func (sm *SecurityMonitor) AccessMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !sm.config.Enabled || !sm.config.CollectAccessPatterns {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		// Collect access event after request
		go sm.collectAccessEvent(c, start)
	}
}

func (sm *SecurityMonitor) SecurityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !sm.config.Enabled {
			c.Next()
			return
		}

		// Pre-request security checks
		if blocked, reason := sm.preRequestSecurityCheck(c); blocked {
			sm.blockRequest(c, reason)
			return
		}

		start := time.Now()
		c.Next()

		// Post-request security analysis
		go sm.postRequestSecurityAnalysis(c, start)
	}
}

// Event collection methods
func (sm *SecurityMonitor) collectAuthenticationEvent(c *gin.Context, start time.Time) {
	event := sm.buildAuthenticationEvent(c, start)

	if err := sm.eventCollector.CollectAuthenticationEvent(event); err != nil {
		// Log error but don't fail the request
		return
	}

	sm.updateStats("authentication", event.Status)

	// Check for anomalies and threats
	sm.analyzeEvent(event.SecurityEvent)
}

func (sm *SecurityMonitor) collectAuthorizationEvent(c *gin.Context, start time.Time) {
	event := sm.buildAuthorizationEvent(c, start)

	if err := sm.eventCollector.CollectAuthorizationEvent(event); err != nil {
		return
	}

	sm.updateStats("authorization", event.Status)
	sm.analyzeEvent(event.SecurityEvent)
}

func (sm *SecurityMonitor) collectAccessEvent(c *gin.Context, start time.Time) {
	event := sm.buildAccessEvent(c, start)

	if err := sm.eventCollector.CollectAccessEvent(event); err != nil {
		return
	}

	sm.updateStats("access", event.Status)
	sm.analyzeEvent(event.SecurityEvent)
}

// Event building methods
func (sm *SecurityMonitor) buildAuthenticationEvent(c *gin.Context, start time.Time) AuthenticationEvent {
	baseEvent := sm.buildBaseSecurityEvent(c, EventTypeAuthentication)

	// Extract authentication-specific data
	authMethod := sm.extractAuthMethod(c)
	success := sm.isAuthenticationSuccessful(c)
	failureReason := sm.extractFailureReason(c)
	tokenID := sm.extractTokenID(c)
	clientID := sm.extractClientID(c)
	scopes := sm.extractScopes(c)
	mfaUsed := sm.isMFAUsed(c)
	newDevice := sm.isNewDevice(c)
	suspicious := sm.isSuspiciousAuth(c)

	if success {
		baseEvent.Status = EventStatusSuccess
		baseEvent.Risk = RiskLevelLow
		baseEvent.Severity = SeverityLevelInfo
	} else {
		baseEvent.Status = EventStatusFailure
		baseEvent.Risk = sm.calculateAuthFailureRisk(c)
		baseEvent.Severity = SeverityLevelWarning
	}

	return AuthenticationEvent{
		SecurityEvent:  baseEvent,
		AuthMethod:     authMethod,
		Success:        success,
		FailureReason:  failureReason,
		TokenID:        tokenID,
		ClientID:       clientID,
		Scopes:         scopes,
		MFAUsed:        mfaUsed,
		NewDevice:      newDevice,
		SuspiciousFlag: suspicious,
	}
}

func (sm *SecurityMonitor) buildAuthorizationEvent(c *gin.Context, start time.Time) AuthorizationEvent {
	baseEvent := sm.buildBaseSecurityEvent(c, EventTypeAuthorization)

	permission := sm.extractPermission(c)
	roles := sm.extractRoles(c)
	granted := sm.isAuthorizationGranted(c)
	denialReason := sm.extractDenialReason(c)
	policy := sm.extractPolicyEvaluated(c)
	contextData := sm.extractAuthorizationContext(c)

	if granted {
		baseEvent.Status = EventStatusSuccess
		baseEvent.Risk = RiskLevelLow
		baseEvent.Severity = SeverityLevelInfo
	} else {
		baseEvent.Status = EventStatusFailure
		baseEvent.Risk = sm.calculateAuthorizationFailureRisk(c)
		baseEvent.Severity = SeverityLevelWarning
	}

	return AuthorizationEvent{
		SecurityEvent:   baseEvent,
		Permission:      permission,
		Roles:           roles,
		Granted:         granted,
		DenialReason:    denialReason,
		PolicyEvaluated: policy,
		ContextData:     contextData,
	}
}

func (sm *SecurityMonitor) buildAccessEvent(c *gin.Context, start time.Time) AccessEvent {
	baseEvent := sm.buildBaseSecurityEvent(c, EventTypeAccess)

	method := c.Request.Method
	url := c.Request.URL.String()
	statusCode := c.Writer.Status()
	responseTime := time.Since(start)
	bytesSent := int64(c.Writer.Size())
	bytesReceived := c.Request.ContentLength
	headers := sm.extractRelevantHeaders(c)
	queryParams := sm.extractQueryParams(c)
	referrer := c.Request.Referer()

	// Determine status and risk based on HTTP status code
	switch {
	case statusCode >= 200 && statusCode < 300:
		baseEvent.Status = EventStatusSuccess
		baseEvent.Risk = RiskLevelLow
		baseEvent.Severity = SeverityLevelInfo
	case statusCode >= 400 && statusCode < 500:
		baseEvent.Status = EventStatusFailure
		baseEvent.Risk = sm.calculateAccessFailureRisk(statusCode, c)
		baseEvent.Severity = SeverityLevelWarning
	case statusCode >= 500:
		baseEvent.Status = EventStatusFailure
		baseEvent.Risk = RiskLevelHigh
		baseEvent.Severity = SeverityLevelError
	}

	return AccessEvent{
		SecurityEvent: baseEvent,
		Method:        method,
		URL:           url,
		StatusCode:    statusCode,
		ResponseTime:  responseTime,
		BytesSent:     bytesSent,
		BytesReceived: bytesReceived,
		Headers:       headers,
		QueryParams:   queryParams,
		Referrer:      referrer,
	}
}

func (sm *SecurityMonitor) buildBaseSecurityEvent(c *gin.Context, eventType SecurityEventType) SecurityEvent {
	now := time.Now()

	return SecurityEvent{
		ID:          ulid.Make().String(),
		Type:        eventType,
		Timestamp:   now,
		UserID:      sm.extractUserID(c),
		SessionID:   sm.extractSessionID(c),
		IPAddress:   sm.extractIPAddress(c),
		UserAgent:   c.Request.UserAgent(),
		Resource:    c.Request.URL.Path,
		Action:      c.Request.Method,
		Details:     make(map[string]interface{}),
		Location:    sm.extractGeoLocation(c),
		DeviceInfo:  sm.extractDeviceInfo(c),
		Context:     sm.extractSecurityContext(c),
		Fingerprint: sm.generateEventFingerprint(c),
	}
}

// Security analysis methods
func (sm *SecurityMonitor) preRequestSecurityCheck(c *gin.Context) (blocked bool, reason string) {
	// IP reputation check
	if sm.config.IPReputationChecking && sm.ipReputationChecker != nil {
		ip := sm.extractIPAddress(c)
		if blacklisted, err := sm.ipReputationChecker.IsBlacklisted(ip); err == nil && blacklisted {
			return true, "IP address is blacklisted"
		}
	}

	// Rate limiting check
	if sm.config.RateLimitingEnabled && sm.rateLimiter != nil {
		identifier := sm.extractRateLimitIdentifier(c)
		action := c.Request.Method + ":" + c.Request.URL.Path

		if allowed, err := sm.rateLimiter.IsAllowed(identifier, action); err == nil && !allowed {
			return true, "Rate limit exceeded"
		}

		if locked, _, err := sm.rateLimiter.IsLocked(identifier, action); err == nil && locked {
			return true, "Account temporarily locked due to suspicious activity"
		}
	}

	return false, ""
}

func (sm *SecurityMonitor) postRequestSecurityAnalysis(c *gin.Context, start time.Time) {
	if sm.config.CollectSecurityEvents {
		event := sm.buildBaseSecurityEvent(c, EventTypeSecurity)
		event.Details["response_time"] = time.Since(start).Milliseconds()
		event.Details["status_code"] = c.Writer.Status()

		sm.eventCollector.CollectSecurityEvent(event)
		sm.analyzeEvent(event)
	}
}

func (sm *SecurityMonitor) analyzeEvent(event SecurityEvent) {
	// Anomaly detection
	if sm.config.AnomalyDetection && sm.anomalyDetector != nil {
		if anomalous, err := sm.anomalyDetector.IsAnomalous(event); err == nil && anomalous {
			sm.handleAnomaly(event)
		}
	}

	// Threat detection
	if sm.config.ThreatDetection && sm.threatDetector != nil {
		if threat, level, err := sm.threatDetector.IsThreat(event); err == nil && threat {
			sm.handleThreat(event, level)
		}
	}
}

func (sm *SecurityMonitor) handleAnomaly(event SecurityEvent) {
	sm.mutex.Lock()
	sm.stats.AnomaliesDetected++
	sm.stats.LastAnomalyTime = time.Now()
	sm.mutex.Unlock()

	if sm.config.AlertOnSuspiciousActivity {
		// Create anomaly alert
		alert := AnomalyAlert{
			ID:          ulid.Make().String(),
			Type:        "behavioral_anomaly",
			Event:       event,
			Timestamp:   time.Now(),
			Description: "Anomalous behavior detected",
		}

		// Send alert (implementation would depend on alerting system)
		sm.sendAnomalyAlert(alert)
	}
}

func (sm *SecurityMonitor) handleThreat(event SecurityEvent, level ThreatLevel) {
	sm.mutex.Lock()
	sm.stats.ThreatsDetected++
	sm.stats.LastThreatTime = time.Now()
	sm.mutex.Unlock()

	if sm.config.AlertOnSuspiciousActivity {
		// Create threat alert
		alert := ThreatAlert{
			ID:          ulid.Make().String(),
			Type:        "security_threat",
			Level:       level,
			Event:       event,
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("Security threat detected at %s level", level),
		}

		// Send alert
		sm.sendThreatAlert(alert)
	}
}

func (sm *SecurityMonitor) blockRequest(c *gin.Context, reason string) {
	sm.mutex.Lock()
	sm.stats.BlockedRequests++
	sm.mutex.Unlock()

	// Log security event
	event := sm.buildBaseSecurityEvent(c, EventTypeSecurity)
	event.Status = EventStatusBlocked
	event.Risk = RiskLevelHigh
	event.Severity = SeverityLevelError
	event.Details["block_reason"] = reason

	sm.eventCollector.CollectSecurityEvent(event)

	c.JSON(http.StatusForbidden, gin.H{
		"error":   "Access Denied",
		"message": "Request blocked for security reasons",
		"code":    "SECURITY_BLOCK",
	})
	c.Abort()
}

// Helper methods for data extraction
func (sm *SecurityMonitor) extractUserID(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractSessionID(c *gin.Context) string {
	if sessionID, exists := c.Get("session_id"); exists {
		if id, ok := sessionID.(string); ok {
			return id
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractIPAddress(c *gin.Context) string {
	// Check for forwarded IP headers
	if ip := c.GetHeader("X-Forwarded-For"); ip != "" {
		// Take the first IP if multiple are present
		if ips := strings.Split(ip, ","); len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	if ip := c.GetHeader("X-Real-IP"); ip != "" {
		return ip
	}

	// Fall back to remote address
	ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	return ip
}

func (sm *SecurityMonitor) extractAuthMethod(c *gin.Context) string {
	if method, exists := c.Get("auth_method"); exists {
		if m, ok := method.(string); ok {
			return m
		}
	}

	// Detect from headers
	if c.GetHeader("Authorization") != "" {
		if strings.HasPrefix(c.GetHeader("Authorization"), "Bearer ") {
			return "jwt"
		}
		if strings.HasPrefix(c.GetHeader("Authorization"), "Basic ") {
			return "basic"
		}
	}

	return "unknown"
}

func (sm *SecurityMonitor) isAuthenticationSuccessful(c *gin.Context) bool {
	// Check if user is authenticated
	if _, exists := c.Get("user"); exists {
		return true
	}

	// Check status code
	return c.Writer.Status() == http.StatusOK
}

func (sm *SecurityMonitor) extractFailureReason(c *gin.Context) string {
	if reason, exists := c.Get("auth_failure_reason"); exists {
		if r, ok := reason.(string); ok {
			return r
		}
	}

	switch c.Writer.Status() {
	case http.StatusUnauthorized:
		return "invalid_credentials"
	case http.StatusForbidden:
		return "access_denied"
	default:
		return "unknown"
	}
}

func (sm *SecurityMonitor) extractTokenID(c *gin.Context) string {
	if tokenID, exists := c.Get("token_id"); exists {
		if id, ok := tokenID.(string); ok {
			return id
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractClientID(c *gin.Context) string {
	if clientID, exists := c.Get("client_id"); exists {
		if id, ok := clientID.(string); ok {
			return id
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractScopes(c *gin.Context) string {
	if scopes, exists := c.Get("scopes"); exists {
		if s, ok := scopes.([]string); ok {
			return strings.Join(s, " ")
		}
	}
	return ""
}

func (sm *SecurityMonitor) isMFAUsed(c *gin.Context) bool {
	if mfa, exists := c.Get("mfa_used"); exists {
		if used, ok := mfa.(bool); ok {
			return used
		}
	}
	return false
}

func (sm *SecurityMonitor) isNewDevice(c *gin.Context) bool {
	if newDevice, exists := c.Get("new_device"); exists {
		if isNew, ok := newDevice.(bool); ok {
			return isNew
		}
	}
	return false
}

func (sm *SecurityMonitor) isSuspiciousAuth(c *gin.Context) bool {
	// Implement suspicious authentication detection logic
	// This could check for unusual patterns, locations, etc.
	return false
}

func (sm *SecurityMonitor) extractPermission(c *gin.Context) string {
	if permission, exists := c.Get("required_permission"); exists {
		if p, ok := permission.(string); ok {
			return p
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractRoles(c *gin.Context) []string {
	if roles, exists := c.Get("user_roles"); exists {
		if r, ok := roles.([]string); ok {
			return r
		}
	}
	return []string{}
}

func (sm *SecurityMonitor) isAuthorizationGranted(c *gin.Context) bool {
	return c.Writer.Status() != http.StatusForbidden
}

func (sm *SecurityMonitor) extractDenialReason(c *gin.Context) string {
	if reason, exists := c.Get("authorization_denial_reason"); exists {
		if r, ok := reason.(string); ok {
			return r
		}
	}

	if c.Writer.Status() == http.StatusForbidden {
		return "insufficient_permissions"
	}

	return ""
}

func (sm *SecurityMonitor) extractPolicyEvaluated(c *gin.Context) string {
	if policy, exists := c.Get("evaluated_policy"); exists {
		if p, ok := policy.(string); ok {
			return p
		}
	}
	return ""
}

func (sm *SecurityMonitor) extractAuthorizationContext(c *gin.Context) map[string]interface{} {
	if context, exists := c.Get("authorization_context"); exists {
		if ctx, ok := context.(map[string]interface{}); ok {
			return ctx
		}
	}
	return make(map[string]interface{})
}

func (sm *SecurityMonitor) extractRelevantHeaders(c *gin.Context) map[string]string {
	headers := make(map[string]string)

	// Only collect security-relevant headers
	relevantHeaders := []string{
		"User-Agent",
		"Referer",
		"X-Forwarded-For",
		"X-Real-IP",
		"Accept",
		"Accept-Language",
		"Accept-Encoding",
		"Content-Type",
	}

	for _, header := range relevantHeaders {
		if value := c.GetHeader(header); value != "" {
			headers[header] = value
		}
	}

	return headers
}

func (sm *SecurityMonitor) extractQueryParams(c *gin.Context) map[string]string {
	params := make(map[string]string)

	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			// Only store the first value for simplicity
			params[key] = values[0]
		}
	}

	return params
}

func (sm *SecurityMonitor) extractGeoLocation(c *gin.Context) GeoLocation {
	// This would typically integrate with a GeoIP service
	// For now, return empty location
	return GeoLocation{}
}

func (sm *SecurityMonitor) extractDeviceInfo(c *gin.Context) DeviceInfo {
	userAgent := c.Request.UserAgent()

	// Basic user agent parsing (in production, use a proper library)
	info := DeviceInfo{
		Type:        "unknown",
		OS:          "unknown",
		Browser:     "unknown",
		Version:     "unknown",
		Mobile:      strings.Contains(strings.ToLower(userAgent), "mobile"),
		Fingerprint: sm.generateDeviceFingerprint(c),
	}

	// Simple browser detection
	switch {
	case strings.Contains(userAgent, "Chrome"):
		info.Browser = "Chrome"
	case strings.Contains(userAgent, "Firefox"):
		info.Browser = "Firefox"
	case strings.Contains(userAgent, "Safari"):
		info.Browser = "Safari"
	case strings.Contains(userAgent, "Edge"):
		info.Browser = "Edge"
	}

	return info
}

func (sm *SecurityMonitor) extractSecurityContext(c *gin.Context) SecurityContext {
	context := SecurityContext{
		Environment: "production", // This should come from config
		Service:     "golaravel",  // This should come from config
		Version:     "1.0.0",      // This should come from config
		Metadata:    make(map[string]string),
	}

	// Extract request ID if available
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		context.RequestID = requestID
	}

	// Extract trace information if available
	if traceID, exists := c.Get("trace_id"); exists {
		if id, ok := traceID.(string); ok {
			context.TraceID = id
		}
	}

	if spanID, exists := c.Get("span_id"); exists {
		if id, ok := spanID.(string); ok {
			context.SpanID = id
		}
	}

	return context
}

func (sm *SecurityMonitor) generateEventFingerprint(c *gin.Context) string {
	// Create a fingerprint based on request characteristics
	data := fmt.Sprintf("%s:%s:%s:%s",
		c.Request.Method,
		c.Request.URL.Path,
		sm.extractIPAddress(c),
		c.Request.UserAgent(),
	)

	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)[:16]
}

func (sm *SecurityMonitor) generateDeviceFingerprint(c *gin.Context) string {
	// Create a device fingerprint based on headers
	data := fmt.Sprintf("%s:%s:%s",
		c.Request.UserAgent(),
		c.GetHeader("Accept"),
		c.GetHeader("Accept-Language"),
	)

	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)[:16]
}

// Risk calculation methods
func (sm *SecurityMonitor) calculateAuthFailureRisk(c *gin.Context) RiskLevel {
	ip := sm.extractIPAddress(c)

	// Check IP reputation
	if sm.ipReputationChecker != nil {
		if blacklisted, err := sm.ipReputationChecker.IsBlacklisted(ip); err == nil && blacklisted {
			return RiskLevelCritical
		}
	}

	// Check for repeated failures
	if sm.rateLimiter != nil {
		identifier := sm.extractRateLimitIdentifier(c)
		if attempts, err := sm.rateLimiter.GetFailedAttempts(identifier, "auth"); err == nil {
			switch {
			case attempts > 10:
				return RiskLevelCritical
			case attempts > 5:
				return RiskLevelHigh
			case attempts > 2:
				return RiskLevelMedium
			}
		}
	}

	return RiskLevelLow
}

func (sm *SecurityMonitor) calculateAuthorizationFailureRisk(c *gin.Context) RiskLevel {
	// Authorization failures are generally less risky than authentication failures
	// unless they indicate privilege escalation attempts

	permission := sm.extractPermission(c)
	if strings.Contains(permission, "admin") || strings.Contains(permission, "system") {
		return RiskLevelHigh
	}

	return RiskLevelMedium
}

func (sm *SecurityMonitor) calculateAccessFailureRisk(statusCode int, c *gin.Context) RiskLevel {
	switch statusCode {
	case http.StatusUnauthorized:
		return RiskLevelMedium
	case http.StatusForbidden:
		return RiskLevelMedium
	case http.StatusNotFound:
		// Could indicate scanning/probing
		return RiskLevelLow
	case http.StatusTooManyRequests:
		return RiskLevelHigh
	default:
		return RiskLevelLow
	}
}

func (sm *SecurityMonitor) extractRateLimitIdentifier(c *gin.Context) string {
	// Use user ID if available, otherwise IP address
	if userID := sm.extractUserID(c); userID != "" {
		return "user:" + userID
	}
	return "ip:" + sm.extractIPAddress(c)
}

// Stats and utility methods
func (sm *SecurityMonitor) updateStats(eventType string, status SecurityEventStatus) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.stats.EventsCollected++
	sm.stats.LastEventTime = time.Now()

	if status == EventStatusFailure {
		if eventType == "authentication" {
			sm.stats.FailedAuthentications++
		}
	}

	if status == EventStatusSuspicious {
		sm.stats.SuspiciousActivities++
	}
}

func (sm *SecurityMonitor) sendAnomalyAlert(alert AnomalyAlert) {
	// Implementation would send alert through configured channels
	// For now, just log it
	fmt.Printf("ANOMALY ALERT: %s - %s\n", alert.Type, alert.Description)
}

func (sm *SecurityMonitor) sendThreatAlert(alert ThreatAlert) {
	// Implementation would send alert through configured channels
	// For now, just log it
	fmt.Printf("THREAT ALERT: %s - %s (Level: %s)\n", alert.Type, alert.Description, alert.Level)
}

// Public methods for getting stats and events
func (sm *SecurityMonitor) GetStats() SecurityStats {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	return sm.stats
}

func (sm *SecurityMonitor) GetEvents(filter SecurityEventFilter) ([]SecurityEvent, error) {
	if sm.eventCollector == nil {
		return nil, fmt.Errorf("event collector not initialized")
	}

	return sm.eventCollector.GetEvents(filter)
}

func (sm *SecurityMonitor) GetEventStats() (SecurityEventStats, error) {
	if sm.eventCollector == nil {
		return SecurityEventStats{}, fmt.Errorf("event collector not initialized")
	}

	return sm.eventCollector.GetStats(), nil
}

// Close shuts down the security monitor
func (sm *SecurityMonitor) Close() error {
	// Cleanup resources if needed
	return nil
}
