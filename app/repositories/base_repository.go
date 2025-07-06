package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// PaginationResult represents a paginated result
type PaginationResult struct {
	Data        interface{} `json:"data"`
	Total       int64       `json:"total"`
	PerPage     int         `json:"per_page"`
	CurrentPage int         `json:"current_page"`
	LastPage    int         `json:"last_page"`
	From        int         `json:"from"`
	To          int         `json:"to"`
	NextCursor  *string     `json:"next_cursor,omitempty"`
	PrevCursor  *string     `json:"prev_cursor,omitempty"`
}

// CursorPaginationResult represents a cursor-based paginated result
type CursorPaginationResult struct {
	Data       interface{} `json:"data"`
	NextCursor *string     `json:"next_cursor,omitempty"`
	PrevCursor *string     `json:"prev_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

// BaseRepositoryInterface defines common repository methods
type BaseRepositoryInterface interface {
	Create(model interface{}) error
	Update(model interface{}) error
	Delete(id string) error
	SoftDelete(id string, deletedBy string) error
	FindByID(id string, model interface{}) error
	FindAll(models interface{}) error
	FindWithPagination(models interface{}, page, perPage int) (*PaginationResult, error)
	FindWithCursor(models interface{}, cursor string, limit int) (*CursorPaginationResult, error)
	Count(model interface{}) (int64, error)
	Exists(id string, model interface{}) (bool, error)
	SetDB(db *database.Database)
	SetContext(ctx context.Context)
	GetDB() *gorm.DB
	Transaction(fn func(*gorm.DB) error) error
}

// BaseRepository provides common repository functionality
type BaseRepository struct {
	db  *database.Database
	ctx context.Context
}

// NewBaseRepository creates a new base repository instance
func NewBaseRepository(db *database.Database) *BaseRepository {
	return &BaseRepository{
		db:  db,
		ctx: context.Background(),
	}
}

// SetDB sets the database instance
func (r *BaseRepository) SetDB(db *database.Database) {
	r.db = db
}

// SetContext sets the context
func (r *BaseRepository) SetContext(ctx context.Context) {
	r.ctx = ctx
}

// GetDB returns the database connection
func (r *BaseRepository) GetDB() *gorm.DB {
	if r.db == nil {
		return nil
	}
	return r.db.WithContext(r.ctx)
}

// Create creates a new record
func (r *BaseRepository) Create(model interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}
	return db.Create(model).Error
}

// Update updates an existing record
func (r *BaseRepository) Update(model interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}
	return db.Save(model).Error
}

// Delete hard deletes a record by ID
func (r *BaseRepository) Delete(id string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}
	return db.Delete(&models.BaseModel{}, "id = ?", id).Error
}

// SoftDelete soft deletes a record by ID
func (r *BaseRepository) SoftDelete(id string, deletedBy string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.BaseModel{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"deleted_by": deletedBy,
		}).Error
}

// FindByID finds a record by ID
func (r *BaseRepository) FindByID(id string, model interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}
	return db.Where("id = ?", id).First(model).Error
}

// FindAll finds all records
func (r *BaseRepository) FindAll(models interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}
	return db.Find(models).Error
}

// FindWithPagination finds records with offset-based pagination
func (r *BaseRepository) FindWithPagination(models interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	var total int64
	if err := db.Model(models).Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (page - 1) * perPage
	if err := db.Offset(offset).Limit(perPage).Find(models).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        models,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// FindWithCursor finds records with cursor-based pagination
func (r *BaseRepository) FindWithCursor(models interface{}, cursor string, limit int) (*CursorPaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	if limit < 1 {
		limit = 10
	}

	query := db.Order("id ASC")

	// Apply cursor if provided
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Get one more record than requested to check if there are more pages
	if err := query.Limit(limit + 1).Find(models).Error; err != nil {
		return nil, err
	}

	// Check if we have more records
	hasMore := false
	var nextCursor *string

	// This is a simplified approach - in a real implementation, you'd need to use reflection
	// to get the slice length and extract the last ID
	// For now, we'll return the basic structure

	return &CursorPaginationResult{
		Data:       models,
		NextCursor: nextCursor,
		PrevCursor: nil, // Previous cursor logic would be more complex
		HasMore:    hasMore,
	}, nil
}

// Count counts the number of records
func (r *BaseRepository) Count(model interface{}) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(model).Count(&count).Error
	return count, err
}

// Exists checks if a record exists by ID
func (r *BaseRepository) Exists(id string, model interface{}) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(model).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Transaction executes a function within a database transaction
func (r *BaseRepository) Transaction(fn func(*gorm.DB) error) error {
	if r.db == nil {
		return fmt.Errorf("database connection not available")
	}
	return r.db.Transaction(fn)
}

// WithContext returns a new repository instance with the given context
func (r *BaseRepository) WithContext(ctx context.Context) *BaseRepository {
	return &BaseRepository{
		db:  r.db,
		ctx: ctx,
	}
}

// FindWhere finds records with custom where conditions
func (r *BaseRepository) FindWhere(models interface{}, conditions map[string]interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db
	for field, value := range conditions {
		query = query.Where(field+" = ?", value)
	}

	return query.Find(models).Error
}

// FindWhereIn finds records where field is in the given values
func (r *BaseRepository) FindWhereIn(models interface{}, field string, values []interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where(field+" IN ?", values).Find(models).Error
}

// UpdateWhere updates records matching the given conditions
func (r *BaseRepository) UpdateWhere(model interface{}, conditions map[string]interface{}, updates map[string]interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Model(model)
	for field, value := range conditions {
		query = query.Where(field+" = ?", value)
	}

	return query.Updates(updates).Error
}

// DeleteWhere deletes records matching the given conditions
func (r *BaseRepository) DeleteWhere(model interface{}, conditions map[string]interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Model(model)
	for field, value := range conditions {
		query = query.Where(field+" = ?", value)
	}

	return query.Delete(model).Error
}
