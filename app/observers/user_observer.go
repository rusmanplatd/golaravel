package observers

import (
	"fmt"
	"log"
	"reflect"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/eloquent"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// UserObserver handles user model events
type UserObserver struct {
	*eloquent.BaseObserver
	db *gorm.DB
}

// NewUserObserver creates a new user observer
func NewUserObserver(db *gorm.DB) *UserObserver {
	return &UserObserver{
		BaseObserver: eloquent.NewBaseObserver("UserObserver", reflect.TypeOf(models.User{})),
		db:           db,
	}
}

// BeforeCreate is called before creating a user
func (o *UserObserver) BeforeCreate(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Generate ULID if not set
	if user.ID == "" {
		user.ID = ulid.Make().String()
	}

	// Set default timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Log activity
	go o.logActivity(user, "created", map[string]interface{}{
		"email": user.Email,
		"name":  user.Name,
	})

	return nil
}

// AfterCreate is called after creating a user
func (o *UserObserver) AfterCreate(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log successful creation
	go o.logActivity(user, "user_registered", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})

	return nil
}

// BeforeUpdate is called before updating a user
func (o *UserObserver) BeforeUpdate(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Update timestamp
	user.UpdatedAt = time.Now()

	// Get original values for comparison
	var original models.User
	if err := tx.First(&original, user.ID).Error; err != nil {
		return err
	}

	// Track changes
	changes := o.getChanges(&original, user)
	if len(changes) > 0 {
		go o.logActivity(user, "updated", map[string]interface{}{
			"changes": changes,
		})
	}

	return nil
}

// AfterUpdate is called after updating a user
func (o *UserObserver) AfterUpdate(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log specific update events
	go o.logActivity(user, "user_updated", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})

	return nil
}

// BeforeDelete is called before deleting a user
func (o *UserObserver) BeforeDelete(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log deletion attempt
	go o.logActivity(user, "user_deleting", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})

	return nil
}

// AfterDelete is called after deleting a user
func (o *UserObserver) AfterDelete(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log successful deletion
	go o.logActivity(user, "user_deleted", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})

	return nil
}

// OnEmailVerified is called when a user's email is verified
func (o *UserObserver) OnEmailVerified(user *models.User) {
	go o.logActivity(user, "email_verified", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
}

// OnPasswordChanged is called when a user's password is changed
func (o *UserObserver) OnPasswordChanged(user *models.User, oldPasswordHash string) {
	go o.logActivity(user, "password_changed", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
}

// OnProfileUpdated is called when a user's profile is updated
func (o *UserObserver) OnProfileUpdated(user *models.User, changes map[string]interface{}) {
	go o.logActivity(user, "profile_updated", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"changes": changes,
	})
}

// OnLogin is called when a user logs in
func (o *UserObserver) OnLogin(user *models.User, ipAddress, userAgent string) {
	go o.logActivity(user, "user_login", map[string]interface{}{
		"user_id":    user.ID,
		"email":      user.Email,
		"ip_address": ipAddress,
		"user_agent": userAgent,
	})
}

// OnLogout is called when a user logs out
func (o *UserObserver) OnLogout(user *models.User, ipAddress string) {
	go o.logActivity(user, "user_logout", map[string]interface{}{
		"user_id":    user.ID,
		"email":      user.Email,
		"ip_address": ipAddress,
	})
}

// OnLoginFailed is called when a user login fails
func (o *UserObserver) OnLoginFailed(email, ipAddress, userAgent string) {
	go o.logActivity(nil, "login_failed", map[string]interface{}{
		"email":      email,
		"ip_address": ipAddress,
		"user_agent": userAgent,
	})
}

// OnAccountLocked is called when a user account is locked
func (o *UserObserver) OnAccountLocked(user *models.User, reason string) {
	go o.logActivity(user, "account_locked", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"reason":  reason,
	})
}

// OnAccountUnlocked is called when a user account is unlocked
func (o *UserObserver) OnAccountUnlocked(user *models.User) {
	go o.logActivity(user, "account_unlocked", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
}

// OnRoleAssigned is called when a role is assigned to a user
func (o *UserObserver) OnRoleAssigned(user *models.User, role *models.Role) {
	go o.logActivity(user, "role_assigned", map[string]interface{}{
		"user_id":   user.ID,
		"email":     user.Email,
		"role_id":   role.ID,
		"role_name": role.Name,
	})
}

// OnRoleRevoked is called when a role is revoked from a user
func (o *UserObserver) OnRoleRevoked(user *models.User, role *models.Role) {
	go o.logActivity(user, "role_revoked", map[string]interface{}{
		"user_id":   user.ID,
		"email":     user.Email,
		"role_id":   role.ID,
		"role_name": role.Name,
	})
}

// OnPermissionGranted is called when a permission is granted to a user
func (o *UserObserver) OnPermissionGranted(user *models.User, permission *models.Permission) {
	go o.logActivity(user, "permission_granted", map[string]interface{}{
		"user_id":         user.ID,
		"email":           user.Email,
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})
}

// OnPermissionRevoked is called when a permission is revoked from a user
func (o *UserObserver) OnPermissionRevoked(user *models.User, permission *models.Permission) {
	go o.logActivity(user, "permission_revoked", map[string]interface{}{
		"user_id":         user.ID,
		"email":           user.Email,
		"permission_id":   permission.ID,
		"permission_name": permission.Name,
	})
}

// AfterFind is called after finding a user
func (o *UserObserver) AfterFind(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log finding
	go o.logActivity(user, "user_found", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// BeforeSave is called before saving a user (create or update)
func (o *UserObserver) BeforeSave(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Update timestamp
	user.UpdatedAt = time.Now()
	return nil
}

// AfterSave is called after saving a user (create or update)
func (o *UserObserver) AfterSave(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log save
	go o.logActivity(user, "user_saved", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// BeforeFind is called before finding a user
func (o *UserObserver) BeforeFind(tx *gorm.DB, model interface{}) error {
	// Nothing to do before find
	return nil
}

// Creating is called when creating a user
func (o *UserObserver) Creating(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log creating
	go o.logActivity(user, "user_creating", map[string]interface{}{
		"email": user.Email,
		"name":  user.Name,
	})
	return nil
}

// Created is called when a user is created
func (o *UserObserver) Created(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log created
	go o.logActivity(user, "user_created", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})
	return nil
}

// Updating is called when updating a user
func (o *UserObserver) Updating(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log updating
	go o.logActivity(user, "user_updating", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Updated is called when a user is updated
func (o *UserObserver) Updated(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log updated
	go o.logActivity(user, "user_updated_event", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Saving is called when saving a user
func (o *UserObserver) Saving(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log saving
	go o.logActivity(user, "user_saving", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Saved is called when a user is saved
func (o *UserObserver) Saved(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log saved
	go o.logActivity(user, "user_saved_event", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Deleting is called when deleting a user
func (o *UserObserver) Deleting(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log deleting
	go o.logActivity(user, "user_deleting_event", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	})
	return nil
}

// Deleted is called when a user is deleted
func (o *UserObserver) Deleted(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log deleted
	go o.logActivity(user, "user_deleted_event", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Restoring is called when restoring a user (soft delete)
func (o *UserObserver) Restoring(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log restoring
	go o.logActivity(user, "user_restoring", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Restored is called when a user is restored (soft delete)
func (o *UserObserver) Restored(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log restored
	go o.logActivity(user, "user_restored", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Replicating is called when replicating a user
func (o *UserObserver) Replicating(tx *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}
	// Log replicating
	go o.logActivity(user, "user_replicating", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})
	return nil
}

// Helper methods

// logActivity logs an activity to the database
func (o *UserObserver) logActivity(user *models.User, event string, properties map[string]interface{}) {
	activity := &models.ActivityLog{
		LogName:     "user",
		Description: o.getDescription(event, properties),
		Event:       event,
		Properties:  properties,
		SubjectType: "User",
	}

	if user != nil {
		activity.SubjectID = user.ID
		activity.CauserType = "User"
		activity.CauserID = helpers.StringPtr(user.ID)
	}

	// Generate ULID for activity
	activity.ID = ulid.Make().String()
	activity.CreatedAt = time.Now()
	activity.UpdatedAt = time.Now()

	// Save to database
	if err := o.db.Create(activity).Error; err != nil {
		log.Printf("Failed to log activity: %v", err)
	}
}

// getDescription generates a human-readable description for the event
func (o *UserObserver) getDescription(event string, properties map[string]interface{}) string {
	switch event {
	case "created":
		return fmt.Sprintf("User created with email: %v", properties["email"])
	case "user_registered":
		return fmt.Sprintf("User %v registered", properties["name"])
	case "updated":
		return "User profile updated"
	case "user_updated":
		return fmt.Sprintf("User %v updated their profile", properties["email"])
	case "user_deleting":
		return fmt.Sprintf("User %v is being deleted", properties["email"])
	case "user_deleted":
		return fmt.Sprintf("User %v was deleted", properties["email"])
	case "email_verified":
		return fmt.Sprintf("Email verified for user %v", properties["email"])
	case "password_changed":
		return fmt.Sprintf("Password changed for user %v", properties["email"])
	case "profile_updated":
		return fmt.Sprintf("Profile updated for user %v", properties["email"])
	case "user_login":
		return fmt.Sprintf("User %v logged in", properties["email"])
	case "user_logout":
		return fmt.Sprintf("User %v logged out", properties["email"])
	case "login_failed":
		return fmt.Sprintf("Login failed for email: %v", properties["email"])
	case "account_locked":
		return fmt.Sprintf("Account locked for user %v", properties["email"])
	case "account_unlocked":
		return fmt.Sprintf("Account unlocked for user %v", properties["email"])
	case "role_assigned":
		return fmt.Sprintf("Role %v assigned to user %v", properties["role_name"], properties["email"])
	case "role_revoked":
		return fmt.Sprintf("Role %v revoked from user %v", properties["role_name"], properties["email"])
	case "permission_granted":
		return fmt.Sprintf("Permission %v granted to user %v", properties["permission_name"], properties["email"])
	case "permission_revoked":
		return fmt.Sprintf("Permission %v revoked from user %v", properties["permission_name"], properties["email"])
	case "user_found":
		return fmt.Sprintf("User %v found", properties["email"])
	case "user_creating":
		return fmt.Sprintf("Creating user %v", properties["email"])
	case "user_created":
		return fmt.Sprintf("User %v created", properties["email"])
	case "user_updating":
		return fmt.Sprintf("Updating user %v", properties["email"])
	case "user_updated_event":
		return fmt.Sprintf("User %v updated", properties["email"])
	case "user_saving":
		return fmt.Sprintf("Saving user %v", properties["email"])
	case "user_saved":
		return fmt.Sprintf("User %v saved", properties["email"])
	case "user_saved_event":
		return fmt.Sprintf("User %v saved", properties["email"])
	case "user_deleting_event":
		return fmt.Sprintf("Deleting user %v", properties["email"])
	case "user_deleted_event":
		return fmt.Sprintf("User %v deleted", properties["email"])
	case "user_restoring":
		return fmt.Sprintf("Restoring user %v", properties["email"])
	case "user_restored":
		return fmt.Sprintf("User %v restored", properties["email"])
	case "user_replicating":
		return fmt.Sprintf("Replicating user %v", properties["email"])
	default:
		return fmt.Sprintf("User event: %s", event)
	}
}

// getChanges compares original and updated user to find changes
func (o *UserObserver) getChanges(original, updated *models.User) map[string]interface{} {
	changes := make(map[string]interface{})

	// Compare fields that exist in the User model
	if original.Name != updated.Name {
		changes["name"] = map[string]interface{}{
			"old": original.Name,
			"new": updated.Name,
		}
	}

	if original.Email != updated.Email {
		changes["email"] = map[string]interface{}{
			"old": original.Email,
			"new": updated.Email,
		}
	}

	if original.Avatar != updated.Avatar {
		changes["avatar"] = map[string]interface{}{
			"old": original.Avatar,
			"new": updated.Avatar,
		}
	}

	if original.IsActive != updated.IsActive {
		changes["is_active"] = map[string]interface{}{
			"old": original.IsActive,
			"new": updated.IsActive,
		}
	}

	// Compare email verification status
	originalVerified := original.EmailVerifiedAt != nil
	updatedVerified := updated.EmailVerifiedAt != nil
	if originalVerified != updatedVerified {
		changes["email_verified"] = map[string]interface{}{
			"old": originalVerified,
			"new": updatedVerified,
		}
	}

	// Compare last login time
	if original.LastLoginAt != updated.LastLoginAt {
		changes["last_login_at"] = map[string]interface{}{
			"old": original.LastLoginAt,
			"new": updated.LastLoginAt,
		}
	}

	return changes
}
