package models

import (
	"net"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// SessionStatus represents the status of a session
type SessionStatus string

const (
	SessionStatusActive    SessionStatus = "active"
	SessionStatusExpired   SessionStatus = "expired"
	SessionStatusRevoked   SessionStatus = "revoked"
	SessionStatusSuspended SessionStatus = "suspended"
)

// Session represents a user session
type Session struct {
	BaseModel

	// Session identification
	Token  string `json:"token" gorm:"unique;not null;index"`
	UserID string `json:"user_id" gorm:"type:char(26);not null;index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Session metadata
	IPAddress    string        `json:"ip_address" gorm:"not null;index"`
	UserAgent    string        `json:"user_agent" gorm:"type:text"`
	Status       SessionStatus `json:"status" gorm:"not null;default:'active';index"`
	LastActivity time.Time     `json:"last_activity" gorm:"not null;index"`
	ExpiresAt    time.Time     `json:"expires_at" gorm:"not null;index"`

	// Device and location information
	DeviceType     string `json:"device_type"`
	DeviceName     string `json:"device_name"`
	Platform       string `json:"platform"`
	Browser        string `json:"browser"`
	BrowserVersion string `json:"browser_version"`
	Country        string `json:"country"`
	City           string `json:"city"`
	Region         string `json:"region"`

	// Security information
	IsRemembered bool       `json:"is_remembered" gorm:"default:false"`
	IsTrusted    bool       `json:"is_trusted" gorm:"default:false"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	RevokedBy    *string    `json:"revoked_by,omitempty" gorm:"type:char(26)"`

	// Session data (stored as JSON)
	Data map[string]interface{} `json:"data" gorm:"type:jsonb"`
}

// TableName returns the table name for the Session model
func (Session) TableName() string {
	return "sessions"
}

// BeforeCreate hook to generate ULID and set defaults
func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = ulid.Make().String()
	}
	if s.Token == "" {
		s.Token = ulid.Make().String()
	}
	if s.LastActivity.IsZero() {
		s.LastActivity = time.Now()
	}
	if s.Data == nil {
		s.Data = make(map[string]interface{})
	}
	return nil
}

// IsExpired checks if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsActive checks if the session is active
func (s *Session) IsActive() bool {
	return s.Status == SessionStatusActive && !s.IsExpired()
}

// IsRevoked checks if the session has been revoked
func (s *Session) IsRevoked() bool {
	return s.Status == SessionStatusRevoked
}

// UpdateLastActivity updates the last activity timestamp
func (s *Session) UpdateLastActivity() {
	s.LastActivity = time.Now()
}

// Revoke revokes the session
func (s *Session) Revoke(revokedBy *string) {
	now := time.Now()
	s.Status = SessionStatusRevoked
	s.RevokedAt = &now
	s.RevokedBy = revokedBy
}

// Extend extends the session expiration time
func (s *Session) Extend(duration time.Duration) {
	s.ExpiresAt = time.Now().Add(duration)
}

// GetData gets a value from session data
func (s *Session) GetData(key string) interface{} {
	if s.Data == nil {
		return nil
	}
	return s.Data[key]
}

// SetData sets a value in session data
func (s *Session) SetData(key string, value interface{}) {
	if s.Data == nil {
		s.Data = make(map[string]interface{})
	}
	s.Data[key] = value
}

// RemoveData removes a value from session data
func (s *Session) RemoveData(key string) {
	if s.Data != nil {
		delete(s.Data, key)
	}
}

// GetIPAddress returns the IP address as net.IP
func (s *Session) GetIPAddress() net.IP {
	return net.ParseIP(s.IPAddress)
}

// SetIPAddress sets the IP address from net.IP
func (s *Session) SetIPAddress(ip net.IP) {
	s.IPAddress = ip.String()
}

// IsMobile checks if the session is from a mobile device
func (s *Session) IsMobile() bool {
	deviceType := strings.ToLower(s.DeviceType)
	return deviceType == "mobile" || deviceType == "tablet"
}

// IsDesktop checks if the session is from a desktop device
func (s *Session) IsDesktop() bool {
	return strings.ToLower(s.DeviceType) == "desktop"
}

// GetDuration returns how long the session has been active
func (s *Session) GetDuration() time.Duration {
	return s.LastActivity.Sub(s.CreatedAt)
}

// GetIdleTime returns how long the session has been idle
func (s *Session) GetIdleTime() time.Duration {
	return time.Now().Sub(s.LastActivity)
}

// LoginHistory represents a user's login history
type LoginHistory struct {
	BaseModel

	// User information
	UserID string `json:"user_id" gorm:"type:char(26);not null;index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Login attempt information
	IPAddress     string     `json:"ip_address" gorm:"not null;index"`
	UserAgent     string     `json:"user_agent" gorm:"type:text"`
	LoginTime     time.Time  `json:"login_time" gorm:"not null;index"`
	LogoutTime    *time.Time `json:"logout_time,omitempty"`
	IsSuccessful  bool       `json:"is_successful" gorm:"not null;index"`
	FailureReason string     `json:"failure_reason"`

	// Device and location information
	DeviceType     string `json:"device_type"`
	DeviceName     string `json:"device_name"`
	Platform       string `json:"platform"`
	Browser        string `json:"browser"`
	BrowserVersion string `json:"browser_version"`
	Country        string `json:"country"`
	City           string `json:"city"`
	Region         string `json:"region"`

	// Session reference
	SessionID string   `json:"session_id" gorm:"type:char(26);index"`
	Session   *Session `json:"session,omitempty" gorm:"foreignKey:SessionID"`

	// Security flags
	IsSuspicious bool `json:"is_suspicious" gorm:"default:false;index"`
	IsBlocked    bool `json:"is_blocked" gorm:"default:false;index"`
}

// TableName returns the table name for the LoginHistory model
func (LoginHistory) TableName() string {
	return "login_history"
}

// BeforeCreate hook to generate ULID
func (lh *LoginHistory) BeforeCreate(tx *gorm.DB) error {
	if lh.ID == "" {
		lh.ID = ulid.Make().String()
	}
	if lh.LoginTime.IsZero() {
		lh.LoginTime = time.Now()
	}
	return nil
}

// GetDuration returns the session duration (if logged out)
func (lh *LoginHistory) GetDuration() *time.Duration {
	if lh.LogoutTime == nil {
		return nil
	}
	duration := lh.LogoutTime.Sub(lh.LoginTime)
	return &duration
}

// MarkLogout marks the login history entry as logged out
func (lh *LoginHistory) MarkLogout() {
	now := time.Now()
	lh.LogoutTime = &now
}

// GetIPAddress returns the IP address as net.IP
func (lh *LoginHistory) GetIPAddress() net.IP {
	return net.ParseIP(lh.IPAddress)
}

// IsMobile checks if the login was from a mobile device
func (lh *LoginHistory) IsMobile() bool {
	deviceType := strings.ToLower(lh.DeviceType)
	return deviceType == "mobile" || deviceType == "tablet"
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	BaseModel

	// Event identification
	Type        string `json:"type" gorm:"not null;index"`
	Description string `json:"description" gorm:"not null"`
	Severity    string `json:"severity" gorm:"not null;index"` // low, medium, high, critical

	// User and session information
	UserID    *string  `json:"user_id,omitempty" gorm:"type:char(26);index"`
	User      *User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	SessionID *string  `json:"session_id,omitempty" gorm:"type:char(26);index"`
	Session   *Session `json:"session,omitempty" gorm:"foreignKey:SessionID"`

	// Request information
	IPAddress     string `json:"ip_address" gorm:"not null;index"`
	UserAgent     string `json:"user_agent" gorm:"type:text"`
	RequestURL    string `json:"request_url"`
	RequestMethod string `json:"request_method"`

	// Event metadata
	Metadata map[string]interface{} `json:"metadata" gorm:"type:jsonb"`

	// Response and resolution
	IsResolved  bool       `json:"is_resolved" gorm:"default:false;index"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy  *string    `json:"resolved_by,omitempty" gorm:"type:char(26)"`
	Resolution  string     `json:"resolution"`
	ActionTaken string     `json:"action_taken"`
}

// TableName returns the table name for the SecurityEvent model
func (SecurityEvent) TableName() string {
	return "security_events"
}

// BeforeCreate hook to generate ULID
func (se *SecurityEvent) BeforeCreate(tx *gorm.DB) error {
	if se.ID == "" {
		se.ID = ulid.Make().String()
	}
	if se.Metadata == nil {
		se.Metadata = make(map[string]interface{})
	}
	return nil
}

// Resolve marks the security event as resolved
func (se *SecurityEvent) Resolve(resolvedBy string, resolution string, actionTaken string) {
	now := time.Now()
	se.IsResolved = true
	se.ResolvedAt = &now
	se.ResolvedBy = &resolvedBy
	se.Resolution = resolution
	se.ActionTaken = actionTaken
}

// IsCritical checks if the event is critical severity
func (se *SecurityEvent) IsCritical() bool {
	return strings.ToLower(se.Severity) == "critical"
}

// IsHigh checks if the event is high severity
func (se *SecurityEvent) IsHigh() bool {
	return strings.ToLower(se.Severity) == "high"
}

// GetMetadata gets a metadata value
func (se *SecurityEvent) GetMetadata(key string) interface{} {
	if se.Metadata == nil {
		return nil
	}
	return se.Metadata[key]
}

// SetMetadata sets a metadata value
func (se *SecurityEvent) SetMetadata(key string, value interface{}) {
	if se.Metadata == nil {
		se.Metadata = make(map[string]interface{})
	}
	se.Metadata[key] = value
}

// UserAgent represents a parsed user agent
type UserAgent struct {
	BaseModel

	// User agent string
	UserAgentString string `json:"user_agent_string" gorm:"unique;not null;index"`

	// Parsed information
	Browser         string `json:"browser"`
	BrowserVersion  string `json:"browser_version"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	DeviceType      string `json:"device_type"`
	DeviceName      string `json:"device_name"`
	DeviceVendor    string `json:"device_vendor"`

	// Flags
	IsMobile  bool `json:"is_mobile"`
	IsTablet  bool `json:"is_tablet"`
	IsDesktop bool `json:"is_desktop"`
	IsBot     bool `json:"is_bot"`

	// Usage statistics
	FirstSeen  time.Time `json:"first_seen" gorm:"not null"`
	LastSeen   time.Time `json:"last_seen" gorm:"not null"`
	UsageCount int64     `json:"usage_count" gorm:"default:0"`
}

// TableName returns the table name for the UserAgent model
func (UserAgent) TableName() string {
	return "user_agents"
}

// BeforeCreate hook to generate ULID and set defaults
func (ua *UserAgent) BeforeCreate(tx *gorm.DB) error {
	if ua.ID == "" {
		ua.ID = ulid.Make().String()
	}
	now := time.Now()
	if ua.FirstSeen.IsZero() {
		ua.FirstSeen = now
	}
	if ua.LastSeen.IsZero() {
		ua.LastSeen = now
	}
	return nil
}

// UpdateLastSeen updates the last seen timestamp and increments usage count
func (ua *UserAgent) UpdateLastSeen() {
	ua.LastSeen = time.Now()
	ua.UsageCount++
}

// GetDeviceCategory returns a simplified device category
func (ua *UserAgent) GetDeviceCategory() string {
	switch {
	case ua.IsMobile:
		return "mobile"
	case ua.IsTablet:
		return "tablet"
	case ua.IsDesktop:
		return "desktop"
	case ua.IsBot:
		return "bot"
	default:
		return "unknown"
	}
}

// Security event types
const (
	SecurityEventLoginFailure          = "login_failure"
	SecurityEventMultipleLoginFailures = "multiple_login_failures"
	SecurityEventSuspiciousLocation    = "suspicious_location"
	SecurityEventUnusualDevice         = "unusual_device"
	SecurityEventPasswordChange        = "password_change"
	SecurityEventEmailChange           = "email_change"
	SecurityEventPermissionEscalation  = "permission_escalation"
	SecurityEventDataExport            = "data_export"
	SecurityEventAPIAbuse              = "api_abuse"
	SecurityEventBruteForce            = "brute_force"
	SecurityEventAccountLockout        = "account_lockout"
	SecurityEventTokenTheft            = "token_theft"
	SecurityEventSessionHijacking      = "session_hijacking"
)

// Security event severities
const (
	SecuritySeverityLow      = "low"
	SecuritySeverityMedium   = "medium"
	SecuritySeverityHigh     = "high"
	SecuritySeverityCritical = "critical"
)
