package oauth

import (
	"errors"
	"strings"
)

// ScopeDefinition represents a detailed OAuth2 scope definition
type ScopeDefinition struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	IsDefault   bool     `json:"is_default"`
	IsAdmin     bool     `json:"is_admin"`
	Icon        string   `json:"icon"`
	Permissions []string `json:"permissions"`
}

// ScopeCategory represents a category of scopes
type ScopeCategory struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// ScopesService manages OAuth2 scopes and permissions
type ScopesService struct {
	scopes     map[string]*ScopeDefinition
	categories map[string]*ScopeCategory
}

// NewScopesService creates a new scopes service with predefined scopes
func NewScopesService() *ScopesService {
	service := &ScopesService{
		scopes:     make(map[string]*ScopeDefinition),
		categories: make(map[string]*ScopeCategory),
	}

	// Initialize default categories
	service.initializeCategories()

	// Initialize default scopes
	service.initializeScopes()

	return service
}

// initializeCategories sets up default scope categories
func (s *ScopesService) initializeCategories() {
	categories := []*ScopeCategory{
		{
			Name:        "profile",
			DisplayName: "Profile Information",
			Description: "Access to your basic profile information",
			Icon:        "user",
		},
		{
			Name:        "data",
			DisplayName: "Data Access",
			Description: "Read and write access to your data",
			Icon:        "database",
		},
		{
			Name:        "admin",
			DisplayName: "Administrative",
			Description: "Administrative and management functions",
			Icon:        "shield",
		},
		{
			Name:        "system",
			DisplayName: "System",
			Description: "System-level operations and maintenance",
			Icon:        "settings",
		},
	}

	for _, category := range categories {
		s.categories[category.Name] = category
	}
}

// initializeScopes sets up default OAuth2 scopes with detailed permissions
func (s *ScopesService) initializeScopes() {
	scopes := []*ScopeDefinition{
		// Profile scopes
		{
			Name:        "profile",
			DisplayName: "Basic Profile",
			Description: "View your basic profile information (name, email)",
			Category:    "profile",
			IsDefault:   true,
			IsAdmin:     false,
			Icon:        "user",
			Permissions: []string{
				"profile.read",
				"email.read",
			},
		},
		{
			Name:        "profile.write",
			DisplayName: "Edit Profile",
			Description: "Update your profile information",
			Category:    "profile",
			IsDefault:   false,
			IsAdmin:     false,
			Icon:        "edit",
			Permissions: []string{
				"profile.read",
				"profile.write",
				"email.read",
			},
		},
		{
			Name:        "profile.avatar",
			DisplayName: "Profile Picture",
			Description: "Access and update your profile picture",
			Category:    "profile",
			IsDefault:   false,
			IsAdmin:     false,
			Icon:        "image",
			Permissions: []string{
				"profile.avatar.read",
				"profile.avatar.write",
			},
		},

		// Data access scopes
		{
			Name:        "read",
			DisplayName: "Read Access",
			Description: "Read your data and content",
			Category:    "data",
			IsDefault:   true,
			IsAdmin:     false,
			Icon:        "eye",
			Permissions: []string{
				"data.read",
				"files.read",
				"notifications.read",
			},
		},
		{
			Name:        "write",
			DisplayName: "Write Access",
			Description: "Create and modify your data",
			Category:    "data",
			IsDefault:   false,
			IsAdmin:     false,
			Icon:        "edit",
			Permissions: []string{
				"data.read",
				"data.write",
				"files.read",
				"files.write",
				"notifications.read",
				"notifications.write",
			},
		},
		{
			Name:        "files",
			DisplayName: "File Management",
			Description: "Upload, download, and manage your files",
			Category:    "data",
			IsDefault:   false,
			IsAdmin:     false,
			Icon:        "folder",
			Permissions: []string{
				"files.read",
				"files.write",
				"files.delete",
				"files.upload",
				"files.download",
			},
		},
		{
			Name:        "notifications",
			DisplayName: "Notifications",
			Description: "Send and manage your notifications",
			Category:    "data",
			IsDefault:   false,
			IsAdmin:     false,
			Icon:        "bell",
			Permissions: []string{
				"notifications.read",
				"notifications.write",
				"notifications.send",
			},
		},

		// Administrative scopes
		{
			Name:        "admin",
			DisplayName: "Full Administrative Access",
			Description: "Complete access to all features and data",
			Category:    "admin",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "shield",
			Permissions: []string{
				"admin.users",
				"admin.roles",
				"admin.permissions",
				"admin.settings",
				"admin.logs",
				"admin.system",
			},
		},
		{
			Name:        "admin.users",
			DisplayName: "User Management",
			Description: "Manage user accounts and profiles",
			Category:    "admin",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "users",
			Permissions: []string{
				"admin.users.read",
				"admin.users.write",
				"admin.users.delete",
				"admin.users.impersonate",
			},
		},
		{
			Name:        "admin.roles",
			DisplayName: "Role Management",
			Description: "Manage roles and permissions",
			Category:    "admin",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "key",
			Permissions: []string{
				"admin.roles.read",
				"admin.roles.write",
				"admin.roles.delete",
				"admin.permissions.read",
				"admin.permissions.write",
			},
		},
		{
			Name:        "admin.settings",
			DisplayName: "System Settings",
			Description: "Manage application settings and configuration",
			Category:    "admin",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "settings",
			Permissions: []string{
				"admin.settings.read",
				"admin.settings.write",
				"admin.config.read",
				"admin.config.write",
			},
		},

		// System scopes
		{
			Name:        "system.logs",
			DisplayName: "System Logs",
			Description: "Access system logs and monitoring data",
			Category:    "system",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "file-text",
			Permissions: []string{
				"system.logs.read",
				"system.monitoring.read",
				"system.health.read",
			},
		},
		{
			Name:        "system.maintenance",
			DisplayName: "System Maintenance",
			Description: "Perform system maintenance operations",
			Category:    "system",
			IsDefault:   false,
			IsAdmin:     true,
			Icon:        "tool",
			Permissions: []string{
				"system.maintenance.execute",
				"system.cache.clear",
				"system.migrations.run",
				"system.backup.create",
			},
		},
	}

	for _, scope := range scopes {
		s.scopes[scope.Name] = scope
	}
}

// GetScope returns a scope definition by name
func (s *ScopesService) GetScope(name string) (*ScopeDefinition, error) {
	scope, exists := s.scopes[name]
	if !exists {
		return nil, errors.New("scope not found")
	}
	return scope, nil
}

// GetScopes returns multiple scope definitions by names
func (s *ScopesService) GetScopes(names []string) ([]*ScopeDefinition, error) {
	var scopes []*ScopeDefinition
	var missing []string

	for _, name := range names {
		if scope, exists := s.scopes[name]; exists {
			scopes = append(scopes, scope)
		} else {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return scopes, errors.New("scopes not found: " + strings.Join(missing, ", "))
	}

	return scopes, nil
}

// GetAllScopes returns all available scope definitions
func (s *ScopesService) GetAllScopes() []*ScopeDefinition {
	var scopes []*ScopeDefinition
	for _, scope := range s.scopes {
		scopes = append(scopes, scope)
	}
	return scopes
}

// GetDefaultScopes returns all default scopes
func (s *ScopesService) GetDefaultScopes() []*ScopeDefinition {
	var scopes []*ScopeDefinition
	for _, scope := range s.scopes {
		if scope.IsDefault {
			scopes = append(scopes, scope)
		}
	}
	return scopes
}

// GetScopesByCategory returns scopes filtered by category
func (s *ScopesService) GetScopesByCategory(category string) []*ScopeDefinition {
	var scopes []*ScopeDefinition
	for _, scope := range s.scopes {
		if scope.Category == category {
			scopes = append(scopes, scope)
		}
	}
	return scopes
}

// GetCategories returns all scope categories
func (s *ScopesService) GetCategories() []*ScopeCategory {
	var categories []*ScopeCategory
	for _, category := range s.categories {
		categories = append(categories, category)
	}
	return categories
}

// ValidateScopes validates if all requested scopes are valid
func (s *ScopesService) ValidateScopes(requestedScopes []string) error {
	var invalid []string

	for _, scopeName := range requestedScopes {
		if _, exists := s.scopes[scopeName]; !exists {
			invalid = append(invalid, scopeName)
		}
	}

	if len(invalid) > 0 {
		return errors.New("invalid scopes: " + strings.Join(invalid, ", "))
	}

	return nil
}

// GetPermissions returns all permissions for the given scopes
func (s *ScopesService) GetPermissions(scopeNames []string) ([]string, error) {
	var allPermissions []string
	permissionMap := make(map[string]bool)

	for _, scopeName := range scopeNames {
		scope, exists := s.scopes[scopeName]
		if !exists {
			return nil, errors.New("scope not found: " + scopeName)
		}

		for _, permission := range scope.Permissions {
			if !permissionMap[permission] {
				permissionMap[permission] = true
				allPermissions = append(allPermissions, permission)
			}
		}
	}

	return allPermissions, nil
}

// HasPermission checks if the given scopes include a specific permission
func (s *ScopesService) HasPermission(scopeNames []string, permission string) bool {
	permissions, err := s.GetPermissions(scopeNames)
	if err != nil {
		return false
	}

	for _, p := range permissions {
		if p == permission || strings.HasSuffix(p, "*") && strings.HasPrefix(permission, strings.TrimSuffix(p, "*")) {
			return true
		}
	}

	return false
}

// AddScope adds a new custom scope
func (s *ScopesService) AddScope(scope *ScopeDefinition) error {
	if scope.Name == "" {
		return errors.New("scope name is required")
	}

	if _, exists := s.scopes[scope.Name]; exists {
		return errors.New("scope already exists")
	}

	s.scopes[scope.Name] = scope
	return nil
}

// UpdateScope updates an existing scope
func (s *ScopesService) UpdateScope(name string, scope *ScopeDefinition) error {
	if _, exists := s.scopes[name]; !exists {
		return errors.New("scope not found")
	}

	scope.Name = name // Ensure name consistency
	s.scopes[name] = scope
	return nil
}

// RemoveScope removes a scope
func (s *ScopesService) RemoveScope(name string) error {
	if _, exists := s.scopes[name]; !exists {
		return errors.New("scope not found")
	}

	delete(s.scopes, name)
	return nil
}

// GetScopeNames returns a list of all scope names
func (s *ScopesService) GetScopeNames() []string {
	var names []string
	for name := range s.scopes {
		names = append(names, name)
	}
	return names
}
