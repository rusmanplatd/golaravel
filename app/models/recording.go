package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// RecordingStatus represents the status of a recording
type RecordingStatus string

const (
	RecordingStatusActive   RecordingStatus = "active"
	RecordingStatusComplete RecordingStatus = "complete"
	RecordingStatusFailed   RecordingStatus = "failed"
)

// RecordingType represents the type of recording
type RecordingType string

const (
	RecordingTypeComposite  RecordingType = "composite"   // All participants in one video
	RecordingTypeIndividual RecordingType = "individual"  // Each participant in a separate video
	RecordingTypeAudioOnly  RecordingType = "audio_only"  // Audio only recording
	RecordingTypeScreenOnly RecordingType = "screen_only" // Screen share only
)

// Recording represents a recording of a meeting or event
type Recording struct {
	BaseModel

	// Recording details
	ExternalID string          `json:"external_id" gorm:"index"` // ID from external service (LiveKit)
	Status     RecordingStatus `json:"status" gorm:"type:varchar(20);not null;default:'active';index"`
	Type       RecordingType   `json:"type" gorm:"type:varchar(20);default:'composite';index"`
	Title      string          `json:"title" gorm:"not null"`
	URL        string          `json:"url" gorm:"type:varchar(255)"`
	FileSize   int64           `json:"file_size" gorm:"default:0"` // Size in bytes
	Duration   int             `json:"duration" gorm:"default:0"`  // Duration in seconds
	Format     string          `json:"format" gorm:"default:'mp4'"`

	// Timing information
	StartedAt time.Time  `json:"started_at" gorm:"not null;index"`
	EndedAt   *time.Time `json:"ended_at,omitempty" gorm:"index"`

	// Related entity (meeting or event)
	RelatedType string `json:"related_type,omitempty" gorm:"index"`
	RelatedID   string `json:"related_id,omitempty" gorm:"type:char(26);index"`

	// LiveKit information
	LiveKitRoom string `json:"livekit_room" gorm:"index"`
	LiveKitSID  string `json:"livekit_sid" gorm:"index"` // LiveKit session ID

	// Transcription
	HasTranscript     bool       `json:"has_transcript" gorm:"default:false"`
	TranscriptURL     string     `json:"transcript_url,omitempty"`
	TranscriptStatus  string     `json:"transcript_status,omitempty" gorm:"default:'pending'"`
	TranscriptJobID   string     `json:"transcript_job_id,omitempty"`
	TranscriptFormat  string     `json:"transcript_format,omitempty" gorm:"default:'txt'"`
	TranscriptLocale  string     `json:"transcript_locale,omitempty" gorm:"default:'en-US'"`
	TranscriptUpdated *time.Time `json:"transcript_updated,omitempty"`

	// Additional data
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`

	// Relationships (can be loaded on demand)
	Meeting *Meeting       `json:"meeting,omitempty" gorm:"foreignKey:RelatedID"`
	Event   *CalendarEvent `json:"event,omitempty" gorm:"foreignKey:RelatedID"`
}

// RecordingParticipant represents a participant in a recording
type RecordingParticipant struct {
	RecordingID string `json:"recording_id" gorm:"primaryKey;type:char(26);index"`
	UserID      string `json:"user_id" gorm:"primaryKey;type:char(26);index"`

	// Participant details
	Identity    string `json:"identity" gorm:"not null"` // LiveKit identity
	DisplayName string `json:"display_name"`

	// Participation info
	JoinedAt  *time.Time `json:"joined_at,omitempty"`
	LeftAt    *time.Time `json:"left_at,omitempty"`
	Duration  int        `json:"duration" gorm:"default:0"`   // Duration in seconds
	SpeakTime int        `json:"speak_time" gorm:"default:0"` // Speaking time in seconds

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Recording Recording `json:"recording" gorm:"foreignKey:RecordingID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the Recording model
func (Recording) TableName() string {
	return "recordings"
}

// TableName returns the table name for the RecordingParticipant model
func (RecordingParticipant) TableName() string {
	return "recording_participants"
}

// BeforeCreate hook to generate ULID for new records
func (r *Recording) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = ulid.Make().String()
	}
	if r.Metadata == nil {
		r.Metadata = make(map[string]interface{})
	}
	return nil
}

// CalculateDuration calculates the duration of the recording
func (r *Recording) CalculateDuration() {
	if r.EndedAt == nil {
		return
	}

	r.Duration = int(r.EndedAt.Sub(r.StartedAt).Seconds())
}

// IsComplete checks if the recording is complete
func (r *Recording) IsComplete() bool {
	return r.Status == RecordingStatusComplete
}

// IsFailed checks if the recording failed
func (r *Recording) IsFailed() bool {
	return r.Status == RecordingStatusFailed
}

// IsActive checks if the recording is active
func (r *Recording) IsActive() bool {
	return r.Status == RecordingStatusActive
}

// HasTranscription checks if the recording has a transcript
func (r *Recording) HasTranscription() bool {
	return r.HasTranscript && r.TranscriptURL != ""
}

// SetComplete marks the recording as complete
func (r *Recording) SetComplete(endedAt time.Time) {
	r.Status = RecordingStatusComplete
	r.EndedAt = &endedAt
	r.CalculateDuration()
}

// SetFailed marks the recording as failed
func (r *Recording) SetFailed(reason string) {
	r.Status = RecordingStatusFailed
	if r.Metadata == nil {
		r.Metadata = make(map[string]interface{})
	}
	r.Metadata["failure_reason"] = reason
	now := time.Now()
	r.EndedAt = &now
}

// SetTranscriptComplete marks the transcript as complete
func (r *Recording) SetTranscriptComplete(url string, format string) {
	r.HasTranscript = true
	r.TranscriptURL = url
	r.TranscriptStatus = "completed"
	r.TranscriptFormat = format
	now := time.Now()
	r.TranscriptUpdated = &now
}

// SetTranscriptFailed marks the transcript as failed
func (r *Recording) SetTranscriptFailed(reason string) {
	r.TranscriptStatus = "failed"
	if r.Metadata == nil {
		r.Metadata = make(map[string]interface{})
	}
	r.Metadata["transcript_failure_reason"] = reason
	now := time.Now()
	r.TranscriptUpdated = &now
}
