package database

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// Migration represents a database migration
type Migration struct {
	ID        string    `json:"id" gorm:"primaryKey;type:char(26)"`
	Migration string    `json:"migration" gorm:"unique;not null"`
	Batch     int       `json:"batch" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for the Migration model
func (Migration) TableName() string {
	return "migrations"
}

// MigrationManager handles database migrations
type MigrationManager struct {
	db             *Database
	migrationsPath string
	isolated       bool
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(db *Database, migrationsPath string) *MigrationManager {
	return &MigrationManager{
		db:             db,
		migrationsPath: migrationsPath,
		isolated:       false,
	}
}

// NewMigrationManagerWithConnection creates a new migration manager with a specific connection
func NewMigrationManagerWithConnection(conn *gorm.DB, migrationsPath string) *MigrationManager {
	// Create a wrapper Database object with the specific connection
	db := &Database{
		connections: map[string]*gorm.DB{
			"default": conn,
		},
	}

	return &MigrationManager{
		db:             db,
		migrationsPath: migrationsPath,
		isolated:       false,
	}
}

// MigrationFile represents a migration file
type MigrationFile struct {
	Name      string
	Path      string
	Timestamp string
	UpSQL     string
	DownSQL   string
}

// CreateMigrationsTable creates the migrations table if it doesn't exist
func (m *MigrationManager) CreateMigrationsTable() error {
	return m.db.Default().AutoMigrate(&Migration{})
}

// GetPendingMigrations returns migrations that haven't been run yet
func (m *MigrationManager) GetPendingMigrations() ([]*MigrationFile, error) {
	// Get all migration files
	allMigrations, err := m.getAllMigrationFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get executed migrations
	var executedMigrations []Migration
	if err := m.db.Default().Find(&executedMigrations).Error; err != nil {
		// If migrations table doesn't exist, all migrations are pending
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "doesn't exist") {
			return allMigrations, nil
		}
		return nil, fmt.Errorf("failed to get executed migrations: %w", err)
	}

	// Create map of executed migrations
	executedMap := make(map[string]bool)
	for _, migration := range executedMigrations {
		executedMap[migration.Migration] = true
	}

	// Filter pending migrations
	var pending []*MigrationFile
	for _, migration := range allMigrations {
		if !executedMap[migration.Name] {
			pending = append(pending, migration)
		}
	}

	return pending, nil
}

// RunMigrations runs all pending migrations
func (m *MigrationManager) RunMigrations() error {
	// Ensure migrations table exists
	if err := m.CreateMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get pending migrations
	pending, err := m.GetPendingMigrations()
	if err != nil {
		return fmt.Errorf("failed to get pending migrations: %w", err)
	}

	if len(pending) == 0 {
		return nil // No pending migrations
	}

	// Get next batch number
	batch, err := m.getNextBatchNumber()
	if err != nil {
		return fmt.Errorf("failed to get next batch number: %w", err)
	}

	// Run migrations in transaction
	return m.db.Default().Transaction(func(tx *gorm.DB) error {
		for _, migration := range pending {
			if err := m.runSingleMigration(tx, migration, batch); err != nil {
				return fmt.Errorf("failed to run migration %s: %w", migration.Name, err)
			}
		}
		return nil
	})
}

// RollbackMigrations rolls back the last batch of migrations
func (m *MigrationManager) RollbackMigrations(steps int) error {
	if steps <= 0 {
		steps = 1
	}

	// Get migrations to rollback
	var migrations []Migration
	if err := m.db.Default().Order("batch DESC, created_at DESC").Limit(steps).Find(&migrations).Error; err != nil {
		return fmt.Errorf("failed to get migrations to rollback: %w", err)
	}

	if len(migrations) == 0 {
		return nil // No migrations to rollback
	}

	// Group by batch and rollback
	batchGroups := make(map[int][]Migration)
	for _, migration := range migrations {
		batchGroups[migration.Batch] = append(batchGroups[migration.Batch], migration)
	}

	// Sort batches in descending order
	var batches []int
	for batch := range batchGroups {
		batches = append(batches, batch)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(batches)))

	// Rollback batches
	for _, batch := range batches {
		if err := m.rollbackBatch(batchGroups[batch]); err != nil {
			return fmt.Errorf("failed to rollback batch %d: %w", batch, err)
		}
		steps--
		if steps <= 0 {
			break
		}
	}

	return nil
}

// GetMigrationStatus returns the status of all migrations
func (m *MigrationManager) GetMigrationStatus() ([]*MigrationStatus, error) {
	// Get all migration files
	allMigrations, err := m.getAllMigrationFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get executed migrations
	var executedMigrations []Migration
	if err := m.db.Default().Find(&executedMigrations).Error; err != nil {
		// If migrations table doesn't exist, all migrations are pending
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "doesn't exist") {
			// Return all migrations as pending
			var status []*MigrationStatus
			for _, migration := range allMigrations {
				status = append(status, &MigrationStatus{
					Name:      migration.Name,
					Timestamp: migration.Timestamp,
					Status:    "Pending",
				})
			}
			return status, nil
		}
		return nil, fmt.Errorf("failed to get executed migrations: %w", err)
	}

	// Create map of executed migrations
	executedMap := make(map[string]Migration)
	for _, migration := range executedMigrations {
		executedMap[migration.Migration] = migration
	}

	// Build status list
	var status []*MigrationStatus
	for _, migration := range allMigrations {
		s := &MigrationStatus{
			Name:      migration.Name,
			Timestamp: migration.Timestamp,
			Status:    "Pending",
		}

		if executed, exists := executedMap[migration.Name]; exists {
			s.Status = "Executed"
			s.Batch = executed.Batch
			s.ExecutedAt = executed.CreatedAt
		}

		status = append(status, s)
	}

	return status, nil
}

// MigrationStatus represents the status of a migration
type MigrationStatus struct {
	Name       string    `json:"name"`
	Timestamp  string    `json:"timestamp"`
	Status     string    `json:"status"` // "Pending" or "Executed"
	Batch      int       `json:"batch,omitempty"`
	ExecutedAt time.Time `json:"executed_at,omitempty"`
}

// getAllMigrationFiles reads all migration files from the migrations directory
func (m *MigrationManager) getAllMigrationFiles() ([]*MigrationFile, error) {
	var migrations []*MigrationFile

	err := filepath.WalkDir(m.migrationsPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}

		migration, err := m.parseMigrationFile(path)
		if err != nil {
			return fmt.Errorf("failed to parse migration file %s: %w", path, err)
		}

		migrations = append(migrations, migration)
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort migrations by timestamp
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Timestamp < migrations[j].Timestamp
	})

	return migrations, nil
}

// parseMigrationFile parses a migration file and extracts up/down SQL
func (m *MigrationManager) parseMigrationFile(path string) (*MigrationFile, error) {
	// Extract migration name from filename
	filename := filepath.Base(path)
	name := strings.TrimSuffix(filename, ".sql")

	// Extract timestamp from filename
	timestampRegex := regexp.MustCompile(`^(\d{8}_\d{6})_`)
	matches := timestampRegex.FindStringSubmatch(filename)
	var timestamp string
	if len(matches) > 1 {
		timestamp = matches[1]
	}

	// Read file content
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read migration file: %w", err)
	}

	// Parse up and down SQL
	upSQL, downSQL := m.parseMigrationContent(string(content))

	return &MigrationFile{
		Name:      name,
		Path:      path,
		Timestamp: timestamp,
		UpSQL:     upSQL,
		DownSQL:   downSQL,
	}, nil
}

// parseMigrationContent parses migration content to extract up and down SQL
func (m *MigrationManager) parseMigrationContent(content string) (string, string) {
	var upSQL, downSQL strings.Builder
	var currentSection *strings.Builder

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lowerLine := strings.ToLower(line)

		// Check for section markers (support both custom and goose formats)
		if strings.Contains(lowerLine, "up migration") ||
			strings.Contains(lowerLine, "-- up") ||
			strings.Contains(lowerLine, "-- +goose up") {
			currentSection = &upSQL
			continue
		} else if strings.Contains(lowerLine, "down migration") ||
			strings.Contains(lowerLine, "-- down") ||
			strings.Contains(lowerLine, "-- +goose down") ||
			strings.Contains(lowerLine, "rollback") {
			currentSection = &downSQL
			continue
		}

		// Skip goose control comments and empty lines
		if line == "" ||
			strings.HasPrefix(line, "-- +goose") ||
			(strings.HasPrefix(line, "--") && currentSection == nil) {
			if currentSection != nil && !strings.HasPrefix(line, "-- +goose") {
				currentSection.WriteString(line + "\n")
			}
			continue
		}

		// If no section is set yet, assume it's up migration
		if currentSection == nil {
			currentSection = &upSQL
		}

		currentSection.WriteString(line + "\n")
	}

	return strings.TrimSpace(upSQL.String()), strings.TrimSpace(downSQL.String())
}

// runSingleMigration runs a single migration
func (m *MigrationManager) runSingleMigration(tx *gorm.DB, migration *MigrationFile, batch int) error {
	// Execute up SQL
	if migration.UpSQL != "" {
		if err := tx.Exec(migration.UpSQL).Error; err != nil {
			return fmt.Errorf("failed to execute up migration '%s': %w\nSQL:\n%s",
				migration.Name, err, migration.UpSQL)
		}
	}

	// Record migration in database
	migrationRecord := Migration{
		ID:        ulid.Make().String(),
		Migration: migration.Name,
		Batch:     batch,
		CreatedAt: time.Now(),
	}

	if err := tx.Create(&migrationRecord).Error; err != nil {
		return fmt.Errorf("failed to record migration '%s': %w", migration.Name, err)
	}

	return nil
}

// rollbackBatch rolls back a batch of migrations
func (m *MigrationManager) rollbackBatch(migrations []Migration) error {
	return m.db.Default().Transaction(func(tx *gorm.DB) error {
		// Sort migrations in reverse order for rollback
		sort.Slice(migrations, func(i, j int) bool {
			return migrations[i].CreatedAt.After(migrations[j].CreatedAt)
		})

		for _, migration := range migrations {
			if err := m.rollbackSingleMigration(tx, &migration); err != nil {
				return fmt.Errorf("failed to rollback migration %s: %w", migration.Migration, err)
			}
		}
		return nil
	})
}

// rollbackSingleMigration rolls back a single migration
func (m *MigrationManager) rollbackSingleMigration(tx *gorm.DB, migration *Migration) error {
	// Get migration file
	migrationFile, err := m.getMigrationFileByName(migration.Migration)
	if err != nil {
		return fmt.Errorf("failed to get migration file: %w", err)
	}

	// Execute down SQL
	if migrationFile.DownSQL != "" {
		if err := tx.Exec(migrationFile.DownSQL).Error; err != nil {
			return fmt.Errorf("failed to execute down migration: %w", err)
		}
	}

	// Remove migration record
	if err := tx.Delete(migration).Error; err != nil {
		return fmt.Errorf("failed to remove migration record: %w", err)
	}

	return nil
}

// getMigrationFileByName gets a migration file by name
func (m *MigrationManager) getMigrationFileByName(name string) (*MigrationFile, error) {
	allMigrations, err := m.getAllMigrationFiles()
	if err != nil {
		return nil, err
	}

	for _, migration := range allMigrations {
		if migration.Name == name {
			return migration, nil
		}
	}

	return nil, fmt.Errorf("migration file not found: %s", name)
}

// getNextBatchNumber gets the next batch number
func (m *MigrationManager) getNextBatchNumber() (int, error) {
	var lastMigration Migration
	if err := m.db.Default().Order("batch DESC").First(&lastMigration).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 1, nil
		}
		return 0, err
	}
	return lastMigration.Batch + 1, nil
}

// FreshMigrations drops all tables and runs all migrations
func (m *MigrationManager) FreshMigrations() error {
	// Wipe database first
	if err := m.WipeDatabase(false, false); err != nil {
		return fmt.Errorf("failed to wipe database: %w", err)
	}

	// Run all migrations
	return m.RunMigrations()
}

// SetIsolated sets whether migrations should run in isolated transactions
func (m *MigrationManager) SetIsolated(isolated bool) {
	m.isolated = isolated
}

// RunMigrationsWithProgress runs migrations with progress callback
func (m *MigrationManager) RunMigrationsWithProgress(migrations []*MigrationFile, progressCallback func(*MigrationFile, int, int)) error {
	// Ensure migrations table exists
	if err := m.CreateMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get next batch number
	batch, err := m.getNextBatchNumber()
	if err != nil {
		return fmt.Errorf("failed to get next batch number: %w", err)
	}

	// Run migrations
	if m.isolated {
		// Run each migration in its own transaction
		for i, migration := range migrations {
			if progressCallback != nil {
				progressCallback(migration, i, len(migrations))
			}

			if err := m.db.Default().Transaction(func(tx *gorm.DB) error {
				return m.runSingleMigration(tx, migration, batch)
			}); err != nil {
				return fmt.Errorf("failed to run migration %s: %w", migration.Name, err)
			}
		}
	} else {
		// Run all migrations in a single transaction
		return m.db.Default().Transaction(func(tx *gorm.DB) error {
			for i, migration := range migrations {
				if progressCallback != nil {
					progressCallback(migration, i, len(migrations))
				}

				if err := m.runSingleMigration(tx, migration, batch); err != nil {
					return fmt.Errorf("failed to run migration %s: %w", migration.Name, err)
				}
			}
			return nil
		})
	}

	return nil
}

// GetMigrationsToRollback gets migrations to rollback
func (m *MigrationManager) GetMigrationsToRollback(steps int) ([]*Migration, error) {
	if steps <= 0 {
		steps = 1
	}

	// Get distinct batch numbers in descending order
	var batches []int
	if err := m.db.Default().Model(&Migration{}).
		Select("DISTINCT batch").
		Order("batch DESC").
		Limit(steps).
		Pluck("batch", &batches).Error; err != nil {
		return nil, fmt.Errorf("failed to get migration batches: %w", err)
	}

	if len(batches) == 0 {
		return nil, nil
	}

	// Get migrations from these batches
	var migrations []*Migration
	if err := m.db.Default().Where("batch IN ?", batches).
		Order("batch DESC, created_at DESC").
		Find(&migrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get migrations to rollback: %w", err)
	}

	return migrations, nil
}

// RollbackMigrationsWithProgress rolls back migrations with progress callback
func (m *MigrationManager) RollbackMigrationsWithProgress(migrations []*Migration, progressCallback func(*Migration, int, int)) error {
	if len(migrations) == 0 {
		return nil
	}

	// Group by batch and rollback in reverse order
	batchGroups := make(map[int][]*Migration)
	for _, migration := range migrations {
		batchGroups[migration.Batch] = append(batchGroups[migration.Batch], migration)
	}

	// Sort batches in descending order
	var batches []int
	for batch := range batchGroups {
		batches = append(batches, batch)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(batches)))

	// Rollback batches
	totalProcessed := 0
	for _, batch := range batches {
		batchMigrations := batchGroups[batch]

		// Sort migrations in reverse order within batch
		sort.Slice(batchMigrations, func(i, j int) bool {
			return batchMigrations[i].CreatedAt.After(batchMigrations[j].CreatedAt)
		})

		// Rollback this batch
		if err := m.db.Default().Transaction(func(tx *gorm.DB) error {
			for _, migration := range batchMigrations {
				if progressCallback != nil {
					progressCallback(migration, totalProcessed, len(migrations))
				}

				if err := m.rollbackSingleMigration(tx, migration); err != nil {
					return fmt.Errorf("failed to rollback migration %s: %w", migration.Migration, err)
				}
				totalProcessed++
			}
			return nil
		}); err != nil {
			return err
		}
	}

	return nil
}

// GetMigrationFileByName gets a migration file by name (public method)
func (m *MigrationManager) GetMigrationFileByName(name string) (*MigrationFile, error) {
	return m.getMigrationFileByName(name)
}

// WipeDatabase drops all tables, views, and types
func (m *MigrationManager) WipeDatabase(dropViews, dropTypes bool) error {
	return m.db.Default().Transaction(func(tx *gorm.DB) error {
		// Drop all tables
		var tables []string
		if err := tx.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public'").Scan(&tables).Error; err != nil {
			return fmt.Errorf("failed to get table names: %w", err)
		}

		for _, table := range tables {
			if err := tx.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table)).Error; err != nil {
				return fmt.Errorf("failed to drop table %s: %w", table, err)
			}
		}

		// Drop views if requested
		if dropViews {
			var views []string
			if err := tx.Raw("SELECT viewname FROM pg_views WHERE schemaname = 'public'").Scan(&views).Error; err != nil {
				return fmt.Errorf("failed to get view names: %w", err)
			}

			for _, view := range views {
				if err := tx.Exec(fmt.Sprintf("DROP VIEW IF EXISTS %s CASCADE", view)).Error; err != nil {
					return fmt.Errorf("failed to drop view %s: %w", view, err)
				}
			}
		}

		// Drop types if requested
		if dropTypes {
			var types []string
			if err := tx.Raw("SELECT typname FROM pg_type WHERE typnamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'public') AND typtype = 'e'").Scan(&types).Error; err != nil {
				return fmt.Errorf("failed to get type names: %w", err)
			}

			for _, typeName := range types {
				if err := tx.Exec(fmt.Sprintf("DROP TYPE IF EXISTS %s CASCADE", typeName)).Error; err != nil {
					return fmt.Errorf("failed to drop type %s: %w", typeName, err)
				}
			}
		}

		return nil
	})
}
