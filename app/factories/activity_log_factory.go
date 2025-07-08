package factories

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ActivityLogFactory provides factory methods for creating ActivityLog models
type ActivityLogFactory struct {
	count      int
	states     []string
	attributes map[string]interface{}
	sequences  map[string]func(int) interface{}
}

// NewActivityLogFactory creates a new ActivityLogFactory instance
func NewActivityLogFactory() *ActivityLogFactory {
	return &ActivityLogFactory{
		count:      1,
		states:     []string{},
		attributes: make(map[string]interface{}),
		sequences:  make(map[string]func(int) interface{}),
	}
}

// Count sets the number of models to create
func (f *ActivityLogFactory) Count(count int) *ActivityLogFactory {
	f.count = count
	return f
}

// State applies a predefined state to the factory
func (f *ActivityLogFactory) State(state string) *ActivityLogFactory {
	f.states = append(f.states, state)
	return f
}

// With sets custom attributes for the factory
func (f *ActivityLogFactory) With(attributes map[string]interface{}) *ActivityLogFactory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Sequence defines a sequence function for an attribute
func (f *ActivityLogFactory) Sequence(attribute string, fn func(int) interface{}) *ActivityLogFactory {
	f.sequences[attribute] = fn
	return f
}

// Make creates models without persisting them
func (f *ActivityLogFactory) Make() []*models.ActivityLog {
	activities := make([]*models.ActivityLog, f.count)
	for i := 0; i < f.count; i++ {
		activities[i] = f.makeOne(i + 1)
	}
	return activities
}

// MakeOne creates a single model without persisting it
func (f *ActivityLogFactory) MakeOne(index int) *models.ActivityLog {
	return f.makeOne(index)
}

// Create creates and persists models to the database
func (f *ActivityLogFactory) Create() []*models.ActivityLog {
	activities := f.Make()
	// Here you would typically save to database
	return activities
}

// CreateOne creates and persists a single model to the database
func (f *ActivityLogFactory) CreateOne() *models.ActivityLog {
	activity := f.makeOne(1)
	// Here you would typically save to database
	return activity
}

// makeOne creates a single activity log model
func (f *ActivityLogFactory) makeOne(index int) *models.ActivityLog {
	now := time.Now()

	activity := &models.ActivityLog{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			CreatedBy: f.getCreatedBy(),
			UpdatedAt: now,
			UpdatedBy: f.getCreatedBy(),
		},
		LogName:     f.getLogName(),
		Description: f.getDescription(),
		SubjectType: f.getSubjectType(),
		SubjectID:   f.getSubjectID(index),
		CauserType:  f.getCauserType(),
		CauserID:    f.getCauserID(),
		Properties:  f.getProperties(),
		Event:       f.getEvent(),
		BatchID:     f.getBatchID(),
	}

	// Apply custom attributes
	f.applyCustomAttributes(activity, index)

	// Apply states
	f.applyStates(activity)

	return activity
}

// Helper function to get random string from slice
func randomString(options []string) string {
	if len(options) == 0 {
		return ""
	}
	return options[rand.Intn(len(options))]
}

// Helper function to generate random IP address
func randomIPAddress() string {
	return fmt.Sprintf("%d.%d.%d.%d",
		rand.Intn(255), rand.Intn(255), rand.Intn(255), rand.Intn(255))
}

// Helper function to generate random user agent
func randomUserAgent() string {
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15",
		"Mozilla/5.0 (Android 11; Mobile; rv:68.0) Gecko/68.0 Firefox/88.0",
	}
	return randomString(userAgents)
}

// Default attribute generators
func (f *ActivityLogFactory) getLogName() string {
	if val, exists := f.attributes["log_name"]; exists {
		return val.(string)
	}
	logNames := []string{"default", "user", "admin", "system", "security", "billing", "content", "api"}
	return randomString(logNames)
}

func (f *ActivityLogFactory) getDescription() string {
	if val, exists := f.attributes["description"]; exists {
		return val.(string)
	}
	descriptions := []string{
		"User logged in",
		"User logged out",
		"Profile updated",
		"Password changed",
		"Account created",
		"Account deleted",
		"Settings modified",
		"File uploaded",
		"File deleted",
		"Permission granted",
		"Permission revoked",
		"Data exported",
		"System backup created",
		"Database migration completed",
		"API key generated",
	}
	return randomString(descriptions)
}

func (f *ActivityLogFactory) getSubjectType() string {
	if val, exists := f.attributes["subject_type"]; exists {
		return val.(string)
	}
	subjectTypes := []string{"User", "File", "Setting", "Notification", "Session", "Role", "Permission"}
	return randomString(subjectTypes)
}

func (f *ActivityLogFactory) getSubjectID(index int) string {
	if fn, exists := f.sequences["subject_id"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["subject_id"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *ActivityLogFactory) getCauserType() string {
	if val, exists := f.attributes["causer_type"]; exists {
		return val.(string)
	}
	// 80% chance of having a causer (user action)
	if rand.Float64() < 0.8 {
		return "User"
	}
	return "System"
}

// getCauserID returns a random user ID or empty string for system events
func (f *ActivityLogFactory) getCauserID() *string {
	// 20% chance of system event (no causer)
	if rand.Float32() < 0.2 {
		return nil
	}

	// Return a random user ID
	userIDs := []string{
		"01JGQM123456789ABCDEFGHIJ",
		"01JGQM234567890BCDEFGHIJK",
		"01JGQM345678901CDEFGHIJKL",
		"01JGQM456789012DEFGHIJKLM",
		"01JGQM567890123EFGHIJKLMN",
	}

	return helpers.StringPtr(userIDs[rand.Intn(len(userIDs))])
}

func (f *ActivityLogFactory) getProperties() map[string]interface{} {
	if val, exists := f.attributes["properties"]; exists {
		return val.(map[string]interface{})
	}
	return map[string]interface{}{
		"ip_address":  randomIPAddress(),
		"user_agent":  randomUserAgent(),
		"timestamp":   time.Now().Unix(),
		"source":      randomString([]string{"web", "mobile", "api", "cli"}),
		"environment": randomString([]string{"production", "staging", "development"}),
	}
}

func (f *ActivityLogFactory) getEvent() string {
	if val, exists := f.attributes["event"]; exists {
		return val.(string)
	}
	events := []string{"created", "updated", "deleted", "viewed", "downloaded", "uploaded", "login", "logout", "export", "import"}
	return randomString(events)
}

func (f *ActivityLogFactory) getBatchID() *string {
	if val, exists := f.attributes["batch_id"]; exists {
		if val == nil {
			return nil
		}
		batchID := val.(string)
		return &batchID
	}
	// 20% chance of being part of a batch
	if rand.Float64() < 0.2 {
		batchID := ulid.Make().String()
		return &batchID
	}
	return nil
}

func (f *ActivityLogFactory) getCreatedBy() string {
	if val, exists := f.attributes["created_by"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

// Apply custom attributes to the activity log
func (f *ActivityLogFactory) applyCustomAttributes(activity *models.ActivityLog, index int) {
	// Apply sequence functions
	for attr, fn := range f.sequences {
		switch attr {
		case "subject_id":
			activity.SubjectID = fn(index).(string)
		case "causer_id":
			if result := fn(index); result != nil {
				if str, ok := result.(string); ok {
					activity.CauserID = helpers.StringPtr(str)
				}
			} else {
				activity.CauserID = nil
			}
		}
	}

	// Apply direct attributes (these override sequences)
	for attr, value := range f.attributes {
		switch attr {
		case "log_name":
			activity.LogName = value.(string)
		case "description":
			activity.Description = value.(string)
		case "subject_type":
			activity.SubjectType = value.(string)
		case "subject_id":
			activity.SubjectID = value.(string)
		case "causer_type":
			activity.CauserType = value.(string)
		case "causer_id":
			if value == nil {
				activity.CauserID = nil
			} else if str, ok := value.(string); ok {
				activity.CauserID = helpers.StringPtr(str)
			}
		case "event":
			activity.Event = value.(string)
		}
	}
}

// Apply predefined states to the activity log
func (f *ActivityLogFactory) applyStates(activity *models.ActivityLog) {
	for _, state := range f.states {
		switch state {
		case "user_action":
			activity.LogName = "user"
			activity.CauserType = "User"
			activity.CauserID = helpers.StringPtr(ulid.Make().String())
		case "system_action":
			activity.LogName = "system"
			activity.CauserType = "System"
			activity.CauserID = nil
		case "security":
			activity.LogName = "security"
			activity.Event = randomString([]string{"login", "logout", "password_change", "2fa_enabled", "2fa_disabled"})
			activity.Description = "Security-related activity"
		case "batch":
			batchID := ulid.Make().String()
			activity.BatchID = &batchID
		case "admin":
			activity.LogName = "admin"
			activity.CauserType = "User"
			activity.Event = randomString([]string{"user_created", "user_deleted", "role_assigned", "permission_granted"})
		}
	}
}

// Predefined factory methods for common use cases

// UserAction creates a user action activity log
func (f *ActivityLogFactory) UserAction() *ActivityLogFactory {
	return f.State("user_action")
}

// SystemAction creates a system action activity log
func (f *ActivityLogFactory) SystemAction() *ActivityLogFactory {
	return f.State("system_action")
}

// Security creates a security-related activity log
func (f *ActivityLogFactory) Security() *ActivityLogFactory {
	return f.State("security")
}

// Batch creates a batch activity log
func (f *ActivityLogFactory) Batch() *ActivityLogFactory {
	return f.State("batch")
}

// Admin creates an admin activity log
func (f *ActivityLogFactory) Admin() *ActivityLogFactory {
	return f.State("admin")
}

// ForUser creates activity logs for a specific user
func (f *ActivityLogFactory) ForUser(userID string) *ActivityLogFactory {
	return f.With(map[string]interface{}{
		"causer_type": "User",
		"causer_id":   userID,
	})
}

// ForSubject creates activity logs for a specific subject
func (f *ActivityLogFactory) ForSubject(subjectType, subjectID string) *ActivityLogFactory {
	return f.With(map[string]interface{}{
		"subject_type": subjectType,
		"subject_id":   subjectID,
	})
}

// WithEvent creates activity logs with specific event
func (f *ActivityLogFactory) WithEvent(event string) *ActivityLogFactory {
	return f.With(map[string]interface{}{"event": event})
}

// WithLogName creates activity logs with specific log name
func (f *ActivityLogFactory) WithLogName(logName string) *ActivityLogFactory {
	return f.With(map[string]interface{}{"log_name": logName})
}

// WithBatch creates activity logs with specific batch ID
func (f *ActivityLogFactory) WithBatch(batchID string) *ActivityLogFactory {
	return f.With(map[string]interface{}{"batch_id": batchID})
}

// WithCauserID sets the causer ID using a sequence function
func (f *ActivityLogFactory) WithCauserID(fn func(int) interface{}) *ActivityLogFactory {
	f.sequences["causer_id"] = fn
	return f
}

// WithCauserIDValue sets a specific causer ID value
func (f *ActivityLogFactory) WithCauserIDValue(value interface{}) *ActivityLogFactory {
	f.attributes["causer_id"] = value
	return f
}

// WithRandomCauserID sets a random causer ID
func (f *ActivityLogFactory) WithRandomCauserID() *ActivityLogFactory {
	f.sequences["causer_id"] = func(index int) interface{} {
		return ulid.Make().String()
	}
	return f
}

// WithNoCauser sets causer to nil (system event)
func (f *ActivityLogFactory) WithNoCauser() *ActivityLogFactory {
	f.attributes["causer_id"] = nil
	return f
}
