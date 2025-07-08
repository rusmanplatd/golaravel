package providers

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/internal/container"
)

// ViewServiceProvider provides view-related services
type ViewServiceProvider struct {
	container *container.Container
}

// NewViewServiceProvider creates a new view service provider
func NewViewServiceProvider(container *container.Container) *ViewServiceProvider {
	return &ViewServiceProvider{
		container: container,
	}
}

// Register registers services
func (p *ViewServiceProvider) Register() error {
	// Services are already registered by the main template service provider
	return nil
}

// Boot boots the service provider
func (p *ViewServiceProvider) Boot() error {
	// Register view composers
	p.registerViewComposers()

	// Register view creators
	p.registerViewCreators()

	// Register custom directives
	p.registerCustomDirectives()

	// Share global data
	p.shareGlobalData()

	return nil
}

// registerViewComposers registers view composers
func (p *ViewServiceProvider) registerViewComposers() {
	// Navigation composer for all views
	facades.Composer([]string{"*"}, func(data map[string]interface{}) map[string]interface{} {
		// Add navigation data
		data["navigation"] = map[string]interface{}{
			"main": []map[string]string{
				{"name": "Home", "url": "/"},
				{"name": "About", "url": "/about"},
				{"name": "Contact", "url": "/contact"},
			},
		}
		return data
	})

	// User profile composer for user-related views
	facades.Composer([]string{"user.*", "profile.*"}, func(data map[string]interface{}) map[string]interface{} {
		// Add user-specific data
		if user, exists := data["user"]; exists {
			data["userProfile"] = map[string]interface{}{
				"user":          user,
				"notifications": p.getUserNotifications(user),
				"preferences":   p.getUserPreferences(user),
			}
		}
		return data
	})

	// Dashboard composer
	facades.Composer([]string{"dashboard"}, func(data map[string]interface{}) map[string]interface{} {
		data["dashboardStats"] = map[string]interface{}{
			"totalUsers":  p.getTotalUsers(),
			"totalPosts":  p.getTotalPosts(),
			"totalViews":  p.getTotalViews(),
			"lastUpdated": time.Now().Format("2006-01-02 15:04:05"),
		}
		return data
	})

	// Sidebar composer for admin views
	facades.Composer([]string{"admin.*"}, func(data map[string]interface{}) map[string]interface{} {
		data["adminSidebar"] = map[string]interface{}{
			"menu": []map[string]string{
				{"name": "Dashboard", "url": "/admin", "icon": "dashboard"},
				{"name": "Users", "url": "/admin/users", "icon": "users"},
				{"name": "Posts", "url": "/admin/posts", "icon": "posts"},
				{"name": "Settings", "url": "/admin/settings", "icon": "settings"},
			},
		}
		return data
	})
}

// registerViewCreators registers view creators
func (p *ViewServiceProvider) registerViewCreators() {
	// Layout creator - runs before any view is rendered
	facades.Creator([]string{"layouts.*"}, func(data map[string]interface{}) map[string]interface{} {
		// Add layout-specific data
		data["appName"] = "GoLaravel"
		data["appVersion"] = "1.0.0"
		data["currentYear"] = time.Now().Year()
		return data
	})

	// Form creator - adds CSRF token and old input data
	facades.Creator([]string{"forms.*", "*form*"}, func(data map[string]interface{}) map[string]interface{} {
		// Add form-specific data
		data["csrfToken"] = p.generateCSRFToken()
		data["oldInput"] = p.getOldInputData()
		data["validationErrors"] = p.getValidationErrors()
		return data
	})

	// Email template creator
	facades.Creator([]string{"emails.*"}, func(data map[string]interface{}) map[string]interface{} {
		data["emailConfig"] = map[string]interface{}{
			"appName":    "GoLaravel",
			"appUrl":     "https://golaravel.com",
			"supportUrl": "https://golaravel.com/support",
			"logoUrl":    "https://golaravel.com/logo.png",
		}
		return data
	})
}

// registerCustomDirectives would register custom directives for template engines
// HTML templates use functions instead of directives - functionality moved to template functions
func (p *ViewServiceProvider) registerCustomDirectives() {
	// HTML templates don't support custom directives like Blade templates
	// Custom functionality is provided through template functions instead
	// See shareGlobalData() and template function registration for similar functionality
}

// shareGlobalData shares global data across all views
func (p *ViewServiceProvider) shareGlobalData() {
	// Share app configuration
	facades.ShareMany(map[string]interface{}{
		"appName":        "GoLaravel",
		"appVersion":     "1.0.0",
		"appEnvironment": "development",
		"appDebug":       true,
		"appUrl":         "http://localhost:8080",
		"appTimezone":    "UTC",
	})

	// Share common URLs
	facades.Share("urls", map[string]interface{}{
		"home":    "/",
		"login":   "/login",
		"logout":  "/logout",
		"profile": "/profile",
		"api":     "/api",
	})

	// Share asset information
	facades.Share("assets", map[string]interface{}{
		"version": "1.0.0",
		"css":     "/assets/css",
		"js":      "/assets/js",
		"images":  "/assets/images",
	})

	// Share social media links
	facades.Share("social", map[string]interface{}{
		"twitter":  "https://twitter.com/golaravel",
		"github":   "https://github.com/golaravel",
		"linkedin": "https://linkedin.com/company/golaravel",
	})
}

// Helper methods for composers

func (p *ViewServiceProvider) getUserNotifications(user interface{}) []map[string]interface{} {
	// Mock implementation - in real app, this would fetch from database
	return []map[string]interface{}{
		{
			"id":      1,
			"title":   "Welcome to GoLaravel!",
			"message": "Thank you for joining our platform.",
			"read":    false,
			"created": time.Now().Add(-24 * time.Hour),
		},
		{
			"id":      2,
			"title":   "Profile Update",
			"message": "Your profile has been updated successfully.",
			"read":    true,
			"created": time.Now().Add(-48 * time.Hour),
		},
	}
}

func (p *ViewServiceProvider) getUserPreferences(user interface{}) map[string]interface{} {
	// Mock implementation
	return map[string]interface{}{
		"theme":         "light",
		"language":      "en",
		"timezone":      "UTC",
		"notifications": true,
		"newsletter":    false,
	}
}

func (p *ViewServiceProvider) getTotalUsers() int {
	// Mock implementation
	return 1250
}

func (p *ViewServiceProvider) getTotalPosts() int {
	// Mock implementation
	return 3420
}

func (p *ViewServiceProvider) getTotalViews() int {
	// Mock implementation
	return 45680
}

func (p *ViewServiceProvider) generateCSRFToken() string {
	// Mock implementation - in real app, this would generate actual CSRF token
	return "csrf-token-123456"
}

func (p *ViewServiceProvider) getOldInputData() map[string]interface{} {
	// Mock implementation - in real app, this would get from session
	return map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}
}

func (p *ViewServiceProvider) getValidationErrors() map[string][]string {
	// Mock implementation - in real app, this would get from session
	return map[string][]string{
		"email": {"The email field is required."},
		"name":  {"The name field must be at least 2 characters."},
	}
}

// GetName returns the service provider name
func (p *ViewServiceProvider) GetName() string {
	return "ViewServiceProvider"
}

// GetPriority returns the service provider priority
func (p *ViewServiceProvider) GetPriority() int {
	return 100
}
