package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// CalendarEventType represents the type of calendar event
type CalendarEventType string

const (
	CalendarEventTypePersonal CalendarEventType = "personal"
	CalendarEventTypeWork     CalendarEventType = "work"
	CalendarEventTypeHoliday  CalendarEventType = "holiday"
	CalendarEventTypeOther    CalendarEventType = "other"
	CalendarEventTypeMeeting  CalendarEventType = "meeting"  // For meeting events
	CalendarEventTypeWebinar  CalendarEventType = "webinar"  // For webinar events
	CalendarEventTypeTraining CalendarEventType = "training" // For training events
)

// CalendarEventStatus represents the status of a calendar event
type CalendarEventStatus string

const (
	CalendarEventStatusConfirmed CalendarEventStatus = "confirmed"
	CalendarEventStatusTentative CalendarEventStatus = "tentative"
	CalendarEventStatusCancelled CalendarEventStatus = "cancelled"
)

// CalendarEventAttendeeStatus represents the status of an attendee for a calendar event
type CalendarEventAttendeeStatus string

const (
	CalendarEventAttendeeStatusPending   CalendarEventAttendeeStatus = "pending"
	CalendarEventAttendeeStatusAccepted  CalendarEventAttendeeStatus = "accepted"
	CalendarEventAttendeeStatusDeclined  CalendarEventAttendeeStatus = "declined"
	CalendarEventAttendeeStatusTentative CalendarEventAttendeeStatus = "tentative"
)

// CalendarEvent represents a calendar event in the system
type CalendarEvent struct {
	BaseModel

	// Event details
	Title       string              `json:"title" gorm:"not null"`
	Description string              `json:"description" gorm:"type:text"`
	Location    string              `json:"location"`
	Type        CalendarEventType   `json:"type" gorm:"type:varchar(20);not null;default:'personal';index"`
	Status      CalendarEventStatus `json:"status" gorm:"type:varchar(20);not null;default:'confirmed';index"`
	Color       string              `json:"color" gorm:"default:'#3788d8'"`

	// Timing information
	StartTime time.Time `json:"start_time" gorm:"not null;index"`
	EndTime   time.Time `json:"end_time" gorm:"not null;index"`
	IsAllDay  bool      `json:"is_all_day" gorm:"default:false"`
	TimeZone  string    `json:"time_zone" gorm:"default:'UTC'"`

	// Recurrence
	IsRecurring       bool       `json:"is_recurring" gorm:"default:false;index"`
	RecurrenceRule    string     `json:"recurrence_rule"`
	RecurrenceEndDate *time.Time `json:"recurrence_end_date,omitempty"`

	// Event settings
	IsPrivate    bool `json:"is_private" gorm:"default:false"`
	IsBusy       bool `json:"is_busy" gorm:"default:true"`
	IsRemindable bool `json:"is_remindable" gorm:"default:true"`
	ReminderTime int  `json:"reminder_time" gorm:"default:15"` // minutes before event

	// Online meeting settings
	IsOnline        bool   `json:"is_online" gorm:"default:false;index"`
	MeetingURL      string `json:"meeting_url"`
	MeetingJoinCode string `json:"meeting_join_code"`

	// LiveKit integration
	LiveKitEnabled bool   `json:"livekit_enabled" gorm:"default:false"`
	LiveKitRoom    string `json:"livekit_room,omitempty"`

	// Owner information
	UserID string `json:"user_id" gorm:"type:char(26);not null;index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Calendar information
	CalendarID string `json:"calendar_id" gorm:"type:char(26);index"`

	// Related meeting (optional)
	MeetingID *string  `json:"meeting_id,omitempty" gorm:"type:char(26);index"`
	Meeting   *Meeting `json:"meeting,omitempty" gorm:"foreignKey:MeetingID"`

	// Additional data
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`

	// Relationships
	Attendees []User `json:"attendees,omitempty" gorm:"many2many:calendar_event_attendees;"`
}

// CalendarEventAttendee represents the many-to-many relationship between calendar events and users
type CalendarEventAttendee struct {
	EventID  string                      `json:"event_id" gorm:"primaryKey;type:char(26);index"`
	UserID   string                      `json:"user_id" gorm:"primaryKey;type:char(26);index"`
	Status   CalendarEventAttendeeStatus `json:"status" gorm:"not null;default:'pending';index"`
	Response string                      `json:"response,omitempty"`

	// LiveKit permissions (for online events)
	CanPublish     bool `json:"can_publish" gorm:"default:true"`
	CanSubscribe   bool `json:"can_subscribe" gorm:"default:true"`
	CanPublishData bool `json:"can_publish_data" gorm:"default:true"`

	// Attendance tracking
	JoinedAt *time.Time `json:"joined_at,omitempty"`
	LeftAt   *time.Time `json:"left_at,omitempty"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Event CalendarEvent `json:"event" gorm:"foreignKey:EventID"`
	User  User          `json:"user" gorm:"foreignKey:UserID"`
}

// Calendar represents a user's calendar
type Calendar struct {
	BaseModel

	// Calendar details
	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	Color       string `json:"color" gorm:"default:'#3788d8'"`
	IsDefault   bool   `json:"is_default" gorm:"default:false"`
	IsVisible   bool   `json:"is_visible" gorm:"default:true"`

	// Owner information
	UserID string `json:"user_id" gorm:"type:char(26);not null;index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Sharing settings
	IsPublic bool   `json:"is_public" gorm:"default:false"`
	ShareURL string `json:"share_url,omitempty"`

	// Additional data
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`

	// Relationships
	Events     []CalendarEvent `json:"events,omitempty" gorm:"foreignKey:CalendarID"`
	SharedWith []User          `json:"shared_with,omitempty" gorm:"many2many:calendar_shares;"`
}

// CalendarShare represents the many-to-many relationship between calendars and users for sharing
type CalendarShare struct {
	CalendarID string `json:"calendar_id" gorm:"primaryKey;type:char(26);index"`
	UserID     string `json:"user_id" gorm:"primaryKey;type:char(26);index"`
	Permission string `json:"permission" gorm:"not null;default:'read';index"` // read, write, admin

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Calendar Calendar `json:"calendar" gorm:"foreignKey:CalendarID"`
	User     User     `json:"user" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the CalendarEvent model
func (CalendarEvent) TableName() string {
	return "calendar_events"
}

// TableName returns the table name for the CalendarEventAttendee model
func (CalendarEventAttendee) TableName() string {
	return "calendar_event_attendees"
}

// TableName returns the table name for the Calendar model
func (Calendar) TableName() string {
	return "calendars"
}

// TableName returns the table name for the CalendarShare model
func (CalendarShare) TableName() string {
	return "calendar_shares"
}

// BeforeCreate hook to generate ULID for new records
func (ce *CalendarEvent) BeforeCreate(tx *gorm.DB) error {
	if ce.ID == "" {
		ce.ID = ulid.Make().String()
	}
	if ce.Metadata == nil {
		ce.Metadata = make(map[string]interface{})
	}

	// Set LiveKit room name if online event and LiveKit is enabled
	if ce.IsOnline && ce.LiveKitEnabled && ce.LiveKitRoom == "" {
		ce.LiveKitRoom = "event-" + ce.ID

		// Store LiveKit room in metadata as well for backward compatibility
		ce.Metadata["livekit_room"] = ce.LiveKitRoom
	}

	return nil
}

// BeforeCreate hook to generate ULID for new records
func (c *Calendar) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = ulid.Make().String()
	}
	if c.Metadata == nil {
		c.Metadata = make(map[string]interface{})
	}
	return nil
}

// IsPast checks if the event is in the past
func (ce *CalendarEvent) IsPast() bool {
	return time.Now().After(ce.EndTime)
}

// IsOngoing checks if the event is currently ongoing
func (ce *CalendarEvent) IsOngoing() bool {
	now := time.Now()
	return now.After(ce.StartTime) && now.Before(ce.EndTime)
}

// IsFuture checks if the event is in the future
func (ce *CalendarEvent) IsFuture() bool {
	return time.Now().Before(ce.StartTime)
}

// CreateFromMeeting creates a calendar event from a meeting
func CreateCalendarEventFromMeeting(meeting *Meeting, calendarID string) *CalendarEvent {
	event := &CalendarEvent{
		Title:             meeting.Title,
		Description:       meeting.Description,
		Location:          meeting.Location,
		Type:              CalendarEventType(meeting.Type), // Convert MeetingType to CalendarEventType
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
		UserID:            meeting.OrganizerID,
		CalendarID:        calendarID,
		MeetingID:         &meeting.ID,
		Metadata:          make(map[string]interface{}),
	}

	// Copy relevant metadata
	if meeting.Metadata != nil {
		for k, v := range meeting.Metadata {
			event.Metadata[k] = v
		}
	}

	return event
}

// SyncWithMeeting updates calendar event with meeting data
func (ce *CalendarEvent) SyncWithMeeting(meeting *Meeting) {
	ce.Title = meeting.Title
	ce.Description = meeting.Description
	ce.Location = meeting.Location
	ce.Type = CalendarEventType(meeting.Type)
	ce.StartTime = meeting.StartTime
	ce.EndTime = meeting.EndTime
	ce.IsAllDay = meeting.IsAllDay
	ce.TimeZone = meeting.TimeZone
	ce.IsRecurring = meeting.IsRecurring
	ce.RecurrenceRule = meeting.RecurrenceRule
	ce.RecurrenceEndDate = meeting.RecurrenceEndDate
	ce.IsPrivate = meeting.IsPrivate
	ce.IsOnline = meeting.IsOnline
	ce.MeetingURL = meeting.MeetingURL
	ce.MeetingJoinCode = meeting.JoinCode
	ce.LiveKitEnabled = meeting.LiveKitEnabled
	ce.LiveKitRoom = meeting.LiveKitRoom

	// Update status based on meeting status
	switch meeting.Status {
	case MeetingStatusCancelled:
		ce.Status = CalendarEventStatusCancelled
	case MeetingStatusScheduled:
		ce.Status = CalendarEventStatusConfirmed
	default:
		ce.Status = CalendarEventStatusConfirmed
	}

	// Update metadata
	if meeting.Metadata != nil {
		if ce.Metadata == nil {
			ce.Metadata = make(map[string]interface{})
		}

		// Copy relevant metadata
		for k, v := range meeting.Metadata {
			ce.Metadata[k] = v
		}
	}
}

// EnableLiveKit enables LiveKit integration for this event
func (ce *CalendarEvent) EnableLiveKit() {
	ce.LiveKitEnabled = true
	ce.IsOnline = true

	if ce.LiveKitRoom == "" {
		ce.LiveKitRoom = "event-" + ce.ID
	}

	// Store LiveKit room in metadata as well for backward compatibility
	if ce.Metadata == nil {
		ce.Metadata = make(map[string]interface{})
	}
	ce.Metadata["livekit_room"] = ce.LiveKitRoom
}

// DisableLiveKit disables LiveKit integration for this event
func (ce *CalendarEvent) DisableLiveKit() {
	ce.LiveKitEnabled = false

	// Don't remove LiveKitRoom in case we want to re-enable it later
}

// Cancel cancels the event
func (ce *CalendarEvent) Cancel() {
	ce.Status = CalendarEventStatusCancelled
}

// Confirm confirms the event
func (ce *CalendarEvent) Confirm() {
	ce.Status = CalendarEventStatusConfirmed
}

// SetTentative marks the event as tentative
func (ce *CalendarEvent) SetTentative() {
	ce.Status = CalendarEventStatusTentative
}
