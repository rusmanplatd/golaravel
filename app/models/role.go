package models

// Role represents a role in the system
type Role struct {
	BaseModel
	Name        string       `json:"name" gorm:"unique;not null" validate:"required,min=2,max=50"`
	GuardName   string       `json:"guard_name" gorm:"not null;default:'web'" validate:"required"`
	Description string       `json:"description,omitempty"`
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
	Users       []User       `json:"users,omitempty" gorm:"many2many:user_roles;"`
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
}

// TableName returns the table name for the Permission model
func (Permission) TableName() string {
	return "permissions"
}

// UserRole represents the many-to-many relationship between users and roles
type UserRole struct {
	UserID string `json:"user_id" gorm:"primaryKey;type:char(26)"`
	RoleID string `json:"role_id" gorm:"primaryKey;type:char(26)"`
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role   Role   `json:"role,omitempty" gorm:"foreignKey:RoleID"`
}

// TableName returns the table name for the UserRole model
func (UserRole) TableName() string {
	return "user_roles"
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