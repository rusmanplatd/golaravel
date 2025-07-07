package auth

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// Policy represents an authorization policy
type Policy interface {
	// Before is called before any policy method and can grant or deny access
	Before(ctx *gin.Context, user interface{}) *PolicyResult
}

// PolicyResult represents the result of a policy check
type PolicyResult struct {
	Allowed bool
	Message string
	Reason  string
}

// Allow creates a successful policy result
func Allow(message ...string) *PolicyResult {
	msg := "Access granted"
	if len(message) > 0 {
		msg = message[0]
	}
	return &PolicyResult{
		Allowed: true,
		Message: msg,
	}
}

// Deny creates a failed policy result
func Deny(message ...string) *PolicyResult {
	msg := "Access denied"
	if len(message) > 0 {
		msg = message[0]
	}
	return &PolicyResult{
		Allowed: false,
		Message: msg,
	}
}

// DenyWithReason creates a failed policy result with a reason
func DenyWithReason(reason, message string) *PolicyResult {
	return &PolicyResult{
		Allowed: false,
		Message: message,
		Reason:  reason,
	}
}

// PolicyManager manages authorization policies
type PolicyManager struct {
	policies       map[string]Policy
	modelPolicies  map[string]Policy
	defaultPolicy  Policy
	superAdminRole string
	callbacks      map[string]PolicyCallback
}

// PolicyCallback represents a policy callback function
type PolicyCallback func(*gin.Context, interface{}, ...interface{}) *PolicyResult

// NewPolicyManager creates a new policy manager
func NewPolicyManager() *PolicyManager {
	return &PolicyManager{
		policies:       make(map[string]Policy),
		modelPolicies:  make(map[string]Policy),
		superAdminRole: "super-admin",
		callbacks:      make(map[string]PolicyCallback),
	}
}

// Register registers a policy for a model or resource
func (pm *PolicyManager) Register(modelOrResource string, policy Policy) {
	pm.policies[modelOrResource] = policy
}

// RegisterModel registers a policy for a specific model type
func (pm *PolicyManager) RegisterModel(model interface{}, policy Policy) {
	modelType := pm.getModelType(model)
	pm.modelPolicies[modelType] = policy
}

// RegisterCallback registers a policy callback
func (pm *PolicyManager) RegisterCallback(name string, callback PolicyCallback) {
	pm.callbacks[name] = callback
}

// SetDefaultPolicy sets the default policy to use when no specific policy is found
func (pm *PolicyManager) SetDefaultPolicy(policy Policy) {
	pm.defaultPolicy = policy
}

// SetSuperAdminRole sets the role that bypasses all policy checks
func (pm *PolicyManager) SetSuperAdminRole(role string) {
	pm.superAdminRole = role
}

// Check checks if a user can perform an action on a resource
func (pm *PolicyManager) Check(ctx *gin.Context, action, resource string, model ...interface{}) *PolicyResult {
	user := pm.getUser(ctx)

	// Check if user is super admin
	if pm.isSuperAdmin(ctx, user) {
		return Allow("Super admin access")
	}

	// Get the policy for the resource
	policy := pm.getPolicy(resource, model...)
	if policy == nil {
		return pm.handleNoPolicyFound(ctx, action, resource)
	}

	// Call Before method if it exists
	if beforeResult := pm.callBefore(ctx, policy, user); beforeResult != nil {
		return beforeResult
	}

	// Call the specific action method
	return pm.callPolicyMethod(ctx, policy, action, user, model...)
}

// Can checks if a user can perform an action (returns boolean)
func (pm *PolicyManager) Can(ctx *gin.Context, action, resource string, model ...interface{}) bool {
	result := pm.Check(ctx, action, resource, model...)
	return result.Allowed
}

// Cannot checks if a user cannot perform an action (returns boolean)
func (pm *PolicyManager) Cannot(ctx *gin.Context, action, resource string, model ...interface{}) bool {
	return !pm.Can(ctx, action, resource, model...)
}

// Authorize checks authorization and returns error if denied
func (pm *PolicyManager) Authorize(ctx *gin.Context, action, resource string, model ...interface{}) error {
	result := pm.Check(ctx, action, resource, model...)
	if !result.Allowed {
		return fmt.Errorf("authorization failed: %s", result.Message)
	}
	return nil
}

// AuthorizeOrFail checks authorization and panics if denied
func (pm *PolicyManager) AuthorizeOrFail(ctx *gin.Context, action, resource string, model ...interface{}) {
	if err := pm.Authorize(ctx, action, resource, model...); err != nil {
		panic(err)
	}
}

// getPolicy gets the appropriate policy for a resource
func (pm *PolicyManager) getPolicy(resource string, model ...interface{}) Policy {
	// First check for model-specific policy
	if len(model) > 0 && model[0] != nil {
		modelType := pm.getModelType(model[0])
		if policy, exists := pm.modelPolicies[modelType]; exists {
			return policy
		}
	}

	// Then check for resource policy
	if policy, exists := pm.policies[resource]; exists {
		return policy
	}

	// Finally check for default policy
	return pm.defaultPolicy
}

// getUser gets the authenticated user from context
func (pm *PolicyManager) getUser(ctx *gin.Context) interface{} {
	if user, exists := ctx.Get("user"); exists {
		return user
	}
	if userID, exists := ctx.Get("user_id"); exists {
		return userID
	}
	return nil
}

// isSuperAdmin checks if the user is a super admin
func (pm *PolicyManager) isSuperAdmin(ctx *gin.Context, user interface{}) bool {
	if pm.superAdminRole == "" {
		return false
	}

	if role, exists := ctx.Get("user_role"); exists {
		return role == pm.superAdminRole
	}

	if roles, exists := ctx.Get("user_roles"); exists {
		if roleSlice, ok := roles.([]string); ok {
			for _, r := range roleSlice {
				if r == pm.superAdminRole {
					return true
				}
			}
		}
	}

	return false
}

// callBefore calls the Before method if it exists
func (pm *PolicyManager) callBefore(ctx *gin.Context, policy Policy, user interface{}) *PolicyResult {
	if beforeResult := policy.Before(ctx, user); beforeResult != nil {
		return beforeResult
	}
	return nil
}

// callPolicyMethod calls a specific policy method using reflection
func (pm *PolicyManager) callPolicyMethod(ctx *gin.Context, policy Policy, action string, user interface{}, model ...interface{}) *PolicyResult {
	// Check if callback exists first
	callbackName := fmt.Sprintf("%s.%s", pm.getModelType(policy), action)
	if callback, exists := pm.callbacks[callbackName]; exists {
		return callback(ctx, user, model...)
	}

	// Use reflection to call the method
	policyValue := reflect.ValueOf(policy)
	methodName := pm.normalizeMethodName(action)
	method := policyValue.MethodByName(methodName)

	if !method.IsValid() {
		return Deny(fmt.Sprintf("Policy method '%s' not found", methodName))
	}

	// Prepare arguments
	args := []reflect.Value{
		reflect.ValueOf(ctx),
	}

	if user != nil {
		args = append(args, reflect.ValueOf(user))
	}

	for _, m := range model {
		if m != nil {
			args = append(args, reflect.ValueOf(m))
		}
	}

	// Call the method
	results := method.Call(args)
	if len(results) == 0 {
		return Deny("Policy method returned no result")
	}

	// Handle different return types
	result := results[0].Interface()
	switch r := result.(type) {
	case *PolicyResult:
		return r
	case bool:
		if r {
			return Allow()
		}
		return Deny()
	case error:
		if r == nil {
			return Allow()
		}
		return Deny(r.Error())
	default:
		return Deny("Invalid policy method return type")
	}
}

// normalizeMethodName converts action names to method names
func (pm *PolicyManager) normalizeMethodName(action string) string {
	// Convert kebab-case and snake_case to PascalCase
	parts := strings.FieldsFunc(action, func(r rune) bool {
		return r == '-' || r == '_'
	})

	for i, part := range parts {
		parts[i] = strings.Title(strings.ToLower(part))
	}

	return strings.Join(parts, "")
}

// getModelType gets the type name of a model
func (pm *PolicyManager) getModelType(model interface{}) string {
	if model == nil {
		return ""
	}

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return t.Name()
}

// handleNoPolicyFound handles cases where no policy is found
func (pm *PolicyManager) handleNoPolicyFound(ctx *gin.Context, action, resource string) *PolicyResult {
	// Default behavior: deny access if no policy found
	return Deny(fmt.Sprintf("No policy found for resource '%s'", resource))
}

// PolicyMiddleware creates middleware for policy authorization
func (pm *PolicyManager) PolicyMiddleware(action, resource string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		result := pm.Check(ctx, action, resource)
		if !result.Allowed {
			ctx.JSON(403, gin.H{
				"error":   "Forbidden",
				"message": result.Message,
				"reason":  result.Reason,
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// ModelPolicyMiddleware creates middleware for model-based policy authorization
func (pm *PolicyManager) ModelPolicyMiddleware(action string, modelGetter func(*gin.Context) interface{}) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		model := modelGetter(ctx)
		if model == nil {
			ctx.JSON(404, gin.H{
				"error":   "Not Found",
				"message": "Resource not found",
			})
			ctx.Abort()
			return
		}

		resource := pm.getModelType(model)
		result := pm.Check(ctx, action, resource, model)
		if !result.Allowed {
			ctx.JSON(403, gin.H{
				"error":   "Forbidden",
				"message": result.Message,
				"reason":  result.Reason,
			})
			ctx.Abort()
			return
		}

		// Store model in context for controller use
		ctx.Set("authorized_model", model)
		ctx.Next()
	}
}

// BasePolicy provides a base implementation for policies
type BasePolicy struct{}

// Before is called before any policy method
func (bp *BasePolicy) Before(ctx *gin.Context, user interface{}) *PolicyResult {
	// Default implementation: no special handling
	return nil
}

// PolicyGate represents a policy gate for complex authorization logic
type PolicyGate struct {
	manager    *PolicyManager
	conditions []GateCondition
}

// GateCondition represents a condition in a policy gate
type GateCondition struct {
	Check    func(*gin.Context, interface{}) bool
	Policy   Policy
	Action   string
	Resource string
}

// NewPolicyGate creates a new policy gate
func NewPolicyGate(manager *PolicyManager) *PolicyGate {
	return &PolicyGate{
		manager:    manager,
		conditions: []GateCondition{},
	}
}

// When adds a conditional policy check
func (pg *PolicyGate) When(condition func(*gin.Context, interface{}) bool, policy Policy, action, resource string) *PolicyGate {
	pg.conditions = append(pg.conditions, GateCondition{
		Check:    condition,
		Policy:   policy,
		Action:   action,
		Resource: resource,
	})
	return pg
}

// Check evaluates the gate conditions
func (pg *PolicyGate) Check(ctx *gin.Context) *PolicyResult {
	user := pg.manager.getUser(ctx)

	for _, condition := range pg.conditions {
		if condition.Check(ctx, user) {
			return pg.manager.callPolicyMethod(ctx, condition.Policy, condition.Action, user)
		}
	}

	return Deny("No gate conditions matched")
}

// Global policy manager instance
var globalPolicyManager = NewPolicyManager()

// RegisterPolicy registers a global policy
func RegisterPolicy(modelOrResource string, policy Policy) {
	globalPolicyManager.Register(modelOrResource, policy)
}

// RegisterModelPolicy registers a global model policy
func RegisterModelPolicy(model interface{}, policy Policy) {
	globalPolicyManager.RegisterModel(model, policy)
}

// RegisterPolicyCallback registers a global policy callback
func RegisterPolicyCallback(name string, callback PolicyCallback) {
	globalPolicyManager.RegisterCallback(name, callback)
}

// SetDefaultPolicy sets the global default policy
func SetDefaultPolicy(policy Policy) {
	globalPolicyManager.SetDefaultPolicy(policy)
}

// SetSuperAdminRole sets the global super admin role
func SetSuperAdminRole(role string) {
	globalPolicyManager.SetSuperAdminRole(role)
}

// Can checks if a user can perform an action globally
func Can(ctx *gin.Context, action, resource string, model ...interface{}) bool {
	return globalPolicyManager.Can(ctx, action, resource, model...)
}

// Cannot checks if a user cannot perform an action globally
func Cannot(ctx *gin.Context, action, resource string, model ...interface{}) bool {
	return globalPolicyManager.Cannot(ctx, action, resource, model...)
}

// Authorize checks authorization globally
func Authorize(ctx *gin.Context, action, resource string, model ...interface{}) error {
	return globalPolicyManager.Authorize(ctx, action, resource, model...)
}

// AuthorizeOrFail checks authorization globally and panics if denied
func AuthorizeOrFail(ctx *gin.Context, action, resource string, model ...interface{}) {
	globalPolicyManager.AuthorizeOrFail(ctx, action, resource, model...)
}

// PolicyMiddleware creates global policy middleware
func PolicyMiddleware(action, resource string) gin.HandlerFunc {
	return globalPolicyManager.PolicyMiddleware(action, resource)
}

// ModelPolicyMiddleware creates global model policy middleware
func ModelPolicyMiddleware(action string, modelGetter func(*gin.Context) interface{}) gin.HandlerFunc {
	return globalPolicyManager.ModelPolicyMiddleware(action, modelGetter)
}

// GetGlobalPolicyManager returns the global policy manager
func GetGlobalPolicyManager() *PolicyManager {
	return globalPolicyManager
}

// Example usage:
//
// // Define a user policy
// type UserPolicy struct {
//     *BasePolicy
// }
//
// func (p *UserPolicy) View(ctx *gin.Context, user *User, targetUser *User) *PolicyResult {
//     if user.ID == targetUser.ID {
//         return Allow("User can view their own profile")
//     }
//     if user.Role == "admin" {
//         return Allow("Admin can view any user")
//     }
//     return Deny("Cannot view other users")
// }
//
// func (p *UserPolicy) Update(ctx *gin.Context, user *User, targetUser *User) *PolicyResult {
//     if user.ID == targetUser.ID {
//         return Allow("User can update their own profile")
//     }
//     return Deny("Cannot update other users")
// }
//
// // Register the policy
// RegisterModelPolicy(&User{}, &UserPolicy{})
//
// // Use in controller
// func (c *UserController) Show(ctx *gin.Context) {
//     userID := ctx.Param("id")
//     targetUser := getUserByID(userID)
//
//     if err := Authorize(ctx, "view", "User", targetUser); err != nil {
//         ctx.JSON(403, gin.H{"error": err.Error()})
//         return
//     }
//
//     ctx.JSON(200, targetUser)
// }
//
// // Use as middleware
// router.GET("/users/:id", PolicyMiddleware("view", "User"), userController.Show)
