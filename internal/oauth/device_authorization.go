package oauth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// DeviceAuthorizationService handles OAuth 2.0 Device Authorization Grant
type DeviceAuthorizationService struct {
	db              *database.Database
	oauthService    OAuthServiceInterface
	verificationURI string
}

// DeviceAuthorizationRequest represents a device authorization request
type DeviceAuthorizationRequest struct {
	ClientID string `json:"client_id" binding:"required"`
	Scope    string `json:"scope"`
	Audience string `json:"audience"`
	State    string `json:"state"`
}

// DeviceAuthorizationResponse represents a device authorization response
type DeviceAuthorizationResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete,omitempty"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// DeviceTokenRequest represents a device token request
type DeviceTokenRequest struct {
	GrantType  string `json:"grant_type" binding:"required"`
	DeviceCode string `json:"device_code" binding:"required"`
	ClientID   string `json:"client_id" binding:"required"`
}

// DeviceTokenResponse represents a device token response
type DeviceTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// DeviceCodeRecord represents a device code record in the database
type DeviceCodeRecord struct {
	ID           string     `json:"id" gorm:"primaryKey;type:char(26)"`
	DeviceCode   string     `json:"device_code" gorm:"unique;not null"`
	UserCode     string     `json:"user_code" gorm:"unique;not null"`
	ClientID     string     `json:"client_id" gorm:"type:char(26);not null"`
	UserID       *string    `json:"user_id" gorm:"type:char(26)"`
	Scope        string     `json:"scope"`
	Audience     string     `json:"audience"`
	State        string     `json:"state"`
	Status       string     `json:"status" gorm:"default:'pending'"` // pending, authorized, expired, denied
	ExpiresAt    time.Time  `json:"expires_at"`
	LastPolledAt *time.Time `json:"last_polled_at"`
	PollCount    int        `json:"poll_count" gorm:"default:0"`
	AuthorizedAt *time.Time `json:"authorized_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Relationships
	Client models.OAuthClient `json:"client" gorm:"foreignKey:ClientID"`
	User   *models.User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// DeviceCodeStatus represents the status of a device code
type DeviceCodeStatus string

const (
	DeviceCodeStatusPending    DeviceCodeStatus = "pending"
	DeviceCodeStatusAuthorized DeviceCodeStatus = "authorized"
	DeviceCodeStatusExpired    DeviceCodeStatus = "expired"
	DeviceCodeStatusDenied     DeviceCodeStatus = "denied"
)

// Constants for device authorization flow
const (
	DeviceCodeLength     = 32               // Length of device code in bytes
	UserCodeLength       = 8                // Length of user code
	DeviceCodeExpiration = 10 * time.Minute // Device code expiration time
	PollingInterval      = 5                // Polling interval in seconds
	SlowDownInterval     = 10               // Slow down interval in seconds
	MaxPollAttempts      = 120              // Maximum polling attempts
)

// NewDeviceAuthorizationService creates a new device authorization service
func NewDeviceAuthorizationService(db *database.Database, oauthService OAuthServiceInterface) *DeviceAuthorizationService {
	return &DeviceAuthorizationService{
		db:              db,
		oauthService:    oauthService,
		verificationURI: "https://localhost:8080/device", // Default value
	}
}

// SetVerificationURI sets the verification URI for device authorization
func (s *DeviceAuthorizationService) SetVerificationURI(uri string) {
	if uri != "" {
		s.verificationURI = uri
	}
	// If URI is empty, keep the default value set in the constructor
}

// InitiateDeviceAuthorization initiates the device authorization flow
func (s *DeviceAuthorizationService) InitiateDeviceAuthorization(req *DeviceAuthorizationRequest) (*DeviceAuthorizationResponse, error) {
	// Validate client
	client, err := s.oauthService.GetClient(req.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client: %w", err)
	}

	if client.Revoked {
		return nil, fmt.Errorf("client is revoked")
	}

	// Validate scopes
	if req.Scope != "" {
		if err := s.validateScopes(req.Scope, req.ClientID); err != nil {
			return nil, fmt.Errorf("invalid scope: %w", err)
		}
	}

	// Generate device code and user code
	deviceCode, err := s.generateDeviceCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate device code: %w", err)
	}

	userCode, err := s.generateUserCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate user code: %w", err)
	}

	// Store device code record
	record := &DeviceCodeRecord{
		DeviceCode: deviceCode,
		UserCode:   userCode,
		ClientID:   req.ClientID,
		Scope:      req.Scope,
		Audience:   req.Audience,
		State:      req.State,
		Status:     string(DeviceCodeStatusPending),
		ExpiresAt:  time.Now().Add(DeviceCodeExpiration),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.db.Default().Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to store device code: %w", err)
	}

	// Build verification URI
	verificationURI := s.buildVerificationURI()
	verificationURIComplete := s.buildVerificationURIComplete(userCode)

	return &DeviceAuthorizationResponse{
		DeviceCode:              deviceCode,
		UserCode:                userCode,
		VerificationURI:         verificationURI,
		VerificationURIComplete: verificationURIComplete,
		ExpiresIn:               int(DeviceCodeExpiration.Seconds()),
		Interval:                PollingInterval,
	}, nil
}

// PollDeviceToken polls for device authorization completion
func (s *DeviceAuthorizationService) PollDeviceToken(req *DeviceTokenRequest) (*DeviceTokenResponse, error) {
	if req.GrantType != "urn:ietf:params:oauth:grant-type:device_code" {
		return nil, fmt.Errorf("invalid grant type")
	}

	// Get device code record
	var record DeviceCodeRecord
	err := s.db.Default().Where("device_code = ? AND client_id = ?", req.DeviceCode, req.ClientID).
		First(&record).Error
	if err != nil {
		return nil, fmt.Errorf("invalid device code")
	}

	// Check if expired
	if time.Now().After(record.ExpiresAt) {
		record.Status = string(DeviceCodeStatusExpired)
		s.db.Default().Save(&record)
		return nil, fmt.Errorf("device code expired")
	}

	// Update polling information
	now := time.Now()
	record.LastPolledAt = &now
	record.PollCount++

	// Check for rate limiting
	if record.LastPolledAt != nil {
		timeSinceLastPoll := now.Sub(*record.LastPolledAt)
		if timeSinceLastPoll < time.Duration(PollingInterval)*time.Second {
			s.db.Default().Save(&record)
			return nil, &DeviceAuthorizationError{
				ErrorCode:        "slow_down",
				ErrorDescription: "The authorization request is still pending and polling should continue at a reduced frequency",
				Interval:         SlowDownInterval,
			}
		}
	}

	// Check max poll attempts
	if record.PollCount > MaxPollAttempts {
		record.Status = string(DeviceCodeStatusExpired)
		s.db.Default().Save(&record)
		return nil, fmt.Errorf("maximum polling attempts exceeded")
	}

	s.db.Default().Save(&record)

	// Check authorization status
	switch DeviceCodeStatus(record.Status) {
	case DeviceCodeStatusPending:
		return nil, &DeviceAuthorizationError{
			ErrorCode:        "authorization_pending",
			ErrorDescription: "The authorization request is still pending as the end user hasn't yet completed the user interaction steps",
			Interval:         PollingInterval,
		}
	case DeviceCodeStatusDenied:
		return nil, fmt.Errorf("access denied by user")
	case DeviceCodeStatusExpired:
		return nil, fmt.Errorf("device code expired")
	case DeviceCodeStatusAuthorized:
		// Generate tokens
		return s.generateTokensForDevice(&record)
	default:
		return nil, fmt.Errorf("invalid device code status")
	}
}

// AuthorizeDevice authorizes a device using the user code
func (s *DeviceAuthorizationService) AuthorizeDevice(userCode, userID string, approved bool) error {
	// Get device code record by user code
	var record DeviceCodeRecord
	err := s.db.Default().Where("user_code = ?", userCode).First(&record).Error
	if err != nil {
		return fmt.Errorf("invalid user code")
	}

	// Check if expired
	if time.Now().After(record.ExpiresAt) {
		record.Status = string(DeviceCodeStatusExpired)
		s.db.Default().Save(&record)
		return fmt.Errorf("user code expired")
	}

	// Check if already processed
	if record.Status != string(DeviceCodeStatusPending) {
		return fmt.Errorf("user code already processed")
	}

	// Update record based on user decision
	now := time.Now()
	record.UserID = &userID
	record.AuthorizedAt = &now
	record.UpdatedAt = now

	if approved {
		record.Status = string(DeviceCodeStatusAuthorized)
	} else {
		record.Status = string(DeviceCodeStatusDenied)
	}

	if err := s.db.Default().Save(&record).Error; err != nil {
		return fmt.Errorf("failed to update device authorization: %w", err)
	}

	return nil
}

// GetDeviceAuthorizationInfo gets device authorization info by user code
func (s *DeviceAuthorizationService) GetDeviceAuthorizationInfo(userCode string) (*DeviceCodeRecord, error) {
	var record DeviceCodeRecord
	err := s.db.Default().Preload("Client").Where("user_code = ?", userCode).First(&record).Error
	if err != nil {
		return nil, fmt.Errorf("invalid user code")
	}

	// Check if expired
	if time.Now().After(record.ExpiresAt) {
		return nil, fmt.Errorf("user code expired")
	}

	// Check if already processed
	if record.Status != string(DeviceCodeStatusPending) {
		return nil, fmt.Errorf("user code already processed")
	}

	return &record, nil
}

// generateDeviceCode generates a random device code
func (s *DeviceAuthorizationService) generateDeviceCode() (string, error) {
	bytes := make([]byte, DeviceCodeLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateUserCode generates a human-readable user code
func (s *DeviceAuthorizationService) generateUserCode() (string, error) {
	// Use a character set that's easy to read and type
	charset := "BCDFGHJKLMNPQRSTVWXZ" // Exclude vowels and ambiguous characters
	code := make([]byte, UserCodeLength)

	for i := range code {
		randomIndex := make([]byte, 1)
		if _, err := rand.Read(randomIndex); err != nil {
			return "", err
		}
		code[i] = charset[int(randomIndex[0])%len(charset)]
	}

	// Format as XXXX-XXXX for better readability
	result := string(code[:4]) + "-" + string(code[4:])
	return result, nil
}

// validateScopes validates the requested scopes
func (s *DeviceAuthorizationService) validateScopes(scope, clientID string) error {
	if scope == "" {
		return nil
	}

	scopes := strings.Fields(scope)
	return s.oauthService.ValidateScopes(scopes)
}

// buildVerificationURI builds the verification URI
func (s *DeviceAuthorizationService) buildVerificationURI() string {
	return s.verificationURI
}

// buildVerificationURIComplete builds the complete verification URI with user code
func (s *DeviceAuthorizationService) buildVerificationURIComplete(userCode string) string {
	return s.buildVerificationURI() + "?user_code=" + userCode
}

// generateTokensForDevice generates tokens for an authorized device
func (s *DeviceAuthorizationService) generateTokensForDevice(record *DeviceCodeRecord) (*DeviceTokenResponse, error) {
	if record.UserID == nil {
		return nil, fmt.Errorf("device not authorized by user")
	}

	// Parse scopes
	var scopes []string
	if record.Scope != "" {
		scopes = strings.Fields(record.Scope)
	}

	// Create access token
	expiresAt := time.Now().Add(time.Hour) // 1 hour expiration
	accessToken, err := s.oauthService.CreateAccessToken(record.UserID, record.ClientID, "Device Token", scopes, &expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	// Create refresh token
	refreshExpiresAt := time.Now().Add(24 * time.Hour) // 24 hours expiration
	refreshToken, err := s.oauthService.CreateRefreshToken(accessToken.ID, &refreshExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	// Build token response
	scopeString := ""
	if len(scopes) > 0 {
		scopeString = strings.Join(scopes, " ")
	}

	return &DeviceTokenResponse{
		AccessToken:  accessToken.ID,
		TokenType:    "Bearer",
		ExpiresIn:    int(time.Until(*accessToken.ExpiresAt).Seconds()),
		RefreshToken: refreshToken.ID,
		Scope:        scopeString,
	}, nil
}

// CleanupExpiredDeviceCodes removes expired device codes
func (s *DeviceAuthorizationService) CleanupExpiredDeviceCodes() error {
	result := s.db.Default().Where("expires_at < ? OR status IN (?)", time.Now(), []string{"authorized", "denied", "expired"}).
		Delete(&DeviceCodeRecord{})
	return result.Error
}

// GetDeviceCodeStats returns statistics about device codes
func (s *DeviceAuthorizationService) GetDeviceCodeStats() (map[string]interface{}, error) {
	var stats struct {
		Total      int64 `json:"total"`
		Pending    int64 `json:"pending"`
		Authorized int64 `json:"authorized"`
		Expired    int64 `json:"expired"`
		Denied     int64 `json:"denied"`
	}

	// Total count
	s.db.Default().Model(&DeviceCodeRecord{}).Count(&stats.Total)

	// Count by status
	s.db.Default().Model(&DeviceCodeRecord{}).Where("status = ?", "pending").Count(&stats.Pending)
	s.db.Default().Model(&DeviceCodeRecord{}).Where("status = ?", "authorized").Count(&stats.Authorized)
	s.db.Default().Model(&DeviceCodeRecord{}).Where("status = ?", "expired").Count(&stats.Expired)
	s.db.Default().Model(&DeviceCodeRecord{}).Where("status = ?", "denied").Count(&stats.Denied)

	return map[string]interface{}{
		"total":      stats.Total,
		"pending":    stats.Pending,
		"authorized": stats.Authorized,
		"expired":    stats.Expired,
		"denied":     stats.Denied,
	}, nil
}

// DeviceAuthorizationError represents a device authorization error
type DeviceAuthorizationError struct {
	ErrorCode        string `json:"error"`
	ErrorDescription string `json:"error_description"`
	Interval         int    `json:"interval,omitempty"`
}

// Error implements the error interface
func (e *DeviceAuthorizationError) Error() string {
	return fmt.Sprintf("%s: %s", e.ErrorCode, e.ErrorDescription)
}

// IsSlowDown checks if this is a slow_down error
func (e *DeviceAuthorizationError) IsSlowDown() bool {
	return e.ErrorCode == "slow_down"
}

// IsAuthorizationPending checks if this is an authorization_pending error
func (e *DeviceAuthorizationError) IsAuthorizationPending() bool {
	return e.ErrorCode == "authorization_pending"
}
