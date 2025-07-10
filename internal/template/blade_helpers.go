package template

import (
	"encoding/json"
	"fmt"
	"html/template"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// addBladeHelpers adds Laravel Blade-specific helper functions
func (e *BladeEngine) addBladeHelpers() {
	// Laravel helper functions
	e.functions["json"] = func(data interface{}) template.JS {
		jsonBytes, err := json.Marshal(data)
		if err != nil {
			return template.JS("{}")
		}
		return template.JS(jsonBytes)
	}

	e.functions["csrf_field"] = func() template.HTML {
		// This should be integrated with actual CSRF token generation
		token := "csrf-token-placeholder" // Replace with actual CSRF token
		return template.HTML(fmt.Sprintf(`<input type="hidden" name="_token" value="%s">`, token))
	}

	e.functions["csrf_token"] = func() string {
		// This should be integrated with actual CSRF token generation
		return "csrf-token-placeholder" // Replace with actual CSRF token
	}

	e.functions["method_field"] = func(method string) template.HTML {
		return template.HTML(fmt.Sprintf(`<input type="hidden" name="_method" value="%s">`, method))
	}

	// Laravel-like helpers
	e.functions["old"] = func(key string, defaultValue ...interface{}) interface{} {
		// This should be integrated with session/form data
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	e.functions["errors"] = func() map[string][]string {
		// This should be integrated with validation errors
		return make(map[string][]string)
	}

	e.functions["session"] = func(key string, defaultValue ...interface{}) interface{} {
		// This should be integrated with session data
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	e.functions["config"] = func(key string, defaultValue ...interface{}) interface{} {
		// This should be integrated with configuration system
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	e.functions["env"] = func(key string, defaultValue ...interface{}) interface{} {
		// This should be integrated with environment variables
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	// Dictionary helper for creating maps
	e.functions["dict"] = func(values ...interface{}) map[string]interface{} {
		if len(values)%2 != 0 {
			return make(map[string]interface{})
		}
		dict := make(map[string]interface{})
		for i := 0; i < len(values); i += 2 {
			key, ok := values[i].(string)
			if !ok {
				continue
			}
			dict[key] = values[i+1]
		}
		return dict
	}

	// Component dictionary helper for creating maps with PascalCase keys
	e.functions["componentDict"] = func(values ...interface{}) map[string]interface{} {
		if len(values)%2 != 0 {
			return make(map[string]interface{})
		}
		dict := make(map[string]interface{})
		for i := 0; i < len(values); i += 2 {
			key, ok := values[i].(string)
			if !ok {
				continue
			}
			// Convert key to PascalCase for component attribute access
			pascalKey := ToPascalCase(key)
			dict[pascalKey] = values[i+1]
		}
		return dict
	}

	// Class helper for conditional CSS classes
	e.functions["class"] = func(base string, conditions map[string]interface{}) string {
		classes := []string{base}
		for class, condition := range conditions {
			if isTruthy(condition) {
				classes = append(classes, class)
			}
		}
		return strings.Join(classes, " ")
	}

	// HTML attribute helpers
	e.functions["selected"] = func(condition interface{}) template.HTMLAttr {
		if isTruthy(condition) {
			return template.HTMLAttr("selected")
		}
		return template.HTMLAttr("")
	}

	e.functions["checked"] = func(condition interface{}) template.HTMLAttr {
		if isTruthy(condition) {
			return template.HTMLAttr("checked")
		}
		return template.HTMLAttr("")
	}

	e.functions["disabled"] = func(condition interface{}) template.HTMLAttr {
		if isTruthy(condition) {
			return template.HTMLAttr("disabled")
		}
		return template.HTMLAttr("")
	}

	e.functions["readonly"] = func(condition interface{}) template.HTMLAttr {
		if isTruthy(condition) {
			return template.HTMLAttr("readonly")
		}
		return template.HTMLAttr("")
	}

	e.functions["required"] = func(condition interface{}) template.HTMLAttr {
		if isTruthy(condition) {
			return template.HTMLAttr("required")
		}
		return template.HTMLAttr("")
	}

	// Money formatting helper
	e.functions["money"] = func(amount interface{}) string {
		switch v := amount.(type) {
		case float64:
			return fmt.Sprintf("$%.2f", v)
		case float32:
			return fmt.Sprintf("$%.2f", v)
		case int:
			return fmt.Sprintf("$%d.00", v)
		case int64:
			return fmt.Sprintf("$%d.00", v)
		default:
			return "$0.00"
		}
	}

	// Authentication helpers (placeholders)
	e.functions["auth"] = func(guard ...string) bool {
		// This should be integrated with authentication system
		return true // Placeholder
	}

	e.functions["guest"] = func(guard ...string) bool {
		// This should be integrated with authentication system
		return false // Placeholder
	}

	// Condition helpers
	e.functions["isset"] = func(value interface{}) bool {
		return value != nil
	}

	e.functions["empty"] = func(value interface{}) bool {
		if value == nil {
			return true
		}
		switch v := value.(type) {
		case string:
			return v == ""
		case []interface{}:
			return len(v) == 0
		case map[string]interface{}:
			return len(v) == 0
		case bool:
			return !v
		case int, int64, float64:
			return v == 0
		default:
			return false
		}
	}

	// Sequence helper for @for loops
	e.functions["seq"] = func(start, end interface{}) []int {
		startInt, err1 := convertToInt(start)
		endInt, err2 := convertToInt(end)

		if err1 != nil || err2 != nil {
			return []int{}
		}

		var result []int
		if startInt <= endInt {
			for i := startInt; i < endInt; i++ {
				result = append(result, i)
			}
		} else {
			for i := startInt; i > endInt; i-- {
				result = append(result, i)
			}
		}
		return result
	}

	// Authorization helpers (placeholders)
	e.functions["can"] = func(permission string, resource ...interface{}) bool {
		// This should be integrated with authorization system
		return true // Placeholder
	}

	e.functions["cannot"] = func(permission string, resource ...interface{}) bool {
		// This should be integrated with authorization system
		return false // Placeholder
	}

	// Debug helpers
	e.functions["dump"] = func(value interface{}) string {
		return fmt.Sprintf("%+v", value)
	}

	e.functions["dd"] = func(value interface{}) string {
		return fmt.Sprintf("DD: %+v", value)
	}

	// Laravel-style helpers
	e.functions["route"] = func(name string, params ...interface{}) string {
		// This should be integrated with routing system
		return "/" + name
	}

	e.functions["url"] = func(path string) string {
		if strings.HasPrefix(path, "/") {
			return path
		}
		return "/" + path
	}

	e.functions["asset"] = func(path string) string {
		return "/assets/" + strings.TrimPrefix(path, "/")
	}

	// Add until function for range loops
	e.functions["until"] = func(n int) []int {
		result := make([]int, n)
		for i := 0; i < n; i++ {
			result[i] = i
		}
		return result
	}

	// Add while helper (placeholder)
	e.functions["while"] = func(condition interface{}) bool {
		return isTruthy(condition)
	}

	// Collection helpers
	e.functions["collect"] = func(items interface{}) *Collection {
		return NewCollection(items)
	}

	e.functions["range"] = func(start, end int) []int {
		result := make([]int, end-start+1)
		for i := range result {
			result[i] = start + i
		}
		return result
	}

	// String helpers
	e.functions["str_limit"] = func(str string, limit int) string {
		if len(str) <= limit {
			return str
		}
		return str[:limit] + "..."
	}

	e.functions["str_slug"] = func(str string) string {
		// Simple slug implementation
		str = strings.ToLower(str)
		str = strings.ReplaceAll(str, " ", "-")
		return str
	}

	e.functions["str_plural"] = func(str string) string {
		// Simple pluralization
		if strings.HasSuffix(str, "y") {
			return str[:len(str)-1] + "ies"
		}
		if strings.HasSuffix(str, "s") || strings.HasSuffix(str, "x") || strings.HasSuffix(str, "z") {
			return str + "es"
		}
		return str + "s"
	}

	e.functions["str_singular"] = func(str string) string {
		// Simple singularization
		if strings.HasSuffix(str, "ies") {
			return str[:len(str)-3] + "y"
		}
		if strings.HasSuffix(str, "es") {
			return str[:len(str)-2]
		}
		if strings.HasSuffix(str, "s") {
			return str[:len(str)-1]
		}
		return str
	}

	// Date helpers
	e.functions["now"] = func() string {
		// This should return current date/time
		return "now"
	}

	e.functions["today"] = func() string {
		// This should return today's date
		return "today"
	}

	// Debugging helpers
	e.functions["dd"] = func(data interface{}) template.HTML {
		jsonBytes, _ := json.MarshalIndent(data, "", "  ")
		return template.HTML(fmt.Sprintf("<pre>%s</pre>", jsonBytes))
	}

	e.functions["dump"] = func(data interface{}) template.HTML {
		jsonBytes, _ := json.MarshalIndent(data, "", "  ")
		return template.HTML(fmt.Sprintf("<pre>%s</pre>", jsonBytes))
	}

	// Conditional helpers
	e.functions["when"] = func(condition bool, value interface{}, fallback ...interface{}) interface{} {
		if condition {
			return value
		}
		if len(fallback) > 0 {
			return fallback[0]
		}
		return nil
	}

	e.functions["unless"] = func(condition bool, value interface{}, fallback ...interface{}) interface{} {
		if !condition {
			return value
		}
		if len(fallback) > 0 {
			return fallback[0]
		}
		return nil
	}

	// Laravel-style conditional class helper
	e.functions["class"] = func(classes ...interface{}) string {
		var result []string
		for _, class := range classes {
			switch v := class.(type) {
			case string:
				if v != "" {
					result = append(result, v)
				}
			case map[string]interface{}:
				for className, condition := range v {
					if isTruthy(condition) {
						result = append(result, className)
					}
				}
			case []interface{}:
				for _, item := range v {
					if str, ok := item.(string); ok && str != "" {
						result = append(result, str)
					}
				}
			}
		}
		return strings.Join(result, " ")
	}

	// Laravel-style style helper
	e.functions["style"] = func(styles ...interface{}) template.HTMLAttr {
		var result []string
		for _, style := range styles {
			switch v := style.(type) {
			case string:
				if v != "" {
					result = append(result, v)
				}
			case map[string]interface{}:
				for property, value := range v {
					if value != nil && value != "" {
						result = append(result, fmt.Sprintf("%s: %v", property, value))
					}
				}
			}
		}
		return template.HTMLAttr(strings.Join(result, "; "))
	}

	// Laravel-style selected helper
	e.functions["selected"] = func(condition bool) template.HTMLAttr {
		if condition {
			return template.HTMLAttr("selected")
		}
		return template.HTMLAttr("")
	}

	// Laravel-style checked helper
	e.functions["checked"] = func(condition bool) template.HTMLAttr {
		if condition {
			return template.HTMLAttr("checked")
		}
		return template.HTMLAttr("")
	}

	// Laravel-style disabled helper
	e.functions["disabled"] = func(condition bool) template.HTMLAttr {
		if condition {
			return template.HTMLAttr("disabled")
		}
		return template.HTMLAttr("")
	}

	// Laravel-style readonly helper
	e.functions["readonly"] = func(condition bool) template.HTMLAttr {
		if condition {
			return template.HTMLAttr("readonly")
		}
		return template.HTMLAttr("")
	}

	// Laravel-style required helper
	e.functions["required"] = func(condition bool) template.HTMLAttr {
		if condition {
			return template.HTMLAttr("required")
		}
		return template.HTMLAttr("")
	}

	// Enhanced string manipulation helpers
	e.functions["e"] = func(str string) template.HTML {
		return template.HTML(template.HTMLEscapeString(str))
	}

	e.functions["nl2br"] = func(str string) template.HTML {
		escaped := template.HTMLEscapeString(str)
		return template.HTML(strings.ReplaceAll(escaped, "\n", "<br>"))
	}

	e.functions["str_repeat"] = func(str string, count int) string {
		return strings.Repeat(str, count)
	}

	e.functions["str_random"] = func(length int) string {
		const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		result := make([]byte, length)
		for i := range result {
			result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		}
		return string(result)
	}

	e.functions["ucfirst"] = func(str string) string {
		if len(str) == 0 {
			return str
		}
		return strings.ToUpper(str[:1]) + str[1:]
	}

	e.functions["ucwords"] = func(str string) string {
		return strings.Title(str)
	}

	e.functions["camel_case"] = func(str string) string {
		words := strings.Fields(str)
		if len(words) == 0 {
			return str
		}
		result := strings.ToLower(words[0])
		for i := 1; i < len(words); i++ {
			result += strings.Title(words[i])
		}
		return result
	}

	e.functions["snake_case"] = func(str string) string {
		re := regexp.MustCompile(`([a-z])([A-Z])`)
		snake := re.ReplaceAllString(str, "${1}_${2}")
		return strings.ToLower(snake)
	}

	e.functions["kebab_case"] = func(str string) string {
		re := regexp.MustCompile(`([a-z])([A-Z])`)
		kebab := re.ReplaceAllString(str, "${1}-${2}")
		return strings.ToLower(kebab)
	}

	e.functions["studly_case"] = func(str string) string {
		words := strings.FieldsFunc(str, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})
		result := ""
		for _, word := range words {
			if len(word) > 0 {
				result += strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
			}
		}
		return result
	}

	// Number formatting helpers
	e.functions["number_format"] = func(number interface{}, decimals ...int) string {
		var f float64
		switch v := number.(type) {
		case int:
			f = float64(v)
		case int64:
			f = float64(v)
		case float64:
			f = v
		case float32:
			f = float64(v)
		default:
			return "0"
		}

		precision := 2
		if len(decimals) > 0 {
			precision = decimals[0]
		}

		return fmt.Sprintf("%."+strconv.Itoa(precision)+"f", f)
	}

	e.functions["money"] = func(amount interface{}, currency ...string) string {
		var f float64
		switch v := amount.(type) {
		case int:
			f = float64(v)
		case int64:
			f = float64(v)
		case float64:
			f = v
		case float32:
			f = float64(v)
		default:
			return "$0.00"
		}

		symbol := "$"
		if len(currency) > 0 {
			symbol = currency[0]
		}

		return fmt.Sprintf("%s%.2f", symbol, f)
	}

	e.functions["percentage"] = func(value interface{}, decimals ...int) string {
		var f float64
		switch v := value.(type) {
		case int:
			f = float64(v)
		case int64:
			f = float64(v)
		case float64:
			f = v
		case float32:
			f = float64(v)
		default:
			return "0%"
		}

		precision := 2
		if len(decimals) > 0 {
			precision = decimals[0]
		}

		return fmt.Sprintf("%."+strconv.Itoa(precision)+"f%%", f)
	}

	// Laravel-style translation helpers
	e.functions["trans"] = func(key string, params ...interface{}) string {
		// This should be integrated with localization system
		return key
	}

	e.functions["trans_choice"] = func(key string, count int, params ...interface{}) string {
		// This should be integrated with localization system
		return key
	}

	e.functions["__"] = func(key string, params ...interface{}) string {
		// This should be integrated with localization system
		return key
	}

	e.functions["lang"] = func(key string, params ...interface{}) string {
		// This should be integrated with localization system
		return key
	}

	// Laravel-style utility helpers
	e.functions["optional"] = func(value interface{}) *OptionalValue {
		return &OptionalValue{value: value}
	}

	e.functions["blank"] = func(value interface{}) bool {
		if value == nil {
			return true
		}
		switch v := value.(type) {
		case string:
			return strings.TrimSpace(v) == ""
		case []interface{}:
			return len(v) == 0
		case map[string]interface{}:
			return len(v) == 0
		default:
			return false
		}
	}

	e.functions["filled"] = func(value interface{}) bool {
		return !e.functions["blank"].(func(interface{}) bool)(value)
	}

	e.functions["tap"] = func(value interface{}, callback func(interface{}) interface{}) interface{} {
		callback(value)
		return value
	}

	e.functions["with"] = func(value interface{}, callback func(interface{}) interface{}) interface{} {
		return callback(value)
	}

	e.functions["rescue"] = func(callback func() interface{}, rescue interface{}) interface{} {
		defer func() {
			if r := recover(); r != nil {
				// Return rescue value on panic
			}
		}()
		return callback()
	}

	e.functions["retry"] = func(times int, callback func() interface{}) interface{} {
		for i := 0; i < times; i++ {
			defer func() {
				if r := recover(); r != nil && i < times-1 {
					// Continue to next iteration
				}
			}()
			return callback()
		}
		return nil
	}

	e.functions["throw_if"] = func(condition bool, message string) interface{} {
		if condition {
			panic(message)
		}
		return nil
	}

	e.functions["throw_unless"] = func(condition bool, message string) interface{} {
		if !condition {
			panic(message)
		}
		return nil
	}

	e.functions["abort"] = func(code int, message ...string) interface{} {
		msg := "Aborted"
		if len(message) > 0 {
			msg = message[0]
		}
		panic(fmt.Sprintf("HTTP %d: %s", code, msg))
	}

	e.functions["abort_if"] = func(condition bool, code int, message ...string) interface{} {
		if condition {
			e.functions["abort"].(func(int, ...string) interface{})(code, message...)
		}
		return nil
	}

	e.functions["abort_unless"] = func(condition bool, code int, message ...string) interface{} {
		if !condition {
			e.functions["abort"].(func(int, ...string) interface{})(code, message...)
		}
		return nil
	}
}

// Collection represents a Laravel-like collection
type Collection struct {
	items interface{}
}

// NewCollection creates a new collection
func NewCollection(items interface{}) *Collection {
	return &Collection{items: items}
}

// Count returns the number of items in the collection
func (c *Collection) Count() int {
	value := reflect.ValueOf(c.items)
	switch value.Kind() {
	case reflect.Slice, reflect.Array:
		return value.Len()
	case reflect.Map:
		return value.Len()
	default:
		return 0
	}
}

// IsEmpty returns true if the collection is empty
func (c *Collection) IsEmpty() bool {
	return c.Count() == 0
}

// IsNotEmpty returns true if the collection is not empty
func (c *Collection) IsNotEmpty() bool {
	return c.Count() > 0
}

// First returns the first item in the collection
func (c *Collection) First() interface{} {
	value := reflect.ValueOf(c.items)
	switch value.Kind() {
	case reflect.Slice, reflect.Array:
		if value.Len() > 0 {
			return value.Index(0).Interface()
		}
	}
	return nil
}

// Last returns the last item in the collection
func (c *Collection) Last() interface{} {
	value := reflect.ValueOf(c.items)
	switch value.Kind() {
	case reflect.Slice, reflect.Array:
		if value.Len() > 0 {
			return value.Index(value.Len() - 1).Interface()
		}
	}
	return nil
}

// LoopVariable represents Laravel's $loop variable in foreach
type LoopVariable struct {
	data  interface{}
	index int
	count int
}

// NewLoopVariable creates a new loop variable
func NewLoopVariable(data interface{}) *LoopVariable {
	count := 0
	value := reflect.ValueOf(data)
	switch value.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		count = value.Len()
	}

	return &LoopVariable{
		data:  data,
		index: 0,
		count: count,
	}
}

// Index returns the current loop index (0-based)
func (l *LoopVariable) Index() int {
	return l.index
}

// Iteration returns the current loop iteration (1-based)
func (l *LoopVariable) Iteration() int {
	return l.index + 1
}

// Remaining returns the number of remaining iterations
func (l *LoopVariable) Remaining() int {
	return l.count - l.index - 1
}

// Count returns the total number of items
func (l *LoopVariable) Count() int {
	return l.count
}

// First returns true if this is the first iteration
func (l *LoopVariable) First() bool {
	return l.index == 0
}

// Last returns true if this is the last iteration
func (l *LoopVariable) Last() bool {
	return l.index == l.count-1
}

// Even returns true if this is an even iteration (2nd, 4th, etc.)
func (l *LoopVariable) Even() bool {
	return (l.index+1)%2 == 0
}

// Odd returns true if this is an odd iteration (1st, 3rd, etc.)
func (l *LoopVariable) Odd() bool {
	return (l.index+1)%2 == 1
}

// Depth returns the nesting level of the current loop (for nested loops)
func (l *LoopVariable) Depth() int {
	return 1 // Simplified implementation
}

// Parent returns the parent loop variable (for nested loops)
func (l *LoopVariable) Parent() *LoopVariable {
	return nil // Simplified implementation
}

// Next increments the loop index
func (l *LoopVariable) Next() {
	l.index++
}

// OptionalValue represents a value that may be nil
type OptionalValue struct {
	value interface{}
}

// Get returns the value or default if nil
func (o *OptionalValue) Get(defaultValue ...interface{}) interface{} {
	if o.value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return nil
	}
	return o.value
}

// isTruthy checks if a value is truthy
// convertToInt converts various types to int
func convertToInt(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case int32:
		return int(v), nil
	case float64:
		return int(v), nil
	case float32:
		return int(v), nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", value)
	}
}

func isTruthy(value interface{}) bool {
	if value == nil {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return v != ""
	case int, int8, int16, int32, int64:
		return v != 0
	case uint, uint8, uint16, uint32, uint64:
		return v != 0
	case float32, float64:
		return v != 0
	case []interface{}:
		return len(v) > 0
	case map[string]interface{}:
		return len(v) > 0
	default:
		// Use reflection for other types
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
			return rv.Len() > 0
		case reflect.Ptr, reflect.Interface:
			return !rv.IsNil()
		default:
			return true
		}
	}
}
