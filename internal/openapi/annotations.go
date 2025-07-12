package openapi

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// AnnotationParser parses OpenAPI annotations from Go source code
type AnnotationParser struct {
	fileSet *token.FileSet
}

// NewAnnotationParser creates a new annotation parser
func NewAnnotationParser() *AnnotationParser {
	return &AnnotationParser{
		fileSet: token.NewFileSet(),
	}
}

// ControllerAnnotation represents parsed controller-level annotations
type ControllerAnnotation struct {
	Tags        []string
	Security    []SecurityRequirement
	Responses   map[string]Response
	BasePath    string
	Description string
}

// MethodAnnotation represents parsed method-level annotations
type MethodAnnotation struct {
	Summary     string
	Description string
	Tags        []string
	OperationID string
	Deprecated  bool
	Parameters  []Parameter
	RequestBody *RequestBody
	Responses   map[string]Response
	Security    []SecurityRequirement
	Examples    map[string]interface{}
}

// ParseControllerFile parses a Go controller file for OpenAPI annotations
func (ap *AnnotationParser) ParseControllerFile(filePath string) (*ControllerAnnotation, map[string]*MethodAnnotation, error) {
	src, err := parser.ParseFile(ap.fileSet, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}

	controllerAnnotation := &ControllerAnnotation{
		Tags:      []string{},
		Security:  []SecurityRequirement{},
		Responses: make(map[string]Response),
	}

	methodAnnotations := make(map[string]*MethodAnnotation)

	// Parse package-level comments for controller annotations
	if src.Doc != nil {
		ap.parseControllerAnnotations(src.Doc.Text(), controllerAnnotation)
	}

	// Parse method annotations
	ast.Inspect(src, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if node.Doc != nil && node.Name.IsExported() {
				methodName := node.Name.Name
				annotation := ap.parseMethodAnnotations(node.Doc.Text())
				if annotation != nil {
					methodAnnotations[methodName] = annotation
				}
			}
		}
		return true
	})

	return controllerAnnotation, methodAnnotations, nil
}

// parseControllerAnnotations parses controller-level annotations
func (ap *AnnotationParser) parseControllerAnnotations(docText string, annotation *ControllerAnnotation) {
	lines := strings.Split(docText, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// @Tags
		if match := regexp.MustCompile(`@Tags\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			tags := strings.Split(match[1], ",")
			for _, tag := range tags {
				annotation.Tags = append(annotation.Tags, strings.TrimSpace(tag))
			}
		}

		// @BasePath
		if match := regexp.MustCompile(`@BasePath\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			annotation.BasePath = strings.TrimSpace(match[1])
		}

		// @Description
		if match := regexp.MustCompile(`@Description\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			annotation.Description = strings.TrimSpace(match[1])
		}

		// @Security
		if match := regexp.MustCompile(`@Security\s+(\w+)(?:\[([^\]]+)\])?`).FindStringSubmatch(line); len(match) > 1 {
			securityName := match[1]
			var scopes []string
			if len(match) > 2 && match[2] != "" {
				scopes = strings.Split(match[2], ",")
				for i, scope := range scopes {
					scopes[i] = strings.TrimSpace(scope)
				}
			}
			annotation.Security = append(annotation.Security, SecurityRequirement{
				securityName: scopes,
			})
		}
	}
}

// parseMethodAnnotations parses method-level annotations
func (ap *AnnotationParser) parseMethodAnnotations(docText string) *MethodAnnotation {
	lines := strings.Split(docText, "\n")
	annotation := &MethodAnnotation{
		Tags:       []string{},
		Parameters: []Parameter{},
		Responses:  make(map[string]Response),
		Security:   []SecurityRequirement{},
		Examples:   make(map[string]interface{}),
	}

	hasAnnotations := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// @Summary
		if match := regexp.MustCompile(`@Summary\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			annotation.Summary = strings.TrimSpace(match[1])
			hasAnnotations = true
		}

		// @Description
		if match := regexp.MustCompile(`@Description\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			annotation.Description = strings.TrimSpace(match[1])
			hasAnnotations = true
		}

		// @Tags
		if match := regexp.MustCompile(`@Tags\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			tags := strings.Split(match[1], ",")
			for _, tag := range tags {
				annotation.Tags = append(annotation.Tags, strings.TrimSpace(tag))
			}
			hasAnnotations = true
		}

		// @ID or @OperationId
		if match := regexp.MustCompile(`@(?:ID|OperationId)\s+(.+)`).FindStringSubmatch(line); len(match) > 1 {
			annotation.OperationID = strings.TrimSpace(match[1])
			hasAnnotations = true
		}

		// @Deprecated
		if regexp.MustCompile(`@Deprecated`).MatchString(line) {
			annotation.Deprecated = true
			hasAnnotations = true
		}

		// @Param
		if param := ap.parseParam(line); param != nil {
			annotation.Parameters = append(annotation.Parameters, *param)
			hasAnnotations = true
		}

		// @Success, @Failure, @Response
		if response := ap.parseResponse(line); response != nil {
			annotation.Responses[response.Code] = response.Response
			hasAnnotations = true
		}

		// @Security
		if security := ap.parseSecurity(line); security != nil {
			annotation.Security = append(annotation.Security, *security)
			hasAnnotations = true
		}

		// @RequestBody or @Body
		if requestBody := ap.parseRequestBody(line); requestBody != nil {
			annotation.RequestBody = requestBody
			hasAnnotations = true
		}

		// @Example
		if example := ap.parseExample(line); example != nil {
			annotation.Examples[example.Name] = example.Value
			hasAnnotations = true
		}
	}

	if !hasAnnotations {
		return nil
	}

	return annotation
}

// parseParam parses parameter annotations
func (ap *AnnotationParser) parseParam(line string) *Parameter {
	// @Param name in type required description
	paramRegex := regexp.MustCompile(`@Param\s+(\w+)\s+(query|path|header|cookie|formData)\s+(\w+)\s+(true|false)\s+"([^"]+)"(?:\s+(.+))?`)
	match := paramRegex.FindStringSubmatch(line)
	if len(match) < 6 {
		return nil
	}

	required := match[4] == "true"
	param := &Parameter{
		Name:        match[1],
		In:          match[2],
		Required:    required,
		Description: match[5],
		Schema: &Schema{
			Type: match[3],
		},
	}

	// Parse additional attributes
	if len(match) > 6 && match[6] != "" {
		ap.parseParamAttributes(match[6], param)
	}

	return param
}

// parseParamAttributes parses additional parameter attributes
func (ap *AnnotationParser) parseParamAttributes(attrs string, param *Parameter) {
	// Parse attributes like: default(1) minimum(1) maximum(100) enum(active,inactive)

	// Default value
	if match := regexp.MustCompile(`default\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		param.Schema.Default = ap.parseValue(match[1], param.Schema.Type)
	}

	// Minimum
	if match := regexp.MustCompile(`minimum\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		if val, err := strconv.ParseFloat(match[1], 64); err == nil {
			param.Schema.Minimum = val
		}
	}

	// Maximum
	if match := regexp.MustCompile(`maximum\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		if val, err := strconv.ParseFloat(match[1], 64); err == nil {
			param.Schema.Maximum = val
		}
	}

	// Enum values
	if match := regexp.MustCompile(`enum\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		enumValues := strings.Split(match[1], ",")
		for _, value := range enumValues {
			param.Schema.Enum = append(param.Schema.Enum, strings.TrimSpace(value))
		}
	}

	// Example
	if match := regexp.MustCompile(`example\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		param.Schema.Example = ap.parseValue(match[1], param.Schema.Type)
	}

	// Format
	if match := regexp.MustCompile(`format\(([^)]+)\)`).FindStringSubmatch(attrs); len(match) > 1 {
		param.Schema.Format = match[1]
	}
}

// ResponseInfo holds parsed response information
type ResponseInfo struct {
	Code     string
	Response Response
}

// parseResponse parses response annotations
func (ap *AnnotationParser) parseResponse(line string) *ResponseInfo {
	// @Success 200 {object} UserResponse "User details"
	// @Failure 400 {object} ErrorResponse "Bad request"
	responseRegex := regexp.MustCompile(`@(?:Success|Failure|Response)\s+(\d+)\s+\{(\w+)\}\s+(\w+)(?:\s+"([^"]+)")?`)
	match := responseRegex.FindStringSubmatch(line)
	if len(match) < 4 {
		return nil
	}

	code := match[1]
	dataType := match[2]
	schemaName := match[3]
	description := "Success"
	if len(match) > 4 && match[4] != "" {
		description = match[4]
	}

	response := Response{
		Description: description,
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{},
			},
		},
	}

	// Set schema reference or type
	if dataType == "object" || dataType == "array" {
		if dataType == "array" {
			schema := &Schema{
				Type: "array",
				Items: &Schema{
					Ref: "#/components/schemas/" + schemaName,
				},
			}
			mediaType := response.Content["application/json"]
			mediaType.Schema = schema
			response.Content["application/json"] = mediaType
		} else {
			schema := &Schema{
				Ref: "#/components/schemas/" + schemaName,
			}
			mediaType := response.Content["application/json"]
			mediaType.Schema = schema
			response.Content["application/json"] = mediaType
		}
	} else {
		schema := &Schema{
			Type: dataType,
		}
		mediaType := response.Content["application/json"]
		mediaType.Schema = schema
		response.Content["application/json"] = mediaType
	}

	return &ResponseInfo{
		Code:     code,
		Response: response,
	}
}

// parseSecurity parses security annotations
func (ap *AnnotationParser) parseSecurity(line string) *SecurityRequirement {
	// @Security BearerAuth
	// @Security OAuth2[read,write]
	securityRegex := regexp.MustCompile(`@Security\s+(\w+)(?:\[([^\]]+)\])?`)
	match := securityRegex.FindStringSubmatch(line)
	if len(match) < 2 {
		return nil
	}

	securityName := match[1]
	var scopes []string
	if len(match) > 2 && match[2] != "" {
		scopes = strings.Split(match[2], ",")
		for i, scope := range scopes {
			scopes[i] = strings.TrimSpace(scope)
		}
	}

	return &SecurityRequirement{
		securityName: scopes,
	}
}

// parseRequestBody parses request body annotations
func (ap *AnnotationParser) parseRequestBody(line string) *RequestBody {
	// @RequestBody {object} CreateUserRequest "User creation data"
	// @Body {object} CreateUserRequest true "User creation data"
	bodyRegex := regexp.MustCompile(`@(?:RequestBody|Body)\s+\{(\w+)\}\s+(\w+)(?:\s+(true|false))?(?:\s+"([^"]+)")?`)
	match := bodyRegex.FindStringSubmatch(line)
	if len(match) < 3 {
		return nil
	}

	dataType := match[1]
	schemaName := match[2]
	required := true
	if len(match) > 3 && match[3] == "false" {
		required = false
	}
	description := "Request body"
	if len(match) > 4 && match[4] != "" {
		description = match[4]
	}

	requestBody := &RequestBody{
		Description: description,
		Required:    required,
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{},
			},
		},
	}

	// Set schema reference
	if dataType == "array" {
		schema := &Schema{
			Type: "array",
			Items: &Schema{
				Ref: "#/components/schemas/" + schemaName,
			},
		}
		mediaType := requestBody.Content["application/json"]
		mediaType.Schema = schema
		requestBody.Content["application/json"] = mediaType
	} else {
		schema := &Schema{
			Ref: "#/components/schemas/" + schemaName,
		}
		mediaType := requestBody.Content["application/json"]
		mediaType.Schema = schema
		requestBody.Content["application/json"] = mediaType
	}

	return requestBody
}

// ExampleInfo holds parsed example information
type ExampleInfo struct {
	Name  string
	Value interface{}
}

// parseExample parses example annotations
func (ap *AnnotationParser) parseExample(line string) *ExampleInfo {
	// @Example request {"name": "John", "email": "john@example.com"}
	exampleRegex := regexp.MustCompile(`@Example\s+(\w+)\s+(.+)`)
	match := exampleRegex.FindStringSubmatch(line)
	if len(match) < 3 {
		return nil
	}

	name := match[1]
	valueStr := match[2]

	// Try to parse as JSON
	var value interface{}
	if strings.HasPrefix(valueStr, "{") || strings.HasPrefix(valueStr, "[") {
		// JSON object or array
		value = valueStr
	} else if strings.HasPrefix(valueStr, `"`) && strings.HasSuffix(valueStr, `"`) {
		// String value
		value = strings.Trim(valueStr, `"`)
	} else {
		// Try to parse as number or boolean
		value = ap.parseValue(valueStr, "string")
	}

	return &ExampleInfo{
		Name:  name,
		Value: value,
	}
}

// parseValue parses a string value based on the expected type
func (ap *AnnotationParser) parseValue(valueStr, expectedType string) interface{} {
	valueStr = strings.TrimSpace(valueStr)

	switch expectedType {
	case "integer", "int":
		if val, err := strconv.Atoi(valueStr); err == nil {
			return val
		}
	case "number", "float":
		if val, err := strconv.ParseFloat(valueStr, 64); err == nil {
			return val
		}
	case "boolean", "bool":
		if val, err := strconv.ParseBool(valueStr); err == nil {
			return val
		}
	}

	// Remove quotes if present
	if strings.HasPrefix(valueStr, `"`) && strings.HasSuffix(valueStr, `"`) {
		return strings.Trim(valueStr, `"`)
	}

	return valueStr
}

// ParseControllerDirectory parses all Go files in a directory for annotations
func (ap *AnnotationParser) ParseControllerDirectory(dirPath string) (map[string]*ControllerAnnotation, map[string]map[string]*MethodAnnotation, error) {
	controllerAnnotations := make(map[string]*ControllerAnnotation)
	methodAnnotations := make(map[string]map[string]*MethodAnnotation)

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		controllerAnnotation, methods, parseErr := ap.ParseControllerFile(path)
		if parseErr != nil {
			return parseErr
		}

		if controllerAnnotation != nil || len(methods) > 0 {
			fileName := filepath.Base(path)
			controllerAnnotations[fileName] = controllerAnnotation
			methodAnnotations[fileName] = methods
		}

		return nil
	})

	return controllerAnnotations, methodAnnotations, err
}

// ApplyAnnotationsToSpec applies parsed annotations to an OpenAPI specification
func (ap *AnnotationParser) ApplyAnnotationsToSpec(spec *OpenAPISpec, controllerAnnotations map[string]*ControllerAnnotation, methodAnnotations map[string]map[string]*MethodAnnotation) {
	// Apply controller-level annotations
	for _, controllerAnnotation := range controllerAnnotations {
		if controllerAnnotation.BasePath != "" && spec.Servers == nil {
			spec.Servers = []Server{
				{
					URL:         controllerAnnotation.BasePath,
					Description: "Base server",
				},
			}
		}

		// Merge tags
		for _, tag := range controllerAnnotation.Tags {
			found := false
			for _, existingTag := range spec.Tags {
				if existingTag.Name == tag {
					found = true
					break
				}
			}
			if !found {
				spec.Tags = append(spec.Tags, Tag{Name: tag, Description: controllerAnnotation.Description})
			}
		}

		// Merge security requirements
		if len(controllerAnnotation.Security) > 0 {
			spec.Security = append(spec.Security, controllerAnnotation.Security...)
		}
	}

	// Apply method-level annotations to operations
	for fileName, methods := range methodAnnotations {
		for methodName, annotation := range methods {
			ap.applyMethodAnnotationToOperation(spec, fileName, methodName, annotation)
		}
	}

	// Process @Router annotations to ensure all routes are registered
	for _, methods := range methodAnnotations {
		for methodName, annotation := range methods {
			// Check if there's a @Router annotation
			for _, line := range strings.Split(methodName, "\n") {
				if strings.Contains(line, "@Router") {
					ap.processRouterAnnotation(spec, line, annotation)
				}
			}
		}
	}
}

// applyMethodAnnotationToOperation applies method annotations to specific operations
func (ap *AnnotationParser) applyMethodAnnotationToOperation(spec *OpenAPISpec, fileName, methodName string, annotation *MethodAnnotation) {
	// Extract controller and method names for better matching
	controllerName := ap.extractControllerName(fileName)
	methodBaseName := ap.extractMethodName(methodName)

	// Look for explicit router annotations first
	if routerInfo := ap.extractRouterInfo(methodName); routerInfo != nil {
		path := routerInfo.path
		method := routerInfo.method

		// Ensure path exists in spec
		if spec.Paths == nil {
			spec.Paths = make(map[string]PathItem)
		}

		// Get or create path item
		pathItem, exists := spec.Paths[path]
		if !exists {
			pathItem = PathItem{}
		}

		// Get or create operation based on method
		operation := ap.getOrCreateOperation(&pathItem, method)

		// Apply annotation to operation
		ap.applyAnnotationToOperation(operation, annotation)

		// Update path item in spec
		spec.Paths[path] = pathItem
		return
	}

	// If no explicit router annotation, try to infer from method name and controller name
	inferredPaths := ap.inferPathsFromMethod(controllerName, methodBaseName)
	inferredMethods := ap.inferMethodsFromName(methodBaseName)

	// Apply to all matching paths and methods
	for _, path := range inferredPaths {
		// Skip if path doesn't exist in spec
		pathItem, exists := spec.Paths[path]
		if !exists {
			continue
		}

		for _, method := range inferredMethods {
			operation := ap.getOperationByMethod(&pathItem, method)
			if operation != nil {
				ap.applyAnnotationToOperation(operation, annotation)
				spec.Paths[path] = pathItem
			}
		}
	}

	// As a fallback, use the existing pattern matching for all paths
	for path, pathItem := range spec.Paths {
		operations := map[string]*Operation{
			"GET":    pathItem.Get,
			"POST":   pathItem.Post,
			"PUT":    pathItem.Put,
			"DELETE": pathItem.Delete,
			"PATCH":  pathItem.Patch,
		}

		for method, operation := range operations {
			if operation == nil {
				continue
			}

			// Use the existing pattern matching as a fallback
			if ap.matchesMethodPattern(methodName, method, path) {
				ap.applyAnnotationToOperation(operation, annotation)
				spec.Paths[path] = pathItem
			}
		}
	}
}

// matchesMethodPattern checks if a method name matches an operation pattern
func (ap *AnnotationParser) matchesMethodPattern(methodName, httpMethod, path string) bool {
	methodLower := strings.ToLower(methodName)
	httpLower := strings.ToLower(httpMethod)

	// Simple pattern matching
	patterns := map[string][]string{
		"get":    {"get", "show", "index", "list", "find"},
		"post":   {"post", "create", "store", "add"},
		"put":    {"put", "update", "edit", "modify"},
		"patch":  {"patch", "update", "edit"},
		"delete": {"delete", "destroy", "remove"},
	}

	if httpPatterns, exists := patterns[httpLower]; exists {
		for _, pattern := range httpPatterns {
			if strings.Contains(methodLower, pattern) {
				return true
			}
		}
	}

	return false
}

// applyAnnotationToOperation applies a method annotation to an operation
func (ap *AnnotationParser) applyAnnotationToOperation(operation *Operation, annotation *MethodAnnotation) {
	if annotation.Summary != "" {
		operation.Summary = annotation.Summary
	}

	if annotation.Description != "" {
		operation.Description = annotation.Description
	}

	if annotation.OperationID != "" {
		operation.OperationID = annotation.OperationID
	}

	if annotation.Deprecated {
		operation.Deprecated = true
	}

	// Merge tags
	for _, tag := range annotation.Tags {
		found := false
		for _, existingTag := range operation.Tags {
			if existingTag == tag {
				found = true
				break
			}
		}
		if !found {
			operation.Tags = append(operation.Tags, tag)
		}
	}

	// Add parameters
	for _, param := range annotation.Parameters {
		operation.Parameters = append(operation.Parameters, param)
	}

	// Set request body
	if annotation.RequestBody != nil {
		operation.RequestBody = annotation.RequestBody
	}

	// Merge responses
	if operation.Responses == nil {
		operation.Responses = make(map[string]Response)
	}
	for code, response := range annotation.Responses {
		operation.Responses[code] = response
	}

	// Add security requirements
	if len(annotation.Security) > 0 {
		operation.Security = annotation.Security
	}
}

// processRouterAnnotation processes @Router annotations and ensures routes are registered
func (ap *AnnotationParser) processRouterAnnotation(spec *OpenAPISpec, line string, annotation *MethodAnnotation) {
	// Parse @Router annotation
	// Format: @Router /path [method]
	routerRegex := regexp.MustCompile(`@Router\s+([^\s]+)\s+\[([^\]]+)\]`)
	matches := routerRegex.FindStringSubmatch(line)

	if len(matches) < 3 {
		return
	}

	path := matches[1]
	method := strings.ToLower(matches[2])

	// Check if path exists in spec
	if spec.Paths == nil {
		spec.Paths = make(map[string]PathItem)
	}

	// Get or create path item
	pathItem, exists := spec.Paths[path]
	if !exists {
		pathItem = PathItem{}
	}

	// Create operation if it doesn't exist
	var operation *Operation
	switch method {
	case "get":
		if pathItem.Get == nil {
			pathItem.Get = &Operation{}
		}
		operation = pathItem.Get
	case "post":
		if pathItem.Post == nil {
			pathItem.Post = &Operation{}
		}
		operation = pathItem.Post
	case "put":
		if pathItem.Put == nil {
			pathItem.Put = &Operation{}
		}
		operation = pathItem.Put
	case "delete":
		if pathItem.Delete == nil {
			pathItem.Delete = &Operation{}
		}
		operation = pathItem.Delete
	case "patch":
		if pathItem.Patch == nil {
			pathItem.Patch = &Operation{}
		}
		operation = pathItem.Patch
	case "options":
		if pathItem.Options == nil {
			pathItem.Options = &Operation{}
		}
		operation = pathItem.Options
	case "head":
		if pathItem.Head == nil {
			pathItem.Head = &Operation{}
		}
		operation = pathItem.Head
	default:
		return
	}

	// Apply annotation to operation
	if operation != nil {
		if annotation.Summary != "" {
			operation.Summary = annotation.Summary
		}
		if annotation.Description != "" {
			operation.Description = annotation.Description
		}
		if annotation.OperationID != "" {
			operation.OperationID = annotation.OperationID
		}
		if len(annotation.Tags) > 0 {
			operation.Tags = annotation.Tags
		}
		if annotation.Deprecated {
			operation.Deprecated = true
		}

		// Apply parameters
		if len(annotation.Parameters) > 0 {
			if operation.Parameters == nil {
				operation.Parameters = make([]Parameter, 0)
			}
			operation.Parameters = append(operation.Parameters, annotation.Parameters...)
		}

		// Apply request body
		if annotation.RequestBody != nil {
			operation.RequestBody = annotation.RequestBody
		}

		// Apply responses
		if len(annotation.Responses) > 0 {
			if operation.Responses == nil {
				operation.Responses = make(map[string]Response)
			}
			for code, response := range annotation.Responses {
				operation.Responses[code] = response
			}
		}

		// Apply security
		if len(annotation.Security) > 0 {
			operation.Security = annotation.Security
		}
	}

	// Update path in spec
	spec.Paths[path] = pathItem
}

// RouterInfo holds information extracted from @Router annotations
type RouterInfo struct {
	path   string
	method string
}

// extractRouterInfo extracts router information from method comments
func (ap *AnnotationParser) extractRouterInfo(methodDoc string) *RouterInfo {
	routerRegex := regexp.MustCompile(`@Router\s+([^\s]+)\s+\[([^\]]+)\]`)
	matches := routerRegex.FindStringSubmatch(methodDoc)

	if len(matches) < 3 {
		return nil
	}

	return &RouterInfo{
		path:   matches[1],
		method: strings.ToLower(matches[2]),
	}
}

// extractControllerName extracts the controller name from the file name
func (ap *AnnotationParser) extractControllerName(fileName string) string {
	// Extract base name without extension
	base := filepath.Base(fileName)
	name := strings.TrimSuffix(base, filepath.Ext(base))

	// Remove "Controller" suffix if present
	name = strings.TrimSuffix(name, "Controller")

	// Convert to kebab case for path matching
	return ap.toKebabCase(name)
}

// extractMethodName extracts the method name from the method signature
func (ap *AnnotationParser) extractMethodName(methodName string) string {
	// Extract method name from signature
	parts := strings.Split(methodName, " ")
	if len(parts) > 0 {
		funcName := parts[0]

		// Remove receiver if present
		if idx := strings.Index(funcName, "("); idx != -1 {
			if endIdx := strings.Index(funcName[idx:], ")"); endIdx != -1 {
				funcName = funcName[idx+endIdx+1:]
			}
		}

		return funcName
	}

	return methodName
}

// inferPathsFromMethod infers possible API paths from controller and method names
func (ap *AnnotationParser) inferPathsFromMethod(controllerName, methodName string) []string {
	var paths []string

	// Common REST path patterns
	resourceName := ap.toKebabCase(controllerName)

	// Add common REST paths
	paths = append(paths, fmt.Sprintf("/api/%s", resourceName))
	paths = append(paths, fmt.Sprintf("/api/v1/%s", resourceName))
	paths = append(paths, fmt.Sprintf("/%s", resourceName))

	// Add ID-based paths for show, update, delete methods
	if ap.isShowUpdateDeleteMethod(methodName) {
		paths = append(paths, fmt.Sprintf("/api/%s/{id}", resourceName))
		paths = append(paths, fmt.Sprintf("/api/v1/%s/{id}", resourceName))
		paths = append(paths, fmt.Sprintf("/%s/{id}", resourceName))
	}

	// Add nested resource paths if method name suggests it
	if nestedResource := ap.extractNestedResource(methodName); nestedResource != "" {
		nestedResourcePath := ap.toKebabCase(nestedResource)
		paths = append(paths, fmt.Sprintf("/api/%s/{id}/%s", resourceName, nestedResourcePath))
		paths = append(paths, fmt.Sprintf("/api/v1/%s/{id}/%s", resourceName, nestedResourcePath))
		paths = append(paths, fmt.Sprintf("/%s/{id}/%s", resourceName, nestedResourcePath))
	}

	return paths
}

// inferMethodsFromName infers HTTP methods from the method name
func (ap *AnnotationParser) inferMethodsFromName(methodName string) []string {
	methodLower := strings.ToLower(methodName)

	// Map common method name patterns to HTTP methods
	if ap.containsAny(methodLower, []string{"get", "show", "index", "list", "find", "query"}) {
		return []string{"get"}
	}

	if ap.containsAny(methodLower, []string{"post", "create", "store", "add", "insert"}) {
		return []string{"post"}
	}

	if ap.containsAny(methodLower, []string{"put", "update", "edit", "modify"}) {
		return []string{"put", "patch"}
	}

	if ap.containsAny(methodLower, []string{"delete", "destroy", "remove"}) {
		return []string{"delete"}
	}

	// Default to all methods if no match
	return []string{"get", "post", "put", "patch", "delete"}
}

// isShowUpdateDeleteMethod checks if method name suggests a single-resource operation
func (ap *AnnotationParser) isShowUpdateDeleteMethod(methodName string) bool {
	methodLower := strings.ToLower(methodName)
	return ap.containsAny(methodLower, []string{
		"show", "get", "find", "update", "edit", "delete", "destroy", "remove",
	})
}

// extractNestedResource tries to extract a nested resource name from method name
func (ap *AnnotationParser) extractNestedResource(methodName string) string {
	// Check for patterns like GetUserPosts, UpdateUserComments, etc.
	methodLower := strings.ToLower(methodName)

	// Common prefixes to ignore
	prefixes := []string{"get", "find", "list", "show", "create", "store", "update", "edit", "delete", "destroy"}

	for _, prefix := range prefixes {
		if strings.HasPrefix(methodLower, prefix) {
			// Remove prefix and check if there's more than one word left (suggesting a nested resource)
			remainder := methodName[len(prefix):]

			// Find the first lowercase letter after an uppercase one (camelCase boundary)
			for i := 1; i < len(remainder); i++ {
				if unicode.IsUpper(rune(remainder[i-1])) && unicode.IsLower(rune(remainder[i])) {
					// Extract the nested resource name
					return remainder[i-1:]
				}
			}
		}
	}

	return ""
}

// getOrCreateOperation gets or creates an operation for a specific HTTP method
func (ap *AnnotationParser) getOrCreateOperation(pathItem *PathItem, method string) *Operation {
	switch strings.ToLower(method) {
	case "get":
		if pathItem.Get == nil {
			pathItem.Get = &Operation{}
		}
		return pathItem.Get
	case "post":
		if pathItem.Post == nil {
			pathItem.Post = &Operation{}
		}
		return pathItem.Post
	case "put":
		if pathItem.Put == nil {
			pathItem.Put = &Operation{}
		}
		return pathItem.Put
	case "delete":
		if pathItem.Delete == nil {
			pathItem.Delete = &Operation{}
		}
		return pathItem.Delete
	case "patch":
		if pathItem.Patch == nil {
			pathItem.Patch = &Operation{}
		}
		return pathItem.Patch
	case "options":
		if pathItem.Options == nil {
			pathItem.Options = &Operation{}
		}
		return pathItem.Options
	case "head":
		if pathItem.Head == nil {
			pathItem.Head = &Operation{}
		}
		return pathItem.Head
	default:
		return nil
	}
}

// getOperationByMethod gets an operation for a specific HTTP method
func (ap *AnnotationParser) getOperationByMethod(pathItem *PathItem, method string) *Operation {
	switch strings.ToLower(method) {
	case "get":
		return pathItem.Get
	case "post":
		return pathItem.Post
	case "put":
		return pathItem.Put
	case "delete":
		return pathItem.Delete
	case "patch":
		return pathItem.Patch
	case "options":
		return pathItem.Options
	case "head":
		return pathItem.Head
	default:
		return nil
	}
}

// toKebabCase converts a string to kebab-case
func (ap *AnnotationParser) toKebabCase(s string) string {
	// Convert camelCase or PascalCase to kebab-case
	var result strings.Builder

	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				result.WriteRune('-')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// containsAny checks if a string contains any of the given substrings
func (ap *AnnotationParser) containsAny(s string, substrings []string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
