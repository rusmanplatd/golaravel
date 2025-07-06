package seeders

import (
	"log"

	"github.com/rusman-plat-d/golaravel/internal/database"
)

// SampleSeeder demonstrates how to create a seeder
type SampleSeeder struct {
	*database.BaseSeeder
}

// NewSampleSeeder creates a new sample seeder
func NewSampleSeeder(db *database.Database, logger *log.Logger) *SampleSeeder {
	baseSeeder := database.NewBaseSeeder("SampleSeeder", db, logger)

	return &SampleSeeder{
		BaseSeeder: baseSeeder,
	}
}

// Run executes the sample seeder
func (s *SampleSeeder) Run() error {
	s.GetLogger().Println("Running SampleSeeder...")

	// Example: Create sample data
	// You would typically use factories here
	// factory := factories.NewUserFactory()
	// users, err := factory.CreateMany(10)
	// if err != nil {
	//     return fmt.Errorf("failed to create sample users: %w", err)
	// }

	s.GetLogger().Println("Sample seeder completed - add your seeding logic here")
	return nil
}

// Rollback removes sample data
func (s *SampleSeeder) Rollback() error {
	s.GetLogger().Println("Rolling back SampleSeeder...")

	// Example: Remove sample data
	// db := s.GetDB().Default()
	// if err := db.Where("email LIKE ?", "%@example.com").Delete(&models.User{}).Error; err != nil {
	//     return fmt.Errorf("failed to rollback sample users: %w", err)
	// }

	s.GetLogger().Println("Sample seeder rollback completed")
	return nil
}
