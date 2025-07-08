package observers

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// RoleObserver handles role model events
type RoleObserver struct {
	*BaseObserver
}

// NewRoleObserver creates a new role observer
func NewRoleObserver(db *gorm.DB) *RoleObserver {
	return &RoleObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// BeforeCreate is called before creating a role
func (o *RoleObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Generate ULID if not set
	if role.ID == "" {
		role.ID = ulid.Make().String()
	}

	// Set default timestamps
	now := time.Now()
	role.CreatedAt = now
	role.UpdatedAt = now

	return nil
}

// AfterCreate is called after creating a role
func (o *RoleObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Log role creation
	o.LogActivity(role, "created", fmt.Sprintf("Role %s was created", role.Name), map[string]interface{}{
		"role_id":   role.ID,
		"role_name": role.Name,
		"guard":     role.GuardName,
	})

	return nil
}

// BeforeUpdate is called before updating a role
func (o *RoleObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Update timestamp
	role.UpdatedAt = time.Now()

	return nil
}

// AfterUpdate is called after updating a role
func (o *RoleObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Log role update
	o.LogActivity(role, "updated", fmt.Sprintf("Role %s was updated", role.Name), map[string]interface{}{
		"role_id":   role.ID,
		"role_name": role.Name,
	})

	return nil
}

// BeforeDelete is called before deleting a role
func (o *RoleObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Log role deletion attempt
	o.LogActivity(role, "deleting", fmt.Sprintf("Role %s is being deleted", role.Name), map[string]interface{}{
		"role_id":   role.ID,
		"role_name": role.Name,
	})

	return nil
}

// AfterDelete is called after deleting a role
func (o *RoleObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	role, ok := model.(*models.Role)
	if !ok {
		return fmt.Errorf("expected *models.Role, got %T", model)
	}

	// Log role deletion
	o.LogActivity(role, "deleted", fmt.Sprintf("Role %s was deleted", role.Name), map[string]interface{}{
		"role_id":   role.ID,
		"role_name": role.Name,
	})

	return nil
}
