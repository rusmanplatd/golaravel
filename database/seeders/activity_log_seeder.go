package seeders

import (
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ActivityLogSeeder seeds sample activity log data
type ActivityLogSeeder struct {
	*BaseSeeder
}

// NewActivityLogSeeder creates a new activity log seeder
func NewActivityLogSeeder(log logger.Logger) *ActivityLogSeeder {
	return &ActivityLogSeeder{
		BaseSeeder: NewBaseSeeder("ActivityLogSeeder", log),
	}
}

// Run executes the activity log seeder
func (s *ActivityLogSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting activity log seeding...")

	// Check if activity logs already exist
	var logCount int64
	db.Model(&models.ActivityLog{}).Count(&logCount)
	if logCount > 0 {
		s.LogInfo("Activity logs already exist, skipping creation", logger.Int64("count", logCount))
		return nil
	}

	// Get sample users for activity logs
	var users []models.User
	if err := db.Limit(5).Find(&users).Error; err != nil {
		s.LogWarning("No users found, skipping activity log creation")
		return nil
	}

	if len(users) == 0 {
		s.LogWarning("No users found, skipping activity log creation")
		return nil
	}

	// Get admin user for created_by field
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		adminUser = users[0] // Use first user as fallback
	}

	// Create sample activity logs
	if err := s.seedUserActivityLogs(db, users, adminUser); err != nil {
		return err
	}

	if err := s.seedSystemActivityLogs(db, adminUser); err != nil {
		return err
	}

	if err := s.seedAuthActivityLogs(db, users, adminUser); err != nil {
		return err
	}

	s.LogInfo("Activity log seeding completed successfully")
	return nil
}

// Rollback removes seeded activity logs
func (s *ActivityLogSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back activity log seeder...")

	// Remove activity logs created by this seeder
	logNames := []string{
		"user_management",
		"system_events",
		"authentication",
		"data_changes",
		"security_events",
	}

	for _, logName := range logNames {
		if err := db.Where("log_name = ?", logName).Delete(&models.ActivityLog{}).Error; err != nil {
			s.LogError("Failed to remove activity logs", logger.ErrorField(err), logger.String("log_name", logName))
		}
	}

	s.LogInfo("Activity log seeder rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *ActivityLogSeeder) GetDependencies() []string {
	return []string{"UserSeeder", "TenantSeeder", "RolePermissionSeeder"}
}

// seedUserActivityLogs creates user-related activity logs
func (s *ActivityLogSeeder) seedUserActivityLogs(db *gorm.DB, users []models.User, adminUser models.User) error {
	userActivities := []map[string]interface{}{
		{
			"LogName":     "user_management",
			"Description": "User profile updated",
			"SubjectType": "User",
			"SubjectID":   users[0].ID,
			"CauserType":  "User",
			"CauserID":    users[0].ID,
			"Event":       "updated",
			"Properties": map[string]interface{}{
				"old": map[string]interface{}{
					"name": "Old Name",
				},
				"new": map[string]interface{}{
					"name": users[0].Name,
				},
				"ip_address": "192.168.1.100",
				"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			},
		},
		{
			"LogName":     "user_management",
			"Description": "User password changed",
			"SubjectType": "User",
			"SubjectID":   users[1].ID,
			"CauserType":  "User",
			"CauserID":    users[1].ID,
			"Event":       "password_changed",
			"Properties": map[string]interface{}{
				"ip_address": "192.168.1.101",
				"user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				"method":     "self_service",
			},
		},
		{
			"LogName":     "user_management",
			"Description": "User role assigned",
			"SubjectType": "User",
			"SubjectID":   users[2].ID,
			"CauserType":  "User",
			"CauserID":    adminUser.ID,
			"Event":       "role_assigned",
			"Properties": map[string]interface{}{
				"role_name":  "manager",
				"reason":     "Promotion to management position",
				"ip_address": "192.168.1.102",
			},
		},
		{
			"LogName":     "data_changes",
			"Description": "User avatar uploaded",
			"SubjectType": "User",
			"SubjectID":   users[0].ID,
			"CauserType":  "User",
			"CauserID":    users[0].ID,
			"Event":       "avatar_uploaded",
			"Properties": map[string]interface{}{
				"file_name": "avatar.jpg",
				"file_size": 245760,
				"mime_type": "image/jpeg",
			},
		},
	}

	for _, activityData := range userActivities {
		activity := &models.ActivityLog{
			LogName:     activityData["LogName"].(string),
			Description: activityData["Description"].(string),
			SubjectType: activityData["SubjectType"].(string),
			SubjectID:   activityData["SubjectID"].(string),
			CauserType:  activityData["CauserType"].(string),
			CauserID:    activityData["CauserID"].(string),
			Event:       activityData["Event"].(string),
			Properties:  activityData["Properties"].(map[string]interface{}),
		}
		activity.CreatedBy = adminUser.ID
		activity.UpdatedBy = adminUser.ID

		if err := db.Create(activity).Error; err != nil {
			s.LogError("Failed to create user activity log", logger.ErrorField(err))
			return err
		}

		s.LogInfo("User activity log created", logger.String("description", activity.Description))
	}

	return nil
}

// seedSystemActivityLogs creates system-related activity logs
func (s *ActivityLogSeeder) seedSystemActivityLogs(db *gorm.DB, adminUser models.User) error {
	systemActivities := []map[string]interface{}{
		{
			"LogName":     "system_events",
			"Description": "System maintenance started",
			"SubjectType": "System",
			"SubjectID":   "maintenance",
			"CauserType":  "User",
			"CauserID":    adminUser.ID,
			"Event":       "maintenance_started",
			"Properties": map[string]interface{}{
				"maintenance_type":   "database_optimization",
				"estimated_duration": "30 minutes",
				"affected_services":  []string{"api", "web", "background_jobs"},
			},
		},
		{
			"LogName":     "system_events",
			"Description": "System configuration updated",
			"SubjectType": "System",
			"SubjectID":   "config",
			"CauserType":  "User",
			"CauserID":    adminUser.ID,
			"Event":       "config_updated",
			"Properties": map[string]interface{}{
				"config_key": "app.max_upload_size",
				"old_value":  "10MB",
				"new_value":  "50MB",
				"reason":     "Increased file upload limits for user requests",
			},
		},
		{
			"LogName":     "system_events",
			"Description": "Database backup completed",
			"SubjectType": "System",
			"SubjectID":   "backup",
			"CauserType":  "System",
			"CauserID":    "scheduler",
			"Event":       "backup_completed",
			"Properties": map[string]interface{}{
				"backup_type": "full",
				"backup_size": "2.5GB",
				"duration":    "15 minutes",
				"location":    "s3://backups/daily/2024-01-15.sql.gz",
			},
		},
	}

	for _, activityData := range systemActivities {
		activity := &models.ActivityLog{
			LogName:     activityData["LogName"].(string),
			Description: activityData["Description"].(string),
			SubjectType: activityData["SubjectType"].(string),
			SubjectID:   activityData["SubjectID"].(string),
			CauserType:  activityData["CauserType"].(string),
			Event:       activityData["Event"].(string),
			Properties:  activityData["Properties"].(map[string]interface{}),
		}

		// Handle special case for system causer
		if activityData["CauserID"] == "scheduler" {
			activity.CauserID = ""
		} else {
			activity.CauserID = activityData["CauserID"].(string)
		}

		activity.CreatedBy = adminUser.ID
		activity.UpdatedBy = adminUser.ID

		if err := db.Create(activity).Error; err != nil {
			s.LogError("Failed to create system activity log", logger.ErrorField(err))
			return err
		}

		s.LogInfo("System activity log created", logger.String("description", activity.Description))
	}

	return nil
}

// seedAuthActivityLogs creates authentication-related activity logs
func (s *ActivityLogSeeder) seedAuthActivityLogs(db *gorm.DB, users []models.User, adminUser models.User) error {
	authActivities := []map[string]interface{}{
		{
			"LogName":     "authentication",
			"Description": "User login successful",
			"SubjectType": "User",
			"SubjectID":   users[0].ID,
			"CauserType":  "User",
			"CauserID":    users[0].ID,
			"Event":       "login",
			"Properties": map[string]interface{}{
				"ip_address": "192.168.1.100",
				"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
				"location":   "New York, NY, US",
				"method":     "password",
			},
		},
		{
			"LogName":     "authentication",
			"Description": "Failed login attempt",
			"SubjectType": "User",
			"SubjectID":   users[1].ID,
			"CauserType":  "User",
			"CauserID":    users[1].ID,
			"Event":       "login_failed",
			"Properties": map[string]interface{}{
				"ip_address": "192.168.1.200",
				"user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				"reason":     "invalid_password",
				"attempts":   3,
			},
		},
		{
			"LogName":     "security_events",
			"Description": "Account locked due to suspicious activity",
			"SubjectType": "User",
			"SubjectID":   users[2].ID,
			"CauserType":  "System",
			"CauserID":    "",
			"Event":       "account_locked",
			"Properties": map[string]interface{}{
				"reason":        "multiple_failed_attempts",
				"failed_count":  5,
				"ip_addresses":  []string{"192.168.1.200", "10.0.0.50", "172.16.0.10"},
				"lock_duration": "30 minutes",
			},
		},
		{
			"LogName":     "authentication",
			"Description": "User logout",
			"SubjectType": "User",
			"SubjectID":   users[0].ID,
			"CauserType":  "User",
			"CauserID":    users[0].ID,
			"Event":       "logout",
			"Properties": map[string]interface{}{
				"session_duration": "2 hours 15 minutes",
				"ip_address":       "192.168.1.100",
				"logout_type":      "manual",
			},
		},
	}

	for _, activityData := range authActivities {
		activity := &models.ActivityLog{
			LogName:     activityData["LogName"].(string),
			Description: activityData["Description"].(string),
			SubjectType: activityData["SubjectType"].(string),
			SubjectID:   activityData["SubjectID"].(string),
			CauserType:  activityData["CauserType"].(string),
			Event:       activityData["Event"].(string),
			Properties:  activityData["Properties"].(map[string]interface{}),
		}

		// Handle empty causer ID for system events
		if activityData["CauserID"] != "" {
			activity.CauserID = activityData["CauserID"].(string)
		}

		activity.CreatedBy = adminUser.ID
		activity.UpdatedBy = adminUser.ID

		// Vary the creation times to make it more realistic
		createdAt := time.Now().Add(-time.Duration(len(authActivities)) * time.Hour)
		activity.CreatedAt = createdAt

		if err := db.Create(activity).Error; err != nil {
			s.LogError("Failed to create auth activity log", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Auth activity log created", logger.String("description", activity.Description))
	}

	return nil
}
