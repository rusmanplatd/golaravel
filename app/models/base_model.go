package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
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