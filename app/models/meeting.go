package models

import (
	"errors"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// MeetingStatus represents the status of a meeting
type MeetingStatus string

const (
	MeetingStatusScheduled MeetingStatus = "scheduled"
	MeetingStatusStarted   MeetingStatus = "started"
	MeetingStatusEnded     MeetingStatus = "ended"
	MeetingStatusCancelled MeetingStatus = "cancelled"
)

// MeetingType represents the type of meeting
type MeetingType string

const (
	MeetingTypeStandard  MeetingType = "standard"  // Regular meeting
	MeetingTypeWebinar   MeetingType = "webinar"   // One-to-many presentation
	MeetingTypeInterview MeetingType = "interview" // Structured interview
	MeetingTypeTraining  MeetingType = "training"  // Training session
)

// Meeting represents a scheduled meeting in the system
type Meeting struct {
	BaseModel

	// Meeting details
	Title       string        `json:"title" gorm:"not null"`
	Description string        `json:"description" gorm:"type:text"`
	Agenda      string        `json:"agenda" gorm:"type:text"`
	Location    string        `json:"location"`
	Status      MeetingStatus `json:"status" gorm:"type:varchar(20);not null;default:'scheduled';index"`
	Type        MeetingType   `json:"type" gorm:"type:varchar(20);default:'standard';index"`

	// Timing information
	StartTime time.Time `json:"start_time" gorm:"not null;index"`
	EndTime   time.Time `json:"end_time" gorm:"not null;index"`
	IsAllDay  bool      `json:"is_all_day" gorm:"default:false"`
	TimeZone  string    `json:"time_zone" gorm:"default:'UTC'"`

	// Recurrence
	IsRecurring       bool       `json:"is_recurring" gorm:"default:false;index"`
	RecurrenceRule    string     `json:"recurrence_rule"`
	RecurrenceEndDate *time.Time `json:"recurrence_end_date,omitempty"`

	// Meeting settings
	IsPrivate  bool   `json:"is_private" gorm:"default:false"`
	IsOnline   bool   `json:"is_online" gorm:"default:false;index"`
	MeetingURL string `json:"meeting_url"`
	JoinCode   string `json:"join_code"`

	// LiveKit integration
	LiveKitRoom      string `json:"livekit_room,omitempty" gorm:"index"`
	LiveKitEnabled   bool   `json:"livekit_enabled" gorm:"default:false"`
	RecordingEnabled bool   `json:"recording_enabled" gorm:"default:false"`

	// Recording information
	RecordingURL     string     `json:"recording_url,omitempty"`
	RecordingStarted *time.Time `json:"recording_started,omitempty"`
	RecordingEnded   *time.Time `json:"recording_ended,omitempty"`

	// Breakout rooms
	HasBreakoutRooms   bool                `json:"has_breakout_rooms" gorm:"default:false"`
	BreakoutRoomConfig *BreakoutRoomConfig `json:"breakout_room_config,omitempty" gorm:"type:jsonb"`

	// Organizer information
	OrganizerID string `json:"organizer_id" gorm:"type:char(26);not null;index"`
	Organizer   *User  `json:"organizer,omitempty" gorm:"foreignKey:OrganizerID"`

	// Related entity (optional)
	RelatedType string `json:"related_type,omitempty" gorm:"index"`
	RelatedID   string `json:"related_id,omitempty" gorm:"type:char(26);index"`

	// Additional data
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`

	// Relationships
	Participants []User            `json:"participants,omitempty" gorm:"many2many:meeting_participants;"`
	Resources    []MeetingResource `json:"resources,omitempty" gorm:"foreignKey:MeetingID"`
}

// MeetingParticipantStatus represents the status of a participant in a meeting
type MeetingParticipantStatus string

const (
	MeetingParticipantStatusPending   MeetingParticipantStatus = "pending"
	MeetingParticipantStatusAccepted  MeetingParticipantStatus = "accepted"
	MeetingParticipantStatusDeclined  MeetingParticipantStatus = "declined"
	MeetingParticipantStatusTentative MeetingParticipantStatus = "tentative"
)

// MeetingParticipantRole represents the role of a participant in a meeting
type MeetingParticipantRole string

const (
	MeetingParticipantRoleOrganizer MeetingParticipantRole = "organizer"
	MeetingParticipantRoleHost      MeetingParticipantRole = "host"
	MeetingParticipantRoleAttendee  MeetingParticipantRole = "attendee"
	MeetingParticipantRoleOptional  MeetingParticipantRole = "optional"
	MeetingParticipantRolePresenter MeetingParticipantRole = "presenter"
	MeetingParticipantRoleViewer    MeetingParticipantRole = "viewer"
)

// MeetingParticipant represents the many-to-many relationship between meetings and users
type MeetingParticipant struct {
	MeetingID string                   `json:"meeting_id" gorm:"primaryKey;type:char(26);index"`
	UserID    string                   `json:"user_id" gorm:"primaryKey;type:char(26);index"`
	Status    MeetingParticipantStatus `json:"status" gorm:"not null;default:'pending';index"`
	Role      MeetingParticipantRole   `json:"role" gorm:"not null;default:'attendee';index"`

	// LiveKit permissions
	CanPublish     bool `json:"can_publish" gorm:"default:true"`
	CanSubscribe   bool `json:"can_subscribe" gorm:"default:true"`
	CanPublishData bool `json:"can_publish_data" gorm:"default:true"`

	// Additional participant data
	JoinedAt *time.Time `json:"joined_at,omitempty"`
	LeftAt   *time.Time `json:"left_at,omitempty"`
	Notes    string     `json:"notes,omitempty" gorm:"type:text"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Meeting Meeting `json:"meeting" gorm:"foreignKey:MeetingID"`
	User    User    `json:"user" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the Meeting model
func (Meeting) TableName() string {
	return "meetings"
}

// TableName returns the table name for the MeetingParticipant model
func (MeetingParticipant) TableName() string {
	return "meeting_participants"
}

// BeforeCreate hook to generate ULID for new records
func (m *Meeting) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = ulid.Make().String()
	}
	if m.Metadata == nil {
		m.Metadata = make(map[string]interface{})
	}

	// Set LiveKit room name if online meeting and LiveKit is enabled
	if m.IsOnline && m.LiveKitEnabled && m.LiveKitRoom == "" {
		m.LiveKitRoom = "meeting-" + m.ID

		// Store LiveKit room in metadata as well for backward compatibility
		m.Metadata["livekit_room"] = m.LiveKitRoom
	}

	return nil
}

// IsPast checks if the meeting is in the past
func (m *Meeting) IsPast() bool {
	return time.Now().After(m.EndTime)
}

// IsOngoing checks if the meeting is currently ongoing
func (m *Meeting) IsOngoing() bool {
	now := time.Now()
	return now.After(m.StartTime) && now.Before(m.EndTime)
}

// IsFuture checks if the meeting is in the future
func (m *Meeting) IsFuture() bool {
	return time.Now().Before(m.StartTime)
}

// Cancel cancels the meeting
func (m *Meeting) Cancel() {
	m.Status = MeetingStatusCancelled
}

// Start marks the meeting as started
func (m *Meeting) Start() {
	m.Status = MeetingStatusStarted
}

// End marks the meeting as ended
func (m *Meeting) End() {
	m.Status = MeetingStatusEnded
}

// EnableLiveKit enables LiveKit integration for this meeting
func (m *Meeting) EnableLiveKit() {
	m.LiveKitEnabled = true
	m.IsOnline = true

	if m.LiveKitRoom == "" {
		m.LiveKitRoom = "meeting-" + m.ID
	}

	// Store LiveKit room in metadata as well for backward compatibility
	m.Metadata["livekit_room"] = m.LiveKitRoom
}

// DisableLiveKit disables LiveKit integration for this meeting
func (m *Meeting) DisableLiveKit() {
	m.LiveKitEnabled = false

	// Don't remove LiveKitRoom in case we want to re-enable it later
}

// EnableRecording enables recording for this meeting
func (m *Meeting) EnableRecording() {
	m.RecordingEnabled = true
}

// DisableRecording disables recording for this meeting
func (m *Meeting) DisableRecording() {
	m.RecordingEnabled = false
}

// StartRecording marks the start of recording
func (m *Meeting) StartRecording() {
	now := time.Now()
	m.RecordingStarted = &now
}

// EndRecording marks the end of recording
func (m *Meeting) EndRecording() {
	now := time.Now()
	m.RecordingEnded = &now
}

// SetRecordingURL sets the URL where the recording can be accessed
func (m *Meeting) SetRecordingURL(url string) {
	m.RecordingURL = url
}

// AddResource adds a resource to the meeting
func (m *Meeting) AddResource(title, resourceType, url, fileID string, required bool, sortOrder int, userID string) *MeetingResource {
	resource := &MeetingResource{
		MeetingID: m.ID,
		Title:     title,
		Type:      ResourceType(resourceType),
		URL:       url,
		FileID:    fileID,
		Required:  required,
		SortOrder: sortOrder,
		CreatedBy: userID,
		UpdatedBy: userID,
	}

	return resource
}

// RemoveResource removes a resource from the meeting
func (m *Meeting) RemoveResource(resourceID string) bool {
	for i, resource := range m.Resources {
		if resource.ID == resourceID {
			m.Resources = append(m.Resources[:i], m.Resources[i+1:]...)
			return true
		}
	}
	return false
}

// EnableBreakoutRooms enables breakout rooms for the meeting
func (m *Meeting) EnableBreakoutRooms(roomCount, roomCapacity int, autoAssign bool, duration int) {
	m.HasBreakoutRooms = true

	// Create breakout room configuration
	config := &BreakoutRoomConfig{
		Enabled:      true,
		RoomCount:    roomCount,
		RoomCapacity: roomCapacity,
		AutoAssign:   autoAssign,
		Duration:     duration,
		Rooms:        []BreakoutRoom{},
		Assignments:  []RoomAssignment{},
	}

	// Generate rooms
	for i := 1; i <= roomCount; i++ {
		room := BreakoutRoom{
			ID:       ulid.Make().String(),
			Name:     "Room " + string(rune(64+i)), // A, B, C, etc.
			Capacity: roomCapacity,
		}
		config.Rooms = append(config.Rooms, room)
	}

	m.BreakoutRoomConfig = config
}

// DisableBreakoutRooms disables breakout rooms for the meeting
func (m *Meeting) DisableBreakoutRooms() {
	m.HasBreakoutRooms = false
	m.BreakoutRoomConfig = nil
}

// AssignUserToBreakoutRoom assigns a user to a breakout room
func (m *Meeting) AssignUserToBreakoutRoom(userID, roomID string) error {
	if !m.HasBreakoutRooms || m.BreakoutRoomConfig == nil {
		return errors.New("breakout rooms are not enabled for this meeting")
	}

	// Check if room exists
	roomExists := false
	for _, room := range m.BreakoutRoomConfig.Rooms {
		if room.ID == roomID {
			roomExists = true
			break
		}
	}

	if !roomExists {
		return errors.New("breakout room not found")
	}

	// Check if user is already assigned
	for i, assignment := range m.BreakoutRoomConfig.Assignments {
		if assignment.UserID == userID {
			// Update existing assignment
			m.BreakoutRoomConfig.Assignments[i].RoomID = roomID
			return nil
		}
	}

	// Add new assignment
	assignment := RoomAssignment{
		UserID: userID,
		RoomID: roomID,
	}
	m.BreakoutRoomConfig.Assignments = append(m.BreakoutRoomConfig.Assignments, assignment)

	return nil
}

// RemoveUserFromBreakoutRoom removes a user from their assigned breakout room
func (m *Meeting) RemoveUserFromBreakoutRoom(userID string) bool {
	if !m.HasBreakoutRooms || m.BreakoutRoomConfig == nil {
		return false
	}

	for i, assignment := range m.BreakoutRoomConfig.Assignments {
		if assignment.UserID == userID {
			m.BreakoutRoomConfig.Assignments = append(
				m.BreakoutRoomConfig.Assignments[:i],
				m.BreakoutRoomConfig.Assignments[i+1:]...,
			)
			return true
		}
	}

	return false
}

// GetUserBreakoutRoom gets the breakout room ID assigned to a user
func (m *Meeting) GetUserBreakoutRoom(userID string) (string, error) {
	if !m.HasBreakoutRooms || m.BreakoutRoomConfig == nil {
		return "", errors.New("breakout rooms are not enabled for this meeting")
	}

	for _, assignment := range m.BreakoutRoomConfig.Assignments {
		if assignment.UserID == userID {
			return assignment.RoomID, nil
		}
	}

	return "", errors.New("user is not assigned to any breakout room")
}

// AutoAssignBreakoutRooms automatically assigns participants to breakout rooms
func (m *Meeting) AutoAssignBreakoutRooms(participantIDs []string) {
	if !m.HasBreakoutRooms || m.BreakoutRoomConfig == nil || len(m.BreakoutRoomConfig.Rooms) == 0 {
		return
	}

	// Clear existing assignments
	m.BreakoutRoomConfig.Assignments = []RoomAssignment{}

	// Distribute participants evenly across rooms
	roomCount := len(m.BreakoutRoomConfig.Rooms)
	for i, userID := range participantIDs {
		roomIndex := i % roomCount
		roomID := m.BreakoutRoomConfig.Rooms[roomIndex].ID

		assignment := RoomAssignment{
			UserID: userID,
			RoomID: roomID,
		}
		m.BreakoutRoomConfig.Assignments = append(m.BreakoutRoomConfig.Assignments, assignment)
	}
}

// GetBreakoutRoomParticipants gets all participants assigned to a specific breakout room
func (m *Meeting) GetBreakoutRoomParticipants(roomID string) []string {
	if !m.HasBreakoutRooms || m.BreakoutRoomConfig == nil {
		return []string{}
	}

	var participants []string
	for _, assignment := range m.BreakoutRoomConfig.Assignments {
		if assignment.RoomID == roomID {
			participants = append(participants, assignment.UserID)
		}
	}

	return participants
}
