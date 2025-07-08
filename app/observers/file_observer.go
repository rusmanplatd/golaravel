package observers

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// FileObserver handles file model events
type FileObserver struct {
	*BaseObserver
}

// NewFileObserver creates a new file observer
func NewFileObserver(db *gorm.DB) *FileObserver {
	return &FileObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// BeforeCreate is called before creating a file
func (o *FileObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	if file.ID == "" {
		file.ID = ulid.Make().String()
	}

	now := time.Now()
	file.CreatedAt = now
	file.UpdatedAt = now

	return nil
}

// AfterCreate is called after creating a file
func (o *FileObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	o.LogActivity(file, "created", fmt.Sprintf("File uploaded: %s", file.Name), map[string]interface{}{
		"file_id":   file.ID,
		"file_name": file.Name,
		"file_size": file.Size,
		"file_type": file.Type,
	})

	return nil
}

// BeforeUpdate is called before updating a file
func (o *FileObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	file.UpdatedAt = time.Now()
	return nil
}

// AfterUpdate is called after updating a file
func (o *FileObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	o.LogActivity(file, "updated", fmt.Sprintf("File updated: %s", file.Name), map[string]interface{}{
		"file_id":   file.ID,
		"file_name": file.Name,
	})

	return nil
}

// BeforeDelete is called before deleting a file
func (o *FileObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	o.LogActivity(file, "deleting", fmt.Sprintf("File being deleted: %s", file.Name), map[string]interface{}{
		"file_id":   file.ID,
		"file_name": file.Name,
	})

	return nil
}

// AfterDelete is called after deleting a file
func (o *FileObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	file, ok := model.(*models.File)
	if !ok {
		return fmt.Errorf("expected *models.File, got %T", model)
	}

	o.LogActivity(file, "deleted", fmt.Sprintf("File deleted: %s", file.Name), map[string]interface{}{
		"file_id":   file.ID,
		"file_name": file.Name,
	})

	return nil
}
