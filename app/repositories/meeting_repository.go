package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// MeetingRepositoryInterface defines the interface for meeting repository operations
type MeetingRepositoryInterface interface {
	// Basic CRUD
	FindAll(params map[string]interface{}) ([]models.Meeting, error)
	FindById(id string) (*models.Meeting, error)
	Create(meeting *models.Meeting) error
	Update(meeting *models.Meeting) error
	Delete(id string) error

	// Pagination
	Paginate(page, perPage int, params map[string]interface{}) ([]models.Meeting, int64, error)

	// Participants
	AddParticipant(meetingId, userId, status, role string) error
	RemoveParticipant(meetingId, userId string) error
	UpdateParticipantStatus(meetingId, userId, status string) error
	GetParticipants(meetingId string) ([]models.User, error)
	GetParticipantRole(meetingId, userId string) (string, error)

	// Filtering
	FindByOrganizer(organizerId string, params map[string]interface{}) ([]models.Meeting, error)
	FindByDateRange(start, end time.Time) ([]models.Meeting, error)
	FindUpcoming(limit int) ([]models.Meeting, error)
	FindPast(limit int) ([]models.Meeting, error)
	FindByStatus(status models.MeetingStatus) ([]models.Meeting, error)

	// Advanced queries
	FindUserMeetings(userId string, params map[string]interface{}) ([]models.Meeting, error)
	FindConflicts(start, end time.Time, userIds []string) ([]models.Meeting, error)
	Search(query string) ([]models.Meeting, error)
}

// MeetingRepository implements the MeetingRepositoryInterface
type MeetingRepository struct {
	db *gorm.DB
}

// NewMeetingRepository creates a new meeting repository
func NewMeetingRepository(db *gorm.DB) *MeetingRepository {
	return &MeetingRepository{
		db: db,
	}
}

// FindAll retrieves all meetings with optional filtering
func (r *MeetingRepository) FindAll(params map[string]interface{}) ([]models.Meeting, error) {
	var meetings []models.Meeting
	query := r.db.Model(&models.Meeting{})

	// Apply filters from params
	if params != nil {
		if status, ok := params["status"].(string); ok && status != "" {
			query = query.Where("status = ?", status)
		}

		if organizerId, ok := params["organizer_id"].(string); ok && organizerId != "" {
			query = query.Where("organizer_id = ?", organizerId)
		}

		if isOnline, ok := params["is_online"].(bool); ok {
			query = query.Where("is_online = ?", isOnline)
		}

		if isRecurring, ok := params["is_recurring"].(bool); ok {
			query = query.Where("is_recurring = ?", isRecurring)
		}

		if startAfter, ok := params["start_after"].(time.Time); ok {
			query = query.Where("start_time >= ?", startAfter)
		}

		if endBefore, ok := params["end_before"].(time.Time); ok {
			query = query.Where("end_time <= ?", endBefore)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && dir != "" {
				direction = dir
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("start_time ASC")
		}

		if limit, ok := params["limit"].(int); ok && limit > 0 {
			query = query.Limit(limit)
		}

		if offset, ok := params["offset"].(int); ok && offset > 0 {
			query = query.Offset(offset)
		}
	}

	err := query.Find(&meetings).Error
	return meetings, err
}

// FindById retrieves a meeting by ID
func (r *MeetingRepository) FindById(id string) (*models.Meeting, error) {
	var meeting models.Meeting
	err := r.db.Where("id = ?", id).First(&meeting).Error
	if err != nil {
		return nil, err
	}
	return &meeting, nil
}

// Create creates a new meeting
func (r *MeetingRepository) Create(meeting *models.Meeting) error {
	return r.db.Create(meeting).Error
}

// Update updates an existing meeting
func (r *MeetingRepository) Update(meeting *models.Meeting) error {
	return r.db.Save(meeting).Error
}

// Delete deletes a meeting by ID
func (r *MeetingRepository) Delete(id string) error {
	return r.db.Delete(&models.Meeting{}, "id = ?", id).Error
}

// Paginate returns a paginated list of meetings
func (r *MeetingRepository) Paginate(page, perPage int, params map[string]interface{}) ([]models.Meeting, int64, error) {
	var meetings []models.Meeting
	var total int64
	query := r.db.Model(&models.Meeting{})

	// Apply filters from params
	if params != nil {
		if status, ok := params["status"].(string); ok && status != "" {
			query = query.Where("status = ?", status)
		}

		if organizerId, ok := params["organizer_id"].(string); ok && organizerId != "" {
			query = query.Where("organizer_id = ?", organizerId)
		}

		if isOnline, ok := params["is_online"].(bool); ok {
			query = query.Where("is_online = ?", isOnline)
		}

		if startAfter, ok := params["start_after"].(time.Time); ok {
			query = query.Where("start_time >= ?", startAfter)
		}

		if endBefore, ok := params["end_before"].(time.Time); ok {
			query = query.Where("end_time <= ?", endBefore)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && dir != "" {
				direction = dir
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("start_time ASC")
		}
	}

	// Count total records
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	err = query.Offset(offset).Limit(perPage).Find(&meetings).Error

	return meetings, total, err
}

// AddParticipant adds a participant to a meeting
func (r *MeetingRepository) AddParticipant(meetingId, userId, status, role string) error {
	participant := models.MeetingParticipant{
		MeetingID: meetingId,
		UserID:    userId,
		Status:    models.MeetingParticipantStatus(status),
		Role:      models.MeetingParticipantRole(role),
	}

	return r.db.Create(&participant).Error
}

// RemoveParticipant removes a participant from a meeting
func (r *MeetingRepository) RemoveParticipant(meetingId, userId string) error {
	return r.db.Where("meeting_id = ? AND user_id = ?", meetingId, userId).Delete(&models.MeetingParticipant{}).Error
}

// UpdateParticipantStatus updates a participant's status
func (r *MeetingRepository) UpdateParticipantStatus(meetingId, userId, status string) error {
	return r.db.Model(&models.MeetingParticipant{}).
		Where("meeting_id = ? AND user_id = ?", meetingId, userId).
		Update("status", status).Error
}

// GetParticipants retrieves all participants for a meeting
func (r *MeetingRepository) GetParticipants(meetingId string) ([]models.User, error) {
	var users []models.User

	err := r.db.Model(&models.Meeting{}).
		Joins("JOIN meeting_participants ON meetings.id = meeting_participants.meeting_id").
		Joins("JOIN users ON meeting_participants.user_id = users.id").
		Where("meetings.id = ?", meetingId).
		Select("users.*").
		Find(&users).Error

	return users, err
}

// GetParticipantRole retrieves the role of a participant in a meeting
func (r *MeetingRepository) GetParticipantRole(meetingId, userId string) (string, error) {
	var participant struct {
		Role string
	}

	err := r.db.Table("meeting_participants").
		Select("role").
		Where("meeting_id = ? AND user_id = ?", meetingId, userId).
		First(&participant).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("participant not found")
		}
		return "", err
	}

	return participant.Role, nil
}

// FindByOrganizer retrieves meetings organized by a specific user
func (r *MeetingRepository) FindByOrganizer(organizerId string, params map[string]interface{}) ([]models.Meeting, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	params["organizer_id"] = organizerId

	return r.FindAll(params)
}

// FindByDateRange retrieves meetings within a date range
func (r *MeetingRepository) FindByDateRange(start, end time.Time) ([]models.Meeting, error) {
	var meetings []models.Meeting

	err := r.db.Where("(start_time BETWEEN ? AND ?) OR (end_time BETWEEN ? AND ?) OR (start_time <= ? AND end_time >= ?)",
		start, end, start, end, start, end).
		Order("start_time ASC").
		Find(&meetings).Error

	return meetings, err
}

// FindUpcoming retrieves upcoming meetings
func (r *MeetingRepository) FindUpcoming(limit int) ([]models.Meeting, error) {
	var meetings []models.Meeting

	query := r.db.Where("start_time > ? AND status = ?", time.Now(), models.MeetingStatusScheduled).
		Order("start_time ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&meetings).Error
	return meetings, err
}

// FindPast retrieves past meetings
func (r *MeetingRepository) FindPast(limit int) ([]models.Meeting, error) {
	var meetings []models.Meeting

	query := r.db.Where("end_time < ?", time.Now()).
		Order("start_time DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&meetings).Error
	return meetings, err
}

// FindByStatus retrieves meetings by status
func (r *MeetingRepository) FindByStatus(status models.MeetingStatus) ([]models.Meeting, error) {
	var meetings []models.Meeting

	err := r.db.Where("status = ?", status).
		Order("start_time ASC").
		Find(&meetings).Error

	return meetings, err
}

// FindUserMeetings retrieves meetings that a user is participating in
func (r *MeetingRepository) FindUserMeetings(userId string, params map[string]interface{}) ([]models.Meeting, error) {
	var meetings []models.Meeting

	query := r.db.Model(&models.Meeting{}).
		Joins("JOIN meeting_participants ON meetings.id = meeting_participants.meeting_id").
		Where("meeting_participants.user_id = ?", userId)

	// Apply filters from params
	if params != nil {
		if status, ok := params["status"].(string); ok && status != "" {
			query = query.Where("meetings.status = ?", status)
		}

		if startAfter, ok := params["start_after"].(time.Time); ok {
			query = query.Where("meetings.start_time >= ?", startAfter)
		}

		if endBefore, ok := params["end_before"].(time.Time); ok {
			query = query.Where("meetings.end_time <= ?", endBefore)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && dir != "" {
				direction = dir
			}
			query = query.Order("meetings." + orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("meetings.start_time ASC")
		}

		if limit, ok := params["limit"].(int); ok && limit > 0 {
			query = query.Limit(limit)
		}

		if offset, ok := params["offset"].(int); ok && offset > 0 {
			query = query.Offset(offset)
		}
	}

	err := query.Find(&meetings).Error
	return meetings, err
}

// FindConflicts finds meetings that conflict with a given time range for specific users
func (r *MeetingRepository) FindConflicts(start, end time.Time, userIds []string) ([]models.Meeting, error) {
	var meetings []models.Meeting

	query := r.db.Model(&models.Meeting{}).
		Joins("JOIN meeting_participants ON meetings.id = meeting_participants.meeting_id").
		Where("meeting_participants.user_id IN ?", userIds).
		Where("meetings.status = ?", models.MeetingStatusScheduled).
		Where("(meetings.start_time BETWEEN ? AND ?) OR (meetings.end_time BETWEEN ? AND ?) OR (meetings.start_time <= ? AND meetings.end_time >= ?)",
			start, end, start, end, start, end).
		Group("meetings.id").
		Order("meetings.start_time ASC")

	err := query.Find(&meetings).Error
	return meetings, err
}

// Search searches for meetings by title or description
func (r *MeetingRepository) Search(query string) ([]models.Meeting, error) {
	var meetings []models.Meeting

	searchQuery := "%" + query + "%"
	err := r.db.Where("title ILIKE ? OR description ILIKE ?", searchQuery, searchQuery).
		Order("start_time ASC").
		Find(&meetings).Error

	return meetings, err
}
