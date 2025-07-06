package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// UserController handles HTTP requests for users
type UserController struct {
	userService services.UserServiceInterface
}

// NewUserController creates a new UserController instance
func NewUserController(userService services.UserServiceInterface) *UserController {
	return &UserController{
		userService: userService,
	}
}

// Index returns a list of users with pagination
func (c *UserController) Index(ctx *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get users from service
	result, err := c.userService.GetUsersWithPagination(page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch users")
		return
	}

	helpers.Success(ctx, gin.H{
		"users": result.Data,
		"pagination": gin.H{
			"total":        result.Total,
			"per_page":     result.PerPage,
			"current_page": result.CurrentPage,
			"last_page":    result.LastPage,
			"from":         result.From,
			"to":           result.To,
		},
	})
}

// Show returns a specific user
func (c *UserController) Show(ctx *gin.Context) {
	id := ctx.Param("id")

	user, err := c.userService.GetUserByID(id)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	helpers.Success(ctx, gin.H{"user": user})
}

// Store creates a new user
func (c *UserController) Store(ctx *gin.Context) {
	var req services.RegisterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	// Create user through service
	createdUser, err := c.userService.Register(&req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Created(ctx, gin.H{"user": createdUser})
}

// Update updates an existing user
func (c *UserController) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	var req services.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	// Update user through service
	updatedUser, err := c.userService.UpdateUser(id, &req)
	if err != nil {
		if err.Error() == "user not found" {
			helpers.NotFound(ctx, "User not found")
			return
		}
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Updated(ctx, gin.H{"user": updatedUser})
}

// Destroy deletes a user (deactivate)
func (c *UserController) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")

	// Check if user exists
	_, err := c.userService.GetUserByID(id)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	// Deactivate user through service
	err = c.userService.DeactivateUser(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to deactivate user")
		return
	}

	helpers.Deleted(ctx)
}

// Activate activates a deactivated user
func (c *UserController) Activate(ctx *gin.Context) {
	id := ctx.Param("id")

	err := c.userService.ActivateUser(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to activate user")
		return
	}

	helpers.Success(ctx, gin.H{"message": "User activated successfully"})
}

// ChangePassword changes a user's password
func (c *UserController) ChangePassword(ctx *gin.Context) {
	id := ctx.Param("id")

	var req services.ChangePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.ChangePassword(id, &req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Password changed successfully"})
}

// GetUserRoles returns a user's roles
func (c *UserController) GetUserRoles(ctx *gin.Context) {
	id := ctx.Param("id")

	roles, err := c.userService.GetUserRoles(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user roles")
		return
	}

	helpers.Success(ctx, gin.H{"roles": roles})
}

// AssignRole assigns a role to a user
func (c *UserController) AssignRole(ctx *gin.Context) {
	userID := ctx.Param("id")
	roleID := ctx.Param("roleId")

	err := c.userService.AssignRole(userID, roleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role assigned successfully"})
}

// RemoveRole removes a role from a user
func (c *UserController) RemoveRole(ctx *gin.Context) {
	userID := ctx.Param("id")
	roleID := ctx.Param("roleId")

	err := c.userService.RemoveRole(userID, roleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role removed successfully"})
}
