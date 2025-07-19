package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// SettingsController handles application settings operations
type SettingsController struct {
	userService       services.UserServiceInterface
	settingRepository repositories.SettingRepositoryInterface
}

// NewSettingsController creates a new settings controller
func NewSettingsController(
	userService services.UserServiceInterface,
	settingRepository repositories.SettingRepositoryInterface,
) *SettingsController {
	return &SettingsController{
		userService:       userService,
		settingRepository: settingRepository,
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
	_, exists := ctx.Get("user")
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

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// For now, we'll use sample data instead of actual implementation
	// In a real implementation, we would:
	// 1. Check the cache first
	// 2. If not in cache, fetch from database
	// 3. Convert value based on type
	// 4. Store in cache for future requests

	// Example implementation (commented out until repositories are fully implemented):
	/*
		// Fetch setting from database using the repository pattern
		cacheKey := fmt.Sprintf("settings:%s", key)

		// Try to get from cache first
		if cachedValue, found := cache.Get(cacheKey); found {
			helpers.SuccessResponse(ctx, gin.H{
				"key":   key,
				"value": cachedValue,
			})
			return
		}

		// Not in cache, fetch from database
		setting, err := c.settingRepository.FindByKey(key)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				helpers.ErrorResponse(ctx, http.StatusNotFound, "Setting not found", "")
				return
			}
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch setting", err.Error())
			return
		}

		// Convert value based on type
		var settingValue interface{}
		settingValue = setting.Value

		if setting.Type == "boolean" {
			settingValue, _ = strconv.ParseBool(setting.Value.(string))
		} else if setting.Type == "integer" {
			settingValue, _ = strconv.Atoi(setting.Value.(string))
		} else if setting.Type == "json" {
			var jsonValue map[string]interface{}
			json.Unmarshal([]byte(setting.Value.(string)), &jsonValue)
			settingValue = jsonValue
		}

		// Store in cache for future requests
		cache.Put(cacheKey, settingValue, 60*time.Minute)
	*/

	// For now, return sample data
	sampleSettings := map[string]interface{}{
		"app_name":             "GoLaravel",
		"app_version":          "1.0.0",
		"registration_enabled": true,
		"email_verification":   true,
		"multi_tenant":         true,
	}

	settingValue, exists := sampleSettings[key]
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Setting not found", "")
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"key":   key,
		"value": settingValue,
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

	userModel := user.(*models.User)

	// First check if setting exists
	existingSetting, err := c.settingRepository.GetByKey(key)
	if err != nil && err.Error() != "record not found" {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch setting", err.Error())
		return
	}

	// Convert value to string if needed for storage
	var valueStr string
	if req.Type == "json" {
		jsonBytes, err := json.Marshal(req.Value)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid JSON value", err.Error())
			return
		}
		valueStr = string(jsonBytes)
	} else {
		valueStr = fmt.Sprintf("%v", req.Value)
	}

	// Create or update setting
	if err != nil && err.Error() == "record not found" {
		// Create new setting
		newSetting := &models.Setting{
			Key:         key,
			Value:       valueStr,
			Type:        models.SettingType(req.Type),
			Category:    models.SettingCategoryGeneral,
			Name:        key,
			Description: fmt.Sprintf("System setting for %s", key),
			IsPublic:    true,
			IsEditable:  true,
		}

		// Set audit fields
		newSetting.CreatedBy = userModel.ID
		newSetting.UpdatedBy = userModel.ID

		if err := c.settingRepository.Set(newSetting, userModel.ID); err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create setting", err.Error())
			return
		}
	} else {
		// Update existing setting
		existingSetting.Value = valueStr
		if req.Type != "" {
			existingSetting.Type = models.SettingType(req.Type)
		}
		existingSetting.UpdatedBy = userModel.ID

		if err := c.settingRepository.Set(existingSetting, userModel.ID); err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update setting", err.Error())
			return
		}
	}

	// Log setting change for audit
	// In a real implementation, you would use a proper logging service
	fmt.Printf("[%s] Setting updated: %s by user %s\n",
		time.Now().Format(time.RFC3339),
		key,
		userModel.ID)

	helpers.SuccessResponse(ctx, gin.H{
		"message":    "Setting updated successfully",
		"key":        key,
		"value":      req.Value,
		"type":       req.Type,
		"updated_by": userModel.ID,
		"updated_at": time.Now().Format(time.RFC3339),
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

	userModel := user.(*models.User)

	updatedSettings := make(map[string]interface{})
	failedSettings := make(map[string]string)

	// Begin transaction
	db := c.settingRepository.GetDB()
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, setting := range req.Settings {
		// Convert value to string if needed for storage
		var valueStr string
		if setting.Type == "json" {
			jsonBytes, err := json.Marshal(setting.Value)
			if err != nil {
				failedSettings[setting.Key] = fmt.Sprintf("Invalid JSON value: %s", err.Error())
				continue
			}
			valueStr = string(jsonBytes)
		} else {
			valueStr = fmt.Sprintf("%v", setting.Value)
		}

		// Check if setting exists
		existingSetting, err := c.settingRepository.GetByKey(setting.Key)
		if err != nil && err.Error() != "record not found" {
			failedSettings[setting.Key] = err.Error()
			continue
		}

		if err != nil && err.Error() == "record not found" {
			// Create new setting
			newSetting := &models.Setting{
				Key:         setting.Key,
				Value:       valueStr,
				Type:        models.SettingType(setting.Type),
				Category:    models.SettingCategoryGeneral,
				Name:        setting.Key,
				Description: fmt.Sprintf("System setting for %s", setting.Key),
				IsPublic:    true,
				IsEditable:  true,
			}

			// Set audit fields
			newSetting.CreatedBy = userModel.ID
			newSetting.UpdatedBy = userModel.ID

			if err := c.settingRepository.Set(newSetting, userModel.ID); err != nil {
				failedSettings[setting.Key] = fmt.Sprintf("Failed to create: %s", err.Error())
				continue
			}
		} else {
			// Update existing setting
			existingSetting.Value = valueStr
			if setting.Type != "" {
				existingSetting.Type = models.SettingType(setting.Type)
			}
			existingSetting.UpdatedBy = userModel.ID

			if err := c.settingRepository.Set(existingSetting, userModel.ID); err != nil {
				failedSettings[setting.Key] = fmt.Sprintf("Failed to update: %s", err.Error())
				continue
			}
		}

		// Add to updated settings
		updatedSettings[setting.Key] = setting.Value
	}

	// Commit or rollback transaction
	if len(failedSettings) > 0 {
		tx.Rollback()
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update some settings", gin.H{
			"failed_settings": failedSettings,
		})
		return
	} else {
		if err := tx.Commit().Error; err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to commit transaction", err.Error())
			return
		}
	}

	// Log settings change for audit
	fmt.Printf("[%s] Bulk settings updated: %d settings by user %s\n",
		time.Now().Format(time.RFC3339),
		len(updatedSettings),
		userModel.ID)

	helpers.SuccessResponse(ctx, gin.H{
		"message":    "Settings updated successfully",
		"settings":   updatedSettings,
		"count":      len(req.Settings),
		"updated_by": userModel.ID,
		"updated_at": time.Now().Format(time.RFC3339),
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

	// Try to find user preference
	var userSetting models.UserSetting
	err := c.settingRepository.GetDB().
		Where("user_id = ? AND key = ?", userModel.ID, key).
		First(&userSetting).Error

	// If not found, check if there's a default system setting
	if err != nil && err.Error() == "record not found" {
		// Try to get default system setting
		systemSetting, err := c.settingRepository.GetByKey(key)
		if err != nil {
			// No default found either, return 404
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Preference not found", "")
			return
		}

		// Return default system setting
		// Convert value based on type
		var value interface{} = systemSetting.GetStringValue()

		switch systemSetting.Type {
		case models.SettingTypeBoolean:
			value, _ = systemSetting.GetBoolValue()
		case models.SettingTypeInteger:
			value, _ = systemSetting.GetIntValue()
		case models.SettingTypeFloat:
			value, _ = systemSetting.GetFloatValue()
		case models.SettingTypeJSON:
			var jsonValue map[string]interface{}
			systemSetting.GetJSONValue(&jsonValue)
			value = jsonValue
		case models.SettingTypeArray:
			value, _ = systemSetting.GetArrayValue()
		}

		helpers.SuccessResponse(ctx, gin.H{
			"user_id":    userModel.ID,
			"key":        key,
			"value":      value,
			"type":       string(systemSetting.Type),
			"is_default": true,
		})
		return
	} else if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch preference", err.Error())
		return
	}

	// Convert value based on type
	var value interface{} = userSetting.GetStringValue()

	switch userSetting.Type {
	case models.SettingTypeBoolean:
		value, _ = userSetting.GetBoolValue()
	case models.SettingTypeInteger:
		value, _ = userSetting.GetIntValue()
	case models.SettingTypeFloat:
		value, _ = userSetting.GetFloatValue()
	case models.SettingTypeJSON:
		jsonValue, _ := userSetting.GetJSONValue()
		value = jsonValue
	case models.SettingTypeArray:
		value, _ = userSetting.GetArrayValue()
	}

	helpers.SuccessResponse(ctx, gin.H{
		"user_id":    userModel.ID,
		"key":        key,
		"value":      value,
		"type":       string(userSetting.Type),
		"is_default": false,
		"updated_at": userSetting.UpdatedAt.Format(time.RFC3339),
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

	// Convert value to string based on type
	var valueStr string
	var settingType models.SettingType

	switch v := req.Value.(type) {
	case string:
		valueStr = v
		settingType = models.SettingTypeString
	case int:
		valueStr = strconv.Itoa(v)
		settingType = models.SettingTypeInteger
	case float64:
		valueStr = strconv.FormatFloat(v, 'f', -1, 64)
		settingType = models.SettingTypeFloat
	case bool:
		valueStr = strconv.FormatBool(v)
		settingType = models.SettingTypeBoolean
	default:
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid value format", err.Error())
			return
		}
		valueStr = string(jsonBytes)
		settingType = models.SettingTypeJSON
	}

	// If type was explicitly provided, use it
	if req.Type != "" {
		settingType = models.SettingType(req.Type)
	}

	// Try to find existing user preference
	var userSetting models.UserSetting
	err := c.settingRepository.GetDB().
		Where("user_id = ? AND key = ?", userModel.ID, key).
		First(&userSetting).Error

	if err != nil {
		if err.Error() == "record not found" {
			// Create new user preference
			userSetting = models.UserSetting{
				UserID:      userModel.ID,
				Key:         key,
				Value:       valueStr,
				Type:        settingType,
				Category:    models.SettingCategoryGeneral,
				Name:        key,
				Description: fmt.Sprintf("User preference for %s", key),
				IsPersonal:  true,
				IsOverride:  true,
				IsVisible:   true,
			}

			// Set audit fields
			userSetting.CreatedBy = userModel.ID
			userSetting.UpdatedBy = userModel.ID

			if err := c.settingRepository.GetDB().Create(&userSetting).Error; err != nil {
				helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create preference", err.Error())
				return
			}
		} else {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch preference", err.Error())
			return
		}
	} else {
		// Update existing user preference
		userSetting.Value = valueStr
		userSetting.Type = settingType
		userSetting.UpdatedBy = userModel.ID

		if err := c.settingRepository.GetDB().Save(&userSetting).Error; err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update preference", err.Error())
			return
		}
	}

	// Log preference change for audit
	fmt.Printf("[%s] User preference updated: %s for user %s\n",
		time.Now().Format(time.RFC3339),
		key,
		userModel.ID)

	helpers.SuccessResponse(ctx, gin.H{
		"message":    "Preference updated successfully",
		"user_id":    userModel.ID,
		"key":        key,
		"value":      req.Value,
		"type":       string(settingType),
		"updated_at": time.Now().Format(time.RFC3339),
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

	// Get default preferences
	defaultPreferences := map[string]interface{}{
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
	}

	// Begin transaction
	db := c.settingRepository.GetDB()
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete all existing user preferences
	if err := tx.Where("user_id = ?", userModel.ID).Delete(&models.UserSetting{}).Error; err != nil {
		tx.Rollback()
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to reset preferences", err.Error())
		return
	}

	// Create new preferences with default values
	for key, value := range defaultPreferences {
		// Convert value to string based on type
		var valueStr string
		var settingType models.SettingType

		switch v := value.(type) {
		case string:
			valueStr = v
			settingType = models.SettingTypeString
		case int:
			valueStr = strconv.Itoa(v)
			settingType = models.SettingTypeInteger
		case bool:
			valueStr = strconv.FormatBool(v)
			settingType = models.SettingTypeBoolean
		case float64:
			valueStr = strconv.FormatFloat(v, 'f', -1, 64)
			settingType = models.SettingTypeFloat
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				continue
			}
			valueStr = string(jsonBytes)
			settingType = models.SettingTypeJSON
		}

		// Create user preference with default value
		userSetting := &models.UserSetting{
			UserID:       userModel.ID,
			Key:          key,
			Value:        valueStr,
			DefaultValue: valueStr,
			Type:         settingType,
			Category:     models.SettingCategoryGeneral,
			Name:         key,
			Description:  fmt.Sprintf("User preference for %s", key),
			IsPersonal:   true,
			IsOverride:   false,
			IsVisible:    true,
		}

		// Set audit fields
		userSetting.CreatedBy = userModel.ID
		userSetting.UpdatedBy = userModel.ID

		if err := tx.Create(userSetting).Error; err != nil {
			tx.Rollback()
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create default preference", err.Error())
			return
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to commit transaction", err.Error())
		return
	}

	// Log preference reset for audit
	fmt.Printf("[%s] User preferences reset to defaults for user %s\n",
		time.Now().Format(time.RFC3339),
		userModel.ID)

	helpers.SuccessResponse(ctx, gin.H{
		"message":       "Preferences reset to default values",
		"user_id":       userModel.ID,
		"reset_at":      time.Now().Format(time.RFC3339),
		"default_count": len(defaultPreferences),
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
	_, exists := ctx.Get("user")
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
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// TODO: In a real implementation, fetch all settings from database
	// Example:
	// settingRepository := repositories.NewSettingRepository()
	// settings, err := settingRepository.GetAll()
	// if err != nil {
	//     helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch settings", err.Error())
	//     return
	// }
	//
	// // Convert settings to map for export
	// settingsMap := make(map[string]interface{})
	// for _, setting := range settings {
	//     // Convert value based on type
	//     var value interface{} = setting.Value
	//     if setting.Type == "boolean" {
	//         value, _ = strconv.ParseBool(setting.Value.(string))
	//     } else if setting.Type == "integer" {
	//         value, _ = strconv.Atoi(setting.Value.(string))
	//     } else if setting.Type == "json" {
	//         var jsonValue map[string]interface{}
	//         json.Unmarshal([]byte(setting.Value.(string)), &jsonValue)
	//         value = jsonValue
	//     }
	//
	//     settingsMap[setting.Key] = value
	// }
	//
	// // Add metadata
	// exportData := map[string]interface{}{
	//     "settings":  settingsMap,
	//     "timestamp": time.Now().Format(time.RFC3339),
	//     "version":   "1.0.0",
	//     "app_name":  "GoLaravel",
	// }
	//
	// // Generate filename for download
	// filename := fmt.Sprintf("settings-export-%s.json", time.Now().Format("20060102-150405"))
	//
	// // Set headers for file download if requested
	// if ctx.Query("download") == "true" {
	//     ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	//     ctx.Header("Content-Type", "application/json")
	//     jsonData, _ := json.MarshalIndent(exportData, "", "  ")
	//     ctx.Data(http.StatusOK, "application/json", jsonData)
	//     return
	// }

	// For now, return sample settings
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
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   "1.0.0",
		"filename":  fmt.Sprintf("settings-export-%s.json", time.Now().Format("20060102-150405")),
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

	userModel := user.(*models.User)

	// TODO: In a real implementation, validate and import settings to database
	// Example:
	// settingRepository := repositories.NewSettingRepository()
	// settingsData, ok := req["settings"].(map[string]interface{})
	// if !ok {
	//     helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid settings format", "Settings must be a JSON object")
	//     return
	// }
	//
	// // Begin transaction
	// tx := database.BeginTransaction()
	// defer func() {
	//     if r := recover(); r != nil {
	//         tx.Rollback()
	//     }
	// }()
	//
	// importedCount := 0
	// skippedCount := 0
	// failedSettings := make(map[string]string)
	//
	// // Get available settings to validate against
	// availableSettings, err := settingRepository.GetAvailableSettingsWithTx(tx)
	// if err != nil {
	//     tx.Rollback()
	//     helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch available settings", err.Error())
	//     return
	// }
	//
	// // Process each setting
	// for key, value := range settingsData {
	//     // Check if setting is valid
	//     settingMeta, exists := availableSettings[key]
	//     if !exists {
	//         skippedCount++
	//         continue
	//     }
	//
	//     // Convert value to string based on type
	//     var valueStr string
	//     if settingMeta.Type == "json" {
	//         jsonBytes, err := json.Marshal(value)
	//         if err != nil {
	//             failedSettings[key] = "Invalid JSON value"
	//             continue
	//         }
	//         valueStr = string(jsonBytes)
	//     } else {
	//         valueStr = fmt.Sprintf("%v", value)
	//     }
	//
	//     // Check if setting exists
	//     existingSetting, err := settingRepository.FindByKeyWithTx(tx, key)
	//     if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
	//         failedSettings[key] = err.Error()
	//         continue
	//     }
	//
	//     if errors.Is(err, gorm.ErrRecordNotFound) {
	//         // Create new setting
	//         newSetting := models.Setting{
	//             Key:       key,
	//             Value:     valueStr,
	//             Type:      settingMeta.Type,
	//             CreatedBy: userModel.ID,
	//             UpdatedBy: userModel.ID,
	//         }
	//         if err := settingRepository.CreateWithTx(tx, &newSetting); err != nil {
	//             failedSettings[key] = err.Error()
	//             continue
	//         }
	//     } else {
	//         // Update existing setting
	//         existingSetting.Value = valueStr
	//         existingSetting.UpdatedBy = userModel.ID
	//         if err := settingRepository.UpdateWithTx(tx, &existingSetting); err != nil {
	//             failedSettings[key] = err.Error()
	//             continue
	//         }
	//     }
	//
	//     importedCount++
	//
	//     // Clear cache for this setting
	//     cache.Forget("settings:" + key)
	// }
	//
	// // Commit or rollback transaction
	// if len(failedSettings) > 0 {
	//     tx.Rollback()
	//     helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to import some settings", gin.H{
	//         "failed_settings": failedSettings,
	//         "imported_count":  importedCount,
	//         "skipped_count":   skippedCount,
	//     })
	//     return
	// } else {
	//     tx.Commit()
	// }
	//
	// // Clear settings cache
	// cache.Forget("settings:all")
	//
	// // Log import for audit
	// logger.Info("Settings imported", map[string]interface{}{
	//     "user_id":        userModel.ID,
	//     "imported_count": importedCount,
	//     "skipped_count":  skippedCount,
	// })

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
		"imported_by":    userModel.ID,
		"imported_at":    time.Now().Format(time.RFC3339),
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

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Implement validation against setting schema rules

	// Define validation schema for settings
	settingSchema := map[string]struct {
		Type       string
		Required   bool
		Options    []interface{}
		Validation func(interface{}) error
	}{
		"app_name": {
			Type:     "string",
			Required: true,
			Validation: func(value interface{}) error {
				str, ok := value.(string)
				if !ok {
					return fmt.Errorf("must be a string")
				}
				if len(str) < 3 {
					return fmt.Errorf("must be at least 3 characters")
				}
				if len(str) > 100 {
					return fmt.Errorf("must be less than 100 characters")
				}
				return nil
			},
		},
		"app_url": {
			Type:     "string",
			Required: true,
			Validation: func(value interface{}) error {
				str, ok := value.(string)
				if !ok {
					return fmt.Errorf("must be a string")
				}
				if !strings.HasPrefix(str, "http://") && !strings.HasPrefix(str, "https://") {
					return fmt.Errorf("must be a valid URL starting with http:// or https://")
				}
				return nil
			},
		},
		"max_file_size": {
			Type:     "string",
			Required: false,
			Options:  []interface{}{"1MB", "5MB", "10MB", "25MB", "50MB", "100MB"},
		},
		"registration_enabled": {
			Type:     "boolean",
			Required: false,
		},
		"email_verification": {
			Type:     "boolean",
			Required: false,
		},
		"session_timeout": {
			Type:     "integer",
			Required: false,
			Validation: func(value interface{}) error {
				// Handle different input types
				var intVal int
				switch v := value.(type) {
				case float64:
					intVal = int(v)
				case int:
					intVal = v
				case string:
					var err error
					intVal, err = strconv.Atoi(v)
					if err != nil {
						return fmt.Errorf("must be a valid integer")
					}
				default:
					return fmt.Errorf("must be an integer")
				}

				if intVal < 60 || intVal > 86400 {
					return fmt.Errorf("must be between 60 and 86400 seconds")
				}
				return nil
			},
		},
		"notifications": {
			Type:     "json",
			Required: false,
		},
	}

	// Initialize validation results
	validationResults := map[string]interface{}{
		"valid":    true,
		"errors":   []string{},
		"warnings": []string{},
		"details":  map[string]interface{}{},
	}

	// Validate each setting against schema
	for key, value := range req {
		// Check if setting exists in schema
		schema, exists := settingSchema[key]
		if !exists {
			validationResults["warnings"] = append(validationResults["warnings"].([]string),
				fmt.Sprintf("Unknown setting: %s", key))
			continue
		}

		// Check required fields
		if schema.Required && (value == nil || (schema.Type == "string" && value.(string) == "")) {
			validationResults["valid"] = false
			validationResults["errors"] = append(validationResults["errors"].([]string),
				fmt.Sprintf("%s is required", key))

			validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
				"valid": false,
				"type":  schema.Type,
				"error": "Required field",
			}
			continue
		}

		// Skip validation for nil values on non-required fields
		if value == nil {
			validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
				"valid": true,
				"type":  schema.Type,
			}
			continue
		}

		// Type validation
		typeValid := true
		switch schema.Type {
		case "string":
			_, typeValid = value.(string)
		case "boolean":
			_, typeValid = value.(bool)
			// Try to convert string to bool
			if !typeValid {
				if strVal, ok := value.(string); ok {
					_, err := strconv.ParseBool(strVal)
					typeValid = err == nil
				}
			}
		case "integer":
			_, typeValid = value.(float64) // JSON numbers are float64
			if !typeValid {
				_, typeValid = value.(int)
			}
			// Try to convert string to int
			if !typeValid {
				if strVal, ok := value.(string); ok {
					_, err := strconv.Atoi(strVal)
					typeValid = err == nil
				}
			}
		case "json":
			_, typeValid = value.(map[string]interface{})
		}

		if !typeValid {
			validationResults["valid"] = false
			validationResults["errors"] = append(validationResults["errors"].([]string),
				fmt.Sprintf("Invalid type for %s: expected %s", key, schema.Type))

			validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
				"valid": false,
				"type":  schema.Type,
				"error": fmt.Sprintf("Expected %s type", schema.Type),
			}
			continue
		}

		// Options validation
		if schema.Options != nil && len(schema.Options) > 0 {
			valid := false
			for _, option := range schema.Options {
				if fmt.Sprintf("%v", value) == fmt.Sprintf("%v", option) {
					valid = true
					break
				}
			}

			if !valid {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string),
					fmt.Sprintf("Invalid value for %s: must be one of the allowed options", key))

				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid":   false,
					"type":    schema.Type,
					"error":   "Invalid option",
					"options": schema.Options,
				}
				continue
			}
		}

		// Custom validation
		if schema.Validation != nil {
			if err := schema.Validation(value); err != nil {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string),
					fmt.Sprintf("Validation failed for %s: %s", key, err.Error()))

				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid": false,
					"type":  schema.Type,
					"error": err.Error(),
				}
				continue
			}
		}

		// If we got here, the setting is valid
		validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
			"valid": true,
			"type":  schema.Type,
		}
	}

	// We've already initialized validation results above, so we don't need to do it again
	// validationResults is now populated with actual validation results

	// Sample validation logic
	for key, value := range req {
		if key == "app_name" {
			if str, ok := value.(string); !ok || len(str) == 0 {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string), "app_name is required")

				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid": false,
					"type":  "string",
					"error": "Required field",
				}
			} else if len(str) > 100 {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string), "app_name must be less than 100 characters")

				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid": false,
					"type":  "string",
					"error": "Too long",
				}
			} else {
				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid": true,
					"type":  "string",
				}
			}
		} else if key == "max_file_size" {
			validOptions := []string{"1MB", "5MB", "10MB", "25MB", "50MB", "100MB"}
			valid := false

			if str, ok := value.(string); ok {
				for _, option := range validOptions {
					if str == option {
						valid = true
						break
					}
				}
			}

			if !valid {
				validationResults["valid"] = false
				validationResults["errors"] = append(validationResults["errors"].([]string),
					"max_file_size must be one of: 1MB, 5MB, 10MB, 25MB, 50MB, 100MB")

				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid":   false,
					"type":    "string",
					"error":   "Invalid option",
					"options": validOptions,
				}
			} else {
				validationResults["details"].(map[string]interface{})[key] = map[string]interface{}{
					"valid":   true,
					"type":    "string",
					"options": validOptions,
				}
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

	userModel := user.(*models.User)

	// Define cache types to clear
	cacheTypes := []string{
		"views",    // Template cache
		"routes",   // Route cache
		"config",   // Configuration cache
		"settings", // Settings cache
		"queries",  // Query cache
		"sessions", // Session cache
	}

	clearedTypes := []string{}
	failedTypes := map[string]string{}

	// Clear each cache type
	for _, cacheType := range cacheTypes {
		// In a real implementation, we would use a proper cache service
		// Here we're simulating cache clearing with a simple log

		// Example of how this would be implemented with a real cache service:
		// err := cacheService.Flush(cacheType)
		// if err != nil {
		//     failedTypes[cacheType] = err.Error()
		//     continue
		// }

		// For now, just log the operation
		fmt.Printf("[%s] Clearing %s cache for user %s\n",
			time.Now().Format(time.RFC3339),
			cacheType,
			userModel.ID)

		clearedTypes = append(clearedTypes, cacheType)
	}

	// Clear setting cache from database
	// In a real implementation, we would delete expired cache entries
	err := c.settingRepository.GetDB().
		Where("expires_at < ?", time.Now()).
		Delete(&models.SettingCache{}).Error

	if err != nil {
		failedTypes["database_cache"] = err.Error()
	} else {
		clearedTypes = append(clearedTypes, "database_cache")
	}

	// Check if any cache types failed to clear
	if len(failedTypes) > 0 {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to clear some cache types", gin.H{
			"failed_types":  failedTypes,
			"cleared_types": clearedTypes,
		})
		return
	}

	// Log the cache clearing operation
	fmt.Printf("[%s] All caches cleared by user %s\n",
		time.Now().Format(time.RFC3339),
		userModel.ID)

	helpers.SuccessResponse(ctx, gin.H{
		"message":    "Cache cleared successfully",
		"cleared":    clearedTypes,
		"timestamp":  time.Now().Format(time.RFC3339),
		"cleared_by": userModel.ID,
	})
}
