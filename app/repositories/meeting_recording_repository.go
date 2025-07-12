package repositories

import (
	"context"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// MeetingRecordingRepositoryInterface defines the interface for meeting recording repository
type MeetingRecordingRepositoryInterface interface {
	Create(recording *models.MeetingRecording) error
	Update(recording *models.MeetingRecording) error
	FindByID(id string) (*models.MeetingRecording, error)
	FindByMeetingID(meetingID string) ([]models.MeetingRecording, error)
	Delete(id string, userID string) error
	HardDelete(id string) error
	ListWithPagination(page, pageSize int) ([]models.MeetingRecording, int64, error)
	FindByStatus(status models.MeetingRecordingStatus) ([]models.MeetingRecording, error)
	UpdateStatus(id string, status models.MeetingRecordingStatus, userID string) error
	GetRecentRecordings(limit int) ([]models.MeetingRecording, error)
	WithContext(ctx context.Context) *MeetingRecordingRepository
	WithTransaction(tx *gorm.DB) *MeetingRecordingRepository
}

// MeetingRecordingRepository handles database operations for meeting recordings
type MeetingRecordingRepository struct {
	BaseRepository
}

// NewMeetingRecordingRepository creates a new meeting recording repository
func NewMeetingRecordingRepository(db *database.Database) *MeetingRecordingRepository {
	return &MeetingRecordingRepository{
		BaseRepository: *NewBaseRepository(db),
	}
}

// Create creates a new meeting recording
func (r *MeetingRecordingRepository) Create(recording *models.MeetingRecording) error {
	return r.GetDB().Create(recording).Error
}

// Update updates an existing meeting recording
func (r *MeetingRecordingRepository) Update(recording *models.MeetingRecording) error {
	return r.GetDB().Save(recording).Error
}

// FindByID finds a meeting recording by ID
func (r *MeetingRecordingRepository) FindByID(id string) (*models.MeetingRecording, error) {
	var recording models.MeetingRecording
	err := r.GetDB().First(&recording, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &recording, nil
}

// FindByMeetingID finds all recordings for a specific meeting
func (r *MeetingRecordingRepository) FindByMeetingID(meetingID string) ([]models.MeetingRecording, error) {
	var recordings []models.MeetingRecording
	err := r.GetDB().Where("meeting_id = ?", meetingID).Order("started_at DESC").Find(&recordings).Error
	if err != nil {
		return nil, err
	}
	return recordings, nil
}

// Delete soft deletes a meeting recording
func (r *MeetingRecordingRepository) Delete(id string, userID string) error {
	return r.GetDB().Model(&models.MeetingRecording{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": userID,
			"deleted_at": gorm.Expr("NOW()"),
		}).Error
}

// HardDelete permanently deletes a meeting recording
func (r *MeetingRecordingRepository) HardDelete(id string) error {
	return r.GetDB().Unscoped().Delete(&models.MeetingRecording{}, "id = ?", id).Error
}

// ListWithPagination returns a paginated list of meeting recordings
func (r *MeetingRecordingRepository) ListWithPagination(page, pageSize int) ([]models.MeetingRecording, int64, error) {
	var recordings []models.MeetingRecording
	var total int64

	query := r.GetDB().Model(&models.MeetingRecording{})

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Order("started_at DESC").Find(&recordings).Error
	if err != nil {
		return nil, 0, err
	}

	return recordings, total, nil
}

// FindByStatus finds recordings with a specific status
func (r *MeetingRecordingRepository) FindByStatus(status models.MeetingRecordingStatus) ([]models.MeetingRecording, error) {
	var recordings []models.MeetingRecording
	err := r.GetDB().Where("status = ?", status).Order("started_at DESC").Find(&recordings).Error
	if err != nil {
		return nil, err
	}
	return recordings, nil
}

// UpdateStatus updates the status of a recording
func (r *MeetingRecordingRepository) UpdateStatus(id string, status models.MeetingRecordingStatus, userID string) error {
	return r.GetDB().Model(&models.MeetingRecording{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_by": userID,
			"updated_at": gorm.Expr("NOW()"),
		}).Error
}

// GetRecentRecordings gets recent recordings with optional limit
func (r *MeetingRecordingRepository) GetRecentRecordings(limit int) ([]models.MeetingRecording, error) {
	var recordings []models.MeetingRecording
	err := r.GetDB().Order("started_at DESC").Limit(limit).Find(&recordings).Error
	if err != nil {
		return nil, err
	}
	return recordings, nil
}

// WithContext sets the context for the repository
func (r *MeetingRecordingRepository) WithContext(ctx context.Context) *MeetingRecordingRepository {
	r.BaseRepository.SetContext(ctx)
	return r
}

// WithTransaction sets the transaction for the repository
func (r *MeetingRecordingRepository) WithTransaction(tx *gorm.DB) *MeetingRecordingRepository {
	clone := &MeetingRecordingRepository{}
	clone.BaseRepository = r.BaseRepository
	clone.BaseRepository.Transaction(func(tx *gorm.DB) error {
		// Store the transaction in the repository
		return nil
	})
	return clone
}
