package template

import (
	"context"
	"html/template"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/models/traits"
)

// PermissionHelpers provides template functions for role and permission checks
type PermissionHelpers struct{}

// NewPermissionHelpers creates a new instance of permission helpers
func NewPermissionHelpers() *PermissionHelpers {
	return &PermissionHelpers{}
}

// GetFunctions returns template functions for permissions
func (h *PermissionHelpers) GetFunctions() template.FuncMap {
	return template.FuncMap{
		// Role checking functions
		"hasRole":       h.HasRole,
		"hasAnyRole":    h.HasAnyRole,
		"hasAllRoles":   h.HasAllRoles,
		"hasExactRoles": h.HasExactRoles,
		"roleIf":        h.RoleIf,
		"roleUnless":    h.RoleUnless,

		// Permission checking functions
		"hasPermission":     h.HasPermission,
		"hasAnyPermission":  h.HasAnyPermission,
		"hasAllPermissions": h.HasAllPermissions,
		"permissionIf":      h.PermissionIf,
		"permissionUnless":  h.PermissionUnless,

		// User information functions
		"getUserRoles":       h.GetUserRoles,
		"getUserPermissions": h.GetUserPermissions,
		"isAuthenticated":    h.IsAuthenticated,
		"isGuest":            h.IsGuest,
		"currentUser":        h.CurrentUser,

		// Utility functions
		"can":              h.Can,
		"cannot":           h.Cannot,
		"authorize":        h.Authorize,
		"formatPermission": h.FormatPermission,
		"formatRole":       h.FormatRole,
	}
}

// getUserFromContext gets the user from template context
func (h *PermissionHelpers) getUserFromContext(ctx interface{}) *models.User {
	switch c := ctx.(type) {
	case *gin.Context:
		if userInterface, exists := c.Get("user"); exists {
			if user, ok := userInterface.(*models.User); ok {
				return user
			}
			if user, ok := userInterface.(models.User); ok {
				return &user
			}
		}
	case context.Context:
		if userInterface := c.Value("user"); userInterface != nil {
			if user, ok := userInterface.(*models.User); ok {
				return user
			}
			if user, ok := userInterface.(models.User); ok {
				return &user
			}
		}
	}
	return nil
}

// HasRole checks if the current user has a specific role
// Usage: {{if hasRole . "admin"}}...{{end}}
func (h *PermissionHelpers) HasRole(ctx interface{}, roleName string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasRole(roleName)
}

// HasAnyRole checks if the current user has any of the given roles
// Usage: {{if hasAnyRole . "admin" "manager"}}...{{end}}
func (h *PermissionHelpers) HasAnyRole(ctx interface{}, roles ...string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasAnyRole(roles...)
}

// HasAllRoles checks if the current user has all of the given roles
// Usage: {{if hasAllRoles . "admin" "manager"}}...{{end}}
func (h *PermissionHelpers) HasAllRoles(ctx interface{}, roles ...string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasAllRoles(roles...)
}

// HasExactRoles checks if the current user has exactly the given roles
// Usage: {{if hasExactRoles . "admin" "manager"}}...{{end}}
func (h *PermissionHelpers) HasExactRoles(ctx interface{}, roles ...string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasExactRoles(roles...)
}

// RoleIf returns content if user has role, otherwise returns empty string
// Usage: {{roleIf . "admin" "Admin Panel"}}
func (h *PermissionHelpers) RoleIf(ctx interface{}, roleName, content string) template.HTML {
	if h.HasRole(ctx, roleName) {
		return template.HTML(content)
	}
	return ""
}

// RoleUnless returns content if user doesn't have role
// Usage: {{roleUnless . "admin" "Access Denied"}}
func (h *PermissionHelpers) RoleUnless(ctx interface{}, roleName, content string) template.HTML {
	if !h.HasRole(ctx, roleName) {
		return template.HTML(content)
	}
	return ""
}

// HasPermission checks if the current user has a specific permission
// Usage: {{if hasPermission . "users.view"}}...{{end}}
func (h *PermissionHelpers) HasPermission(ctx interface{}, permissionName string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasPermission(permissionName)
}

// HasAnyPermission checks if the current user has any of the given permissions
// Usage: {{if hasAnyPermission . "users.view" "users.edit"}}...{{end}}
func (h *PermissionHelpers) HasAnyPermission(ctx interface{}, permissions ...string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasAnyPermission(permissions...)
}

// HasAllPermissions checks if the current user has all of the given permissions
// Usage: {{if hasAllPermissions . "users.view" "users.edit"}}...{{end}}
func (h *PermissionHelpers) HasAllPermissions(ctx interface{}, permissions ...string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}
	return user.HasAllPermissions(permissions...)
}

// PermissionIf returns content if user has permission
// Usage: {{permissionIf . "users.view" "<a href='/users'>Users</a>"}}
func (h *PermissionHelpers) PermissionIf(ctx interface{}, permissionName, content string) template.HTML {
	if h.HasPermission(ctx, permissionName) {
		return template.HTML(content)
	}
	return ""
}

// PermissionUnless returns content if user doesn't have permission
// Usage: {{permissionUnless . "users.view" "Access Denied"}}
func (h *PermissionHelpers) PermissionUnless(ctx interface{}, permissionName, content string) template.HTML {
	if !h.HasPermission(ctx, permissionName) {
		return template.HTML(content)
	}
	return ""
}

// GetUserRoles returns all role names for the current user
// Usage: {{range getUserRoles .}}{{.}}{{end}}
func (h *PermissionHelpers) GetUserRoles(ctx interface{}) []string {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return []string{}
	}
	return user.GetRoleNames()
}

// GetUserPermissions returns all permission names for the current user
// Usage: {{range getUserPermissions .}}{{.}}{{end}}
func (h *PermissionHelpers) GetUserPermissions(ctx interface{}) []string {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return []string{}
	}
	return user.GetPermissionNames()
}

// IsAuthenticated checks if there is an authenticated user
// Usage: {{if isAuthenticated .}}...{{end}}
func (h *PermissionHelpers) IsAuthenticated(ctx interface{}) bool {
	user := h.getUserFromContext(ctx)
	return user != nil
}

// IsGuest checks if there is no authenticated user
// Usage: {{if isGuest .}}...{{end}}
func (h *PermissionHelpers) IsGuest(ctx interface{}) bool {
	return !h.IsAuthenticated(ctx)
}

// CurrentUser returns the current authenticated user
// Usage: {{with currentUser .}}Hello {{.Name}}{{end}}
func (h *PermissionHelpers) CurrentUser(ctx interface{}) *models.User {
	return h.getUserFromContext(ctx)
}

// Can is an alias for HasPermission (Laravel-style)
// Usage: {{if can . "users.view"}}...{{end}}
func (h *PermissionHelpers) Can(ctx interface{}, permissionName string) bool {
	return h.HasPermission(ctx, permissionName)
}

// Cannot is the opposite of Can
// Usage: {{if cannot . "users.view"}}...{{end}}
func (h *PermissionHelpers) Cannot(ctx interface{}, permissionName string) bool {
	return !h.HasPermission(ctx, permissionName)
}

// Authorize checks permission and returns error message if not authorized
// Usage: {{authorize . "users.view" "You cannot view users"}}
func (h *PermissionHelpers) Authorize(ctx interface{}, permissionName, errorMessage string) template.HTML {
	if !h.HasPermission(ctx, permissionName) {
		return template.HTML(errorMessage)
	}
	return ""
}

// FormatPermission formats a permission name for display
// Usage: {{formatPermission "users.view"}} -> "Users View"
func (h *PermissionHelpers) FormatPermission(permissionName string) string {
	// Split by dots and capitalize each part
	parts := strings.Split(permissionName, ".")
	for i, part := range parts {
		parts[i] = strings.Title(strings.ReplaceAll(part, "-", " "))
	}
	return strings.Join(parts, " ")
}

// FormatRole formats a role name for display
// Usage: {{formatRole "super-admin"}} -> "Super Admin"
func (h *PermissionHelpers) FormatRole(roleName string) string {
	return strings.Title(strings.ReplaceAll(roleName, "-", " "))
}

// PermissionGroup represents a group of permissions
type PermissionGroup struct {
	Name        string
	Permissions []string
}

// GroupPermissions groups permissions by their prefix
// Usage: {{range groupPermissions (getUserPermissions .)}}...{{end}}
func (h *PermissionHelpers) GroupPermissions(permissions []string) []PermissionGroup {
	groups := traits.GetPermissionGroups(permissions)

	var result []PermissionGroup
	for group, perms := range groups {
		result = append(result, PermissionGroup{
			Name:        strings.Title(group),
			Permissions: perms,
		})
	}

	return result
}

// HasWildcardPermission checks if user has wildcard permission
// Usage: {{if hasWildcardPermission . "users.*"}}...{{end}}
func (h *PermissionHelpers) HasWildcardPermission(ctx interface{}, wildcardPermission string) bool {
	user := h.getUserFromContext(ctx)
	if user == nil {
		return false
	}

	// Check direct permissions
	for _, permission := range user.Permissions {
		if traits.MatchesWildcard(permission.Name, wildcardPermission) {
			return true
		}
	}

	// Check permissions via roles
	for _, role := range user.Roles {
		for _, permission := range role.Permissions {
			if traits.MatchesWildcard(permission.Name, wildcardPermission) {
				return true
			}
		}
	}

	return false
}

// PermissionMenu represents a menu item with permission check
type PermissionMenu struct {
	Title      string
	URL        string
	Permission string
	Icon       string
	Children   []PermissionMenu
}

// RenderMenu renders a menu with permission checks
// Usage: {{renderMenu . menuItems}}
func (h *PermissionHelpers) RenderMenu(ctx interface{}, menuItems []PermissionMenu) template.HTML {
	var html strings.Builder

	html.WriteString("<ul class=\"menu\">")
	for _, item := range menuItems {
		if item.Permission == "" || h.HasPermission(ctx, item.Permission) {
			html.WriteString("<li>")

			if item.Icon != "" {
				html.WriteString("<i class=\"" + item.Icon + "\"></i> ")
			}

			if item.URL != "" {
				html.WriteString("<a href=\"" + item.URL + "\">" + item.Title + "</a>")
			} else {
				html.WriteString(item.Title)
			}

			if len(item.Children) > 0 {
				childHTML := h.RenderMenu(ctx, item.Children)
				html.WriteString(string(childHTML))
			}

			html.WriteString("</li>")
		}
	}
	html.WriteString("</ul>")

	return template.HTML(html.String())
}

// ConditionalClass returns a CSS class based on permission
// Usage: class="{{conditionalClass . "users.edit" "editable" "readonly"}}"
func (h *PermissionHelpers) ConditionalClass(ctx interface{}, permission, hasClass, noClass string) string {
	if h.HasPermission(ctx, permission) {
		return hasClass
	}
	return noClass
}

// ConditionalAttr returns an HTML attribute based on permission
// Usage: {{conditionalAttr . "users.edit" "contenteditable" "true"}}
func (h *PermissionHelpers) ConditionalAttr(ctx interface{}, permission, attr, value string) template.HTMLAttr {
	if h.HasPermission(ctx, permission) {
		return template.HTMLAttr(attr + `="` + value + `"`)
	}
	return ""
}

// PermissionButton renders a button with permission check
// Usage: {{permissionButton . "users.create" "Create User" "/users/create" "btn btn-primary"}}
func (h *PermissionHelpers) PermissionButton(ctx interface{}, permission, text, url, class string) template.HTML {
	if h.HasPermission(ctx, permission) {
		return template.HTML(`<a href="` + url + `" class="` + class + `">` + text + `</a>`)
	}
	return template.HTML(`<span class="` + class + ` disabled" title="No permission">` + text + `</span>`)
}

// PermissionForm renders a form with permission check
// Usage: {{permissionForm . "users.create" "POST" "/users" "Create User Form"}}
func (h *PermissionHelpers) PermissionForm(ctx interface{}, permission, method, action, content string) template.HTML {
	if h.HasPermission(ctx, permission) {
		return template.HTML(`<form method="` + method + `" action="` + action + `">` + content + `</form>`)
	}
	return template.HTML(`<div class="form-disabled" title="No permission">` + content + `</div>`)
}
