package models

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// SettingType represents the type of setting value
type SettingType string

const (
	SettingTypeString  SettingType = "string"
	SettingTypeInteger SettingType = "integer"
	SettingTypeFloat   SettingType = "float"
	SettingTypeBoolean SettingType = "boolean"
	SettingTypeJSON    SettingType = "json"
	SettingTypeArray   SettingType = "array"
)

// SettingCategory represents the category of a setting
type SettingCategory string

const (
	SettingCategoryGeneral      SettingCategory = "general"
	SettingCategorySecurity     SettingCategory = "security"
	SettingCategoryNotification SettingCategory = "notification"
	SettingCategoryEmail        SettingCategory = "email"
	SettingCategoryStorage      SettingCategory = "storage"
	SettingCategoryCache        SettingCategory = "cache"
	SettingCategoryDatabase     SettingCategory = "database"
	SettingCategoryAPI          SettingCategory = "api"
	SettingCategoryTheme        SettingCategory = "theme"
	SettingCategoryLocalization SettingCategory = "localization"
)

// Setting represents a system setting
type Setting struct {
	BaseModel

	// Setting identification
	Key         string          `json:"key" gorm:"unique;not null;index"`
	Name        string          `json:"name" gorm:"not null"`
	Description string          `json:"description"`
	Category    SettingCategory `json:"category" gorm:"not null;index"`

	// Value information
	Value        string      `json:"value" gorm:"type:text"`
	DefaultValue string      `json:"default_value" gorm:"type:text"`
	Type         SettingType `json:"type" gorm:"not null"`

	// Validation and constraints
	ValidationRules string   `json:"validation_rules" gorm:"type:text"`
	Options         string   `json:"options" gorm:"type:text"` // JSON array of possible values
	MinValue        *float64 `json:"min_value,omitempty"`
	MaxValue        *float64 `json:"max_value,omitempty"`

	// Metadata
	IsPublic        bool   `json:"is_public" gorm:"default:false;index"`
	IsEditable      bool   `json:"is_editable" gorm:"default:true;index"`
	RequiresRestart bool   `json:"requires_restart" gorm:"default:false"`
	Group           string `json:"group" gorm:"index"`
	Order           int    `json:"order" gorm:"default:0"`

	// Help and documentation
	HelpText string `json:"help_text" gorm:"type:text"`
	Examples string `json:"examples" gorm:"type:text"`

	// Environment override
	EnvKey string `json:"env_key"` // Environment variable key that can override this setting
}

// TableName returns the table name for the Setting model
func (Setting) TableName() string {
	return "settings"
}

// BeforeCreate hook to generate ULID
func (s *Setting) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = ulid.Make().String()
	}
	return nil
}

// GetStringValue returns the setting value as a string
func (s *Setting) GetStringValue() string {
	if s.Value == "" {
		return s.DefaultValue
	}
	return s.Value
}

// GetIntValue returns the setting value as an integer
func (s *Setting) GetIntValue() (int, error) {
	value := s.GetStringValue()
	return strconv.Atoi(value)
}

// GetInt64Value returns the setting value as an int64
func (s *Setting) GetInt64Value() (int64, error) {
	value := s.GetStringValue()
	return strconv.ParseInt(value, 10, 64)
}

// GetFloatValue returns the setting value as a float64
func (s *Setting) GetFloatValue() (float64, error) {
	value := s.GetStringValue()
	return strconv.ParseFloat(value, 64)
}

// GetBoolValue returns the setting value as a boolean
func (s *Setting) GetBoolValue() (bool, error) {
	value := s.GetStringValue()
	return strconv.ParseBool(value)
}

// GetJSONValue returns the setting value as parsed JSON
func (s *Setting) GetJSONValue(v interface{}) error {
	value := s.GetStringValue()
	return json.Unmarshal([]byte(value), v)
}

// GetArrayValue returns the setting value as a string slice
func (s *Setting) GetArrayValue() ([]string, error) {
	var array []string
	err := s.GetJSONValue(&array)
	return array, err
}

// SetValue sets the setting value with type validation
func (s *Setting) SetValue(value interface{}) error {
	switch s.Type {
	case SettingTypeString:
		s.Value = fmt.Sprintf("%v", value)
	case SettingTypeInteger:
		if i, ok := value.(int); ok {
			s.Value = strconv.Itoa(i)
		} else if i64, ok := value.(int64); ok {
			s.Value = strconv.FormatInt(i64, 10)
		} else {
			return fmt.Errorf("invalid integer value")
		}
	case SettingTypeFloat:
		if f, ok := value.(float64); ok {
			s.Value = strconv.FormatFloat(f, 'f', -1, 64)
		} else {
			return fmt.Errorf("invalid float value")
		}
	case SettingTypeBoolean:
		if b, ok := value.(bool); ok {
			s.Value = strconv.FormatBool(b)
		} else {
			return fmt.Errorf("invalid boolean value")
		}
	case SettingTypeJSON, SettingTypeArray:
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("invalid JSON value: %w", err)
		}
		s.Value = string(jsonBytes)
	default:
		return fmt.Errorf("unknown setting type: %s", s.Type)
	}
	return nil
}

// IsDefault checks if the setting is using its default value
func (s *Setting) IsDefault() bool {
	return s.Value == "" || s.Value == s.DefaultValue
}

// Reset resets the setting to its default value
func (s *Setting) Reset() {
	s.Value = s.DefaultValue
}

// GetOptions returns the available options for this setting
func (s *Setting) GetOptions() ([]string, error) {
	if s.Options == "" {
		return []string{}, nil
	}
	var options []string
	err := json.Unmarshal([]byte(s.Options), &options)
	return options, err
}

// SetOptions sets the available options for this setting
func (s *Setting) SetOptions(options []string) error {
	jsonBytes, err := json.Marshal(options)
	if err != nil {
		return err
	}
	s.Options = string(jsonBytes)
	return nil
}

// UserSetting represents a user-specific setting override
type UserSetting struct {
	BaseModel

	// User reference
	UserID string `json:"user_id" gorm:"type:char(26);not null;index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Setting identification
	Key          string          `json:"key" gorm:"not null;index"`
	Name         string          `json:"name" gorm:"not null"`
	Description  string          `json:"description"`
	Category     SettingCategory `json:"category" gorm:"not null;index"`
	Type         SettingType     `json:"type" gorm:"not null"`
	Value        string          `json:"value"`
	DefaultValue string          `json:"default_value"`

	// Validation and constraints
	ValidationRules string                 `json:"validation_rules"`
	Constraints     map[string]interface{} `json:"constraints" gorm:"type:jsonb"`
	Options         []string               `json:"options" gorm:"type:jsonb"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata" gorm:"type:jsonb"`

	// User setting specific fields
	IsPersonal bool `json:"is_personal" gorm:"default:true"`  // Personal vs shared settings
	IsOverride bool `json:"is_override" gorm:"default:false"` // Override global setting
	IsLocked   bool `json:"is_locked" gorm:"default:false"`   // Cannot be changed by user
	IsVisible  bool `json:"is_visible" gorm:"default:true"`   // Visible in UI
	IsRequired bool `json:"is_required" gorm:"default:false"` // Required setting

	// Organization/Environment specific
	Environment string `json:"environment" gorm:"index"`
	Scope       string `json:"scope" gorm:"default:'user'"` // user, tenant, organization

	// Inheritance
	InheritsFrom *string  `json:"inherits_from,omitempty" gorm:"type:char(26)"`
	Parent       *Setting `json:"parent,omitempty" gorm:"foreignKey:InheritsFrom"`
}

// TableName returns the table name for the UserSetting model
func (UserSetting) TableName() string {
	return "user_settings"
}

// BeforeCreate hook to generate ULID for new records
func (us *UserSetting) BeforeCreate(tx *gorm.DB) error {
	if us.ID == "" {
		us.ID = ulid.Make().String()
	}
	return nil
}

// GetStringValue returns the setting value as a string
func (us *UserSetting) GetStringValue() string {
	if us.Value == "" {
		return us.DefaultValue
	}
	return us.Value
}

// GetIntValue returns the setting value as an integer
func (us *UserSetting) GetIntValue() (int64, error) {
	value := us.GetStringValue()
	if value == "" {
		return 0, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

// GetFloatValue returns the setting value as a float
func (us *UserSetting) GetFloatValue() (float64, error) {
	value := us.GetStringValue()
	if value == "" {
		return 0, nil
	}
	return strconv.ParseFloat(value, 64)
}

// GetBoolValue returns the setting value as a boolean
func (us *UserSetting) GetBoolValue() (bool, error) {
	value := us.GetStringValue()
	if value == "" {
		return false, nil
	}
	return strconv.ParseBool(value)
}

// GetJSONValue returns the setting value as parsed JSON
func (us *UserSetting) GetJSONValue() (map[string]interface{}, error) {
	value := us.GetStringValue()
	if value == "" {
		return nil, nil
	}

	var result map[string]interface{}
	err := json.Unmarshal([]byte(value), &result)
	return result, err
}

// GetArrayValue returns the setting value as a string array
func (us *UserSetting) GetArrayValue() ([]string, error) {
	value := us.GetStringValue()
	if value == "" {
		return nil, nil
	}

	var result []string
	err := json.Unmarshal([]byte(value), &result)
	return result, err
}

// SetValue sets the setting value with type validation
func (us *UserSetting) SetValue(value interface{}) error {
	switch us.Type {
	case SettingTypeString:
		us.Value = fmt.Sprintf("%v", value)
	case SettingTypeInteger:
		if _, err := strconv.ParseInt(fmt.Sprintf("%v", value), 10, 64); err != nil {
			return fmt.Errorf("invalid integer value: %v", value)
		}
		us.Value = fmt.Sprintf("%v", value)
	case SettingTypeFloat:
		if _, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64); err != nil {
			return fmt.Errorf("invalid float value: %v", value)
		}
		us.Value = fmt.Sprintf("%v", value)
	case SettingTypeBoolean:
		if _, err := strconv.ParseBool(fmt.Sprintf("%v", value)); err != nil {
			return fmt.Errorf("invalid boolean value: %v", value)
		}
		us.Value = fmt.Sprintf("%v", value)
	case SettingTypeJSON:
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("invalid JSON value: %v", err)
		}
		us.Value = string(jsonBytes)
	case SettingTypeArray:
		arrayBytes, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("invalid array value: %v", err)
		}
		us.Value = string(arrayBytes)
	default:
		us.Value = fmt.Sprintf("%v", value)
	}

	return us.ValidateValue()
}

// ValidateValue validates the setting value against constraints
func (us *UserSetting) ValidateValue() error {
	if us.IsRequired && us.Value == "" && us.DefaultValue == "" {
		return fmt.Errorf("setting %s is required but has no value", us.Key)
	}

	// Validate against options if provided
	if len(us.Options) > 0 {
		value := us.GetStringValue()
		for _, option := range us.Options {
			if option == value {
				return nil
			}
		}
		return fmt.Errorf("value %s is not in allowed options: %v", value, us.Options)
	}

	// Validate against constraints
	if us.Constraints != nil {
		return us.validateConstraints()
	}

	return nil
}

// validateConstraints validates the setting value against defined constraints
func (us *UserSetting) validateConstraints() error {
	value := us.GetStringValue()

	// Min/Max length for strings
	if minLen, exists := us.Constraints["min_length"]; exists {
		if min, ok := minLen.(float64); ok && float64(len(value)) < min {
			return fmt.Errorf("value length %d is less than minimum %v", len(value), min)
		}
	}

	if maxLen, exists := us.Constraints["max_length"]; exists {
		if max, ok := maxLen.(float64); ok && float64(len(value)) > max {
			return fmt.Errorf("value length %d is greater than maximum %v", len(value), max)
		}
	}

	// Min/Max value for numbers
	if us.Type == SettingTypeInteger || us.Type == SettingTypeFloat {
		var numValue float64
		var err error

		if us.Type == SettingTypeInteger {
			intVal, parseErr := strconv.ParseInt(value, 10, 64)
			if parseErr != nil {
				return parseErr
			}
			numValue = float64(intVal)
		} else {
			numValue, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return err
			}
		}

		if minVal, exists := us.Constraints["min_value"]; exists {
			if min, ok := minVal.(float64); ok && numValue < min {
				return fmt.Errorf("value %v is less than minimum %v", numValue, min)
			}
		}

		if maxVal, exists := us.Constraints["max_value"]; exists {
			if max, ok := maxVal.(float64); ok && numValue > max {
				return fmt.Errorf("value %v is greater than maximum %v", numValue, max)
			}
		}
	}

	// Pattern validation for strings
	if pattern, exists := us.Constraints["pattern"]; exists {
		if patternStr, ok := pattern.(string); ok {
			matched, err := regexp.MatchString(patternStr, value)
			if err != nil {
				return fmt.Errorf("invalid pattern: %v", err)
			}
			if !matched {
				return fmt.Errorf("value does not match required pattern")
			}
		}
	}

	return nil
}

// IsUsingDefault checks if the setting is using its default value
func (us *UserSetting) IsUsingDefault() bool {
	return us.Value == "" || us.Value == us.DefaultValue
}

// ResetToDefault resets the setting to its default value
func (us *UserSetting) ResetToDefault() {
	us.Value = us.DefaultValue
}

// CanUserModify checks if the user can modify this setting
func (us *UserSetting) CanUserModify() bool {
	return !us.IsLocked
}

// GetEffectiveValue returns the effective value (considering inheritance)
func (s *Setting) GetEffectiveValue() string {
	if s.Value != "" {
		return s.Value
	}

	return s.DefaultValue
}

// GetConstraint gets a specific constraint value
func (us *UserSetting) GetConstraint(key string) interface{} {
	if us.Constraints == nil {
		return nil
	}
	return us.Constraints[key]
}

// SetConstraint sets a specific constraint value
func (us *UserSetting) SetConstraint(key string, value interface{}) {
	if us.Constraints == nil {
		us.Constraints = make(map[string]interface{})
	}
	us.Constraints[key] = value
}

// GetMetadata gets a metadata value
func (us *UserSetting) GetMetadata(key string) interface{} {
	if us.Metadata == nil {
		return nil
	}
	return us.Metadata[key]
}

// SetMetadata sets a metadata value
func (us *UserSetting) SetMetadata(key string, value interface{}) {
	if us.Metadata == nil {
		us.Metadata = make(map[string]interface{})
	}
	us.Metadata[key] = value
}

// GetFullKey returns the full key including user scope
func (us *UserSetting) GetFullKey() string {
	return fmt.Sprintf("user:%s:%s", us.UserID, us.Key)
}

// IsInherited checks if this setting inherits from a parent
func (us *UserSetting) IsInherited() bool {
	return us.InheritsFrom != nil
}

// GetEffectiveValue returns the effective value (considering inheritance)
func (us *UserSetting) GetEffectiveValue() string {
	if us.Value != "" {
		return us.Value
	}

	if us.DefaultValue != "" {
		return us.DefaultValue
	}

	// If inherits from a parent setting and no value is set
	if us.Parent != nil {
		return us.Parent.GetEffectiveValue()
	}

	return ""
}

// SettingGroup represents a group of related settings
type SettingGroup struct {
	BaseModel

	// Group information
	Name        string          `json:"name" gorm:"unique;not null"`
	DisplayName string          `json:"display_name" gorm:"not null"`
	Description string          `json:"description"`
	Category    SettingCategory `json:"category" gorm:"not null;index"`
	Icon        string          `json:"icon"`
	Order       int             `json:"order" gorm:"default:0"`

	// Access control
	IsPublic   bool `json:"is_public" gorm:"default:false"`
	IsEditable bool `json:"is_editable" gorm:"default:true"`

	// Relationships
	Settings []Setting `json:"settings,omitempty" gorm:"foreignKey:Group;references:Name"`
}

// TableName returns the table name for the SettingGroup model
func (SettingGroup) TableName() string {
	return "setting_groups"
}

// BeforeCreate hook to generate ULID
func (sg *SettingGroup) BeforeCreate(tx *gorm.DB) error {
	if sg.ID == "" {
		sg.ID = ulid.Make().String()
	}
	return nil
}

// SettingCache represents cached setting values for performance
type SettingCache struct {
	BaseModel

	// Cache information
	Key       string    `json:"key" gorm:"unique;not null;index"`
	Value     string    `json:"value" gorm:"type:text"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null;index"`

	// Cache metadata
	Tags []string `json:"tags" gorm:"type:jsonb"`
}

// TableName returns the table name for the SettingCache model
func (SettingCache) TableName() string {
	return "setting_cache"
}

// BeforeCreate hook to generate ULID
func (sc *SettingCache) BeforeCreate(tx *gorm.DB) error {
	if sc.ID == "" {
		sc.ID = ulid.Make().String()
	}
	return nil
}

// IsExpired checks if the cache entry has expired
func (sc *SettingCache) IsExpired() bool {
	return time.Now().After(sc.ExpiresAt)
}

// GetValue returns the cached value
func (sc *SettingCache) GetValue() string {
	if sc.IsExpired() {
		return ""
	}
	return sc.Value
}

// SetValue sets the cached value with expiration
func (sc *SettingCache) SetValue(value string, ttl time.Duration) {
	sc.Value = value
	sc.ExpiresAt = time.Now().Add(ttl)
}

// HasTag checks if the cache entry has a specific tag
func (sc *SettingCache) HasTag(tag string) bool {
	for _, t := range sc.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// AddTag adds a tag to the cache entry
func (sc *SettingCache) AddTag(tag string) {
	if !sc.HasTag(tag) {
		sc.Tags = append(sc.Tags, tag)
	}
}

// RemoveTag removes a tag from the cache entry
func (sc *SettingCache) RemoveTag(tag string) {
	for i, t := range sc.Tags {
		if t == tag {
			sc.Tags = append(sc.Tags[:i], sc.Tags[i+1:]...)
			break
		}
	}
}

// Common setting keys
const (
	// Application settings
	SettingAppName        = "app.name"
	SettingAppURL         = "app.url"
	SettingAppTimezone    = "app.timezone"
	SettingAppLocale      = "app.locale"
	SettingAppDebug       = "app.debug"
	SettingAppMaintenance = "app.maintenance"

	// Security settings
	SettingSecurityPasswordMinLength = "security.password_min_length"
	SettingSecuritySessionTimeout    = "security.session_timeout"
	SettingSecurityTwoFactorEnabled  = "security.two_factor_enabled"
	SettingSecurityLoginAttempts     = "security.max_login_attempts"

	// Email settings
	SettingEmailDriver      = "email.driver"
	SettingEmailHost        = "email.host"
	SettingEmailPort        = "email.port"
	SettingEmailUsername    = "email.username"
	SettingEmailPassword    = "email.password"
	SettingEmailFromName    = "email.from_name"
	SettingEmailFromAddress = "email.from_address"

	// Storage settings
	SettingStorageDefault      = "storage.default"
	SettingStorageMaxSize      = "storage.max_file_size"
	SettingStorageAllowedTypes = "storage.allowed_file_types"

	// Cache settings
	SettingCacheDriver = "cache.driver"
	SettingCacheTTL    = "cache.default_ttl"

	// API settings
	SettingAPIRateLimit   = "api.rate_limit"
	SettingAPITokenExpiry = "api.token_expiry"
	SettingAPIDocsEnabled = "api.docs_enabled"

	// Notification settings
	SettingNotificationEmailEnabled = "notification.email_enabled"
	SettingNotificationPushEnabled  = "notification.push_enabled"
	SettingNotificationSlackEnabled = "notification.slack_enabled"
)
