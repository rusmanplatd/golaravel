package services

import (
	"errors"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// MeetingRecordingService handles business logic for meeting recordings
type MeetingRecordingService struct {
	BaseService
	RecordingRepo repositories.MeetingRecordingRepositoryInterface
	MeetingRepo   repositories.MeetingRepositoryInterface
}

// NewMeetingRecordingService creates a new meeting recording service
func NewMeetingRecordingService(db *database.Database) *MeetingRecordingService {
	// Create a simple logger config
	logConfig := &logger.Config{
		Level:       logger.InfoLevel,
		Environment: "production",
	}

	// Create logger
	log, _ := logger.NewLogger(logConfig)

	return &MeetingRecordingService{
		BaseService:   *NewBaseService(db, log),
		RecordingRepo: repositories.NewMeetingRecordingRepository(db),
		MeetingRepo:   repositories.NewMeetingRepository(db.Default()),
	}
}

// NewMeetingRecordingServiceWithDeps creates a new meeting recording service with dependencies
func NewMeetingRecordingServiceWithDeps(
	db *database.Database,
	log logger.Logger,
	recordingRepo repositories.MeetingRecordingRepositoryInterface,
	meetingRepo repositories.MeetingRepositoryInterface,
) *MeetingRecordingService {
	return &MeetingRecordingService{
		BaseService:   *NewBaseService(db, log),
		RecordingRepo: recordingRepo,
		MeetingRepo:   meetingRepo,
	}
}

// StartRecording starts a new recording for a meeting
func (s *MeetingRecordingService) StartRecording(meetingID, title, description, userID string) (*models.MeetingRecording, error) {
	// Check if meeting exists
	meeting, err := s.MeetingRepo.FindById(meetingID)
	if err != nil {
		return nil, err
	}

	// Check if meeting is in progress
	if !meeting.IsOngoing() {
		return nil, errors.New("cannot start recording for a meeting that is not in progress")
	}

	// Check if recording is already enabled for the meeting
	if !meeting.RecordingEnabled {
		return nil, errors.New("recording is not enabled for this meeting")
	}

	// Create new recording
	recording := &models.MeetingRecording{
		MeetingID:   meetingID,
		Title:       title,
		Description: description,
		Status:      models.MeetingRecordingStatusInProgress,
		Format:      models.MeetingRecordingFormatMP4,
		StartedAt:   time.Now(),
		StoragePath: "recordings/" + meetingID + "/" + time.Now().Format("20060102-150405"),
	}

	// Set audit fields in the BaseModel
	recording.BaseModel.CreatedBy = userID
	recording.BaseModel.UpdatedBy = userID

	// Start recording in the meeting
	meeting.StartRecording()

	// Save the recording
	err = s.RecordingRepo.Create(recording)
	if err != nil {
		return nil, err
	}

	// Update the meeting
	err = s.MeetingRepo.Update(meeting)
	if err != nil {
		return nil, err
	}

	return recording, nil
}

// StopRecording stops an active recording
func (s *MeetingRecordingService) StopRecording(recordingID, userID string) (*models.MeetingRecording, error) {
	// Find the recording
	recording, err := s.RecordingRepo.FindByID(recordingID)
	if err != nil {
		return nil, err
	}

	// Check if recording is in progress
	if recording.Status != models.MeetingRecordingStatusInProgress {
		return nil, errors.New("recording is not in progress")
	}

	// Find the meeting
	meeting, err := s.MeetingRepo.FindById(recording.MeetingID)
	if err != nil {
		return nil, err
	}

	// Calculate duration in seconds
	duration := int(time.Since(recording.StartedAt).Seconds())

	// Mark recording as completed
	recording.MarkAsCompleted(duration, 0) // File size will be updated later
	recording.BaseModel.UpdatedBy = userID

	// Update the meeting
	meeting.EndRecording()
	meeting.UpdatedBy = userID

	// Save changes
	err = s.RecordingRepo.Update(recording)
	if err != nil {
		return nil, err
	}

	err = s.MeetingRepo.Update(meeting)
	if err != nil {
		return nil, err
	}

	return recording, nil
}

// GetMeetingRecordings gets all recordings for a meeting
func (s *MeetingRecordingService) GetMeetingRecordings(meetingID string) ([]models.MeetingRecording, error) {
	return s.RecordingRepo.FindByMeetingID(meetingID)
}

// GetRecording gets a recording by ID
func (s *MeetingRecordingService) GetRecording(recordingID string) (*models.MeetingRecording, error) {
	return s.RecordingRepo.FindByID(recordingID)
}

// UpdateRecordingStatus updates the status of a recording
func (s *MeetingRecordingService) UpdateRecordingStatus(recordingID string, status models.MeetingRecordingStatus, userID string) error {
	return s.RecordingRepo.UpdateStatus(recordingID, status, userID)
}

// UpdateRecordingURLs updates the URLs for a recording
func (s *MeetingRecordingService) UpdateRecordingURLs(recordingID, publicURL, downloadURL, thumbnailURL, userID string) error {
	recording, err := s.RecordingRepo.FindByID(recordingID)
	if err != nil {
		return err
	}

	recording.SetURLs(publicURL, downloadURL, thumbnailURL)
	recording.BaseModel.UpdatedBy = userID

	return s.RecordingRepo.Update(recording)
}

// DeleteRecording soft deletes a recording
func (s *MeetingRecordingService) DeleteRecording(recordingID, userID string) error {
	return s.RecordingRepo.Delete(recordingID, userID)
}

// GetRecentRecordings gets recent recordings
func (s *MeetingRecordingService) GetRecentRecordings(limit int) ([]models.MeetingRecording, error) {
	return s.RecordingRepo.GetRecentRecordings(limit)
}

// MakeRecordingPublic makes a recording publicly accessible
func (s *MeetingRecordingService) MakeRecordingPublic(recordingID, userID string) error {
	recording, err := s.RecordingRepo.FindByID(recordingID)
	if err != nil {
		return err
	}

	recording.MakePublic()
	recording.BaseModel.UpdatedBy = userID

	return s.RecordingRepo.Update(recording)
}

// MakeRecordingPrivate makes a recording private
func (s *MeetingRecordingService) MakeRecordingPrivate(recordingID, userID string) error {
	recording, err := s.RecordingRepo.FindByID(recordingID)
	if err != nil {
		return err
	}

	recording.MakePrivate()
	recording.BaseModel.UpdatedBy = userID

	return s.RecordingRepo.Update(recording)
}

// SetRecordingAccessCode sets an access code for a recording
func (s *MeetingRecordingService) SetRecordingAccessCode(recordingID, accessCode, userID string) error {
	recording, err := s.RecordingRepo.FindByID(recordingID)
	if err != nil {
		return err
	}

	recording.SetAccessCode(accessCode)
	recording.BaseModel.UpdatedBy = userID

	return s.RecordingRepo.Update(recording)
}
