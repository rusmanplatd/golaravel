package resources

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Common field transformers

// StringTransformer transforms values to strings
func StringTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return fmt.Sprintf("%v", value)
}

// IntTransformer transforms values to integers
func IntTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

// FloatTransformer transforms values to floats
func FloatTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0.0
}

// BoolTransformer transforms values to booleans
func BoolTransformer(value interface{}) interface{} {
	if value == nil {
		return false
	}

	switch v := value.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case int64:
		return v != 0
	case string:
		return strings.ToLower(v) == "true" || v == "1"
	}
	return false
}

// UpperCaseTransformer transforms strings to uppercase
func UpperCaseTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		return strings.ToUpper(str)
	}
	return value
}

// LowerCaseTransformer transforms strings to lowercase
func LowerCaseTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		return strings.ToLower(str)
	}
	return value
}

// TitleCaseTransformer transforms strings to title case
func TitleCaseTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		return strings.Title(strings.ToLower(str))
	}
	return value
}

// SlugTransformer transforms strings to slugs
func SlugTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		// Simple slug transformation
		slug := strings.ToLower(str)
		slug = strings.ReplaceAll(slug, " ", "-")
		slug = strings.ReplaceAll(slug, "_", "-")
		return slug
	}
	return value
}

// TruncateTransformer creates a transformer that truncates strings
func TruncateTransformer(length int) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return nil
		}
		if str, ok := value.(string); ok {
			if len(str) <= length {
				return str
			}
			return str[:length] + "..."
		}
		return value
	}
}

// Common field formatters

// DateFormatter formats dates in ISO 8601 format
func DateFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		return v.Format(time.RFC3339)
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.Format(time.RFC3339)
	}
	return value
}

// DateTimeFormatter formats dates with time
func DateTimeFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		return v.Format("2006-01-02 15:04:05")
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.Format("2006-01-02 15:04:05")
	}
	return value
}

// DateOnlyFormatter formats dates without time
func DateOnlyFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		return v.Format("2006-01-02")
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.Format("2006-01-02")
	}
	return value
}

// TimeOnlyFormatter formats time without date
func TimeOnlyFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		return v.Format("15:04:05")
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.Format("15:04:05")
	}
	return value
}

// CustomDateFormatter creates a formatter with custom date format
func CustomDateFormatter(format string) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return nil
		}

		switch v := value.(type) {
		case time.Time:
			return v.Format(format)
		case *time.Time:
			if v == nil {
				return nil
			}
			return v.Format(format)
		}
		return value
	}
}

// MoneyFormatter formats money values
func MoneyFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case float64:
		return fmt.Sprintf("%.2f", v)
	case int:
		return fmt.Sprintf("%.2f", float64(v))
	case int64:
		return fmt.Sprintf("%.2f", float64(v))
	}
	return value
}

// CurrencyFormatter creates a formatter for currency values
func CurrencyFormatter(currency string) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return nil
		}

		switch v := value.(type) {
		case float64:
			return fmt.Sprintf("%s %.2f", currency, v)
		case int:
			return fmt.Sprintf("%s %.2f", currency, float64(v))
		case int64:
			return fmt.Sprintf("%s %.2f", currency, float64(v))
		}
		return value
	}
}

// PercentageFormatter formats percentage values
func PercentageFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case float64:
		return fmt.Sprintf("%.2f%%", v*100)
	case int:
		return fmt.Sprintf("%.2f%%", float64(v)*100)
	case int64:
		return fmt.Sprintf("%.2f%%", float64(v)*100)
	}
	return value
}

// NumberFormatter formats numbers with thousand separators
func NumberFormatter(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case int:
		return formatNumber(int64(v))
	case int64:
		return formatNumber(v)
	case float64:
		return formatFloat(v)
	}
	return value
}

// formatNumber formats integers with thousand separators
func formatNumber(n int64) string {
	str := strconv.FormatInt(n, 10)
	return addThousandSeparators(str)
}

// formatFloat formats floats with thousand separators
func formatFloat(f float64) string {
	str := fmt.Sprintf("%.2f", f)
	parts := strings.Split(str, ".")
	parts[0] = addThousandSeparators(parts[0])
	return strings.Join(parts, ".")
}

// addThousandSeparators adds thousand separators to a number string
func addThousandSeparators(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}

	var result strings.Builder
	for i, r := range s {
		if i > 0 && (n-i)%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(r)
	}
	return result.String()
}

// Conditional transformers

// WhenNullTransformer returns a default value when the original is null
func WhenNullTransformer(defaultValue interface{}) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return defaultValue
		}
		return value
	}
}

// WhenEmptyTransformer returns a default value when the original is empty
func WhenEmptyTransformer(defaultValue interface{}) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return defaultValue
		}

		switch v := value.(type) {
		case string:
			if v == "" {
				return defaultValue
			}
		case []interface{}:
			if len(v) == 0 {
				return defaultValue
			}
		}
		return value
	}
}

// Collection transformers

// ArrayTransformer transforms single values to arrays
func ArrayTransformer(value interface{}) interface{} {
	if value == nil {
		return []interface{}{}
	}

	// If already an array, return as is
	if reflect.TypeOf(value).Kind() == reflect.Slice {
		return value
	}

	return []interface{}{value}
}

// FirstTransformer gets the first element of an array
func FirstTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Slice && v.Len() > 0 {
		return v.Index(0).Interface()
	}
	return value
}

// LastTransformer gets the last element of an array
func LastTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Slice && v.Len() > 0 {
		return v.Index(v.Len() - 1).Interface()
	}
	return value
}

// CountTransformer returns the count of items in a collection
func CountTransformer(value interface{}) interface{} {
	if value == nil {
		return 0
	}

	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Slice {
		return v.Len()
	}
	return 1
}

// Resource-specific transformers

// URLTransformer creates absolute URLs
func URLTransformer(baseURL string) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil {
			return nil
		}
		if str, ok := value.(string); ok {
			if strings.HasPrefix(str, "http") {
				return str
			}
			return baseURL + "/" + strings.TrimPrefix(str, "/")
		}
		return value
	}
}

// AvatarTransformer creates avatar URLs with fallback
func AvatarTransformer(baseURL, fallbackURL string) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		if value == nil || value == "" {
			return fallbackURL
		}
		if str, ok := value.(string); ok {
			if strings.HasPrefix(str, "http") {
				return str
			}
			return baseURL + "/" + strings.TrimPrefix(str, "/")
		}
		return fallbackURL
	}
}

// RelativeTimeTransformer formats dates as relative time
func RelativeTimeTransformer(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	var t time.Time
	switch v := value.(type) {
	case time.Time:
		t = v
	case *time.Time:
		if v == nil {
			return nil
		}
		t = *v
	default:
		return value
	}

	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "just now"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else if diff < 30*24*time.Hour {
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	} else {
		return t.Format("2006-01-02")
	}
}

// Conditional formatters

// ConditionalFormatter applies different formatters based on conditions
type ConditionalFormatter struct {
	conditions []ConditionFormatter
	fallback   func(interface{}) interface{}
}

// ConditionFormatter represents a condition and its formatter
type ConditionFormatter struct {
	condition func(*gin.Context, interface{}) bool
	formatter func(interface{}) interface{}
}

// NewConditionalFormatter creates a new conditional formatter
func NewConditionalFormatter() *ConditionalFormatter {
	return &ConditionalFormatter{
		conditions: []ConditionFormatter{},
		fallback:   func(value interface{}) interface{} { return value },
	}
}

// When adds a condition and formatter
func (cf *ConditionalFormatter) When(condition func(*gin.Context, interface{}) bool, formatter func(interface{}) interface{}) *ConditionalFormatter {
	cf.conditions = append(cf.conditions, ConditionFormatter{
		condition: condition,
		formatter: formatter,
	})
	return cf
}

// Otherwise sets the fallback formatter
func (cf *ConditionalFormatter) Otherwise(formatter func(interface{}) interface{}) *ConditionalFormatter {
	cf.fallback = formatter
	return cf
}

// Apply applies the conditional formatter
func (cf *ConditionalFormatter) Apply(ctx *gin.Context, value interface{}) interface{} {
	for _, condition := range cf.conditions {
		if condition.condition(ctx, value) {
			return condition.formatter(value)
		}
	}
	return cf.fallback(value)
}

// Common conditional formatters

// WhenAuthFormatter applies different formatters based on authentication
func WhenAuthFormatter(authFormatter, guestFormatter func(interface{}) interface{}) func(*gin.Context, interface{}) interface{} {
	return func(ctx *gin.Context, value interface{}) interface{} {
		if _, exists := ctx.Get("user_id"); exists {
			return authFormatter(value)
		}
		return guestFormatter(value)
	}
}

// WhenRoleFormatter applies different formatters based on user role
func WhenRoleFormatter(role string, roleFormatter, defaultFormatter func(interface{}) interface{}) func(*gin.Context, interface{}) interface{} {
	return func(ctx *gin.Context, value interface{}) interface{} {
		if userRole, exists := ctx.Get("user_role"); exists && userRole == role {
			return roleFormatter(value)
		}
		return defaultFormatter(value)
	}
}

// Utility functions for creating common transformers

// ChainTransformers chains multiple transformers together
func ChainTransformers(transformers ...func(interface{}) interface{}) func(interface{}) interface{} {
	return func(value interface{}) interface{} {
		result := value
		for _, transformer := range transformers {
			result = transformer(result)
		}
		return result
	}
}

// Example usage:
//
// // Using transformers in resource builder
// resource := BuildResource(user).
//     Transform("name", UpperCaseTransformer).
//     Transform("email", LowerCaseTransformer).
//     Format("created_at", DateFormatter).
//     Format("balance", MoneyFormatter).
//     Build()
//
// // Using conditional formatters
// conditionalFormatter := NewConditionalFormatter().
//     When(func(ctx *gin.Context, value interface{}) bool {
//         role, _ := ctx.Get("user_role")
//         return role == "admin"
//     }, func(value interface{}) interface{} {
//         return fmt.Sprintf("ADMIN: %v", value)
//     }).
//     Otherwise(func(value interface{}) interface{} {
//         return fmt.Sprintf("USER: %v", value)
//     })
//
// // Chain multiple transformers
// chainedTransformer := ChainTransformers(
//     StringTransformer,
//     UpperCaseTransformer,
//     TruncateTransformer(50),
// )
