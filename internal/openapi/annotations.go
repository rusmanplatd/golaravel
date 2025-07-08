package openapi

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// AnnotationParser parses OpenAPI annotations from Go comments
type AnnotationParser struct {
	// Compiled regex patterns for different annotation types
	summaryPattern     *regexp.Regexp
	descriptionPattern *regexp.Regexp
	tagPattern         *regexp.Regexp
	paramPattern       *regexp.Regexp
	successPattern     *regexp.Regexp
	failurePattern     *regexp.Regexp
	securityPattern    *regexp.Regexp
	deprecatedPattern  *regexp.Regexp
	routerPattern      *regexp.Regexp
	acceptPattern      *regexp.Regexp
	producePattern     *regexp.Regexp
	idPattern          *regexp.Regexp
}

// NewAnnotationParser creates a new annotation parser
func NewAnnotationParser() *AnnotationParser {
	return &AnnotationParser{
		summaryPattern:     regexp.MustCompile(`@Summary\s+(.+)`),
		descriptionPattern: regexp.MustCompile(`@Description\s+(.+)`),
		tagPattern:         regexp.MustCompile(`@Tags\s+(.+)`),
		paramPattern:       regexp.MustCompile(`@Param\s+(\w+)\s+(\w+)\s+(\w+)\s+(true|false)\s+"([^"]+)"(?:\s+(.+))?`),
		successPattern:     regexp.MustCompile(`@Success\s+(\d+)\s+\{([^}]+)\}\s+(.+)`),
		failurePattern:     regexp.MustCompile(`@Failure\s+(\d+)\s+\{([^}]+)\}\s+(.+)`),
		securityPattern:    regexp.MustCompile(`@Security\s+(.+)`),
		deprecatedPattern:  regexp.MustCompile(`@Deprecated`),
		routerPattern:      regexp.MustCompile(`@Router\s+(.+)\s+\[(\w+)\]`),
		acceptPattern:      regexp.MustCompile(`@Accept\s+(.+)`),
		producePattern:     regexp.MustCompile(`@Produce\s+(.+)`),
		idPattern:          regexp.MustCompile(`@ID\s+(.+)`),
	}
}

// ParsedAnnotations holds parsed annotation information
type ParsedAnnotations struct {
	Summary     string
	Description string
	Tags        []string
	Parameters  []AnnotationParameter
	Responses   []AnnotationResponse
	Security    []string
	Deprecated  bool
	Router      *AnnotationRouter
	Accept      []string
	Produce     []string
	ID          string
}

// AnnotationParameter represents a parsed parameter annotation
type AnnotationParameter struct {
	Name        string
	Type        string
	In          string
	Required    bool
	Description string
	Example     string
}

// AnnotationResponse represents a parsed response annotation
type AnnotationResponse struct {
	Code        int
	Type        string
	Description string
}

// AnnotationRouter represents a parsed router annotation
type AnnotationRouter struct {
	Path   string
	Method string
}

// ParseAnnotations parses OpenAPI annotations from comment text
func (ap *AnnotationParser) ParseAnnotations(commentText string) *ParsedAnnotations {
	annotations := &ParsedAnnotations{
		Tags:       make([]string, 0),
		Parameters: make([]AnnotationParameter, 0),
		Responses:  make([]AnnotationResponse, 0),
		Security:   make([]string, 0),
		Accept:     make([]string, 0),
		Produce:    make([]string, 0),
	}

	lines := strings.Split(commentText, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Remove comment prefixes
		line = strings.TrimPrefix(line, "//")
		line = strings.TrimPrefix(line, "/*")
		line = strings.TrimSuffix(line, "*/")
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// Parse different annotation types
		ap.parseSummary(line, annotations)
		ap.parseDescription(line, annotations)
		ap.parseTags(line, annotations)
		ap.parseParameter(line, annotations)
		ap.parseSuccess(line, annotations)
		ap.parseFailure(line, annotations)
		ap.parseSecurity(line, annotations)
		ap.parseDeprecated(line, annotations)
		ap.parseRouter(line, annotations)
		ap.parseAccept(line, annotations)
		ap.parseProduce(line, annotations)
		ap.parseID(line, annotations)
	}

	return annotations
}

// parseSummary parses @Summary annotation
func (ap *AnnotationParser) parseSummary(line string, annotations *ParsedAnnotations) {
	if matches := ap.summaryPattern.FindStringSubmatch(line); matches != nil {
		annotations.Summary = strings.TrimSpace(matches[1])
	}
}

// parseDescription parses @Description annotation
func (ap *AnnotationParser) parseDescription(line string, annotations *ParsedAnnotations) {
	if matches := ap.descriptionPattern.FindStringSubmatch(line); matches != nil {
		if annotations.Description == "" {
			annotations.Description = strings.TrimSpace(matches[1])
		} else {
			annotations.Description += " " + strings.TrimSpace(matches[1])
		}
	}
}

// parseTags parses @Tags annotation
func (ap *AnnotationParser) parseTags(line string, annotations *ParsedAnnotations) {
	if matches := ap.tagPattern.FindStringSubmatch(line); matches != nil {
		tagsStr := strings.TrimSpace(matches[1])
		tags := strings.Split(tagsStr, ",")
		for _, tag := range tags {
			annotations.Tags = append(annotations.Tags, strings.TrimSpace(tag))
		}
	}
}

// parseParameter parses @Param annotation
func (ap *AnnotationParser) parseParameter(line string, annotations *ParsedAnnotations) {
	if matches := ap.paramPattern.FindStringSubmatch(line); matches != nil {
		param := AnnotationParameter{
			Name:        matches[1],
			In:          matches[2],
			Type:        matches[3],
			Required:    matches[4] == "true",
			Description: matches[5],
		}

		if len(matches) > 6 && matches[6] != "" {
			param.Example = matches[6]
		}

		annotations.Parameters = append(annotations.Parameters, param)
	}
}

// parseSuccess parses @Success annotation
func (ap *AnnotationParser) parseSuccess(line string, annotations *ParsedAnnotations) {
	if matches := ap.successPattern.FindStringSubmatch(line); matches != nil {
		code, err := strconv.Atoi(matches[1])
		if err != nil {
			return
		}

		response := AnnotationResponse{
			Code:        code,
			Type:        matches[2],
			Description: matches[3],
		}

		annotations.Responses = append(annotations.Responses, response)
	}
}

// parseFailure parses @Failure annotation
func (ap *AnnotationParser) parseFailure(line string, annotations *ParsedAnnotations) {
	if matches := ap.failurePattern.FindStringSubmatch(line); matches != nil {
		code, err := strconv.Atoi(matches[1])
		if err != nil {
			return
		}

		response := AnnotationResponse{
			Code:        code,
			Type:        matches[2],
			Description: matches[3],
		}

		annotations.Responses = append(annotations.Responses, response)
	}
}

// parseSecurity parses @Security annotation
func (ap *AnnotationParser) parseSecurity(line string, annotations *ParsedAnnotations) {
	if matches := ap.securityPattern.FindStringSubmatch(line); matches != nil {
		security := strings.TrimSpace(matches[1])
		annotations.Security = append(annotations.Security, security)
	}
}

// parseDeprecated parses @Deprecated annotation
func (ap *AnnotationParser) parseDeprecated(line string, annotations *ParsedAnnotations) {
	if ap.deprecatedPattern.MatchString(line) {
		annotations.Deprecated = true
	}
}

// parseRouter parses @Router annotation
func (ap *AnnotationParser) parseRouter(line string, annotations *ParsedAnnotations) {
	if matches := ap.routerPattern.FindStringSubmatch(line); matches != nil {
		annotations.Router = &AnnotationRouter{
			Path:   strings.TrimSpace(matches[1]),
			Method: strings.ToUpper(strings.TrimSpace(matches[2])),
		}
	}
}

// parseAccept parses @Accept annotation
func (ap *AnnotationParser) parseAccept(line string, annotations *ParsedAnnotations) {
	if matches := ap.acceptPattern.FindStringSubmatch(line); matches != nil {
		acceptStr := strings.TrimSpace(matches[1])
		accepts := strings.Split(acceptStr, ",")
		for _, accept := range accepts {
			annotations.Accept = append(annotations.Accept, strings.TrimSpace(accept))
		}
	}
}

// parseProduce parses @Produce annotation
func (ap *AnnotationParser) parseProduce(line string, annotations *ParsedAnnotations) {
	if matches := ap.producePattern.FindStringSubmatch(line); matches != nil {
		produceStr := strings.TrimSpace(matches[1])
		produces := strings.Split(produceStr, ",")
		for _, produce := range produces {
			annotations.Produce = append(annotations.Produce, strings.TrimSpace(produce))
		}
	}
}

// parseID parses @ID annotation
func (ap *AnnotationParser) parseID(line string, annotations *ParsedAnnotations) {
	if matches := ap.idPattern.FindStringSubmatch(line); matches != nil {
		annotations.ID = strings.TrimSpace(matches[1])
	}
}

// ConvertToOpenAPI converts parsed annotations to OpenAPI structures
func (ap *AnnotationParser) ConvertToOpenAPI(annotations *ParsedAnnotations) *Operation {
	operation := &Operation{
		Summary:     annotations.Summary,
		Description: annotations.Description,
		Tags:        annotations.Tags,
		Deprecated:  annotations.Deprecated,
		Parameters:  make([]Parameter, 0),
		Responses:   make(map[string]Response),
	}

	// Set operation ID
	if annotations.ID != "" {
		operation.OperationID = annotations.ID
	}

	// Convert parameters
	for _, param := range annotations.Parameters {
		parameter := Parameter{
			Name:        param.Name,
			In:          param.In,
			Description: param.Description,
			Required:    param.Required,
			Schema: &Schema{
				Type: ap.convertParamType(param.Type),
			},
		}

		if param.Example != "" {
			parameter.Example = param.Example
		}

		operation.Parameters = append(operation.Parameters, parameter)
	}

	// Convert responses
	for _, resp := range annotations.Responses {
		response := Response{
			Description: resp.Description,
		}

		// Add content based on type
		if resp.Type != "" {
			contentType := ap.getContentType(annotations.Produce)
			response.Content = map[string]MediaType{
				contentType: {
					Schema: ap.convertResponseType(resp.Type),
				},
			}
		}

		operation.Responses[strconv.Itoa(resp.Code)] = response
	}

	// Convert security
	if len(annotations.Security) > 0 {
		operation.Security = make([]SecurityRequirement, 0)
		for _, sec := range annotations.Security {
			operation.Security = append(operation.Security, SecurityRequirement{
				sec: []string{},
			})
		}
	}

	return operation
}

// convertParamType converts annotation parameter type to OpenAPI type
func (ap *AnnotationParser) convertParamType(paramType string) string {
	switch strings.ToLower(paramType) {
	case "int", "integer":
		return "integer"
	case "string":
		return "string"
	case "bool", "boolean":
		return "boolean"
	case "number", "float", "double":
		return "number"
	case "array":
		return "array"
	case "object":
		return "object"
	default:
		return "string"
	}
}

// convertResponseType converts annotation response type to OpenAPI schema
func (ap *AnnotationParser) convertResponseType(responseType string) *Schema {
	// Handle object references
	if strings.Contains(responseType, ".") {
		return &Schema{
			Ref: fmt.Sprintf("#/components/schemas/%s", responseType),
		}
	}

	// Handle array types
	if strings.HasPrefix(responseType, "[]") {
		itemType := strings.TrimPrefix(responseType, "[]")
		return &Schema{
			Type: "array",
			Items: &Schema{
				Ref: fmt.Sprintf("#/components/schemas/%s", itemType),
			},
		}
	}

	// Handle basic types
	switch strings.ToLower(responseType) {
	case "string":
		return &Schema{Type: "string"}
	case "integer", "int":
		return &Schema{Type: "integer"}
	case "boolean", "bool":
		return &Schema{Type: "boolean"}
	case "number", "float", "double":
		return &Schema{Type: "number"}
	case "object":
		return &Schema{Type: "object"}
	case "array":
		return &Schema{Type: "array"}
	default:
		// Assume it's a schema reference
		return &Schema{
			Ref: fmt.Sprintf("#/components/schemas/%s", responseType),
		}
	}
}

// getContentType determines content type from produce annotations
func (ap *AnnotationParser) getContentType(produce []string) string {
	if len(produce) > 0 {
		return produce[0]
	}
	return "application/json"
}

// AnnotationExtractor extracts annotations from controller methods
type AnnotationExtractor struct {
	parser *AnnotationParser
}

// NewAnnotationExtractor creates a new annotation extractor
func NewAnnotationExtractor() *AnnotationExtractor {
	return &AnnotationExtractor{
		parser: NewAnnotationParser(),
	}
}

// ExtractFromControllerMethod extracts annotations from a controller method
func (ae *AnnotationExtractor) ExtractFromControllerMethod(methodDoc string) *ParsedAnnotations {
	return ae.parser.ParseAnnotations(methodDoc)
}

// ExtractFromControllerFile extracts annotations from all methods in a controller file
func (ae *AnnotationExtractor) ExtractFromControllerFile(filename string) (map[string]*ParsedAnnotations, error) {
	// This would parse the Go file and extract method comments
	// For now, return empty map
	return make(map[string]*ParsedAnnotations), nil
}

// AnnotationValidator validates parsed annotations
type AnnotationValidator struct{}

// NewAnnotationValidator creates a new annotation validator
func NewAnnotationValidator() *AnnotationValidator {
	return &AnnotationValidator{}
}

// ValidateAnnotations validates parsed annotations for completeness and correctness
func (av *AnnotationValidator) ValidateAnnotations(annotations *ParsedAnnotations) []ValidationError {
	var errors []ValidationError

	// Check required fields
	if annotations.Summary == "" {
		errors = append(errors, ValidationError{
			Type:    "missing_summary",
			Message: "Missing @Summary annotation",
		})
	}

	if annotations.Description == "" {
		errors = append(errors, ValidationError{
			Type:    "missing_description",
			Message: "Missing @Description annotation",
		})
	}

	if len(annotations.Tags) == 0 {
		errors = append(errors, ValidationError{
			Type:    "missing_tags",
			Message: "Missing @Tags annotation",
		})
	}

	// Validate parameters
	for i, param := range annotations.Parameters {
		if param.Name == "" {
			errors = append(errors, ValidationError{
				Type:    "invalid_parameter",
				Message: fmt.Sprintf("Parameter %d missing name", i),
			})
		}

		if param.Type == "" {
			errors = append(errors, ValidationError{
				Type:    "invalid_parameter",
				Message: fmt.Sprintf("Parameter %s missing type", param.Name),
			})
		}

		if param.In == "" {
			errors = append(errors, ValidationError{
				Type:    "invalid_parameter",
				Message: fmt.Sprintf("Parameter %s missing location (in)", param.Name),
			})
		}

		// Validate parameter location
		validLocations := []string{"query", "header", "path", "cookie", "formData"}
		valid := false
		for _, loc := range validLocations {
			if param.In == loc {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, ValidationError{
				Type:    "invalid_parameter",
				Message: fmt.Sprintf("Parameter %s has invalid location: %s", param.Name, param.In),
			})
		}
	}

	// Validate responses
	if len(annotations.Responses) == 0 {
		errors = append(errors, ValidationError{
			Type:    "missing_responses",
			Message: "No response annotations found",
		})
	}

	for _, resp := range annotations.Responses {
		if resp.Code < 100 || resp.Code > 599 {
			errors = append(errors, ValidationError{
				Type:    "invalid_response",
				Message: fmt.Sprintf("Invalid response code: %d", resp.Code),
			})
		}

		if resp.Description == "" {
			errors = append(errors, ValidationError{
				Type:    "invalid_response",
				Message: fmt.Sprintf("Response %d missing description", resp.Code),
			})
		}
	}

	return errors
}

// ValidationError represents a validation error
type ValidationError struct {
	Type    string
	Message string
}

// Error implements the error interface
func (ve ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", ve.Type, ve.Message)
}

// AnnotationEnhancer enhances route information with annotations
type AnnotationEnhancer struct {
	extractor *AnnotationExtractor
	validator *AnnotationValidator
}

// NewAnnotationEnhancer creates a new annotation enhancer
func NewAnnotationEnhancer() *AnnotationEnhancer {
	return &AnnotationEnhancer{
		extractor: NewAnnotationExtractor(),
		validator: NewAnnotationValidator(),
	}
}

// EnhanceRouteWithAnnotations enhances a route with annotation information
func (ae *AnnotationEnhancer) EnhanceRouteWithAnnotations(route *RouteInfo, methodDoc string) error {
	// Extract annotations from method documentation
	annotations := ae.extractor.ExtractFromControllerMethod(methodDoc)

	// Validate annotations
	errors := ae.validator.ValidateAnnotations(annotations)
	if len(errors) > 0 {
		// Log validation errors but don't fail
		for _, err := range errors {
			fmt.Printf("Annotation validation warning: %s\n", err.Message)
		}
	}

	// Enhance route with annotation information
	if annotations.Summary != "" {
		route.Summary = annotations.Summary
	}

	if annotations.Description != "" {
		route.Description = annotations.Description
	}

	if len(annotations.Tags) > 0 {
		route.Tags = annotations.Tags
	}

	route.Deprecated = annotations.Deprecated

	// Convert annotation parameters to route parameters
	for _, param := range annotations.Parameters {
		routeParam := RouteParameter{
			Name:        param.Name,
			In:          param.In,
			Type:        param.Type,
			Required:    param.Required,
			Description: param.Description,
			Example:     param.Example,
		}
		route.Parameters = append(route.Parameters, routeParam)
	}

	// Convert annotation responses to route responses
	for _, resp := range annotations.Responses {
		routeResp := RouteResponse{
			Description: resp.Description,
			ContentType: "application/json",
		}

		if resp.Type != "" {
			parser := NewAnnotationParser()
			routeResp.Schema = parser.convertResponseType(resp.Type)
		}

		route.Responses[strconv.Itoa(resp.Code)] = routeResp
	}

	// Convert security requirements
	if len(annotations.Security) > 0 {
		route.Security = make([]SecurityRequirement, 0)
		for _, sec := range annotations.Security {
			route.Security = append(route.Security, SecurityRequirement{
				sec: []string{},
			})
		}
	}

	return nil
}
