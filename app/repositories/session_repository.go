package repositories

import (
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// SessionRepositoryInterface defines the contract for session repository
type SessionRepositoryInterface interface {
	BaseRepositoryInterface

	// Session retrieval
	GetByID(id string) (*models.Session, error)
	GetByToken(token string) (*models.Session, error)
	GetByUserID(userID string, page, limit int) (*PaginationResult, error)
	GetActiveSessions(userID string) ([]*models.Session, error)
	GetExpiredSessions() ([]*models.Session, error)

	// Session filtering
	GetByStatus(status models.SessionStatus, page, limit int) (*PaginationResult, error)
	GetByDateRange(startDate, endDate time.Time, page, limit int) (*PaginationResult, error)
	GetByIPAddress(ipAddress string, page, limit int) (*PaginationResult, error)
	GetByUserAgent(userAgent string, page, limit int) (*PaginationResult, error)
	GetByDevice(deviceType, deviceOS string, page, limit int) (*PaginationResult, error)
	GetByLocation(country, city string, page, limit int) (*PaginationResult, error)

	// Session management
	UpdateByID(sessionID string, updates map[string]interface{}) error
	UpdateStatus(sessionID string, status models.SessionStatus) error
	UpdateLastActivity(sessionID string) error
	DestroyUserSessions(userID string, exceptSessionIDs ...string) error
	DestroyAllUserSessions(userID string) error

	// Session data management
	GetSessionData(sessionID, key string) (interface{}, error)
	SetSessionData(sessionID, key string, value interface{}) error
	RemoveSessionData(sessionID, key string) error
	ClearSessionData(sessionID string) error
	GetAllSessionData(sessionID string) (map[string]interface{}, error)

	// Security and analytics
	GetStats() (map[string]interface{}, error)
	GetUserStats(userID string) (map[string]interface{}, error)
	GetSessionStats() (map[string]interface{}, error)
	GetUserSessionStats(userID string) (map[string]interface{}, error)
	GetSessionDuration(sessionID string) (time.Duration, error)
	GetAverageSessionDuration(userID string) (time.Duration, error)

	// Cleanup operations
	CleanupExpiredSessions() (int64, error)
	CleanupOldSessions(olderThan time.Duration) (int64, error)
	CleanupInactiveSessions(inactiveFor time.Duration) (int64, error)
	PurgeRevokedSessions() (int64, error)

	// Bulk operations
	BulkUpdateSessions(sessionIDs []string, updates map[string]interface{}) error
	BulkDestroySessions(sessionIDs []string) error
	BulkSuspendSessions(sessionIDs []string, reason string) error

	// Search and filtering
	Search(query string, page, limit int) (*PaginationResult, error)
	Filter(filters map[string]interface{}, page, limit int) (*PaginationResult, error)
	SearchSessions(query string, page, limit int) (*PaginationResult, error)
	FilterSessions(filters map[string]interface{}, page, limit int) (*PaginationResult, error)

	// Export operations
	ExportSessions(format string, filters map[string]interface{}) (interface{}, error)
	ExportUserSessions(userID string, format string) (interface{}, error)
}

// SessionRepository implements session repository
type SessionRepository struct {
	*BaseRepository
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db *database.Database) SessionRepositoryInterface {
	return &SessionRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// Session retrieval
func (r *SessionRepository) GetByID(id string) (*models.Session, error) {
	var session models.Session
	err := r.GetDB().Where("id = ?", id).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) GetByToken(token string) (*models.Session, error) {
	var session models.Session
	err := r.GetDB().Where("token = ?", token).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) GetByUserID(userID string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetActiveSessions(userID string) ([]*models.Session, error) {
	var sessions []*models.Session
	err := r.GetDB().Where("user_id = ? AND status = ? AND expires_at > ?",
		userID, models.SessionStatusActive, time.Now()).Find(&sessions).Error
	return sessions, err
}

func (r *SessionRepository) GetExpiredSessions() ([]*models.Session, error) {
	var sessions []*models.Session
	err := r.GetDB().Where("expires_at < ?", time.Now()).Find(&sessions).Error
	return sessions, err
}

// Session filtering
func (r *SessionRepository) GetByStatus(status models.SessionStatus, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{}).Where("status = ?", status)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetByDateRange(startDate, endDate time.Time, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{}).Where("created_at BETWEEN ? AND ?", startDate, endDate)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetByIPAddress(ipAddress string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{}).Where("ip_address = ?", ipAddress)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetByUserAgent(userAgent string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{}).Where("user_agent = ?", userAgent)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetByDevice(deviceType, deviceOS string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{})
	if deviceType != "" {
		query = query.Where("device_type = ?", deviceType)
	}
	if deviceOS != "" {
		query = query.Where("device_os = ?", deviceOS)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) GetByLocation(country, city string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{})
	if country != "" {
		query = query.Where("country = ?", country)
	}
	if city != "" {
		query = query.Where("city = ?", city)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// Session management
func (r *SessionRepository) UpdateStatus(sessionID string, status models.SessionStatus) error {
	return r.GetDB().Model(&models.Session{}).Where("id = ?", sessionID).Update("status", status).Error
}

func (r *SessionRepository) UpdateLastActivity(sessionID string) error {
	return r.GetDB().Model(&models.Session{}).Where("id = ?", sessionID).Update("last_activity", time.Now()).Error
}

func (r *SessionRepository) DestroyUserSessions(userID string, exceptSessionIDs ...string) error {
	query := r.GetDB().Where("user_id = ?", userID)
	if len(exceptSessionIDs) > 0 {
		query = query.Where("id NOT IN ?", exceptSessionIDs)
	}
	return query.Delete(&models.Session{}).Error
}

func (r *SessionRepository) DestroyAllUserSessions(userID string) error {
	return r.GetDB().Where("user_id = ?", userID).Delete(&models.Session{}).Error
}

// Session data management
func (r *SessionRepository) GetSessionData(sessionID, key string) (interface{}, error) {
	var session models.Session
	err := r.GetDB().Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}

	if session.Data == nil {
		return nil, fmt.Errorf("session data not found")
	}

	if value, exists := session.Data[key]; exists {
		return value, nil
	}

	return nil, fmt.Errorf("key not found in session data")
}

func (r *SessionRepository) SetSessionData(sessionID, key string, value interface{}) error {
	var session models.Session
	err := r.GetDB().Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return err
	}

	if session.Data == nil {
		session.Data = make(map[string]interface{})
	}

	session.Data[key] = value
	return r.GetDB().Save(&session).Error
}

func (r *SessionRepository) RemoveSessionData(sessionID, key string) error {
	var session models.Session
	err := r.GetDB().Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return err
	}

	if session.Data != nil {
		delete(session.Data, key)
		return r.GetDB().Save(&session).Error
	}

	return nil
}

func (r *SessionRepository) ClearSessionData(sessionID string) error {
	return r.GetDB().Model(&models.Session{}).Where("id = ?", sessionID).Update("data", nil).Error
}

func (r *SessionRepository) GetAllSessionData(sessionID string) (map[string]interface{}, error) {
	var session models.Session
	err := r.GetDB().Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}

	if session.Data == nil {
		return make(map[string]interface{}), nil
	}

	return session.Data, nil
}

// Security and analytics
func (r *SessionRepository) GetSessionStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total sessions
	var totalSessions int64
	r.GetDB().Model(&models.Session{}).Count(&totalSessions)
	stats["total_sessions"] = totalSessions

	// Active sessions
	var activeSessions int64
	r.GetDB().Model(&models.Session{}).Where("status = ? AND expires_at > ?",
		models.SessionStatusActive, time.Now()).Count(&activeSessions)
	stats["active_sessions"] = activeSessions

	// Expired sessions
	var expiredSessions int64
	r.GetDB().Model(&models.Session{}).Where("expires_at < ?", time.Now()).Count(&expiredSessions)
	stats["expired_sessions"] = expiredSessions

	// Sessions by status
	var statusStats []struct {
		Status string
		Count  int64
	}
	r.GetDB().Model(&models.Session{}).Select("status, count(*) as count").Group("status").Scan(&statusStats)
	stats["sessions_by_status"] = statusStats

	return stats, nil
}

func (r *SessionRepository) GetUserSessionStats(userID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total user sessions
	var totalSessions int64
	r.GetDB().Model(&models.Session{}).Where("user_id = ?", userID).Count(&totalSessions)
	stats["total_sessions"] = totalSessions

	// Active user sessions
	var activeSessions int64
	r.GetDB().Model(&models.Session{}).Where("user_id = ? AND status = ? AND expires_at > ?",
		userID, models.SessionStatusActive, time.Now()).Count(&activeSessions)
	stats["active_sessions"] = activeSessions

	// Last login
	var lastSession models.Session
	err := r.GetDB().Where("user_id = ?", userID).Order("created_at DESC").First(&lastSession).Error
	if err == nil {
		stats["last_login"] = lastSession.CreatedAt
	}

	return stats, nil
}

func (r *SessionRepository) GetSessionDuration(sessionID string) (time.Duration, error) {
	var session models.Session
	err := r.GetDB().Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		return 0, err
	}

	endTime := time.Now()
	if !session.LastActivity.IsZero() {
		endTime = session.LastActivity
	}

	return endTime.Sub(session.CreatedAt), nil
}

func (r *SessionRepository) GetAverageSessionDuration(userID string) (time.Duration, error) {
	var result struct {
		AvgDuration float64
	}

	err := r.GetDB().Model(&models.Session{}).
		Select("AVG(EXTRACT(EPOCH FROM (COALESCE(last_activity, NOW()) - created_at))) as avg_duration").
		Where("user_id = ?", userID).
		Scan(&result).Error

	if err != nil {
		return 0, err
	}

	return time.Duration(result.AvgDuration) * time.Second, nil
}

// Cleanup operations
func (r *SessionRepository) CleanupExpiredSessions() (int64, error) {
	result := r.GetDB().Where("expires_at < ?", time.Now()).Delete(&models.Session{})
	return result.RowsAffected, result.Error
}

func (r *SessionRepository) CleanupOldSessions(olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result := r.GetDB().Where("created_at < ?", cutoff).Delete(&models.Session{})
	return result.RowsAffected, result.Error
}

func (r *SessionRepository) CleanupInactiveSessions(inactiveFor time.Duration) (int64, error) {
	cutoff := time.Now().Add(-inactiveFor)
	result := r.GetDB().Where("last_activity < ? OR (last_activity IS NULL AND created_at < ?)",
		cutoff, cutoff).Delete(&models.Session{})
	return result.RowsAffected, result.Error
}

func (r *SessionRepository) PurgeRevokedSessions() (int64, error) {
	result := r.GetDB().Where("status = ?", models.SessionStatusRevoked).Delete(&models.Session{})
	return result.RowsAffected, result.Error
}

// Bulk operations
func (r *SessionRepository) BulkUpdateSessions(sessionIDs []string, updates map[string]interface{}) error {
	return r.GetDB().Model(&models.Session{}).Where("id IN ?", sessionIDs).Updates(updates).Error
}

func (r *SessionRepository) BulkDestroySessions(sessionIDs []string) error {
	return r.GetDB().Where("id IN ?", sessionIDs).Delete(&models.Session{}).Error
}

func (r *SessionRepository) BulkSuspendSessions(sessionIDs []string, reason string) error {
	updates := map[string]interface{}{
		"status": models.SessionStatusSuspended,
		"metadata": map[string]interface{}{
			"suspension_reason": reason,
			"suspended_at":      time.Now(),
		},
	}
	return r.GetDB().Model(&models.Session{}).Where("id IN ?", sessionIDs).Updates(updates).Error
}

// Search and filtering
func (r *SessionRepository) SearchSessions(query string, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	searchQuery := r.GetDB().Model(&models.Session{}).Where(
		"ip_address ILIKE ? OR user_agent ILIKE ? OR device_name ILIKE ? OR city ILIKE ? OR country ILIKE ?",
		"%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%")

	if err := searchQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := searchQuery.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SessionRepository) FilterSessions(filters map[string]interface{}, page, limit int) (*PaginationResult, error) {
	var sessions []*models.Session
	var total int64

	query := r.GetDB().Model(&models.Session{})

	for key, value := range filters {
		switch key {
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "status":
			query = query.Where("status = ?", value)
		case "ip_address":
			query = query.Where("ip_address = ?", value)
		case "device_type":
			query = query.Where("device_type = ?", value)
		case "device_os":
			query = query.Where("device_os = ?", value)
		case "country":
			query = query.Where("country = ?", value)
		case "city":
			query = query.Where("city = ?", value)
		case "created_after":
			query = query.Where("created_at > ?", value)
		case "created_before":
			query = query.Where("created_at < ?", value)
		case "expires_after":
			query = query.Where("expires_at > ?", value)
		case "expires_before":
			query = query.Where("expires_at < ?", value)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&sessions).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        sessions,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// Export operations
func (r *SessionRepository) ExportSessions(format string, filters map[string]interface{}) (interface{}, error) {
	var sessions []*models.Session

	query := r.GetDB().Model(&models.Session{})

	for key, value := range filters {
		switch key {
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "status":
			query = query.Where("status = ?", value)
		case "created_after":
			query = query.Where("created_at > ?", value)
		case "created_before":
			query = query.Where("created_at < ?", value)
		}
	}

	if err := query.Find(&sessions).Error; err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return sessions, nil
	case "csv":
		// Convert to CSV format
		var csvData [][]string
		csvData = append(csvData, []string{"ID", "User ID", "Status", "IP Address", "User Agent", "Created At", "Expires At"})

		for _, session := range sessions {
			csvData = append(csvData, []string{
				session.ID,
				session.UserID,
				string(session.Status),
				session.IPAddress,
				session.UserAgent,
				session.CreatedAt.Format(time.RFC3339),
				session.ExpiresAt.Format(time.RFC3339),
			})
		}
		return csvData, nil
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

func (r *SessionRepository) ExportUserSessions(userID string, format string) (interface{}, error) {
	filters := map[string]interface{}{
		"user_id": userID,
	}
	return r.ExportSessions(format, filters)
}

// Missing methods for interface compliance
func (r *SessionRepository) Search(query string, page, limit int) (*PaginationResult, error) {
	return r.SearchSessions(query, page, limit)
}

func (r *SessionRepository) Filter(filters map[string]interface{}, page, limit int) (*PaginationResult, error) {
	return r.FilterSessions(filters, page, limit)
}

func (r *SessionRepository) GetStats() (map[string]interface{}, error) {
	return r.GetSessionStats()
}

func (r *SessionRepository) GetUserStats(userID string) (map[string]interface{}, error) {
	return r.GetUserSessionStats(userID)
}

// UpdateByID method with proper signature for SessionService compatibility
func (r *SessionRepository) UpdateByID(sessionID string, updates map[string]interface{}) error {
	return r.GetDB().Model(&models.Session{}).Where("id = ?", sessionID).Updates(updates).Error
}
