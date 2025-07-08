package helpers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
)

// String helpers

// Str returns a string manipulation helper
func Str(s string) *StringHelper {
	return &StringHelper{value: s}
}

// StringHelper provides Laravel-like string manipulation methods
type StringHelper struct {
	value string
}

// After returns everything after the given value
func (s *StringHelper) After(search string) *StringHelper {
	if idx := strings.Index(s.value, search); idx != -1 {
		s.value = s.value[idx+len(search):]
	}
	return s
}

// AfterLast returns everything after the last occurrence of the given value
func (s *StringHelper) AfterLast(search string) *StringHelper {
	if idx := strings.LastIndex(s.value, search); idx != -1 {
		s.value = s.value[idx+len(search):]
	}
	return s
}

// Before returns everything before the given value
func (s *StringHelper) Before(search string) *StringHelper {
	if idx := strings.Index(s.value, search); idx != -1 {
		s.value = s.value[:idx]
	}
	return s
}

// BeforeLast returns everything before the last occurrence of the given value
func (s *StringHelper) BeforeLast(search string) *StringHelper {
	if idx := strings.LastIndex(s.value, search); idx != -1 {
		s.value = s.value[:idx]
	}
	return s
}

// Between returns the portion of a string between two given values
func (s *StringHelper) Between(from, to string) *StringHelper {
	fromIdx := strings.Index(s.value, from)
	if fromIdx == -1 {
		s.value = ""
		return s
	}

	start := fromIdx + len(from)
	toIdx := strings.Index(s.value[start:], to)
	if toIdx == -1 {
		s.value = ""
		return s
	}

	s.value = s.value[start : start+toIdx]
	return s
}

// Camel converts a string to camelCase
func (s *StringHelper) Camel() *StringHelper {
	words := strings.FieldsFunc(s.value, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})

	if len(words) == 0 {
		return s
	}

	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		if len(words[i]) > 0 {
			result += strings.ToUpper(string(words[i][0])) + strings.ToLower(words[i][1:])
		}
	}

	s.value = result
	return s
}

// Contains determines if a string contains a given substring
func (s *StringHelper) Contains(needle string) bool {
	return strings.Contains(s.value, needle)
}

// ContainsAll determines if a string contains all given substrings
func (s *StringHelper) ContainsAll(needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(s.value, needle) {
			return false
		}
	}
	return true
}

// EndsWith determines if a string ends with the given value
func (s *StringHelper) EndsWith(suffix string) bool {
	return strings.HasSuffix(s.value, suffix)
}

// Finish ensures a string ends with a single instance of a given value
func (s *StringHelper) Finish(cap string) *StringHelper {
	if !strings.HasSuffix(s.value, cap) {
		s.value += cap
	}
	return s
}

// Is determines if a string matches a given pattern
func (s *StringHelper) Is(pattern string) bool {
	// Simple pattern matching with * wildcard
	if pattern == "*" {
		return true
	}

	if !strings.Contains(pattern, "*") {
		return s.value == pattern
	}

	// Convert pattern to regex-like matching
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return s.value == pattern
	}

	str := s.value
	for i, part := range parts {
		if part == "" {
			continue
		}

		if i == 0 {
			if !strings.HasPrefix(str, part) {
				return false
			}
			str = str[len(part):]
		} else if i == len(parts)-1 {
			return strings.HasSuffix(str, part)
		} else {
			idx := strings.Index(str, part)
			if idx == -1 {
				return false
			}
			str = str[idx+len(part):]
		}
	}

	return true
}

// Kebab converts a string to kebab-case
func (s *StringHelper) Kebab() *StringHelper {
	words := strings.FieldsFunc(s.value, func(r rune) bool {
		return r == '_' || r == ' ' || (r >= 'A' && r <= 'Z')
	})

	s.value = strings.ToLower(strings.Join(words, "-"))
	return s
}

// Length returns the length of the string
func (s *StringHelper) Length() int {
	return len(s.value)
}

// Limit limits the number of characters in a string
func (s *StringHelper) Limit(limit int, end ...string) *StringHelper {
	if len(s.value) <= limit {
		return s
	}

	ending := "..."
	if len(end) > 0 {
		ending = end[0]
	}

	s.value = s.value[:limit] + ending
	return s
}

// Lower converts a string to lowercase
func (s *StringHelper) Lower() *StringHelper {
	s.value = strings.ToLower(s.value)
	return s
}

// Ltrim strips whitespace from the beginning of a string
func (s *StringHelper) Ltrim(cutset ...string) *StringHelper {
	if len(cutset) > 0 {
		s.value = strings.TrimLeft(s.value, cutset[0])
	} else {
		s.value = strings.TrimLeftFunc(s.value, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
	}
	return s
}

// PadBoth pads both sides of a string with another string
func (s *StringHelper) PadBoth(length int, pad string) *StringHelper {
	if len(s.value) >= length {
		return s
	}

	totalPad := length - len(s.value)
	leftPad := totalPad / 2
	rightPad := totalPad - leftPad

	s.value = strings.Repeat(pad, leftPad) + s.value + strings.Repeat(pad, rightPad)
	return s
}

// PadLeft pads the left side of a string with another string
func (s *StringHelper) PadLeft(length int, pad string) *StringHelper {
	if len(s.value) >= length {
		return s
	}

	padLength := length - len(s.value)
	s.value = strings.Repeat(pad, padLength) + s.value
	return s
}

// PadRight pads the right side of a string with another string
func (s *StringHelper) PadRight(length int, pad string) *StringHelper {
	if len(s.value) >= length {
		return s
	}

	padLength := length - len(s.value)
	s.value = s.value + strings.Repeat(pad, padLength)
	return s
}

// Pascal converts a string to PascalCase
func (s *StringHelper) Pascal() *StringHelper {
	words := strings.FieldsFunc(s.value, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})

	var result strings.Builder
	for _, word := range words {
		if len(word) > 0 {
			result.WriteString(strings.ToUpper(string(word[0])))
			result.WriteString(strings.ToLower(word[1:]))
		}
	}

	s.value = result.String()
	return s
}

// Plural converts a string to its plural form (basic implementation)
func (s *StringHelper) Plural() *StringHelper {
	if strings.HasSuffix(s.value, "y") {
		s.value = s.value[:len(s.value)-1] + "ies"
	} else if strings.HasSuffix(s.value, "s") ||
		strings.HasSuffix(s.value, "sh") ||
		strings.HasSuffix(s.value, "ch") ||
		strings.HasSuffix(s.value, "x") ||
		strings.HasSuffix(s.value, "z") {
		s.value += "es"
	} else {
		s.value += "s"
	}
	return s
}

// Random generates a random string
func (s *StringHelper) Random(length int) *StringHelper {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	bytes := make([]byte, length)
	rand.Read(bytes)

	for i, b := range bytes {
		bytes[i] = charset[b%byte(len(charset))]
	}

	s.value = string(bytes)
	return s
}

// Replace replaces all occurrences of the search string with the replacement string
func (s *StringHelper) Replace(search, replace string) *StringHelper {
	s.value = strings.ReplaceAll(s.value, search, replace)
	return s
}

// ReplaceFirst replaces the first occurrence of the search string
func (s *StringHelper) ReplaceFirst(search, replace string) *StringHelper {
	s.value = strings.Replace(s.value, search, replace, 1)
	return s
}

// ReplaceLast replaces the last occurrence of the search string
func (s *StringHelper) ReplaceLast(search, replace string) *StringHelper {
	idx := strings.LastIndex(s.value, search)
	if idx != -1 {
		s.value = s.value[:idx] + replace + s.value[idx+len(search):]
	}
	return s
}

// Rtrim strips whitespace from the end of a string
func (s *StringHelper) Rtrim(cutset ...string) *StringHelper {
	if len(cutset) > 0 {
		s.value = strings.TrimRight(s.value, cutset[0])
	} else {
		s.value = strings.TrimRightFunc(s.value, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
	}
	return s
}

// Singular converts a string to its singular form (basic implementation)
func (s *StringHelper) Singular() *StringHelper {
	if strings.HasSuffix(s.value, "ies") {
		s.value = s.value[:len(s.value)-3] + "y"
	} else if strings.HasSuffix(s.value, "es") {
		s.value = s.value[:len(s.value)-2]
	} else if strings.HasSuffix(s.value, "s") {
		s.value = s.value[:len(s.value)-1]
	}
	return s
}

// Slug generates a URL-friendly slug
func (s *StringHelper) Slug(separator ...string) *StringHelper {
	sep := "-"
	if len(separator) > 0 {
		sep = separator[0]
	}

	// Convert to lowercase and replace spaces/special chars
	s.value = strings.ToLower(s.value)
	s.value = strings.ReplaceAll(s.value, " ", sep)

	// Remove non-alphanumeric characters except separator
	var result strings.Builder
	for _, r := range s.value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || string(r) == sep {
			result.WriteRune(r)
		}
	}

	s.value = result.String()
	return s
}

// Snake converts a string to snake_case
func (s *StringHelper) Snake() *StringHelper {
	var result strings.Builder
	for i, r := range s.value {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result.WriteRune('_')
			}
			result.WriteRune(r - 'A' + 'a')
		} else if r == ' ' || r == '-' {
			result.WriteRune('_')
		} else {
			result.WriteRune(r)
		}
	}

	s.value = result.String()
	return s
}

// Start ensures a string starts with a single instance of a given value
func (s *StringHelper) Start(prefix string) *StringHelper {
	if !strings.HasPrefix(s.value, prefix) {
		s.value = prefix + s.value
	}
	return s
}

// StartsWith determines if a string starts with the given value
func (s *StringHelper) StartsWith(prefix string) bool {
	return strings.HasPrefix(s.value, prefix)
}

// Studly converts a string to StudlyCase
func (s *StringHelper) Studly() *StringHelper {
	return s.Pascal()
}

// Substr returns a portion of a string
func (s *StringHelper) Substr(start int, length ...int) *StringHelper {
	if start < 0 {
		start = len(s.value) + start
	}

	if start < 0 || start >= len(s.value) {
		s.value = ""
		return s
	}

	if len(length) > 0 {
		end := start + length[0]
		if end > len(s.value) {
			end = len(s.value)
		}
		s.value = s.value[start:end]
	} else {
		s.value = s.value[start:]
	}

	return s
}

// Title converts a string to Title Case
func (s *StringHelper) Title() *StringHelper {
	s.value = strings.Title(strings.ToLower(s.value))
	return s
}

// Trim strips whitespace from both ends of a string
func (s *StringHelper) Trim(cutset ...string) *StringHelper {
	if len(cutset) > 0 {
		s.value = strings.Trim(s.value, cutset[0])
	} else {
		s.value = strings.TrimSpace(s.value)
	}
	return s
}

// Upper converts a string to uppercase
func (s *StringHelper) Upper() *StringHelper {
	s.value = strings.ToUpper(s.value)
	return s
}

// Words limits the number of words in a string
func (s *StringHelper) Words(words int, end ...string) *StringHelper {
	wordList := strings.Fields(s.value)
	if len(wordList) <= words {
		return s
	}

	ending := "..."
	if len(end) > 0 {
		ending = end[0]
	}

	s.value = strings.Join(wordList[:words], " ") + ending
	return s
}

// String returns the final string value
func (s *StringHelper) String() string {
	return s.value
}

// Array helpers

// Collect creates a new collection from a slice
func Collect(items interface{}) *Collection {
	return &Collection{items: items}
}

// Collection provides Laravel-like collection methods
type Collection struct {
	items interface{}
}

// All returns all items in the collection
func (c *Collection) All() interface{} {
	return c.items
}

// Count returns the number of items in the collection
func (c *Collection) Count() int {
	v := reflect.ValueOf(c.items)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		return v.Len()
	}
	return 0
}

// IsEmpty determines if the collection is empty
func (c *Collection) IsEmpty() bool {
	return c.Count() == 0
}

// IsNotEmpty determines if the collection is not empty
func (c *Collection) IsNotEmpty() bool {
	return !c.IsEmpty()
}

// First returns the first item in the collection
func (c *Collection) First() interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Len() > 0 {
			return v.Index(0).Interface()
		}
	}
	return nil
}

// Last returns the last item in the collection
func (c *Collection) Last() interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Len() > 0 {
			return v.Index(v.Len() - 1).Interface()
		}
	}
	return nil
}

// Map transforms each item in the collection using a callback
func (c *Collection) Map(callback func(interface{}) interface{}) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[i] = callback(v.Index(i).Interface())
	}

	return &Collection{items: result}
}

// Filter filters the collection using a callback
func (c *Collection) Filter(callback func(interface{}) bool) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	var result []interface{}
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		if callback(item) {
			result = append(result, item)
		}
	}

	return &Collection{items: result}
}

// Reduce reduces the collection to a single value using a callback
func (c *Collection) Reduce(callback func(interface{}, interface{}) interface{}, initial interface{}) interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return initial
	}

	accumulator := initial
	for i := 0; i < v.Len(); i++ {
		accumulator = callback(accumulator, v.Index(i).Interface())
	}

	return accumulator
}

// Each iterates over each item in the collection
func (c *Collection) Each(callback func(interface{}) bool) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	for i := 0; i < v.Len(); i++ {
		if !callback(v.Index(i).Interface()) {
			break
		}
	}

	return c
}

// Where filters items that match the given key/value pair
func (c *Collection) Where(key string, value interface{}) *Collection {
	return c.Filter(func(item interface{}) bool {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		if itemValue.Kind() != reflect.Struct {
			return false
		}

		field := itemValue.FieldByName(key)
		if !field.IsValid() {
			return false
		}

		return reflect.DeepEqual(field.Interface(), value)
	})
}

// WhereIn filters items where the given key is in the given values
func (c *Collection) WhereIn(key string, values []interface{}) *Collection {
	valueMap := make(map[interface{}]bool)
	for _, v := range values {
		valueMap[v] = true
	}

	return c.Filter(func(item interface{}) bool {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		if itemValue.Kind() != reflect.Struct {
			return false
		}

		field := itemValue.FieldByName(key)
		if !field.IsValid() {
			return false
		}

		return valueMap[field.Interface()]
	})
}

// WhereNotIn filters items where the given key is not in the given values
func (c *Collection) WhereNotIn(key string, values []interface{}) *Collection {
	valueMap := make(map[interface{}]bool)
	for _, v := range values {
		valueMap[v] = true
	}

	return c.Filter(func(item interface{}) bool {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		if itemValue.Kind() != reflect.Struct {
			return false
		}

		field := itemValue.FieldByName(key)
		if !field.IsValid() {
			return false
		}

		return !valueMap[field.Interface()]
	})
}

// Pluck extracts values from a collection by key
func (c *Collection) Pluck(key string) *Collection {
	return c.Map(func(item interface{}) interface{} {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		if itemValue.Kind() != reflect.Struct {
			return nil
		}

		field := itemValue.FieldByName(key)
		if !field.IsValid() {
			return nil
		}

		return field.Interface()
	})
}

// Unique returns unique items from the collection
func (c *Collection) Unique() *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	seen := make(map[interface{}]bool)
	var result []interface{}

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return &Collection{items: result}
}

// UniqueBy returns unique items from the collection by a key
func (c *Collection) UniqueBy(key string) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	seen := make(map[interface{}]bool)
	var result []interface{}

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		if itemValue.Kind() != reflect.Struct {
			continue
		}

		field := itemValue.FieldByName(key)
		if !field.IsValid() {
			continue
		}

		keyValue := field.Interface()
		if !seen[keyValue] {
			seen[keyValue] = true
			result = append(result, item)
		}
	}

	return &Collection{items: result}
}

// SortBy sorts the collection by a given key
func (c *Collection) SortBy(key string) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	items := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		items[i] = v.Index(i).Interface()
	}

	// Simple sort implementation (you might want to use a more sophisticated sorting algorithm)
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			val1 := c.getFieldValue(items[i], key)
			val2 := c.getFieldValue(items[j], key)

			if c.compareValues(val1, val2) > 0 {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	return &Collection{items: items}
}

// SortByDesc sorts the collection by a given key in descending order
func (c *Collection) SortByDesc(key string) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	items := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		items[i] = v.Index(i).Interface()
	}

	// Simple sort implementation in descending order
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			val1 := c.getFieldValue(items[i], key)
			val2 := c.getFieldValue(items[j], key)

			if c.compareValues(val1, val2) < 0 {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	return &Collection{items: items}
}

// GroupBy groups the collection by a given key
func (c *Collection) GroupBy(key string) map[interface{}]*Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return make(map[interface{}]*Collection)
	}

	groups := make(map[interface{}][]interface{})

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		groupKey := c.getFieldValue(item, key)

		if _, exists := groups[groupKey]; !exists {
			groups[groupKey] = make([]interface{}, 0)
		}
		groups[groupKey] = append(groups[groupKey], item)
	}

	result := make(map[interface{}]*Collection)
	for k, v := range groups {
		result[k] = &Collection{items: v}
	}

	return result
}

// KeyBy keys the collection by a given key
func (c *Collection) KeyBy(key string) map[interface{}]interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return make(map[interface{}]interface{})
	}

	result := make(map[interface{}]interface{})

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		keyValue := c.getFieldValue(item, key)
		result[keyValue] = item
	}

	return result
}

// Chunk breaks the collection into smaller collections of a given size
func (c *Collection) Chunk(size int) []*Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []*Collection{}
	}

	if size <= 0 {
		return []*Collection{}
	}

	var chunks []*Collection
	for i := 0; i < v.Len(); i += size {
		end := i + size
		if end > v.Len() {
			end = v.Len()
		}

		chunk := make([]interface{}, end-i)
		for j := i; j < end; j++ {
			chunk[j-i] = v.Index(j).Interface()
		}

		chunks = append(chunks, &Collection{items: chunk})
	}

	return chunks
}

// Take returns the first n items from the collection
func (c *Collection) Take(n int) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	if n <= 0 {
		return &Collection{items: []interface{}{}}
	}

	if n >= v.Len() {
		return c
	}

	result := make([]interface{}, n)
	for i := 0; i < n; i++ {
		result[i] = v.Index(i).Interface()
	}

	return &Collection{items: result}
}

// Skip skips the first n items from the collection
func (c *Collection) Skip(n int) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	if n <= 0 {
		return c
	}

	if n >= v.Len() {
		return &Collection{items: []interface{}{}}
	}

	result := make([]interface{}, v.Len()-n)
	for i := n; i < v.Len(); i++ {
		result[i-n] = v.Index(i).Interface()
	}

	return &Collection{items: result}
}

// Slice returns a slice of the collection
func (c *Collection) Slice(start, end int) *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	if start < 0 {
		start = 0
	}
	if end > v.Len() {
		end = v.Len()
	}
	if start >= end {
		return &Collection{items: []interface{}{}}
	}

	result := make([]interface{}, end-start)
	for i := start; i < end; i++ {
		result[i-start] = v.Index(i).Interface()
	}

	return &Collection{items: result}
}

// Reverse reverses the collection
func (c *Collection) Reverse() *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[v.Len()-1-i] = v.Index(i).Interface()
	}

	return &Collection{items: result}
}

// Shuffle shuffles the collection
func (c *Collection) Shuffle() *Collection {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return c
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[i] = v.Index(i).Interface()
	}

	// Simple shuffle using crypto/rand
	for i := len(result) - 1; i > 0; i-- {
		bytes := make([]byte, 1)
		rand.Read(bytes)
		j := int(bytes[0]) % (i + 1)
		result[i], result[j] = result[j], result[i]
	}

	return &Collection{items: result}
}

// Contains checks if the collection contains a given item
func (c *Collection) Contains(item interface{}) bool {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return false
	}

	for i := 0; i < v.Len(); i++ {
		if reflect.DeepEqual(v.Index(i).Interface(), item) {
			return true
		}
	}

	return false
}

// ContainsKey checks if the collection contains a given key
func (c *Collection) ContainsKey(key string, value interface{}) bool {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return false
	}

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		fieldValue := c.getFieldValue(item, key)
		if reflect.DeepEqual(fieldValue, value) {
			return true
		}
	}

	return false
}

// Sum calculates the sum of a given key
func (c *Collection) Sum(key string) float64 {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return 0
	}

	var sum float64
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		fieldValue := c.getFieldValue(item, key)

		switch val := fieldValue.(type) {
		case int:
			sum += float64(val)
		case int32:
			sum += float64(val)
		case int64:
			sum += float64(val)
		case float32:
			sum += float64(val)
		case float64:
			sum += val
		}
	}

	return sum
}

// Avg calculates the average of a given key
func (c *Collection) Avg(key string) float64 {
	count := c.Count()
	if count == 0 {
		return 0
	}
	return c.Sum(key) / float64(count)
}

// Min finds the minimum value of a given key
func (c *Collection) Min(key string) interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array || v.Len() == 0 {
		return nil
	}

	min := c.getFieldValue(v.Index(0).Interface(), key)
	for i := 1; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		fieldValue := c.getFieldValue(item, key)
		if c.compareValues(fieldValue, min) < 0 {
			min = fieldValue
		}
	}

	return min
}

// Max finds the maximum value of a given key
func (c *Collection) Max(key string) interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array || v.Len() == 0 {
		return nil
	}

	max := c.getFieldValue(v.Index(0).Interface(), key)
	for i := 1; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		fieldValue := c.getFieldValue(item, key)
		if c.compareValues(fieldValue, max) > 0 {
			max = fieldValue
		}
	}

	return max
}

// ToSlice converts the collection to a slice
func (c *Collection) ToSlice() []interface{} {
	v := reflect.ValueOf(c.items)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []interface{}{}
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[i] = v.Index(i).Interface()
	}

	return result
}

// ToMap converts the collection to a map using a key field
func (c *Collection) ToMap(key string) map[interface{}]interface{} {
	return c.KeyBy(key)
}

// ToJSON converts the collection to JSON
func (c *Collection) ToJSON() ([]byte, error) {
	return json.Marshal(c.items)
}

// Helper methods for Collection

// getFieldValue extracts a field value from an item
func (c *Collection) getFieldValue(item interface{}, key string) interface{} {
	itemValue := reflect.ValueOf(item)
	if itemValue.Kind() == reflect.Ptr {
		itemValue = itemValue.Elem()
	}

	if itemValue.Kind() != reflect.Struct {
		return nil
	}

	field := itemValue.FieldByName(key)
	if !field.IsValid() {
		return nil
	}

	return field.Interface()
}

// compareValues compares two values and returns -1, 0, or 1
func (c *Collection) compareValues(a, b interface{}) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	switch va := a.(type) {
	case int:
		if vb, ok := b.(int); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case int32:
		if vb, ok := b.(int32); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case int64:
		if vb, ok := b.(int64); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case float32:
		if vb, ok := b.(float32); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case float64:
		if vb, ok := b.(float64); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case string:
		if vb, ok := b.(string); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case time.Time:
		if vb, ok := b.(time.Time); ok {
			if va.Before(vb) {
				return -1
			} else if va.After(vb) {
				return 1
			}
			return 0
		}
	}

	// Fallback to string comparison
	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)
	if aStr < bStr {
		return -1
	} else if aStr > bStr {
		return 1
	}
	return 0
}

// Collection helper functions

// CollectSlice creates a collection from a slice
func CollectSlice(slice []interface{}) *Collection {
	return &Collection{items: slice}
}

// CollectMap creates a collection from a map
func CollectMap(m map[interface{}]interface{}) *Collection {
	items := make([]interface{}, 0, len(m))
	for _, v := range m {
		items = append(items, v)
	}
	return &Collection{items: items}
}

// CollectRange creates a collection from a range of numbers
func CollectRange(start, end int) *Collection {
	if start > end {
		return &Collection{items: []interface{}{}}
	}

	items := make([]interface{}, end-start+1)
	for i := start; i <= end; i++ {
		items[i-start] = i
	}

	return &Collection{items: items}
}

// CollectTimes creates a collection by calling a callback n times
func CollectTimes(n int, callback func(int) interface{}) *Collection {
	items := make([]interface{}, n)
	for i := 0; i < n; i++ {
		items[i] = callback(i)
	}
	return &Collection{items: items}
}

// Utility helpers

// Env retrieves an environment variable with optional default
func Env(key string, defaultValue ...string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return ""
}

// EnvBool retrieves a boolean environment variable
func EnvBool(key string, defaultValue ...bool) bool {
	value := os.Getenv(key)
	if value == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}

	switch strings.ToLower(value) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}
}

// EnvInt retrieves an integer environment variable
func EnvInt(key string, defaultValue ...int) int {
	value := os.Getenv(key)
	if value == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	if intValue, err := strconv.Atoi(value); err == nil {
		return intValue
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return 0
}

// Config retrieves a configuration value (placeholder)
func Config(key string, defaultValue ...interface{}) interface{} {
	// This would integrate with the actual config system
	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return nil
}

// Now returns the current time
func Now() time.Time {
	return time.Now()
}

// Today returns today's date at midnight
func Today() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// Carbon creates a new time instance (placeholder for a more robust time library)
func Carbon(t time.Time) *CarbonHelper {
	return &CarbonHelper{time: t}
}

// CarbonHelper provides Laravel Carbon-like time manipulation
type CarbonHelper struct {
	time time.Time
}

// AddDays adds days to the time
func (c *CarbonHelper) AddDays(days int) *CarbonHelper {
	c.time = c.time.AddDate(0, 0, days)
	return c
}

// AddHours adds hours to the time
func (c *CarbonHelper) AddHours(hours int) *CarbonHelper {
	c.time = c.time.Add(time.Duration(hours) * time.Hour)
	return c
}

// AddMinutes adds minutes to the time
func (c *CarbonHelper) AddMinutes(minutes int) *CarbonHelper {
	c.time = c.time.Add(time.Duration(minutes) * time.Minute)
	return c
}

// Format formats the time
func (c *CarbonHelper) Format(layout string) string {
	return c.time.Format(layout)
}

// ToDateString returns date in Y-m-d format
func (c *CarbonHelper) ToDateString() string {
	return c.time.Format("2006-01-02")
}

// ToTimeString returns time in H:i:s format
func (c *CarbonHelper) ToTimeString() string {
	return c.time.Format("15:04:05")
}

// ToDateTimeString returns datetime in Y-m-d H:i:s format
func (c *CarbonHelper) ToDateTimeString() string {
	return c.time.Format("2006-01-02 15:04:05")
}

// Time returns the underlying time.Time
func (c *CarbonHelper) Time() time.Time {
	return c.time
}

// ID and UUID helpers

// ULID generates a new ULID
func ULID() string {
	return ulid.Make().String()
}

// UUID generates a new UUID (using crypto/rand for simplicity)
func UUID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)

	// Set version (4) and variant bits
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

// Random string generation

// RandomString generates a random string of given length
func RandomString(length int) string {
	return Str("").Random(length).String()
}

// RandomBytes generates random bytes
func RandomBytes(length int) []byte {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return bytes
}

// RandomHex generates a random hex string
func RandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// RandomBase64 generates a random base64 string
func RandomBase64(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// Path helpers

// BasePath returns the base path of the application
func BasePath(path ...string) string {
	base, _ := os.Getwd()
	if len(path) > 0 {
		return filepath.Join(base, filepath.Join(path...))
	}
	return base
}

// AppPath returns the app directory path
func AppPath(path ...string) string {
	paths := append([]string{"app"}, path...)
	return BasePath(paths...)
}

// ConfigPath returns the config directory path
func ConfigPath(path ...string) string {
	paths := append([]string{"config"}, path...)
	return BasePath(paths...)
}

// DatabasePath returns the database directory path
func DatabasePath(path ...string) string {
	paths := append([]string{"database"}, path...)
	return BasePath(paths...)
}

// PublicPath returns the public directory path
func PublicPath(path ...string) string {
	paths := append([]string{"public"}, path...)
	return BasePath(paths...)
}

// ResourcePath returns the resources directory path
func ResourcePath(path ...string) string {
	paths := append([]string{"resources"}, path...)
	return BasePath(paths...)
}

// StoragePath returns the storage directory path
func StoragePath(path ...string) string {
	paths := append([]string{"storage"}, path...)
	return BasePath(paths...)
}

// URL helpers

// URL generates a URL for the given path
func URL(path string, parameters ...map[string]string) string {
	base := Env("APP_URL", "http://localhost:8080")

	u, err := url.Parse(base)
	if err != nil {
		return path
	}

	u.Path = filepath.Join(u.Path, path)

	if len(parameters) > 0 {
		q := u.Query()
		for key, value := range parameters[0] {
			q.Set(key, value)
		}
		u.RawQuery = q.Encode()
	}

	return u.String()
}

// Asset generates a URL for an asset
func Asset(path string) string {
	return URL("/assets/" + strings.TrimPrefix(path, "/"))
}

// Route generates a URL for a named route (placeholder)
func Route(name string, parameters ...map[string]interface{}) string {
	// This would integrate with the router to generate URLs for named routes
	return "/" + name
}

// Validation helpers

// Filled determines if a value is not empty
func Filled(value interface{}) bool {
	if value == nil {
		return false
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String() != ""
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() > 0
	case reflect.Ptr:
		return !v.IsNil() && Filled(v.Elem().Interface())
	default:
		return true
	}
}

// Blank determines if a value is empty
func Blank(value interface{}) bool {
	return !Filled(value)
}

// Optional returns a pointer to the value if it's not empty
func Optional(value interface{}) interface{} {
	if Blank(value) {
		return nil
	}
	return value
}

// Value returns the value or default if empty
func Value(value, defaultValue interface{}) interface{} {
	if Blank(value) {
		return defaultValue
	}
	return value
}

// Response helpers

// Response creates a JSON response
func JSONResponse(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

// SuccessResponse creates a success JSON response
func SuccessResponse(c *gin.Context, data interface{}, message ...string) {
	response := gin.H{
		"success": true,
		"data":    data,
	}

	if len(message) > 0 {
		response["message"] = message[0]
	}

	c.JSON(200, response)
}

// ErrorResponse creates an error JSON response
func ErrorResponse(c *gin.Context, status int, message string, errors ...interface{}) {
	response := gin.H{
		"success": false,
		"message": message,
	}

	if len(errors) > 0 {
		response["errors"] = errors[0]
	}

	c.JSON(status, response)
}

// RedirectTo creates a redirect response with optional status code
func RedirectTo(c *gin.Context, url string, status ...int) {
	code := 302
	if len(status) > 0 {
		code = status[0]
	}
	c.Redirect(code, url)
}

// RedirectBack redirects back to the previous page
func RedirectBack(c *gin.Context, fallback ...string) {
	referer := c.GetHeader("Referer")
	if referer == "" && len(fallback) > 0 {
		referer = fallback[0]
	}
	if referer == "" {
		referer = "/"
	}
	c.Redirect(302, referer)
}

// Abort aborts the request with a status code
func Abort(c *gin.Context, status int, message ...string) {
	if len(message) > 0 {
		c.JSON(status, gin.H{"error": message[0]})
	}
	c.Abort()
}

// File helpers

// FileExists checks if a file exists
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// FileGet reads the contents of a file
func FileGet(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// FilePut writes content to a file
func FilePut(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// FileAppend appends content to a file
func FileAppend(path, content string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	return err
}

// FileCopy copies a file
func FileCopy(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// FileDelete deletes a file
func FileDelete(path string) error {
	return os.Remove(path)
}

// Math helpers

// Max returns the maximum of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Abs returns the absolute value of an integer
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Pointer helpers

// StringPtr returns a pointer to the given string
func StringPtr(s string) *string {
	return &s
}

// IntPtr returns a pointer to the given int
func IntPtr(i int) *int {
	return &i
}

// BoolPtr returns a pointer to the given bool value
func BoolPtr(b bool) *bool {
	return &b
}

// GetIntQuery gets an integer query parameter with a default value
func GetIntQuery(c *gin.Context, key string, defaultValue int) int {
	if value := c.Query(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetStringQuery gets a string query parameter with a default value
func GetStringQuery(c *gin.Context, key string, defaultValue string) string {
	if value := c.Query(key); value != "" {
		return value
	}
	return defaultValue
}

// GetBoolQuery gets a boolean query parameter with a default value
func GetBoolQuery(c *gin.Context, key string, defaultValue bool) bool {
	if value := c.Query(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
