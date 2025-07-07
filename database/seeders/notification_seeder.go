package seeders

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// NotificationSeeder seeds notification templates, preferences, and sample data
type NotificationSeeder struct {
	*BaseSeeder
}

// NewNotificationSeeder creates a new notification seeder
func NewNotificationSeeder(log logger.Logger) *NotificationSeeder {
	return &NotificationSeeder{
		BaseSeeder: NewBaseSeeder("NotificationSeeder", log),
	}
}

// Run executes the notification seeder
func (s *NotificationSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting notification seeding...")

	// Create notification templates
	if err := s.seedNotificationTemplates(db); err != nil {
		return err
	}

	// Create notification preferences
	if err := s.seedNotificationPreferences(db); err != nil {
		return err
	}

	// Create sample notifications
	if err := s.seedSampleNotifications(db); err != nil {
		return err
	}

	s.LogInfo("Notification seeding completed successfully")
	return nil
}

// Rollback removes seeded notification data
func (s *NotificationSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back notification seeder...")

	// Remove notification deliveries first (due to foreign key constraints)
	if err := db.Where("1=1").Delete(&models.NotificationDelivery{}).Error; err != nil {
		s.LogError("Failed to remove notification deliveries", logger.ErrorField(err))
	}

	// Remove notifications
	if err := db.Where("1=1").Delete(&models.Notification{}).Error; err != nil {
		s.LogError("Failed to remove notifications", logger.ErrorField(err))
	}

	// Remove notification preferences
	if err := db.Where("1=1").Delete(&models.NotificationPreference{}).Error; err != nil {
		s.LogError("Failed to remove notification preferences", logger.ErrorField(err))
	}

	// Remove notification templates
	templateNames := []string{
		"welcome_user",
		"password_reset",
		"email_verification",
		"order_created",
		"payment_received",
		"account_locked",
		"role_changed",
		"system_maintenance",
	}

	for _, name := range templateNames {
		if err := db.Where("name = ?", name).Delete(&models.NotificationTemplate{}).Error; err != nil {
			s.LogError("Failed to remove notification template", logger.ErrorField(err), logger.String("name", name))
		}
	}

	s.LogInfo("Notification seeder rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *NotificationSeeder) GetDependencies() []string {
	return []string{"UserSeeder"}
}

// seedNotificationTemplates creates notification templates
func (s *NotificationSeeder) seedNotificationTemplates(db *gorm.DB) error {
	// Get admin user for created_by field
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		s.LogWarning("Admin user not found, using system user")
		adminUser.ID = "01HQZXYZ1234567890ABCDEFGH" // System user ID
	}

	templateData := []map[string]interface{}{
		{
			"Name":       "welcome_email",
			"Title":      "Welcome to {{.AppName}}!",
			"Message":    "Hello {{.UserName}}, welcome to our platform. We're excited to have you on board!",
			"Type":       "info",
			"Channel":    "email",
			"ActionURL":  "/dashboard",
			"ActionText": "Get Started",
			"IconURL":    "/icons/welcome.png",
			"Priority":   5,
			"Variables":  map[string]interface{}{"AppName": "string", "UserName": "string"},
			"IsActive":   true,
		},
		{
			"Name":       "password_reset",
			"Title":      "Password Reset Request",
			"Message":    "You requested a password reset. Click the link below to reset your password.",
			"Type":       "warning",
			"Channel":    "email",
			"ActionURL":  "/reset-password",
			"ActionText": "Reset Password",
			"IconURL":    "/icons/security.png",
			"Priority":   8,
			"Variables":  map[string]interface{}{"ResetToken": "string", "ExpiresAt": "datetime"},
			"IsActive":   true,
		},
		{
			"Name":       "email_verification",
			"Title":      "Verify Your Email",
			"Message":    "Please verify your email address by clicking the link below.",
			"Type":       "info",
			"Channel":    "email",
			"ActionURL":  "/verify-email",
			"ActionText": "Verify Email",
			"IconURL":    "/icons/verify.png",
			"Priority":   7,
			"Variables":  map[string]interface{}{"VerificationToken": "string", "UserEmail": "string"},
			"IsActive":   true,
		},
		{
			"Name":       "order_confirmation",
			"Title":      "Order Confirmed",
			"Message":    "Your order #{{.OrderNumber}} has been confirmed and is being processed.",
			"Type":       "success",
			"Channel":    "email",
			"ActionURL":  "/orders/{{.OrderID}}",
			"ActionText": "View Order",
			"IconURL":    "/icons/order.png",
			"Priority":   6,
			"Variables":  map[string]interface{}{"OrderNumber": "string", "OrderID": "string", "TotalAmount": "decimal"},
			"IsActive":   true,
		},
		{
			"Name":       "payment_failed",
			"Title":      "Payment Failed",
			"Message":    "Your payment for order #{{.OrderNumber}} could not be processed. Please try again.",
			"Type":       "error",
			"Channel":    "email",
			"ActionURL":  "/orders/{{.OrderID}}/payment",
			"ActionText": "Retry Payment",
			"IconURL":    "/icons/payment-failed.png",
			"Priority":   9,
			"Variables":  map[string]interface{}{"OrderNumber": "string", "OrderID": "string", "FailureReason": "string"},
			"IsActive":   true,
		},
		{
			"Name":       "security_alert",
			"Title":      "Security Alert",
			"Message":    "A new login to your account was detected from {{.Location}}. If this wasn't you, please secure your account.",
			"Type":       "warning",
			"Channel":    "email",
			"ActionURL":  "/security",
			"ActionText": "Review Security",
			"IconURL":    "/icons/security-alert.png",
			"Priority":   10,
			"Variables":  map[string]interface{}{"Location": "string", "IPAddress": "string", "Timestamp": "datetime"},
			"IsActive":   true,
		},
		{
			"Name":       "weekly_digest",
			"Title":      "Your Weekly Summary",
			"Message":    "Here's what happened in your account this week.",
			"Type":       "info",
			"Channel":    "email",
			"ActionURL":  "/dashboard",
			"ActionText": "View Dashboard",
			"IconURL":    "/icons/digest.png",
			"Priority":   3,
			"Variables":  map[string]interface{}{"WeekStart": "date", "WeekEnd": "date", "ActivityCount": "integer"},
			"IsActive":   true,
		},
		{
			"Name":       "system_maintenance",
			"Title":      "Scheduled Maintenance",
			"Message":    "We'll be performing scheduled maintenance on {{.MaintenanceDate}}. The system will be unavailable during this time.",
			"Type":       "warning",
			"Channel":    "system",
			"ActionURL":  "/status",
			"ActionText": "View Status",
			"IconURL":    "/icons/maintenance.png",
			"Priority":   8,
			"Variables":  map[string]interface{}{"MaintenanceDate": "datetime", "Duration": "string"},
			"IsActive":   true,
		},
	}

	for _, templateData := range templateData {
		var existingTemplate models.NotificationTemplate
		err := db.Where("name = ?", templateData["Name"]).First(&existingTemplate).Error
		if err == nil {
			s.LogInfo("Notification template already exists", logger.String("name", templateData["Name"].(string)))
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.LogError("Failed to check for existing notification template", logger.ErrorField(err))
			return err
		}

		template := &models.NotificationTemplate{
			Name:       templateData["Name"].(string),
			Title:      templateData["Title"].(string),
			Message:    templateData["Message"].(string),
			Type:       models.NotificationType(templateData["Type"].(string)),
			Channel:    templateData["Channel"].(string),
			ActionURL:  templateData["ActionURL"].(string),
			ActionText: templateData["ActionText"].(string),
			IconURL:    templateData["IconURL"].(string),
			Priority:   templateData["Priority"].(int),
			Variables:  templateData["Variables"].(map[string]interface{}),
			IsActive:   templateData["IsActive"].(bool),
		}
		template.CreatedBy = adminUser.ID
		template.UpdatedBy = adminUser.ID

		if err := db.Create(template).Error; err != nil {
			s.LogError("Failed to create notification template", logger.ErrorField(err), logger.String("name", template.Name))
			return err
		}

		s.LogInfo("Notification template created", logger.String("name", template.Name), logger.String("id", template.ID))
	}

	return nil
}

// seedNotificationPreferences creates notification preferences for users
func (s *NotificationSeeder) seedNotificationPreferences(db *gorm.DB) error {
	// Get sample users
	var users []models.User
	if err := db.Limit(5).Find(&users).Error; err != nil {
		s.LogWarning("No users found, skipping notification preferences creation")
		return nil
	}

	channels := []string{"email", "push", "sms", "slack"}

	for _, user := range users {
		for _, channel := range channels {
			var existingPref models.NotificationPreference
			err := db.Where("user_id = ? AND channel = ?", user.ID, channel).First(&existingPref).Error
			if err == nil {
				continue // Preference already exists
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				s.LogError("Failed to check for existing notification preference", logger.ErrorField(err))
				return err
			}

			// Create different preferences for different users/channels
			emailEnabled := true
			pushEnabled := true
			browserEnabled := true
			slackEnabled := false

			// Vary preferences based on channel
			if channel == "sms" {
				emailEnabled = false
				pushEnabled = true
			} else if channel == "slack" {
				slackEnabled = true
				emailEnabled = false
			}

			preference := &models.NotificationPreference{
				UserID:          user.ID,
				Channel:         channel,
				EmailEnabled:    emailEnabled,
				PushEnabled:     pushEnabled,
				BrowserEnabled:  browserEnabled,
				SlackEnabled:    slackEnabled,
				QuietHoursStart: nil, // No quiet hours by default
				QuietHoursEnd:   nil,
				Timezone:        "UTC",
				DigestEnabled:   false,
				DigestFrequency: "daily",
			}
			preference.CreatedBy = user.ID
			preference.UpdatedBy = user.ID

			if err := db.Create(preference).Error; err != nil {
				s.LogError("Failed to create notification preference", logger.ErrorField(err))
				return err
			}

			s.LogInfo("Notification preference created",
				logger.String("user_id", user.ID),
				logger.String("channel", channel))
		}
	}

	return nil
}

// seedSampleNotifications creates sample notifications
func (s *NotificationSeeder) seedSampleNotifications(db *gorm.DB) error {
	// Get sample users
	var users []models.User
	if err := db.Limit(3).Find(&users).Error; err != nil {
		s.LogWarning("No users found, skipping sample notifications creation")
		return nil
	}

	if len(users) == 0 {
		return nil
	}

	// Get admin user for created_by field
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		adminUser = users[0] // Use first user as fallback
	}

	sampleNotifications := []map[string]interface{}{
		{
			"Title":       "Welcome to GoLaravel!",
			"Message":     "Thank you for joining our platform. Get started by exploring the dashboard.",
			"Type":        "info",
			"Status":      "unread",
			"Data":        map[string]interface{}{"welcome_bonus": 100, "tutorial_url": "/tutorial"},
			"Channel":     "email",
			"ActionURL":   "/dashboard",
			"ActionText":  "Get Started",
			"IconURL":     "/icons/welcome.png",
			"Priority":    5,
			"RelatedType": "User",
		},
		{
			"Title":       "Password Changed Successfully",
			"Message":     "Your password was changed successfully. If this wasn't you, please contact support.",
			"Type":        "success",
			"Status":      "read",
			"Data":        map[string]interface{}{"changed_at": "2024-01-15T10:30:00Z", "ip_address": "192.168.1.1"},
			"Channel":     "email",
			"ActionURL":   "/security",
			"ActionText":  "View Security",
			"IconURL":     "/icons/security.png",
			"Priority":    7,
			"RelatedType": "User",
		},
		{
			"Title":       "New Feature Available",
			"Message":     "Check out our new dashboard analytics feature. Get insights into your data like never before.",
			"Type":        "info",
			"Status":      "unread",
			"Data":        map[string]interface{}{"feature_name": "Analytics Dashboard", "release_date": "2024-01-20"},
			"Channel":     "push",
			"ActionURL":   "/analytics",
			"ActionText":  "Try Now",
			"IconURL":     "/icons/feature.png",
			"Priority":    4,
			"RelatedType": "System",
		},
		{
			"Title":       "Account Verification Required",
			"Message":     "Please verify your account to access all features. Click the link in your email.",
			"Type":        "warning",
			"Status":      "unread",
			"Data":        map[string]interface{}{"verification_deadline": "2024-02-01T00:00:00Z"},
			"Channel":     "email",
			"ActionURL":   "/verify",
			"ActionText":  "Verify Now",
			"IconURL":     "/icons/verify.png",
			"Priority":    8,
			"RelatedType": "User",
		},
	}

	for i, notificationData := range sampleNotifications {
		user := users[i%len(users)] // Distribute notifications among users

		notification := &models.Notification{
			UserID:      user.ID,
			Title:       notificationData["Title"].(string),
			Message:     notificationData["Message"].(string),
			Type:        models.NotificationType(notificationData["Type"].(string)),
			Status:      models.NotificationStatus(notificationData["Status"].(string)),
			Data:        notificationData["Data"].(map[string]interface{}),
			Channel:     notificationData["Channel"].(string),
			ActionURL:   notificationData["ActionURL"].(string),
			ActionText:  notificationData["ActionText"].(string),
			IconURL:     notificationData["IconURL"].(string),
			Priority:    notificationData["Priority"].(int),
			RelatedType: notificationData["RelatedType"].(string),
			RelatedID:   user.ID,
		}
		notification.CreatedBy = adminUser.ID
		notification.UpdatedBy = adminUser.ID

		if notification.Status == "read" {
			now := time.Now()
			notification.ReadAt = &now
		}

		if err := db.Create(notification).Error; err != nil {
			s.LogError("Failed to create sample notification", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Sample notification created",
			logger.String("title", notification.Title),
			logger.String("user_id", user.ID),
			logger.String("id", notification.ID))
	}

	return nil
}
