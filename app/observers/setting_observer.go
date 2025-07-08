package observers

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// SettingObserver handles setting model events
type SettingObserver struct {
	*BaseObserver
}

// NewSettingObserver creates a new setting observer
func NewSettingObserver(db *gorm.DB) *SettingObserver {
	return &SettingObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// BeforeCreate is called before creating a setting
func (o *SettingObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	if setting.ID == "" {
		setting.ID = ulid.Make().String()
	}

	now := time.Now()
	setting.CreatedAt = now
	setting.UpdatedAt = now

	return nil
}

// AfterCreate is called after creating a setting
func (o *SettingObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	o.LogActivity(setting, "created", fmt.Sprintf("Setting created: %s", setting.Key), map[string]interface{}{
		"setting_id":  setting.ID,
		"setting_key": setting.Key,
		"value":       setting.Value,
	})

	return nil
}

// BeforeUpdate is called before updating a setting
func (o *SettingObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	setting.UpdatedAt = time.Now()
	return nil
}

// AfterUpdate is called after updating a setting
func (o *SettingObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	o.LogActivity(setting, "updated", fmt.Sprintf("Setting updated: %s", setting.Key), map[string]interface{}{
		"setting_id":  setting.ID,
		"setting_key": setting.Key,
		"value":       setting.Value,
	})

	return nil
}

// BeforeDelete is called before deleting a setting
func (o *SettingObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	o.LogActivity(setting, "deleting", fmt.Sprintf("Setting being deleted: %s", setting.Key), map[string]interface{}{
		"setting_id":  setting.ID,
		"setting_key": setting.Key,
	})

	return nil
}

// AfterDelete is called after deleting a setting
func (o *SettingObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	setting, ok := model.(*models.Setting)
	if !ok {
		return fmt.Errorf("expected *models.Setting, got %T", model)
	}

	o.LogActivity(setting, "deleted", fmt.Sprintf("Setting deleted: %s", setting.Key), map[string]interface{}{
		"setting_id":  setting.ID,
		"setting_key": setting.Key,
	})

	return nil
}
