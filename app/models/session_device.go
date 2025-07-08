package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// SessionDevice represents a device associated with a session
type SessionDevice struct {
	BaseModel

	// Session reference
	SessionID string   `json:"session_id" gorm:"type:char(26);not null;index"`
	Session   *Session `json:"session,omitempty" gorm:"foreignKey:SessionID"`

	// Device identification
	DeviceFingerprint string `json:"device_fingerprint" gorm:"unique;not null;index"`
	DeviceType        string `json:"device_type" gorm:"not null;index"`
	DeviceName        string `json:"device_name"`
	DeviceModel       string `json:"device_model"`
	DeviceVendor      string `json:"device_vendor"`

	// Operating system information
	DeviceOS        string `json:"device_os" gorm:"not null;index"`
	DeviceOSVersion string `json:"device_os_version"`

	// Browser information
	Browser        string `json:"browser"`
	BrowserVersion string `json:"browser_version"`
	BrowserEngine  string `json:"browser_engine"`

	// Hardware information
	ScreenResolution string   `json:"screen_resolution"`
	ColorDepth       *int     `json:"color_depth,omitempty"`
	PixelRatio       *float64 `json:"pixel_ratio,omitempty"`
	TouchSupport     bool     `json:"touch_support" gorm:"default:false"`

	// Network information
	IPAddress string `json:"ip_address" gorm:"not null;index"`
	UserAgent string `json:"user_agent" gorm:"type:text"`
	Language  string `json:"language"`
	Timezone  string `json:"timezone"`
	Country   string `json:"country"`
	City      string `json:"city"`
	ISP       string `json:"isp"`

	// Device status
	IsActive    bool       `json:"is_active" gorm:"default:true;index"`
	IsTrusted   bool       `json:"is_trusted" gorm:"default:false;index"`
	IsBlocked   bool       `json:"is_blocked" gorm:"default:false;index"`
	LastSeenAt  time.Time  `json:"last_seen_at" gorm:"not null"`
	BlockedAt   *time.Time `json:"blocked_at,omitempty"`
	BlockReason string     `json:"block_reason"`

	// Security information
	SecurityScore     float64                `json:"security_score" gorm:"default:50.0"` // 0-100 scale
	RiskFactors       []string               `json:"risk_factors" gorm:"type:jsonb"`
	TrustFactors      []string               `json:"trust_factors" gorm:"type:jsonb"`
	SecurityFlags     map[string]interface{} `json:"security_flags" gorm:"type:jsonb"`
	FirstSeenAt       time.Time              `json:"first_seen_at" gorm:"not null"`
	LoginCount        int64                  `json:"login_count" gorm:"default:0"`
	FailedLoginCount  int64                  `json:"failed_login_count" gorm:"default:0"`
	LastFailedLoginAt *time.Time             `json:"last_failed_login_at,omitempty"`

	// Capabilities and features
	Capabilities map[string]interface{} `json:"capabilities" gorm:"type:jsonb"`
	Features     []string               `json:"features" gorm:"type:jsonb"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
}

// TableName returns the table name for the SessionDevice model
func (SessionDevice) TableName() string {
	return "session_devices"
}

// BeforeCreate hook to generate ULID for new records
func (sd *SessionDevice) BeforeCreate(tx *gorm.DB) error {
	if sd.ID == "" {
		sd.ID = ulid.Make().String()
	}
	if sd.FirstSeenAt.IsZero() {
		sd.FirstSeenAt = time.Now()
	}
	if sd.LastSeenAt.IsZero() {
		sd.LastSeenAt = time.Now()
	}
	return nil
}

// UpdateLastSeen updates the last seen timestamp
func (sd *SessionDevice) UpdateLastSeen() {
	sd.LastSeenAt = time.Now()
}

// IncrementLoginCount increments the login count
func (sd *SessionDevice) IncrementLoginCount() {
	sd.LoginCount++
}

// IncrementFailedLoginCount increments the failed login count
func (sd *SessionDevice) IncrementFailedLoginCount() {
	sd.FailedLoginCount++
	now := time.Now()
	sd.LastFailedLoginAt = &now
}

// BlockDevice blocks the device with a reason
func (sd *SessionDevice) BlockDevice(reason string) {
	sd.IsBlocked = true
	sd.IsActive = false
	sd.BlockReason = reason
	now := time.Now()
	sd.BlockedAt = &now
}

// UnblockDevice unblocks the device
func (sd *SessionDevice) UnblockDevice() {
	sd.IsBlocked = false
	sd.IsActive = true
	sd.BlockReason = ""
	sd.BlockedAt = nil
}

// TrustDevice marks the device as trusted
func (sd *SessionDevice) TrustDevice() {
	sd.IsTrusted = true
	sd.SecurityScore = 90.0 // High trust score
}

// UntrustDevice marks the device as untrusted
func (sd *SessionDevice) UntrustDevice() {
	sd.IsTrusted = false
	sd.SecurityScore = 30.0 // Low trust score
}

// AddRiskFactor adds a risk factor to the device
func (sd *SessionDevice) AddRiskFactor(factor string) {
	if sd.RiskFactors == nil {
		sd.RiskFactors = make([]string, 0)
	}

	// Check if factor already exists
	for _, existing := range sd.RiskFactors {
		if existing == factor {
			return
		}
	}

	sd.RiskFactors = append(sd.RiskFactors, factor)
	sd.AdjustSecurityScore()
}

// RemoveRiskFactor removes a risk factor from the device
func (sd *SessionDevice) RemoveRiskFactor(factor string) {
	if sd.RiskFactors == nil {
		return
	}

	for i, existing := range sd.RiskFactors {
		if existing == factor {
			sd.RiskFactors = append(sd.RiskFactors[:i], sd.RiskFactors[i+1:]...)
			break
		}
	}

	sd.AdjustSecurityScore()
}

// AddTrustFactor adds a trust factor to the device
func (sd *SessionDevice) AddTrustFactor(factor string) {
	if sd.TrustFactors == nil {
		sd.TrustFactors = make([]string, 0)
	}

	// Check if factor already exists
	for _, existing := range sd.TrustFactors {
		if existing == factor {
			return
		}
	}

	sd.TrustFactors = append(sd.TrustFactors, factor)
	sd.AdjustSecurityScore()
}

// AdjustSecurityScore adjusts the security score based on risk and trust factors
func (sd *SessionDevice) AdjustSecurityScore() {
	baseScore := 50.0

	// Decrease score for risk factors
	riskPenalty := float64(len(sd.RiskFactors)) * 10.0

	// Increase score for trust factors
	trustBonus := float64(len(sd.TrustFactors)) * 15.0

	// Adjust based on login history
	if sd.LoginCount > 10 {
		trustBonus += 10.0
	}

	if sd.FailedLoginCount > 5 {
		riskPenalty += 20.0
	}

	// Calculate final score
	sd.SecurityScore = baseScore + trustBonus - riskPenalty

	// Ensure score is within bounds
	if sd.SecurityScore < 0 {
		sd.SecurityScore = 0
	} else if sd.SecurityScore > 100 {
		sd.SecurityScore = 100
	}
}

// IsHighRisk checks if the device is considered high risk
func (sd *SessionDevice) IsHighRisk() bool {
	return sd.SecurityScore < 30.0
}

// IsLowRisk checks if the device is considered low risk
func (sd *SessionDevice) IsLowRisk() bool {
	return sd.SecurityScore > 70.0
}

// HasRiskFactor checks if the device has a specific risk factor
func (sd *SessionDevice) HasRiskFactor(factor string) bool {
	for _, existing := range sd.RiskFactors {
		if existing == factor {
			return true
		}
	}
	return false
}

// HasTrustFactor checks if the device has a specific trust factor
func (sd *SessionDevice) HasTrustFactor(factor string) bool {
	for _, existing := range sd.TrustFactors {
		if existing == factor {
			return true
		}
	}
	return false
}

// GetSecurityFlag gets a security flag value
func (sd *SessionDevice) GetSecurityFlag(key string) interface{} {
	if sd.SecurityFlags == nil {
		return nil
	}
	return sd.SecurityFlags[key]
}

// SetSecurityFlag sets a security flag value
func (sd *SessionDevice) SetSecurityFlag(key string, value interface{}) {
	if sd.SecurityFlags == nil {
		sd.SecurityFlags = make(map[string]interface{})
	}
	sd.SecurityFlags[key] = value
}

// GetCapability gets a device capability
func (sd *SessionDevice) GetCapability(key string) interface{} {
	if sd.Capabilities == nil {
		return nil
	}
	return sd.Capabilities[key]
}

// SetCapability sets a device capability
func (sd *SessionDevice) SetCapability(key string, value interface{}) {
	if sd.Capabilities == nil {
		sd.Capabilities = make(map[string]interface{})
	}
	sd.Capabilities[key] = value
}

// HasFeature checks if the device has a specific feature
func (sd *SessionDevice) HasFeature(feature string) bool {
	for _, existing := range sd.Features {
		if existing == feature {
			return true
		}
	}
	return false
}

// AddFeature adds a feature to the device
func (sd *SessionDevice) AddFeature(feature string) {
	if !sd.HasFeature(feature) {
		sd.Features = append(sd.Features, feature)
	}
}

// GetMetadata gets a metadata value
func (sd *SessionDevice) GetMetadata(key string) interface{} {
	if sd.Metadata == nil {
		return nil
	}
	return sd.Metadata[key]
}

// SetMetadata sets a metadata value
func (sd *SessionDevice) SetMetadata(key string, value interface{}) {
	if sd.Metadata == nil {
		sd.Metadata = make(map[string]interface{})
	}
	sd.Metadata[key] = value
}

// GetDaysSinceFirstSeen returns the number of days since the device was first seen
func (sd *SessionDevice) GetDaysSinceFirstSeen() int {
	return int(time.Since(sd.FirstSeenAt).Hours() / 24)
}

// GetDaysSinceLastSeen returns the number of days since the device was last seen
func (sd *SessionDevice) GetDaysSinceLastSeen() int {
	return int(time.Since(sd.LastSeenAt).Hours() / 24)
}

// Common risk factors
const (
	RiskFactorUnknownLocation     = "unknown_location"
	RiskFactorNewDevice           = "new_device"
	RiskFactorHighFailedLogins    = "high_failed_logins"
	RiskFactorSuspiciousUserAgent = "suspicious_user_agent"
	RiskFactorVPN                 = "vpn_detected"
	RiskFactorTor                 = "tor_detected"
	RiskFactorProxy               = "proxy_detected"
	RiskFactorMalwareDetected     = "malware_detected"
	RiskFactorUnusualBehavior     = "unusual_behavior"
)

// Common trust factors
const (
	TrustFactorKnownDevice      = "known_device"
	TrustFactorKnownLocation    = "known_location"
	TrustFactorLongHistory      = "long_history"
	TrustFactorVerifiedDevice   = "verified_device"
	TrustFactorCorporateNetwork = "corporate_network"
	TrustFactorSecureConnection = "secure_connection"
	TrustFactorBiometricEnabled = "biometric_enabled"
	TrustFactorMFAEnabled       = "mfa_enabled"
	TrustFactorRegularUsage     = "regular_usage"
)
