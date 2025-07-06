package database

import (
	"fmt"
	"log"
	"sort"
	"strings"
)

// Seeder interface defines methods that all seeders must implement
type Seeder interface {
	// Run executes the seeder
	Run() error
	// Rollback removes seeded data (optional)
	Rollback() error
	// GetName returns the seeder name
	GetName() string
	// GetDependencies returns seeders that should run before this one
	GetDependencies() []string
}

// SeederManager manages database seeders
type SeederManager struct {
	db      *Database
	seeders map[string]Seeder
	logger  *log.Logger
}

// NewSeederManager creates a new seeder manager
func NewSeederManager(db *Database, logger *log.Logger) *SeederManager {
	if logger == nil {
		logger = log.Default()
	}

	return &SeederManager{
		db:      db,
		seeders: make(map[string]Seeder),
		logger:  logger,
	}
}

// Register registers a seeder
func (sm *SeederManager) Register(seeder Seeder) {
	sm.seeders[seeder.GetName()] = seeder
}

// RegisterMany registers multiple seeders
func (sm *SeederManager) RegisterMany(seeders ...Seeder) {
	for _, seeder := range seeders {
		sm.Register(seeder)
	}
}

// Run runs all registered seeders in dependency order
func (sm *SeederManager) Run() error {
	if len(sm.seeders) == 0 {
		sm.logger.Println("No seeders registered")
		return nil
	}

	// Get execution order
	order, err := sm.resolveDependencies()
	if err != nil {
		return fmt.Errorf("failed to resolve seeder dependencies: %w", err)
	}

	sm.logger.Printf("Running %d seeders in order: %s", len(order), strings.Join(order, ", "))

	// Run seeders in order
	for _, seederName := range order {
		seeder := sm.seeders[seederName]
		sm.logger.Printf("Running seeder: %s", seederName)

		if err := seeder.Run(); err != nil {
			return fmt.Errorf("failed to run seeder %s: %w", seederName, err)
		}

		sm.logger.Printf("Completed seeder: %s", seederName)
	}

	sm.logger.Println("All seeders completed successfully")
	return nil
}

// RunSeeder runs a specific seeder by name
func (sm *SeederManager) RunSeeder(name string) error {
	seeder, exists := sm.seeders[name]
	if !exists {
		return fmt.Errorf("seeder not found: %s", name)
	}

	sm.logger.Printf("Running seeder: %s", name)

	if err := seeder.Run(); err != nil {
		return fmt.Errorf("failed to run seeder %s: %w", name, err)
	}

	sm.logger.Printf("Completed seeder: %s", name)
	return nil
}

// Rollback rolls back all seeders in reverse order
func (sm *SeederManager) Rollback() error {
	if len(sm.seeders) == 0 {
		sm.logger.Println("No seeders registered")
		return nil
	}

	// Get execution order and reverse it
	order, err := sm.resolveDependencies()
	if err != nil {
		return fmt.Errorf("failed to resolve seeder dependencies: %w", err)
	}

	// Reverse the order for rollback
	for i := len(order) - 1; i >= 0; i-- {
		seederName := order[i]
		seeder := sm.seeders[seederName]

		sm.logger.Printf("Rolling back seeder: %s", seederName)

		if err := seeder.Rollback(); err != nil {
			sm.logger.Printf("Warning: Failed to rollback seeder %s: %v", seederName, err)
			// Continue with other rollbacks even if one fails
		} else {
			sm.logger.Printf("Rolled back seeder: %s", seederName)
		}
	}

	sm.logger.Println("All seeders rolled back")
	return nil
}

// GetRegisteredSeeders returns all registered seeder names
func (sm *SeederManager) GetRegisteredSeeders() []string {
	var names []string
	for name := range sm.seeders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// resolveDependencies resolves seeder dependencies using topological sort
func (sm *SeederManager) resolveDependencies() ([]string, error) {
	// Build dependency graph
	graph := make(map[string][]string)
	inDegree := make(map[string]int)

	// Initialize all seeders
	for name := range sm.seeders {
		graph[name] = []string{}
		inDegree[name] = 0
	}

	// Build edges
	for name, seeder := range sm.seeders {
		dependencies := seeder.GetDependencies()
		for _, dep := range dependencies {
			// Check if dependency exists
			if _, exists := sm.seeders[dep]; !exists {
				return nil, fmt.Errorf("seeder %s depends on non-existent seeder %s", name, dep)
			}

			graph[dep] = append(graph[dep], name)
			inDegree[name]++
		}
	}

	// Topological sort using Kahn's algorithm
	var queue []string
	var result []string

	// Find all nodes with no incoming edges
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	// Process queue
	for len(queue) > 0 {
		// Remove first element
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Update neighbors
		for _, neighbor := range graph[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// Check for cycles
	if len(result) != len(sm.seeders) {
		return nil, fmt.Errorf("circular dependency detected in seeders")
	}

	return result, nil
}

// BaseSeeder provides common functionality for seeders
type BaseSeeder struct {
	name         string
	dependencies []string
	db           *Database
	logger       *log.Logger
}

// NewBaseSeeder creates a new base seeder
func NewBaseSeeder(name string, db *Database, logger *log.Logger) *BaseSeeder {
	if logger == nil {
		logger = log.Default()
	}

	return &BaseSeeder{
		name:         name,
		dependencies: []string{},
		db:           db,
		logger:       logger,
	}
}

// GetName returns the seeder name
func (bs *BaseSeeder) GetName() string {
	return bs.name
}

// GetDependencies returns the seeder dependencies
func (bs *BaseSeeder) GetDependencies() []string {
	return bs.dependencies
}

// SetDependencies sets the seeder dependencies
func (bs *BaseSeeder) SetDependencies(deps ...string) {
	bs.dependencies = deps
}

// GetDB returns the database instance
func (bs *BaseSeeder) GetDB() *Database {
	return bs.db
}

// GetLogger returns the logger instance
func (bs *BaseSeeder) GetLogger() *log.Logger {
	return bs.logger
}

// Run should be implemented by concrete seeders
func (bs *BaseSeeder) Run() error {
	return fmt.Errorf("run method not implemented for seeder %s", bs.name)
}

// Rollback should be implemented by concrete seeders
func (bs *BaseSeeder) Rollback() error {
	bs.logger.Printf("No rollback implementation for seeder %s", bs.name)
	return nil
}
