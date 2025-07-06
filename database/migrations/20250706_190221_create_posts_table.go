package migrations

import (
	"gorm.io/gorm"
)

// create_posts_table migration
type create_posts_table struct{}

// Up runs the migration
func (m *create_posts_table) Up(db *gorm.DB) error {
	// Add your migration logic here
	
	return db.Exec(`
		CREATE TABLE posts (
			id CHAR(26) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_by CHAR(26),
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			updated_by CHAR(26),
			deleted_at TIMESTAMP NULL,
			deleted_by CHAR(26),
			INDEX idx_posts_created_at (created_at),
			INDEX idx_posts_is_active (is_active),
			INDEX idx_posts_deleted_at (deleted_at)
		)
	`).Error
	
}

// Down reverses the migration
func (m *create_posts_table) Down(db *gorm.DB) error {
	// Add your rollback logic here
	
	return db.Exec(`DROP TABLE IF EXISTS posts`).Error
	
}

// Description returns the migration description
func (m *create_posts_table) Description() string {
	
	return "Create posts table"
	
}

// Timestamp returns the migration timestamp
func (m *create_posts_table) Timestamp() string {
	return "20250706_190221"
}
