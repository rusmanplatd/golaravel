package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
)

// TenantScopedRepositoryInterface extends BaseRepositoryInterface with tenant scoping
type TenantScopedRepositoryInterface interface {
	BaseRepositoryInterface
	WithTenant(tenantID string) TenantScopedRepositoryInterface
	WithTenantFromContext(ctx context.Context) TenantScopedRepositoryInterface
	GetTenantScopedDB() *gorm.DB
	GetCurrentTenantID() string
}

// TenantScopedRepository provides tenant-scoped database operations
type TenantScopedRepository struct {
	*BaseRepository
	currentTenantID string
}

// NewTenantScopedRepository creates a new tenant-scoped repository instance
func NewTenantScopedRepository(db *database.Database) TenantScopedRepositoryInterface {
	return &TenantScopedRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// WithTenant sets the tenant context for the repository
func (r *TenantScopedRepository) WithTenant(tenantID string) TenantScopedRepositoryInterface {
	return &TenantScopedRepository{
		BaseRepository:  r.BaseRepository,
		currentTenantID: tenantID,
	}
}

// WithTenantFromContext extracts tenant ID from context and sets it
func (r *TenantScopedRepository) WithTenantFromContext(ctx context.Context) TenantScopedRepositoryInterface {
	// Define the context key locally to avoid import cycle
	type TenantContextKey string
	const TenantIDKey TenantContextKey = "tenant_id"

	tenantID := ctx.Value(TenantIDKey)
	if tenantID == nil {
		// Return repository without tenant scoping if no tenant in context
		return r
	}
	return r.WithTenant(tenantID.(string))
}

// GetTenantScopedDB returns a database connection with tenant scoping applied
func (r *TenantScopedRepository) GetTenantScopedDB() *gorm.DB {
	db := r.GetDB()
	if db == nil {
		return nil
	}

	// If no tenant is set, return regular DB
	if r.currentTenantID == "" {
		return db
	}

	// Apply tenant scoping based on the model being queried
	// This is a generic approach - specific models may need custom scoping
	return db.Where("tenant_id = ?", r.currentTenantID)
}

// GetCurrentTenantID returns the current tenant ID
func (r *TenantScopedRepository) GetCurrentTenantID() string {
	return r.currentTenantID
}

// TenantScopedQuery applies tenant scoping to a query
func (r *TenantScopedRepository) TenantScopedQuery(query *gorm.DB, tenantField string) *gorm.DB {
	if r.currentTenantID == "" {
		return query
	}

	if tenantField == "" {
		tenantField = "tenant_id"
	}

	return query.Where(fmt.Sprintf("%s = ?", tenantField), r.currentTenantID)
}

// FindByIDWithTenant finds a record by ID with tenant scoping
func (r *TenantScopedRepository) FindByIDWithTenant(id string, model interface{}, tenantField string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Where("id = ?", id)
	query = r.TenantScopedQuery(query, tenantField)

	return query.First(model).Error
}

// FindAllWithTenant finds all records with tenant scoping
func (r *TenantScopedRepository) FindAllWithTenant(models interface{}, tenantField string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Model(models)
	query = r.TenantScopedQuery(query, tenantField)

	return query.Find(models).Error
}

// CreateWithTenant creates a record with tenant ID automatically set
func (r *TenantScopedRepository) CreateWithTenant(model interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// If tenant is set, try to set tenant_id field on the model
	if r.currentTenantID != "" {
		if err := r.setTenantID(model, r.currentTenantID); err != nil {
			return fmt.Errorf("failed to set tenant ID: %w", err)
		}
	}

	return db.Create(model).Error
}

// UpdateWithTenant updates a record with tenant scoping
func (r *TenantScopedRepository) UpdateWithTenant(model interface{}, tenantField string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Model(model)
	query = r.TenantScopedQuery(query, tenantField)

	return query.Save(model).Error
}

// DeleteWithTenant deletes a record with tenant scoping
func (r *TenantScopedRepository) DeleteWithTenant(model interface{}, id string, tenantField string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Where("id = ?", id)
	query = r.TenantScopedQuery(query, tenantField)

	return query.Delete(model).Error
}

// CountWithTenant counts records with tenant scoping
func (r *TenantScopedRepository) CountWithTenant(model interface{}, tenantField string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	query := db.Model(model)
	query = r.TenantScopedQuery(query, tenantField)

	err := query.Count(&count).Error
	return count, err
}

// setTenantID attempts to set the tenant_id field on a model using reflection
func (r *TenantScopedRepository) setTenantID(model interface{}, tenantID string) error {
	// This is a simplified implementation
	// In practice, you might want to use reflection or interface methods
	// to set the tenant ID on models that support it

	// For now, we'll assume models have a SetTenantID method or similar
	// This would need to be implemented based on your specific model structure

	// Example interface that models could implement:
	type TenantAware interface {
		SetTenantID(tenantID string)
	}

	if tenantAware, ok := model.(TenantAware); ok {
		tenantAware.SetTenantID(tenantID)
		return nil
	}

	// If model doesn't implement TenantAware, we can't automatically set tenant ID
	// This is not necessarily an error - some models might not be tenant-scoped
	return nil
}

// TenantAware interface for models that support tenant scoping
type TenantAware interface {
	SetTenantID(tenantID string)
	GetTenantID() string
}

// WithTenantScope applies tenant scoping to any GORM query
func WithTenantScope(tenantID string, tenantField string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if tenantID == "" {
			return db
		}
		if tenantField == "" {
			tenantField = "tenant_id"
		}
		return db.Where(fmt.Sprintf("%s = ?", tenantField), tenantID)
	}
}

// GlobalTenantScope can be used as a global GORM scope for automatic tenant filtering
func GlobalTenantScope(tenantID string) func(*gorm.DB) *gorm.DB {
	return WithTenantScope(tenantID, "tenant_id")
}
