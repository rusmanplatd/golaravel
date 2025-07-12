package validation

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// ValidationMiddleware provides validation middleware for Gin
type ValidationMiddleware struct {
	validator *Validator
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware() *ValidationMiddleware {
	return &ValidationMiddleware{
		validator: NewValidator(),
	}
}

// ValidateRequest validates the request with given rules
func (vm *ValidationMiddleware) ValidateRequest(rules map[string]interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := make(map[string]interface{})

		// Extract data based on content type
		if strings.Contains(c.ContentType(), "application/json") {
			if err := c.ShouldBindJSON(&data); err != nil {
				c.JSON(400, gin.H{"error": "Invalid JSON format"})
				c.Abort()
				return
			}
		} else {
			// Form data
			c.Request.ParseForm()
			for key, values := range c.Request.Form {
				if len(values) > 0 {
					data[key] = values[0]
				}
			}

			// Query parameters
			for key, values := range c.Request.URL.Query() {
				if len(values) > 0 {
					data[key] = values[0]
				}
			}
		}

		// Validate
		errors := vm.validator.ValidateMap(data, rules)
		if len(errors) > 0 {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		// Store validated data in context
		c.Set("validated_data", data)
		c.Next()
	}
}

// ValidateWithPreset validates the request with a preset
func (vm *ValidationMiddleware) ValidateWithPreset(preset string) gin.HandlerFunc {
	rules, exists := GetValidationPreset(preset)
	if !exists {
		panic(fmt.Sprintf("Validation preset '%s' not found", preset))
	}

	return vm.ValidateRequest(rules)
}

// ValidateArrayWithRules validates an array of objects with the same rules
func (vm *ValidationMiddleware) ValidateArrayWithRules(arrayField string, itemRules map[string]interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data map[string]interface{}

		// Extract data based on content type
		if strings.Contains(c.ContentType(), "application/json") {
			if err := c.ShouldBindJSON(&data); err != nil {
				c.JSON(400, gin.H{"error": "Invalid JSON format"})
				c.Abort()
				return
			}
		} else {
			c.JSON(400, gin.H{"error": "Array validation requires JSON content type"})
			c.Abort()
			return
		}

		// Check if array field exists and is an array
		arrayData, ok := data[arrayField]
		if !ok {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors": map[string][]string{
					arrayField: {"The field is required."},
				},
			})
			c.Abort()
			return
		}

		// Convert to array of maps
		arrayItems, ok := arrayData.([]interface{})
		if !ok {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors": map[string][]string{
					arrayField: {"The field must be an array."},
				},
			})
			c.Abort()
			return
		}

		// Validate each item in the array
		allErrors := make(map[string][]string)
		for i, item := range arrayItems {
			// Convert item to map
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				allErrors[fmt.Sprintf("%s.%d", arrayField, i)] = []string{"The item must be an object."}
				continue
			}

			// Validate item
			errors := vm.validator.ValidateMap(itemMap, itemRules)
			if len(errors) > 0 {
				// Add index to error keys
				for field, messages := range errors {
					allErrors[fmt.Sprintf("%s.%d.%s", arrayField, i, field)] = messages
				}
			}
		}

		if len(allErrors) > 0 {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors":  allErrors,
			})
			c.Abort()
			return
		}

		// Store validated data in context
		c.Set("validated_data", data)
		c.Next()
	}
}

// ValidateNestedData validates nested objects and arrays in the data
func (vm *ValidationMiddleware) ValidateNestedData(rules map[string]interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data map[string]interface{}

		// Extract data based on content type
		if strings.Contains(c.ContentType(), "application/json") {
			if err := c.ShouldBindJSON(&data); err != nil {
				c.JSON(400, gin.H{"error": "Invalid JSON format"})
				c.Abort()
				return
			}
		} else {
			c.JSON(400, gin.H{"error": "Nested validation requires JSON content type"})
			c.Abort()
			return
		}

		// Process rules to handle nested validation
		errors := vm.validateNestedMap(data, rules, "")
		if len(errors) > 0 {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		// Store validated data in context
		c.Set("validated_data", data)
		c.Next()
	}
}

// validateNestedMap validates a map with nested fields
func (vm *ValidationMiddleware) validateNestedMap(data map[string]interface{}, rules map[string]interface{}, prefix string) map[string][]string {
	allErrors := make(map[string][]string)

	// Process each rule
	for field, rule := range rules {
		// Check if this is a nested field (contains dot notation)
		if strings.Contains(field, ".") {
			parts := strings.SplitN(field, ".", 2)
			baseField := parts[0]
			nestedField := parts[1]

			// Handle array validation with wildcard notation (items.*.field)
			if strings.Contains(baseField, "*") || strings.Contains(nestedField, "*") {
				wildcardErrors := vm.validateWildcardField(data, field, rule, prefix)
				for k, v := range wildcardErrors {
					allErrors[k] = v
				}
				continue
			}

			// Handle regular nested object
			if nestedData, ok := data[baseField].(map[string]interface{}); ok {
				// Create nested rules map
				nestedRules := make(map[string]interface{})
				nestedRules[nestedField] = rule

				// Validate nested data
				nestedPrefix := prefix
				if prefix != "" {
					nestedPrefix += "."
				}
				nestedPrefix += baseField

				nestedErrors := vm.validateNestedMap(nestedData, nestedRules, nestedPrefix)
				for k, v := range nestedErrors {
					allErrors[k] = v
				}
			} else {
				// If nested field doesn't exist or isn't an object, check if it's required
				ruleStr, ok := rule.(string)
				if ok && strings.Contains(ruleStr, "required") {
					fullField := prefix
					if prefix != "" {
						fullField += "."
					}
					fullField += baseField
					allErrors[fullField] = []string{"The field is required and must be an object."}
				}
			}
		} else {
			// Regular field validation
			fieldRules := make(map[string]interface{})
			fieldRules[field] = rule

			// Extract the field value
			fieldData := make(map[string]interface{})
			if value, ok := data[field]; ok {
				fieldData[field] = value
			}

			// Validate the field
			errors := vm.validator.ValidateMap(fieldData, fieldRules)
			if len(errors) > 0 {
				for k, v := range errors {
					fullField := prefix
					if prefix != "" {
						fullField += "."
					}
					fullField += k
					allErrors[fullField] = v
				}
			}
		}
	}

	return allErrors
}

// validateWildcardField validates fields with wildcard notation (e.g., items.*.name)
func (vm *ValidationMiddleware) validateWildcardField(data map[string]interface{}, field string, rule interface{}, prefix string) map[string][]string {
	allErrors := make(map[string][]string)

	// Split the field by dots
	parts := strings.Split(field, ".")

	// Find the array part (the one with *)
	arrayDepth := -1
	for i, part := range parts {
		if part == "*" {
			arrayDepth = i
			break
		}
	}

	if arrayDepth == -1 {
		// No wildcard found, treat as regular field
		fieldRules := make(map[string]interface{})
		fieldRules[field] = rule
		return vm.validator.ValidateMap(data, fieldRules)
	}

	// Navigate to the array
	current := data
	path := ""
	for i := 0; i < arrayDepth; i++ {
		if i > 0 {
			path += "."
		}
		path += parts[i]

		next, ok := current[parts[i]]
		if !ok {
			// Array path doesn't exist
			ruleStr, ok := rule.(string)
			if ok && strings.Contains(ruleStr, "required") {
				fullPath := prefix
				if prefix != "" {
					fullPath += "."
				}
				fullPath += path
				allErrors[fullPath] = []string{"The field is required."}
			}
			return allErrors
		}

		// Check if we're at the array level
		if i == arrayDepth-1 {
			// This should be an array
			array, ok := next.([]interface{})
			if !ok {
				fullPath := prefix
				if prefix != "" {
					fullPath += "."
				}
				fullPath += path
				allErrors[fullPath] = []string{"The field must be an array."}
				return allErrors
			}

			// Build the rule for each array item
			restField := strings.Join(parts[arrayDepth+1:], ".")

			// Validate each array item
			for idx, item := range array {
				// Convert item to map if it's an object
				itemMap, ok := item.(map[string]interface{})
				if !ok {
					// If the next part after * is another field, this item must be an object
					if len(parts) > arrayDepth+1 {
						itemPath := fmt.Sprintf("%s.%s.%d", prefix, path, idx)
						allErrors[itemPath] = []string{"The item must be an object."}
						continue
					}

					// If * is the last part, validate the item directly
					itemRules := make(map[string]interface{})
					itemRules["value"] = rule
					itemData := map[string]interface{}{"value": item}

					errors := vm.validator.ValidateMap(itemData, itemRules)
					if len(errors) > 0 {
						itemPath := fmt.Sprintf("%s.%s.%d", prefix, path, idx)
						allErrors[itemPath] = errors["value"]
					}
					continue
				}

				// If there are more parts after *, validate nested fields in the item
				if len(parts) > arrayDepth+1 {
					itemRules := make(map[string]interface{})
					itemRules[restField] = rule

					itemPath := fmt.Sprintf("%s.%s.%d", prefix, path, idx)
					errors := vm.validateNestedMap(itemMap, itemRules, itemPath)

					for k, v := range errors {
						allErrors[k] = v
					}
				} else {
					// If * is the last part, validate the entire item
					itemRules := make(map[string]interface{})
					for k, v := range itemMap {
						itemRules[k] = rule

						// Validate each field in the item
						fieldData := map[string]interface{}{k: v}
						errors := vm.validator.ValidateMap(fieldData, map[string]interface{}{k: rule})

						if len(errors) > 0 {
							itemPath := fmt.Sprintf("%s.%s.%d.%s", prefix, path, idx, k)
							allErrors[itemPath] = errors[k]
						}
					}
				}
			}

			return allErrors
		}

		// Move to the next level
		nextMap, ok := next.(map[string]interface{})
		if !ok {
			fullPath := prefix
			if prefix != "" {
				fullPath += "."
			}
			fullPath += path
			allErrors[fullPath] = []string{"The field must be an object."}
			return allErrors
		}

		current = nextMap
	}

	return allErrors
}

// GetValidatedData extracts validated data from Gin context
func GetValidatedData(c *gin.Context) (map[string]interface{}, bool) {
	data, exists := c.Get("validated_data")
	if !exists {
		return nil, false
	}

	validatedData, ok := data.(map[string]interface{})
	return validatedData, ok
}
