package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// RoleResource represents a role API resource
type RoleResource struct {
	*resources.BaseJsonResource
}

// NewRoleResource creates a new role resource
func NewRoleResource(role *models.Role) *RoleResource {
	return &RoleResource{
		BaseJsonResource: resources.NewJsonResource(role),
	}
}

// ToArray converts the role resource to an array
func (rr *RoleResource) ToArray(ctx *gin.Context) map[string]interface{} {
	role, ok := rr.GetResource().(*models.Role)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":          role.ID,
		"name":        role.Name,
		"guard_name":  role.GuardName,
		"description": role.Description,
		"parent_id":   role.ParentID,
		"level":       role.Level,
		"path":        role.Path,
		"created_at":  role.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":  role.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"permissions": rr.whenLoaded("permissions", rr.getPermissions(ctx, role)),
		"users":       rr.whenLoaded("users", rr.getUsers(ctx, role)),

		// Admin-only attributes
		"created_by": rr.whenAdmin(ctx, role.CreatedBy),
		"updated_by": rr.whenAdmin(ctx, role.UpdatedBy),
		"deleted_at": rr.whenAdmin(ctx, rr.formatDate(role.DeletedAt)),
		"deleted_by": rr.whenAdmin(ctx, role.DeletedBy),
	}
}

// With adds additional data to the resource
func (rr *RoleResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "role",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (rr *RoleResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (rr *RoleResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (rr *RoleResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getPermissions gets role permissions
func (rr *RoleResource) getPermissions(ctx *gin.Context, role *models.Role) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getUsers gets role users
func (rr *RoleResource) getUsers(ctx *gin.Context, role *models.Role) interface{} {
	// This would typically be loaded from the database
	return nil
}

// RoleCollection represents a collection of role resources
type RoleCollection struct {
	*resources.BaseResourceCollection
}

// NewRoleCollection creates a new role collection
func NewRoleCollection(roles []*models.Role) *RoleCollection {
	return &RoleCollection{
		BaseResourceCollection: resources.NewResourceCollection(roles),
	}
}

// CollectResource processes each role in the collection
func (rc *RoleCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if role, ok := resource.(*models.Role); ok {
		return NewRoleResource(role)
	}
	return resources.NewJsonResource(resource)
}

// RolePaginatedCollection represents a paginated collection of role resources
type RolePaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewRolePaginatedCollection creates a new paginated role collection
func NewRolePaginatedCollection(roles []*models.Role, pagination *resources.PaginationMeta) *RolePaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(roles, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if role, ok := resource.(*models.Role); ok {
			return NewRoleResource(role)
		}
		return resources.NewJsonResource(resource)
	})

	return &RolePaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// Factory functions for easy resource creation

// MakeRoleResource creates a role resource
func MakeRoleResource(role *models.Role) resources.JsonResource {
	return NewRoleResource(role)
}

// MakeRoleCollection creates a role collection
func MakeRoleCollection(roles []*models.Role) resources.ResourceCollection {
	return NewRoleCollection(roles)
}

// MakeRolePaginatedCollection creates a paginated role collection
func MakeRolePaginatedCollection(roles []*models.Role, pagination *resources.PaginationMeta) *RolePaginatedCollection {
	return NewRolePaginatedCollection(roles, pagination)
}

// PermissionResource represents a permission API resource
type PermissionResource struct {
	*resources.BaseJsonResource
}

// NewPermissionResource creates a new permission resource
func NewPermissionResource(permission *models.Permission) *PermissionResource {
	return &PermissionResource{
		BaseJsonResource: resources.NewJsonResource(permission),
	}
}

// ToArray converts the permission resource to an array
func (pr *PermissionResource) ToArray(ctx *gin.Context) map[string]interface{} {
	permission, ok := pr.GetResource().(*models.Permission)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":          permission.ID,
		"name":        permission.Name,
		"guard_name":  permission.GuardName,
		"description": permission.Description,
		"created_at":  permission.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":  permission.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"roles": pr.whenLoaded("roles", pr.getRoles(ctx, permission)),
		"users": pr.whenLoaded("users", pr.getUsers(ctx, permission)),

		// Admin-only attributes
		"created_by": pr.whenAdmin(ctx, permission.CreatedBy),
		"updated_by": pr.whenAdmin(ctx, permission.UpdatedBy),
		"deleted_at": pr.whenAdmin(ctx, pr.formatDate(permission.DeletedAt)),
		"deleted_by": pr.whenAdmin(ctx, permission.DeletedBy),
	}
}

// With adds additional data to the resource
func (pr *PermissionResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "permission",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (pr *PermissionResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (pr *PermissionResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (pr *PermissionResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getRoles gets permission roles
func (pr *PermissionResource) getRoles(ctx *gin.Context, permission *models.Permission) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getUsers gets permission users
func (pr *PermissionResource) getUsers(ctx *gin.Context, permission *models.Permission) interface{} {
	// This would typically be loaded from the database
	return nil
}

// PermissionCollection represents a collection of permission resources
type PermissionCollection struct {
	*resources.BaseResourceCollection
}

// NewPermissionCollection creates a new permission collection
func NewPermissionCollection(permissions []*models.Permission) *PermissionCollection {
	return &PermissionCollection{
		BaseResourceCollection: resources.NewResourceCollection(permissions),
	}
}

// CollectResource processes each permission in the collection
func (pc *PermissionCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if permission, ok := resource.(*models.Permission); ok {
		return NewPermissionResource(permission)
	}
	return resources.NewJsonResource(resource)
}

// PermissionPaginatedCollection represents a paginated collection of permission resources
type PermissionPaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewPermissionPaginatedCollection creates a new paginated permission collection
func NewPermissionPaginatedCollection(permissions []*models.Permission, pagination *resources.PaginationMeta) *PermissionPaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(permissions, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if permission, ok := resource.(*models.Permission); ok {
			return NewPermissionResource(permission)
		}
		return resources.NewJsonResource(resource)
	})

	return &PermissionPaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// Factory functions for easy resource creation

// MakePermissionResource creates a permission resource
func MakePermissionResource(permission *models.Permission) resources.JsonResource {
	return NewPermissionResource(permission)
}

// MakePermissionCollection creates a permission collection
func MakePermissionCollection(permissions []*models.Permission) resources.ResourceCollection {
	return NewPermissionCollection(permissions)
}

// MakePermissionPaginatedCollection creates a paginated permission collection
func MakePermissionPaginatedCollection(permissions []*models.Permission, pagination *resources.PaginationMeta) *PermissionPaginatedCollection {
	return NewPermissionPaginatedCollection(permissions, pagination)
}
