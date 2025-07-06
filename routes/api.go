package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterAPIRoutes registers all API routes
func RegisterAPIRoutes(r *router.Router) {
	// API v1 routes
	api := r.Group("/api/v1")

	// Basic health check for API
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": "v1",
			"message": "GoLaravel API is running",
		})
	})

	// Note: Specific route registration (auth, tenant, etc.) should be done
	// in the application bootstrap where controllers and services are available
	// This file provides the basic API structure
}
