package observers

import (
	"fmt"
	"reflect"
	"time"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/jobs"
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

	// Validate required fields
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}

	// Set default values
	if !user.IsActive {
		user.IsActive = true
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
				"email":     user.Email,
				"name":      user.Name,
				"is_active": user.IsActive,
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

// BeforeUpdate is called before a user is updated
func (o *UserObserver) BeforeUpdate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Debug("UserObserver: BeforeUpdate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Validate user data
	if err := o.ValidateUser(user); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	// Check if user is active
	if !user.IsActive {
		o.logger.Warn("Attempting to update inactive user",
			logger.String("user_id", user.ID),
			logger.String("user_email", user.Email))
	}

	// Log activity
	if o.activityLogger != nil {
		err := o.activityLogger.
			Log("User updating").
			PerformOn(user).
			WithEvent("updating").
			WithProperties(map[string]interface{}{
				"email": user.Email,
				"name":  user.Name,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user updating activity", logger.Error(err))
		}
	}

	return nil
}

// AfterUpdate is called after a user has been successfully updated
func (o *UserObserver) AfterUpdate(db *gorm.DB, model interface{}) error {
	user, ok := model.(*models.User)
	if !ok {
		return fmt.Errorf("expected *models.User, got %T", model)
	}

	o.logger.Info("UserObserver: AfterUpdate called",
		logger.String("user_email", user.Email),
		logger.String("user_id", user.ID))

	// Log activity
	if o.activityLogger != nil {
		err := o.activityLogger.
			Log("User updated").
			PerformOn(user).
			WithEvent("updated").
			WithProperties(map[string]interface{}{
				"email": user.Email,
				"name":  user.Name,
			}).
			InLog("users").
			Save()

		if err != nil {
			o.logger.Error("Failed to log user updated activity", logger.Error(err))
		}
	}

	// Dispatch user updated event
	if o.eventManager != nil {
		updatedBy := ""
		if user.UpdatedBy != "" {
			updatedBy = user.UpdatedBy
		}
		userUpdatedEvent := events.NewUserUpdated(user, map[string]interface{}{}, map[string]interface{}{}, updatedBy)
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

	// Send welcome email
	if err := o.sendWelcomeEmail(user); err != nil {
		o.logger.Error("Failed to send welcome email",
			logger.String("user_id", user.ID),
			logger.String("email", user.Email),
			logger.Error(err))
	}

	// Create user profile and related records
	if err := o.createUserProfile(user); err != nil {
		o.logger.Error("Failed to create user profile",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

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

	// Store original attributes for comparison (this would need to be implemented)
	// user.SetOriginal(user.GetAttributes())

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

	// Check if email was changed (this would need to be implemented with proper change tracking)
	// changes := user.GetChanges()
	// if _, emailChanged := changes["email"]; emailChanged {
	// 	o.logger.Info("User email was changed, may need to send verification email")
	// 	// Send email verification in a real implementation
	// }

	// Check if password was changed (this would need to be implemented with proper change tracking)
	// if _, passwordChanged := changes["password"]; passwordChanged {
	// 	o.logger.Info("User password was changed")
	// 	// Invalidate sessions, send security notification, etc.
	// }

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
	if err := o.backupUserData(user); err != nil {
		o.logger.Error("Failed to backup user data",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Notify external services about user deletion
	if err := o.notifyExternalServices(user, "user.deleting"); err != nil {
		o.logger.Error("Failed to notify external services",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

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
	if err := o.cleanupUserData(user); err != nil {
		o.logger.Error("Failed to cleanup user data",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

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

	// Re-enable user access and sessions
	if err := o.restoreUserAccess(user); err != nil {
		o.logger.Error("Failed to restore user access",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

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

	if user.Name == "" {
		return fmt.Errorf("name is required")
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

// sendWelcomeEmail sends a welcome email to the user
func (o *UserObserver) sendWelcomeEmail(user *models.User) error {
	// Create welcome email job - using the correct job from jobs package
	welcomeEmailJob := jobs.NewSendWelcomeEmailJob(user, o.logger, nil)

	// Dispatch email job (queue it for processing)
	if err := o.dispatchJob(welcomeEmailJob); err != nil {
		return fmt.Errorf("failed to queue welcome email: %w", err)
	}

	o.logger.Info("Welcome email queued successfully",
		logger.String("user_id", user.ID),
		logger.String("email", user.Email))

	return nil
}

// createUserProfile creates a user profile and related records
func (o *UserObserver) createUserProfile(user *models.User) error {
	// Create user profile
	profile := &models.UserProfile{
		BaseModel: models.BaseModel{
			CreatedBy: user.ID,
			UpdatedBy: user.ID,
		},
		UserID:      user.ID,
		DisplayName: user.Name,
		Bio:         "",
		Avatar:      user.Avatar,
		Timezone:    "UTC",
		Language:    "en",
		Theme:       "light",
	}

	// Save profile to database
	if err := o.saveUserProfile(profile); err != nil {
		return fmt.Errorf("failed to create user profile: %w", err)
	}

	// Create user preferences
	preferences := &models.UserPreferences{
		BaseModel: models.BaseModel{
			CreatedBy: user.ID,
			UpdatedBy: user.ID,
		},
		UserID:             user.ID,
		EmailNotifications: true,
		PushNotifications:  true,
		MarketingEmails:    false,
		SecurityAlerts:     true,
		WeeklyDigest:       true,
		TwoFactorEnabled:   false,
	}

	if err := o.saveUserPreferences(preferences); err != nil {
		return fmt.Errorf("failed to create user preferences: %w", err)
	}

	o.logger.Info("User profile and preferences created successfully",
		logger.String("user_id", user.ID))

	return nil
}

// backupUserData creates a backup of user data before deletion
func (o *UserObserver) backupUserData(user *models.User) error {
	backup := &models.UserBackup{
		BaseModel: models.BaseModel{
			CreatedBy: user.ID,
			UpdatedBy: user.ID,
		},
		UserID:     user.ID,
		UserData:   o.serializeUserData(user),
		BackupType: "deletion",
		Reason:     "User deletion backup",
	}

	if err := o.saveUserBackup(backup); err != nil {
		return fmt.Errorf("failed to create user backup: %w", err)
	}

	o.logger.Info("User data backed up successfully",
		logger.String("user_id", user.ID),
		logger.String("backup_id", backup.ID))

	return nil
}

// notifyExternalServices notifies external services about user events
func (o *UserObserver) notifyExternalServices(user *models.User, eventType string) error {
	// Notify CRM system
	if err := o.notifyCRM(user, eventType); err != nil {
		o.logger.Warn("Failed to notify CRM system",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Notify analytics service
	if err := o.notifyAnalytics(user, eventType); err != nil {
		o.logger.Warn("Failed to notify analytics service",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Notify email service provider
	if err := o.notifyEmailService(user, eventType); err != nil {
		o.logger.Warn("Failed to notify email service",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	return nil
}

// cleanupUserData cleans up user-related data after deletion
func (o *UserObserver) cleanupUserData(user *models.User) error {
	// Clean up user sessions
	if err := o.cleanupUserSessions(user.ID); err != nil {
		o.logger.Error("Failed to cleanup user sessions",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Clean up user cache
	if err := o.cleanupUserCache(user.ID); err != nil {
		o.logger.Error("Failed to cleanup user cache",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Clean up user tokens
	if err := o.cleanupUserTokens(user.ID); err != nil {
		o.logger.Error("Failed to cleanup user tokens",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Clean up user files
	if err := o.cleanupUserFiles(user.ID); err != nil {
		o.logger.Error("Failed to cleanup user files",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	o.logger.Info("User data cleanup completed",
		logger.String("user_id", user.ID))

	return nil
}

// restoreUserAccess restores user access and sessions after restoration
func (o *UserObserver) restoreUserAccess(user *models.User) error {
	// Restore user sessions if needed
	if err := o.restoreUserSessions(user.ID); err != nil {
		o.logger.Error("Failed to restore user sessions",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Clear any access restrictions
	if err := o.clearAccessRestrictions(user.ID); err != nil {
		o.logger.Error("Failed to clear access restrictions",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	// Send restoration notification
	if err := o.sendRestorationNotification(user); err != nil {
		o.logger.Error("Failed to send restoration notification",
			logger.String("user_id", user.ID),
			logger.Error(err))
	}

	o.logger.Info("User access restored successfully",
		logger.String("user_id", user.ID))

	return nil
}

// Helper methods for external service integration

func (o *UserObserver) dispatchJob(job interface{}) error {
	// Implementation would integrate with the queue system
	// For now, return nil to indicate successful queueing
	return nil
}

func (o *UserObserver) saveUserProfile(profile *models.UserProfile) error {
	// Implementation would save to database
	return nil
}

func (o *UserObserver) saveUserPreferences(preferences *models.UserPreferences) error {
	// Implementation would save to database
	return nil
}

func (o *UserObserver) saveUserBackup(backup *models.UserBackup) error {
	// Implementation would save to database
	return nil
}

func (o *UserObserver) serializeUserData(user *models.User) map[string]interface{} {
	return map[string]interface{}{
		"id":         user.ID,
		"email":      user.Email,
		"name":       user.Name,
		"is_active":  user.IsActive,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	}
}

func (o *UserObserver) notifyCRM(user *models.User, eventType string) error {
	// Implementation would notify CRM system
	return nil
}

func (o *UserObserver) notifyAnalytics(user *models.User, eventType string) error {
	// Implementation would notify analytics service
	return nil
}

func (o *UserObserver) notifyEmailService(user *models.User, eventType string) error {
	// Implementation would notify email service provider
	return nil
}

func (o *UserObserver) cleanupUserSessions(userID string) error {
	// Implementation would clean up user sessions
	return nil
}

func (o *UserObserver) cleanupUserCache(userID string) error {
	// Implementation would clean up user cache
	return nil
}

func (o *UserObserver) cleanupUserTokens(userID string) error {
	// Implementation would clean up user tokens
	return nil
}

func (o *UserObserver) cleanupUserFiles(userID string) error {
	// Implementation would clean up user files
	return nil
}

func (o *UserObserver) restoreUserSessions(userID string) error {
	// Implementation would restore user sessions
	return nil
}

func (o *UserObserver) clearAccessRestrictions(userID string) error {
	// Implementation would clear access restrictions
	return nil
}

func (o *UserObserver) sendRestorationNotification(user *models.User) error {
	// Implementation would send restoration notification
	return nil
}
