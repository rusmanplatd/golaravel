package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterWebRoutes registers all web routes
func RegisterWebRoutes(r *router.Router) {
	// Web routes
	r.GET("/", func(c *gin.Context) {
		// Use Blade template engine
		templateData := gin.H{
			"title":           "Welcome to GoLaravel",
			"IsAuthenticated": false, // This would be set by auth middleware
			"CSRFToken":       "",    // This would be set by CSRF middleware
		}

		// Try to render with Blade engine first
		c.HTML(200, "welcome", templateData)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"message": "GoLaravel is running",
		})
	})

	// Login routes
	r.GET("/login", func(c *gin.Context) {
		templateData := gin.H{
			"title":           "Login",
			"IsAuthenticated": false,
			"CSRFToken":       "",
		}
		c.HTML(200, "auth.login", templateData)
	})

	// Add other web routes here
}
