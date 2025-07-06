package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// UserController handles HTTP requests
type UserController struct {
	// Add dependencies here
}

// NewUserController creates a new UserController instance
func NewUserController() *UserController {
	return &UserController{}
}

// Index returns a list of resources
func (c *UserController) Index(ctx *gin.Context) {
	helpers.Success(ctx, gin.H{"message": "UserController index"})
}

// Show returns a specific resource
func (c *UserController) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	helpers.Success(ctx, gin.H{"id": id, "message": "UserController show"})
}

// Store creates a new resource
func (c *UserController) Store(ctx *gin.Context) {
	helpers.Created(ctx, gin.H{"message": "UserController created"})
}

// Update updates an existing resource
func (c *UserController) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	helpers.Updated(ctx, gin.H{"id": id, "message": "UserController updated"})
}

// Destroy deletes a resource
func (c *UserController) Destroy(ctx *gin.Context) {
	_ = ctx.Param("id") // TODO: Implement actual deletion logic
	helpers.Deleted(ctx)
}
