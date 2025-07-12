package controllers

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/response"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// BaseController provides Laravel-style controller functionality
type BaseController struct {
	// Middleware to be applied to all controller methods
	middleware map[string][]gin.HandlerFunc
	// Middleware to be applied to specific methods
	methodMiddleware map[string]map[string][]gin.HandlerFunc
}

// NewBaseController creates a new base controller instance
func NewBaseController() *BaseController {
	return &BaseController{
		middleware:       make(map[string][]gin.HandlerFunc),
		methodMiddleware: make(map[string]map[string][]gin.HandlerFunc),
	}
}

// Middleware Registration

// Middleware applies middleware to all controller methods
func (bc *BaseController) Middleware(middleware ...gin.HandlerFunc) *BaseController {
	bc.middleware["*"] = append(bc.middleware["*"], middleware...)
	return bc
}

// MiddlewareOnly applies middleware only to specific methods
func (bc *BaseController) MiddlewareOnly(methods []string, middleware ...gin.HandlerFunc) *BaseController {
	for _, method := range methods {
		if bc.methodMiddleware[method] == nil {
			bc.methodMiddleware[method] = make(map[string][]gin.HandlerFunc)
		}
		bc.methodMiddleware[method]["only"] = append(bc.methodMiddleware[method]["only"], middleware...)
	}
	return bc
}

// MiddlewareExcept applies middleware to all methods except specified ones
func (bc *BaseController) MiddlewareExcept(methods []string, middleware ...gin.HandlerFunc) *BaseController {
	for _, method := range methods {
		if bc.methodMiddleware[method] == nil {
			bc.methodMiddleware[method] = make(map[string][]gin.HandlerFunc)
		}
		bc.methodMiddleware[method]["except"] = append(bc.methodMiddleware[method]["except"], middleware...)
	}
	return bc
}

// GetMiddleware returns middleware for a specific method
func (bc *BaseController) GetMiddleware(method string) []gin.HandlerFunc {
	var allMiddleware []gin.HandlerFunc

	// Global middleware
	if mw, exists := bc.middleware["*"]; exists {
		allMiddleware = append(allMiddleware, mw...)
	}

	// Method-specific middleware
	if methodMw, exists := bc.methodMiddleware[method]; exists {
		if onlyMw, exists := methodMw["only"]; exists {
			allMiddleware = append(allMiddleware, onlyMw...)
		}
	}

	// Check for except middleware (should be excluded)
	// This would need to be handled by the router when registering routes

	return allMiddleware
}

// Authorization

// Authorize checks if the current user is authorized for the given ability
func (bc *BaseController) Authorize(ctx *gin.Context, ability string, resource ...interface{}) bool {
	// Get authenticated user
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		return false
	}

	// Store user ID in context for policies that might need it
	ctx.Set("current_user_id", userID)

	// Check if the ability contains a policy reference (format: policy@method)
	parts := strings.Split(ability, "@")
	if len(parts) == 2 {
		policyName := parts[0]
		method := parts[1]

		// Get policy from registry
		policy, exists := validation.GetPolicy(policyName)
		if exists {
			// Get policy methods
			policies := policy.GetPolicies()

			// Check if method exists in policy
			if callback, exists := policies[method]; exists {
				// Call the policy method with the resource
				return callback(ctx, resource...)
			}
		}
	}

	// Fall back to global gate if no policy is specified or found
	return validation.AllowsGate(ctx, ability, resource...)
}

// AuthorizeOrFail authorizes or fails with 403
func (bc *BaseController) AuthorizeOrFail(ctx *gin.Context, ability string, resource ...interface{}) bool {
	if !bc.Authorize(ctx, ability, resource...) {
		bc.Forbidden(ctx, "This action is unauthorized")
		return false
	}
	return true
}

// Validation

// Validate validates the request using form request
func (bc *BaseController) Validate(ctx *gin.Context, request validation.FormRequest) error {
	return validation.ValidateRequest(ctx, request)
}

// ValidateWithRules validates with custom rules
func (bc *BaseController) ValidateWithRules(ctx *gin.Context, rules map[string]string, messages ...map[string]string) error {
	return validation.ValidateJSON(ctx, rules, messages...)
}

// GetValidatedData gets validated data from context
func (bc *BaseController) GetValidatedData(ctx *gin.Context) (map[string]interface{}, bool) {
	if data, exists := ctx.Get("validated_data"); exists {
		if validatedData, ok := data.(map[string]interface{}); ok {
			return validatedData, true
		}
	}
	return nil, false
}

// Response Helpers

// Success returns a successful response
func (bc *BaseController) Success(ctx *gin.Context, data interface{}, message ...string) {
	if len(message) > 0 {
		response.SuccessWithMessage(ctx, message[0], data)
	} else {
		response.Success(ctx, data)
	}
}

// Created returns a 201 created response
func (bc *BaseController) Created(ctx *gin.Context, data interface{}, message ...string) {
	if len(message) > 0 {
		response.CreatedWithMessage(ctx, message[0], data)
	} else {
		response.Created(ctx, data)
	}
}

// Updated returns a successful update response
func (bc *BaseController) Updated(ctx *gin.Context, data interface{}, message ...string) {
	msg := "Resource updated successfully"
	if len(message) > 0 {
		msg = message[0]
	}
	response.SuccessWithMessage(ctx, msg, data)
}

// Deleted returns a successful delete response
func (bc *BaseController) Deleted(ctx *gin.Context, message ...string) {
	msg := "Resource deleted successfully"
	if len(message) > 0 {
		msg = message[0]
	}
	response.SuccessWithMessage(ctx, msg, nil)
}

// NotFound returns a 404 response
func (bc *BaseController) NotFound(ctx *gin.Context, message ...string) {
	msg := "Resource not found"
	if len(message) > 0 {
		msg = message[0]
	}
	response.NotFound(ctx, msg)
}

// BadRequest returns a 400 response
func (bc *BaseController) BadRequest(ctx *gin.Context, message ...string) {
	msg := "Bad request"
	if len(message) > 0 {
		msg = message[0]
	}
	response.BadRequest(ctx, msg)
}

// Unauthorized returns a 401 response
func (bc *BaseController) Unauthorized(ctx *gin.Context, message ...string) {
	msg := "Unauthorized"
	if len(message) > 0 {
		msg = message[0]
	}
	response.Unauthorized(ctx, msg)
}

// Forbidden returns a 403 response
func (bc *BaseController) Forbidden(ctx *gin.Context, message ...string) {
	msg := "Forbidden"
	if len(message) > 0 {
		msg = message[0]
	}
	response.Forbidden(ctx, msg)
}

// ValidationError returns a validation error response
func (bc *BaseController) ValidationError(ctx *gin.Context, errors interface{}) {
	response.JSONValidationError(ctx, errors)
}

// InternalServerError returns a 500 response
func (bc *BaseController) InternalServerError(ctx *gin.Context, message ...string) {
	msg := "Internal server error"
	if len(message) > 0 {
		msg = message[0]
	}
	response.InternalServerError(ctx, msg)
}

// Paginated returns a paginated response
func (bc *BaseController) Paginated(ctx *gin.Context, data interface{}, pagination *response.Pagination, message ...string) {
	if len(message) > 0 {
		response.PaginatedWithMessage(ctx, message[0], data, pagination)
	} else {
		response.JSONPaginated(ctx, data, pagination)
	}
}

// JSON returns a custom JSON response
func (bc *BaseController) JSON(ctx *gin.Context, statusCode int, data interface{}) {
	ctx.JSON(statusCode, data)
}

// Redirect redirects to a URL
func (bc *BaseController) Redirect(ctx *gin.Context, url string, statusCode ...int) {
	code := http.StatusFound
	if len(statusCode) > 0 {
		code = statusCode[0]
	}
	ctx.Redirect(code, url)
}

// RedirectToRoute redirects to a named route
func (bc *BaseController) RedirectToRoute(ctx *gin.Context, routeName string, params ...interface{}) {
	// Get router from context
	routerInterface, exists := ctx.Get("router")
	if !exists {
		// Fallback to simple URL if router is not available
		url := "/" + routeName
		bc.Redirect(ctx, url)
		return
	}

	// Try to generate URL using the router
	if url := bc.generateRouteURL(routerInterface, routeName, params...); url != "" {
		bc.Redirect(ctx, url)
		return
	}

	// Fallback if route generation fails
	url := "/" + routeName
	bc.Redirect(ctx, url)
}

// generateRouteURL attempts to generate a URL for a named route
func (bc *BaseController) generateRouteURL(routerInterface interface{}, routeName string, params ...interface{}) string {
	// Check if we can call the URL method on the router
	if router, ok := routerInterface.(interface {
		URL(string, ...interface{}) string
	}); ok {
		return router.URL(routeName, params...)
	}
	return ""
}

// RedirectBack redirects back to the previous page
func (bc *BaseController) RedirectBack(ctx *gin.Context, fallback ...string) {
	referer := ctx.GetHeader("Referer")
	if referer == "" && len(fallback) > 0 {
		referer = fallback[0]
	}
	if referer == "" {
		referer = "/"
	}
	bc.Redirect(ctx, referer)
}

// Flash Message Helpers

// Flash adds a flash message
func (bc *BaseController) Flash(ctx *gin.Context, key, message string) {
	if helper := middleware.GetFlashHelper(ctx); helper != nil {
		switch key {
		case "success":
			helper.Success(message)
		case "error":
			helper.Error(message)
		case "warning":
			helper.Warning(message)
		case "info":
			helper.Info(message)
		default:
			helper.With(key, message)
		}
	}
}

// FlashSuccess adds a success flash message
func (bc *BaseController) FlashSuccess(ctx *gin.Context, message string) {
	bc.Flash(ctx, "success", message)
}

// FlashError adds an error flash message
func (bc *BaseController) FlashError(ctx *gin.Context, message string) {
	bc.Flash(ctx, "error", message)
}

// FlashWarning adds a warning flash message
func (bc *BaseController) FlashWarning(ctx *gin.Context, message string) {
	bc.Flash(ctx, "warning", message)
}

// FlashInfo adds an info flash message
func (bc *BaseController) FlashInfo(ctx *gin.Context, message string) {
	bc.Flash(ctx, "info", message)
}

// Request Helpers

// Input gets input from the request
func (bc *BaseController) Input(ctx *gin.Context, key string, defaultValue ...interface{}) interface{} {
	// Try JSON body first
	var jsonData map[string]interface{}
	if err := ctx.ShouldBindJSON(&jsonData); err == nil {
		if value, exists := jsonData[key]; exists {
			return value
		}
	}

	// Try form data
	if value := ctx.PostForm(key); value != "" {
		return value
	}

	// Try query params
	if value := ctx.Query(key); value != "" {
		return value
	}

	// Try URL params
	if value := ctx.Param(key); value != "" {
		return value
	}

	// Return default value
	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return nil
}

// InputString gets string input
func (bc *BaseController) InputString(ctx *gin.Context, key string, defaultValue ...string) string {
	value := bc.Input(ctx, key)
	if value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}
	return fmt.Sprintf("%v", value)
}

// InputInt gets integer input
func (bc *BaseController) InputInt(ctx *gin.Context, key string, defaultValue ...int) int {
	value := bc.InputString(ctx, key)
	if value == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	var result int
	if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
		return result
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return 0
}

// InputBool gets boolean input
func (bc *BaseController) InputBool(ctx *gin.Context, key string, defaultValue ...bool) bool {
	value := bc.InputString(ctx, key)
	if value == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}

	value = strings.ToLower(value)
	return value == "true" || value == "1" || value == "yes" || value == "on"
}

// Has checks if the request has a specific input
func (bc *BaseController) Has(ctx *gin.Context, key string) bool {
	return bc.Input(ctx, key) != nil
}

// Only gets only specific inputs
func (bc *BaseController) Only(ctx *gin.Context, keys ...string) map[string]interface{} {
	result := make(map[string]interface{})
	for _, key := range keys {
		if value := bc.Input(ctx, key); value != nil {
			result[key] = value
		}
	}
	return result
}

// Except gets all inputs except specific keys
func (bc *BaseController) Except(ctx *gin.Context, keys ...string) map[string]interface{} {
	excludeMap := make(map[string]bool)
	for _, key := range keys {
		excludeMap[key] = true
	}

	result := make(map[string]interface{})

	// Get all inputs and exclude specified keys
	allInputs := bc.AllInputs(ctx)
	for key, value := range allInputs {
		if !excludeMap[key] {
			result[key] = value
		}
	}

	return result
}

// AllInputs gets all request inputs
func (bc *BaseController) AllInputs(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// JSON data
	var jsonData map[string]interface{}
	if err := ctx.ShouldBindJSON(&jsonData); err == nil {
		for key, value := range jsonData {
			result[key] = value
		}
	}

	// Form data
	if ctx.Request.Form != nil {
		for key, values := range ctx.Request.Form {
			if len(values) == 1 {
				result[key] = values[0]
			} else {
				result[key] = values
			}
		}
	}

	// Query params
	for key, values := range ctx.Request.URL.Query() {
		if len(values) == 1 {
			result[key] = values[0]
		} else {
			result[key] = values
		}
	}

	// URL params
	for _, param := range ctx.Params {
		result[param.Key] = param.Value
	}

	return result
}

// Model Helpers

// FindOrFail finds a model or returns 404
func (bc *BaseController) FindOrFail(ctx *gin.Context, model interface{}, id string) bool {
	// This would integrate with your ORM/database layer
	// For now, just check if the model exists in context (from route model binding)
	if value, exists := ctx.Get(strings.ToLower(reflect.TypeOf(model).Elem().Name())); exists {
		// Set the model value
		reflect.ValueOf(model).Elem().Set(reflect.ValueOf(value))
		return true
	}

	bc.NotFound(ctx)
	return false
}

// User Helpers

// User gets the authenticated user
func (bc *BaseController) User(ctx *gin.Context) (*models.User, bool) {
	if user, exists := ctx.Get("user"); exists {
		if u, ok := user.(*models.User); ok {
			return u, true
		}
	}
	return nil, false
}

// UserID gets the authenticated user ID
func (bc *BaseController) UserID(ctx *gin.Context) (string, bool) {
	return middleware.GetAuthenticatedUser(ctx)
}

// Guest checks if the user is a guest (not authenticated)
func (bc *BaseController) Guest(ctx *gin.Context) bool {
	_, exists := bc.UserID(ctx)
	return !exists
}

// Auth checks if the user is authenticated
func (bc *BaseController) Auth(ctx *gin.Context) bool {
	_, exists := bc.UserID(ctx)
	return exists
}

// Policy Helpers

// Can checks if the user can perform an action
func (bc *BaseController) Can(ctx *gin.Context, ability string, resource ...interface{}) bool {
	return bc.Authorize(ctx, ability, resource...)
}

// Cannot checks if the user cannot perform an action
func (bc *BaseController) Cannot(ctx *gin.Context, ability string, resource ...interface{}) bool {
	return !bc.Can(ctx, ability, resource...)
}

// Utility Methods

// Abort aborts the request with a status code
func (bc *BaseController) Abort(ctx *gin.Context, statusCode int, message ...string) {
	if len(message) > 0 {
		ctx.JSON(statusCode, gin.H{"error": message[0]})
	}
	ctx.Abort()
}

// AbortIf aborts if condition is true
func (bc *BaseController) AbortIf(ctx *gin.Context, condition bool, statusCode int, message ...string) {
	if condition {
		bc.Abort(ctx, statusCode, message...)
	}
}

// AbortUnless aborts unless condition is true
func (bc *BaseController) AbortUnless(ctx *gin.Context, condition bool, statusCode int, message ...string) {
	bc.AbortIf(ctx, !condition, statusCode, message...)
}

// Cache Helpers

// Cache gets a value from cache
func (bc *BaseController) Cache(key string) (interface{}, bool) {
	value, err := facades.CacheGet(key)
	if err != nil {
		return nil, false
	}
	return value, true
}

// CacheRemember caches a value with a callback
func (bc *BaseController) CacheRemember(key string, ttl int, callback func() interface{}) interface{} {
	// Convert ttl from seconds to duration
	duration := time.Duration(ttl) * time.Second

	// Use the facades.CacheRemember function with a wrapper for the callback
	value, err := facades.CacheRemember(key, duration, func() (interface{}, error) {
		return callback(), nil
	})

	if err != nil {
		// If there's an error, just execute the callback directly
		return callback()
	}

	return value
}

// CacheForget removes a value from cache
func (bc *BaseController) CacheForget(key string) bool {
	err := facades.CacheForget(key)
	return err == nil
}

// Method Registration Helpers

// CallAction calls a controller action with middleware
func (bc *BaseController) CallAction(ctx *gin.Context, action string) {
	// Get middleware for this action
	middleware := bc.GetMiddleware(action)

	// Apply middleware
	for _, mw := range middleware {
		mw(ctx)
		if ctx.IsAborted() {
			return
		}
	}

	// Call the action method using reflection
	controllerValue := reflect.ValueOf(bc)
	method := controllerValue.MethodByName(action)
	if method.IsValid() {
		method.Call([]reflect.Value{reflect.ValueOf(ctx)})
	}
}

// Template Helpers

// TemplateData creates a template data map with common variables
func (bc *BaseController) TemplateData(ctx *gin.Context, data ...gin.H) gin.H {
	templateData := gin.H{}

	// Merge provided data first
	if len(data) > 0 {
		for key, value := range data[0] {
			templateData[key] = value
		}
	}

	// Add CSRF token and helpers
	if token := GetCSRFToken(ctx); token != "" {
		templateData["csrf_token"] = token
		templateData["csrf_field"] = `<input type="hidden" name="_token" value="` + token + `">`
		templateData["csrf_meta"] = `<meta name="csrf-token" content="` + token + `">`
	} else {
		// Provide empty defaults if no token available
		templateData["csrf_token"] = ""
		templateData["csrf_field"] = `<input type="hidden" name="_token" value="">`
		templateData["csrf_meta"] = `<meta name="csrf-token" content="">`
	}

	// Add flash messages from context (set by middleware)
	if flashSuccess, exists := ctx.Get("flash_success"); exists {
		if messages, ok := flashSuccess.([]interface{}); ok && len(messages) > 0 {
			templateData["flash_success"] = messages[0]
		}
	}
	if flashError, exists := ctx.Get("flash_error"); exists {
		if messages, ok := flashError.([]interface{}); ok && len(messages) > 0 {
			templateData["flash_error"] = messages[0]
		}
	}
	if flashWarning, exists := ctx.Get("flash_warning"); exists {
		if messages, ok := flashWarning.([]interface{}); ok && len(messages) > 0 {
			templateData["flash_warning"] = messages[0]
		}
	}
	if flashInfo, exists := ctx.Get("flash_info"); exists {
		if messages, ok := flashInfo.([]interface{}); ok && len(messages) > 0 {
			templateData["flash_info"] = messages[0]
		}
	}

	// Add old input data from context
	if oldInput, exists := ctx.Get("old_input"); exists {
		templateData["old"] = oldInput
	}

	// Add validation errors from context
	if errors, exists := ctx.Get("validation_errors"); exists {
		templateData["errors"] = errors
	}

	// Add authenticated user
	if user, exists := bc.User(ctx); exists {
		templateData["user"] = user
		templateData["auth"] = true
	} else {
		templateData["auth"] = false
	}

	return templateData
}

// RenderTemplate renders a template with common data using Blade engine
func (bc *BaseController) RenderTemplate(ctx *gin.Context, templateName string, data ...gin.H) {
	templateData := bc.TemplateData(ctx, data...)

	// Try to render using Blade engine first
	if rendered, err := facades.Render(templateName, templateData); err == nil {
		ctx.Header("Content-Type", "text/html; charset=utf-8")
		ctx.String(http.StatusOK, rendered)
		return
	}

	// Fallback to Gin's HTML renderer for backwards compatibility
	ctx.HTML(http.StatusOK, templateName, templateData)
}

// RenderBladeTemplate renders a template using Blade engine only
func (bc *BaseController) RenderBladeTemplate(ctx *gin.Context, templateName string, data ...gin.H) {
	templateData := bc.TemplateData(ctx, data...)

	rendered, err := facades.Render(templateName, templateData)
	if err != nil {
		bc.InternalServerError(ctx, "Template rendering failed: "+err.Error())
		return
	}

	ctx.Header("Content-Type", "text/html; charset=utf-8")
	ctx.String(http.StatusOK, rendered)
}

// RenderView renders a view with data (alias for RenderTemplate)
func (bc *BaseController) RenderView(ctx *gin.Context, viewName string, data ...gin.H) {
	bc.RenderTemplate(ctx, viewName, data...)
}

// GetCSRFToken gets CSRF token from context (helper method)
func GetCSRFToken(ctx *gin.Context) string {
	// Try the standard context key first
	if token, exists := ctx.Get("csrf_token"); exists {
		if tokenStr, ok := token.(string); ok {
			return tokenStr
		}
	}
	// Try legacy key for backward compatibility
	if token, exists := ctx.Get("csrf"); exists {
		if tokenStr, ok := token.(string); ok {
			return tokenStr
		}
	}
	// Try to get from session directly
	if sess := sessions.Default(ctx); sess != nil {
		if token := sess.Get("_token"); token != nil {
			if tokenStr, ok := token.(string); ok {
				return tokenStr
			}
		}
	}
	return ""
}

// GetSession gets session from gin-contrib/sessions (helper method)
func GetSession(ctx *gin.Context) sessions.Session {
	return sessions.Default(ctx)
}
