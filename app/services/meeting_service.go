package services

import (
	"errors"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
)

// MeetingServiceInterface defines the interface for meeting service operations
type MeetingServiceInterface interface {
	// Basic CRUD
	GetAllMeetings(params map[string]interface{}) ([]models.Meeting, error)
	GetMeetingById(id string) (*models.Meeting, error)
	CreateMeeting(meeting *models.Meeting, organizerId string) error
	UpdateMeeting(meeting *models.Meeting, userId string) error
	DeleteMeeting(id string, userId string) error

	// Pagination
	PaginateMeetings(page, perPage int, params map[string]interface{}) ([]models.Meeting, int64, error)

	// Participants
	AddParticipant(meetingId, userId, participantId, status, role string) error
	RemoveParticipant(meetingId, userId, participantId string) error
	UpdateParticipantStatus(meetingId, userId, participantId, status string) error
	GetParticipants(meetingId string) ([]models.User, error)

	// Filtering
	GetUserMeetings(userId string, params map[string]interface{}) ([]models.Meeting, error)
	GetUpcomingMeetings(userId string, limit int) ([]models.Meeting, error)
	GetPastMeetings(userId string, limit int) ([]models.Meeting, error)
	GetMeetingsByDateRange(userId string, start, end time.Time) ([]models.Meeting, error)

	// Meeting actions
	StartMeeting(id string, userId string) error
	EndMeeting(id string, userId string) error
	CancelMeeting(id string, userId string) error

	// Advanced features
	CheckConflicts(start, end time.Time, userIds []string) ([]models.Meeting, error)
	SearchMeetings(query string, userId string) ([]models.Meeting, error)

	// Calendar integration
	CreateCalendarEvent(meetingId, calendarId, userId string) (*models.CalendarEvent, error)
	SyncCalendarEvents(meetingId string) error
	GetCalendarEvents(meetingId string) ([]models.CalendarEvent, error)
}

// MeetingService implements the MeetingServiceInterface
type MeetingService struct {
	meetingRepository repositories.MeetingRepositoryInterface
	userRepository    repositories.UserRepositoryInterface
}

// NewMeetingService creates a new meeting service
func NewMeetingService(
	meetingRepository repositories.MeetingRepositoryInterface,
	userRepository repositories.UserRepositoryInterface,
) *MeetingService {
	return &MeetingService{
		meetingRepository: meetingRepository,
		userRepository:    userRepository,
	}
}

// GetAllMeetings retrieves all meetings with optional filtering
func (s *MeetingService) GetAllMeetings(params map[string]interface{}) ([]models.Meeting, error) {
	return s.meetingRepository.FindAll(params)
}

// GetMeetingById retrieves a meeting by ID
func (s *MeetingService) GetMeetingById(id string) (*models.Meeting, error) {
	return s.meetingRepository.FindById(id)
}

// CreateMeeting creates a new meeting
func (s *MeetingService) CreateMeeting(meeting *models.Meeting, organizerId string) error {
	// Set organizer
	meeting.OrganizerID = organizerId
	meeting.CreatedBy = organizerId
	meeting.UpdatedBy = organizerId

	// Validate meeting
	if err := s.validateMeeting(meeting); err != nil {
		return err
	}

	// Create meeting
	if err := s.meetingRepository.Create(meeting); err != nil {
		return err
	}

	// Add organizer as participant with organizer role
	return s.meetingRepository.AddParticipant(meeting.ID, organizerId, "accepted", "organizer")
}

// UpdateMeeting updates an existing meeting
func (s *MeetingService) UpdateMeeting(meeting *models.Meeting, userId string) error {
	// Get existing meeting
	existingMeeting, err := s.meetingRepository.FindById(meeting.ID)
	if err != nil {
		return err
	}

	// Check if user is authorized to update the meeting
	if existingMeeting.OrganizerID != userId {
		// Check if user is a participant with host role
		participants, err := s.meetingRepository.GetParticipants(meeting.ID)
		if err != nil {
			return err
		}

		isHost := false
		for _, participant := range participants {
			if participant.ID == userId {
				// Check if user has host or co-host role
				participantRole, err := s.meetingRepository.GetParticipantRole(meeting.ID, userId)
				if err == nil && (participantRole == "host" || participantRole == "co-host") {
					isHost = true
				}
				break
			}
		}

		if !isHost {
			return errors.New("unauthorized to update this meeting")
		}
	}

	// Preserve fields that shouldn't be updated
	meeting.CreatedAt = existingMeeting.CreatedAt
	meeting.CreatedBy = existingMeeting.CreatedBy
	meeting.UpdatedBy = userId

	// Validate meeting
	if err := s.validateMeeting(meeting); err != nil {
		return err
	}

	return s.meetingRepository.Update(meeting)
}

// DeleteMeeting deletes a meeting
func (s *MeetingService) DeleteMeeting(id string, userId string) error {
	// Get existing meeting
	existingMeeting, err := s.meetingRepository.FindById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to delete the meeting
	if existingMeeting.OrganizerID != userId {
		return errors.New("unauthorized to delete this meeting")
	}

	return s.meetingRepository.Delete(id)
}

// PaginateMeetings returns a paginated list of meetings
func (s *MeetingService) PaginateMeetings(page, perPage int, params map[string]interface{}) ([]models.Meeting, int64, error) {
	return s.meetingRepository.Paginate(page, perPage, params)
}

// AddParticipant adds a participant to a meeting
func (s *MeetingService) AddParticipant(meetingId, userId, participantId, status, role string) error {
	// Get existing meeting
	existingMeeting, err := s.meetingRepository.FindById(meetingId)
	if err != nil {
		return err
	}

	// Check if user is authorized to add participants
	if existingMeeting.OrganizerID != userId {
		return errors.New("unauthorized to add participants to this meeting")
	}

	// Check if participant exists
	var user models.User
	err = s.userRepository.FindByID(participantId, &user)
	if err != nil {
		return errors.New("participant not found")
	}

	return s.meetingRepository.AddParticipant(meetingId, participantId, status, role)
}

// RemoveParticipant removes a participant from a meeting
func (s *MeetingService) RemoveParticipant(meetingId, userId, participantId string) error {
	// Get existing meeting
	existingMeeting, err := s.meetingRepository.FindById(meetingId)
	if err != nil {
		return err
	}

	// Check if user is authorized to remove participants
	if existingMeeting.OrganizerID != userId && userId != participantId {
		return errors.New("unauthorized to remove participants from this meeting")
	}

	return s.meetingRepository.RemoveParticipant(meetingId, participantId)
}

// UpdateParticipantStatus updates a participant's status
func (s *MeetingService) UpdateParticipantStatus(meetingId, userId, participantId, status string) error {
	// If user is updating their own status
	if userId == participantId {
		return s.meetingRepository.UpdateParticipantStatus(meetingId, participantId, status)
	}

	// Otherwise, check if user is the organizer
	existingMeeting, err := s.meetingRepository.FindById(meetingId)
	if err != nil {
		return err
	}

	if existingMeeting.OrganizerID != userId {
		return errors.New("unauthorized to update participant status")
	}

	return s.meetingRepository.UpdateParticipantStatus(meetingId, participantId, status)
}

// GetParticipants retrieves all participants for a meeting
func (s *MeetingService) GetParticipants(meetingId string) ([]models.User, error) {
	return s.meetingRepository.GetParticipants(meetingId)
}

// GetUserMeetings retrieves meetings for a specific user
func (s *MeetingService) GetUserMeetings(userId string, params map[string]interface{}) ([]models.Meeting, error) {
	return s.meetingRepository.FindUserMeetings(userId, params)
}

// GetUpcomingMeetings retrieves upcoming meetings for a specific user
func (s *MeetingService) GetUpcomingMeetings(userId string, limit int) ([]models.Meeting, error) {
	// Get meetings where user is organizer
	params := map[string]interface{}{
		"organizer_id": userId,
		"start_after":  time.Now(),
		"status":       models.MeetingStatusScheduled,
		"limit":        limit,
	}
	organizerMeetings, err := s.meetingRepository.FindAll(params)
	if err != nil {
		return nil, err
	}

	// Get meetings where user is participant
	participantMeetings, err := s.meetingRepository.FindUserMeetings(userId, params)
	if err != nil {
		return nil, err
	}

	// Combine and sort meetings
	allMeetings := append(organizerMeetings, participantMeetings...)

	// Sort by start time (simple implementation)
	for i := 0; i < len(allMeetings); i++ {
		for j := i + 1; j < len(allMeetings); j++ {
			if allMeetings[i].StartTime.After(allMeetings[j].StartTime) {
				allMeetings[i], allMeetings[j] = allMeetings[j], allMeetings[i]
			}
		}
	}

	// Apply limit
	if limit > 0 && len(allMeetings) > limit {
		allMeetings = allMeetings[:limit]
	}

	return allMeetings, nil
}

// GetPastMeetings retrieves past meetings for a specific user
func (s *MeetingService) GetPastMeetings(userId string, limit int) ([]models.Meeting, error) {
	// Get meetings where user is organizer
	params := map[string]interface{}{
		"organizer_id": userId,
		"end_before":   time.Now(),
		"limit":        limit,
		"order_by":     "end_time",
		"direction":    "DESC",
	}
	organizerMeetings, err := s.meetingRepository.FindAll(params)
	if err != nil {
		return nil, err
	}

	// Get meetings where user is participant
	participantMeetings, err := s.meetingRepository.FindUserMeetings(userId, params)
	if err != nil {
		return nil, err
	}

	// Combine and sort meetings
	allMeetings := append(organizerMeetings, participantMeetings...)

	// Sort by end time (descending)
	for i := 0; i < len(allMeetings); i++ {
		for j := i + 1; j < len(allMeetings); j++ {
			if allMeetings[i].EndTime.Before(allMeetings[j].EndTime) {
				allMeetings[i], allMeetings[j] = allMeetings[j], allMeetings[i]
			}
		}
	}

	// Apply limit
	if limit > 0 && len(allMeetings) > limit {
		allMeetings = allMeetings[:limit]
	}

	return allMeetings, nil
}

// GetMeetingsByDateRange retrieves meetings within a date range for a specific user
func (s *MeetingService) GetMeetingsByDateRange(userId string, start, end time.Time) ([]models.Meeting, error) {
	// Get meetings where user is organizer
	params := map[string]interface{}{
		"organizer_id": userId,
		"start_after":  start,
		"end_before":   end,
	}
	organizerMeetings, err := s.meetingRepository.FindAll(params)
	if err != nil {
		return nil, err
	}

	// Get meetings where user is participant
	participantMeetings, err := s.meetingRepository.FindUserMeetings(userId, params)
	if err != nil {
		return nil, err
	}

	// Combine and sort meetings
	allMeetings := append(organizerMeetings, participantMeetings...)

	// Sort by start time
	for i := 0; i < len(allMeetings); i++ {
		for j := i + 1; j < len(allMeetings); j++ {
			if allMeetings[i].StartTime.After(allMeetings[j].StartTime) {
				allMeetings[i], allMeetings[j] = allMeetings[j], allMeetings[i]
			}
		}
	}

	return allMeetings, nil
}

// StartMeeting marks a meeting as started
func (s *MeetingService) StartMeeting(id string, userId string) error {
	// Get existing meeting
	meeting, err := s.meetingRepository.FindById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to start the meeting
	if meeting.OrganizerID != userId {
		return errors.New("unauthorized to start this meeting")
	}

	// Check if meeting is in scheduled state
	if meeting.Status != models.MeetingStatusScheduled {
		return errors.New("meeting cannot be started because it is not in scheduled state")
	}

	// Update meeting status
	meeting.Status = models.MeetingStatusStarted
	meeting.UpdatedBy = userId

	return s.meetingRepository.Update(meeting)
}

// EndMeeting marks a meeting as ended
func (s *MeetingService) EndMeeting(id string, userId string) error {
	// Get existing meeting
	meeting, err := s.meetingRepository.FindById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to end the meeting
	if meeting.OrganizerID != userId {
		return errors.New("unauthorized to end this meeting")
	}

	// Check if meeting is in started state
	if meeting.Status != models.MeetingStatusStarted {
		return errors.New("meeting cannot be ended because it is not in started state")
	}

	// Update meeting status
	meeting.Status = models.MeetingStatusEnded
	meeting.UpdatedBy = userId

	return s.meetingRepository.Update(meeting)
}

// CancelMeeting marks a meeting as cancelled
func (s *MeetingService) CancelMeeting(id string, userId string) error {
	// Get existing meeting
	meeting, err := s.meetingRepository.FindById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to cancel the meeting
	if meeting.OrganizerID != userId {
		return errors.New("unauthorized to cancel this meeting")
	}

	// Check if meeting is in scheduled state
	if meeting.Status != models.MeetingStatusScheduled {
		return errors.New("meeting cannot be cancelled because it is not in scheduled state")
	}

	// Update meeting status
	meeting.Status = models.MeetingStatusCancelled
	meeting.UpdatedBy = userId

	return s.meetingRepository.Update(meeting)
}

// CheckConflicts checks for meeting conflicts
func (s *MeetingService) CheckConflicts(start, end time.Time, userIds []string) ([]models.Meeting, error) {
	return s.meetingRepository.FindConflicts(start, end, userIds)
}

// SearchMeetings searches for meetings
func (s *MeetingService) SearchMeetings(query string, userId string) ([]models.Meeting, error) {
	// Search all meetings
	allMeetings, err := s.meetingRepository.Search(query)
	if err != nil {
		return nil, err
	}

	// Filter to only include meetings where user is organizer or participant
	var userMeetings []models.Meeting
	for _, meeting := range allMeetings {
		if meeting.OrganizerID == userId {
			userMeetings = append(userMeetings, meeting)
			continue
		}

		// Check if user is participant
		participants, err := s.meetingRepository.GetParticipants(meeting.ID)
		if err != nil {
			continue
		}

		for _, participant := range participants {
			if participant.ID == userId {
				userMeetings = append(userMeetings, meeting)
				break
			}
		}
	}

	return userMeetings, nil
}

// validateMeeting validates a meeting
func (s *MeetingService) validateMeeting(meeting *models.Meeting) error {
	// Title is required
	if meeting.Title == "" {
		return errors.New("meeting title is required")
	}

	// Start time must be before end time
	if meeting.StartTime.After(meeting.EndTime) || meeting.StartTime.Equal(meeting.EndTime) {
		return errors.New("meeting start time must be before end time")
	}

	// Organizer is required
	if meeting.OrganizerID == "" {
		return errors.New("meeting organizer is required")
	}

	return nil
}

// CreateCalendarEvent creates a calendar event from a meeting
func (s *MeetingService) CreateCalendarEvent(meetingId, calendarId, userId string) (*models.CalendarEvent, error) {
	// Get meeting
	meeting, err := s.GetMeetingById(meetingId)
	if err != nil {
		return nil, err
	}

	// Check if user is organizer or participant
	if meeting.OrganizerID != userId {
		// Check if user is participant
		isParticipant := false
		participants, err := s.GetParticipants(meetingId)
		if err == nil {
			for _, participant := range participants {
				if participant.ID == userId {
					isParticipant = true
					break
				}
			}
		}

		if !isParticipant {
			return nil, errors.New("user is not organizer or participant of this meeting")
		}
	}

	// Create calendar event
	event := &models.CalendarEvent{
		Title:             meeting.Title,
		Description:       meeting.Description,
		Location:          meeting.Location,
		Type:              models.CalendarEventTypeMeeting,
		StartTime:         meeting.StartTime,
		EndTime:           meeting.EndTime,
		IsAllDay:          meeting.IsAllDay,
		TimeZone:          meeting.TimeZone,
		IsRecurring:       meeting.IsRecurring,
		RecurrenceRule:    meeting.RecurrenceRule,
		RecurrenceEndDate: meeting.RecurrenceEndDate,
		IsPrivate:         meeting.IsPrivate,
		IsOnline:          meeting.IsOnline,
		MeetingURL:        meeting.MeetingURL,
		MeetingJoinCode:   meeting.JoinCode,
		LiveKitEnabled:    meeting.LiveKitEnabled,
		LiveKitRoom:       meeting.LiveKitRoom,
		UserID:            userId,
		CalendarID:        calendarId,
		MeetingID:         &meeting.ID,
		Metadata:          make(map[string]interface{}),
	}

	// Copy relevant metadata
	if meeting.Metadata != nil {
		for k, v := range meeting.Metadata {
			event.Metadata[k] = v
		}
	}

	// Set status based on meeting status
	switch meeting.Status {
	case models.MeetingStatusCancelled:
		event.Status = models.CalendarEventStatusCancelled
	default:
		event.Status = models.CalendarEventStatusConfirmed
	}

	// This method needs to be implemented by a calendar repository or service
	// For now, we'll return the event without saving it
	return event, nil
}

// SyncCalendarEvents syncs all calendar events linked to a meeting
func (s *MeetingService) SyncCalendarEvents(meetingId string) error {
	// This method needs to be implemented using a calendar repository or service
	// For now, we'll just return nil
	return nil
}

// GetCalendarEvents gets all calendar events linked to a meeting
func (s *MeetingService) GetCalendarEvents(meetingId string) ([]models.CalendarEvent, error) {
	// This method needs to be implemented using a calendar repository or service
	// For now, we'll return an empty slice
	return []models.CalendarEvent{}, nil
}
