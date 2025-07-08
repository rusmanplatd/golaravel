package validation

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthorizationError represents an authorization error
type AuthorizationError struct {
	Message string
	Code    int
}

// Error returns the error message
func (e *AuthorizationError) Error() string {
	return e.Message
}

// AuthorizationGate represents an authorization gate
type AuthorizationGate interface {
	// Allows checks if the user is allowed to perform an action
	Allows(ctx *gin.Context, ability string, arguments ...interface{}) bool

	// Denies checks if the user is denied to perform an action
	Denies(ctx *gin.Context, ability string, arguments ...interface{}) bool

	// Check checks if the user has any of the given abilities
	Check(ctx *gin.Context, abilities []string, arguments ...interface{}) bool

	// Any checks if the user has any of the given abilities
	Any(ctx *gin.Context, abilities []string, arguments ...interface{}) bool

	// None checks if the user has none of the given abilities
	None(ctx *gin.Context, abilities []string, arguments ...interface{}) bool

	// Authorize authorizes an action or throws an exception
	Authorize(ctx *gin.Context, ability string, arguments ...interface{}) error

	// Can is an alias for Allows
	Can(ctx *gin.Context, ability string, arguments ...interface{}) bool

	// Cannot is an alias for Denies
	Cannot(ctx *gin.Context, ability string, arguments ...interface{}) bool
}

// PolicyCallback represents a policy callback function
type PolicyCallback func(ctx *gin.Context, arguments ...interface{}) bool

// Gate represents the authorization gate
type Gate struct {
	policies        map[string]PolicyCallback
	beforeCallbacks []PolicyCallback
	afterCallbacks  []PolicyCallback
}

// NewGate creates a new authorization gate
func NewGate() *Gate {
	return &Gate{
		policies:        make(map[string]PolicyCallback),
		beforeCallbacks: make([]PolicyCallback, 0),
		afterCallbacks:  make([]PolicyCallback, 0),
	}
}

// Define defines a new policy
func (g *Gate) Define(ability string, callback PolicyCallback) {
	g.policies[ability] = callback
}

// Before adds a before callback
func (g *Gate) Before(callback PolicyCallback) {
	g.beforeCallbacks = append(g.beforeCallbacks, callback)
}

// After adds an after callback
func (g *Gate) After(callback PolicyCallback) {
	g.afterCallbacks = append(g.afterCallbacks, callback)
}

// Allows checks if the user is allowed to perform an action
func (g *Gate) Allows(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	// Check before callbacks first
	for _, callback := range g.beforeCallbacks {
		if result := callback(ctx, arguments...); result {
			return true
		}
	}

	// Check the specific policy
	if policy, exists := g.policies[ability]; exists {
		if result := policy(ctx, arguments...); result {
			// Check after callbacks
			for _, callback := range g.afterCallbacks {
				if !callback(ctx, arguments...) {
					return false
				}
			}
			return true
		}
	}

	return false
}

// Denies checks if the user is denied to perform an action
func (g *Gate) Denies(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	return !g.Allows(ctx, ability, arguments...)
}

// Check checks if the user has any of the given abilities
func (g *Gate) Check(ctx *gin.Context, abilities []string, arguments ...interface{}) bool {
	for _, ability := range abilities {
		if !g.Allows(ctx, ability, arguments...) {
			return false
		}
	}
	return true
}

// Any checks if the user has any of the given abilities
func (g *Gate) Any(ctx *gin.Context, abilities []string, arguments ...interface{}) bool {
	for _, ability := range abilities {
		if g.Allows(ctx, ability, arguments...) {
			return true
		}
	}
	return false
}

// None checks if the user has none of the given abilities
func (g *Gate) None(ctx *gin.Context, abilities []string, arguments ...interface{}) bool {
	return !g.Any(ctx, abilities, arguments...)
}

// Authorize authorizes an action or throws an exception
func (g *Gate) Authorize(ctx *gin.Context, ability string, arguments ...interface{}) error {
	if !g.Allows(ctx, ability, arguments...) {
		return &AuthorizationError{
			Message: fmt.Sprintf("This action is unauthorized for ability: %s", ability),
			Code:    http.StatusForbidden,
		}
	}
	return nil
}

// Can is an alias for Allows
func (g *Gate) Can(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	return g.Allows(ctx, ability, arguments...)
}

// Cannot is an alias for Denies
func (g *Gate) Cannot(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	return g.Denies(ctx, ability, arguments...)
}

// Global gate instance
var globalGate = NewGate()

// GlobalGate returns the global gate instance
func GlobalGate() *Gate {
	return globalGate
}

// DefineGate defines a new policy on the global gate
func DefineGate(ability string, callback PolicyCallback) {
	globalGate.Define(ability, callback)
}

// BeforeGate adds a before callback to the global gate
func BeforeGate(callback PolicyCallback) {
	globalGate.Before(callback)
}

// AfterGate adds an after callback to the global gate
func AfterGate(callback PolicyCallback) {
	globalGate.After(callback)
}

// AllowsGate checks if the user is allowed to perform an action on the global gate
func AllowsGate(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	return globalGate.Allows(ctx, ability, arguments...)
}

// DeniesGate checks if the user is denied to perform an action on the global gate
func DeniesGate(ctx *gin.Context, ability string, arguments ...interface{}) bool {
	return globalGate.Denies(ctx, ability, arguments...)
}

// CheckGate checks if the user has all of the given abilities on the global gate
func CheckGate(ctx *gin.Context, abilities []string, arguments ...interface{}) bool {
	return globalGate.Check(ctx, abilities, arguments...)
}

// AnyGate checks if the user has any of the given abilities on the global gate
func AnyGate(ctx *gin.Context, abilities []string, arguments ...interface{}) bool {
	return globalGate.Any(ctx, abilities, arguments...)
}

// AuthorizeGate authorizes an action or throws an exception on the global gate
func AuthorizeGate(ctx *gin.Context, ability string, arguments ...interface{}) error {
	return globalGate.Authorize(ctx, ability, arguments...)
}

// User represents a user for authorization
type User interface {
	GetID() string
	GetRoles() []string
	GetPermissions() []string
	HasRole(role string) bool
	HasPermission(permission string) bool
	HasAnyRole(roles []string) bool
	HasAnyPermission(permissions []string) bool
}

// GetUser gets the current user from the context
func GetUser(ctx *gin.Context) (User, bool) {
	if user, exists := ctx.Get("user"); exists {
		if u, ok := user.(User); ok {
			return u, true
		}
	}
	return nil, false
}

// GetUserID gets the current user ID from the context
func GetUserID(ctx *gin.Context) (string, bool) {
	if user, exists := GetUser(ctx); exists {
		return user.GetID(), true
	}
	return "", false
}

// IsAuthenticated checks if the user is authenticated
func IsAuthenticated(ctx *gin.Context) bool {
	_, exists := GetUser(ctx)
	return exists
}

// IsGuest checks if the user is a guest (not authenticated)
func IsGuest(ctx *gin.Context) bool {
	return !IsAuthenticated(ctx)
}

// HasRole checks if the current user has a specific role
func HasRole(ctx *gin.Context, role string) bool {
	if user, exists := GetUser(ctx); exists {
		return user.HasRole(role)
	}
	return false
}

// HasPermission checks if the current user has a specific permission
func HasPermission(ctx *gin.Context, permission string) bool {
	if user, exists := GetUser(ctx); exists {
		return user.HasPermission(permission)
	}
	return false
}

// HasAnyRole checks if the current user has any of the given roles
func HasAnyRole(ctx *gin.Context, roles []string) bool {
	if user, exists := GetUser(ctx); exists {
		return user.HasAnyRole(roles)
	}
	return false
}

// HasAnyPermission checks if the current user has any of the given permissions
func HasAnyPermission(ctx *gin.Context, permissions []string) bool {
	if user, exists := GetUser(ctx); exists {
		return user.HasAnyPermission(permissions)
	}
	return false
}

// AuthorizationMiddleware creates middleware for authorization
func AuthorizationMiddleware(ability string, arguments ...interface{}) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := AuthorizeGate(ctx, ability, arguments...); err != nil {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": err.Error(),
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// RoleMiddleware creates middleware for role-based authorization
func RoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !HasAnyRole(ctx, roles) {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "You do not have the required role to access this resource",
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// PermissionMiddleware creates middleware for permission-based authorization
func PermissionMiddleware(permissions ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !HasAnyPermission(ctx, permissions) {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "You do not have the required permission to access this resource",
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// AuthMiddleware creates middleware for authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !IsAuthenticated(ctx) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "You must be authenticated to access this resource",
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// GuestMiddleware creates middleware for guest-only access
func GuestMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if IsAuthenticated(ctx) {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "This resource is only available to guests",
			})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// AuthorizationHelper provides helper methods for authorization
type AuthorizationHelper struct {
	gate *Gate
}

// NewAuthorizationHelper creates a new authorization helper
func NewAuthorizationHelper(gate *Gate) *AuthorizationHelper {
	return &AuthorizationHelper{gate: gate}
}

// WithGate sets the gate for the helper
func (ah *AuthorizationHelper) WithGate(gate *Gate) *AuthorizationHelper {
	ah.gate = gate
	return ah
}

// ForUser creates a context with a specific user
func (ah *AuthorizationHelper) ForUser(ctx *gin.Context, user User) context.Context {
	newCtx := context.WithValue(ctx.Request.Context(), "user", user)
	return newCtx
}

// Check checks multiple abilities
func (ah *AuthorizationHelper) Check(ctx *gin.Context, abilities map[string][]interface{}) bool {
	for ability, arguments := range abilities {
		if !ah.gate.Allows(ctx, ability, arguments...) {
			return false
		}
	}
	return true
}

// Any checks if any of the abilities are allowed
func (ah *AuthorizationHelper) Any(ctx *gin.Context, abilities map[string][]interface{}) bool {
	for ability, arguments := range abilities {
		if ah.gate.Allows(ctx, ability, arguments...) {
			return true
		}
	}
	return false
}

// Policy represents a policy class
type Policy interface {
	// GetPolicies returns all policy methods
	GetPolicies() map[string]PolicyCallback
}

// PolicyRegistry manages policy registration
type PolicyRegistry struct {
	policies map[string]Policy
}

// NewPolicyRegistry creates a new policy registry
func NewPolicyRegistry() *PolicyRegistry {
	return &PolicyRegistry{
		policies: make(map[string]Policy),
	}
}

// Register registers a policy
func (pr *PolicyRegistry) Register(name string, policy Policy) {
	pr.policies[name] = policy
}

// Get retrieves a policy
func (pr *PolicyRegistry) Get(name string) (Policy, bool) {
	policy, exists := pr.policies[name]
	return policy, exists
}

// GetAll returns all policies
func (pr *PolicyRegistry) GetAll() map[string]Policy {
	return pr.policies
}

// RegisterToGate registers all policies to a gate
func (pr *PolicyRegistry) RegisterToGate(gate *Gate) {
	for name, policy := range pr.policies {
		policies := policy.GetPolicies()
		for ability, callback := range policies {
			gate.Define(fmt.Sprintf("%s.%s", name, ability), callback)
		}
	}
}

// Global policy registry
var globalPolicyRegistry = NewPolicyRegistry()

// RegisterPolicy registers a policy globally
func RegisterPolicy(name string, policy Policy) {
	globalPolicyRegistry.Register(name, policy)
}

// GetPolicy retrieves a policy globally
func GetPolicy(name string) (Policy, bool) {
	return globalPolicyRegistry.Get(name)
}

// RegisterPoliciesToGate registers all global policies to a gate
func RegisterPoliciesToGate(gate *Gate) {
	globalPolicyRegistry.RegisterToGate(gate)
}

// Initialize authorization system
func init() {
	// Register common policies to the global gate
	RegisterPoliciesToGate(globalGate)
}

// HasTenantRole checks if the current user has a specific role in a tenant
func HasTenantRole(ctx *gin.Context, tenantID, role string) bool {
	if user, exists := GetUser(ctx); exists {
		// Check if the user has the role in the specific tenant
		// This assumes the User interface has a method to check tenant-specific roles
		if tenantUser, ok := user.(TenantUser); ok {
			return tenantUser.HasTenantRole(tenantID, role)
		}
	}
	return false
}

// TenantUser interface for users with tenant-specific roles
type TenantUser interface {
	User
	HasTenantRole(tenantID, role string) bool
	GetTenantRoles(tenantID string) []string
}
