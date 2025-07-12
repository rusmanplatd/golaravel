package models

import (
	"strings"

	"github.com/rusman-plat-d/golaravel/app/models/traits"
)

// Role represents a role in the system
type Role struct {
	BaseModel
	Name        string       `json:"name" gorm:"unique;not null" validate:"required,min=2,max=50"`
	GuardName   string       `json:"guard_name" gorm:"not null;default:'web'" validate:"required"`
	Description string       `json:"description,omitempty"`
	ParentID    *string      `json:"parent_id,omitempty" gorm:"type:char(26)"`
	Level       int          `json:"level" gorm:"default:0"`
	Path        string       `json:"path,omitempty"`
	IsActive    bool         `json:"is_active" gorm:"default:true"`
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
	Users       []User       `json:"users,omitempty" gorm:"many2many:user_roles;"`
	Parent      *Role        `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children    []Role       `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// TableName returns the table name for the Role model
func (Role) TableName() string {
	return "roles"
}

// Permission represents a permission in the system
type Permission struct {
	BaseModel
	Name        string `json:"name" gorm:"unique;not null" validate:"required,min=2,max=100"`
	GuardName   string `json:"guard_name" gorm:"not null;default:'web'" validate:"required"`
	Description string `json:"description,omitempty"`
	Roles       []Role `json:"roles,omitempty" gorm:"many2many:role_permissions;"`
	Users       []User `json:"users,omitempty" gorm:"many2many:user_permissions;"`
}

// TableName returns the table name for the Permission model
func (Permission) TableName() string {
	return "permissions"
}

// UserRole represents the many-to-many relationship between users and roles
type UserRole struct {
	UserID string  `json:"user_id" gorm:"primaryKey;type:char(26)"`
	RoleID string  `json:"role_id" gorm:"primaryKey;type:char(26)"`
	TeamID *string `json:"team_id,omitempty" gorm:"type:char(26)"`
	User   User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role   Role    `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Team   Tenant  `json:"team,omitempty" gorm:"foreignKey:TeamID"`
}

// TableName returns the table name for the UserRole model
func (UserRole) TableName() string {
	return "user_roles"
}

// UserPermission represents the many-to-many relationship between users and permissions
type UserPermission struct {
	UserID       string     `json:"user_id" gorm:"primaryKey;type:char(26)"`
	PermissionID string     `json:"permission_id" gorm:"primaryKey;type:char(26)"`
	TeamID       *string    `json:"team_id,omitempty" gorm:"type:char(26)"`
	User         User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Permission   Permission `json:"permission,omitempty" gorm:"foreignKey:PermissionID"`
	Team         Tenant     `json:"team,omitempty" gorm:"foreignKey:TeamID"`
}

// TableName returns the table name for the UserPermission model
func (UserPermission) TableName() string {
	return "user_permissions"
}

// RolePermission represents the many-to-many relationship between roles and permissions
type RolePermission struct {
	RoleID       string     `json:"role_id" gorm:"primaryKey;type:char(26)"`
	PermissionID string     `json:"permission_id" gorm:"primaryKey;type:char(26)"`
	Role         Role       `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Permission   Permission `json:"permission,omitempty" gorm:"foreignKey:PermissionID"`
}

// TableName returns the table name for the RolePermission model
func (RolePermission) TableName() string {
	return "role_permissions"
}

// HasPermission checks if the role has a specific permission
func (r *Role) HasPermission(permissionName string) bool {
	for _, permission := range r.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}
	return false
}

// HasWildcardPermission checks if the role has a wildcard permission
func (r *Role) HasWildcardPermission(permissionName string) bool {
	for _, permission := range r.Permissions {
		if traits.MatchesWildcard(permission.Name, permissionName) {
			return true
		}
	}
	return false
}

// AddPermission adds a permission to the role
func (r *Role) AddPermission(permission Permission) {
	if !r.HasPermission(permission.Name) {
		r.Permissions = append(r.Permissions, permission)
	}
}

// RemovePermission removes a permission from the role
func (r *Role) RemovePermission(permissionName string) {
	for i, permission := range r.Permissions {
		if permission.Name == permissionName {
			r.Permissions = append(r.Permissions[:i], r.Permissions[i+1:]...)
			break
		}
	}
}

// GetPermissionNames returns all permission names for the role
func (r *Role) GetPermissionNames() []string {
	names := make([]string, len(r.Permissions))
	for i, permission := range r.Permissions {
		names[i] = permission.Name
	}
	return names
}

// HasAnyPermission checks if the role has any of the given permissions
func (r *Role) HasAnyPermission(permissions ...string) bool {
	for _, permissionName := range permissions {
		if r.HasPermission(permissionName) || r.HasWildcardPermission(permissionName) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if the role has all of the given permissions
func (r *Role) HasAllPermissions(permissions ...string) bool {
	for _, permissionName := range permissions {
		if !r.HasPermission(permissionName) && !r.HasWildcardPermission(permissionName) {
			return false
		}
	}
	return true
}

// Hierarchy methods

// IsParentOf checks if this role is a parent of another role
func (r *Role) IsParentOf(otherRole *Role) bool {
	if otherRole.ParentID == nil {
		return false
	}
	return *otherRole.ParentID == r.ID
}

// IsChildOf checks if this role is a child of another role
func (r *Role) IsChildOf(otherRole *Role) bool {
	if r.ParentID == nil {
		return false
	}
	return *r.ParentID == otherRole.ID
}

// IsDescendantOf checks if this role is a descendant of another role
func (r *Role) IsDescendantOf(otherRole *Role) bool {
	if r.ParentID == nil {
		return false
	}

	// Check if the other role's path is a prefix of this role's path
	if r.Path == "" || otherRole.Path == "" {
		return false
	}

	return strings.HasPrefix(r.Path, otherRole.Path+"/")
}

// IsAncestorOf checks if this role is an ancestor of another role
func (r *Role) IsAncestorOf(otherRole *Role) bool {
	return otherRole.IsDescendantOf(r)
}

// GetAncestors returns all ancestor roles (parent, grandparent, etc.)
func (r *Role) GetAncestors() []string {
	if r.Path == "" {
		return []string{}
	}

	// Path format: "parent_id/grandparent_id/great_grandparent_id"
	parts := strings.Split(strings.Trim(r.Path, "/"), "/")
	if len(parts) == 1 && parts[0] == "" {
		return []string{}
	}

	return parts
}

// GetDescendants returns all descendant role IDs
func (r *Role) GetDescendants() []string {
	descendants := []string{}

	// This would need to be implemented with database queries
	// For now, returning empty slice - should be implemented in service layer
	return descendants
}

// HasPermissionThroughHierarchy checks if role has permission through hierarchy
func (r *Role) HasPermissionThroughHierarchy(permissionName string) bool {
	// First check direct permissions
	if r.HasPermission(permissionName) || r.HasWildcardPermission(permissionName) {
		return true
	}

	// Check through parent roles (would need database access)
	// This should be implemented in the service layer with proper database queries
	return false
}

// UpdatePath updates the role's path based on its parent hierarchy
func (r *Role) UpdatePath(parentPath string) {
	if r.ParentID == nil {
		r.Path = ""
		r.Level = 0
	} else {
		if parentPath == "" {
			r.Path = *r.ParentID
			r.Level = 1
		} else {
			r.Path = parentPath + "/" + *r.ParentID
			r.Level = strings.Count(r.Path, "/") + 1
		}
	}
}
