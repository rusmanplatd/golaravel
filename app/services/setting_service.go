package services

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/cache"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// SettingServiceInterface defines the contract for settings management
type SettingServiceInterface interface {
	BaseServiceInterface

	// Core setting operations
	Get(ctx context.Context, key string, defaultValue ...interface{}) (interface{}, error)
	GetString(ctx context.Context, key string, defaultValue ...string) (string, error)
	GetInt(ctx context.Context, key string, defaultValue ...int) (int, error)
	GetFloat(ctx context.Context, key string, defaultValue ...float64) (float64, error)
	GetBool(ctx context.Context, key string, defaultValue ...bool) (bool, error)
	GetJSON(ctx context.Context, key string, target interface{}) error
	GetArray(ctx context.Context, key string) ([]interface{}, error)

	// Setting modification
	Set(ctx context.Context, key string, value interface{}, userID string) error
	SetString(ctx context.Context, key, value, userID string) error
	SetInt(ctx context.Context, key string, value int, userID string) error
	SetFloat(ctx context.Context, key string, value float64, userID string) error
	SetBool(ctx context.Context, key string, value bool, userID string) error
	SetJSON(ctx context.Context, key string, value interface{}, userID string) error
	SetArray(ctx context.Context, key string, value []interface{}, userID string) error

	// Bulk operations
	SetMultiple(ctx context.Context, settings map[string]interface{}, userID string) error
	GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error)
	DeleteMultiple(ctx context.Context, keys []string, userID string) error

	// User-specific settings
	GetUserSetting(ctx context.Context, userID, key string, defaultValue ...interface{}) (interface{}, error)
	SetUserSetting(ctx context.Context, userID, key string, value interface{}, updatedBy string) error
	GetUserSettings(ctx context.Context, userID string) (map[string]interface{}, error)
	SetUserSettings(ctx context.Context, userID string, settings map[string]interface{}, updatedBy string) error
	DeleteUserSetting(ctx context.Context, userID, key, deletedBy string) error
	DeleteUserSettings(ctx context.Context, userID, deletedBy string) error

	// Setting management
	CreateSetting(ctx context.Context, setting *models.Setting, userID string) error
	UpdateSetting(ctx context.Context, id string, updates map[string]interface{}, userID string) error
	DeleteSetting(ctx context.Context, key, userID string) error
	GetSetting(ctx context.Context, key string) (*models.Setting, error)
	GetSettingByID(ctx context.Context, id string) (*models.Setting, error)

	// Category management
	GetSettingsByCategory(ctx context.Context, category models.SettingCategory, page, limit int) (*repositories.PaginationResult, error)
	GetSettingsByType(ctx context.Context, settingType models.SettingType, page, limit int) (*repositories.PaginationResult, error)
	GetCategories(ctx context.Context) ([]models.SettingCategory, error)
	GetTypes(ctx context.Context) ([]models.SettingType, error)

	// Search and filtering
	SearchSettings(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error)
	FilterSettings(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error)
	GetSettings(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetSettingsPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error)

	// Validation and constraints
	ValidateSetting(ctx context.Context, setting *models.Setting) error
	ValidateSettingValue(ctx context.Context, key string, value interface{}) error
	GetSettingConstraints(ctx context.Context, key string) (map[string]interface{}, error)
	SetSettingConstraints(ctx context.Context, key string, constraints map[string]interface{}, userID string) error

	// Cache management
	ClearCache(ctx context.Context) error
	ClearCacheByKey(ctx context.Context, key string) error
	ClearUserCache(ctx context.Context, userID string) error
	RefreshCache(ctx context.Context) error

	// Configuration management
	GetConfiguration(ctx context.Context, section string) (map[string]interface{}, error)
	SetConfiguration(ctx context.Context, section string, config map[string]interface{}, userID string) error
	GetAllConfigurations(ctx context.Context) (map[string]map[string]interface{}, error)

	// Environment-specific settings
	GetEnvironmentSettings(ctx context.Context, environment string) (map[string]interface{}, error)
	SetEnvironmentSetting(ctx context.Context, environment, key string, value interface{}, userID string) error

	// Import/Export
	ExportSettings(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error)
	ImportSettings(ctx context.Context, data interface{}, userID string) error
	ExportUserSettings(ctx context.Context, userID string, format string) (interface{}, error)
	ImportUserSettings(ctx context.Context, userID string, data interface{}, updatedBy string) error

	// Backup and restore
	BackupSettings(ctx context.Context) (map[string]interface{}, error)
	RestoreSettings(ctx context.Context, backup map[string]interface{}, userID string) error

	// Audit and history
	GetSettingHistory(ctx context.Context, key string, page, limit int) (*repositories.PaginationResult, error)
	GetUserSettingHistory(ctx context.Context, userID, key string, page, limit int) (*repositories.PaginationResult, error)

	// Statistics
	GetSettingStats(ctx context.Context) (map[string]interface{}, error)
	GetUserSettingStats(ctx context.Context, userID string) (map[string]interface{}, error)
	GetCategoryStats(ctx context.Context) (map[string]interface{}, error)
	GetTypeStats(ctx context.Context) (map[string]interface{}, error)

	// Maintenance
	CleanupOldSettings(ctx context.Context, days int) (int64, error)
	OptimizeSettings(ctx context.Context) (map[string]interface{}, error)
	ValidateAllSettings(ctx context.Context) (map[string]interface{}, error)
}

// SettingService implements settings management
type SettingService struct {
	*BaseService
	settingRepo repositories.SettingRepositoryInterface
	cache       cache.Cache
	validator   *validator.Validate
}

// NewSettingService creates a new setting service
func NewSettingService(
	db *database.Database,
	logger logger.Logger,
	settingRepo repositories.SettingRepositoryInterface,
	cache cache.Cache,
) SettingServiceInterface {
	return &SettingService{
		BaseService: NewBaseService(db, logger),
		settingRepo: settingRepo,
		cache:       cache,
		validator:   validator.New(),
	}
}

// Core setting operations
func (s *SettingService) Get(ctx context.Context, key string, defaultValue ...interface{}) (interface{}, error) {
	// Try cache first
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, s.getCacheKey(key)); err == nil {
			return cached, nil
		}
	}

	// Get from database
	setting, err := s.settingRepo.GetByKey(key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return nil, s.HandleError(err, "failed to get setting")
	}

	// Cache the result
	if s.cache != nil {
		s.cache.Set(ctx, s.getCacheKey(key), setting.Value, 0)
	}

	return setting.Value, nil
}

func (s *SettingService) GetString(ctx context.Context, key string, defaultValue ...string) (string, error) {
	value, err := s.Get(ctx, key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return "", err
	}

	if str, ok := value.(string); ok {
		return str, nil
	}

	return fmt.Sprintf("%v", value), nil
}

func (s *SettingService) GetInt(ctx context.Context, key string, defaultValue ...int) (int, error) {
	value, err := s.Get(ctx, key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return 0, err
	}

	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i, nil
		}
	}

	if len(defaultValue) > 0 {
		return defaultValue[0], nil
	}

	return 0, fmt.Errorf("cannot convert value to int")
}

func (s *SettingService) GetFloat(ctx context.Context, key string, defaultValue ...float64) (float64, error) {
	value, err := s.Get(ctx, key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return 0, err
	}

	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, nil
		}
	}

	if len(defaultValue) > 0 {
		return defaultValue[0], nil
	}

	return 0, fmt.Errorf("cannot convert value to float64")
}

func (s *SettingService) GetBool(ctx context.Context, key string, defaultValue ...bool) (bool, error) {
	value, err := s.Get(ctx, key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return false, err
	}

	switch v := value.(type) {
	case bool:
		return v, nil
	case string:
		return strings.ToLower(v) == "true" || v == "1", nil
	case int:
		return v != 0, nil
	case int64:
		return v != 0, nil
	case float64:
		return v != 0, nil
	}

	if len(defaultValue) > 0 {
		return defaultValue[0], nil
	}

	return false, fmt.Errorf("cannot convert value to bool")
}

func (s *SettingService) GetJSON(ctx context.Context, key string, target interface{}) error {
	value, err := s.Get(ctx, key)
	if err != nil {
		return err
	}

	var jsonData []byte
	switch v := value.(type) {
	case string:
		jsonData = []byte(v)
	case []byte:
		jsonData = v
	default:
		jsonData, err = json.Marshal(v)
		if err != nil {
			return s.HandleError(err, "failed to marshal value to JSON")
		}
	}

	if err := json.Unmarshal(jsonData, target); err != nil {
		return s.HandleError(err, "failed to unmarshal JSON")
	}

	return nil
}

func (s *SettingService) GetArray(ctx context.Context, key string) ([]interface{}, error) {
	value, err := s.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	if arr, ok := value.([]interface{}); ok {
		return arr, nil
	}

	return nil, fmt.Errorf("value is not an array")
}

// Setting modification
func (s *SettingService) Set(ctx context.Context, key string, value interface{}, userID string) error {
	valueStr, err := s.convertToString(value)
	if err != nil {
		return s.HandleError(err, "failed to convert value to string")
	}

	setting := &models.Setting{
		Key:   key,
		Value: valueStr,
		Type:  s.determineType(value),
	}

	if err := s.settingRepo.Set(setting, userID); err != nil {
		return s.HandleError(err, "failed to set setting")
	}

	// Clear cache
	if s.cache != nil {
		s.cache.Delete(ctx, s.getCacheKey(key))
	}

	s.LogInfo("Setting updated", logger.String("key", key), logger.String("user_id", userID))
	return nil
}

func (s *SettingService) SetString(ctx context.Context, key, value, userID string) error {
	return s.Set(ctx, key, value, userID)
}

func (s *SettingService) SetInt(ctx context.Context, key string, value int, userID string) error {
	return s.Set(ctx, key, value, userID)
}

func (s *SettingService) SetFloat(ctx context.Context, key string, value float64, userID string) error {
	return s.Set(ctx, key, value, userID)
}

func (s *SettingService) SetBool(ctx context.Context, key string, value bool, userID string) error {
	return s.Set(ctx, key, value, userID)
}

func (s *SettingService) SetJSON(ctx context.Context, key string, value interface{}, userID string) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return s.HandleError(err, "failed to marshal value to JSON")
	}
	return s.Set(ctx, key, string(jsonData), userID)
}

func (s *SettingService) SetArray(ctx context.Context, key string, value []interface{}, userID string) error {
	return s.Set(ctx, key, value, userID)
}

// Bulk operations
func (s *SettingService) SetMultiple(ctx context.Context, settings map[string]interface{}, userID string) error {
	return s.settingRepo.SetMultiple(settings, userID)
}

func (s *SettingService) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return s.settingRepo.GetMultiple(keys)
}

func (s *SettingService) DeleteMultiple(ctx context.Context, keys []string, userID string) error {
	return s.settingRepo.DeleteMultiple(keys, userID)
}

// User-specific settings
func (s *SettingService) GetUserSetting(ctx context.Context, userID, key string, defaultValue ...interface{}) (interface{}, error) {
	setting, err := s.settingRepo.GetUserSetting(userID, key)
	if err != nil {
		if len(defaultValue) > 0 {
			return defaultValue[0], nil
		}
		return nil, s.HandleError(err, "failed to get user setting")
	}
	return setting.Value, nil
}

func (s *SettingService) SetUserSetting(ctx context.Context, userID, key string, value interface{}, updatedBy string) error {
	valueStr, err := s.convertToString(value)
	if err != nil {
		return s.HandleError(err, "failed to convert value to string")
	}

	userSetting := &models.UserSetting{
		UserID: userID,
		Value:  valueStr,
	}

	return s.settingRepo.SetUserSetting(userSetting, updatedBy)
}

func (s *SettingService) GetUserSettings(ctx context.Context, userID string) (map[string]interface{}, error) {
	return s.settingRepo.GetUserSettings(userID)
}

func (s *SettingService) SetUserSettings(ctx context.Context, userID string, settings map[string]interface{}, updatedBy string) error {
	return s.settingRepo.SetUserSettings(userID, settings, updatedBy)
}

func (s *SettingService) DeleteUserSetting(ctx context.Context, userID, key, deletedBy string) error {
	return s.settingRepo.DeleteUserSetting(userID, key, deletedBy)
}

func (s *SettingService) DeleteUserSettings(ctx context.Context, userID, deletedBy string) error {
	return s.settingRepo.DeleteUserSettings(userID, deletedBy)
}

// Setting management
func (s *SettingService) CreateSetting(ctx context.Context, setting *models.Setting, userID string) error {
	if err := s.ValidateSetting(ctx, setting); err != nil {
		return err
	}
	return s.settingRepo.Set(setting, userID)
}

func (s *SettingService) UpdateSetting(ctx context.Context, id string, updates map[string]interface{}, userID string) error {
	// Get the existing setting first
	setting, err := s.settingRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Apply updates
	if key, ok := updates["key"].(string); ok {
		setting.Key = key
	}
	if value, ok := updates["value"].(string); ok {
		setting.Value = value
	}
	if category, ok := updates["category"].(models.SettingCategory); ok {
		setting.Category = category
	}
	if settingType, ok := updates["type"].(models.SettingType); ok {
		setting.Type = settingType
	}
	if description, ok := updates["description"].(string); ok {
		setting.Description = description
	}
	if isPublic, ok := updates["is_public"].(bool); ok {
		setting.IsPublic = isPublic
	}

	// Update the setting
	return s.settingRepo.Set(setting, userID)
}

func (s *SettingService) DeleteSetting(ctx context.Context, key, userID string) error {
	return s.settingRepo.DeleteByKey(key, userID)
}

func (s *SettingService) GetSetting(ctx context.Context, key string) (*models.Setting, error) {
	return s.settingRepo.GetByKey(key)
}

func (s *SettingService) GetSettingByID(ctx context.Context, id string) (*models.Setting, error) {
	return s.settingRepo.GetByID(id)
}

// Category management
func (s *SettingService) GetSettingsByCategory(ctx context.Context, category models.SettingCategory, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.GetByCategory(category, page, limit)
}

func (s *SettingService) GetSettingsByType(ctx context.Context, settingType models.SettingType, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.GetByType(settingType, page, limit)
}

func (s *SettingService) GetCategories(ctx context.Context) ([]models.SettingCategory, error) {
	return s.settingRepo.GetCategories()
}

func (s *SettingService) GetTypes(ctx context.Context) ([]models.SettingType, error) {
	return s.settingRepo.GetTypes()
}

// Search and filtering
func (s *SettingService) SearchSettings(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.Search(query, page, limit)
}

func (s *SettingService) FilterSettings(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.Filter(filters, page, limit)
}

func (s *SettingService) GetSettings(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.GetSettings(page, limit)
}

func (s *SettingService) GetSettingsPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error) {
	return s.settingRepo.GetSettingsPaginated(cursor, limit)
}

// Validation and constraints
func (s *SettingService) ValidateSetting(ctx context.Context, setting *models.Setting) error {
	if err := s.validator.Struct(setting); err != nil {
		return s.HandleError(err, "setting validation failed")
	}

	return s.ValidateSettingValue(ctx, setting.Key, setting.Value)
}

func (s *SettingService) ValidateSettingValue(ctx context.Context, key string, value interface{}) error {
	constraints, err := s.GetSettingConstraints(ctx, key)
	if err != nil {
		return nil // No constraints defined
	}

	// Get the setting to determine its type
	setting, err := s.GetSetting(ctx, key)
	if err != nil {
		return s.HandleError(err, "failed to get setting for validation")
	}

	// Convert value to string for validation
	var strValue string
	switch v := value.(type) {
	case string:
		strValue = v
	case int:
		strValue = strconv.Itoa(v)
	case int64:
		strValue = strconv.FormatInt(v, 10)
	case float64:
		strValue = strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		strValue = strconv.FormatBool(v)
	default:
		// For complex types like arrays or JSON, convert to string representation
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return s.HandleError(err, "failed to convert value to string for validation")
		}
		strValue = string(jsonBytes)
	}

	// Validate min/max length for strings
	if setting.Type == models.SettingTypeString {
		if minLen, exists := constraints["min_length"]; exists {
			if min, ok := minLen.(float64); ok && float64(len(strValue)) < min {
				return s.HandleError(
					fmt.Errorf("value length %d is less than minimum %v", len(strValue), min),
					"validation failed: minimum length constraint",
				)
			}
		}

		if maxLen, exists := constraints["max_length"]; exists {
			if max, ok := maxLen.(float64); ok && float64(len(strValue)) > max {
				return s.HandleError(
					fmt.Errorf("value length %d is greater than maximum %v", len(strValue), max),
					"validation failed: maximum length constraint",
				)
			}
		}
	}

	// Validate min/max value for numbers
	if setting.Type == models.SettingTypeInteger || setting.Type == models.SettingTypeFloat {
		var numValue float64

		if setting.Type == models.SettingTypeInteger {
			intVal, parseErr := strconv.ParseInt(strValue, 10, 64)
			if parseErr != nil {
				return s.HandleError(parseErr, "failed to parse integer value for validation")
			}
			numValue = float64(intVal)
		} else {
			var parseErr error
			numValue, parseErr = strconv.ParseFloat(strValue, 64)
			if parseErr != nil {
				return s.HandleError(parseErr, "failed to parse float value for validation")
			}
		}

		if minVal, exists := constraints["min_value"]; exists {
			if min, ok := minVal.(float64); ok && numValue < min {
				return s.HandleError(
					fmt.Errorf("value %v is less than minimum %v", numValue, min),
					"validation failed: minimum value constraint",
				)
			}
		}

		if maxVal, exists := constraints["max_value"]; exists {
			if max, ok := maxVal.(float64); ok && numValue > max {
				return s.HandleError(
					fmt.Errorf("value %v is greater than maximum %v", numValue, max),
					"validation failed: maximum value constraint",
				)
			}
		}
	}

	// Validate pattern for strings
	if setting.Type == models.SettingTypeString {
		if pattern, exists := constraints["pattern"]; exists {
			if patternStr, ok := pattern.(string); ok {
				matched, err := regexp.MatchString(patternStr, strValue)
				if err != nil {
					return s.HandleError(err, "invalid pattern constraint")
				}
				if !matched {
					return s.HandleError(
						fmt.Errorf("value does not match required pattern %s", patternStr),
						"validation failed: pattern constraint",
					)
				}
			}
		}
	}

	// Validate options (enum values)
	if options, exists := constraints["options"]; exists {
		if optionsList, ok := options.([]interface{}); ok {
			valid := false
			for _, opt := range optionsList {
				if fmt.Sprintf("%v", opt) == strValue {
					valid = true
					break
				}
			}

			if !valid {
				return s.HandleError(
					fmt.Errorf("value is not in the list of allowed options"),
					"validation failed: options constraint",
				)
			}
		}
	}

	// Validate boolean values
	if setting.Type == models.SettingTypeBoolean {
		if strValue != "true" && strValue != "false" {
			return s.HandleError(
				fmt.Errorf("invalid boolean value: %s", strValue),
				"validation failed: boolean constraint",
			)
		}
	}

	// Validate JSON structure
	if setting.Type == models.SettingTypeJSON {
		if schema, exists := constraints["json_schema"]; exists {
			if _, ok := schema.(string); ok {
				// TODO: In a real implementation, this would validate against the JSON schema
				// For now, just check if it's valid JSON
				var js interface{}
				if err := json.Unmarshal([]byte(strValue), &js); err != nil {
					return s.HandleError(err, "validation failed: invalid JSON structure")
				}
			}
		}
	}

	return nil
}

func (s *SettingService) GetSettingConstraints(ctx context.Context, key string) (map[string]interface{}, error) {
	return s.settingRepo.GetConstraints(key)
}

func (s *SettingService) SetSettingConstraints(ctx context.Context, key string, constraints map[string]interface{}, userID string) error {
	return s.settingRepo.SetConstraints(key, constraints, userID)
}

// Cache management
func (s *SettingService) ClearCache(ctx context.Context) error {
	if s.cache != nil {
		return s.cache.Clear(ctx)
	}
	return nil
}

func (s *SettingService) ClearCacheByKey(ctx context.Context, key string) error {
	if s.cache != nil {
		return s.cache.Delete(ctx, s.getCacheKey(key))
	}
	return nil
}

func (s *SettingService) ClearUserCache(ctx context.Context, userID string) error {
	if s.cache != nil {
		return s.cache.Delete(ctx, s.getUserCacheKey(userID))
	}
	return nil
}

func (s *SettingService) RefreshCache(ctx context.Context) error {
	if err := s.ClearCache(ctx); err != nil {
		return err
	}

	// Preload common settings
	commonKeys := []string{"app_name", "app_version", "maintenance_mode", "max_upload_size"}
	for _, key := range commonKeys {
		s.Get(ctx, key)
	}

	return nil
}

// Configuration management
func (s *SettingService) GetConfiguration(ctx context.Context, section string) (map[string]interface{}, error) {
	return s.settingRepo.GetConfiguration(section)
}

func (s *SettingService) SetConfiguration(ctx context.Context, section string, config map[string]interface{}, userID string) error {
	return s.settingRepo.SetConfiguration(section, config, userID)
}

func (s *SettingService) GetAllConfigurations(ctx context.Context) (map[string]map[string]interface{}, error) {
	return s.settingRepo.GetAllConfigurations()
}

// Environment-specific settings
func (s *SettingService) GetEnvironmentSettings(ctx context.Context, environment string) (map[string]interface{}, error) {
	return s.settingRepo.GetEnvironmentSettings(environment)
}

func (s *SettingService) SetEnvironmentSetting(ctx context.Context, environment, key string, value interface{}, userID string) error {
	return s.settingRepo.SetEnvironmentSetting(environment, key, value, userID)
}

// Import/Export
func (s *SettingService) ExportSettings(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error) {
	return s.settingRepo.ExportSettings(format, filters)
}

func (s *SettingService) ImportSettings(ctx context.Context, data interface{}, userID string) error {
	return s.settingRepo.ImportSettings(data, userID)
}

func (s *SettingService) ExportUserSettings(ctx context.Context, userID string, format string) (interface{}, error) {
	return s.settingRepo.ExportUserSettings(userID, format)
}

func (s *SettingService) ImportUserSettings(ctx context.Context, userID string, data interface{}, updatedBy string) error {
	return s.settingRepo.ImportUserSettings(userID, data, updatedBy)
}

// Backup and restore
func (s *SettingService) BackupSettings(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.BackupSettings()
}

func (s *SettingService) RestoreSettings(ctx context.Context, backup map[string]interface{}, userID string) error {
	return s.settingRepo.RestoreSettings(backup, userID)
}

// Audit and history
func (s *SettingService) GetSettingHistory(ctx context.Context, key string, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.GetSettingHistory(key, page, limit)
}

func (s *SettingService) GetUserSettingHistory(ctx context.Context, userID, key string, page, limit int) (*repositories.PaginationResult, error) {
	return s.settingRepo.GetUserSettingHistory(userID, key, page, limit)
}

// Statistics
func (s *SettingService) GetSettingStats(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.GetStats()
}

func (s *SettingService) GetUserSettingStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	return s.settingRepo.GetUserStats(userID)
}

func (s *SettingService) GetCategoryStats(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.GetCategoryStats()
}

func (s *SettingService) GetTypeStats(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.GetTypeStats()
}

// Maintenance
func (s *SettingService) CleanupOldSettings(ctx context.Context, days int) (int64, error) {
	return s.settingRepo.CleanupOldSettings(days)
}

func (s *SettingService) OptimizeSettings(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.OptimizeSettings()
}

func (s *SettingService) ValidateAllSettings(ctx context.Context) (map[string]interface{}, error) {
	return s.settingRepo.ValidateAllSettings()
}

// Helper methods
func (s *SettingService) getCacheKey(key string) string {
	return fmt.Sprintf("setting:%s", key)
}

func (s *SettingService) getUserCacheKey(userID string) string {
	return fmt.Sprintf("user_settings:%s", userID)
}

func (s *SettingService) determineType(value interface{}) models.SettingType {
	switch value.(type) {
	case string:
		return models.SettingTypeString
	case int, int64:
		return models.SettingTypeInteger
	case float64:
		return models.SettingTypeFloat
	case bool:
		return models.SettingTypeBoolean
	case []interface{}:
		return models.SettingTypeArray
	default:
		return models.SettingTypeJSON
	}
}

func (s *SettingService) convertToString(value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case int:
		return strconv.Itoa(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(v), nil
	default:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(jsonData), nil
	}
}
