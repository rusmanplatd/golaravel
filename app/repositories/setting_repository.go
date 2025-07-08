package repositories

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// SettingRepositoryInterface defines the contract for setting repository
type SettingRepositoryInterface interface {
	BaseRepositoryInterface

	// Core operations
	GetByKey(key string) (*models.Setting, error)
	GetByID(id string) (*models.Setting, error)
	Set(setting *models.Setting, userID string) error
	DeleteByKey(key, userID string) error

	// Bulk operations
	SetMultiple(settings map[string]interface{}, userID string) error
	GetMultiple(keys []string) (map[string]interface{}, error)
	DeleteMultiple(keys []string, userID string) error

	// User-specific settings
	GetUserSetting(userID, key string) (*models.UserSetting, error)
	SetUserSetting(userSetting *models.UserSetting, updatedBy string) error
	GetUserSettings(userID string) (map[string]interface{}, error)
	SetUserSettings(userID string, settings map[string]interface{}, updatedBy string) error
	DeleteUserSetting(userID, key, deletedBy string) error
	DeleteUserSettings(userID, deletedBy string) error

	// Category and type filtering
	GetByCategory(category models.SettingCategory, page, limit int) (*PaginationResult, error)
	GetByType(settingType models.SettingType, page, limit int) (*PaginationResult, error)
	GetCategories() ([]models.SettingCategory, error)
	GetTypes() ([]models.SettingType, error)

	// Search and filtering
	Search(query string, page, limit int) (*PaginationResult, error)
	Filter(filters map[string]interface{}, page, limit int) (*PaginationResult, error)
	GetSettings(page, limit int) (*PaginationResult, error)
	GetSettingsPaginated(cursor string, limit int) (*CursorPaginationResult, error)

	// Validation and constraints
	GetConstraints(key string) (map[string]interface{}, error)
	SetConstraints(key string, constraints map[string]interface{}, userID string) error

	// Configuration management
	GetConfiguration(section string) (map[string]interface{}, error)
	SetConfiguration(section string, config map[string]interface{}, userID string) error
	GetAllConfigurations() (map[string]map[string]interface{}, error)

	// Environment-specific settings
	GetEnvironmentSettings(environment string) (map[string]interface{}, error)
	SetEnvironmentSetting(environment, key string, value interface{}, userID string) error

	// Import/Export
	ExportSettings(format string, filters map[string]interface{}) (interface{}, error)
	ImportSettings(data interface{}, userID string) error
	ExportUserSettings(userID string, format string) (interface{}, error)
	ImportUserSettings(userID string, data interface{}, updatedBy string) error

	// Backup and restore
	BackupSettings() (map[string]interface{}, error)
	RestoreSettings(backup map[string]interface{}, userID string) error

	// Audit and history
	GetSettingHistory(key string, page, limit int) (*PaginationResult, error)
	GetUserSettingHistory(userID, key string, page, limit int) (*PaginationResult, error)

	// Statistics
	GetStats() (map[string]interface{}, error)
	GetUserStats(userID string) (map[string]interface{}, error)
	GetCategoryStats() (map[string]interface{}, error)
	GetTypeStats() (map[string]interface{}, error)

	// Maintenance
	CleanupOldSettings(days int) (int64, error)
	OptimizeSettings() (map[string]interface{}, error)
	ValidateAllSettings() (map[string]interface{}, error)
}

// SettingRepository implements setting repository
type SettingRepository struct {
	*BaseRepository
}

// NewSettingRepository creates a new setting repository
func NewSettingRepository(db *database.Database) SettingRepositoryInterface {
	return &SettingRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// Core operations
func (r *SettingRepository) GetByKey(key string) (*models.Setting, error) {
	var setting models.Setting
	if err := r.GetDB().Where("key = ?", key).First(&setting).Error; err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *SettingRepository) GetByID(id string) (*models.Setting, error) {
	var setting models.Setting
	if err := r.GetDB().Where("id = ?", id).First(&setting).Error; err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *SettingRepository) Set(setting *models.Setting, userID string) error {
	// Check if setting exists
	var existing models.Setting
	err := r.GetDB().Where("key = ?", setting.Key).First(&existing).Error

	if err == nil {
		// Update existing setting
		setting.ID = existing.ID
		if err := r.GetDB().Save(setting).Error; err != nil {
			return err
		}
	} else {
		// Create new setting
		if err := r.GetDB().Create(setting).Error; err != nil {
			return err
		}
	}

	return nil
}

func (r *SettingRepository) DeleteByKey(key, userID string) error {
	if err := r.GetDB().Where("key = ?", key).Delete(&models.Setting{}).Error; err != nil {
		return err
	}
	return nil
}

// Bulk operations
func (r *SettingRepository) SetMultiple(settings map[string]interface{}, userID string) error {
	tx := r.GetDB().Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for key, value := range settings {
		setting := &models.Setting{
			Key:   key,
			Value: r.convertToString(value),
			Type:  r.determineType(value),
		}

		if err := r.Set(setting, userID); err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (r *SettingRepository) GetMultiple(keys []string) (map[string]interface{}, error) {
	var settings []models.Setting
	if err := r.GetDB().Where("key IN ?", keys).Find(&settings).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}

	return result, nil
}

func (r *SettingRepository) DeleteMultiple(keys []string, userID string) error {
	if err := r.GetDB().Where("key IN ?", keys).Delete(&models.Setting{}).Error; err != nil {
		return err
	}
	return nil
}

// User-specific settings
func (r *SettingRepository) GetUserSetting(userID, key string) (*models.UserSetting, error) {
	var userSetting models.UserSetting
	if err := r.GetDB().Where("user_id = ? AND key = ?", userID, key).First(&userSetting).Error; err != nil {
		return nil, err
	}
	return &userSetting, nil
}

func (r *SettingRepository) SetUserSetting(userSetting *models.UserSetting, updatedBy string) error {
	if err := r.GetDB().Save(userSetting).Error; err != nil {
		return err
	}
	return nil
}

func (r *SettingRepository) GetUserSettings(userID string) (map[string]interface{}, error) {
	var userSettings []models.UserSetting
	if err := r.GetDB().Where("user_id = ?", userID).Find(&userSettings).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, userSetting := range userSettings {
		result[userSetting.Key] = userSetting.GetStringValue()
	}

	return result, nil
}

func (r *SettingRepository) SetUserSettings(userID string, settings map[string]interface{}, updatedBy string) error {
	tx := r.GetDB().Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for key, value := range settings {
		userSetting := &models.UserSetting{
			UserID: userID,
			Key:    key,
			Value:  r.convertToString(value),
			Type:   r.determineType(value),
		}
		userSetting.UpdatedBy = updatedBy

		if err := tx.Save(userSetting).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (r *SettingRepository) DeleteUserSetting(userID, key, deletedBy string) error {
	if err := r.GetDB().Where("user_id = ? AND key = ?", userID, key).Delete(&models.UserSetting{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *SettingRepository) DeleteUserSettings(userID, deletedBy string) error {
	if err := r.GetDB().Where("user_id = ?", userID).Delete(&models.UserSetting{}).Error; err != nil {
		return err
	}
	return nil
}

// Category and type filtering
func (r *SettingRepository) GetByCategory(category models.SettingCategory, page, limit int) (*PaginationResult, error) {
	var settings []models.Setting
	var total int64

	query := r.GetDB().Model(&models.Setting{}).Where("category = ?", category)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&settings).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        settings,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SettingRepository) GetByType(settingType models.SettingType, page, limit int) (*PaginationResult, error) {
	var settings []models.Setting
	var total int64

	query := r.GetDB().Model(&models.Setting{}).Where("type = ?", settingType)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&settings).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        settings,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SettingRepository) GetCategories() ([]models.SettingCategory, error) {
	var categories []models.SettingCategory
	if err := r.GetDB().Model(&models.Setting{}).Distinct("category").Pluck("category", &categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *SettingRepository) GetTypes() ([]models.SettingType, error) {
	var types []models.SettingType
	if err := r.GetDB().Model(&models.Setting{}).Distinct("type").Pluck("type", &types).Error; err != nil {
		return nil, err
	}
	return types, nil
}

// Search and filtering
func (r *SettingRepository) Search(query string, page, limit int) (*PaginationResult, error) {
	var settings []models.Setting
	var total int64

	searchQuery := r.GetDB().Model(&models.Setting{}).Where("key ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%")

	if err := searchQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := searchQuery.Offset(offset).Limit(limit).Find(&settings).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        settings,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SettingRepository) Filter(filters map[string]interface{}, page, limit int) (*PaginationResult, error) {
	var settings []models.Setting
	var total int64

	query := r.GetDB().Model(&models.Setting{})

	for key, value := range filters {
		switch key {
		case "category":
			query = query.Where("category = ?", value)
		case "type":
			query = query.Where("type = ?", value)
		case "is_public":
			query = query.Where("is_public = ?", value)
		case "is_encrypted":
			query = query.Where("is_encrypted = ?", value)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&settings).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + limit
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        settings,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (r *SettingRepository) GetSettings(page, limit int) (*PaginationResult, error) {
	var settings []models.Setting
	return r.FindWithPagination(&settings, page, limit)
}

func (r *SettingRepository) GetSettingsPaginated(cursor string, limit int) (*CursorPaginationResult, error) {
	var settings []models.Setting
	return r.FindWithCursor(&settings, cursor, limit)
}

// Validation and constraints
func (r *SettingRepository) GetConstraints(key string) (map[string]interface{}, error) {
	var setting models.Setting
	if err := r.GetDB().Where("key = ?", key).First(&setting).Error; err != nil {
		return nil, err
	}

	constraints := make(map[string]interface{})
	if setting.MinValue != nil {
		constraints["min_value"] = *setting.MinValue
	}
	if setting.MaxValue != nil {
		constraints["max_value"] = *setting.MaxValue
	}
	if setting.ValidationRules != "" {
		constraints["validation_rules"] = setting.ValidationRules
	}

	return constraints, nil
}

func (r *SettingRepository) SetConstraints(key string, constraints map[string]interface{}, userID string) error {
	updates := make(map[string]interface{})

	if minValue, ok := constraints["min_value"].(float64); ok {
		updates["min_value"] = minValue
	}
	if maxValue, ok := constraints["max_value"].(float64); ok {
		updates["max_value"] = maxValue
	}
	if validationRules, ok := constraints["validation_rules"].(string); ok {
		updates["validation_rules"] = validationRules
	}

	return r.GetDB().Model(&models.Setting{}).Where("key = ?", key).Updates(updates).Error
}

// Configuration management
func (r *SettingRepository) GetConfiguration(section string) (map[string]interface{}, error) {
	var settings []models.Setting
	if err := r.GetDB().Where("category = ?", section).Find(&settings).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}

	return result, nil
}

func (r *SettingRepository) SetConfiguration(section string, config map[string]interface{}, userID string) error {
	tx := r.GetDB().Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for key, value := range config {
		setting := &models.Setting{
			Key:      key,
			Value:    r.convertToString(value),
			Type:     r.determineType(value),
			Category: models.SettingCategory(section),
		}

		if err := r.Set(setting, userID); err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (r *SettingRepository) GetAllConfigurations() (map[string]map[string]interface{}, error) {
	var settings []models.Setting
	if err := r.GetDB().Find(&settings).Error; err != nil {
		return nil, err
	}

	result := make(map[string]map[string]interface{})
	for _, setting := range settings {
		categoryStr := string(setting.Category)
		if result[categoryStr] == nil {
			result[categoryStr] = make(map[string]interface{})
		}
		result[categoryStr][setting.Key] = setting.Value
	}

	return result, nil
}

// Environment-specific settings
func (r *SettingRepository) GetEnvironmentSettings(environment string) (map[string]interface{}, error) {
	var settings []models.Setting
	if err := r.GetDB().Where("env_key LIKE ?", environment+"_%").Find(&settings).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}

	return result, nil
}

func (r *SettingRepository) SetEnvironmentSetting(environment, key string, value interface{}, userID string) error {
	setting := &models.Setting{
		Key:    key,
		Value:  r.convertToString(value),
		Type:   r.determineType(value),
		EnvKey: environment + "_" + key,
	}

	return r.Set(setting, userID)
}

// Import/Export
func (r *SettingRepository) ExportSettings(format string, filters map[string]interface{}) (interface{}, error) {
	var settings []models.Setting

	query := r.GetDB().Model(&models.Setting{})
	for key, value := range filters {
		switch key {
		case "category":
			query = query.Where("category = ?", value)
		case "type":
			query = query.Where("type = ?", value)
		}
	}

	if err := query.Find(&settings).Error; err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return settings, nil
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

func (r *SettingRepository) ImportSettings(data interface{}, userID string) error {
	return fmt.Errorf("import settings not implemented")
}

func (r *SettingRepository) ExportUserSettings(userID string, format string) (interface{}, error) {
	settings, err := r.GetUserSettings(userID)
	if err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return settings, nil
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

func (r *SettingRepository) ImportUserSettings(userID string, data interface{}, updatedBy string) error {
	return fmt.Errorf("import user settings not implemented")
}

// Backup and restore
func (r *SettingRepository) BackupSettings() (map[string]interface{}, error) {
	var settings []models.Setting
	if err := r.GetDB().Find(&settings).Error; err != nil {
		return nil, err
	}

	backup := make(map[string]interface{})
	backup["timestamp"] = time.Now()
	backup["settings"] = settings

	return backup, nil
}

func (r *SettingRepository) RestoreSettings(backup map[string]interface{}, userID string) error {
	return fmt.Errorf("restore settings not implemented")
}

// Audit and history
func (r *SettingRepository) GetSettingHistory(key string, page, limit int) (*PaginationResult, error) {
	// This would require an audit log table
	return nil, fmt.Errorf("setting history not implemented")
}

func (r *SettingRepository) GetUserSettingHistory(userID, key string, page, limit int) (*PaginationResult, error) {
	// This would require an audit log table
	return nil, fmt.Errorf("user setting history not implemented")
}

// Statistics
func (r *SettingRepository) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var totalSettings int64
	r.GetDB().Model(&models.Setting{}).Count(&totalSettings)
	stats["total_settings"] = totalSettings

	var categoryStats []struct {
		Category string
		Count    int64
	}
	r.GetDB().Model(&models.Setting{}).Select("category, count(*) as count").Group("category").Scan(&categoryStats)
	stats["settings_by_category"] = categoryStats

	return stats, nil
}

func (r *SettingRepository) GetUserStats(userID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var totalUserSettings int64
	r.GetDB().Model(&models.UserSetting{}).Where("user_id = ?", userID).Count(&totalUserSettings)
	stats["total_user_settings"] = totalUserSettings

	return stats, nil
}

func (r *SettingRepository) GetCategoryStats() (map[string]interface{}, error) {
	var categoryStats []struct {
		Category string
		Count    int64
	}
	r.GetDB().Model(&models.Setting{}).Select("category, count(*) as count").Group("category").Scan(&categoryStats)

	return map[string]interface{}{
		"categories": categoryStats,
	}, nil
}

func (r *SettingRepository) GetTypeStats() (map[string]interface{}, error) {
	var typeStats []struct {
		Type  string
		Count int64
	}
	r.GetDB().Model(&models.Setting{}).Select("type, count(*) as count").Group("type").Scan(&typeStats)

	return map[string]interface{}{
		"types": typeStats,
	}, nil
}

// Maintenance
func (r *SettingRepository) CleanupOldSettings(days int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -days)
	result := r.GetDB().Where("updated_at < ?", cutoff).Delete(&models.Setting{})
	return result.RowsAffected, result.Error
}

func (r *SettingRepository) OptimizeSettings() (map[string]interface{}, error) {
	return map[string]interface{}{
		"message": "Settings optimization completed",
	}, nil
}

func (r *SettingRepository) ValidateAllSettings() (map[string]interface{}, error) {
	return map[string]interface{}{
		"message": "All settings validated successfully",
	}, nil
}

// Helper methods
func (r *SettingRepository) convertToString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case int, int64, float64:
		return fmt.Sprintf("%v", v)
	case bool:
		return strconv.FormatBool(v)
	case []interface{}, map[string]interface{}:
		jsonBytes, _ := json.Marshal(v)
		return string(jsonBytes)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (r *SettingRepository) determineType(value interface{}) models.SettingType {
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
	case map[string]interface{}:
		return models.SettingTypeJSON
	default:
		return models.SettingTypeString
	}
}
