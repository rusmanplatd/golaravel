package template

import (
	"encoding/json"
	"fmt"
	"html/template"
	"reflect"
	"strings"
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

	e.functions["auth"] = func() interface{} {
		// This should be integrated with authentication system
		return nil
	}

	e.functions["route"] = func(name string, params ...interface{}) string {
		// This should be integrated with routing system
		return "/" + name
	}

	e.functions["asset"] = func(path string) string {
		// This should be integrated with asset management
		return "/assets/" + strings.TrimPrefix(path, "/")
	}

	e.functions["url"] = func(path string) string {
		if strings.HasPrefix(path, "/") {
			return path
		}
		return "/" + path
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

	// Dictionary helper for component attributes
	e.functions["dict"] = func(values ...interface{}) map[string]interface{} {
		dict := make(map[string]interface{})
		for i := 0; i < len(values); i += 2 {
			if i+1 < len(values) {
				key := fmt.Sprintf("%v", values[i])
				dict[key] = values[i+1]
			}
		}
		return dict
	}

	// Array helpers
	e.functions["in_array"] = func(needle interface{}, haystack interface{}) bool {
		haystackValue := reflect.ValueOf(haystack)
		if haystackValue.Kind() != reflect.Slice && haystackValue.Kind() != reflect.Array {
			return false
		}

		for i := 0; i < haystackValue.Len(); i++ {
			if reflect.DeepEqual(needle, haystackValue.Index(i).Interface()) {
				return true
			}
		}
		return false
	}

	// Stack helpers
	e.functions["stack"] = func(stackName string) template.HTML {
		return template.HTML(e.stackMgr.Get(stackName))
	}

	e.functions["push"] = func(stackName string) string {
		return fmt.Sprintf("{{/* push %s */}}", stackName)
	}

	e.functions["endpush"] = func() string {
		return "{{/* endpush */}}"
	}

	e.functions["prepend"] = func(stackName string) string {
		return fmt.Sprintf("{{/* prepend %s */}}", stackName)
	}

	e.functions["endprepend"] = func() string {
		return "{{/* endprepend */}}"
	}

	e.functions["hasStack"] = func(stackName string) bool {
		return e.stackMgr.Has(stackName)
	}

	e.functions["array_keys"] = func(data interface{}) []interface{} {
		value := reflect.ValueOf(data)
		if value.Kind() != reflect.Map {
			return []interface{}{}
		}

		keys := make([]interface{}, 0, value.Len())
		for _, key := range value.MapKeys() {
			keys = append(keys, key.Interface())
		}
		return keys
	}

	e.functions["array_values"] = func(data interface{}) []interface{} {
		value := reflect.ValueOf(data)
		if value.Kind() != reflect.Map {
			return []interface{}{}
		}

		values := make([]interface{}, 0, value.Len())
		for _, key := range value.MapKeys() {
			values = append(values, value.MapIndex(key).Interface())
		}
		return values
	}

	// Loop helpers
	e.functions["loop"] = func(data interface{}) *LoopVariable {
		return NewLoopVariable(data)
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
