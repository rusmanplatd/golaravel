package web

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
)

// CSRFRoutes registers CSRF-related routes
func CSRFRoutes(router *gin.Engine) {
	// CSRF token endpoint for AJAX requests
	router.GET("/csrf-token", func(c *gin.Context) {
		token := facades.CSRFToken(c)
		if token == "" {
			// Generate new token if none exists
			token = middleware.RegenerateCSRFToken(c)
		}

		c.JSON(200, gin.H{
			"csrf_token": token,
			"success":    true,
		})
	})

	// CSRF refresh endpoint
	router.POST("/csrf-refresh", func(c *gin.Context) {
		token := middleware.RegenerateCSRFToken(c)

		c.JSON(200, gin.H{
			"csrf_token": token,
			"success":    true,
			"message":    "CSRF token refreshed successfully",
		})
	})

	// CSRF validation endpoint (for testing)
	router.POST("/csrf-validate", func(c *gin.Context) {
		token := c.PostForm("_token")
		if token == "" {
			token = c.GetHeader("X-CSRF-Token")
		}

		isValid := middleware.VerifyCSRFToken(c, token)

		c.JSON(200, gin.H{
			"valid":   isValid,
			"success": true,
		})
	})
}
