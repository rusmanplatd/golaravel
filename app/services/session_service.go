package services

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// SessionServiceInterface defines the contract for session management
type SessionServiceInterface interface {
	BaseServiceInterface

	// Session lifecycle
	CreateSession(ctx context.Context, userID string, options *SessionOptions) (*models.Session, error)
	GetSession(ctx context.Context, sessionID string) (*models.Session, error)
	GetSessionByToken(ctx context.Context, token string) (*models.Session, error)
	UpdateSession(ctx context.Context, sessionID string, updates map[string]interface{}) error
	RefreshSession(ctx context.Context, sessionID string) error
	DestroySession(ctx context.Context, sessionID string) error

	// Session validation
	ValidateSession(ctx context.Context, sessionID string) (*models.Session, error)
	IsSessionValid(ctx context.Context, sessionID string) (bool, error)
	IsSessionExpired(ctx context.Context, sessionID string) (bool, error)

	// User session management
	GetUserSessions(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error)
	GetActiveSessions(ctx context.Context, userID string) ([]*models.Session, error)
	DestroyUserSessions(ctx context.Context, userID string, exceptSessionID ...string) error
	DestroyAllUserSessions(ctx context.Context, userID string) error

	// Session status management
	ActivateSession(ctx context.Context, sessionID string) error
	SuspendSession(ctx context.Context, sessionID string, reason string) error
	RevokeSession(ctx context.Context, sessionID string, reason string) error

	// Session data management
	GetSessionData(ctx context.Context, sessionID, key string) (interface{}, error)
	SetSessionData(ctx context.Context, sessionID, key string, value interface{}) error
	RemoveSessionData(ctx context.Context, sessionID, key string) error
	ClearSessionData(ctx context.Context, sessionID string) error
	GetAllSessionData(ctx context.Context, sessionID string) (map[string]interface{}, error)

	// Device and location tracking
	TrackDevice(ctx context.Context, sessionID string, deviceInfo *DeviceInfo) error
	GetSessionDevices(ctx context.Context, userID string) ([]*models.SessionDevice, error)
	RemoveDevice(ctx context.Context, deviceID string) error

	// Security features
	CheckConcurrentSessions(ctx context.Context, userID string) error
	DetectSuspiciousActivity(ctx context.Context, sessionID string) (bool, error)
	LogSecurityEvent(ctx context.Context, sessionID string, event *SecurityEvent) error
	GetSecurityEvents(ctx context.Context, sessionID string, page, limit int) (*repositories.PaginationResult, error)

	// Session search and filtering
	SearchSessions(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error)
	FilterSessions(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error)
	GetSessionsByStatus(ctx context.Context, status models.SessionStatus, page, limit int) (*repositories.PaginationResult, error)
	GetSessionsByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error)
	GetSessionsByIPAddress(ctx context.Context, ipAddress string, page, limit int) (*repositories.PaginationResult, error)
	GetSessionsByUserAgent(ctx context.Context, userAgent string, page, limit int) (*repositories.PaginationResult, error)

	// Session analytics
	GetSessionStats(ctx context.Context) (map[string]interface{}, error)
	GetUserSessionStats(ctx context.Context, userID string) (map[string]interface{}, error)
	GetSessionDuration(ctx context.Context, sessionID string) (time.Duration, error)
	GetAverageSessionDuration(ctx context.Context, userID string) (time.Duration, error)
	GetSessionsByDevice(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetSessionsByLocation(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)

	// Cleanup and maintenance
	CleanupExpiredSessions(ctx context.Context) (int64, error)
	CleanupOldSessions(ctx context.Context, olderThan time.Duration) (int64, error)
	CleanupInactiveSessions(ctx context.Context, inactiveFor time.Duration) (int64, error)
	PurgeRevokedSessions(ctx context.Context) (int64, error)

	// Bulk operations
	BulkUpdateSessions(ctx context.Context, sessionIDs []string, updates map[string]interface{}) error
	BulkDestroySessions(ctx context.Context, sessionIDs []string) error
	BulkSuspendSessions(ctx context.Context, sessionIDs []string, reason string) error

	// Export and reporting
	ExportSessions(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error)
	ExportUserSessions(ctx context.Context, userID string, format string) (interface{}, error)
	GenerateSessionReport(ctx context.Context, reportType string, params map[string]interface{}) (interface{}, error)
}

// SessionOptions defines options for session creation
type SessionOptions struct {
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	DeviceInfo  *DeviceInfo            `json:"device_info,omitempty"`
	Location    *LocationInfo          `json:"location,omitempty"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	RememberMe  bool                   `json:"remember_me,omitempty"`
	TwoFactorID string                 `json:"two_factor_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// DeviceInfo contains device information
type DeviceInfo struct {
	Type           string `json:"type"` // mobile, desktop, tablet
	OS             string `json:"os"`   // iOS, Android, Windows, macOS, Linux
	OSVersion      string `json:"os_version"`
	Browser        string `json:"browser"` // Chrome, Firefox, Safari, Edge
	BrowserVersion string `json:"browser_version"`
	DeviceName     string `json:"device_name"`
	Fingerprint    string `json:"fingerprint"`
}

// LocationInfo contains location information
type LocationInfo struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	ISP       string  `json:"isp"`
}

// SecurityEvent represents a security event
type SecurityEvent struct {
	Type        string                 `json:"type"` // login_attempt, suspicious_activity, etc.
	Description string                 `json:"description"`
	Severity    string                 `json:"severity"` // low, medium, high, critical
	IPAddress   string                 `json:"ip_address"`
	UserAgent   string                 `json:"user_agent"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp"`
}

// SessionService implements session management
type SessionService struct {
	*BaseService
	sessionRepo repositories.SessionRepositoryInterface
	validator   *validator.Validate
}

// NewSessionService creates a new session service
func NewSessionService(
	db *database.Database,
	logger logger.Logger,
	sessionRepo repositories.SessionRepositoryInterface,
) SessionServiceInterface {
	return &SessionService{
		BaseService: NewBaseService(db, logger),
		sessionRepo: sessionRepo,
		validator:   validator.New(),
	}
}

// Session lifecycle
func (s *SessionService) CreateSession(ctx context.Context, userID string, options *SessionOptions) (*models.Session, error) {
	session := &models.Session{
		UserID:    userID,
		Status:    models.SessionStatusActive,
		ExpiresAt: s.calculateExpiration(options),
	}

	// Set additional session data if provided
	if options != nil {
		if options.UserAgent != "" {
			session.UserAgent = options.UserAgent
		}
		if options.IPAddress != "" {
			session.IPAddress = options.IPAddress
		}
		if options.DeviceInfo != nil {
			session.DeviceType = options.DeviceInfo.Type
			session.DeviceName = options.DeviceInfo.DeviceName
			session.Platform = options.DeviceInfo.OS
			session.Browser = options.DeviceInfo.Browser
			session.BrowserVersion = options.DeviceInfo.BrowserVersion
			session.SetData("device_info", options.DeviceInfo)
		}
		if options.Location != nil {
			session.Country = options.Location.Country
			session.City = options.Location.City
			session.Region = options.Location.Region
			session.SetData("location", options.Location)
		}
		if options.Metadata != nil {
			for key, value := range options.Metadata {
				session.SetData(key, value)
			}
		}
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, s.HandleError(err, "failed to create session")
	}

	s.LogInfo("Session created", logger.String("session_id", session.ID), logger.String("user_id", userID))
	return session, nil
}

func (s *SessionService) GetSession(ctx context.Context, sessionID string) (*models.Session, error) {
	return s.sessionRepo.GetByID(sessionID)
}

func (s *SessionService) GetSessionByToken(ctx context.Context, token string) (*models.Session, error) {
	return s.sessionRepo.GetByToken(token)
}

func (s *SessionService) UpdateSession(ctx context.Context, sessionID string, updates map[string]interface{}) error {
	updates["last_activity"] = time.Now()

	if err := s.sessionRepo.UpdateByID(sessionID, updates); err != nil {
		return s.HandleError(err, "failed to update session")
	}

	s.LogInfo("Session updated", logger.String("session_id", sessionID))
	return nil
}

func (s *SessionService) RefreshSession(ctx context.Context, sessionID string) error {
	updates := map[string]interface{}{
		"last_activity": time.Now(),
		"expires_at":    time.Now().Add(24 * time.Hour), // Extend by 24 hours
	}

	return s.UpdateSession(ctx, sessionID, updates)
}

func (s *SessionService) DestroySession(ctx context.Context, sessionID string) error {
	if err := s.sessionRepo.Delete(sessionID); err != nil {
		return s.HandleError(err, "failed to destroy session")
	}

	s.LogInfo("Session destroyed", logger.String("session_id", sessionID))
	return nil
}

// Session validation
func (s *SessionService) ValidateSession(ctx context.Context, sessionID string) (*models.Session, error) {
	session, err := s.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Check if session is expired
	if session.ExpiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("session expired")
	}

	// Check if session is active
	if session.Status != models.SessionStatusActive {
		return nil, fmt.Errorf("session is not active")
	}

	// Update last activity
	s.UpdateSession(ctx, sessionID, map[string]interface{}{
		"last_activity": time.Now(),
	})

	return session, nil
}

func (s *SessionService) IsSessionValid(ctx context.Context, sessionID string) (bool, error) {
	_, err := s.ValidateSession(ctx, sessionID)
	return err == nil, nil
}

func (s *SessionService) IsSessionExpired(ctx context.Context, sessionID string) (bool, error) {
	session, err := s.GetSession(ctx, sessionID)
	if err != nil {
		return true, err
	}

	return session.ExpiresAt.Before(time.Now()), nil
}

// User session management
func (s *SessionService) GetUserSessions(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByUserID(userID, page, limit)
}

func (s *SessionService) GetActiveSessions(ctx context.Context, userID string) ([]*models.Session, error) {
	return s.sessionRepo.GetActiveSessions(userID)
}

func (s *SessionService) DestroyUserSessions(ctx context.Context, userID string, exceptSessionID ...string) error {
	if err := s.sessionRepo.DestroyUserSessions(userID, exceptSessionID...); err != nil {
		return s.HandleError(err, "failed to destroy user sessions")
	}

	s.LogInfo("User sessions destroyed", logger.String("user_id", userID))
	return nil
}

func (s *SessionService) DestroyAllUserSessions(ctx context.Context, userID string) error {
	return s.DestroyUserSessions(ctx, userID)
}

// Session status management
func (s *SessionService) ActivateSession(ctx context.Context, sessionID string) error {
	return s.UpdateSession(ctx, sessionID, map[string]interface{}{
		"status": models.SessionStatusActive,
	})
}

func (s *SessionService) SuspendSession(ctx context.Context, sessionID string, reason string) error {
	updates := map[string]interface{}{
		"status": models.SessionStatusSuspended,
	}

	if reason != "" {
		updates["suspension_reason"] = reason
	}

	return s.UpdateSession(ctx, sessionID, updates)
}

func (s *SessionService) RevokeSession(ctx context.Context, sessionID string, reason string) error {
	updates := map[string]interface{}{
		"status": models.SessionStatusRevoked,
	}

	if reason != "" {
		updates["revocation_reason"] = reason
	}

	return s.UpdateSession(ctx, sessionID, updates)
}

// Session data management
func (s *SessionService) GetSessionData(ctx context.Context, sessionID, key string) (interface{}, error) {
	return s.sessionRepo.GetSessionData(sessionID, key)
}

func (s *SessionService) SetSessionData(ctx context.Context, sessionID, key string, value interface{}) error {
	return s.sessionRepo.SetSessionData(sessionID, key, value)
}

func (s *SessionService) RemoveSessionData(ctx context.Context, sessionID, key string) error {
	return s.sessionRepo.RemoveSessionData(sessionID, key)
}

func (s *SessionService) ClearSessionData(ctx context.Context, sessionID string) error {
	return s.sessionRepo.ClearSessionData(sessionID)
}

func (s *SessionService) GetAllSessionData(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	return s.sessionRepo.GetAllSessionData(sessionID)
}

// Device and location tracking
func (s *SessionService) TrackDevice(ctx context.Context, sessionID string, deviceInfo *DeviceInfo) error {
	// Store device info in session data
	return s.SetSessionData(ctx, sessionID, "device_info", deviceInfo)
}

func (s *SessionService) GetSessionDevices(ctx context.Context, userID string) ([]*models.SessionDevice, error) {
	// This would need to be implemented - return empty for now
	return []*models.SessionDevice{}, nil
}

func (s *SessionService) RemoveDevice(ctx context.Context, deviceID string) error {
	// This would need to be implemented
	return fmt.Errorf("remove device not implemented")
}

// Security features
func (s *SessionService) CheckConcurrentSessions(ctx context.Context, userID string) error {
	activeSessions, err := s.GetActiveSessions(ctx, userID)
	if err != nil {
		return err
	}

	maxSessions := 5 // Configurable limit
	if len(activeSessions) > maxSessions {
		return fmt.Errorf("too many concurrent sessions")
	}

	return nil
}

func (s *SessionService) DetectSuspiciousActivity(ctx context.Context, sessionID string) (bool, error) {
	session, err := s.GetSession(ctx, sessionID)
	if err != nil {
		return false, err
	}

	// Get user's recent sessions for comparison
	userSessions, err := s.sessionRepo.GetActiveSessions(session.UserID)
	if err != nil {
		return false, err
	}

	// Basic suspicious activity detection
	// Check for multiple sessions from different locations
	if len(userSessions) > 1 {
		currentCountry := session.Country
		for _, userSession := range userSessions {
			if userSession.ID != sessionID && userSession.Country != currentCountry && userSession.Country != "" {
				s.LogInfo("Suspicious activity detected: multiple locations",
					logger.String("session_id", sessionID),
					logger.String("user_id", session.UserID),
					logger.String("current_country", currentCountry),
					logger.String("other_country", userSession.Country))
				return true, nil
			}
		}
	}

	return false, nil
}

func (s *SessionService) LogSecurityEvent(ctx context.Context, sessionID string, event *SecurityEvent) error {
	// Store security event in session data
	return s.SetSessionData(ctx, sessionID, "security_event", event)
}

func (s *SessionService) GetSecurityEvents(ctx context.Context, sessionID string, page, limit int) (*repositories.PaginationResult, error) {
	// This would need to be implemented with proper security event storage
	return &repositories.PaginationResult{
		Data:        []interface{}{},
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        0,
		To:          0,
	}, nil
}

// Search and filtering
func (s *SessionService) SearchSessions(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.Search(query, page, limit)
}

func (s *SessionService) FilterSessions(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.Filter(filters, page, limit)
}

func (s *SessionService) GetSessionsByStatus(ctx context.Context, status models.SessionStatus, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByStatus(status, page, limit)
}

func (s *SessionService) GetSessionsByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByDateRange(startDate, endDate, page, limit)
}

func (s *SessionService) GetSessionsByIPAddress(ctx context.Context, ipAddress string, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByIPAddress(ipAddress, page, limit)
}

func (s *SessionService) GetSessionsByUserAgent(ctx context.Context, userAgent string, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByUserAgent(userAgent, page, limit)
}

// Session analytics
func (s *SessionService) GetSessionStats(ctx context.Context) (map[string]interface{}, error) {
	return s.sessionRepo.GetStats()
}

func (s *SessionService) GetUserSessionStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	return s.sessionRepo.GetUserStats(userID)
}

func (s *SessionService) GetSessionDuration(ctx context.Context, sessionID string) (time.Duration, error) {
	return s.sessionRepo.GetSessionDuration(sessionID)
}

func (s *SessionService) GetAverageSessionDuration(ctx context.Context, userID string) (time.Duration, error) {
	return s.sessionRepo.GetAverageSessionDuration(userID)
}

func (s *SessionService) GetSessionsByDevice(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByDevice("", "", page, limit)
}

func (s *SessionService) GetSessionsByLocation(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	return s.sessionRepo.GetByLocation("", "", page, limit)
}

// Cleanup and maintenance
func (s *SessionService) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	count, err := s.sessionRepo.CleanupExpiredSessions()
	if err != nil {
		return 0, s.HandleError(err, "failed to cleanup expired sessions")
	}

	s.LogInfo("Expired sessions cleaned up", logger.Int64("count", count))
	return count, nil
}

func (s *SessionService) CleanupOldSessions(ctx context.Context, olderThan time.Duration) (int64, error) {
	count, err := s.sessionRepo.CleanupOldSessions(olderThan)
	if err != nil {
		return 0, s.HandleError(err, "failed to cleanup old sessions")
	}

	s.LogInfo("Old sessions cleaned up", logger.Int64("count", count))
	return count, nil
}

func (s *SessionService) CleanupInactiveSessions(ctx context.Context, inactiveFor time.Duration) (int64, error) {
	count, err := s.sessionRepo.CleanupInactiveSessions(inactiveFor)
	if err != nil {
		return 0, s.HandleError(err, "failed to cleanup inactive sessions")
	}

	s.LogInfo("Inactive sessions cleaned up", logger.Int64("count", count))
	return count, nil
}

func (s *SessionService) PurgeRevokedSessions(ctx context.Context) (int64, error) {
	count, err := s.sessionRepo.PurgeRevokedSessions()
	if err != nil {
		return 0, s.HandleError(err, "failed to purge revoked sessions")
	}

	s.LogInfo("Revoked sessions purged", logger.Int64("count", count))
	return count, nil
}

// Bulk operations
func (s *SessionService) BulkUpdateSessions(ctx context.Context, sessionIDs []string, updates map[string]interface{}) error {
	return s.sessionRepo.BulkUpdateSessions(sessionIDs, updates)
}

func (s *SessionService) BulkDestroySessions(ctx context.Context, sessionIDs []string) error {
	return s.sessionRepo.BulkDestroySessions(sessionIDs)
}

func (s *SessionService) BulkSuspendSessions(ctx context.Context, sessionIDs []string, reason string) error {
	updates := map[string]interface{}{
		"status": models.SessionStatusSuspended,
	}

	if reason != "" {
		updates["suspension_reason"] = reason
	}

	return s.BulkUpdateSessions(ctx, sessionIDs, updates)
}

// Export and reporting
func (s *SessionService) ExportSessions(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error) {
	return s.sessionRepo.ExportSessions(format, filters)
}

func (s *SessionService) ExportUserSessions(ctx context.Context, userID string, format string) (interface{}, error) {
	return s.sessionRepo.ExportUserSessions(userID, format)
}

func (s *SessionService) GenerateSessionReport(ctx context.Context, reportType string, params map[string]interface{}) (interface{}, error) {
	// Generate report based on type
	switch reportType {
	case "sessions_summary":
		return s.sessionRepo.GetSessionStats()
	case "user_sessions":
		if userID, ok := params["user_id"].(string); ok {
			return s.sessionRepo.GetUserSessionStats(userID)
		}
		return nil, fmt.Errorf("user_id parameter required for user_sessions report")
	default:
		return nil, fmt.Errorf("unsupported report type: %s", reportType)
	}
}

// Helper methods
func (s *SessionService) calculateExpiration(options *SessionOptions) time.Time {
	if options != nil && options.ExpiresAt != nil {
		return *options.ExpiresAt
	}

	// Default expiration
	duration := 24 * time.Hour

	if options != nil && options.RememberMe {
		duration = 30 * 24 * time.Hour // 30 days for "remember me"
	}

	return time.Now().Add(duration)
}
