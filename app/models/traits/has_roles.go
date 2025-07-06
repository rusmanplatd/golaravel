package traits

import (
	"strings"
)

// HasRoles trait provides role and permission functionality
type HasRoles struct {
	// This trait can be embedded in models that need role/permission functionality
}

// MatchesWildcard checks if a wildcard permission matches a specific permission
func MatchesWildcard(wildcard, permission string) bool {
	if wildcard == "*" {
		return true
	}

	// Handle patterns like "users.*"
	if strings.HasSuffix(wildcard, ".*") {
		prefix := strings.TrimSuffix(wildcard, ".*")
		return strings.HasPrefix(permission, prefix+".") && len(permission) > len(prefix)+1
	}

	// Handle patterns like "users.view.*"
	if strings.HasSuffix(wildcard, "*") {
		prefix := strings.TrimSuffix(wildcard, "*")
		return strings.HasPrefix(permission, prefix)
	}

	return false
}

// NormalizePermissionName normalizes permission names for consistency
func NormalizePermissionName(permission string) string {
	return strings.ToLower(strings.TrimSpace(permission))
}

// NormalizeRoleName normalizes role names for consistency
func NormalizeRoleName(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

// ParseGuardName extracts guard name from permission/role name if present
func ParseGuardName(name string) (string, string) {
	parts := strings.Split(name, "@")
	if len(parts) == 2 {
		return parts[0], parts[1] // name, guard
	}
	return name, "web" // default guard
}

// FormatWithGuard formats a name with guard if guard is not default
func FormatWithGuard(name, guard string) string {
	if guard == "web" || guard == "" {
		return name
	}
	return name + "@" + guard
}

// ValidatePermissionName validates if a permission name is valid
func ValidatePermissionName(name string) bool {
	if name == "" {
		return false
	}

	// Check for valid characters (alphanumeric, dots, hyphens, underscores)
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '.' || char == '-' || char == '_' || char == '*') {
			return false
		}
	}

	return true
}

// ValidateRoleName validates if a role name is valid
func ValidateRoleName(name string) bool {
	if name == "" {
		return false
	}

	// Check for valid characters (alphanumeric, hyphens, underscores)
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_') {
			return false
		}
	}

	return true
}

// GetPermissionGroups extracts permission groups from a list of permissions
func GetPermissionGroups(permissions []string) map[string][]string {
	groups := make(map[string][]string)

	for _, permission := range permissions {
		parts := strings.Split(permission, ".")
		if len(parts) >= 2 {
			group := parts[0]
			if groups[group] == nil {
				groups[group] = []string{}
			}
			groups[group] = append(groups[group], permission)
		} else {
			// Handle permissions without groups
			if groups["other"] == nil {
				groups["other"] = []string{}
			}
			groups["other"] = append(groups["other"], permission)
		}
	}

	return groups
}

// SortPermissionsByGroup sorts permissions by their groups
func SortPermissionsByGroup(permissions []string) []string {
	groups := GetPermissionGroups(permissions)

	var sorted []string

	// Define common group order
	groupOrder := []string{"users", "roles", "permissions", "tenants", "settings", "dashboard", "api", "files", "reports", "audit", "other"}

	for _, group := range groupOrder {
		if perms, exists := groups[group]; exists {
			sorted = append(sorted, perms...)
		}
	}

	// Add any remaining groups not in the predefined order
	for group, perms := range groups {
		found := false
		for _, orderedGroup := range groupOrder {
			if group == orderedGroup {
				found = true
				break
			}
		}
		if !found {
			sorted = append(sorted, perms...)
		}
	}

	return sorted
}
