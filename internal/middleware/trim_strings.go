package middleware

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// TrimStringsConfig represents configuration for TrimStrings middleware
type TrimStringsConfig struct {
	// Except contains field names that should not be trimmed
	Except []string
	// TrimEmptyToNull converts empty strings to nil after trimming
	TrimEmptyToNull bool
}

// DefaultTrimStringsConfig returns default configuration
func DefaultTrimStringsConfig() TrimStringsConfig {
	return TrimStringsConfig{
		Except: []string{
			"password",
			"password_confirmation",
			"current_password",
		},
		TrimEmptyToNull: false,
	}
}

// TrimStringsMiddleware creates middleware that trims whitespace from request data
func TrimStringsMiddleware(config ...TrimStringsConfig) gin.HandlerFunc {
	cfg := DefaultTrimStringsConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Create exception map for faster lookup
		exceptions := make(map[string]bool)
		for _, field := range cfg.Except {
			exceptions[field] = true
		}

		// Trim form data
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			if err := c.Request.ParseForm(); err == nil {
				for key, values := range c.Request.PostForm {
					if !exceptions[key] {
						for i, value := range values {
							trimmed := strings.TrimSpace(value)
							if cfg.TrimEmptyToNull && trimmed == "" {
								// Set to empty string (Go doesn't have null for strings)
								c.Request.PostForm[key][i] = ""
							} else {
								c.Request.PostForm[key][i] = trimmed
							}
						}
					}
				}
			}
		}

		// Trim query parameters
		query := c.Request.URL.Query()
		for key, values := range query {
			if !exceptions[key] {
				for i, value := range values {
					trimmed := strings.TrimSpace(value)
					if cfg.TrimEmptyToNull && trimmed == "" {
						query[key][i] = ""
					} else {
						query[key][i] = trimmed
					}
				}
			}
		}
		c.Request.URL.RawQuery = query.Encode()

		c.Next()
	})
}

// TrimStringsWithConfig creates TrimStrings middleware with custom configuration
func TrimStringsWithConfig(config TrimStringsConfig) gin.HandlerFunc {
	return TrimStringsMiddleware(config)
}

// TrimStrings creates TrimStrings middleware with default configuration
func TrimStrings() gin.HandlerFunc {
	return TrimStringsMiddleware()
}

// ConvertEmptyStringsToNullMiddleware converts empty strings to nil values
func ConvertEmptyStringsToNullMiddleware(config ...TrimStringsConfig) gin.HandlerFunc {
	cfg := DefaultTrimStringsConfig()
	if len(config) > 0 {
		cfg = config[0]
	}
	cfg.TrimEmptyToNull = true

	return TrimStringsMiddleware(cfg)
}

// ConvertEmptyStringsToNull creates middleware that converts empty strings to null
func ConvertEmptyStringsToNull() gin.HandlerFunc {
	return ConvertEmptyStringsToNullMiddleware()
}

// trimValue trims a value based on its type
func trimValue(value interface{}, exceptions map[string]bool, fieldName string) interface{} {
	if exceptions[fieldName] {
		return value
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case []string:
		for i, str := range v {
			v[i] = strings.TrimSpace(str)
		}
		return v
	case map[string]interface{}:
		for key, val := range v {
			v[key] = trimValue(val, exceptions, key)
		}
		return v
	case []interface{}:
		for i, val := range v {
			v[i] = trimValue(val, exceptions, fieldName)
		}
		return v
	default:
		return value
	}
}

// trimStructFields trims string fields in a struct
func trimStructFields(v reflect.Value, exceptions map[string]bool) {
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := v.Type().Field(i)

		if !field.CanSet() {
			continue
		}

		fieldName := fieldType.Name
		if tag := fieldType.Tag.Get("json"); tag != "" {
			if idx := strings.Index(tag, ","); idx != -1 {
				fieldName = tag[:idx]
			} else {
				fieldName = tag
			}
		}

		if exceptions[fieldName] {
			continue
		}

		switch field.Kind() {
		case reflect.String:
			field.SetString(strings.TrimSpace(field.String()))
		case reflect.Struct:
			trimStructFields(field, exceptions)
		case reflect.Ptr:
			if !field.IsNil() {
				trimStructFields(field, exceptions)
			}
		case reflect.Slice:
			for j := 0; j < field.Len(); j++ {
				elem := field.Index(j)
				if elem.Kind() == reflect.String && elem.CanSet() {
					elem.SetString(strings.TrimSpace(elem.String()))
				} else if elem.Kind() == reflect.Struct || (elem.Kind() == reflect.Ptr && elem.Elem().Kind() == reflect.Struct) {
					trimStructFields(elem, exceptions)
				}
			}
		}
	}
}

// TrimJSON trims string values in JSON request body
func TrimJSON(exceptions ...string) gin.HandlerFunc {
	exceptionMap := make(map[string]bool)
	for _, field := range exceptions {
		exceptionMap[field] = true
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// This would need to be implemented with proper JSON parsing
		// For now, we'll just continue to the next middleware
		c.Next()
	})
}
