package factories

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// SettingFactory provides factory methods for creating Setting models
type SettingFactory struct {
	count      int
	states     []string
	attributes map[string]interface{}
	sequences  map[string]func(int) interface{}
}

// NewSettingFactory creates a new SettingFactory instance
func NewSettingFactory() *SettingFactory {
	return &SettingFactory{
		count:      1,
		states:     []string{},
		attributes: make(map[string]interface{}),
		sequences:  make(map[string]func(int) interface{}),
	}
}

// Count sets the number of models to create
func (f *SettingFactory) Count(count int) *SettingFactory {
	f.count = count
	return f
}

// State applies a predefined state to the factory
func (f *SettingFactory) State(state string) *SettingFactory {
	f.states = append(f.states, state)
	return f
}

// With sets custom attributes for the factory
func (f *SettingFactory) With(attributes map[string]interface{}) *SettingFactory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Sequence defines a sequence function for an attribute
func (f *SettingFactory) Sequence(attribute string, fn func(int) interface{}) *SettingFactory {
	f.sequences[attribute] = fn
	return f
}

// Make creates models without persisting them
func (f *SettingFactory) Make() []*models.Setting {
	settings := make([]*models.Setting, f.count)
	for i := 0; i < f.count; i++ {
		settings[i] = f.makeOne(i + 1)
	}
	return settings
}

// MakeOne creates a single model without persisting it
func (f *SettingFactory) MakeOne(index int) *models.Setting {
	return f.makeOne(index)
}

// Create creates and persists models to the database
func (f *SettingFactory) Create() []*models.Setting {
	settings := f.Make()
	// Here you would typically save to database
	return settings
}

// CreateOne creates and persists a single model to the database
func (f *SettingFactory) CreateOne() *models.Setting {
	setting := f.makeOne(1)
	// Here you would typically save to database
	return setting
}

// makeOne creates a single setting model
func (f *SettingFactory) makeOne(index int) *models.Setting {
	now := time.Now()

	setting := &models.Setting{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			CreatedBy: f.getCreatedBy(),
			UpdatedAt: now,
			UpdatedBy: f.getCreatedBy(),
		},
		Key:             f.getKey(index),
		Name:            f.getName(index),
		Description:     f.getDescription(),
		Category:        f.getCategory(),
		Value:           f.getValue(),
		DefaultValue:    f.getDefaultValue(),
		Type:            f.getType(),
		ValidationRules: f.getValidationRules(),
		IsPublic:        f.getIsPublic(),
		IsEditable:      f.getIsEditable(),
		RequiresRestart: f.getRequiresRestart(),
		Group:           f.getGroup(),
		Order:           f.getOrder(),
		HelpText:        f.getHelpText(),
		EnvKey:          f.getEnvKey(),
	}

	// Apply custom attributes
	f.applyCustomAttributes(setting, index)

	// Apply states
	f.applyStates(setting)

	return setting
}

// Default attribute generators
func (f *SettingFactory) getKey(index int) string {
	if fn, exists := f.sequences["key"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["key"]; exists {
		return val.(string)
	}
	keys := []string{
		"app.name", "app.url", "app.timezone", "app.locale",
		"mail.driver", "mail.host", "mail.port", "mail.from",
		"cache.driver", "cache.ttl", "cache.prefix",
		"session.lifetime", "session.driver", "session.cookie",
		"security.password_min_length", "security.2fa_enabled", "security.login_attempts",
		"ui.theme", "ui.language", "ui.items_per_page",
		"notification.email_enabled", "notification.sms_enabled", "notification.push_enabled",
		"backup.enabled", "backup.frequency", "backup.retention",
	}
	return fmt.Sprintf("%s_%d", randomString(keys), index)
}

func (f *SettingFactory) getName(index int) string {
	if val, exists := f.attributes["name"]; exists {
		return val.(string)
	}
	names := []string{
		"Application Name", "Site URL", "Default Timezone", "Default Language",
		"Mail Driver", "Mail Host", "Mail Port", "From Address",
		"Cache Driver", "Cache TTL", "Cache Prefix",
		"Session Lifetime", "Session Driver", "Session Cookie",
		"Password Min Length", "2FA Enabled", "Login Attempts",
		"UI Theme", "UI Language", "Items Per Page",
		"Email Notifications", "SMS Notifications", "Push Notifications",
		"Backup Enabled", "Backup Frequency", "Backup Retention",
	}
	return randomString(names)
}

func (f *SettingFactory) getValue() string {
	if val, exists := f.attributes["value"]; exists {
		return fmt.Sprintf("%v", val)
	}

	settingType := f.getType()
	switch settingType {
	case models.SettingTypeString:
		return "default_value"
	case models.SettingTypeInteger:
		return fmt.Sprintf("%d", rand.Intn(100))
	case models.SettingTypeFloat:
		return fmt.Sprintf("%.2f", rand.Float64()*100)
	case models.SettingTypeBoolean:
		return fmt.Sprintf("%t", rand.Float64() < 0.5)
	case models.SettingTypeJSON:
		jsonData := map[string]interface{}{
			"key":   "value",
			"count": rand.Intn(10),
		}
		jsonBytes, _ := json.Marshal(jsonData)
		return string(jsonBytes)
	case models.SettingTypeArray:
		arrayData := []interface{}{"item1", "item2", "item3"}
		jsonBytes, _ := json.Marshal(arrayData)
		return string(jsonBytes)
	default:
		return "default_value"
	}
}

func (f *SettingFactory) getDefaultValue() string {
	if val, exists := f.attributes["default_value"]; exists {
		return fmt.Sprintf("%v", val)
	}
	return "default"
}

func (f *SettingFactory) getType() models.SettingType {
	if val, exists := f.attributes["type"]; exists {
		return val.(models.SettingType)
	}
	types := []models.SettingType{
		models.SettingTypeString,
		models.SettingTypeInteger,
		models.SettingTypeFloat,
		models.SettingTypeBoolean,
		models.SettingTypeJSON,
		models.SettingTypeArray,
	}
	return types[rand.Intn(len(types))]
}

func (f *SettingFactory) getCategory() models.SettingCategory {
	if val, exists := f.attributes["category"]; exists {
		return val.(models.SettingCategory)
	}
	categories := []models.SettingCategory{
		models.SettingCategoryGeneral,
		models.SettingCategorySecurity,
		models.SettingCategoryNotification,
		models.SettingCategoryEmail,
		models.SettingCategoryStorage,
		models.SettingCategoryCache,
		models.SettingCategoryDatabase,
		models.SettingCategoryAPI,
		models.SettingCategoryTheme,
		models.SettingCategoryLocalization,
	}
	return categories[rand.Intn(len(categories))]
}

func (f *SettingFactory) getDescription() string {
	if val, exists := f.attributes["description"]; exists {
		return val.(string)
	}
	descriptions := []string{
		"Application configuration setting",
		"Security related configuration",
		"User interface preference",
		"Email notification setting",
		"Cache configuration option",
		"Session management setting",
		"API configuration parameter",
		"Backup and restore setting",
		"Logging configuration",
		"Performance optimization setting",
		"Integration configuration",
		"Localization setting",
	}
	return randomString(descriptions)
}

func (f *SettingFactory) getValidationRules() string {
	if val, exists := f.attributes["validation_rules"]; exists {
		return val.(string)
	}
	rules := []string{
		"required|string|max:255",
		"required|integer|min:1|max:100",
		"required|boolean",
		"required|email",
		"required|url",
		"required|numeric|min:0",
		"required|array",
		"required|json",
	}
	return randomString(rules)
}

func (f *SettingFactory) getIsPublic() bool {
	if val, exists := f.attributes["is_public"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.3 // 30% chance of being public
}

func (f *SettingFactory) getIsEditable() bool {
	if val, exists := f.attributes["is_editable"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.8 // 80% chance of being editable
}

func (f *SettingFactory) getRequiresRestart() bool {
	if val, exists := f.attributes["requires_restart"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.2 // 20% chance of requiring restart
}

func (f *SettingFactory) getGroup() string {
	if val, exists := f.attributes["group"]; exists {
		return val.(string)
	}
	groups := []string{
		"application", "database", "mail", "cache", "session",
		"security", "ui", "api", "backup", "logging", "performance",
	}
	return randomString(groups)
}

func (f *SettingFactory) getOrder() int {
	if val, exists := f.attributes["order"]; exists {
		return val.(int)
	}
	return rand.Intn(100)
}

func (f *SettingFactory) getHelpText() string {
	if val, exists := f.attributes["help_text"]; exists {
		return val.(string)
	}
	helpTexts := []string{
		"This setting controls the application behavior",
		"Configure this option to customize the feature",
		"Set this value to enable or disable the functionality",
		"This parameter affects system performance",
		"Changing this setting may require a restart",
		"Use this option to customize the user experience",
		"This configuration affects security settings",
		"Set this value to control notification behavior",
	}
	return randomString(helpTexts)
}

func (f *SettingFactory) getEnvKey() string {
	if val, exists := f.attributes["env_key"]; exists {
		return val.(string)
	}
	// Sometimes return empty (no env override)
	if rand.Float64() < 0.5 {
		return ""
	}

	envKeys := []string{
		"APP_NAME", "APP_URL", "APP_TIMEZONE", "APP_LOCALE",
		"MAIL_DRIVER", "MAIL_HOST", "MAIL_PORT", "MAIL_FROM",
		"CACHE_DRIVER", "CACHE_TTL", "CACHE_PREFIX",
		"SESSION_LIFETIME", "SESSION_DRIVER", "SESSION_COOKIE",
		"PASSWORD_MIN_LENGTH", "TWO_FA_ENABLED", "LOGIN_ATTEMPTS",
		"UI_THEME", "UI_LANGUAGE", "ITEMS_PER_PAGE",
	}
	return randomString(envKeys)
}

func (f *SettingFactory) getCreatedBy() string {
	if val, exists := f.attributes["created_by"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *SettingFactory) applyCustomAttributes(setting *models.Setting, index int) {
	// Apply sequence functions
	for attr, fn := range f.sequences {
		value := fn(index)
		switch attr {
		case "key":
			setting.Key = value.(string)
		case "name":
			setting.Name = value.(string)
		case "value":
			setting.Value = fmt.Sprintf("%v", value)
		case "type":
			setting.Type = value.(models.SettingType)
		case "category":
			setting.Category = value.(models.SettingCategory)
		}
	}

	// Apply direct attributes
	for attr, value := range f.attributes {
		switch attr {
		case "key":
			setting.Key = value.(string)
		case "name":
			setting.Name = value.(string)
		case "value":
			setting.Value = fmt.Sprintf("%v", value)
		case "default_value":
			setting.DefaultValue = fmt.Sprintf("%v", value)
		case "type":
			setting.Type = value.(models.SettingType)
		case "category":
			setting.Category = value.(models.SettingCategory)
		case "description":
			setting.Description = value.(string)
		case "validation_rules":
			setting.ValidationRules = value.(string)
		case "is_public":
			setting.IsPublic = value.(bool)
		case "is_editable":
			setting.IsEditable = value.(bool)
		case "requires_restart":
			setting.RequiresRestart = value.(bool)
		case "group":
			setting.Group = value.(string)
		case "order":
			setting.Order = value.(int)
		case "help_text":
			setting.HelpText = value.(string)
		case "env_key":
			setting.EnvKey = value.(string)
		}
	}
}

func (f *SettingFactory) applyStates(setting *models.Setting) {
	for _, state := range f.states {
		switch state {
		case "global":
			setting.IsPublic = true
			setting.Group = "system"
		case "user":
			setting.IsPublic = false
			setting.Group = "user"
		case "public":
			setting.IsPublic = true
		case "private":
			setting.IsPublic = false
		case "readonly":
			setting.IsEditable = false
		case "string":
			setting.Type = models.SettingTypeString
			setting.Value = "sample_string_value"
		case "integer":
			setting.Type = models.SettingTypeInteger
			setting.Value = fmt.Sprintf("%d", rand.Intn(100))
		case "float":
			setting.Type = models.SettingTypeFloat
			setting.Value = fmt.Sprintf("%.2f", rand.Float64()*100)
		case "boolean":
			setting.Type = models.SettingTypeBoolean
			setting.Value = fmt.Sprintf("%t", rand.Float64() < 0.5)
		case "json":
			setting.Type = models.SettingTypeJSON
			jsonData := map[string]interface{}{
				"enabled": true,
				"count":   rand.Intn(10),
			}
			jsonBytes, _ := json.Marshal(jsonData)
			setting.Value = string(jsonBytes)
		case "array":
			setting.Type = models.SettingTypeArray
			arrayData := []interface{}{"option1", "option2", "option3"}
			jsonBytes, _ := json.Marshal(arrayData)
			setting.Value = string(jsonBytes)
		case "security":
			setting.Category = models.SettingCategorySecurity
			setting.Key = "security_setting"
			setting.Type = models.SettingTypeBoolean
			setting.Value = "true"
		case "ui":
			setting.Category = models.SettingCategoryTheme
			setting.Key = "ui_setting"
			setting.Type = models.SettingTypeString
			setting.Value = "dark"
		case "email":
			setting.Category = models.SettingCategoryEmail
			setting.Key = "email_setting"
			setting.Type = models.SettingTypeString
			setting.Value = "smtp.example.com"
		case "cache":
			setting.Category = models.SettingCategoryCache
			setting.Key = "cache_setting"
			setting.Type = models.SettingTypeInteger
			setting.Value = "3600"
		case "api":
			setting.Category = models.SettingCategoryAPI
			setting.Key = "api_setting"
			setting.Type = models.SettingTypeString
			setting.Value = "v1"
		}
	}
}

// State methods
func (f *SettingFactory) Global() *SettingFactory {
	return f.State("global")
}

func (f *SettingFactory) User() *SettingFactory {
	return f.State("user")
}

func (f *SettingFactory) Public() *SettingFactory {
	return f.State("public")
}

func (f *SettingFactory) Private() *SettingFactory {
	return f.State("private")
}

func (f *SettingFactory) Readonly() *SettingFactory {
	return f.State("readonly")
}

func (f *SettingFactory) Editable() *SettingFactory {
	return f.State("editable")
}

func (f *SettingFactory) StringType() *SettingFactory {
	return f.State("string")
}

func (f *SettingFactory) IntegerType() *SettingFactory {
	return f.State("integer")
}

func (f *SettingFactory) BooleanType() *SettingFactory {
	return f.State("boolean")
}

func (f *SettingFactory) JsonType() *SettingFactory {
	return f.State("json")
}

func (f *SettingFactory) Security() *SettingFactory {
	return f.State("security")
}

func (f *SettingFactory) UI() *SettingFactory {
	return f.State("ui")
}

func (f *SettingFactory) Email() *SettingFactory {
	return f.State("email")
}

func (f *SettingFactory) Cache() *SettingFactory {
	return f.State("cache")
}

func (f *SettingFactory) API() *SettingFactory {
	return f.State("api")
}

// Helper methods
func (f *SettingFactory) WithKey(key string) *SettingFactory {
	return f.With(map[string]interface{}{"key": key})
}

func (f *SettingFactory) WithValue(value interface{}) *SettingFactory {
	return f.With(map[string]interface{}{"value": value})
}

func (f *SettingFactory) WithCategory(category models.SettingCategory) *SettingFactory {
	return f.With(map[string]interface{}{"category": category})
}

func (f *SettingFactory) WithType(settingType models.SettingType) *SettingFactory {
	return f.With(map[string]interface{}{"type": settingType})
}

func (f *SettingFactory) SequentialKeys(prefix string) *SettingFactory {
	return f.Sequence("key", func(index int) interface{} {
		return fmt.Sprintf("%s_%d", prefix, index)
	})
}

func (f *SettingFactory) SequentialValues(prefix string) *SettingFactory {
	return f.Sequence("value", func(index int) interface{} {
		return fmt.Sprintf("%s_%d", prefix, index)
	})
}

// WithGroup creates settings with specific group
func (f *SettingFactory) WithGroup(group string) *SettingFactory {
	return f.With(map[string]interface{}{"group": group})
}

// ForUser creates user-specific settings
func (f *SettingFactory) ForUser(userID string) *SettingFactory {
	return f.With(map[string]interface{}{
		"created_by": userID,
		"updated_by": userID,
		"group":      "user",
	}).State("user")
}
