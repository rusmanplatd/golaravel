package validation

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ValidationBag represents a collection of validation errors
type ValidationBag struct {
	errors map[string][]string
}

// NewValidationBag creates a new validation bag
func NewValidationBag() *ValidationBag {
	return &ValidationBag{
		errors: make(map[string][]string),
	}
}

// Add adds an error message for a field
func (vb *ValidationBag) Add(field, message string) {
	if _, exists := vb.errors[field]; !exists {
		vb.errors[field] = make([]string, 0)
	}
	vb.errors[field] = append(vb.errors[field], message)
}

// AddIf adds an error message for a field if the condition is true
func (vb *ValidationBag) AddIf(condition bool, field, message string) {
	if condition {
		vb.Add(field, message)
	}
}

// AddUnless adds an error message for a field unless the condition is true
func (vb *ValidationBag) AddUnless(condition bool, field, message string) {
	if !condition {
		vb.Add(field, message)
	}
}

// Merge merges another validation bag into this one
func (vb *ValidationBag) Merge(other *ValidationBag) {
	for field, messages := range other.errors {
		for _, message := range messages {
			vb.Add(field, message)
		}
	}
}

// Has checks if there are any errors for a field
func (vb *ValidationBag) Has(field string) bool {
	errors, exists := vb.errors[field]
	return exists && len(errors) > 0
}

// HasAny checks if there are any errors for any of the given fields
func (vb *ValidationBag) HasAny(fields ...string) bool {
	for _, field := range fields {
		if vb.Has(field) {
			return true
		}
	}
	return false
}

// Missing checks if there are no errors for a field
func (vb *ValidationBag) Missing(field string) bool {
	return !vb.Has(field)
}

// Get returns all error messages for a field
func (vb *ValidationBag) Get(field string) []string {
	if errors, exists := vb.errors[field]; exists {
		return errors
	}
	return []string{}
}

// First returns the first error message for a field
func (vb *ValidationBag) First(field string) string {
	if errors, exists := vb.errors[field]; exists && len(errors) > 0 {
		return errors[0]
	}
	return ""
}

// All returns all error messages
func (vb *ValidationBag) All() map[string][]string {
	return vb.errors
}

// Keys returns all field names that have errors
func (vb *ValidationBag) Keys() []string {
	keys := make([]string, 0, len(vb.errors))
	for field := range vb.errors {
		keys = append(keys, field)
	}
	return keys
}

// Count returns the total number of error messages
func (vb *ValidationBag) Count() int {
	count := 0
	for _, messages := range vb.errors {
		count += len(messages)
	}
	return count
}

// CountFor returns the number of error messages for a specific field
func (vb *ValidationBag) CountFor(field string) int {
	if errors, exists := vb.errors[field]; exists {
		return len(errors)
	}
	return 0
}

// IsEmpty checks if the validation bag is empty
func (vb *ValidationBag) IsEmpty() bool {
	return len(vb.errors) == 0
}

// IsNotEmpty checks if the validation bag is not empty
func (vb *ValidationBag) IsNotEmpty() bool {
	return !vb.IsEmpty()
}

// Clear clears all errors
func (vb *ValidationBag) Clear() {
	vb.errors = make(map[string][]string)
}

// ClearField clears errors for a specific field
func (vb *ValidationBag) ClearField(field string) {
	delete(vb.errors, field)
}

// Only returns errors for only the specified fields
func (vb *ValidationBag) Only(fields ...string) *ValidationBag {
	newBag := NewValidationBag()
	for _, field := range fields {
		if vb.Has(field) {
			newBag.errors[field] = vb.errors[field]
		}
	}
	return newBag
}

// Except returns errors for all fields except the specified ones
func (vb *ValidationBag) Except(fields ...string) *ValidationBag {
	newBag := NewValidationBag()
	excludeMap := make(map[string]bool)
	for _, field := range fields {
		excludeMap[field] = true
	}

	for field, messages := range vb.errors {
		if !excludeMap[field] {
			newBag.errors[field] = messages
		}
	}
	return newBag
}

// ToArray returns all error messages as a flat array
func (vb *ValidationBag) ToArray() []string {
	var messages []string
	for _, fieldMessages := range vb.errors {
		messages = append(messages, fieldMessages...)
	}
	return messages
}

// ToJSON returns the errors as JSON
func (vb *ValidationBag) ToJSON() ([]byte, error) {
	return json.Marshal(vb.errors)
}

// ToString returns all error messages as a single string
func (vb *ValidationBag) ToString() string {
	return strings.Join(vb.ToArray(), "; ")
}

// Error implements the error interface
func (vb *ValidationBag) Error() string {
	return vb.ToString()
}

// Each iterates over all error messages
func (vb *ValidationBag) Each(callback func(field string, messages []string)) {
	for field, messages := range vb.errors {
		callback(field, messages)
	}
}

// EachMessage iterates over all individual error messages
func (vb *ValidationBag) EachMessage(callback func(field, message string)) {
	for field, messages := range vb.errors {
		for _, message := range messages {
			callback(field, message)
		}
	}
}

// Transform transforms all error messages using a callback
func (vb *ValidationBag) Transform(callback func(field, message string) string) *ValidationBag {
	newBag := NewValidationBag()
	vb.EachMessage(func(field, message string) {
		newMessage := callback(field, message)
		newBag.Add(field, newMessage)
	})
	return newBag
}

// Filter filters error messages using a callback
func (vb *ValidationBag) Filter(callback func(field, message string) bool) *ValidationBag {
	newBag := NewValidationBag()
	vb.EachMessage(func(field, message string) {
		if callback(field, message) {
			newBag.Add(field, message)
		}
	})
	return newBag
}

// Unique removes duplicate error messages for each field
func (vb *ValidationBag) Unique() *ValidationBag {
	newBag := NewValidationBag()
	for field, messages := range vb.errors {
		seen := make(map[string]bool)
		for _, message := range messages {
			if !seen[message] {
				newBag.Add(field, message)
				seen[message] = true
			}
		}
	}
	return newBag
}

// Flatten returns all error messages as a flat map with dot notation keys
func (vb *ValidationBag) Flatten() map[string]string {
	flattened := make(map[string]string)
	for field, messages := range vb.errors {
		for i, message := range messages {
			if i == 0 {
				flattened[field] = message
			} else {
				flattened[fmt.Sprintf("%s.%d", field, i)] = message
			}
		}
	}
	return flattened
}

// GetMessages returns formatted error messages for display
func (vb *ValidationBag) GetMessages() map[string]interface{} {
	messages := make(map[string]interface{})
	for field, fieldMessages := range vb.errors {
		if len(fieldMessages) == 1 {
			messages[field] = fieldMessages[0]
		} else {
			messages[field] = fieldMessages
		}
	}
	return messages
}

// FormatForJSON returns the errors in a format suitable for JSON API responses
func (vb *ValidationBag) FormatForJSON() map[string]interface{} {
	return map[string]interface{}{
		"message": "The given data was invalid.",
		"errors":  vb.errors,
	}
}

// FormatForHTML returns the errors in a format suitable for HTML display
func (vb *ValidationBag) FormatForHTML() map[string]interface{} {
	formatted := make(map[string]interface{})
	for field, messages := range vb.errors {
		formatted[field] = strings.Join(messages, "<br>")
	}
	return formatted
}

// Summary returns a summary of the validation errors
func (vb *ValidationBag) Summary() map[string]interface{} {
	return map[string]interface{}{
		"total_errors": vb.Count(),
		"fields_count": len(vb.errors),
		"has_errors":   vb.IsNotEmpty(),
		"error_fields": vb.Keys(),
		"first_error":  vb.getFirstError(),
	}
}

// getFirstError returns the first error message across all fields
func (vb *ValidationBag) getFirstError() string {
	for _, messages := range vb.errors {
		if len(messages) > 0 {
			return messages[0]
		}
	}
	return ""
}

// ValidationBagCollection represents a collection of validation bags
type ValidationBagCollection struct {
	bags map[string]*ValidationBag
}

// NewValidationBagCollection creates a new validation bag collection
func NewValidationBagCollection() *ValidationBagCollection {
	return &ValidationBagCollection{
		bags: make(map[string]*ValidationBag),
	}
}

// Add adds a validation bag to the collection
func (vbc *ValidationBagCollection) Add(name string, bag *ValidationBag) {
	vbc.bags[name] = bag
}

// Get retrieves a validation bag from the collection
func (vbc *ValidationBagCollection) Get(name string) (*ValidationBag, bool) {
	bag, exists := vbc.bags[name]
	return bag, exists
}

// Has checks if a validation bag exists in the collection
func (vbc *ValidationBagCollection) Has(name string) bool {
	_, exists := vbc.bags[name]
	return exists
}

// Remove removes a validation bag from the collection
func (vbc *ValidationBagCollection) Remove(name string) {
	delete(vbc.bags, name)
}

// All returns all validation bags in the collection
func (vbc *ValidationBagCollection) All() map[string]*ValidationBag {
	return vbc.bags
}

// Keys returns all validation bag names
func (vbc *ValidationBagCollection) Keys() []string {
	keys := make([]string, 0, len(vbc.bags))
	for name := range vbc.bags {
		keys = append(keys, name)
	}
	return keys
}

// Count returns the number of validation bags
func (vbc *ValidationBagCollection) Count() int {
	return len(vbc.bags)
}

// IsEmpty checks if the collection is empty
func (vbc *ValidationBagCollection) IsEmpty() bool {
	return len(vbc.bags) == 0
}

// Clear clears all validation bags
func (vbc *ValidationBagCollection) Clear() {
	vbc.bags = make(map[string]*ValidationBag)
}

// Merge merges all validation bags into a single bag
func (vbc *ValidationBagCollection) Merge() *ValidationBag {
	merged := NewValidationBag()
	for _, bag := range vbc.bags {
		merged.Merge(bag)
	}
	return merged
}

// HasAnyErrors checks if any validation bag has errors
func (vbc *ValidationBagCollection) HasAnyErrors() bool {
	for _, bag := range vbc.bags {
		if bag.IsNotEmpty() {
			return true
		}
	}
	return false
}

// TotalErrorCount returns the total number of errors across all bags
func (vbc *ValidationBagCollection) TotalErrorCount() int {
	total := 0
	for _, bag := range vbc.bags {
		total += bag.Count()
	}
	return total
}
