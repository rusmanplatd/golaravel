package observers

import (
	"fmt"
	"reflect"
	"time"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/eloquent"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"gorm.io/gorm"
)

// UserObserver observes User model events
type UserObserver struct {
	*eloquent.BaseObserver
	logger         logger.Logger
	activityLogger activity.ActivityLoggerInterface
	eventManager   *events.EventManager
}

// NewUserObserver creates a new user observer
func NewUserObserver(
	logger logger.Logger,
	activityLogger activity.ActivityLoggerInterface,
	eventManager *events.EventManager,
) *UserObserver {
	return &UserObserver{
		BaseObserver:   eloquent.NewBaseObserver("UserObserver", reflect.TypeOf(models.User{})),
		logger:         logger,
		activityLogger: activityLogger,
		eventManager:   eventManager,
	}
}

// BeforeCreate is called before creating a user
func (o *UserObserver) BeforeCreate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: BeforeCreate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Validate user data
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}

	// Set default values
	if user.Status == "" {
		user.Status = "active"
	}

	// Hash password if not already hashed
	if user.Password != "" && len(user.Password) < 60 {
		// In a real implementation, you'd hash the password here
		o.logger.Debug("Password needs to be hashed")
	}

	return nil
}

// AfterCreate is called after creating a user
func (o *UserObserver) AfterCreate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: AfterCreate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Log activity
	if o.activityLogger != nil {
		err := o.activityLogger.
			Log("User created").
			PerformOn(user).
			WithEvent("created").
			WithProperties(map[string]interface{}{
				"email":      user.Email,
				"first_name": user.FirstName,
				"last_name":  user.LastName,
				"status":     user.Status,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user creation activity", logger.Error(err))
		}
	}

	// Dispatch user created event
	if o.eventManager != nil {
		userCreatedEvent := events.NewUserCreated(user, user.CreatedBy)
		if err := o.eventManager.Dispatch(userCreatedEvent); err != nil {
			o.logger.Error("Failed to dispatch UserCreated event", logger.Error(err))
		}
	}

	return nil
}

// BeforeUpdate is called before updating a user
func (o *UserObserver) BeforeUpdate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: BeforeUpdate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Validate email format
	if user.Email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// Check if password is being changed
	if user.Password != "" && len(user.Password) < 60 {
		o.logger.Debug("Password is being updated and needs hashing")
		// In a real implementation, you'd hash the password here
	}

	// Update the updated_at timestamp
	user.UpdatedAt = time.Now()

	return nil
}

// AfterUpdate is called after updating a user
func (o *UserObserver) AfterUpdate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: AfterUpdate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Get the changes
	changes := user.GetChanges()

	// Log activity
	if o.activityLogger != nil && len(changes) > 0 {
		err := o.activityLogger.
			Log("User updated").
			PerformOn(user).
			WithEvent("updated").
			WithProperties(map[string]interface{}{
				"changes": changes,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user update activity", logger.Error(err))
		}
	}

	// Dispatch user updated event
	if o.eventManager != nil && len(changes) > 0 {
		oldData := user.GetOriginal()
		newData := user.GetAttributes()
		userUpdatedEvent := events.NewUserUpdated(user, oldData, newData, user.UpdatedBy)
		if err := o.eventManager.Dispatch(userUpdatedEvent); err != nil {
			o.logger.Error("Failed to dispatch UserUpdated event", logger.Error(err))
		}
	}

	return nil
}

// BeforeDelete is called before deleting a user
func (o *UserObserver) BeforeDelete(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: BeforeDelete called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Check if user can be deleted
	// For example, check if user has any dependencies

	// You could prevent deletion under certain conditions
	// if user.IsAdmin() {
	//     return fmt.Errorf("admin users cannot be deleted")
	// }

	return nil
}

// AfterDelete is called after deleting a user
func (o *UserObserver) AfterDelete(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: AfterDelete called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Determine if this is a soft delete or hard delete
	isSoftDelete := user.DeletedAt != nil

	// Log activity
	if o.activityLogger != nil {
		action := "deleted"
		if isSoftDelete {
			action = "soft_deleted"
		}

		err := o.activityLogger.
			Log(fmt.Sprintf("User %s", action)).
			PerformOn(user).
			WithEvent(action).
			WithProperties(map[string]interface{}{
				"email":       user.Email,
				"soft_delete": isSoftDelete,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user deletion activity", logger.Error(err))
		}
	}

	// Dispatch user deleted event
	if o.eventManager != nil {
		deletedBy := ""
		if user.DeletedBy != nil {
			deletedBy = *user.DeletedBy
		}
		userDeletedEvent := events.NewUserDeleted(user, deletedBy, isSoftDelete)
		if err := o.eventManager.Dispatch(userDeletedEvent); err != nil {
			o.logger.Error("Failed to dispatch UserDeleted event", logger.Error(err))
		}
	}

	return nil
}

// Creating is called when a user is being created (before validation)
func (o *UserObserver) Creating(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Debug("UserObserver: Creating called",
		logger.String("user_email", user.Email))

	// Set creation timestamp
	user.CreatedAt = time.Now()

	// Generate ULID if not set
	if user.ID == "" {
		// The BaseModel should handle this, but we can ensure it here
		o.logger.Debug("User ID will be auto-generated")
	}

	return nil
}

// Created is called after a user has been successfully created
func (o *UserObserver) Created(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: Created called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Send welcome email (in a real implementation)
	o.logger.Info("TODO: Send welcome email to user", logger.String("email", user.Email))

	// Create user profile or other related records
	o.logger.Debug("TODO: Create user profile and related records")

	return nil
}

// Updating is called when a user is being updated (before validation)
func (o *UserObserver) Updating(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Debug("UserObserver: Updating called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Store original attributes for comparison
	user.SetOriginal(user.GetAttributes())

	return nil
}

// Updated is called after a user has been successfully updated
func (o *UserObserver) Updated(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: Updated called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Check if email was changed
	changes := user.GetChanges()
	if _, emailChanged := changes["email"]; emailChanged {
		o.logger.Info("User email was changed, may need to send verification email")
		// Send email verification in a real implementation
	}

	// Check if password was changed
	if _, passwordChanged := changes["password"]; passwordChanged {
		o.logger.Info("User password was changed")
		// Invalidate sessions, send security notification, etc.
	}

	return nil
}

// Deleting is called when a user is being deleted (before actual deletion)
func (o *UserObserver) Deleting(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Debug("UserObserver: Deleting called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Backup user data before deletion
	o.logger.Debug("TODO: Backup user data before deletion")

	// Notify related services
	o.logger.Debug("TODO: Notify external services about user deletion")

	return nil
}

// Deleted is called after a user has been successfully deleted
func (o *UserObserver) Deleted(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: Deleted called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Clean up user-related data
	o.logger.Debug("TODO: Clean up user sessions, cache, etc.")

	return nil
}

// Restoring is called when a soft-deleted user is being restored
func (o *UserObserver) Restoring(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: Restoring called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Validate that user can be restored
	// Check business rules, etc.

	return nil
}

// Restored is called after a soft-deleted user has been successfully restored
func (o *UserObserver) Restored(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: Restored called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Log activity
	if o.activityLogger != nil {
		err := o.activityLogger.
			Log("User restored").
			PerformOn(user).
			WithEvent("restored").
			WithProperties(map[string]interface{}{
				"email": user.Email,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user restoration activity", logger.Error(err))
		}
	}

	// Dispatch user restored event
	if o.eventManager != nil {
		restoredBy := ""
		if user.UpdatedBy != "" {
			restoredBy = user.UpdatedBy
		}
		userRestoredEvent := events.NewUserRestored(user, restoredBy)
		if err := o.eventManager.Dispatch(userRestoredEvent); err != nil {
			o.logger.Error("Failed to dispatch UserRestored event", logger.Error(err))
		}
	}

	// Re-enable user access
	o.logger.Debug("TODO: Re-enable user access and sessions")

	return nil
}

// Replicating is called when a user is being replicated
func (o *UserObserver) Replicating(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Debug("UserObserver: Replicating called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Modify attributes for replication
	// For example, clear sensitive data
	user.Password = ""
	user.RememberToken = ""

	return nil
}

// Additional helper methods

// ValidateUser validates user data
func (o *UserObserver) ValidateUser(user *models.User) error {
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}

	if user.FirstName == "" {
		return fmt.Errorf("first name is required")
	}

	if user.LastName == "" {
		return fmt.Errorf("last name is required")
	}

	// Add more validation rules as needed

	return nil
}

// LogUserAction logs a user action
func (o *UserObserver) LogUserAction(action string, user *models.User, properties map[string]interface{}) {
	if o.activityLogger == nil {
		return
	}

	err := o.activityLogger.
		Log(action).
		PerformOn(user).
		WithProperties(properties).
		InLog("users").
		Save()

	if err != nil {
		o.logger.Error("Failed to log user action",
			logger.String("action", action),
			logger.String("user_id", user.ID),
			logger.Error(err))
	}
}
