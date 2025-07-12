package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// MeetingRecordingStatus represents the status of a recording
type MeetingRecordingStatus string

const (
	MeetingRecordingStatusInProgress MeetingRecordingStatus = "in_progress"
	MeetingRecordingStatusCompleted  MeetingRecordingStatus = "completed"
	MeetingRecordingStatusFailed     MeetingRecordingStatus = "failed"
	MeetingRecordingStatusProcessing MeetingRecordingStatus = "processing"
)

// MeetingRecordingFormat represents the format of a recording
type MeetingRecordingFormat string

const (
	MeetingRecordingFormatMP4  MeetingRecordingFormat = "mp4"
	MeetingRecordingFormatMKV  MeetingRecordingFormat = "mkv"
	MeetingRecordingFormatWEBM MeetingRecordingFormat = "webm"
)

// MeetingRecording represents a recording of a meeting
type MeetingRecording struct {
	BaseModel

	// Recording details
	MeetingID   string                 `json:"meeting_id" gorm:"type:char(26);index;not null"`
	Title       string                 `json:"title" gorm:"not null"`
	Description string                 `json:"description" gorm:"type:text"`
	Status      MeetingRecordingStatus `json:"status" gorm:"type:varchar(20);not null;default:'in_progress';index"`
	Format      MeetingRecordingFormat `json:"format" gorm:"type:varchar(10);default:'mp4'"`
	Duration    int                    `json:"duration"`  // Duration in seconds
	FileSize    int64                  `json:"file_size"` // Size in bytes

	// Storage information
	StoragePath  string `json:"storage_path" gorm:"not null"`
	PublicURL    string `json:"public_url"`
	DownloadURL  string `json:"download_url"`
	ThumbnailURL string `json:"thumbnail_url"`

	// Processing information
	ProcessingID string `json:"processing_id"` // ID from external processing service

	// Timing information
	StartedAt   time.Time  `json:"started_at" gorm:"not null;index"`
	EndedAt     *time.Time `json:"ended_at,omitempty" gorm:"index"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`

	// Access control
	IsPublic    bool   `json:"is_public" gorm:"default:false"`
	RequireAuth bool   `json:"require_auth" gorm:"default:true"`
	AccessCode  string `json:"access_code,omitempty"`

	// Relationships
	Meeting Meeting `json:"meeting,omitempty" gorm:"foreignKey:MeetingID"`
}

// TableName returns the table name for the MeetingRecording model
func (MeetingRecording) TableName() string {
	return "meeting_recordings"
}

// BeforeCreate hook to generate ULID for new records
func (mr *MeetingRecording) BeforeCreate(tx *gorm.DB) error {
	if mr.ID == "" {
		mr.ID = ulid.Make().String()
	}
	return nil
}

// MarkAsCompleted marks the recording as completed
func (mr *MeetingRecording) MarkAsCompleted(duration int, fileSize int64) {
	mr.Status = MeetingRecordingStatusCompleted
	now := time.Now()
	mr.EndedAt = &now
	mr.Duration = duration
	mr.FileSize = fileSize
}

// MarkAsFailed marks the recording as failed
func (mr *MeetingRecording) MarkAsFailed() {
	mr.Status = MeetingRecordingStatusFailed
	now := time.Now()
	mr.EndedAt = &now
}

// MarkAsProcessing marks the recording as being processed
func (mr *MeetingRecording) MarkAsProcessing(processingID string) {
	mr.Status = MeetingRecordingStatusProcessing
	mr.ProcessingID = processingID
}

// SetURLs sets the URLs for accessing the recording
func (mr *MeetingRecording) SetURLs(publicURL, downloadURL, thumbnailURL string) {
	mr.PublicURL = publicURL
	mr.DownloadURL = downloadURL
	mr.ThumbnailURL = thumbnailURL
}

// MakePublic makes the recording publicly accessible
func (mr *MeetingRecording) MakePublic() {
	mr.IsPublic = true
	mr.RequireAuth = false
	mr.AccessCode = ""
}

// MakePrivate makes the recording private and requires authentication
func (mr *MeetingRecording) MakePrivate() {
	mr.IsPublic = false
	mr.RequireAuth = true
}

// SetAccessCode sets an access code for the recording
func (mr *MeetingRecording) SetAccessCode(code string) {
	mr.AccessCode = code
	mr.RequireAuth = true
}
