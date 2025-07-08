package oauth

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// SecurityService handles OAuth security features
type SecurityService struct {
	db                   *database.Database
	geoLocationAPI       string
	suspiciousThreshold  int
	rateLimitWindow      time.Duration
	maxRequestsPerWindow int
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	ID         string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	UserID     string                 `json:"user_id" gorm:"type:char(26);index"`
	ClientID   string                 `json:"client_id" gorm:"type:char(26);index"`
	EventType  string                 `json:"event_type" gorm:"index"`
	Severity   string                 `json:"severity" gorm:"index"` // low, medium, high, critical
	IPAddress  string                 `json:"ip_address" gorm:"index"`
	UserAgent  string                 `json:"user_agent"`
	Location   *GeoLocation           `json:"location" gorm:"type:jsonb"`
	Details    map[string]interface{} `json:"details" gorm:"type:jsonb"`
	CreatedAt  time.Time              `json:"created_at"`
	ResolvedAt *time.Time             `json:"resolved_at"`
	Status     string                 `json:"status" gorm:"default:'active'"` // active, resolved, false_positive
}

// GeoLocation represents geographic location information
type GeoLocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ISP         string  `json:"isp"`
	Timezone    string  `json:"timezone"`
}

// RateLimitEntry tracks rate limiting per IP/user
type RateLimitEntry struct {
	ID           string    `json:"id" gorm:"primaryKey;type:char(26)"`
	Identifier   string    `json:"identifier" gorm:"index"` // IP address or user ID
	Type         string    `json:"type" gorm:"index"`       // ip, user, client
	RequestCount int       `json:"request_count"`
	WindowStart  time.Time `json:"window_start" gorm:"index"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SecurityRule represents a security rule configuration
type SecurityRule struct {
	ID          string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	Name        string                 `json:"name" gorm:"unique"`
	Description string                 `json:"description"`
	RuleType    string                 `json:"rule_type"` // geo_restriction, rate_limit, suspicious_activity
	IsActive    bool                   `json:"is_active" gorm:"default:true"`
	Config      map[string]interface{} `json:"config" gorm:"type:jsonb"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// SecurityAlert represents a security alert
type SecurityAlert struct {
	ID        string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	UserID    string                 `json:"user_id" gorm:"type:char(26);index"`
	ClientID  string                 `json:"client_id" gorm:"type:char(26);index"`
	AlertType string                 `json:"alert_type" gorm:"index"`
	Severity  string                 `json:"severity" gorm:"index"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details" gorm:"type:jsonb"`
	IsRead    bool                   `json:"is_read" gorm:"default:false"`
	CreatedAt time.Time              `json:"created_at"`
	ReadAt    *time.Time             `json:"read_at"`
}

// NewSecurityService creates a new security service
func NewSecurityService(db *database.Database) *SecurityService {
	return &SecurityService{
		db:                   db,
		geoLocationAPI:       "http://ip-api.com/json/", // Free IP geolocation API
		suspiciousThreshold:  3,                         // Number of suspicious events before alerting
		rateLimitWindow:      time.Hour,                 // 1 hour window
		maxRequestsPerWindow: 100,                       // Max requests per window
	}
}

// CheckRateLimit checks if the request should be rate limited
func (s *SecurityService) CheckRateLimit(ctx *gin.Context, identifier, limitType string) error {
	now := time.Now()
	windowStart := now.Truncate(s.rateLimitWindow)

	var entry RateLimitEntry
	err := s.db.Default().Where("identifier = ? AND type = ? AND window_start = ?",
		identifier, limitType, windowStart).First(&entry).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return fmt.Errorf("failed to check rate limit: %w", err)
	}

	if err == gorm.ErrRecordNotFound {
		// Create new entry
		entry = RateLimitEntry{
			Identifier:   identifier,
			Type:         limitType,
			RequestCount: 1,
			WindowStart:  windowStart,
		}
		if err := s.db.Default().Create(&entry).Error; err != nil {
			return fmt.Errorf("failed to create rate limit entry: %w", err)
		}
	} else {
		// Update existing entry
		entry.RequestCount++
		if err := s.db.Default().Save(&entry).Error; err != nil {
			return fmt.Errorf("failed to update rate limit entry: %w", err)
		}

		if entry.RequestCount > s.maxRequestsPerWindow {
			// Log security event
			s.LogSecurityEvent(ctx, "rate_limit_exceeded", "medium", map[string]interface{}{
				"identifier":    identifier,
				"type":          limitType,
				"request_count": entry.RequestCount,
				"window_start":  windowStart,
			})

			return fmt.Errorf("rate limit exceeded: %d requests in window", entry.RequestCount)
		}
	}

	return nil
}

// CheckGeographicRestrictions validates if the request is from an allowed location
func (s *SecurityService) CheckGeographicRestrictions(ctx *gin.Context, clientID string) error {
	ip := s.getClientIP(ctx)
	if ip == "" {
		return nil // Skip if IP cannot be determined
	}

	// Skip for local/private IPs
	if s.isPrivateIP(ip) {
		return nil
	}

	location, err := s.getGeoLocation(ip)
	if err != nil {
		// Log but don't block if geolocation fails
		s.LogSecurityEvent(ctx, "geolocation_failed", "low", map[string]interface{}{
			"ip_address": ip,
			"error":      err.Error(),
		})
		return nil
	}

	// Check if country is restricted
	restrictedCountries := []string{"CN", "RU", "KP", "IR"} // Example restricted countries
	for _, restricted := range restrictedCountries {
		if location.CountryCode == restricted {
			s.LogSecurityEvent(ctx, "geographic_restriction", "high", map[string]interface{}{
				"ip_address":   ip,
				"country":      location.Country,
				"country_code": location.CountryCode,
				"client_id":    clientID,
			})

			return fmt.Errorf("access from %s is not allowed", location.Country)
		}
	}

	return nil
}

// DetectSuspiciousActivity analyzes request patterns for suspicious behavior
func (s *SecurityService) DetectSuspiciousActivity(ctx *gin.Context, userID, clientID string) error {
	ip := s.getClientIP(ctx)
	userAgent := ctx.GetHeader("User-Agent")

	// Check for rapid successive requests from same IP
	if err := s.checkRapidRequests(ip, userID); err != nil {
		return err
	}

	// Check for unusual user agent patterns
	if err := s.checkUserAgent(userAgent, userID); err != nil {
		return err
	}

	// Check for multiple failed authentication attempts
	if err := s.checkFailedAttempts(ip, userID); err != nil {
		return err
	}

	// Check for access from new locations
	if err := s.checkNewLocation(ip, userID, clientID); err != nil {
		return err
	}

	return nil
}

// LogSecurityEvent logs a security event
func (s *SecurityService) LogSecurityEvent(ctx *gin.Context, eventType, severity string, details map[string]interface{}) {
	ip := s.getClientIP(ctx)
	userAgent := ctx.GetHeader("User-Agent")

	// Get user and client from context if available
	var userID, clientID string
	if user, exists := ctx.Get("user"); exists {
		if userModel, ok := user.(*models.User); ok {
			userID = userModel.ID
		}
	}
	if client, exists := ctx.Get("oauth_client"); exists {
		if clientModel, ok := client.(*models.OAuthClient); ok {
			clientID = clientModel.ID
		}
	}

	// Get geolocation if possible
	var location *GeoLocation
	if !s.isPrivateIP(ip) {
		if loc, err := s.getGeoLocation(ip); err == nil {
			location = loc
		}
	}

	event := SecurityEvent{
		UserID:    userID,
		ClientID:  clientID,
		EventType: eventType,
		Severity:  severity,
		IPAddress: ip,
		UserAgent: userAgent,
		Location:  location,
		Details:   details,
		Status:    "active",
	}

	if err := s.db.Default().Create(&event).Error; err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to log security event: %v\n", err)
	}

	// Create alert for high severity events
	if severity == "high" || severity == "critical" {
		s.createSecurityAlert(userID, clientID, eventType, severity, details)
	}
}

// checkRapidRequests detects rapid successive requests
func (s *SecurityService) checkRapidRequests(ip, userID string) error {
	now := time.Now()
	threshold := now.Add(-time.Minute * 5) // 5 minutes ago

	var count int64
	query := s.db.Default().Model(&SecurityEvent{}).
		Where("ip_address = ? AND created_at > ?", ip, threshold)

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check rapid requests: %w", err)
	}

	if count > 50 { // More than 50 requests in 5 minutes
		return fmt.Errorf("too many rapid requests detected")
	}

	return nil
}

// checkUserAgent detects suspicious user agent patterns
func (s *SecurityService) checkUserAgent(userAgent, userID string) error {
	if userAgent == "" {
		return fmt.Errorf("missing user agent")
	}

	// Check for bot-like user agents
	suspiciousPatterns := []string{
		"bot", "crawler", "spider", "scraper", "curl", "wget", "python-requests",
	}

	lowerUA := strings.ToLower(userAgent)
	for _, pattern := range suspiciousPatterns {
		if strings.Contains(lowerUA, pattern) {
			return fmt.Errorf("suspicious user agent detected: %s", pattern)
		}
	}

	return nil
}

// checkFailedAttempts checks for multiple failed authentication attempts
func (s *SecurityService) checkFailedAttempts(ip, userID string) error {
	now := time.Now()
	threshold := now.Add(-time.Hour) // 1 hour ago

	var count int64
	query := s.db.Default().Model(&SecurityEvent{}).
		Where("event_type = ? AND ip_address = ? AND created_at > ?",
			"authentication_failed", ip, threshold)

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check failed attempts: %w", err)
	}

	if count > 5 { // More than 5 failed attempts in 1 hour
		return fmt.Errorf("too many failed authentication attempts")
	}

	return nil
}

// checkNewLocation detects access from new geographic locations
func (s *SecurityService) checkNewLocation(ip, userID, clientID string) error {
	if userID == "" || s.isPrivateIP(ip) {
		return nil
	}

	location, err := s.getGeoLocation(ip)
	if err != nil {
		return nil // Skip if geolocation fails
	}

	// Check if user has accessed from this country before
	var count int64
	err = s.db.Default().Model(&SecurityEvent{}).
		Where("user_id = ? AND details->>'country_code' = ?", userID, location.CountryCode).
		Count(&count).Error

	if err != nil {
		return fmt.Errorf("failed to check location history: %w", err)
	}

	if count == 0 {
		// New country detected - log but don't block
		details := map[string]interface{}{
			"ip_address":      ip,
			"country":         location.Country,
			"country_code":    location.CountryCode,
			"city":            location.City,
			"is_new_location": true,
		}

		// Create security alert for new location
		s.createSecurityAlert(userID, clientID, "new_location", "medium", details)

		// This will be logged by the caller, just return info
		return fmt.Errorf("access from new location: %s", location.Country)
	}

	return nil
}

// getClientIP extracts the client IP address from the request
func (s *SecurityService) getClientIP(ctx *gin.Context) string {
	// Check X-Forwarded-For header first
	forwarded := ctx.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP in the list
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	realIP := ctx.GetHeader("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(ctx.Request.RemoteAddr)
	if err != nil {
		return ctx.Request.RemoteAddr
	}

	return ip
}

// isPrivateIP checks if an IP address is private/local
func (s *SecurityService) isPrivateIP(ip string) bool {
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"::1/128",
		"fc00::/7",
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(parsedIP) {
			return true
		}
	}

	return false
}

// getGeoLocation gets geographic location for an IP address
func (s *SecurityService) getGeoLocation(ip string) (*GeoLocation, error) {
	if s.geoLocationAPI == "" {
		return nil, fmt.Errorf("geolocation API not configured")
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(s.geoLocationAPI + ip)
	if err != nil {
		return nil, fmt.Errorf("failed to get geolocation: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Status      string  `json:"status"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		Region      string  `json:"regionName"`
		City        string  `json:"city"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		ISP         string  `json:"isp"`
		Timezone    string  `json:"timezone"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode geolocation response: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("geolocation lookup failed")
	}

	return &GeoLocation{
		Country:     result.Country,
		CountryCode: result.CountryCode,
		Region:      result.Region,
		City:        result.City,
		Latitude:    result.Lat,
		Longitude:   result.Lon,
		ISP:         result.ISP,
		Timezone:    result.Timezone,
	}, nil
}

// createSecurityAlert creates a security alert for the user
func (s *SecurityService) createSecurityAlert(userID, clientID, alertType, severity string, details map[string]interface{}) {
	if userID == "" {
		return
	}

	var title, message string
	switch alertType {
	case "geographic_restriction":
		title = "Access Blocked from Restricted Location"
		message = "An attempt to access your account was blocked from a restricted geographic location."
	case "rate_limit_exceeded":
		title = "Unusual Activity Detected"
		message = "We detected an unusually high number of requests from your account."
	case "suspicious_activity":
		title = "Suspicious Activity Alert"
		message = "We detected suspicious activity on your account that may indicate unauthorized access."
	case "new_location":
		title = "New Location Access"
		message = "Your account was accessed from a new geographic location."
	default:
		title = "Security Alert"
		message = "A security event was detected on your account."
	}

	alert := SecurityAlert{
		UserID:    userID,
		ClientID:  clientID,
		AlertType: alertType,
		Severity:  severity,
		Title:     title,
		Message:   message,
		Details:   details,
	}

	if err := s.db.Default().Create(&alert).Error; err != nil {
		fmt.Printf("Failed to create security alert: %v\n", err)
	}
}

// GetSecurityEvents retrieves security events for a user
func (s *SecurityService) GetSecurityEvents(userID string, limit int) ([]SecurityEvent, error) {
	var events []SecurityEvent
	err := s.db.Default().Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

// GetSecurityAlerts retrieves security alerts for a user
func (s *SecurityService) GetSecurityAlerts(userID string, limit int) ([]SecurityAlert, error) {
	var alerts []SecurityAlert
	err := s.db.Default().Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&alerts).Error

	return alerts, err
}

// MarkAlertAsRead marks a security alert as read
func (s *SecurityService) MarkAlertAsRead(alertID, userID string) error {
	now := time.Now()
	return s.db.Default().Model(&SecurityAlert{}).
		Where("id = ? AND user_id = ?", alertID, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// GetSecurityStats returns security statistics
func (s *SecurityService) GetSecurityStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Count total security events
	var totalEvents int64
	if err := s.db.Default().Model(&SecurityEvent{}).Count(&totalEvents).Error; err != nil {
		return nil, err
	}
	stats["total_events"] = totalEvents

	// Count events by severity
	var criticalEvents, highEvents, mediumEvents, lowEvents int64
	s.db.Default().Model(&SecurityEvent{}).Where("severity = ?", "critical").Count(&criticalEvents)
	s.db.Default().Model(&SecurityEvent{}).Where("severity = ?", "high").Count(&highEvents)
	s.db.Default().Model(&SecurityEvent{}).Where("severity = ?", "medium").Count(&mediumEvents)
	s.db.Default().Model(&SecurityEvent{}).Where("severity = ?", "low").Count(&lowEvents)

	stats["critical_events"] = criticalEvents
	stats["high_events"] = highEvents
	stats["medium_events"] = mediumEvents
	stats["low_events"] = lowEvents

	// Count total alerts
	var totalAlerts int64
	if err := s.db.Default().Model(&SecurityAlert{}).Count(&totalAlerts).Error; err != nil {
		return nil, err
	}
	stats["total_alerts"] = totalAlerts

	// Count unread alerts
	var unreadAlerts int64
	if err := s.db.Default().Model(&SecurityAlert{}).Where("is_read = ?", false).Count(&unreadAlerts).Error; err != nil {
		return nil, err
	}
	stats["unread_alerts"] = unreadAlerts

	// Count active rate limit entries
	var activeLimits int64
	if err := s.db.Default().Model(&RateLimitEntry{}).Where("window_start > ?", time.Now().Add(-s.rateLimitWindow)).Count(&activeLimits).Error; err != nil {
		return nil, err
	}
	stats["active_rate_limits"] = activeLimits

	return stats, nil
}

// GetClientSecurityEvents returns security events for a specific client
func (s *SecurityService) GetClientSecurityEvents(clientID string, limit int) ([]SecurityEvent, error) {
	var events []SecurityEvent
	err := s.db.Default().Where("client_id = ?", clientID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}
