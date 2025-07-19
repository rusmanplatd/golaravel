package services

import (
	"errors"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
)

// CalendarServiceInterface defines the interface for calendar service operations
type CalendarServiceInterface interface {
	// Calendar CRUD
	GetAllCalendars(params map[string]interface{}) ([]models.Calendar, error)
	GetCalendarById(id string) (*models.Calendar, error)
	CreateCalendar(calendar *models.Calendar, userId string) error
	UpdateCalendar(calendar *models.Calendar, userId string) error
	DeleteCalendar(id string, userId string) error

	// Calendar pagination
	PaginateCalendars(page, perPage int, params map[string]interface{}) ([]models.Calendar, int64, error)

	// Calendar events
	GetCalendarEvents(calendarId string, params map[string]interface{}, userId string) ([]models.CalendarEvent, error)

	// Calendar sharing
	ShareCalendar(calendarId, userId, targetUserId, permission string) error
	RemoveCalendarShare(calendarId, userId, targetUserId string) error
	UpdateCalendarSharePermission(calendarId, userId, targetUserId, permission string) error
	GetCalendarShares(calendarId string, userId string) ([]models.User, error)

	// User calendars
	GetUserCalendars(userId string) ([]models.Calendar, error)
	GetSharedCalendars(userId string) ([]models.Calendar, error)

	// Calendar event CRUD
	GetAllEvents(params map[string]interface{}, userId string) ([]models.CalendarEvent, error)
	GetEventById(id string, userId string) (*models.CalendarEvent, error)
	CreateEvent(event *models.CalendarEvent, userId string) error
	UpdateEvent(event *models.CalendarEvent, userId string) error
	DeleteEvent(id string, userId string) error

	// Calendar event pagination
	PaginateEvents(page, perPage int, params map[string]interface{}, userId string) ([]models.CalendarEvent, int64, error)

	// Event attendees
	AddEventAttendee(eventId, userId, targetUserId, status string) error
	RemoveEventAttendee(eventId, userId, targetUserId string) error
	UpdateEventAttendeeStatus(eventId, userId, targetUserId, status string) error
	GetEventAttendees(eventId string, userId string) ([]models.User, error)

	// Event filtering
	GetEventsByDateRange(start, end time.Time, calendarIds []string, userId string) ([]models.CalendarEvent, error)
	GetUserEvents(userId string, params map[string]interface{}) ([]models.CalendarEvent, error)
	GetUpcomingEvents(userId string, limit int) ([]models.CalendarEvent, error)
	SearchEvents(query string, userId string) ([]models.CalendarEvent, error)
}

// CalendarService implements the CalendarServiceInterface
type CalendarService struct {
	calendarRepository repositories.CalendarRepositoryInterface
	userRepository     repositories.BaseRepositoryInterface
}

// NewCalendarService creates a new calendar service
func NewCalendarService(
	calendarRepository repositories.CalendarRepositoryInterface,
	userRepository repositories.BaseRepositoryInterface,
) *CalendarService {
	return &CalendarService{
		calendarRepository: calendarRepository,
		userRepository:     userRepository,
	}
}

// GetAllCalendars retrieves all calendars with optional filtering
func (s *CalendarService) GetAllCalendars(params map[string]interface{}) ([]models.Calendar, error) {
	return s.calendarRepository.FindAllCalendars(params)
}

// GetCalendarById retrieves a calendar by ID
func (s *CalendarService) GetCalendarById(id string) (*models.Calendar, error) {
	return s.calendarRepository.FindCalendarById(id)
}

// CreateCalendar creates a new calendar
func (s *CalendarService) CreateCalendar(calendar *models.Calendar, userId string) error {
	// Set user ID
	calendar.UserID = userId
	calendar.CreatedBy = userId
	calendar.UpdatedBy = userId

	// Validate calendar
	if err := s.validateCalendar(calendar); err != nil {
		return err
	}

	// Create calendar
	return s.calendarRepository.CreateCalendar(calendar)
}

// UpdateCalendar updates an existing calendar
func (s *CalendarService) UpdateCalendar(calendar *models.Calendar, userId string) error {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendar.ID)
	if err != nil {
		return err
	}

	// Check if user is authorized to update the calendar
	if existingCalendar.UserID != userId {
		// Check if user has write permission
		shares, err := s.calendarRepository.GetCalendarShares(calendar.ID)
		if err != nil {
			return err
		}

		hasWritePermission := false
		for _, user := range shares {
			if user.ID == userId {
				// Check if user has write permission for this calendar
				hasPermission, _ := s.checkCalendarSharePermission(calendar.ID, userId, "write")
				if hasPermission {
					hasWritePermission = true
				}
				break
			}
		}

		if !hasWritePermission {
			return errors.New("unauthorized to update this calendar")
		}
	}

	// Preserve fields that shouldn't be updated
	calendar.CreatedAt = existingCalendar.CreatedAt
	calendar.CreatedBy = existingCalendar.CreatedBy
	calendar.UserID = existingCalendar.UserID
	calendar.UpdatedBy = userId

	// Validate calendar
	if err := s.validateCalendar(calendar); err != nil {
		return err
	}

	return s.calendarRepository.UpdateCalendar(calendar)
}

// DeleteCalendar deletes a calendar
func (s *CalendarService) DeleteCalendar(id string, userId string) error {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to delete the calendar
	if existingCalendar.UserID != userId {
		return errors.New("unauthorized to delete this calendar")
	}

	return s.calendarRepository.DeleteCalendar(id)
}

// PaginateCalendars returns a paginated list of calendars
func (s *CalendarService) PaginateCalendars(page, perPage int, params map[string]interface{}) ([]models.Calendar, int64, error) {
	return s.calendarRepository.PaginateCalendars(page, perPage, params)
}

// GetCalendarEvents retrieves events for a specific calendar
func (s *CalendarService) GetCalendarEvents(calendarId string, params map[string]interface{}, userId string) ([]models.CalendarEvent, error) {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendarId)
	if err != nil {
		return nil, err
	}

	// Check if user is authorized to view the calendar events
	if existingCalendar.UserID != userId && !existingCalendar.IsPublic {
		// Check if calendar is shared with user
		shares, err := s.calendarRepository.GetCalendarShares(calendarId)
		if err != nil {
			return nil, err
		}

		hasAccess := false
		for _, user := range shares {
			if user.ID == userId {
				hasAccess = true
				break
			}
		}

		if !hasAccess {
			return nil, errors.New("unauthorized to view this calendar's events")
		}
	}

	return s.calendarRepository.GetCalendarEvents(calendarId, params)
}

// ShareCalendar shares a calendar with a user
func (s *CalendarService) ShareCalendar(calendarId, userId, targetUserId, permission string) error {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendarId)
	if err != nil {
		return err
	}

	// Check if user is authorized to share the calendar
	if existingCalendar.UserID != userId {
		return errors.New("unauthorized to share this calendar")
	}

	// Check if target user exists
	var targetUser models.User
	err = s.userRepository.FindByID(targetUserId, &targetUser)
	if err != nil {
		return errors.New("target user not found")
	}

	return s.calendarRepository.ShareCalendar(calendarId, targetUserId, permission)
}

// RemoveCalendarShare removes a calendar share
func (s *CalendarService) RemoveCalendarShare(calendarId, userId, targetUserId string) error {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendarId)
	if err != nil {
		return err
	}

	// Check if user is authorized to manage shares
	if existingCalendar.UserID != userId {
		return errors.New("unauthorized to manage shares for this calendar")
	}

	return s.calendarRepository.RemoveCalendarShare(calendarId, targetUserId)
}

// UpdateCalendarSharePermission updates a calendar share permission
func (s *CalendarService) UpdateCalendarSharePermission(calendarId, userId, targetUserId, permission string) error {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendarId)
	if err != nil {
		return err
	}

	// Check if user is authorized to manage shares
	if existingCalendar.UserID != userId {
		return errors.New("unauthorized to manage shares for this calendar")
	}

	return s.calendarRepository.UpdateCalendarSharePermission(calendarId, targetUserId, permission)
}

// GetCalendarShares retrieves all users a calendar is shared with
func (s *CalendarService) GetCalendarShares(calendarId string, userId string) ([]models.User, error) {
	// Get existing calendar
	existingCalendar, err := s.calendarRepository.FindCalendarById(calendarId)
	if err != nil {
		return nil, err
	}

	// Check if user is authorized to view shares
	if existingCalendar.UserID != userId {
		return nil, errors.New("unauthorized to view shares for this calendar")
	}

	return s.calendarRepository.GetCalendarShares(calendarId)
}

// GetUserCalendars retrieves calendars owned by a user
func (s *CalendarService) GetUserCalendars(userId string) ([]models.Calendar, error) {
	return s.calendarRepository.FindUserCalendars(userId)
}

// GetSharedCalendars retrieves calendars shared with a user
func (s *CalendarService) GetSharedCalendars(userId string) ([]models.Calendar, error) {
	return s.calendarRepository.FindSharedCalendars(userId)
}

// GetAllEvents retrieves all calendar events with optional filtering
func (s *CalendarService) GetAllEvents(params map[string]interface{}, userId string) ([]models.CalendarEvent, error) {
	// Ensure user can only see their own events or events from calendars shared with them
	if params == nil {
		params = make(map[string]interface{})
	}

	// Filter by user ID
	params["user_id"] = userId

	return s.calendarRepository.FindAllEvents(params)
}

// GetEventById retrieves a calendar event by ID
func (s *CalendarService) GetEventById(id string, userId string) (*models.CalendarEvent, error) {
	// Get event
	event, err := s.calendarRepository.FindEventById(id)
	if err != nil {
		return nil, err
	}

	// Check if user is authorized to view the event
	if event.UserID != userId {
		// Check if event is from a calendar shared with the user
		if event.CalendarID != "" {
			calendar, err := s.calendarRepository.FindCalendarById(event.CalendarID)
			if err != nil {
				return nil, err
			}

			if calendar.UserID != userId && !calendar.IsPublic {
				// Check if calendar is shared with user
				shares, err := s.calendarRepository.GetCalendarShares(event.CalendarID)
				if err != nil {
					return nil, err
				}

				hasAccess := false
				for _, user := range shares {
					if user.ID == userId {
						hasAccess = true
						break
					}
				}

				if !hasAccess {
					return nil, errors.New("unauthorized to view this event")
				}
			}
		} else {
			return nil, errors.New("unauthorized to view this event")
		}
	}

	return event, nil
}

// CreateEvent creates a new calendar event
func (s *CalendarService) CreateEvent(event *models.CalendarEvent, userId string) error {
	// Set user ID and validate event
	event.UserID = userId
	event.CreatedBy = userId
	event.UpdatedBy = userId

	if err := s.validateEvent(event); err != nil {
		return err
	}

	// If event belongs to a calendar, check if user can add events to it
	if event.CalendarID != "" {
		calendar, err := s.calendarRepository.FindCalendarById(event.CalendarID)
		if err != nil {
			return err
		}

		if calendar.UserID != userId {
			// Check if user has write permission
			shares, err := s.calendarRepository.GetCalendarShares(event.CalendarID)
			if err != nil {
				return err
			}

			hasWritePermission := false
			for _, user := range shares {
				if user.ID == userId {
					// Check if user has write permission for this calendar
					hasPermission, _ := s.checkCalendarSharePermission(event.CalendarID, userId, "write")
					if hasPermission {
						hasWritePermission = true
					}
					break
				}
			}

			if !hasWritePermission {
				return errors.New("unauthorized to create events in this calendar")
			}
		}
	}

	// Create event
	return s.calendarRepository.CreateEvent(event)
}

// UpdateEvent updates an existing calendar event
func (s *CalendarService) UpdateEvent(event *models.CalendarEvent, userId string) error {
	// Get existing event
	existingEvent, err := s.calendarRepository.FindEventById(event.ID)
	if err != nil {
		return err
	}

	// Check if user is authorized to update the event
	if existingEvent.UserID != userId {
		// Check if event is from a calendar shared with the user with write permission
		if existingEvent.CalendarID != "" {
			calendar, err := s.calendarRepository.FindCalendarById(existingEvent.CalendarID)
			if err != nil {
				return err
			}

			if calendar.UserID != userId {
				// Check if user has write permission
				shares, err := s.calendarRepository.GetCalendarShares(existingEvent.CalendarID)
				if err != nil {
					return err
				}

				hasWritePermission := false
				for _, user := range shares {
					if user.ID == userId {
						// Check if user has write permission for this calendar
						hasPermission, _ := s.checkCalendarSharePermission(existingEvent.CalendarID, userId, "write")
						if hasPermission {
							hasWritePermission = true
						}
						break
					}
				}

				if !hasWritePermission {
					return errors.New("unauthorized to update this event")
				}
			}
		} else {
			return errors.New("unauthorized to update this event")
		}
	}

	// Preserve fields that shouldn't be updated
	event.CreatedAt = existingEvent.CreatedAt
	event.CreatedBy = existingEvent.CreatedBy
	event.UpdatedBy = userId

	// Validate event
	if err := s.validateEvent(event); err != nil {
		return err
	}

	return s.calendarRepository.UpdateEvent(event)
}

// DeleteEvent deletes a calendar event
func (s *CalendarService) DeleteEvent(id string, userId string) error {
	// Get existing event
	existingEvent, err := s.calendarRepository.FindEventById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to delete the event
	if existingEvent.UserID != userId {
		// Check if event is from a calendar shared with the user with write permission
		if existingEvent.CalendarID != "" {
			calendar, err := s.calendarRepository.FindCalendarById(existingEvent.CalendarID)
			if err != nil {
				return err
			}

			if calendar.UserID != userId {
				// Check if user has write permission
				shares, err := s.calendarRepository.GetCalendarShares(existingEvent.CalendarID)
				if err != nil {
					return err
				}

				hasWritePermission := false
				for _, user := range shares {
					if user.ID == userId {
						// Check if user has write permission for this calendar
						hasPermission, _ := s.checkCalendarSharePermission(existingEvent.CalendarID, userId, "write")
						if hasPermission {
							hasWritePermission = true
						}
						break
					}
				}

				if !hasWritePermission {
					return errors.New("unauthorized to delete this event")
				}
			}
		} else {
			return errors.New("unauthorized to delete this event")
		}
	}

	return s.calendarRepository.DeleteEvent(id)
}

// PaginateEvents returns a paginated list of calendar events
func (s *CalendarService) PaginateEvents(page, perPage int, params map[string]interface{}, userId string) ([]models.CalendarEvent, int64, error) {
	// Ensure user can only see their own events or events from calendars shared with them
	if params == nil {
		params = make(map[string]interface{})
	}

	// Filter by user ID
	params["user_id"] = userId

	return s.calendarRepository.PaginateEvents(page, perPage, params)
}

// AddEventAttendee adds an attendee to a calendar event
func (s *CalendarService) AddEventAttendee(eventId, userId, targetUserId, status string) error {
	// Get existing event
	existingEvent, err := s.calendarRepository.FindEventById(eventId)
	if err != nil {
		return err
	}

	// Check if user is authorized to add attendees
	if existingEvent.UserID != userId {
		return errors.New("unauthorized to add attendees to this event")
	}

	// Check if target user exists
	var targetUser models.User
	err = s.userRepository.FindByID(targetUserId, &targetUser)
	if err != nil {
		return errors.New("target user not found")
	}

	return s.calendarRepository.AddEventAttendee(eventId, targetUserId, status)
}

// RemoveEventAttendee removes an attendee from a calendar event
func (s *CalendarService) RemoveEventAttendee(eventId, userId, targetUserId string) error {
	// Get existing event
	existingEvent, err := s.calendarRepository.FindEventById(eventId)
	if err != nil {
		return err
	}

	// Check if user is authorized to remove attendees
	if existingEvent.UserID != userId && userId != targetUserId {
		return errors.New("unauthorized to remove attendees from this event")
	}

	return s.calendarRepository.RemoveEventAttendee(eventId, targetUserId)
}

// UpdateEventAttendeeStatus updates an attendee's status
func (s *CalendarService) UpdateEventAttendeeStatus(eventId, userId, targetUserId, status string) error {
	// If user is updating their own status
	if userId == targetUserId {
		return s.calendarRepository.UpdateEventAttendeeStatus(eventId, targetUserId, status)
	}

	// Otherwise, check if user is the event owner
	existingEvent, err := s.calendarRepository.FindEventById(eventId)
	if err != nil {
		return err
	}

	if existingEvent.UserID != userId {
		return errors.New("unauthorized to update attendee status")
	}

	return s.calendarRepository.UpdateEventAttendeeStatus(eventId, targetUserId, status)
}

// GetEventAttendees retrieves all attendees for a calendar event
func (s *CalendarService) GetEventAttendees(eventId string, userId string) ([]models.User, error) {
	// Get existing event
	existingEvent, err := s.calendarRepository.FindEventById(eventId)
	if err != nil {
		return nil, err
	}

	// Check if user is authorized to view attendees
	if existingEvent.UserID != userId {
		// Check if user is an attendee
		attendees, err := s.calendarRepository.GetEventAttendees(eventId)
		if err != nil {
			return nil, err
		}

		isAttendee := false
		for _, attendee := range attendees {
			if attendee.ID == userId {
				isAttendee = true
				break
			}
		}

		if !isAttendee {
			return nil, errors.New("unauthorized to view event attendees")
		}
	}

	return s.calendarRepository.GetEventAttendees(eventId)
}

// GetEventsByDateRange retrieves calendar events within a date range for specific calendars
func (s *CalendarService) GetEventsByDateRange(start, end time.Time, calendarIds []string, userId string) ([]models.CalendarEvent, error) {
	// Filter calendar IDs to only include calendars the user has access to
	var accessibleCalendarIds []string

	for _, calendarId := range calendarIds {
		calendar, err := s.calendarRepository.FindCalendarById(calendarId)
		if err != nil {
			continue
		}

		if calendar.UserID == userId || calendar.IsPublic {
			accessibleCalendarIds = append(accessibleCalendarIds, calendarId)
			continue
		}

		// Check if calendar is shared with user
		shares, err := s.calendarRepository.GetCalendarShares(calendarId)
		if err != nil {
			continue
		}

		for _, user := range shares {
			if user.ID == userId {
				accessibleCalendarIds = append(accessibleCalendarIds, calendarId)
				break
			}
		}
	}

	if len(accessibleCalendarIds) == 0 {
		return []models.CalendarEvent{}, nil
	}

	return s.calendarRepository.FindEventsByDateRange(start, end, accessibleCalendarIds)
}

// GetUserEvents retrieves calendar events for a specific user
func (s *CalendarService) GetUserEvents(userId string, params map[string]interface{}) ([]models.CalendarEvent, error) {
	return s.calendarRepository.FindUserEvents(userId, params)
}

// GetUpcomingEvents retrieves upcoming calendar events for a specific user
func (s *CalendarService) GetUpcomingEvents(userId string, limit int) ([]models.CalendarEvent, error) {
	return s.calendarRepository.FindUpcomingEvents(userId, limit)
}

// SearchEvents searches for calendar events
func (s *CalendarService) SearchEvents(query string, userId string) ([]models.CalendarEvent, error) {
	// Search all events
	allEvents, err := s.calendarRepository.Search(query)
	if err != nil {
		return nil, err
	}

	// Filter to only include events the user has access to
	var accessibleEvents []models.CalendarEvent
	for _, event := range allEvents {
		if event.UserID == userId {
			accessibleEvents = append(accessibleEvents, event)
			continue
		}

		// Check if event is from a calendar shared with the user
		if event.CalendarID != "" {
			calendar, err := s.calendarRepository.FindCalendarById(event.CalendarID)
			if err != nil {
				continue
			}

			if calendar.IsPublic {
				accessibleEvents = append(accessibleEvents, event)
				continue
			}

			// Check if calendar is shared with user
			shares, err := s.calendarRepository.GetCalendarShares(event.CalendarID)
			if err != nil {
				continue
			}

			for _, user := range shares {
				if user.ID == userId {
					accessibleEvents = append(accessibleEvents, event)
					break
				}
			}
		}

		// Check if user is an attendee
		attendees, err := s.calendarRepository.GetEventAttendees(event.ID)
		if err != nil {
			continue
		}

		for _, attendee := range attendees {
			if attendee.ID == userId {
				accessibleEvents = append(accessibleEvents, event)
				break
			}
		}
	}

	return accessibleEvents, nil
}

// validateCalendar validates a calendar
func (s *CalendarService) validateCalendar(calendar *models.Calendar) error {
	// Name is required
	if calendar.Name == "" {
		return errors.New("calendar name is required")
	}

	// User ID is required
	if calendar.UserID == "" {
		return errors.New("calendar user is required")
	}

	return nil
}

// validateEvent validates a calendar event
func (s *CalendarService) validateEvent(event *models.CalendarEvent) error {
	// Title is required
	if event.Title == "" {
		return errors.New("event title is required")
	}

	// Start time must be before end time
	if event.StartTime.After(event.EndTime) || event.StartTime.Equal(event.EndTime) {
		return errors.New("event start time must be before end time")
	}

	// User ID is required
	if event.UserID == "" {
		return errors.New("event user is required")
	}

	return nil
}

// checkCalendarSharePermission checks if a user has the specified permission level for a calendar
func (s *CalendarService) checkCalendarSharePermission(calendarID, userID, requiredPermission string) (bool, error) {
	// Get share permission
	sharePermission, err := s.calendarRepository.GetSharePermission(calendarID, userID)
	if err != nil {
		return false, err
	}

	// Check permission level
	switch requiredPermission {
	case "read":
		// Any permission level grants read access
		return sharePermission == "read" || sharePermission == "write" || sharePermission == "admin", nil
	case "write":
		// Write or admin permission grants write access
		return sharePermission == "write" || sharePermission == "admin", nil
	case "admin":
		// Only admin permission grants admin access
		return sharePermission == "admin", nil
	default:
		return false, errors.New("invalid permission level")
	}
}
