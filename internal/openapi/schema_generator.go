package openapi

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SchemaGenerator generates OpenAPI schemas from Go types
type SchemaGenerator struct {
	generator *Generator
	schemas   map[string]*Schema
}

// NewSchemaGenerator creates a new schema generator
func NewSchemaGenerator(generator *Generator) *SchemaGenerator {
	return &SchemaGenerator{
		generator: generator,
		schemas:   make(map[string]*Schema),
	}
}

// GenerateSchema generates an OpenAPI schema for a Go type
func (sg *SchemaGenerator) GenerateSchema(t reflect.Type) *Schema {
	return sg.generateSchemaWithName(t, "")
}

// GenerateSchemaWithName generates an OpenAPI schema with a specific name
func (sg *SchemaGenerator) GenerateSchemaWithName(t reflect.Type, name string) *Schema {
	return sg.generateSchemaWithName(t, name)
}

// generateSchemaWithName is the internal implementation for schema generation
func (sg *SchemaGenerator) generateSchemaWithName(t reflect.Type, name string) *Schema {
	// Handle pointers
	if t.Kind() == reflect.Ptr {
		schema := sg.generateSchemaWithName(t.Elem(), name)
		if schema != nil {
			schema.Nullable = true
		}
		return schema
	}

	// Handle basic types
	if schema := sg.generateBasicTypeSchema(t); schema != nil {
		return schema
	}

	// Handle arrays and slices
	if t.Kind() == reflect.Array || t.Kind() == reflect.Slice {
		return sg.generateArraySchema(t)
	}

	// Handle maps
	if t.Kind() == reflect.Map {
		return sg.generateMapSchema(t)
	}

	// Handle structs
	if t.Kind() == reflect.Struct {
		return sg.generateStructSchema(t, name)
	}

	// Handle interfaces
	if t.Kind() == reflect.Interface {
		return &Schema{
			Type:        "object",
			Description: "Interface type",
		}
	}

	// Default to object type
	return &Schema{
		Type: "object",
	}
}

// generateBasicTypeSchema generates schema for basic Go types
func (sg *SchemaGenerator) generateBasicTypeSchema(t reflect.Type) *Schema {
	switch t.Kind() {
	case reflect.Bool:
		return &Schema{
			Type:    "boolean",
			Example: true,
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &Schema{
			Type:    "integer",
			Format:  sg.getIntegerFormat(t),
			Example: 42,
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return &Schema{
			Type:    "integer",
			Format:  sg.getIntegerFormat(t),
			Example: 42,
			Minimum: 0,
		}
	case reflect.Float32, reflect.Float64:
		return &Schema{
			Type:    "number",
			Format:  sg.getFloatFormat(t),
			Example: 3.14,
		}
	case reflect.String:
		return sg.generateStringSchema(t)
	}

	// Handle special types
	switch t {
	case reflect.TypeOf(time.Time{}):
		return &Schema{
			Type:    "string",
			Format:  "date-time",
			Example: "2023-01-01T00:00:00Z",
		}
	}

	return nil
}

// generateStringSchema generates schema for string types with special handling
func (sg *SchemaGenerator) generateStringSchema(t reflect.Type) *Schema {
	schema := &Schema{
		Type:    "string",
		Example: "string",
	}

	// Check for specific string types based on name and package
	typeName := t.Name()
	pkgPath := t.PkgPath()

	// Handle ULID types from different packages
	if strings.Contains(pkgPath, "ulid") || typeName == "ULID" || strings.HasSuffix(typeName, "ID") {
		schema.Format = "ulid"
		schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
		schema.Example = "01H8XYZ123456789ABCDEF0123"
		schema.Description = "ULID (Universally Unique Lexicographically Sortable Identifier)"
		schema.MinLength = 26
		schema.MaxLength = 26
		return schema
	}

	switch typeName {
	case "UUID":
		schema.Format = "uuid"
		schema.Pattern = "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$"
		schema.Example = "550e8400-e29b-41d4-a716-446655440000"
		schema.Description = "UUID (Universally Unique Identifier)"
		schema.MinLength = 36
		schema.MaxLength = 36
	case "Email":
		schema.Format = "email"
		schema.Example = "user@example.com"
		schema.Description = "Email address"
		schema.MaxLength = 255
	case "URL":
		schema.Format = "uri"
		schema.Example = "https://example.com"
		schema.Description = "URL"
		schema.MaxLength = 2048
	case "Password":
		schema.Format = "password"
		schema.Example = "********"
		schema.Description = "Password (hidden)"
		schema.WriteOnly = true
		schema.MinLength = 8
		schema.MaxLength = 255
	}

	return schema
}

// generateArraySchema generates schema for array/slice types
func (sg *SchemaGenerator) generateArraySchema(t reflect.Type) *Schema {
	itemType := t.Elem()
	itemSchema := sg.generateSchemaWithName(itemType, "")

	return &Schema{
		Type:  "array",
		Items: itemSchema,
	}
}

// generateMapSchema generates schema for map types
func (sg *SchemaGenerator) generateMapSchema(t reflect.Type) *Schema {
	valueType := t.Elem()
	valueSchema := sg.generateSchemaWithName(valueType, "")

	return &Schema{
		Type:                 "object",
		AdditionalProperties: valueSchema,
	}
}

// generateStructSchema generates schema for struct types
func (sg *SchemaGenerator) generateStructSchema(t reflect.Type, name string) *Schema {
	// Generate schema name if not provided
	if name == "" {
		name = t.Name()
		if name == "" {
			name = "Object"
		}
	}

	// Check if schema already exists
	if _, exists := sg.schemas[name]; exists {
		return &Schema{Ref: fmt.Sprintf("#/components/schemas/%s", name)}
	}

	// Create new schema
	schema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   make([]string, 0),
	}

	// Add to schemas map to prevent infinite recursion
	sg.schemas[name] = schema

	// Process struct fields
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Handle embedded structs (like BaseModel)
		if field.Anonymous {
			sg.processEmbeddedStruct(schema, field)
			continue
		}

		// Get field name from JSON tag or field name
		fieldName := sg.getFieldName(field)
		if fieldName == "-" {
			continue
		}

		// Generate field schema
		fieldSchema := sg.generateSchemaWithName(field.Type, "")

		// Add field information from tags
		sg.enrichFieldSchema(fieldSchema, field)

		// Special handling for GoLaravel patterns
		sg.applyGoLaravelPatterns(fieldSchema, field, fieldName)

		// Add to properties
		schema.Properties[fieldName] = fieldSchema

		// Check if field is required
		if sg.isFieldRequired(field) {
			schema.Required = append(schema.Required, fieldName)
		}
	}

	// Add to generator's components
	if sg.generator != nil && sg.generator.spec.Components != nil {
		sg.generator.spec.Components.Schemas[name] = schema
	}

	return &Schema{Ref: fmt.Sprintf("#/components/schemas/%s", name)}
}

// processEmbeddedStruct processes embedded structs like BaseModel
func (sg *SchemaGenerator) processEmbeddedStruct(schema *Schema, field reflect.StructField) {
	embeddedType := field.Type

	// Process fields from embedded struct
	for i := 0; i < embeddedType.NumField(); i++ {
		embeddedField := embeddedType.Field(i)

		// Skip unexported fields
		if !embeddedField.IsExported() {
			continue
		}

		// Get field name from JSON tag or field name
		fieldName := sg.getFieldName(embeddedField)
		if fieldName == "-" {
			continue
		}

		// Generate field schema
		fieldSchema := sg.generateSchemaWithName(embeddedField.Type, "")

		// Add field information from tags
		sg.enrichFieldSchema(fieldSchema, embeddedField)

		// Special handling for GoLaravel patterns
		sg.applyGoLaravelPatterns(fieldSchema, embeddedField, fieldName)

		// Add to properties
		schema.Properties[fieldName] = fieldSchema

		// Check if field is required
		if sg.isFieldRequired(embeddedField) {
			schema.Required = append(schema.Required, fieldName)
		}
	}
}

// applyGoLaravelPatterns applies GoLaravel-specific patterns to field schemas
func (sg *SchemaGenerator) applyGoLaravelPatterns(schema *Schema, field reflect.StructField, fieldName string) {
	// Handle common GoLaravel field patterns
	switch fieldName {
	case "id", "user_id", "role_id", "tenant_id", "created_by", "updated_by", "deleted_by":
		// ULID fields
		schema.Format = "ulid"
		schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
		schema.Example = "01H8XYZ123456789ABCDEF0123"
		schema.Description = fmt.Sprintf("%s (ULID format)", strings.ReplaceAll(fieldName, "_", " "))
		schema.MinLength = 26
		schema.MaxLength = 26

	case "created_at", "updated_at", "deleted_at":
		// Timestamp fields
		schema.Type = "string"
		schema.Format = "date-time"
		schema.Example = "2023-01-01T00:00:00Z"
		schema.Description = fmt.Sprintf("%s timestamp", strings.ReplaceAll(fieldName, "_", " "))

		// deleted_at is nullable
		if fieldName == "deleted_at" {
			schema.Nullable = true
		}

	case "email":
		// Email fields
		schema.Format = "email"
		schema.Example = "user@example.com"
		schema.Description = "Email address"
		schema.MaxLength = 255

	case "password", "password_hash":
		// Password fields
		schema.Format = "password"
		schema.WriteOnly = true
		schema.Description = "Password (write-only)"
		schema.MinLength = 8
		schema.MaxLength = 255

	case "name", "title":
		// Name/title fields
		schema.Example = "Example Name"
		schema.Description = fmt.Sprintf("%s field", strings.Title(fieldName))
		schema.MinLength = 1
		schema.MaxLength = 255

	case "description":
		// Description fields
		schema.Example = "This is a description"
		schema.Description = "Description field"
		schema.MaxLength = 1000

	case "status":
		// Status fields often use enums
		schema.Example = "active"
		schema.Description = "Status field"

	case "slug":
		// Slug fields
		schema.Pattern = "^[a-z0-9-]+$"
		schema.Example = "example-slug"
		schema.Description = "URL-friendly slug"
		schema.MaxLength = 255
	}

	// Apply field type-specific patterns
	fieldType := field.Type
	if fieldType.Kind() == reflect.String {
		// Apply string-specific patterns based on field name patterns
		if strings.Contains(fieldName, "url") || strings.Contains(fieldName, "link") {
			schema.Format = "uri"
			schema.Example = "https://example.com"
			schema.MaxLength = 2048
		} else if strings.Contains(fieldName, "phone") {
			schema.Pattern = "^\\+?[1-9]\\d{1,14}$"
			schema.Example = "+1234567890"
			schema.Description = "Phone number in E.164 format"
		} else if strings.Contains(fieldName, "color") {
			schema.Pattern = "^#[0-9A-Fa-f]{6}$"
			schema.Example = "#FF0000"
			schema.Description = "Hex color code"
		}
	}
}

// getFieldName extracts field name from JSON tag or uses field name
func (sg *SchemaGenerator) getFieldName(field reflect.StructField) string {
	jsonTag := field.Tag.Get("json")
	if jsonTag != "" {
		parts := strings.Split(jsonTag, ",")
		if len(parts) > 0 && parts[0] != "" {
			return parts[0]
		}
	}

	// Convert field name to snake_case
	return sg.toSnakeCase(field.Name)
}

// enrichFieldSchema adds additional information to field schema from struct tags
func (sg *SchemaGenerator) enrichFieldSchema(schema *Schema, field reflect.StructField) {
	// Apply binding tags
	if binding := field.Tag.Get("binding"); binding != "" {
		sg.applyBindingTagsWithDetails(schema, binding)
	}

	// Apply validation tags
	if validate := field.Tag.Get("validate"); validate != "" {
		sg.applyValidationTagsWithDetails(schema, validate)
	}

	// Apply GORM tags
	if gormTag := field.Tag.Get("gorm"); gormTag != "" {
		sg.applyGormTagsWithDetails(schema, gormTag)
	}

	// Get example from tag
	if example := field.Tag.Get("example"); example != "" {
		schema.Example = example
	}

	// Get description from tag
	if desc := field.Tag.Get("description"); desc != "" {
		schema.Description = desc
	}

	// Get format from tag
	if format := field.Tag.Get("format"); format != "" {
		schema.Format = format
	}

	// Apply detailed type mapping
	if detailedSchema := sg.getDetailedTypeMapping(field.Type); detailedSchema != nil {
		// Merge detailed schema properties only if not already set
		if schema.Format == "" && detailedSchema.Format != "" {
			schema.Format = detailedSchema.Format
		}
		if schema.Pattern == "" && detailedSchema.Pattern != "" {
			schema.Pattern = detailedSchema.Pattern
		}
		if schema.Example == nil && detailedSchema.Example != nil {
			schema.Example = detailedSchema.Example
		}
		if schema.Description == "" && detailedSchema.Description != "" {
			schema.Description = detailedSchema.Description
		}
		if schema.MinLength == 0 && detailedSchema.MinLength > 0 {
			schema.MinLength = detailedSchema.MinLength
		}
		if schema.MaxLength == 0 && detailedSchema.MaxLength > 0 {
			schema.MaxLength = detailedSchema.MaxLength
		}
		if schema.Minimum == 0 && detailedSchema.Minimum != 0 {
			schema.Minimum = detailedSchema.Minimum
		}
		if schema.Maximum == 0 && detailedSchema.Maximum != 0 {
			schema.Maximum = detailedSchema.Maximum
		}
		if !schema.Nullable && detailedSchema.Nullable {
			schema.Nullable = detailedSchema.Nullable
		}
	}
}

// applyBindingTags applies Gin binding tags to schema
func (sg *SchemaGenerator) applyBindingTags(schema *Schema, binding string) {
	tags := strings.Split(binding, ",")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		switch tag {
		case "required":
			// Required is handled at the struct level
		case "email":
			schema.Format = "email"
		case "url":
			schema.Format = "uri"
		case "min":
			// Would need additional parsing for min value
		case "max":
			// Would need additional parsing for max value
		}
	}
}

// applyValidationTags applies validation tags to schema
func (sg *SchemaGenerator) applyValidationTags(schema *Schema, validate string) {
	tags := strings.Split(validate, ",")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if strings.HasPrefix(tag, "min=") {
			// Would parse min value
		} else if strings.HasPrefix(tag, "max=") {
			// Would parse max value
		} else if tag == "email" {
			schema.Format = "email"
		} else if tag == "url" {
			schema.Format = "uri"
		}
	}
}

// applyGormTags applies GORM tags to schema
func (sg *SchemaGenerator) applyGormTags(schema *Schema, gorm string) {
	tags := strings.Split(gorm, ";")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "primaryKey" {
			schema.Description = "Primary key"
		} else if strings.HasPrefix(tag, "type:") {
			// Database type information
			dbType := strings.TrimPrefix(tag, "type:")
			if strings.Contains(dbType, "char(26)") {
				schema.Format = "ulid"
				schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
				schema.Example = "01H8XYZ123456789ABCDEF0123"
			}
		} else if tag == "not null" {
			// Field is not nullable
			schema.Nullable = false
		}
	}
}

// isFieldRequired checks if a field is required based on tags
func (sg *SchemaGenerator) isFieldRequired(field reflect.StructField) bool {
	// Check binding tag
	if binding := field.Tag.Get("binding"); binding != "" {
		return strings.Contains(binding, "required")
	}

	// Check validate tag
	if validate := field.Tag.Get("validate"); validate != "" {
		return strings.Contains(validate, "required")
	}

	// Check gorm tag
	if gorm := field.Tag.Get("gorm"); gorm != "" {
		return strings.Contains(gorm, "not null")
	}

	return false
}

// getIntegerFormat returns the appropriate format for integer types
func (sg *SchemaGenerator) getIntegerFormat(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Int32:
		return "int32"
	case reflect.Int64:
		return "int64"
	default:
		return ""
	}
}

// getFloatFormat returns the appropriate format for float types
func (sg *SchemaGenerator) getFloatFormat(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Float32:
		return "float"
	case reflect.Float64:
		return "double"
	default:
		return ""
	}
}

// toSnakeCase converts PascalCase to snake_case
func (sg *SchemaGenerator) toSnakeCase(str string) string {
	var result strings.Builder
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// getDetailedTypeMapping provides detailed type mapping with better inference
func (sg *SchemaGenerator) getDetailedTypeMapping(t reflect.Type) *Schema {
	// Handle time.Time specifically
	if t.String() == "time.Time" {
		return &Schema{
			Type:        "string",
			Format:      "date-time",
			Description: "ISO 8601 date-time format",
			Example:     "2023-01-01T00:00:00Z",
		}
	}

	// Handle *time.Time (pointer to time)
	if t.Kind() == reflect.Ptr && t.Elem().String() == "time.Time" {
		return &Schema{
			Type:        "string",
			Format:      "date-time",
			Description: "ISO 8601 date-time format",
			Example:     "2023-01-01T00:00:00Z",
			Nullable:    true,
		}
	}

	// Handle UUIDs and ULIDs
	if t.Kind() == reflect.String {
		return sg.inferStringType(t)
	}

	// Handle numeric types with better precision
	switch t.Kind() {
	case reflect.Int8, reflect.Uint8:
		return &Schema{
			Type:    "integer",
			Format:  "int32",
			Minimum: getMinValue(t),
			Maximum: getMaxValue(t),
		}
	case reflect.Int16, reflect.Uint16:
		return &Schema{
			Type:    "integer",
			Format:  "int32",
			Minimum: getMinValue(t),
			Maximum: getMaxValue(t),
		}
	case reflect.Int32, reflect.Uint32:
		return &Schema{
			Type:    "integer",
			Format:  "int32",
			Minimum: getMinValue(t),
			Maximum: getMaxValue(t),
		}
	case reflect.Int64, reflect.Uint64:
		return &Schema{
			Type:    "integer",
			Format:  "int64",
			Minimum: getMinValue(t),
			Maximum: getMaxValue(t),
		}
	case reflect.Float32:
		return &Schema{
			Type:   "number",
			Format: "float",
		}
	case reflect.Float64:
		return &Schema{
			Type:   "number",
			Format: "double",
		}
	}

	return nil
}

// inferStringType provides better string type inference
func (sg *SchemaGenerator) inferStringType(t reflect.Type) *Schema {
	schema := &Schema{Type: "string"}

	// Check if it's likely a ULID based on field name patterns
	fieldName := t.Name()
	if strings.Contains(strings.ToLower(fieldName), "id") ||
		strings.HasSuffix(strings.ToLower(fieldName), "_id") {
		schema.Format = "ulid"
		schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
		schema.Example = "01H8XYZ123456789ABCDEF0123"
		schema.Description = "ULID identifier"
	}

	return schema
}

// getMinValue returns the minimum value for numeric types
func getMinValue(t reflect.Type) float64 {
	switch t.Kind() {
	case reflect.Int8:
		return -128
	case reflect.Uint8:
		return 0
	case reflect.Int16:
		return -32768
	case reflect.Uint16:
		return 0
	case reflect.Int32:
		return -2147483648
	case reflect.Uint32:
		return 0
	case reflect.Int64:
		return -9223372036854775808
	case reflect.Uint64:
		return 0
	}
	return 0
}

// getMaxValue returns the maximum value for numeric types
func getMaxValue(t reflect.Type) float64 {
	switch t.Kind() {
	case reflect.Int8:
		return 127
	case reflect.Uint8:
		return 255
	case reflect.Int16:
		return 32767
	case reflect.Uint16:
		return 65535
	case reflect.Int32:
		return 2147483647
	case reflect.Uint32:
		return 4294967295
	case reflect.Int64:
		return 9223372036854775807
	case reflect.Uint64:
		return 18446744073709551615
	}
	return 0
}

// applyValidationTagsWithDetails provides detailed validation tag processing
func (sg *SchemaGenerator) applyValidationTagsWithDetails(schema *Schema, validate string) {
	tags := strings.Split(validate, ",")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)

		// Handle min/max with values
		if strings.HasPrefix(tag, "min=") {
			if val, err := strconv.ParseFloat(strings.TrimPrefix(tag, "min="), 64); err == nil {
				if schema.Type == "string" {
					schema.MinLength = int(val)
				} else if schema.Type == "number" || schema.Type == "integer" {
					schema.Minimum = val
				} else if schema.Type == "array" {
					schema.MinItems = int(val)
				}
			}
		} else if strings.HasPrefix(tag, "max=") {
			if val, err := strconv.ParseFloat(strings.TrimPrefix(tag, "max="), 64); err == nil {
				if schema.Type == "string" {
					schema.MaxLength = int(val)
				} else if schema.Type == "number" || schema.Type == "integer" {
					schema.Maximum = val
				} else if schema.Type == "array" {
					schema.MaxItems = int(val)
				}
			}
		} else if strings.HasPrefix(tag, "len=") {
			if val, err := strconv.Atoi(strings.TrimPrefix(tag, "len=")); err == nil {
				if schema.Type == "string" {
					schema.MinLength = val
					schema.MaxLength = val
				} else if schema.Type == "array" {
					schema.MinItems = val
					schema.MaxItems = val
				}
			}
		}

		// Handle format validations
		switch tag {
		case "email":
			schema.Format = "email"
			schema.Pattern = "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
		case "url":
			schema.Format = "uri"
		case "uuid":
			schema.Format = "uuid"
			schema.Pattern = "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$"
		case "ulid":
			schema.Format = "ulid"
			schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
		case "alpha":
			schema.Pattern = "^[a-zA-Z]+$"
		case "alphanum":
			schema.Pattern = "^[a-zA-Z0-9]+$"
		case "numeric":
			schema.Pattern = "^[0-9]+$"
		case "lowercase":
			schema.Pattern = "^[a-z]+$"
		case "uppercase":
			schema.Pattern = "^[A-Z]+$"
		}

		// Handle enum values
		if strings.HasPrefix(tag, "oneof=") {
			enumStr := strings.TrimPrefix(tag, "oneof=")
			enumValues := strings.Split(enumStr, " ")
			schema.Enum = make([]interface{}, len(enumValues))
			for i, v := range enumValues {
				schema.Enum[i] = v
			}
		}
	}
}

// applyBindingTagsWithDetails provides detailed binding tag processing
func (sg *SchemaGenerator) applyBindingTagsWithDetails(schema *Schema, binding string) {
	tags := strings.Split(binding, ",")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		switch tag {
		case "required":
			// Required is handled at the struct level
		case "email":
			schema.Format = "email"
			schema.Pattern = "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
		case "url":
			schema.Format = "uri"
		case "uuid":
			schema.Format = "uuid"
			schema.Pattern = "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$"
		case "alpha":
			schema.Pattern = "^[a-zA-Z]+$"
		case "alphanum":
			schema.Pattern = "^[a-zA-Z0-9]+$"
		case "numeric":
			schema.Pattern = "^[0-9]+$"
		}

		// Handle min/max for binding
		if strings.HasPrefix(tag, "min=") {
			if val, err := strconv.Atoi(strings.TrimPrefix(tag, "min=")); err == nil {
				if schema.Type == "string" {
					schema.MinLength = val
				} else if schema.Type == "number" || schema.Type == "integer" {
					schema.Minimum = float64(val)
				}
			}
		} else if strings.HasPrefix(tag, "max=") {
			if val, err := strconv.Atoi(strings.TrimPrefix(tag, "max=")); err == nil {
				if schema.Type == "string" {
					schema.MaxLength = val
				} else if schema.Type == "number" || schema.Type == "integer" {
					schema.Maximum = float64(val)
				}
			}
		}
	}
}

// applyGormTagsWithDetails provides detailed GORM tag processing
func (sg *SchemaGenerator) applyGormTagsWithDetails(schema *Schema, gorm string) {
	tags := strings.Split(gorm, ";")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)

		if tag == "primaryKey" {
			schema.Description = "Primary key identifier"
			schema.ReadOnly = true
		} else if tag == "autoIncrement" {
			schema.ReadOnly = true
			schema.Description = "Auto-incrementing field"
		} else if strings.HasPrefix(tag, "type:") {
			dbType := strings.TrimPrefix(tag, "type:")
			sg.applyDatabaseType(schema, dbType)
		} else if tag == "not null" {
			schema.Nullable = false
		} else if tag == "unique" {
			if schema.Description != "" {
				schema.Description += " (unique)"
			} else {
				schema.Description = "Unique field"
			}
		} else if strings.HasPrefix(tag, "size:") {
			if val, err := strconv.Atoi(strings.TrimPrefix(tag, "size:")); err == nil {
				if schema.Type == "string" {
					schema.MaxLength = val
				}
			}
		} else if strings.HasPrefix(tag, "default:") {
			defaultVal := strings.TrimPrefix(tag, "default:")
			schema.Default = defaultVal
		}
	}
}

// applyDatabaseType applies database-specific type information
func (sg *SchemaGenerator) applyDatabaseType(schema *Schema, dbType string) {
	dbType = strings.ToLower(dbType)

	if strings.Contains(dbType, "char(26)") {
		schema.Format = "ulid"
		schema.Pattern = "^[0-9A-HJKMNP-TV-Z]{26}$"
		schema.Example = "01H8XYZ123456789ABCDEF0123"
		schema.MinLength = 26
		schema.MaxLength = 26
	} else if strings.Contains(dbType, "uuid") {
		schema.Format = "uuid"
		schema.Pattern = "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$"
	} else if strings.Contains(dbType, "varchar") {
		// Extract size from varchar(size)
		re := regexp.MustCompile(`varchar\((\d+)\)`)
		if matches := re.FindStringSubmatch(dbType); len(matches) > 1 {
			if size, err := strconv.Atoi(matches[1]); err == nil {
				schema.MaxLength = size
			}
		}
	} else if strings.Contains(dbType, "text") {
		schema.Type = "string"
		schema.Description = "Long text field"
	} else if strings.Contains(dbType, "json") {
		schema.Type = "object"
		schema.Description = "JSON object"
	} else if strings.Contains(dbType, "timestamp") || strings.Contains(dbType, "datetime") {
		schema.Type = "string"
		schema.Format = "date-time"
	} else if strings.Contains(dbType, "date") {
		schema.Type = "string"
		schema.Format = "date"
	} else if strings.Contains(dbType, "time") {
		schema.Type = "string"
		schema.Format = "time"
	}
}

// ValidateSchema performs validation on generated schemas
func (sg *SchemaGenerator) ValidateSchema(schema *Schema) []string {
	var errors []string

	// Check required fields
	if schema.Type == "" && schema.Ref == "" {
		errors = append(errors, "schema must have either type or $ref")
	}

	// Validate string constraints
	if schema.Type == "string" {
		if schema.MinLength > 0 && schema.MaxLength > 0 && schema.MinLength > schema.MaxLength {
			errors = append(errors, "minLength cannot be greater than maxLength")
		}
		if schema.Pattern != "" {
			if _, err := regexp.Compile(schema.Pattern); err != nil {
				errors = append(errors, fmt.Sprintf("invalid pattern: %v", err))
			}
		}
	}

	// Validate numeric constraints
	if schema.Type == "number" || schema.Type == "integer" {
		if schema.Minimum != 0 && schema.Maximum != 0 && schema.Minimum > schema.Maximum {
			errors = append(errors, "minimum cannot be greater than maximum")
		}
	}

	// Validate array constraints
	if schema.Type == "array" {
		if schema.MinItems > 0 && schema.MaxItems > 0 && schema.MinItems > schema.MaxItems {
			errors = append(errors, "minItems cannot be greater than maxItems")
		}
		if schema.Items == nil {
			errors = append(errors, "array schema must have items definition")
		}
	}

	// Validate object constraints
	if schema.Type == "object" {
		if schema.MinProperties > 0 && schema.MaxProperties > 0 && schema.MinProperties > schema.MaxProperties {
			errors = append(errors, "minProperties cannot be greater than maxProperties")
		}
	}

	return errors
}

// GetSchemaComplexity returns a complexity score for the schema
func (sg *SchemaGenerator) GetSchemaComplexity(schema *Schema) int {
	complexity := 1

	if schema.Properties != nil {
		complexity += len(schema.Properties)
		for _, prop := range schema.Properties {
			complexity += sg.GetSchemaComplexity(prop)
		}
	}

	if schema.Items != nil {
		complexity += sg.GetSchemaComplexity(schema.Items)
	}

	if schema.AllOf != nil {
		for _, s := range schema.AllOf {
			complexity += sg.GetSchemaComplexity(s)
		}
	}

	if schema.OneOf != nil {
		for _, s := range schema.OneOf {
			complexity += sg.GetSchemaComplexity(s)
		}
	}

	if schema.AnyOf != nil {
		for _, s := range schema.AnyOf {
			complexity += sg.GetSchemaComplexity(s)
		}
	}

	return complexity
}

// GenerateRequestSchemas generates common request schemas
func (sg *SchemaGenerator) GenerateRequestSchemas() {
	// Login request schema
	sg.generator.spec.Components.Schemas["LoginRequest"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User email address",
				Example:     "user@example.com",
			},
			"password": {
				Type:        "string",
				Format:      "password",
				Description: "User password",
				Example:     "password123",
				WriteOnly:   true,
			},
			"remember": {
				Type:        "boolean",
				Description: "Remember user login",
				Example:     false,
			},
		},
		Required: []string{"email", "password"},
	}

	// Register request schema
	sg.generator.spec.Components.Schemas["RegisterRequest"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"name": {
				Type:        "string",
				Description: "User full name",
				Example:     "John Doe",
			},
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User email address",
				Example:     "user@example.com",
			},
			"password": {
				Type:        "string",
				Format:      "password",
				Description: "User password",
				Example:     "password123",
				WriteOnly:   true,
				MinLength:   8,
			},
			"password_confirmation": {
				Type:        "string",
				Format:      "password",
				Description: "Password confirmation",
				Example:     "password123",
				WriteOnly:   true,
			},
		},
		Required: []string{"name", "email", "password", "password_confirmation"},
	}

	// Create user request schema
	sg.generator.spec.Components.Schemas["CreateUserRequest"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"name": {
				Type:        "string",
				Description: "User full name",
				Example:     "John Doe",
			},
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User email address",
				Example:     "user@example.com",
			},
			"password": {
				Type:        "string",
				Format:      "password",
				Description: "User password",
				Example:     "password123",
				WriteOnly:   true,
				MinLength:   8,
			},
			"roles": {
				Type: "array",
				Items: &Schema{
					Type: "string",
				},
				Description: "User roles",
				Example:     []string{"user"},
			},
		},
		Required: []string{"name", "email", "password"},
	}

	// Update user request schema
	sg.generator.spec.Components.Schemas["UpdateUserRequest"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"name": {
				Type:        "string",
				Description: "User full name",
				Example:     "John Doe",
			},
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User email address",
				Example:     "user@example.com",
			},
			"roles": {
				Type: "array",
				Items: &Schema{
					Type: "string",
				},
				Description: "User roles",
				Example:     []string{"user"},
			},
		},
	}
}

// GenerateResponseSchemas generates common response schemas
func (sg *SchemaGenerator) GenerateResponseSchemas() {
	// User schema
	sg.generator.spec.Components.Schemas["User"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "User ID (ULID)",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "User full name",
				Example:     "John Doe",
			},
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User email address",
				Example:     "user@example.com",
			},
			"email_verified_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Email verification timestamp",
				Example:     "2023-01-01T00:00:00Z",
				Nullable:    true,
			},
			"created_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Creation timestamp",
				Example:     "2023-01-01T00:00:00Z",
			},
			"updated_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Last update timestamp",
				Example:     "2023-01-01T00:00:00Z",
			},
		},
		Required: []string{"id", "name", "email", "created_at", "updated_at"},
	}

	// Login response schema
	sg.generator.spec.Components.Schemas["LoginResponse"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"access_token": {
				Type:        "string",
				Description: "JWT access token",
				Example:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			},
			"token_type": {
				Type:        "string",
				Description: "Token type",
				Example:     "Bearer",
			},
			"expires_in": {
				Type:        "integer",
				Description: "Token expiration time in seconds",
				Example:     3600,
			},
			"user": {
				Ref: "#/components/schemas/User",
			},
		},
		Required: []string{"access_token", "token_type", "expires_in", "user"},
	}

	// Register response schema
	sg.generator.spec.Components.Schemas["RegisterResponse"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"user": {
				Ref: "#/components/schemas/User",
			},
			"access_token": {
				Type:        "string",
				Description: "JWT access token",
				Example:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			},
			"token_type": {
				Type:        "string",
				Description: "Token type",
				Example:     "Bearer",
			},
			"expires_in": {
				Type:        "integer",
				Description: "Token expiration time in seconds",
				Example:     3600,
			},
		},
		Required: []string{"user", "access_token", "token_type", "expires_in"},
	}
}

// GetGeneratedSchemas returns all generated schemas
func (sg *SchemaGenerator) GetGeneratedSchemas() map[string]*Schema {
	return sg.schemas
}

// AddSchema adds a schema to the generator
func (sg *SchemaGenerator) AddSchema(name string, schema *Schema) {
	sg.schemas[name] = schema
	if sg.generator != nil && sg.generator.spec.Components != nil {
		sg.generator.spec.Components.Schemas[name] = schema
	}
}
