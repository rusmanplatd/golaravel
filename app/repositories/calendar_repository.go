package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// CalendarRepositoryInterface defines the interface for calendar repository operations
type CalendarRepositoryInterface interface {
	// Calendar CRUD
	FindAllCalendars(params map[string]interface{}) ([]models.Calendar, error)
	FindCalendarById(id string) (*models.Calendar, error)
	CreateCalendar(calendar *models.Calendar) error
	UpdateCalendar(calendar *models.Calendar) error
	DeleteCalendar(id string) error

	// Calendar pagination
	PaginateCalendars(page, perPage int, params map[string]interface{}) ([]models.Calendar, int64, error)

	// Calendar events
	GetCalendarEvents(calendarId string, params map[string]interface{}) ([]models.CalendarEvent, error)

	// Calendar sharing
	ShareCalendar(calendarId, userId, permission string) error
	RemoveCalendarShare(calendarId, userId string) error
	UpdateCalendarSharePermission(calendarId, userId, permission string) error
	GetCalendarShares(calendarId string) ([]models.User, error)
	GetSharePermission(calendarId, userId string) (string, error)

	// User calendars
	FindUserCalendars(userId string) ([]models.Calendar, error)
	FindSharedCalendars(userId string) ([]models.Calendar, error)

	// Calendar event CRUD
	FindAllEvents(params map[string]interface{}) ([]models.CalendarEvent, error)
	FindEventById(id string) (*models.CalendarEvent, error)
	CreateEvent(event *models.CalendarEvent) error
	UpdateEvent(event *models.CalendarEvent) error
	DeleteEvent(id string) error

	// Calendar event pagination
	PaginateEvents(page, perPage int, params map[string]interface{}) ([]models.CalendarEvent, int64, error)

	// Event attendees
	AddEventAttendee(eventId, userId, status string) error
	RemoveEventAttendee(eventId, userId string) error
	UpdateEventAttendeeStatus(eventId, userId, status string) error
	GetEventAttendees(eventId string) ([]models.User, error)

	// Event filtering
	FindEventsByDateRange(start, end time.Time, calendarIds []string) ([]models.CalendarEvent, error)
	FindUserEvents(userId string, params map[string]interface{}) ([]models.CalendarEvent, error)
	FindUpcomingEvents(userId string, limit int) ([]models.CalendarEvent, error)
	Search(query string) ([]models.CalendarEvent, error)
}

// CalendarRepository implements the CalendarRepositoryInterface
type CalendarRepository struct {
	db *gorm.DB
}

// NewCalendarRepository creates a new calendar repository
func NewCalendarRepository(db *gorm.DB) *CalendarRepository {
	return &CalendarRepository{
		db: db,
	}
}

// FindAllCalendars retrieves all calendars with optional filtering
func (r *CalendarRepository) FindAllCalendars(params map[string]interface{}) ([]models.Calendar, error) {
	var calendars []models.Calendar
	query := r.db.Model(&models.Calendar{})

	// Apply filters from params
	if params != nil {
		if userId, ok := params["user_id"].(string); ok && userId != "" {
			query = query.Where("user_id = ?", userId)
		}

		if isDefault, ok := params["is_default"].(bool); ok {
			query = query.Where("is_default = ?", isDefault)
		}

		if isPublic, ok := params["is_public"].(bool); ok {
			query = query.Where("is_public = ?", isPublic)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && dir != "" {
				direction = dir
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("name ASC")
		}

		if limit, ok := params["limit"].(int); ok && limit > 0 {
			query = query.Limit(limit)
		}

		if offset, ok := params["offset"].(int); ok && offset > 0 {
			query = query.Offset(offset)
		}
	}

	err := query.Find(&calendars).Error
	return calendars, err
}

// FindCalendarById retrieves a calendar by ID
func (r *CalendarRepository) FindCalendarById(id string) (*models.Calendar, error) {
	var calendar models.Calendar
	err := r.db.Where("id = ?", id).First(&calendar).Error
	if err != nil {
		return nil, err
	}
	return &calendar, nil
}

// CreateCalendar creates a new calendar
func (r *CalendarRepository) CreateCalendar(calendar *models.Calendar) error {
	return r.db.Create(calendar).Error
}

// UpdateCalendar updates an existing calendar
func (r *CalendarRepository) UpdateCalendar(calendar *models.Calendar) error {
	return r.db.Save(calendar).Error
}

// DeleteCalendar deletes a calendar by ID
func (r *CalendarRepository) DeleteCalendar(id string) error {
	return r.db.Delete(&models.Calendar{}, "id = ?", id).Error
}

// PaginateCalendars returns a paginated list of calendars
func (r *CalendarRepository) PaginateCalendars(page, perPage int, params map[string]interface{}) ([]models.Calendar, int64, error) {
	var calendars []models.Calendar
	var total int64
	query := r.db.Model(&models.Calendar{})

	// Apply filters from params
	if params != nil {
		if userId, ok := params["user_id"].(string); ok && userId != "" {
			query = query.Where("user_id = ?", userId)
		}

		if isDefault, ok := params["is_default"].(bool); ok {
			query = query.Where("is_default = ?", isDefault)
		}

		if isPublic, ok := params["is_public"].(bool); ok {
			query = query.Where("is_public = ?", isPublic)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && dir != "" {
				direction = dir
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("name ASC")
		}
	}

	// Count total records
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	err = query.Offset(offset).Limit(perPage).Find(&calendars).Error

	return calendars, total, err
}

// GetCalendarEvents retrieves events for a specific calendar
func (r *CalendarRepository) GetCalendarEvents(calendarId string, params map[string]interface{}) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent
	query := r.db.Where("calendar_id = ?", calendarId)

	// Apply filters from params
	if params != nil {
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

	err := query.Find(&events).Error
	return events, err
}

// ShareCalendar shares a calendar with a user
func (r *CalendarRepository) ShareCalendar(calendarId, userId, permission string) error {
	share := models.CalendarShare{
		CalendarID: calendarId,
		UserID:     userId,
		Permission: permission,
	}

	return r.db.Create(&share).Error
}

// RemoveCalendarShare removes a calendar share
func (r *CalendarRepository) RemoveCalendarShare(calendarId, userId string) error {
	return r.db.Where("calendar_id = ? AND user_id = ?", calendarId, userId).Delete(&models.CalendarShare{}).Error
}

// UpdateCalendarSharePermission updates a calendar share permission
func (r *CalendarRepository) UpdateCalendarSharePermission(calendarId, userId, permission string) error {
	return r.db.Model(&models.CalendarShare{}).
		Where("calendar_id = ? AND user_id = ?", calendarId, userId).
		Update("permission", permission).Error
}

// GetCalendarShares retrieves all users a calendar is shared with
func (r *CalendarRepository) GetCalendarShares(calendarId string) ([]models.User, error) {
	var users []models.User

	err := r.db.Model(&models.Calendar{}).
		Joins("JOIN calendar_shares ON calendars.id = calendar_shares.calendar_id").
		Joins("JOIN users ON calendar_shares.user_id = users.id").
		Where("calendars.id = ?", calendarId).
		Select("users.*, calendar_shares.permission").
		Find(&users).Error

	return users, err
}

// GetSharePermission retrieves the permission level for a specific calendar share
func (r *CalendarRepository) GetSharePermission(calendarId, userId string) (string, error) {
	var calendarShare struct {
		Permission string
	}

	err := r.db.Table("calendar_shares").
		Select("permission").
		Where("calendar_id = ? AND user_id = ?", calendarId, userId).
		First(&calendarShare).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("share not found")
		}
		return "", err
	}

	return calendarShare.Permission, nil
}

// FindUserCalendars retrieves calendars owned by a user
func (r *CalendarRepository) FindUserCalendars(userId string) ([]models.Calendar, error) {
	var calendars []models.Calendar

	err := r.db.Where("user_id = ?", userId).
		Order("name ASC").
		Find(&calendars).Error

	return calendars, err
}

// FindSharedCalendars retrieves calendars shared with a user
func (r *CalendarRepository) FindSharedCalendars(userId string) ([]models.Calendar, error) {
	var calendars []models.Calendar

	err := r.db.Model(&models.Calendar{}).
		Joins("JOIN calendar_shares ON calendars.id = calendar_shares.calendar_id").
		Where("calendar_shares.user_id = ?", userId).
		Order("calendars.name ASC").
		Find(&calendars).Error

	return calendars, err
}

// FindAllEvents retrieves all calendar events with optional filtering
func (r *CalendarRepository) FindAllEvents(params map[string]interface{}) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent
	query := r.db.Model(&models.CalendarEvent{})

	// Apply filters from params
	if params != nil {
		if userId, ok := params["user_id"].(string); ok && userId != "" {
			query = query.Where("user_id = ?", userId)
		}

		if calendarId, ok := params["calendar_id"].(string); ok && calendarId != "" {
			query = query.Where("calendar_id = ?", calendarId)
		}

		if eventType, ok := params["type"].(string); ok && eventType != "" {
			query = query.Where("type = ?", eventType)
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

	err := query.Find(&events).Error
	return events, err
}

// FindEventById retrieves a calendar event by ID
func (r *CalendarRepository) FindEventById(id string) (*models.CalendarEvent, error) {
	var event models.CalendarEvent
	err := r.db.Where("id = ?", id).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// CreateEvent creates a new calendar event
func (r *CalendarRepository) CreateEvent(event *models.CalendarEvent) error {
	return r.db.Create(event).Error
}

// UpdateEvent updates an existing calendar event
func (r *CalendarRepository) UpdateEvent(event *models.CalendarEvent) error {
	return r.db.Save(event).Error
}

// DeleteEvent deletes a calendar event by ID
func (r *CalendarRepository) DeleteEvent(id string) error {
	return r.db.Delete(&models.CalendarEvent{}, "id = ?", id).Error
}

// PaginateEvents returns a paginated list of calendar events
func (r *CalendarRepository) PaginateEvents(page, perPage int, params map[string]interface{}) ([]models.CalendarEvent, int64, error) {
	var events []models.CalendarEvent
	var total int64
	query := r.db.Model(&models.CalendarEvent{})

	// Apply filters from params
	if params != nil {
		if userId, ok := params["user_id"].(string); ok && userId != "" {
			query = query.Where("user_id = ?", userId)
		}

		if calendarId, ok := params["calendar_id"].(string); ok && calendarId != "" {
			query = query.Where("calendar_id = ?", calendarId)
		}

		if eventType, ok := params["type"].(string); ok && eventType != "" {
			query = query.Where("type = ?", eventType)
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
	err = query.Offset(offset).Limit(perPage).Find(&events).Error

	return events, total, err
}

// AddEventAttendee adds an attendee to a calendar event
func (r *CalendarRepository) AddEventAttendee(eventId, userId, status string) error {
	attendee := models.CalendarEventAttendee{
		EventID: eventId,
		UserID:  userId,
		Status:  models.CalendarEventAttendeeStatus(status),
	}

	return r.db.Create(&attendee).Error
}

// RemoveEventAttendee removes an attendee from a calendar event
func (r *CalendarRepository) RemoveEventAttendee(eventId, userId string) error {
	return r.db.Where("event_id = ? AND user_id = ?", eventId, userId).Delete(&models.CalendarEventAttendee{}).Error
}

// UpdateEventAttendeeStatus updates an attendee's status
func (r *CalendarRepository) UpdateEventAttendeeStatus(eventId, userId, status string) error {
	return r.db.Model(&models.CalendarEventAttendee{}).
		Where("event_id = ? AND user_id = ?", eventId, userId).
		Update("status", status).Error
}

// GetEventAttendees retrieves all attendees for a calendar event
func (r *CalendarRepository) GetEventAttendees(eventId string) ([]models.User, error) {
	var users []models.User

	err := r.db.Model(&models.CalendarEvent{}).
		Joins("JOIN calendar_event_attendees ON calendar_events.id = calendar_event_attendees.event_id").
		Joins("JOIN users ON calendar_event_attendees.user_id = users.id").
		Where("calendar_events.id = ?", eventId).
		Select("users.*, calendar_event_attendees.status").
		Find(&users).Error

	return users, err
}

// FindEventsByDateRange retrieves calendar events within a date range for specific calendars
func (r *CalendarRepository) FindEventsByDateRange(start, end time.Time, calendarIds []string) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent

	query := r.db.Where("calendar_id IN ?", calendarIds).
		Where("(start_time BETWEEN ? AND ?) OR (end_time BETWEEN ? AND ?) OR (start_time <= ? AND end_time >= ?)",
			start, end, start, end, start, end).
		Order("start_time ASC")

	err := query.Find(&events).Error
	return events, err
}

// FindUserEvents retrieves calendar events for a specific user (owned or attending)
func (r *CalendarRepository) FindUserEvents(userId string, params map[string]interface{}) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent

	// Start with events owned by the user
	query := r.db.Model(&models.CalendarEvent{}).
		Where("user_id = ?", userId)

	// Union with events the user is attending
	query = query.Or("id IN (?)",
		r.db.Model(&models.CalendarEventAttendee{}).
			Select("event_id").
			Where("user_id = ?", userId))

	// Apply filters from params
	if params != nil {
		if calendarId, ok := params["calendar_id"].(string); ok && calendarId != "" {
			query = query.Where("calendar_id = ?", calendarId)
		}

		if eventType, ok := params["type"].(string); ok && eventType != "" {
			query = query.Where("type = ?", eventType)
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

	err := query.Find(&events).Error
	return events, err
}

// FindUpcomingEvents retrieves upcoming calendar events for a specific user
func (r *CalendarRepository) FindUpcomingEvents(userId string, limit int) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent

	// Start with events owned by the user
	query := r.db.Model(&models.CalendarEvent{}).
		Where("user_id = ?", userId).
		Where("start_time > ?", time.Now())

	// Union with events the user is attending
	query = query.Or("id IN (?)",
		r.db.Model(&models.CalendarEventAttendee{}).
			Select("event_id").
			Where("user_id = ?", userId)).
		Where("start_time > ?", time.Now())

	// Order and limit
	query = query.Order("start_time ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&events).Error
	return events, err
}

// Search searches for calendar events by title or description
func (r *CalendarRepository) Search(query string) ([]models.CalendarEvent, error) {
	var events []models.CalendarEvent

	searchQuery := "%" + query + "%"
	err := r.db.Where("title ILIKE ? OR description ILIKE ? OR location ILIKE ?", searchQuery, searchQuery, searchQuery).
		Order("start_time ASC").
		Find(&events).Error

	return events, err
}
