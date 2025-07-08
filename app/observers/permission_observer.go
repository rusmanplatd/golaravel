package observers

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// PermissionObserver handles permission model events
type PermissionObserver struct {
	*BaseObserver
}

// NewPermissionObserver creates a new permission observer
func NewPermissionObserver(db *gorm.DB) *PermissionObserver {
	return &PermissionObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// BeforeCreate is called before creating a permission
func (o *PermissionObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	if permission.ID == "" {
		permission.ID = ulid.Make().String()
	}

	now := time.Now()
	permission.CreatedAt = now
	permission.UpdatedAt = now

	return nil
}

// AfterCreate is called after creating a permission
func (o *PermissionObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	o.LogActivity(permission, "created", fmt.Sprintf("Permission %s was created", permission.Name), map[string]interface{}{
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})

	return nil
}

// BeforeUpdate is called before updating a permission
func (o *PermissionObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	permission.UpdatedAt = time.Now()
	return nil
}

// AfterUpdate is called after updating a permission
func (o *PermissionObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	o.LogActivity(permission, "updated", fmt.Sprintf("Permission %s was updated", permission.Name), map[string]interface{}{
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})

	return nil
}

// BeforeDelete is called before deleting a permission
func (o *PermissionObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	o.LogActivity(permission, "deleting", fmt.Sprintf("Permission %s is being deleted", permission.Name), map[string]interface{}{
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})

	return nil
}

// AfterDelete is called after deleting a permission
func (o *PermissionObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	permission, ok := model.(*models.Permission)
	if !ok {
		return fmt.Errorf("expected *models.Permission, got %T", model)
	}

	o.LogActivity(permission, "deleted", fmt.Sprintf("Permission %s was deleted", permission.Name), map[string]interface{}{
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})

	return nil
}
