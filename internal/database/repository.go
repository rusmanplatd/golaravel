package database

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
)

// Repository interface defines common database operations
type Repository interface {
	Create(entity interface{}) error
	FindByID(id string, entity interface{}) error
	Update(entity interface{}) error
	Delete(id string, entity interface{}) error
	FindAll(entities interface{}) error
	FindWhere(condition string, args []interface{}, entities interface{}) error
	Count(entity interface{}) (int64, error)
	Exists(id string, entity interface{}) (bool, error)
	Paginate(cursor string, limit int, entities interface{}) (*PaginationResult, error)
}

// BaseRepository provides common database operations
type BaseRepository struct {
	db *gorm.DB
}

// NewBaseRepository creates a new base repository
func NewBaseRepository(db *gorm.DB) *BaseRepository {
	return &BaseRepository{db: db}
}

// PaginationResult represents the result of cursor-based pagination
type PaginationResult struct {
	Data       interface{} `json:"data"`
	NextCursor string      `json:"next_cursor,omitempty"`
	PrevCursor string      `json:"prev_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
	Count      int         `json:"count"`
}

// Create creates a new entity
func (r *BaseRepository) Create(entity interface{}) error {
	return r.db.Create(entity).Error
}

// FindByID finds an entity by ID
func (r *BaseRepository) FindByID(id string, entity interface{}) error {
	return r.db.Where("id = ?", id).First(entity).Error
}

// Update updates an existing entity
func (r *BaseRepository) Update(entity interface{}) error {
	return r.db.Save(entity).Error
}

// Delete soft deletes an entity by ID
func (r *BaseRepository) Delete(id string, entity interface{}) error {
	return r.db.Where("id = ?", id).Delete(entity).Error
}

// FindAll finds all entities
func (r *BaseRepository) FindAll(entities interface{}) error {
	return r.db.Find(entities).Error
}

// FindWhere finds entities with a custom condition
func (r *BaseRepository) FindWhere(condition string, args []interface{}, entities interface{}) error {
	return r.db.Where(condition, args...).Find(entities).Error
}

// Count counts entities
func (r *BaseRepository) Count(entity interface{}) (int64, error) {
	var count int64
	err := r.db.Model(entity).Count(&count).Error
	return count, err
}

// Exists checks if an entity exists by ID
func (r *BaseRepository) Exists(id string, entity interface{}) (bool, error) {
	var count int64
	err := r.db.Model(entity).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Paginate implements cursor-based pagination using ULID ordering
func (r *BaseRepository) Paginate(cursor string, limit int, entities interface{}) (*PaginationResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	query := r.db.Model(entities)

	// Apply cursor condition if provided
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Order by ID (ULID is lexicographically sortable)
	query = query.Order("id ASC").Limit(limit + 1) // +1 to check if there are more records

	// Execute query
	if err := query.Find(entities).Error; err != nil {
		return nil, fmt.Errorf("failed to paginate: %w", err)
	}

	// Get slice value using reflection
	entitiesValue := reflect.ValueOf(entities)
	if entitiesValue.Kind() == reflect.Ptr {
		entitiesValue = entitiesValue.Elem()
	}

	count := entitiesValue.Len()
	hasMore := count > limit

	// Remove the extra record if we have more than limit
	if hasMore {
		// Create a new slice without the last element
		newSlice := reflect.MakeSlice(entitiesValue.Type(), limit, limit)
		reflect.Copy(newSlice, entitiesValue.Slice(0, limit))
		entitiesValue.Set(newSlice)
		count = limit
	}

	result := &PaginationResult{
		Data:    entities,
		HasMore: hasMore,
		Count:   count,
	}

	// Set next cursor if there are more records
	if hasMore && count > 0 {
		lastItem := entitiesValue.Index(count - 1)
		if idField := lastItem.FieldByName("ID"); idField.IsValid() {
			result.NextCursor = idField.String()
		}
	}

	// Set previous cursor (first item's ID)
	if count > 0 {
		firstItem := entitiesValue.Index(0)
		if idField := firstItem.FieldByName("ID"); idField.IsValid() {
			result.PrevCursor = idField.String()
		}
	}

	return result, nil
}

// PaginateWithOrder implements cursor-based pagination with custom ordering
func (r *BaseRepository) PaginateWithOrder(cursor string, limit int, orderBy string, entities interface{}) (*PaginationResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	query := r.db.Model(entities)

	// Apply cursor condition if provided
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Apply custom ordering, but always include ID for consistent pagination
	if orderBy != "" {
		query = query.Order(orderBy + ", id ASC")
	} else {
		query = query.Order("id ASC")
	}

	query = query.Limit(limit + 1) // +1 to check if there are more records

	// Execute query
	if err := query.Find(entities).Error; err != nil {
		return nil, fmt.Errorf("failed to paginate with order: %w", err)
	}

	// Get slice value using reflection
	entitiesValue := reflect.ValueOf(entities)
	if entitiesValue.Kind() == reflect.Ptr {
		entitiesValue = entitiesValue.Elem()
	}

	count := entitiesValue.Len()
	hasMore := count > limit

	// Remove the extra record if we have more than limit
	if hasMore {
		newSlice := reflect.MakeSlice(entitiesValue.Type(), limit, limit)
		reflect.Copy(newSlice, entitiesValue.Slice(0, limit))
		entitiesValue.Set(newSlice)
		count = limit
	}

	result := &PaginationResult{
		Data:    entities,
		HasMore: hasMore,
		Count:   count,
	}

	// Set cursors
	if hasMore && count > 0 {
		lastItem := entitiesValue.Index(count - 1)
		if idField := lastItem.FieldByName("ID"); idField.IsValid() {
			result.NextCursor = idField.String()
		}
	}

	if count > 0 {
		firstItem := entitiesValue.Index(0)
		if idField := firstItem.FieldByName("ID"); idField.IsValid() {
			result.PrevCursor = idField.String()
		}
	}

	return result, nil
}

// Search performs a full-text search on specified fields
func (r *BaseRepository) Search(query string, fields []string, entities interface{}) error {
	if len(fields) == 0 {
		return fmt.Errorf("no search fields specified")
	}

	var conditions []string
	var args []interface{}

	for _, field := range fields {
		conditions = append(conditions, fmt.Sprintf("%s ILIKE ?", field))
		args = append(args, "%"+query+"%")
	}

	whereClause := strings.Join(conditions, " OR ")
	return r.db.Where(whereClause, args...).Find(entities).Error
}

// FindWithPreload finds entities with preloaded associations
func (r *BaseRepository) FindWithPreload(preloads []string, entities interface{}) error {
	query := r.db
	for _, preload := range preloads {
		query = query.Preload(preload)
	}
	return query.Find(entities).Error
}

// FindByIDWithPreload finds an entity by ID with preloaded associations
func (r *BaseRepository) FindByIDWithPreload(id string, preloads []string, entity interface{}) error {
	query := r.db
	for _, preload := range preloads {
		query = query.Preload(preload)
	}
	return query.Where("id = ?", id).First(entity).Error
}

// BulkCreate creates multiple entities in a single transaction
func (r *BaseRepository) BulkCreate(entities interface{}) error {
	return r.db.CreateInBatches(entities, 100).Error
}

// BulkUpdate updates multiple entities
func (r *BaseRepository) BulkUpdate(updates map[string]interface{}, condition string, args ...interface{}) error {
	return r.db.Model(nil).Where(condition, args...).Updates(updates).Error
}

// SoftDelete performs soft delete on an entity
func (r *BaseRepository) SoftDelete(id string, entity interface{}) error {
	return r.db.Where("id = ?", id).Delete(entity).Error
}

// Restore restores a soft-deleted entity
func (r *BaseRepository) Restore(id string, entity interface{}) error {
	return r.db.Unscoped().Model(entity).Where("id = ?", id).Update("deleted_at", nil).Error
}

// WithTransaction executes a function within a transaction
func (r *BaseRepository) WithTransaction(fn func(*gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// GetDB returns the underlying GORM database instance
func (r *BaseRepository) GetDB() *gorm.DB {
	return r.db
} 