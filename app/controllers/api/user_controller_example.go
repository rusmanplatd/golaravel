package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/http/requests"
	userResources "github.com/rusman-plat-d/golaravel/app/resources"
	"github.com/rusman-plat-d/golaravel/app/services"
	httpInternal "github.com/rusman-plat-d/golaravel/internal/http"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// UserControllerExample demonstrates Form Request usage
type UserControllerExample struct {
	userService services.UserServiceInterface
}

// NewUserControllerExample creates a new user controller example
func NewUserControllerExample(userService services.UserServiceInterface) *UserControllerExample {
	return &UserControllerExample{userService: userService}
}

// CreateUser creates a new user using Form Request validation
func (c *UserControllerExample) CreateUser(ctx *gin.Context) {
	// Create form request instance
	request := requests.NewUserCreateRequest()

	// Validate the request
	if err := httpInternal.ValidateRequest(ctx, request); err != nil {
		// Validation failed - response already sent by form request
		return
	}

	// Get validated data
	userData := request.GetUserData()

	// Create user in database using validated data
	user, err := c.userService.Register(&services.RegisterRequest{
		Name:     userData["name"].(string),
		Email:    userData["email"].(string),
		Password: userData["password"].(string),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create user",
			"error":   err.Error(),
		})
		return
	}

	// Return the created user
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"data":    user,
	})
}

// CreateUserWithMiddleware shows how to use Form Request as middleware
func (c *UserControllerExample) CreateUserWithMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(ctx *gin.Context) {
		// Get validated data from context (set by middleware)
		validatedData := httpInternal.GetValidatedData(ctx)

		// Create user in database using validated data
		user, err := c.userService.Register(&services.RegisterRequest{
			Name:     validatedData["name"].(string),
			Email:    validatedData["email"].(string),
			Password: validatedData["password"].(string),
		})
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed to create user",
				"error":   err.Error(),
			})
			return
		}

		// Return the created user
		ctx.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"data":    user,
		})
	})
}

// UpdateUser updates a user using Form Request validation
func (c *UserControllerExample) UpdateUser(ctx *gin.Context) {
	// Create update request (would be a separate form request)
	request := requests.NewUserCreateRequest() // In real app, this would be UserUpdateRequest

	// Validate the request
	if err := httpInternal.ValidateRequest(ctx, request); err != nil {
		return
	}

	// Get user ID from route parameter
	userID := ctx.Param("id")

	// Get validated data
	userData := request.GetValidated()

	// Update user in database
	name := userData["name"].(string)
	email := userData["email"].(string)

	user, err := c.userService.UpdateUser(userID, &services.UpdateUserRequest{
		Name:  &name,
		Email: &email,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update user",
			"error":   err.Error(),
		})
		return
	}

	// Return the updated user
	ctx.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"data":    user,
	})
}

// CreateUserWithResource creates a user and returns an API resource
func (c *UserControllerExample) CreateUserWithResource(ctx *gin.Context) {
	// Create form request instance
	request := requests.NewUserCreateRequest()

	// Validate the request
	if err := httpInternal.ValidateRequest(ctx, request); err != nil {
		return
	}

	// Get validated data
	userData := request.GetUserData()

	// Create user in database
	user, err := c.userService.Register(&services.RegisterRequest{
		Name:     userData["name"].(string),
		Email:    userData["email"].(string),
		Password: userData["password"].(string),
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create user",
			"error":   err.Error(),
		})
		return
	}

	// Return as API resource
	resource := resources.NewResource(user)
	resources.ResourceResponse(ctx, resource, http.StatusCreated)
}

// RegisterRoutes registers the example routes
func (c *UserControllerExample) RegisterRoutes(r gin.IRouter) {
	users := r.Group("/users")
	{
		// Direct form request validation
		users.POST("", c.CreateUser)

		// Using form request as middleware
		userRequest := requests.NewUserCreateRequest()
		users.POST("/with-middleware",
			httpInternal.FormRequestMiddleware(userRequest),
			c.CreateUserWithMiddleware())

		// Update with form request
		users.PUT("/:id", c.UpdateUser)

		// Create with API resource response
		users.POST("/with-resource", c.CreateUserWithResource)
	}
}

// Example of conditional form request
type ConditionalUserRequest struct {
	*httpInternal.BaseFormRequest
}

func NewConditionalUserRequest() *ConditionalUserRequest {
	return &ConditionalUserRequest{
		BaseFormRequest: httpInternal.NewBaseFormRequest(),
	}
}

func (r *ConditionalUserRequest) Rules() map[string][]string {
	return map[string][]string{
		"name":  {"required", "string", "min:2"},
		"email": {"required", "email"},
		"role":  {"sometimes", "string"},
	}
}

func (r *ConditionalUserRequest) PrepareForValidation(ctx *gin.Context) error {
	// Add conditional logic based on request context
	if ctx.GetHeader("X-Admin-Request") == "true" {
		// Admin requests require additional fields
		// This would modify the rules dynamically
	}
	return nil
}

// Example of policy-based authorization
type AdminUserRequest struct {
	*httpInternal.PolicyBasedFormRequest
}

func NewAdminUserRequest() *AdminUserRequest {
	// In a real application, you would pass an actual policy instance
	return &AdminUserRequest{
		PolicyBasedFormRequest: httpInternal.NewPolicyBasedFormRequest(
			nil,          // policy instance
			"CreateUser", // policy method
			nil,          // resource
		),
	}
}

func (r *AdminUserRequest) Rules() map[string][]string {
	return map[string][]string{
		"name":        {"required", "string"},
		"email":       {"required", "email"},
		"permissions": {"required", "array"},
	}
}

// Example of file upload form request
type UserAvatarRequest struct {
	*httpInternal.FileUploadFormRequest
}

func NewUserAvatarRequest() *UserAvatarRequest {
	return &UserAvatarRequest{
		FileUploadFormRequest: httpInternal.NewFileUploadFormRequest(
			2*1024*1024, // 2MB max file size
			[]string{"image/jpeg", "image/png", "image/gif"}, // allowed MIME types
		),
	}
}

func (r *UserAvatarRequest) Rules() map[string][]string {
	return map[string][]string{
		"avatar":  {"required", "file", "image", "max:2048"},
		"user_id": {"required", "string"},
	}
}

// GetUsersWithAdvancedResources demonstrates advanced resource collections
func (c *UserControllerExample) GetUsersWithAdvancedResources(ctx *gin.Context) {
	// Mock user data
	users := []map[string]interface{}{
		{
			"id":         "01H5ZZZZZZZZZZZZZZZZZZZA",
			"first_name": "John",
			"last_name":  "Doe",
			"email":      "john@example.com",
			"avatar":     "john.jpg",
			"is_active":  true,
			"created_at": "2023-01-01T00:00:00Z",
			"updated_at": "2023-01-01T00:00:00Z",
		},
		{
			"id":         "01H5ZZZZZZZZZZZZZZZZZZB",
			"first_name": "Jane",
			"last_name":  "Smith",
			"email":      "jane@example.com",
			"avatar":     nil,
			"is_active":  true,
			"created_at": "2023-01-01T00:00:00Z",
			"updated_at": "2023-01-01T00:00:00Z",
		},
	}

	// Create advanced collection with statistics
	collection := userResources.CreateUserCollectionWithStats(users)
	if userCollection, ok := collection.(*userResources.UserCollection); ok {
		userCollection.WithMeta(map[string]interface{}{
			"api_version":  "1.0",
			"generated_at": "2023-01-01T00:00:00Z",
		})
	}

	// Return collection response
	resources.CollectionResponse(ctx, collection, http.StatusOK)
}

// GetUserWithHiddenFields demonstrates hidden attributes
func (c *UserControllerExample) GetUserWithHiddenFields(ctx *gin.Context) {
	// Mock user data with sensitive fields
	user := map[string]interface{}{
		"id":                "01H5ZZZZZZZZZZZZZZZZZZZA",
		"first_name":        "John",
		"last_name":         "Doe",
		"email":             "john@example.com",
		"password":          "hashed_password_here",
		"remember_token":    "secret_token",
		"email_verified_at": "2023-01-01T00:00:00Z",
		"created_at":        "2023-01-01T00:00:00Z",
		"updated_at":        "2023-01-01T00:00:00Z",
	}

	// Create resource with hidden sensitive fields
	resource := userResources.CreateUserResourceWithHiddenFields(user)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithLinks demonstrates HATEOAS links
func (c *UserControllerExample) GetUserWithLinks(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":         userID,
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Create resource with HATEOAS links
	resource := userResources.CreateUserResourceWithLinks(user)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithPivot demonstrates pivot data (e.g., from many-to-many relationship)
func (c *UserControllerExample) GetUserWithPivot(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":         userID,
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Mock pivot data (e.g., from user_roles table)
	pivotData := map[string]interface{}{
		"assigned_at": "2023-01-01T00:00:00Z",
		"assigned_by": "01H5ZZZZZZZZZZZZZZZZZZADMIN",
		"role_level":  "admin",
	}

	// Create resource with pivot data
	resource := userResources.CreateUserResourceWithPivot(user, pivotData)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithComputedAttributes demonstrates computed attributes
func (c *UserControllerExample) GetUserWithComputedAttributes(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":         userID,
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Create resource with computed attributes
	resource := userResources.CreateUserResourceWithState(user)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithRelationships demonstrates resource with relationships
func (c *UserControllerExample) GetUserWithRelationships(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":         userID,
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Create resource with relationships
	resource := userResources.CreateUserResourceWithRelations(user)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithConditionalAttributes demonstrates conditional attributes
func (c *UserControllerExample) GetUserWithConditionalAttributes(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":                "01H5ZZZZZZZZZZZZZZZZZZZA",
		"first_name":        "John",
		"last_name":         "Doe",
		"email":             "john@example.com",
		"email_verified_at": "2023-01-01T00:00:00Z",
		"last_login_at":     "2023-01-01T12:00:00Z",
		"login_count":       15,
		"created_at":        "2023-01-01T00:00:00Z",
		"updated_at":        "2023-01-01T00:00:00Z",
	}

	// Create resource with conditional attributes
	resource := resources.NewResource(user)

	// Add conditional attributes
	resource.When("admin_info", func(ctx *gin.Context) bool {
		// Check if current user is admin
		return c.isAdmin(ctx)
	})

	resource.WhenLoaded("profile", user) // Show profile when loaded

	// Add computed attributes conditionally
	resource.Merge(func(ctx *gin.Context) map[string]interface{} {
		result := make(map[string]interface{})

		// Add admin-only fields
		if c.isAdmin(ctx) {
			result["internal_notes"] = "Admin can see this"
			result["risk_score"] = 0.1
		}

		// Add user-specific fields
		if c.isOwnerOrAdmin(ctx, userID) {
			result["private_email"] = "private@example.com"
			result["phone_number"] = "+1234567890"
		}

		return result
	})

	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// GetUserWithInheritance demonstrates resource inheritance
func (c *UserControllerExample) GetUserWithInheritance(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Mock user data
	user := map[string]interface{}{
		"id":         userID,
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Create base resource
	baseResource := resources.NewResource(map[string]interface{}{
		"api_version": "1.0",
		"server_time": "2023-01-01T00:00:00Z",
		"environment": "production",
	})

	// Create resource that inherits from base
	resource := resources.NewResourceWithInheritance(user, baseResource)
	resources.ResourceResponse(ctx, resource, http.StatusOK)
}

// AutoResourceExample demonstrates automatic resource wrapping
func (c *UserControllerExample) AutoResourceExample(ctx *gin.Context) {
	// Mock user data
	user := map[string]interface{}{
		"id":         "01H5ZZZZZZZZZZZZZZZZZZZA",
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
		"created_at": "2023-01-01T00:00:00Z",
		"updated_at": "2023-01-01T00:00:00Z",
	}

	// Use automatic resource response (will use registered resource)
	resources.AutoResourceResponse(ctx, user, http.StatusOK)
}

// Helper methods for demonstration

// isAdmin checks if current user is admin
func (c *UserControllerExample) isAdmin(ctx *gin.Context) bool {
	// This would check user permissions
	return true // Mock implementation
}

// isOwnerOrAdmin checks if current user is the owner or admin
func (c *UserControllerExample) isOwnerOrAdmin(ctx *gin.Context, userID string) bool {
	// This would check if user is the owner or admin
	return true // Mock implementation
}

// RegisterAdvancedRoutes registers the advanced API resource routes
func (c *UserControllerExample) RegisterAdvancedRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")

	// Advanced resource routes
	api.GET("/users/advanced", c.GetUsersWithAdvancedResources)
	api.GET("/users/:id/hidden", c.GetUserWithHiddenFields)
	api.GET("/users/:id/links", c.GetUserWithLinks)
	api.GET("/users/:id/pivot", c.GetUserWithPivot)
	api.GET("/users/:id/computed", c.GetUserWithComputedAttributes)
	api.GET("/users/:id/relationships", c.GetUserWithRelationships)
	api.GET("/users/:id/conditional", c.GetUserWithConditionalAttributes)
	api.GET("/users/:id/inheritance", c.GetUserWithInheritance)

	// Auto resource route with middleware
	api.GET("/users/:id/auto", resources.ResourceMiddleware("user"), c.AutoResourceExample)
}
