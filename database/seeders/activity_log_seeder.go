package seeders

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ActivityLogSeeder handles seeding of activity logs
type ActivityLogSeeder struct {
	logger logger.Logger
}

// NewActivityLogSeeder creates a new activity log seeder
func NewActivityLogSeeder(logger logger.Logger) *ActivityLogSeeder {
	return &ActivityLogSeeder{
		logger: logger,
	}
}

// Run executes the activity log seeder
func (als *ActivityLogSeeder) Run(db *gorm.DB) error {
	als.logger.Info("Starting activity log seeding...")

	// Get admin user for activity logs
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		als.logger.Info("Admin user not found, skipping activity log seeding")
		return nil
	}

	// Get default tenant
	var defaultTenant models.Tenant
	if err := db.Where("slug = ?", "default").First(&defaultTenant).Error; err != nil {
		als.logger.Info("Default tenant not found, skipping activity log seeding")
		return nil
	}

	// Create sample activity logs
	activities := []models.ActivityLog{
		{
			LogName:     "system_events",
			Description: "System started successfully",
			SubjectType: "System",
			SubjectID:   "application",
			CauserType:  "System",
			CauserID:    "",
			Event:       "system_start",
			Properties: models.JSON{
				"version":     "1.0.0",
				"environment": "development",
				"start_time":  time.Now().Format(time.RFC3339),
				"pid":         12345,
				"hostname":    "localhost",
			},
		},
		{
			LogName:     "user_management",
			Description: "Admin user logged in",
			SubjectType: "User",
			SubjectID:   adminUser.ID,
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "login",
			Properties: models.JSON{
				"ip_address": "127.0.0.1",
				"user_agent": "Mozilla/5.0 (GoLaravel/1.0.0)",
				"method":     "password",
				"session_id": ulid.Make().String(),
				"timestamp":  time.Now().Format(time.RFC3339),
			},
		},
		{
			LogName:     "user_management",
			Description: "User profile updated",
			SubjectType: "User",
			SubjectID:   adminUser.ID,
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "updated",
			Properties: models.JSON{
				"old": map[string]interface{}{
					"name":       "Administrator",
					"updated_at": time.Now().Add(-1 * time.Hour).Format(time.RFC3339),
				},
				"attributes": map[string]interface{}{
					"name":       "System Administrator",
					"updated_at": time.Now().Format(time.RFC3339),
				},
				"changes": map[string]interface{}{
					"name": map[string]interface{}{
						"old": "Administrator",
						"new": "System Administrator",
					},
				},
			},
		},
		{
			LogName:     "tenant_management",
			Description: "Default tenant created",
			SubjectType: "Tenant",
			SubjectID:   defaultTenant.ID,
			CauserType:  "System",
			CauserID:    "",
			Event:       "created",
			Properties: models.JSON{
				"attributes": map[string]interface{}{
					"name":       defaultTenant.Name,
					"slug":       defaultTenant.Slug,
					"domain":     defaultTenant.Domain,
					"is_active":  defaultTenant.IsActive,
					"created_at": time.Now().Format(time.RFC3339),
				},
				"tenant_plan": "basic",
				"setup_step":  "initial_creation",
			},
		},
		{
			LogName:     "authentication",
			Description: "OAuth client created",
			SubjectType: "OAuthClient",
			SubjectID:   ulid.Make().String(),
			CauserType:  "System",
			CauserID:    "",
			Event:       "created",
			Properties: models.JSON{
				"client_name": "GoLaravel Web App",
				"client_type": "web_application",
				"scopes":      []string{"read", "write"},
				"created_at":  time.Now().Format(time.RFC3339),
			},
		},
		{
			LogName:     "data_changes",
			Description: "Database seeding completed",
			SubjectType: "System",
			SubjectID:   "database",
			CauserType:  "System",
			CauserID:    "",
			Event:       "seeding_completed",
			Properties: models.JSON{
				"tables_seeded": []string{
					"users", "roles", "permissions", "tenants",
					"oauth_clients", "notifications", "activity_logs",
				},
				"duration":      "45 seconds",
				"records_count": 150,
				"seeders_run": []string{
					"RolePermissionSeeder", "TenantSeeder", "UserSeeder",
					"OAuthSeeder", "NotificationSeeder", "ActivityLogSeeder",
				},
			},
		},
		{
			LogName:     "security_events",
			Description: "Failed login attempt",
			SubjectType: "User",
			SubjectID:   adminUser.ID,
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "login_failed",
			Properties: models.JSON{
				"ip_address":     "192.168.1.100",
				"user_agent":     "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
				"failure_reason": "invalid_password",
				"attempt_count":  1,
				"timestamp":      time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
			},
		},
		{
			LogName:     "api_usage",
			Description: "API endpoint accessed",
			SubjectType: "APIEndpoint",
			SubjectID:   "/api/v1/users",
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "api_request",
			Properties: models.JSON{
				"method":        "GET",
				"endpoint":      "/api/v1/users",
				"status_code":   200,
				"response_time": "120ms",
				"ip_address":    "127.0.0.1",
				"user_agent":    "PostmanRuntime/7.28.0",
				"request_id":    ulid.Make().String(),
			},
		},
		{
			LogName:     "notifications",
			Description: "Welcome notification sent",
			SubjectType: "Notification",
			SubjectID:   ulid.Make().String(),
			CauserType:  "System",
			CauserID:    "",
			Event:       "notification_sent",
			Properties: models.JSON{
				"recipient":         adminUser.Email,
				"notification_type": "welcome",
				"channel":           "email",
				"template":          "welcome_email",
				"delivery_status":   "sent",
				"sent_at":           time.Now().Format(time.RFC3339),
			},
		},
		{
			LogName:     "file_operations",
			Description: "File uploaded",
			SubjectType: "File",
			SubjectID:   ulid.Make().String(),
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "file_uploaded",
			Properties: models.JSON{
				"filename":     "avatar.jpg",
				"file_size":    "245KB",
				"mime_type":    "image/jpeg",
				"storage_path": "/uploads/avatars/",
				"uploaded_at":  time.Now().Format(time.RFC3339),
			},
		},
	}

	for _, activity := range activities {
		var existingActivity models.ActivityLog
		err := db.Where("description = ? AND subject_id = ?", activity.Description, activity.SubjectID).First(&existingActivity).Error
		if err == nil {
			continue // Activity already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing activity log: %w", err)
		}

		activity.ID = ulid.Make().String()
		activity.CreatedBy = adminUser.ID
		activity.UpdatedBy = adminUser.ID

		if err := db.Create(&activity).Error; err != nil {
			return fmt.Errorf("failed to create activity log: %w", err)
		}

		als.logger.Info("Activity log created successfully", logger.String("description", activity.Description))
	}

	als.logger.Info("Activity log seeding completed successfully")
	return nil
}
