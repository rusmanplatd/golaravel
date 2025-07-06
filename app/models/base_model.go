package models

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
)

// BaseModel provides common fields for all models with ULID and audit trail
type BaseModel struct {
	ID        string     `json:"id" gorm:"primaryKey;type:char(26)"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time  `json:"updated_at"`
	UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
	DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`

	// Eloquent functionality
	database.EloquentModel `json:"-" gorm:"-"`
	relationshipManager    *database.RelationshipManager `json:"-" gorm:"-"`
	scopeManager           *database.ScopeManager        `json:"-" gorm:"-"`
}

// BeforeCreate hook to generate ULID for new records
func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = ulid.Make().String()
	}
	return nil
}

// SetCreatedBy sets the created_by field
func (m *BaseModel) SetCreatedBy(userID string) {
	m.CreatedBy = userID
}

// SetUpdatedBy sets the updated_by field
func (m *BaseModel) SetUpdatedBy(userID string) {
	m.UpdatedBy = userID
}

// SetDeletedBy sets the deleted_by field for soft deletes
func (m *BaseModel) SetDeletedBy(userID string) {
	now := time.Now()
	m.DeletedAt = &now
	m.DeletedBy = &userID
}

// IsDeleted checks if the model is soft deleted
func (m *BaseModel) IsDeleted() bool {
	return m.DeletedAt != nil
}

// GetID returns the model's ID
func (m *BaseModel) GetID() string {
	return m.ID
}

// GetCreatedAt returns when the model was created
func (m *BaseModel) GetCreatedAt() time.Time {
	return m.CreatedAt
}

// GetUpdatedAt returns when the model was last updated
func (m *BaseModel) GetUpdatedAt() time.Time {
	return m.UpdatedAt
}

// GetCreatedBy returns who created the model
func (m *BaseModel) GetCreatedBy() string {
	return m.CreatedBy
}

// GetUpdatedBy returns who last updated the model
func (m *BaseModel) GetUpdatedBy() string {
	return m.UpdatedBy
}

// GetDeletedAt returns when the model was deleted (if soft deleted)
func (m *BaseModel) GetDeletedAt() *time.Time {
	return m.DeletedAt
}

// GetDeletedBy returns who deleted the model (if soft deleted)
func (m *BaseModel) GetDeletedBy() *string {
	return m.DeletedBy
}

// InitializeEloquent initializes the Eloquent functionality for the model
func (m *BaseModel) InitializeEloquent(db *gorm.DB) {
	m.EloquentModel.SetDB(db)
	m.relationshipManager = database.NewRelationshipManager(m, db)
	m.scopeManager = database.NewScopeManager()

	// Add soft delete global scope
	m.scopeManager.AddGlobalScope(&database.SoftDeleteScope{})
}

// GetRelationshipManager returns the relationship manager
func (m *BaseModel) GetRelationshipManager() *database.RelationshipManager {
	return m.relationshipManager
}

// GetScopeManager returns the scope manager
func (m *BaseModel) GetScopeManager() *database.ScopeManager {
	return m.scopeManager
}

// NewQuery creates a new query builder for this model
func (m *BaseModel) NewQuery() *database.QueryBuilder {
	query := m.EloquentModel.NewQuery(m)

	// Apply global scopes
	if m.scopeManager != nil {
		query = m.scopeManager.ApplyGlobalScopes(query)
	}

	return query
}

// WithoutGlobalScopes creates a query without global scopes
func (m *BaseModel) WithoutGlobalScopes() *database.QueryBuilder {
	return m.EloquentModel.NewQuery(m)
}

// WithoutGlobalScope creates a query without a specific global scope
func (m *BaseModel) WithoutGlobalScope(scopeName string) *database.QueryBuilder {
	query := m.EloquentModel.NewQuery(m)

	if m.scopeManager != nil {
		// Create a temporary scope manager without the specified scope
		tempScopeManager := database.NewScopeManager()
		for name, scope := range m.scopeManager.GetGlobalScopes() {
			if name != scopeName {
				tempScopeManager.AddGlobalScope(scope)
			}
		}
		query = tempScopeManager.ApplyGlobalScopes(query)
	}

	return query
}

// Load loads a relationship for this model
func (m *BaseModel) Load(relationName string, dest interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.LoadRelation(relationName, dest)
}

// LoadMany loads multiple relationships for this model
func (m *BaseModel) LoadMany(relations map[string]interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.LoadRelations(relations)
}

// With loads relationships and returns the model (for method chaining)
func (m *BaseModel) With(relationNames ...string) *BaseModel {
	if m.relationshipManager == nil {
		return m
	}

	relations := make(map[string]interface{})
	for _, name := range relationNames {
		relations[name] = nil // Will be populated by LoadRelations
	}

	// Note: In a real implementation, this would need to be handled differently
	// as LoadRelations modifies the passed map. This is a simplified version.
	m.LoadMany(relations)
	return m
}

// Attach attaches a model to a many-to-many relationship
func (m *BaseModel) Attach(relationName string, relatedID interface{}, pivotData ...map[string]interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.Attach(relationName, relatedID, pivotData...)
}

// Detach detaches a model from a many-to-many relationship
func (m *BaseModel) Detach(relationName string, relatedIDs ...interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.Detach(relationName, relatedIDs...)
}

// Sync synchronizes a many-to-many relationship
func (m *BaseModel) Sync(relationName string, relatedIDs []interface{}, pivotData ...map[string]interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.Sync(relationName, relatedIDs, pivotData...)
}

// Toggle toggles a many-to-many relationship
func (m *BaseModel) Toggle(relationName string, relatedIDs []interface{}) error {
	if m.relationshipManager == nil {
		return fmt.Errorf("relationship manager not initialized")
	}
	return m.relationshipManager.Toggle(relationName, relatedIDs)
}

// Fresh reloads the model from the database
func (m *BaseModel) Fresh() error {
	if m.ID == "" {
		return fmt.Errorf("cannot refresh model without ID")
	}

	return m.NewQuery().Find(m, m.ID)
}

// Refresh reloads the model from the database (alias for Fresh)
func (m *BaseModel) Refresh() error {
	return m.Fresh()
}

// Save saves the model to the database
func (m *BaseModel) Save() error {
	db := m.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Save(m).Error
}

// Delete soft deletes the model
func (m *BaseModel) Delete() error {
	db := m.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Delete(m).Error
}

// ForceDelete permanently deletes the model
func (m *BaseModel) ForceDelete() error {
	db := m.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Unscoped().Delete(m).Error
}

// Restore restores a soft deleted model
func (m *BaseModel) Restore() error {
	db := m.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Unscoped().Model(m).Update("deleted_at", nil).Error
}

// Touch updates the updated_at timestamp
func (m *BaseModel) Touch() error {
	db := m.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	m.UpdatedAt = time.Now()
	return db.Model(m).Update("updated_at", m.UpdatedAt).Error
}
