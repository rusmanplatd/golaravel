package observers

import (
	"fmt"
	"log"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// Observer interface defines the contract for model observers
type Observer interface {
	BeforeCreate(tx *gorm.DB, model interface{}) error
	AfterCreate(tx *gorm.DB, model interface{}) error
	BeforeUpdate(tx *gorm.DB, model interface{}) error
	AfterUpdate(tx *gorm.DB, model interface{}) error
	BeforeDelete(tx *gorm.DB, model interface{}) error
	AfterDelete(tx *gorm.DB, model interface{}) error
}

// BaseObserver provides common functionality for all observers
type BaseObserver struct {
	db *gorm.DB
}

// NewBaseObserver creates a new base observer
func NewBaseObserver(db *gorm.DB) *BaseObserver {
	return &BaseObserver{db: db}
}

// LogActivity logs an activity to the database
func (o *BaseObserver) LogActivity(subject interface{}, event string, description string, properties map[string]interface{}) {
	o.LogActivityWithCauser(subject, nil, event, description, properties)
}

// LogActivityWithCauser logs an activity with a specific causer
func (o *BaseObserver) LogActivityWithCauser(subject interface{}, causer interface{}, event string, description string, properties map[string]interface{}) {
	activity := &models.ActivityLog{
		LogName:     o.getLogName(subject),
		Description: description,
		Event:       event,
		Properties:  properties,
	}

	// Set subject information
	if subject != nil {
		activity.SubjectType = o.getModelType(subject)
		activity.SubjectID = o.getModelID(subject)
	}

	// Set causer information
	if causer != nil {
		activity.CauserType = o.getModelType(causer)
		causerID := o.getModelID(causer)
		if causerID != "" {
			activity.CauserID = helpers.StringPtr(causerID)
		}
	}

	// Generate ULID and timestamps
	activity.ID = ulid.Make().String()
	activity.CreatedAt = time.Now()
	activity.UpdatedAt = time.Now()

	// Save to database in a goroutine
	go func() {
		if err := o.db.Create(activity).Error; err != nil {
			log.Printf("Failed to log activity: %v", err)
		}
	}()
}

// LogBatchActivity logs multiple activities with the same batch ID
func (o *BaseObserver) LogBatchActivity(activities []ActivityData) {
	batchID := ulid.Make().String()

	for _, activityData := range activities {
		activity := &models.ActivityLog{
			LogName:     o.getLogName(activityData.Subject),
			Description: activityData.Description,
			Event:       activityData.Event,
			Properties:  activityData.Properties,
			BatchID:     &batchID,
		}

		// Set subject information
		if activityData.Subject != nil {
			activity.SubjectType = o.getModelType(activityData.Subject)
			activity.SubjectID = o.getModelID(activityData.Subject)
		}

		// Set causer information
		if activityData.Causer != nil {
			activity.CauserType = o.getModelType(activityData.Causer)
			causerID := o.getModelID(activityData.Causer)
			if causerID != "" {
				activity.CauserID = helpers.StringPtr(causerID)
			}
		}

		// Generate ULID and timestamps
		activity.ID = ulid.Make().String()
		activity.CreatedAt = time.Now()
		activity.UpdatedAt = time.Now()

		// Save to database
		go func(act *models.ActivityLog) {
			if err := o.db.Create(act).Error; err != nil {
				log.Printf("Failed to log batch activity: %v", err)
			}
		}(activity)
	}
}

// GetModelChanges compares two models and returns the changes
func (o *BaseObserver) GetModelChanges(original, updated interface{}) map[string]interface{} {
	// This would need to be implemented using reflection
	// For now, return empty map
	return make(map[string]interface{})
}

// Helper methods

// getLogName returns the log name based on the model type
func (o *BaseObserver) getLogName(model interface{}) string {
	switch model.(type) {
	case *models.User:
		return "user"
	case *models.Role:
		return "role"
	case *models.Permission:
		return "permission"
	case *models.Notification:
		return "notification"
	case *models.File:
		return "file"
	case *models.Setting:
		return "setting"
	case *models.ActivityLog:
		return "activity"
	default:
		return "default"
	}
}

// getModelType returns the model type name
func (o *BaseObserver) getModelType(model interface{}) string {
	switch model.(type) {
	case *models.User:
		return "User"
	case *models.Role:
		return "Role"
	case *models.Permission:
		return "Permission"
	case *models.Notification:
		return "Notification"
	case *models.File:
		return "File"
	case *models.Setting:
		return "Setting"
	case *models.ActivityLog:
		return "ActivityLog"
	default:
		return "Unknown"
	}
}

// getModelID returns the model ID
func (o *BaseObserver) getModelID(model interface{}) string {
	switch m := model.(type) {
	case *models.User:
		return m.ID
	case *models.Role:
		return m.ID
	case *models.Permission:
		return m.ID
	case *models.Notification:
		return m.ID
	case *models.File:
		return m.ID
	case *models.Setting:
		return m.ID
	case *models.ActivityLog:
		return m.ID
	default:
		return ""
	}
}

// ActivityData represents data for batch activity logging
type ActivityData struct {
	Subject     interface{}
	Causer      interface{}
	Event       string
	Description string
	Properties  map[string]interface{}
}

// ObserverManager manages all observers
type ObserverManager struct {
	db        *gorm.DB
	observers map[string]Observer
}

// NewObserverManager creates a new observer manager
func NewObserverManager(db *gorm.DB) *ObserverManager {
	return &ObserverManager{
		db:        db,
		observers: make(map[string]Observer),
	}
}

// Register registers an observer for a model
func (om *ObserverManager) Register(modelName string, observer Observer) {
	om.observers[modelName] = observer
}

// GetObserver returns an observer for a model
func (om *ObserverManager) GetObserver(modelName string) (Observer, bool) {
	observer, exists := om.observers[modelName]
	return observer, exists
}

// RegisterAll registers all default observers
func (om *ObserverManager) RegisterAll() {
	om.Register("User", NewUserObserver(om.db))
	om.Register("Role", NewRoleObserver(om.db))
	om.Register("Permission", NewPermissionObserver(om.db))
	om.Register("Notification", NewNotificationObserver(om.db))
	om.Register("File", NewFileObserver(om.db))
	om.Register("Setting", NewSettingObserver(om.db))
}

// TriggerBeforeCreate triggers before create hooks
func (om *ObserverManager) TriggerBeforeCreate(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.BeforeCreate(tx, model)
	}
	return nil
}

// TriggerAfterCreate triggers after create hooks
func (om *ObserverManager) TriggerAfterCreate(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.AfterCreate(tx, model)
	}
	return nil
}

// TriggerBeforeUpdate triggers before update hooks
func (om *ObserverManager) TriggerBeforeUpdate(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.BeforeUpdate(tx, model)
	}
	return nil
}

// TriggerAfterUpdate triggers after update hooks
func (om *ObserverManager) TriggerAfterUpdate(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.AfterUpdate(tx, model)
	}
	return nil
}

// TriggerBeforeDelete triggers before delete hooks
func (om *ObserverManager) TriggerBeforeDelete(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.BeforeDelete(tx, model)
	}
	return nil
}

// TriggerAfterDelete triggers after delete hooks
func (om *ObserverManager) TriggerAfterDelete(tx *gorm.DB, modelName string, model interface{}) error {
	if observer, exists := om.GetObserver(modelName); exists {
		return observer.AfterDelete(tx, model)
	}
	return nil
}

// SecurityObserver provides security-related observation functionality
type SecurityObserver struct {
	*BaseObserver
}

// NewSecurityObserver creates a new security observer
func NewSecurityObserver(db *gorm.DB) *SecurityObserver {
	return &SecurityObserver{
		BaseObserver: NewBaseObserver(db),
	}
}

// LogSecurityEvent logs a security-related event
func (so *SecurityObserver) LogSecurityEvent(event string, description string, properties map[string]interface{}) {
	activity := &models.ActivityLog{
		LogName:     "security",
		Description: description,
		Event:       event,
		Properties:  properties,
		SubjectType: "System",
		SubjectID:   "system",
	}

	// Generate ULID and timestamps
	activity.ID = ulid.Make().String()
	activity.CreatedAt = time.Now()
	activity.UpdatedAt = time.Now()

	// Save to database
	go func() {
		if err := so.db.Create(activity).Error; err != nil {
			log.Printf("Failed to log security event: %v", err)
		}
	}()
}

// LogFailedLogin logs a failed login attempt
func (so *SecurityObserver) LogFailedLogin(email, ipAddress, userAgent string) {
	so.LogSecurityEvent("login_failed", fmt.Sprintf("Failed login attempt for email: %s", email), map[string]interface{}{
		"email":      email,
		"ip_address": ipAddress,
		"user_agent": userAgent,
		"timestamp":  time.Now(),
	})
}

// LogSuspiciousActivity logs suspicious activity
func (so *SecurityObserver) LogSuspiciousActivity(userID, event, description string, properties map[string]interface{}) {
	if properties == nil {
		properties = make(map[string]interface{})
	}
	properties["user_id"] = userID
	properties["severity"] = "high"

	so.LogSecurityEvent("suspicious_activity", description, properties)
}

// LogPasswordChange logs a password change event
func (so *SecurityObserver) LogPasswordChange(userID, email string) {
	so.LogSecurityEvent("password_changed", fmt.Sprintf("Password changed for user: %s", email), map[string]interface{}{
		"user_id": userID,
		"email":   email,
	})
}

// LogAccountLockout logs an account lockout event
func (so *SecurityObserver) LogAccountLockout(userID, email, reason string) {
	so.LogSecurityEvent("account_locked", fmt.Sprintf("Account locked for user: %s", email), map[string]interface{}{
		"user_id": userID,
		"email":   email,
		"reason":  reason,
	})
}

// LogPermissionChange logs a permission change event
func (so *SecurityObserver) LogPermissionChange(userID, email, action, permission string) {
	so.LogSecurityEvent("permission_changed", fmt.Sprintf("Permission %s %s for user: %s", permission, action, email), map[string]interface{}{
		"user_id":    userID,
		"email":      email,
		"action":     action,
		"permission": permission,
	})
}

// LogRoleChange logs a role change event
func (so *SecurityObserver) LogRoleChange(userID, email, action, role string) {
	so.LogSecurityEvent("role_changed", fmt.Sprintf("Role %s %s for user: %s", role, action, email), map[string]interface{}{
		"user_id": userID,
		"email":   email,
		"action":  action,
		"role":    role,
	})
}
