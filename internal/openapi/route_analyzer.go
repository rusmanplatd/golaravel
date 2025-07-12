package openapi

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// RouteInfo holds information about a single route
type RouteInfo struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	HandlerName string
	Middleware  []gin.HandlerFunc
	Tags        []string
	Summary     string
	Description string
	Deprecated  bool
	Security    []SecurityRequirement
	Parameters  []RouteParameter
	RequestBody *RouteRequestBody
	Responses   map[string]RouteResponse
}

// RouteParameter holds information about a route parameter
type RouteParameter struct {
	Name        string
	In          string // "path", "query", "header", "cookie"
	Type        string
	Required    bool
	Description string
	Example     interface{}
	Enum        []interface{}
}

// RouteRequestBody holds information about request body
type RouteRequestBody struct {
	Description string
	Required    bool
	ContentType string
	Schema      *Schema
	Example     interface{}
}

// RouteResponse holds information about a response
type RouteResponse struct {
	Description string
	ContentType string
	Schema      *Schema
	Example     interface{}
	Headers     map[string]Header
}

// RouteAnalyzer analyzes Gin routes and extracts OpenAPI information
type RouteAnalyzer struct {
	routes []RouteInfo
}

// NewRouteAnalyzer creates a new route analyzer
func NewRouteAnalyzer() *RouteAnalyzer {
	return &RouteAnalyzer{
		routes: make([]RouteInfo, 0),
	}
}

// AnalyzeGinEngine analyzes a Gin engine and extracts route information
func (ra *RouteAnalyzer) AnalyzeGinEngine(engine *gin.Engine) error {
	routes := engine.Routes()

	for _, route := range routes {
		routeInfo := RouteInfo{
			Method:      route.Method,
			Path:        route.Path,
			HandlerName: route.Handler,
			Tags:        ra.extractTagsFromPath(route.Path),
			Parameters:  ra.extractParametersFromPath(route.Path),
			Responses:   ra.getDefaultResponses(),
		}

		// Extract additional information from handler name
		ra.enrichRouteFromHandler(&routeInfo)

		// Extract middleware information
		// Note: This is simplified as Gin doesn't expose middleware directly
		routeInfo.Middleware = make([]gin.HandlerFunc, 0)

		ra.routes = append(ra.routes, routeInfo)
	}

	return nil
}

// AnalyzeRoutes analyzes routes from a custom route definition
func (ra *RouteAnalyzer) AnalyzeRoutes(routes []gin.RouteInfo) error {
	for _, route := range routes {
		// Skip non-API routes
		if !strings.Contains(route.Path, "/api/") {
			continue
		}

		routeInfo := RouteInfo{
			Method:      route.Method,
			Path:        route.Path,
			HandlerName: route.Handler,
			Tags:        ra.extractTagsFromPath(route.Path),
			Parameters:  ra.extractParametersFromPath(route.Path),
			Responses:   ra.getDefaultResponses(),
		}

		// Extract additional information from handler name
		ra.enrichRouteFromHandler(&routeInfo)

		ra.routes = append(ra.routes, routeInfo)
	}

	return nil
}

// GetRoutes returns all analyzed routes
func (ra *RouteAnalyzer) GetRoutes() []RouteInfo {
	return ra.routes
}

// extractTagsFromPath extracts tags from the route path
func (ra *RouteAnalyzer) extractTagsFromPath(path string) []string {
	// Extract tags from path segments
	// e.g., "/api/v1/users" -> ["users"]
	// e.g., "/api/v1/auth/login" -> ["auth"]

	parts := strings.Split(strings.Trim(path, "/"), "/")

	// Skip common prefixes
	var relevantParts []string
	skipPrefixes := map[string]bool{
		"api": true,
		"v1":  true,
		"v2":  true,
		"v3":  true,
	}

	for _, part := range parts {
		if !skipPrefixes[part] && !strings.HasPrefix(part, ":") && !strings.HasPrefix(part, "{") {
			relevantParts = append(relevantParts, part)
		}
	}

	if len(relevantParts) > 0 {
		// Use the first relevant part as the main tag
		return []string{relevantParts[0]}
	}

	return []string{"default"}
}

// extractParametersFromPath extracts parameters from the route path
func (ra *RouteAnalyzer) extractParametersFromPath(path string) []RouteParameter {
	var parameters []RouteParameter

	// Match Gin-style path parameters (:param)
	ginParamRegex := regexp.MustCompile(`:([a-zA-Z_][a-zA-Z0-9_]*)`)
	matches := ginParamRegex.FindAllStringSubmatch(path, -1)

	for _, match := range matches {
		if len(match) > 1 {
			paramName := match[1]
			param := RouteParameter{
				Name:        paramName,
				In:          "path",
				Type:        "string",
				Required:    true,
				Description: fmt.Sprintf("The %s identifier", paramName),
			}

			// Set more specific type based on common parameter names
			switch paramName {
			case "id", "user_id", "role_id", "tenant_id":
				param.Type = "string"
				param.Description = fmt.Sprintf("The %s (ULID format)", paramName)
				param.Example = "01H8XYZ123456789ABCDEF0123"
			case "page":
				param.Type = "integer"
				param.Description = "Page number for pagination"
				param.Example = 1
			case "limit", "per_page":
				param.Type = "integer"
				param.Description = "Number of items per page"
				param.Example = 15
			}

			parameters = append(parameters, param)
		}
	}

	// Add common query parameters based on route patterns
	if strings.Contains(path, "users") || strings.Contains(path, "roles") || strings.Contains(path, "permissions") {
		// Add pagination parameters for list endpoints
		if !strings.Contains(path, "/:") { // Only for list endpoints, not detail endpoints
			parameters = append(parameters, []RouteParameter{
				{
					Name:        "page",
					In:          "query",
					Type:        "integer",
					Required:    false,
					Description: "Page number for pagination",
					Example:     1,
				},
				{
					Name:        "limit",
					In:          "query",
					Type:        "integer",
					Required:    false,
					Description: "Number of items per page",
					Example:     15,
				},
				{
					Name:        "search",
					In:          "query",
					Type:        "string",
					Required:    false,
					Description: "Search term to filter results",
					Example:     "john",
				},
			}...)
		}
	}

	return parameters
}

// enrichRouteFromHandler enriches route information from handler name
func (ra *RouteAnalyzer) enrichRouteFromHandler(route *RouteInfo) {
	handlerName := route.HandlerName
	var methodName string
	var controllerName string

	// Extract controller and method from handler name
	// e.g., "github.com/rusman-plat-d/golaravel/app/controllers/api.(*UserController).Index-fm"
	parts := strings.Split(handlerName, ".")
	if len(parts) >= 2 {
		// Extract controller name
		controllerPart := parts[len(parts)-2]
		if strings.HasPrefix(controllerPart, "(*") && strings.HasSuffix(controllerPart, "Controller)") {
			controllerName = strings.TrimPrefix(controllerPart, "(*")
			controllerName = strings.TrimSuffix(controllerName, "Controller)")

			// Extract method name
			methodPart := parts[len(parts)-1]
			methodName = strings.Split(methodPart, "-")[0]

			// Set summary and description based on controller and method
			route.Summary = ra.generateSummary(controllerName, methodName, route.Method)
			route.Description = ra.generateDescription(controllerName, methodName, route.Method)

			// Set operation ID
			route.HandlerName = fmt.Sprintf("%s%s", strings.ToLower(controllerName), strings.Title(methodName))

			// Update tags to use controller name
			route.Tags = []string{strings.ToLower(controllerName)}

			// Check for nested resources
			if nestedResource, hasNested := ra.ExtractNestedResourceFromMethod(controllerName, methodName); hasNested {
				// Add the nested resource as an additional tag
				route.Tags = append(route.Tags, nestedResource)
			}
		}
	} else if strings.Contains(handlerName, "func") {
		// Handle anonymous functions
		// Try to extract controller and method from path
		pathParts := strings.Split(route.Path, "/")
		if len(pathParts) >= 3 {
			// Assume the second-to-last part is the resource name
			resourceName := ""
			for i := len(pathParts) - 1; i >= 0; i-- {
				if pathParts[i] != "" && !strings.HasPrefix(pathParts[i], ":") {
					resourceName = pathParts[i]
					break
				}
			}

			if resourceName != "" {
				// Convert to singular form if plural
				if strings.HasSuffix(resourceName, "s") {
					resourceName = resourceName[:len(resourceName)-1]
				}

				// Generate controller name
				controllerName = strings.Title(resourceName)

				// Generate method name based on HTTP method
				switch route.Method {
				case "GET":
					if strings.Contains(route.Path, ":id") || strings.Contains(route.Path, "/:"+resourceName+"_id") {
						methodName = "Show"
					} else {
						methodName = "Index"
					}
				case "POST":
					methodName = "Store"
				case "PUT", "PATCH":
					methodName = "Update"
				case "DELETE":
					methodName = "Destroy"
				}

				// Set summary and description
				route.Summary = ra.generateSummary(controllerName, methodName, route.Method)
				route.Description = ra.generateDescription(controllerName, methodName, route.Method)

				// Set operation ID
				route.HandlerName = fmt.Sprintf("%s%s", strings.ToLower(controllerName), methodName)

				// Update tags based on resource name
				route.Tags = []string{strings.Title(resourceName) + "s"}
			}
		}
	}

	// Set security requirements for protected routes
	if !ra.isPublicRoute(route.Path) {
		route.Security = []SecurityRequirement{
			{"BearerAuth": []string{}},
		}
	}

	// Set request body for POST/PUT/PATCH methods
	if route.Method == "POST" || route.Method == "PUT" || route.Method == "PATCH" {
		route.RequestBody = ra.generateRequestBody(route.Path, route.Method)
	}

	// Apply method-specific patterns
	if methodName != "" {
		ra.applyMethodPatterns(route, methodName)
	}
}

// applyMethodPatterns applies patterns based on method naming conventions
func (ra *RouteAnalyzer) applyMethodPatterns(route *RouteInfo, methodName string) {
	methodLower := strings.ToLower(methodName)

	// Apply patterns based on method names
	switch {
	case strings.Contains(methodLower, "index") || strings.Contains(methodLower, "list"):
		ra.addPaginationParameters(route)
	case strings.Contains(methodLower, "search"):
		ra.addSearchParameters(route)
	case strings.Contains(methodLower, "login") || strings.Contains(methodLower, "register"):
		// Remove authentication requirement for auth endpoints
		route.Security = []SecurityRequirement{}
	case strings.Contains(methodLower, "create") || strings.Contains(methodLower, "store"):
		if route.RequestBody != nil {
			route.RequestBody.Required = true
		}
	case strings.Contains(methodLower, "update"):
		if route.RequestBody != nil {
			route.RequestBody.Required = true
		}
	}
}

// addPaginationParameters adds common pagination parameters
func (ra *RouteAnalyzer) addPaginationParameters(route *RouteInfo) {
	paginationParams := []RouteParameter{
		{
			Name:        "page",
			In:          "query",
			Type:        "integer",
			Required:    false,
			Description: "Page number",
			Example:     1,
		},
		{
			Name:        "limit",
			In:          "query",
			Type:        "integer",
			Required:    false,
			Description: "Number of items per page",
			Example:     15,
		},
		{
			Name:        "sort",
			In:          "query",
			Type:        "string",
			Required:    false,
			Description: "Sort field and direction (e.g., 'name:asc', 'created_at:desc')",
			Example:     "created_at:desc",
		},
	}

	// Avoid duplicates
	for _, newParam := range paginationParams {
		exists := false
		for _, existingParam := range route.Parameters {
			if existingParam.Name == newParam.Name && existingParam.In == newParam.In {
				exists = true
				break
			}
		}
		if !exists {
			route.Parameters = append(route.Parameters, newParam)
		}
	}
}

// addSearchParameters adds common search parameters
func (ra *RouteAnalyzer) addSearchParameters(route *RouteInfo) {
	searchParams := []RouteParameter{
		{
			Name:        "q",
			In:          "query",
			Type:        "string",
			Required:    false,
			Description: "Search query",
			Example:     "search term",
		},
		{
			Name:        "filter",
			In:          "query",
			Type:        "string",
			Required:    false,
			Description: "Filter criteria",
			Example:     "status:active",
		},
	}

	// Add pagination as well for search endpoints
	ra.addPaginationParameters(route)

	// Add search-specific parameters
	for _, newParam := range searchParams {
		exists := false
		for _, existingParam := range route.Parameters {
			if existingParam.Name == newParam.Name && existingParam.In == newParam.In {
				exists = true
				break
			}
		}
		if !exists {
			route.Parameters = append(route.Parameters, newParam)
		}
	}
}

// generateSummary generates a summary for the route
func (ra *RouteAnalyzer) generateSummary(controller, method, httpMethod string) string {
	switch method {
	case "Index":
		return fmt.Sprintf("List %s", controller)
	case "Show":
		return fmt.Sprintf("Get %s", controller)
	case "Store":
		return fmt.Sprintf("Create %s", controller)
	case "Update":
		return fmt.Sprintf("Update %s", controller)
	case "Destroy":
		return fmt.Sprintf("Delete %s", controller)
	case "Login":
		return "User login"
	case "Register":
		return "User registration"
	case "Logout":
		return "User logout"
	case "RefreshToken":
		return "Refresh access token"
	default:
		return fmt.Sprintf("%s %s", strings.Title(httpMethod), controller)
	}
}

// generateDescription generates a description for the route
func (ra *RouteAnalyzer) generateDescription(controller, method, httpMethod string) string {
	switch method {
	case "Index":
		return fmt.Sprintf("Retrieve a paginated list of %s with optional filtering", controller)
	case "Show":
		return fmt.Sprintf("Retrieve a specific %s by ID", controller)
	case "Store":
		return fmt.Sprintf("Create a new %s", controller)
	case "Update":
		return fmt.Sprintf("Update an existing %s", controller)
	case "Destroy":
		return fmt.Sprintf("Delete a %s", controller)
	case "Login":
		return "Authenticate user credentials and return access token"
	case "Register":
		return "Register a new user account"
	case "Logout":
		return "Logout user and invalidate access token"
	case "RefreshToken":
		return "Refresh an expired access token"
	default:
		return fmt.Sprintf("%s operation for %s", strings.Title(httpMethod), controller)
	}
}

// isPublicRoute checks if a route is public (doesn't require authentication)
func (ra *RouteAnalyzer) isPublicRoute(path string) bool {
	publicPaths := []string{
		"/api/v1/auth/login",
		"/api/v1/auth/register",
		"/api/v1/auth/forgot-password",
		"/api/v1/auth/reset-password",
		"/api/v1/auth/verify-email",
		"/api/v1/auth/resend-verification",
		"/api/v1/auth/refresh",
		"/api/v1/auth/multi-tenant/login",
		"/api/v1/auth/multi-tenant/register",
		"/api/v1/oauth/token",
		"/api/v1/oauth/refresh",
	}

	for _, publicPath := range publicPaths {
		if path == publicPath {
			return true
		}
	}

	return false
}

// generateRequestBody generates request body schema for POST/PUT/PATCH routes
func (ra *RouteAnalyzer) generateRequestBody(path, method string) *RouteRequestBody {
	// Basic request body based on route patterns
	if strings.Contains(path, "/auth/login") {
		return &RouteRequestBody{
			Description: "User login credentials",
			Required:    true,
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/LoginRequest",
			},
		}
	}

	if strings.Contains(path, "/auth/register") {
		return &RouteRequestBody{
			Description: "User registration data",
			Required:    true,
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/RegisterRequest",
			},
		}
	}

	if strings.Contains(path, "/users") && method == "POST" {
		return &RouteRequestBody{
			Description: "User creation data",
			Required:    true,
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/CreateUserRequest",
			},
		}
	}

	if strings.Contains(path, "/users") && (method == "PUT" || method == "PATCH") {
		return &RouteRequestBody{
			Description: "User update data",
			Required:    true,
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/UpdateUserRequest",
			},
		}
	}

	// Generic request body for other routes
	return &RouteRequestBody{
		Description: "Request body",
		Required:    true,
		ContentType: "application/json",
		Schema: &Schema{
			Type: "object",
		},
	}
}

// getDefaultResponses returns default response definitions
func (ra *RouteAnalyzer) getDefaultResponses() map[string]RouteResponse {
	return map[string]RouteResponse{
		"200": {
			Description: "Success",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/SuccessResponse",
			},
		},
		"400": {
			Description: "Bad Request",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/ErrorResponse",
			},
		},
		"401": {
			Description: "Unauthorized",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/ErrorResponse",
			},
		},
		"403": {
			Description: "Forbidden",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/ErrorResponse",
			},
		},
		"404": {
			Description: "Not Found",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/ErrorResponse",
			},
		},
		"500": {
			Description: "Internal Server Error",
			ContentType: "application/json",
			Schema: &Schema{
				Ref: "#/components/schemas/ErrorResponse",
			},
		},
	}
}

// FilterRoutes filters routes based on criteria
func (ra *RouteAnalyzer) FilterRoutes(filter func(RouteInfo) bool) []RouteInfo {
	var filtered []RouteInfo
	for _, route := range ra.routes {
		if filter(route) {
			filtered = append(filtered, route)
		}
	}
	return filtered
}

// GetRoutesByTag returns routes filtered by tag
func (ra *RouteAnalyzer) GetRoutesByTag(tag string) []RouteInfo {
	return ra.FilterRoutes(func(route RouteInfo) bool {
		for _, routeTag := range route.Tags {
			if routeTag == tag {
				return true
			}
		}
		return false
	})
}

// GetRoutesByMethod returns routes filtered by HTTP method
func (ra *RouteAnalyzer) GetRoutesByMethod(method string) []RouteInfo {
	return ra.FilterRoutes(func(route RouteInfo) bool {
		return route.Method == method
	})
}

// GetPublicRoutes returns only public routes (no authentication required)
func (ra *RouteAnalyzer) GetPublicRoutes() []RouteInfo {
	return ra.FilterRoutes(func(route RouteInfo) bool {
		return len(route.Security) == 0
	})
}

// GetProtectedRoutes returns routes that require authentication
func (ra *RouteAnalyzer) GetProtectedRoutes() []RouteInfo {
	return ra.FilterRoutes(func(route RouteInfo) bool {
		return !ra.isPublicRoute(route.Path)
	})
}

// MapControllerMethodToOperation maps a controller method to an OpenAPI operation
func (ra *RouteAnalyzer) MapControllerMethodToOperation(controllerName, methodName, httpMethod, path string) *RouteInfo {
	// Create a new route info object
	route := &RouteInfo{
		Method:      httpMethod,
		Path:        path,
		HandlerName: fmt.Sprintf("%s.%s", controllerName, methodName),
		Tags:        []string{strings.ToLower(controllerName)},
		Parameters:  ra.extractParametersFromPath(path),
		Responses:   ra.getDefaultResponses(),
	}

	// Set operation ID using controller and method name
	route.HandlerName = fmt.Sprintf("%s%s", strings.ToLower(controllerName), strings.Title(methodName))

	// Set summary and description
	route.Summary = ra.generateSummary(controllerName, methodName, httpMethod)
	route.Description = ra.generateDescription(controllerName, methodName, httpMethod)

	// Set security requirements for protected routes
	if !ra.isPublicRoute(path) {
		route.Security = []SecurityRequirement{
			{"BearerAuth": []string{}},
		}
	}

	// Set request body for POST/PUT/PATCH methods
	if httpMethod == "POST" || httpMethod == "PUT" || httpMethod == "PATCH" {
		route.RequestBody = ra.generateRequestBody(path, httpMethod)
	}

	// Apply method-specific patterns
	ra.applyMethodPatterns(route, methodName)

	return route
}

// InferAPIPathFromController infers API path from controller and method names
func (ra *RouteAnalyzer) InferAPIPathFromController(controllerName, methodName string) string {
	// Convert controller name to resource name (plural)
	resourceName := strings.ToLower(controllerName)

	// Remove "Controller" suffix if present
	resourceName = strings.TrimSuffix(resourceName, "controller")

	// Pluralize the resource name if it's not already plural
	if !strings.HasSuffix(resourceName, "s") {
		resourceName = resourceName + "s"
	}

	// Build the base path
	basePath := fmt.Sprintf("/api/v1/%s", resourceName)

	// Determine the full path based on method name
	methodLower := strings.ToLower(methodName)

	switch {
	case methodLower == "index" || methodLower == "list" || methodLower == "all":
		return basePath
	case methodLower == "show" || methodLower == "get" || methodLower == "find":
		return fmt.Sprintf("%s/{id}", basePath)
	case methodLower == "store" || methodLower == "create" || methodLower == "add":
		return basePath
	case methodLower == "update" || methodLower == "edit" || methodLower == "patch":
		return fmt.Sprintf("%s/{id}", basePath)
	case methodLower == "destroy" || methodLower == "delete" || methodLower == "remove":
		return fmt.Sprintf("%s/{id}", basePath)
	case strings.HasPrefix(methodLower, "get") && strings.Contains(methodLower, "by"):
		// Handle methods like getUserByEmail
		paramName := extractParamNameFromMethod(methodLower)
		return fmt.Sprintf("%s/by-%s/{%s}", basePath, paramName, paramName)
	case strings.HasPrefix(methodLower, "find") && strings.Contains(methodLower, "by"):
		// Handle methods like findUserByEmail
		paramName := extractParamNameFromMethod(methodLower)
		return fmt.Sprintf("%s/by-%s/{%s}", basePath, paramName, paramName)
	case strings.HasPrefix(methodLower, "search"):
		return fmt.Sprintf("%s/search", basePath)
	default:
		// For custom actions, use the method name as the action
		return fmt.Sprintf("%s/%s", basePath, methodLower)
	}
}

// extractParamNameFromMethod extracts parameter name from method name
// e.g., "getUserByEmail" -> "email"
func extractParamNameFromMethod(methodName string) string {
	parts := strings.Split(methodName, "by")
	if len(parts) < 2 {
		return "param"
	}

	paramName := strings.ToLower(parts[1])
	return paramName
}

// InferHTTPMethodFromControllerMethod infers the HTTP method from controller method name
func (ra *RouteAnalyzer) InferHTTPMethodFromControllerMethod(methodName string) string {
	methodLower := strings.ToLower(methodName)

	switch {
	case methodLower == "index" || methodLower == "show" || methodLower == "get" ||
		methodLower == "find" || strings.HasPrefix(methodLower, "get") ||
		strings.HasPrefix(methodLower, "find") || strings.HasPrefix(methodLower, "list"):
		return "GET"
	case methodLower == "store" || methodLower == "create" || methodLower == "add" ||
		strings.HasPrefix(methodLower, "create") || strings.HasPrefix(methodLower, "add"):
		return "POST"
	case methodLower == "update" || methodLower == "edit" || methodLower == "patch" ||
		strings.HasPrefix(methodLower, "update") || strings.HasPrefix(methodLower, "edit"):
		return "PUT"
	case methodLower == "destroy" || methodLower == "delete" || methodLower == "remove" ||
		strings.HasPrefix(methodLower, "delete") || strings.HasPrefix(methodLower, "remove"):
		return "DELETE"
	default:
		// Default to GET for unknown methods
		return "GET"
	}
}

// ExtractNestedResourceFromMethod extracts nested resource from method name
func (ra *RouteAnalyzer) ExtractNestedResourceFromMethod(controllerName, methodName string) (string, bool) {
	// Convert to lowercase for easier matching
	controllerLower := strings.ToLower(controllerName)
	methodLower := strings.ToLower(methodName)

	// Remove "Controller" suffix if present
	controllerLower = strings.TrimSuffix(controllerLower, "controller")

	// Check for patterns like getUserPosts, createUserComments, etc.
	if len(methodLower) > len(controllerLower) &&
		(strings.Contains(methodLower, controllerLower) ||
			strings.Contains(methodLower, strings.TrimSuffix(controllerLower, "s"))) {

		// Extract the part after the controller name
		remainder := methodLower
		if strings.Contains(methodLower, controllerLower) {
			remainder = methodLower[strings.Index(methodLower, controllerLower)+len(controllerLower):]
		} else {
			singular := strings.TrimSuffix(controllerLower, "s")
			if strings.Contains(methodLower, singular) {
				remainder = methodLower[strings.Index(methodLower, singular)+len(singular):]
			}
		}

		// Remove common prefixes
		for _, prefix := range []string{"get", "find", "list", "create", "update", "delete"} {
			remainder = strings.TrimPrefix(remainder, prefix)
		}

		// If we have a remainder, it might be a nested resource
		if len(remainder) > 0 {
			// Convert to lowercase and pluralize
			resource := strings.ToLower(remainder)
			if !strings.HasSuffix(resource, "s") {
				resource = resource + "s"
			}

			return resource, true
		}
	}

	return "", false
}

// ExtractRouterAnnotation extracts router annotation from method documentation
func (ra *RouteAnalyzer) ExtractRouterAnnotation(docString string) (string, string, bool) {
	// Look for @Router annotation in the doc string
	// Format: @Router /path [method]
	routerRegex := regexp.MustCompile(`@Router\s+([^\s]+)\s+\[([^\]]+)\]`)
	matches := routerRegex.FindStringSubmatch(docString)

	if len(matches) >= 3 {
		path := matches[1]
		method := strings.ToUpper(matches[2])
		return path, method, true
	}

	return "", "", false
}

// ProcessControllerMethod processes a controller method and returns a route info
func (ra *RouteAnalyzer) ProcessControllerMethod(controllerName, methodName, docString string) *RouteInfo {
	// First, check for explicit router annotation
	path, httpMethod, hasAnnotation := ra.ExtractRouterAnnotation(docString)

	// If no annotation, infer from method name
	if !hasAnnotation {
		httpMethod = ra.InferHTTPMethodFromControllerMethod(methodName)
		path = ra.InferAPIPathFromController(controllerName, methodName)
	}

	// Create route info using the mapping function
	return ra.MapControllerMethodToOperation(controllerName, methodName, httpMethod, path)
}

// ProcessControllerMethods processes all methods of a controller
func (ra *RouteAnalyzer) ProcessControllerMethods(controllerName string, methods map[string]string) []RouteInfo {
	routes := make([]RouteInfo, 0, len(methods))

	for methodName, docString := range methods {
		route := ra.ProcessControllerMethod(controllerName, methodName, docString)
		if route != nil {
			routes = append(routes, *route)
		}
	}

	return routes
}

// MergeRoutes merges routes from different sources, avoiding duplicates
func (ra *RouteAnalyzer) MergeRoutes(existingRoutes []RouteInfo, newRoutes []RouteInfo) []RouteInfo {
	// Create a map to track existing routes by path and method
	routeMap := make(map[string]bool)

	// Add existing routes to the map
	for _, route := range existingRoutes {
		key := route.Method + ":" + route.Path
		routeMap[key] = true
	}

	// Add new routes that don't already exist
	for _, route := range newRoutes {
		key := route.Method + ":" + route.Path
		if !routeMap[key] {
			existingRoutes = append(existingRoutes, route)
			routeMap[key] = true
		}
	}

	return existingRoutes
}
