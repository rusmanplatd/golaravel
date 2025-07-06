package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterWebRoutes registers all web routes
func RegisterWebRoutes(r *router.Router) {
	// Web routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "welcome.html", gin.H{
			"title": "Welcome to GoLaravel",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"message": "GoLaravel is running",
		})
	})

	// Add other web routes here
}
