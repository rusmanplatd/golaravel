package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterExampleRoutes demonstrates Laravel-like routing features
func RegisterExampleRoutes(r *router.Router) {
	// Basic named route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to GoLaravel!"})
	}).Name("home")

	// Route with middleware
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "This is a protected route"})
	}).Middleware("auth").Name("protected")

	// Route with multiple middleware
	r.GET("/admin", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Admin area"})
	}).Middleware("auth", "role:admin").Name("admin.dashboard")

	// Web routes group with middleware
	web := r.Group("/web").MiddlewareGroup("web").Name("web")
	{
		web.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Web dashboard"})
		}).Name("dashboard")

		web.GET("/profile", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "User profile"})
		}).Name("profile")

		// Nested group
		settings := web.Group("/settings").Name("settings")
		{
			settings.GET("/", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Settings index"})
			}).Name("index")

			settings.GET("/account", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Account settings"})
			}).Name("account")
		}
	}

	// API routes group with middleware
	api := r.Group("/api/v1").MiddlewareGroup("api").Name("api.v1")
	{
		// Public API routes
		api.GET("/status", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "version": "1.0.0"})
		}).Name("status")

		// Protected API routes
		protected := api.Group("/protected").Middleware("auth")
		{
			protected.GET("/user", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Current user data"})
			}).Name("user")

			protected.GET("/posts", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "User posts"})
			}).Name("posts")
		}

		// Admin API routes
		admin := api.Group("/admin").Middleware("auth", "role:admin").Name("admin")
		{
			admin.GET("/users", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "All users"})
			}).Name("users")

			admin.GET("/stats", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "System statistics"})
			}).Name("stats")
		}
	}

	// RESTful resource routes
	r.Resource("users", nil) // Creates users.index, users.create, users.store, etc.
	r.Resource("posts", nil) // Creates posts.index, posts.create, posts.store, etc.

	// Resource routes within a group
	api.Resource("articles", nil) // Creates api.v1.articles.index, etc.

	// Route with throttling
	r.GET("/limited", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "This route is rate limited"})
	}).Middleware("throttle").Name("limited")

	// Route with CORS
	r.GET("/cors-enabled", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "CORS enabled"})
	}).Middleware("cors").Name("cors.enabled")

	// Route with custom action
	r.GET("/custom", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Custom action"})
	}).Action("ExampleController@customAction").Name("custom")

	// Multiple HTTP methods on same route
	multiMethodRoutes := r.Any("/multi-method", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "This route accepts all HTTP methods",
			"method":  c.Request.Method,
		})
	})
	// Name the first route (GET) as the primary route
	if len(multiMethodRoutes) > 0 {
		multiMethodRoutes[0].Name("multi.method")
	}

	// Route with parameters
	r.GET("/users/:id", func(c *gin.Context) {
		userID := c.Param("id")
		c.JSON(200, gin.H{
			"message": "User details",
			"user_id": userID,
		})
	}).Name("users.show")

	// Route with optional parameters and query strings
	r.GET("/search", func(c *gin.Context) {
		query := c.Query("q")
		limit := c.DefaultQuery("limit", "10")
		offset := c.DefaultQuery("offset", "0")

		c.JSON(200, gin.H{
			"message": "Search results",
			"query":   query,
			"limit":   limit,
			"offset":  offset,
		})
	}).Name("search")

	// File upload route
	r.POST("/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
			return
		}

		c.JSON(200, gin.H{
			"message":  "File uploaded successfully",
			"filename": file.Filename,
			"size":     file.Size,
		})
	}).Middleware("auth").Name("upload")

	// JSON API route
	r.POST("/api/data", func(c *gin.Context) {
		var data map[string]interface{}
		if err := c.ShouldBindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data received",
			"data":    data,
		})
	}).Middleware("cors").Name("api.data")
}

// ExampleController demonstrates controller-like structure
type ExampleController struct{}

// Index handles GET /example
func (ctrl *ExampleController) Index(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Example index"})
}

// Show handles GET /example/:id
func (ctrl *ExampleController) Show(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"message": "Example show", "id": id})
}

// Create handles GET /example/create
func (ctrl *ExampleController) Create(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Example create form"})
}

// Store handles POST /example
func (ctrl *ExampleController) Store(c *gin.Context) {
	c.JSON(201, gin.H{"message": "Example stored"})
}

// Edit handles GET /example/:id/edit
func (ctrl *ExampleController) Edit(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"message": "Example edit form", "id": id})
}

// Update handles PUT/PATCH /example/:id
func (ctrl *ExampleController) Update(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"message": "Example updated", "id": id})
}

// Destroy handles DELETE /example/:id
func (ctrl *ExampleController) Destroy(c *gin.Context) {
	id := c.Param("id")
	c.JSON(204, gin.H{"message": "Example deleted", "id": id})
}

// CustomAction demonstrates custom controller action
func (ctrl *ExampleController) CustomAction(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Custom controller action"})
}
