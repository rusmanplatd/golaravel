package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// SettingsController handles application settings operations
type SettingsController struct {
	userService services.UserServiceInterface
}

// NewSettingsController creates a new settings controller
func NewSettingsController(
	userService services.UserServiceInterface,
) *SettingsController {
	return &SettingsController{
		userService: userService,
	}
}

// SystemSettingRequest represents a system setting update request
type SystemSettingRequest struct {
	Key   string      `json:"key" binding:"required" example:"app_name"`
	Value interface{} `json:"value" binding:"required" example:"GoLaravel"`
	Type  string      `json:"type" example:"string"`
}

// UserPreferenceRequest represents a user preference update request
type UserPreferenceRequest struct {
	Key   string      `json:"key" binding:"required" example:"theme"`
	Value interface{} `json:"value" binding:"required" example:"dark"`
	Type  string      `json:"type" example:"string"`
}

// BulkSettingsRequest represents a bulk settings update request
type BulkSettingsRequest struct {
	Settings []SystemSettingRequest `json:"settings" binding:"required"`
}

// GetSystemSettings returns system settings
// @Summary Get System Settings
// @Description Get all system settings
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "System settings"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/system [get]
func (c *SettingsController) GetSystemSettings(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Sample system settings - in real implementation, fetch from database
	settings := map[string]interface{}{
		"app_name":             "GoLaravel",
		"app_version":          "1.0.0",
		"app_url":              "https://app.example.com",
		"app_timezone":         "UTC",
		"app_locale":           "en",
		"registration_enabled": true,
		"email_verification":   true,
		"password_reset":       true,
		"multi_tenant":         true,
		"oauth2_enabled":       true,
		"maintenance_mode":     false,
		"max_file_size":        "10MB",
		"allowed_file_types":   []string{"jpg", "jpeg", "png", "gif", "pdf", "doc", "docx"},
		"session_timeout":      3600,
		"password_min_length":  8,
		"password_complexity":  true,
		"two_factor_auth":      false,
		"backup_enabled":       true,
		"backup_frequency":     "daily",
		"log_level":            "info",
		"cache_enabled":        true,
		"queue_enabled":        true,
		"notifications": map[string]interface{}{
			"email_enabled":    true,
			"sms_enabled":      false,
			"push_enabled":     true,
			"database_enabled": true,
			"slack_enabled":    false,
			"webhook_enabled":  false,
		},
		"security": map[string]interface{}{
			"rate_limiting":         true,
			"cors_enabled":          true,
			"csrf_protection":       true,
			"secure_headers":        true,
			"ip_whitelist":          []string{},
			"failed_login_attempts": 5,
			"lockout_duration":      900,
		},
		"integrations": map[string]interface{}{
			"google_analytics": "",
			"sentry_dsn":       "",
			"stripe_enabled":   false,
			"paypal_enabled":   false,
		},
	}

	helpers.SuccessResponse(ctx, gin.H{
		"settings": settings,
	})
}

// GetSystemSetting returns a specific system setting
// @Summary Get System Setting
// @Description Get a specific system setting by key
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param key path string true "Setting key"
// @Success 200 {object} map[string]interface{} "System setting"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Setting not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/system/{key} [get]
func (c *SettingsController) GetSystemSetting(ctx *gin.Context) {
	key := ctx.Param("key")
	if key == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Setting key is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, fetch from database
	// For now, return sample data
	sampleSettings := map[string]interface{}{
		"app_name":             "GoLaravel",
		"app_version":          "1.0.0",
		"registration_enabled": true,
		"email_verification":   true,
		"multi_tenant":         true,
	}

	value, exists := sampleSettings[key]
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Setting not found", "")
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"key":   key,
		"value": value,
	})
}

// UpdateSystemSetting updates a system setting
// @Summary Update System Setting
// @Description Update a specific system setting
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param key path string true "Setting key"
// @Param request body SystemSettingRequest true "Setting update request"
// @Success 200 {object} map[string]interface{} "Setting updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/system/{key} [put]
func (c *SettingsController) UpdateSystemSetting(ctx *gin.Context) {
	key := ctx.Param("key")
	if key == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Setting key is required", "")
		return
	}

	var req SystemSettingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, update in database
	// For now, return success response
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Setting updated successfully",
		"key":     key,
		"value":   req.Value,
		"type":    req.Type,
	})
}

// UpdateSystemSettings updates multiple system settings
// @Summary Update System Settings
// @Description Update multiple system settings at once
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BulkSettingsRequest true "Bulk settings update request"
// @Success 200 {object} map[string]interface{} "Settings updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/system [put]
func (c *SettingsController) UpdateSystemSettings(ctx *gin.Context) {
	var req BulkSettingsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, update in database
	// For now, return success response
	updatedSettings := make(map[string]interface{})
	for _, setting := range req.Settings {
		updatedSettings[setting.Key] = setting.Value
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":  "Settings updated successfully",
		"settings": updatedSettings,
		"count":    len(req.Settings),
	})
}

// GetUserPreferences returns user preferences
// @Summary Get User Preferences
// @Description Get user preferences for the authenticated user
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "User preferences"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/preferences [get]
func (c *SettingsController) GetUserPreferences(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Sample user preferences - in real implementation, fetch from database
	preferences := map[string]interface{}{
		"theme":                 "light",
		"language":              "en",
		"timezone":              "UTC",
		"date_format":           "Y-m-d",
		"time_format":           "H:i:s",
		"items_per_page":        10,
		"email_notifications":   true,
		"push_notifications":    true,
		"sms_notifications":     false,
		"desktop_notifications": true,
		"sound_notifications":   true,
		"newsletter":            true,
		"marketing_emails":      false,
		"two_factor_auth":       false,
		"session_timeout":       3600,
		"dashboard_layout":      "default",
		"sidebar_collapsed":     false,
		"show_avatars":          true,
		"show_online_status":    true,
		"privacy": map[string]interface{}{
			"profile_visibility":  "public",
			"email_visibility":    "private",
			"activity_visibility": "friends",
		},
		"security": map[string]interface{}{
			"login_alerts":       true,
			"password_expiry":    90,
			"session_management": true,
		},
	}

	helpers.SuccessResponse(ctx, gin.H{
		"user_id":     userModel.ID,
		"preferences": preferences,
	})
}

// GetUserPreference returns a specific user preference
// @Summary Get User Preference
// @Description Get a specific user preference by key
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param key path string true "Preference key"
// @Success 200 {object} map[string]interface{} "User preference"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Preference not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/preferences/{key} [get]
func (c *SettingsController) GetUserPreference(ctx *gin.Context) {
	key := ctx.Param("key")
	if key == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Preference key is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// In real implementation, fetch from database
	// For now, return sample data
	samplePreferences := map[string]interface{}{
		"theme":               "light",
		"language":            "en",
		"timezone":            "UTC",
		"email_notifications": true,
		"push_notifications":  true,
	}

	value, exists := samplePreferences[key]
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Preference not found", "")
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"user_id": userModel.ID,
		"key":     key,
		"value":   value,
	})
}

// UpdateUserPreference updates a user preference
// @Summary Update User Preference
// @Description Update a specific user preference
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param key path string true "Preference key"
// @Param request body UserPreferenceRequest true "Preference update request"
// @Success 200 {object} map[string]interface{} "Preference updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/preferences/{key} [put]
func (c *SettingsController) UpdateUserPreference(ctx *gin.Context) {
	key := ctx.Param("key")
	if key == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Preference key is required", "")
		return
	}

	var req UserPreferenceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// In real implementation, update in database
	// For now, return success response
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Preference updated successfully",
		"user_id": userModel.ID,
		"key":     key,
		"value":   req.Value,
		"type":    req.Type,
	})
}

// ResetUserPreferences resets user preferences to default
// @Summary Reset User Preferences
// @Description Reset user preferences to default values
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Preferences reset"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/preferences/reset [post]
func (c *SettingsController) ResetUserPreferences(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// In real implementation, reset preferences in database
	// For now, return success response
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Preferences reset to default values",
		"user_id": userModel.ID,
	})
}

// GetAvailableSettings returns available settings and their metadata
// @Summary Get Available Settings
// @Description Get available settings with their metadata and validation rules
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Available settings"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/available [get]
func (c *SettingsController) GetAvailableSettings(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	settings := map[string]interface{}{
		"system": map[string]interface{}{
			"app_name": map[string]interface{}{
				"type":        "string",
				"default":     "GoLaravel",
				"description": "Application name",
				"validation":  "required|string|max:100",
			},
			"registration_enabled": map[string]interface{}{
				"type":        "boolean",
				"default":     true,
				"description": "Enable user registration",
				"validation":  "boolean",
			},
			"email_verification": map[string]interface{}{
				"type":        "boolean",
				"default":     true,
				"description": "Require email verification",
				"validation":  "boolean",
			},
			"max_file_size": map[string]interface{}{
				"type":        "string",
				"default":     "10MB",
				"description": "Maximum file upload size",
				"validation":  "required|string",
				"options":     []string{"1MB", "5MB", "10MB", "25MB", "50MB", "100MB"},
			},
		},
		"user_preferences": map[string]interface{}{
			"theme": map[string]interface{}{
				"type":        "string",
				"default":     "light",
				"description": "UI theme",
				"validation":  "required|string",
				"options":     []string{"light", "dark", "auto"},
			},
			"language": map[string]interface{}{
				"type":        "string",
				"default":     "en",
				"description": "Interface language",
				"validation":  "required|string",
				"options":     []string{"en", "es", "fr", "de", "it", "pt", "ja", "zh"},
			},
			"timezone": map[string]interface{}{
				"type":        "string",
				"default":     "UTC",
				"description": "User timezone",
				"validation":  "required|string",
				"options":     []string{"UTC", "America/New_York", "Europe/London", "Asia/Tokyo"},
			},
			"items_per_page": map[string]interface{}{
				"type":        "integer",
				"default":     10,
				"description": "Items per page",
				"validation":  "required|integer|min:5|max:100",
				"options":     []int{5, 10, 25, 50, 100},
			},
		},
	}

	helpers.SuccessResponse(ctx, gin.H{
		"settings": settings,
	})
}

// ExportSettings exports system settings
// @Summary Export Settings
// @Description Export system settings to JSON
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Settings exported"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/export [get]
func (c *SettingsController) ExportSettings(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, fetch all settings from database
	settings := map[string]interface{}{
		"app_name":             "GoLaravel",
		"app_version":          "1.0.0",
		"registration_enabled": true,
		"email_verification":   true,
		"multi_tenant":         true,
		"oauth2_enabled":       true,
		"maintenance_mode":     false,
		"max_file_size":        "10MB",
		"allowed_file_types":   []string{"jpg", "jpeg", "png", "gif", "pdf", "doc", "docx"},
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":   "Settings exported successfully",
		"settings":  settings,
		"timestamp": "2024-01-01T00:00:00Z",
		"version":   "1.0.0",
	})
}

// ImportSettings imports system settings
// @Summary Import Settings
// @Description Import system settings from JSON
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param settings body map[string]interface{} true "Settings to import"
// @Success 200 {object} map[string]interface{} "Settings imported"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/import [post]
func (c *SettingsController) ImportSettings(ctx *gin.Context) {
	var req map[string]interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, validate and import settings to database
	// For now, return success response
	importedCount := 0
	skippedCount := 0

	for key, value := range req {
		if key != "" && value != nil {
			importedCount++
		} else {
			skippedCount++
		}
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":        "Settings imported successfully",
		"imported_count": importedCount,
		"skipped_count":  skippedCount,
		"total_count":    len(req),
	})
}

// ValidateSettings validates settings values
// @Summary Validate Settings
// @Description Validate settings values against rules
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param settings body map[string]interface{} true "Settings to validate"
// @Success 200 {object} map[string]interface{} "Validation results"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/validate [post]
func (c *SettingsController) ValidateSettings(ctx *gin.Context) {
	var req map[string]interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, validate against setting rules
	// For now, return sample validation results
	validationResults := map[string]interface{}{
		"valid":    true,
		"errors":   []string{},
		"warnings": []string{},
	}

	// Sample validation logic
	for key, value := range req {
		if key == "app_name" {
			if str, ok := value.(string); !ok || len(str) == 0 {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string), "app_name is required")
			} else if len(str) > 100 {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string), "app_name must be less than 100 characters")
			}
		}
	}

	helpers.SuccessResponse(ctx, validationResults)
}

// ClearCache clears application cache
// @Summary Clear Cache
// @Description Clear application cache
// @Tags Settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Cache cleared"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/settings/cache/clear [post]
func (c *SettingsController) ClearCache(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// In real implementation, clear application cache
	// For now, return success response
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Cache cleared successfully",
	})
}
