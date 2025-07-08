package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// TenantResource represents a tenant API resource
type TenantResource struct {
	*resources.BaseJsonResource
}

// NewTenantResource creates a new tenant resource
func NewTenantResource(tenant *models.Tenant) *TenantResource {
	return &TenantResource{
		BaseJsonResource: resources.NewJsonResource(tenant),
	}
}

// ToArray converts the tenant resource to an array
func (tr *TenantResource) ToArray(ctx *gin.Context) map[string]interface{} {
	tenant, ok := tr.GetResource().(*models.Tenant)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":          tenant.ID,
		"name":        tenant.Name,
		"slug":        tenant.Slug,
		"domain":      tenant.Domain,
		"description": tenant.Description,
		"logo":        tenant.Logo,
		"is_active":   tenant.IsActive,
		"settings":    tenant.Settings,
		"expires_at":  tr.formatDate(tenant.ExpiresAt),
		"is_expired":  tenant.IsExpired(),
		"is_valid":    tenant.IsValidForUser(),
		"created_at":  tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":  tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"users": tr.whenLoaded("users", tr.getUsers(ctx, tenant)),
		"owner": tr.whenLoaded("owner", tr.getOwner(ctx, tenant)),

		// Admin-only attributes
		"created_by": tr.whenAdmin(ctx, tenant.CreatedBy),
		"updated_by": tr.whenAdmin(ctx, tenant.UpdatedBy),
		"deleted_at": tr.whenAdmin(ctx, tr.formatDate(tenant.DeletedAt)),
		"deleted_by": tr.whenAdmin(ctx, tenant.DeletedBy),
	}
}

// With adds additional data to the resource
func (tr *TenantResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "tenant",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (tr *TenantResource) formatDate(date interface{}) interface{} {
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
func (tr *TenantResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (tr *TenantResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getUsers gets tenant users
func (tr *TenantResource) getUsers(ctx *gin.Context, tenant *models.Tenant) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getOwner gets tenant owner
func (tr *TenantResource) getOwner(ctx *gin.Context, tenant *models.Tenant) interface{} {
	// This would typically be loaded from the database
	return nil
}

// TenantCollection represents a collection of tenant resources
type TenantCollection struct {
	*resources.BaseResourceCollection
}

// NewTenantCollection creates a new tenant collection
func NewTenantCollection(tenants []*models.Tenant) *TenantCollection {
	return &TenantCollection{
		BaseResourceCollection: resources.NewResourceCollection(tenants),
	}
}

// CollectResource processes each tenant in the collection
func (tc *TenantCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if tenant, ok := resource.(*models.Tenant); ok {
		return NewTenantResource(tenant)
	}
	return resources.NewJsonResource(resource)
}

// TenantPaginatedCollection represents a paginated collection of tenant resources
type TenantPaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewTenantPaginatedCollection creates a new paginated tenant collection
func NewTenantPaginatedCollection(tenants []*models.Tenant, pagination *resources.PaginationMeta) *TenantPaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(tenants, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if tenant, ok := resource.(*models.Tenant); ok {
			return NewTenantResource(tenant)
		}
		return resources.NewJsonResource(resource)
	})

	return &TenantPaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// PublicTenantResource represents a public tenant resource (limited data)
type PublicTenantResource struct {
	*resources.BaseJsonResource
}

// NewPublicTenantResource creates a new public tenant resource
func NewPublicTenantResource(tenant *models.Tenant) *PublicTenantResource {
	return &PublicTenantResource{
		BaseJsonResource: resources.NewJsonResource(tenant),
	}
}

// ToArray converts the public tenant resource to an array
func (ptr *PublicTenantResource) ToArray(ctx *gin.Context) map[string]interface{} {
	tenant, ok := ptr.GetResource().(*models.Tenant)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":          tenant.ID,
		"name":        tenant.Name,
		"slug":        tenant.Slug,
		"domain":      tenant.Domain,
		"description": tenant.Description,
		"logo":        tenant.Logo,
		"created_at":  tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// Factory functions for easy resource creation

// MakeTenantResource creates a tenant resource
func MakeTenantResource(tenant *models.Tenant) resources.JsonResource {
	return NewTenantResource(tenant)
}

// MakePublicTenantResource creates a public tenant resource
func MakePublicTenantResource(tenant *models.Tenant) resources.JsonResource {
	return NewPublicTenantResource(tenant)
}

// MakeTenantCollection creates a tenant collection
func MakeTenantCollection(tenants []*models.Tenant) resources.ResourceCollection {
	return NewTenantCollection(tenants)
}

// MakeTenantPaginatedCollection creates a paginated tenant collection
func MakeTenantPaginatedCollection(tenants []*models.Tenant, pagination *resources.PaginationMeta) *TenantPaginatedCollection {
	return NewTenantPaginatedCollection(tenants, pagination)
}
