package requests

import (
	"fmt"
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateSettingRequest handles validation for creating settings
type CreateSettingRequest struct {
	Key         string      `json:"key" validate:"required,min=1,max=255"`
	Value       interface{} `json:"value" validate:"required"`
	Type        string      `json:"type" validate:"required,oneof=string integer float boolean json array"`
	Category    string      `json:"category" validate:"required,min=1,max=100"`
	Description string      `json:"description,omitempty" validate:"max=500"`
	IsPublic    bool        `json:"is_public"`
	IsEditable  bool        `json:"is_editable"`
	UserID      string      `json:"user_id,omitempty" validate:"omitempty,min=26,max=26"`
}

// Validate validates the request
func (r *CreateSettingRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate key format (alphanumeric, underscore, dot)
	keyPattern := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	if !keyPattern.MatchString(r.Key) {
		return fmt.Errorf("key can only contain letters, numbers, underscores, and dots")
	}

	// Validate value type
	if err := r.validateValueType(); err != nil {
		return err
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *CreateSettingRequest) Rules() map[string]string {
	return map[string]string{
		"key":         "required|min:1|max:255|unique:settings,key|regex:^[a-zA-Z0-9_.]+$",
		"value":       "required",
		"type":        "required|in:string,integer,float,boolean,json,array",
		"category":    "required|min:1|max:100",
		"description": "max:500",
		"is_public":   "boolean",
		"is_editable": "boolean",
		"user_id":     "nullable|exists:users,id",
	}
}

// Messages returns custom validation messages
func (r *CreateSettingRequest) Messages() map[string]string {
	return map[string]string{
		"key.required":        "The key field is required.",
		"key.min":             "The key must be at least 1 character.",
		"key.max":             "The key may not be greater than 255 characters.",
		"key.unique":          "The key has already been taken.",
		"key.regex":           "The key can only contain letters, numbers, underscores, and dots.",
		"value.required":      "The value field is required.",
		"type.required":       "The type field is required.",
		"type.in":             "The type must be one of: string, integer, float, boolean, json, array.",
		"category.required":   "The category field is required.",
		"category.min":        "The category must be at least 1 character.",
		"category.max":        "The category may not be greater than 100 characters.",
		"description.max":     "The description may not be greater than 500 characters.",
		"is_public.boolean":   "The is public field must be true or false.",
		"is_editable.boolean": "The is editable field must be true or false.",
		"user_id.exists":      "The selected user is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateSettingRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-settings' permission can create settings
	return true // This would check for permission in real implementation
}

// validateValueType validates that the value matches the specified type
func (r *CreateSettingRequest) validateValueType() error {
	switch r.Type {
	case "string":
		if _, ok := r.Value.(string); !ok {
			return fmt.Errorf("value must be a string when type is string")
		}
	case "integer":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be an integer when type is integer")
		}
	case "float":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be a float when type is float")
		}
	case "boolean":
		if _, ok := r.Value.(bool); !ok {
			return fmt.Errorf("value must be a boolean when type is boolean")
		}
	case "json", "array":
		// JSON and array types can be any complex structure
		// Additional validation could be added here if needed
	}
	return nil
}

// UpdateSettingRequest handles validation for updating settings
type UpdateSettingRequest struct {
	Value       interface{} `json:"value" validate:"required"`
	Type        string      `json:"type" validate:"required,oneof=string integer float boolean json array"`
	Category    string      `json:"category" validate:"required,min=1,max=100"`
	Description string      `json:"description,omitempty" validate:"max=500"`
	IsPublic    bool        `json:"is_public"`
	IsEditable  bool        `json:"is_editable"`
}

// Validate validates the request
func (r *UpdateSettingRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate value type
	if err := r.validateValueType(); err != nil {
		return err
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UpdateSettingRequest) Rules() map[string]string {
	return map[string]string{
		"value":       "required",
		"type":        "required|in:string,integer,float,boolean,json,array",
		"category":    "required|min:1|max:100",
		"description": "max:500",
		"is_public":   "boolean",
		"is_editable": "boolean",
	}
}

// Messages returns custom validation messages
func (r *UpdateSettingRequest) Messages() map[string]string {
	return map[string]string{
		"value.required":      "The value field is required.",
		"type.required":       "The type field is required.",
		"type.in":             "The type must be one of: string, integer, float, boolean, json, array.",
		"category.required":   "The category field is required.",
		"category.min":        "The category must be at least 1 character.",
		"category.max":        "The category may not be greater than 100 characters.",
		"description.max":     "The description may not be greater than 500 characters.",
		"is_public.boolean":   "The is public field must be true or false.",
		"is_editable.boolean": "The is editable field must be true or false.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdateSettingRequest) Authorize(c *gin.Context) bool {
	// Only users with 'update-settings' permission can update settings
	return true // This would check for permission in real implementation
}

// validateValueType validates that the value matches the specified type
func (r *UpdateSettingRequest) validateValueType() error {
	switch r.Type {
	case "string":
		if _, ok := r.Value.(string); !ok {
			return fmt.Errorf("value must be a string when type is string")
		}
	case "integer":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be an integer when type is integer")
		}
	case "float":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be a float when type is float")
		}
	case "boolean":
		if _, ok := r.Value.(bool); !ok {
			return fmt.Errorf("value must be a boolean when type is boolean")
		}
	case "json", "array":
		// JSON and array types can be any complex structure
		// Additional validation could be added here if needed
	}
	return nil
}

// BulkSettingsUpdateRequest handles validation for bulk settings updates
type BulkSettingsUpdateRequest struct {
	Settings []SettingUpdate `json:"settings" validate:"required,min=1,max=50,dive"`
}

type SettingUpdate struct {
	Key   string      `json:"key" validate:"required,min=1,max=255"`
	Value interface{} `json:"value" validate:"required"`
	Type  string      `json:"type" validate:"required,oneof=string integer float boolean json array"`
}

// Validate validates the request
func (r *BulkSettingsUpdateRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate each setting
	keyPattern := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	for i, setting := range r.Settings {
		// Validate key format
		if !keyPattern.MatchString(setting.Key) {
			return fmt.Errorf("setting %d: key can only contain letters, numbers, underscores, and dots", i+1)
		}

		// Validate value type
		if err := r.validateSettingValueType(setting); err != nil {
			return fmt.Errorf("setting %d: %v", i+1, err)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *BulkSettingsUpdateRequest) Rules() map[string]string {
	return map[string]string{
		"settings":         "required|array|min:1|max:50",
		"settings.*.key":   "required|min:1|max:255|regex:^[a-zA-Z0-9_.]+$",
		"settings.*.value": "required",
		"settings.*.type":  "required|in:string,integer,float,boolean,json,array",
	}
}

// Messages returns custom validation messages
func (r *BulkSettingsUpdateRequest) Messages() map[string]string {
	return map[string]string{
		"settings.required":         "The settings field is required.",
		"settings.array":            "The settings must be an array.",
		"settings.min":              "At least one setting is required.",
		"settings.max":              "Cannot update more than 50 settings at once.",
		"settings.*.key.required":   "Each setting key is required.",
		"settings.*.key.min":        "Each setting key must be at least 1 character.",
		"settings.*.key.max":        "Each setting key may not be greater than 255 characters.",
		"settings.*.key.regex":      "Each setting key can only contain letters, numbers, underscores, and dots.",
		"settings.*.value.required": "Each setting value is required.",
		"settings.*.type.required":  "Each setting type is required.",
		"settings.*.type.in":        "Each setting type must be one of: string, integer, float, boolean, json, array.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkSettingsUpdateRequest) Authorize(c *gin.Context) bool {
	// Only users with 'update-settings' permission can update settings
	return true // This would check for permission in real implementation
}

// validateSettingValueType validates that the value matches the specified type
func (r *BulkSettingsUpdateRequest) validateSettingValueType(setting SettingUpdate) error {
	switch setting.Type {
	case "string":
		if _, ok := setting.Value.(string); !ok {
			return fmt.Errorf("value must be a string when type is string")
		}
	case "integer":
		if _, ok := setting.Value.(float64); !ok {
			return fmt.Errorf("value must be an integer when type is integer")
		}
	case "float":
		if _, ok := setting.Value.(float64); !ok {
			return fmt.Errorf("value must be a float when type is float")
		}
	case "boolean":
		if _, ok := setting.Value.(bool); !ok {
			return fmt.Errorf("value must be a boolean when type is boolean")
		}
	case "json", "array":
		// JSON and array types can be any complex structure
		// Additional validation could be added here if needed
	}
	return nil
}

// SettingsSearchRequest handles validation for searching settings
type SettingsSearchRequest struct {
	Query      string   `json:"query,omitempty" validate:"max=100"`
	Category   string   `json:"category,omitempty" validate:"max=100"`
	Type       string   `json:"type,omitempty" validate:"omitempty,oneof=string integer float boolean json array"`
	IsPublic   *bool    `json:"is_public,omitempty"`
	IsEditable *bool    `json:"is_editable,omitempty"`
	UserID     string   `json:"user_id,omitempty" validate:"omitempty,min=26,max=26"`
	Keys       []string `json:"keys,omitempty" validate:"dive,min=1,max=255"`
	SortBy     string   `json:"sort_by,omitempty" validate:"omitempty,oneof=key category type created_at updated_at"`
	SortOrder  string   `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page       int      `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage    int      `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
}

// Validate validates the request
func (r *SettingsSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Set defaults
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PerPage == 0 {
		r.PerPage = 10
	}
	if r.SortBy == "" {
		r.SortBy = "key"
	}
	if r.SortOrder == "" {
		r.SortOrder = "asc"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *SettingsSearchRequest) Rules() map[string]string {
	return map[string]string{
		"query":       "max:100",
		"category":    "max:100",
		"type":        "in:string,integer,float,boolean,json,array",
		"is_public":   "boolean",
		"is_editable": "boolean",
		"user_id":     "nullable|exists:users,id",
		"keys.*":      "min:1|max:255",
		"sort_by":     "in:key,category,type,created_at,updated_at",
		"sort_order":  "in:asc,desc",
		"page":        "min:1",
		"per_page":    "min:1|max:100",
	}
}

// Messages returns custom validation messages
func (r *SettingsSearchRequest) Messages() map[string]string {
	return map[string]string{
		"query.max":           "The query may not be greater than 100 characters.",
		"category.max":        "The category may not be greater than 100 characters.",
		"type.in":             "The type must be one of: string, integer, float, boolean, json, array.",
		"is_public.boolean":   "The is public field must be true or false.",
		"is_editable.boolean": "The is editable field must be true or false.",
		"user_id.exists":      "The selected user is invalid.",
		"keys.*.min":          "Each key must be at least 1 character.",
		"keys.*.max":          "Each key may not be greater than 255 characters.",
		"sort_by.in":          "The sort by field must be one of: key, category, type, created_at, updated_at.",
		"sort_order.in":       "The sort order must be either asc or desc.",
		"page.min":            "The page must be at least 1.",
		"per_page.min":        "The per page must be at least 1.",
		"per_page.max":        "The per page may not be greater than 100.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *SettingsSearchRequest) Authorize(c *gin.Context) bool {
	return true
}

// UserSettingRequest handles validation for user-specific settings
type UserSettingRequest struct {
	Key         string      `json:"key" validate:"required,min=1,max=255"`
	Value       interface{} `json:"value" validate:"required"`
	Type        string      `json:"type" validate:"required,oneof=string integer float boolean json array"`
	Category    string      `json:"category" validate:"required,min=1,max=100"`
	Description string      `json:"description,omitempty" validate:"max=500"`
}

// Validate validates the request
func (r *UserSettingRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate key format (alphanumeric, underscore, dot)
	keyPattern := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	if !keyPattern.MatchString(r.Key) {
		return fmt.Errorf("key can only contain letters, numbers, underscores, and dots")
	}

	// Validate value type
	if err := r.validateValueType(); err != nil {
		return err
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UserSettingRequest) Rules() map[string]string {
	return map[string]string{
		"key":         "required|min:1|max:255|regex:^[a-zA-Z0-9_.]+$",
		"value":       "required",
		"type":        "required|in:string,integer,float,boolean,json,array",
		"category":    "required|min:1|max:100",
		"description": "max:500",
	}
}

// Messages returns custom validation messages
func (r *UserSettingRequest) Messages() map[string]string {
	return map[string]string{
		"key.required":      "The key field is required.",
		"key.min":           "The key must be at least 1 character.",
		"key.max":           "The key may not be greater than 255 characters.",
		"key.regex":         "The key can only contain letters, numbers, underscores, and dots.",
		"value.required":    "The value field is required.",
		"type.required":     "The type field is required.",
		"type.in":           "The type must be one of: string, integer, float, boolean, json, array.",
		"category.required": "The category field is required.",
		"category.min":      "The category must be at least 1 character.",
		"category.max":      "The category may not be greater than 100 characters.",
		"description.max":   "The description may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UserSettingRequest) Authorize(c *gin.Context) bool {
	// Users can manage their own settings
	return true
}

// validateValueType validates that the value matches the specified type
func (r *UserSettingRequest) validateValueType() error {
	switch r.Type {
	case "string":
		if _, ok := r.Value.(string); !ok {
			return fmt.Errorf("value must be a string when type is string")
		}
	case "integer":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be an integer when type is integer")
		}
	case "float":
		if _, ok := r.Value.(float64); !ok {
			return fmt.Errorf("value must be a float when type is float")
		}
	case "boolean":
		if _, ok := r.Value.(bool); !ok {
			return fmt.Errorf("value must be a boolean when type is boolean")
		}
	case "json", "array":
		// JSON and array types can be any complex structure
		// Additional validation could be added here if needed
	}
	return nil
}

// SettingsCacheRequest handles validation for cache operations
type SettingsCacheRequest struct {
	Action string   `json:"action" validate:"required,oneof=clear refresh warm"`
	Keys   []string `json:"keys,omitempty" validate:"dive,min=1,max=255"`
}

// Validate validates the request
func (r *SettingsCacheRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *SettingsCacheRequest) Rules() map[string]string {
	return map[string]string{
		"action": "required|in:clear,refresh,warm",
		"keys.*": "min:1|max:255",
	}
}

// Messages returns custom validation messages
func (r *SettingsCacheRequest) Messages() map[string]string {
	return map[string]string{
		"action.required": "The action field is required.",
		"action.in":       "The action must be one of: clear, refresh, warm.",
		"keys.*.min":      "Each key must be at least 1 character.",
		"keys.*.max":      "Each key may not be greater than 255 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *SettingsCacheRequest) Authorize(c *gin.Context) bool {
	// Only users with 'manage-settings-cache' permission can manage cache
	return true // This would check for permission in real implementation
}
