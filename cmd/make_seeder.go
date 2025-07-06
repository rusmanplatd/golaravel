package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var makeSeederCmd = &cobra.Command{
	Use:   "seeder [name]",
	Short: "Generate a seeder file",
	Long:  "Generate a new database seeder file with factory integration.",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeSeeder,
}

func init() {
	makeCmd.AddCommand(makeSeederCmd)
}

func runMakeSeeder(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Seeder"
	if !strings.HasSuffix(name, "Seeder") {
		name += "Seeder"
	}

	// Ensure seeders directory exists
	seedersDir := "database/seeders"
	if err := os.MkdirAll(seedersDir, 0755); err != nil {
		return fmt.Errorf("failed to create seeders directory: %w", err)
	}

	// Check if file already exists
	filename := strings.ToLower(strings.ReplaceAll(name, "Seeder", "")) + "_seeder.go"
	filePath := filepath.Join(seedersDir, filename)
	if checkFileExists(filePath) {
		printError(fmt.Sprintf("Seeder file %s already exists", filename))
		return fmt.Errorf("seeder file already exists")
	}

	// Generate seeder content
	seederContent := generateSeederContent(name)

	// Write seeder file
	if err := os.WriteFile(filePath, []byte(seederContent), 0644); err != nil {
		return fmt.Errorf("failed to write seeder file: %w", err)
	}

	printSuccess(fmt.Sprintf("Generated seeder: %s", filePath))
	return nil
}

func generateSeederContent(seederName string) string {
	// Extract model name from seeder name
	modelName := strings.TrimSuffix(seederName, "Seeder")

	tmpl := `package seeders

import (
	"fmt"
	"log"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// {{.SeederName}} seeds the {{.ModelName}} table
type {{.SeederName}} struct {
	db *database.Database
}

// New{{.SeederName}} creates a new {{.SeederName}} instance
func New{{.SeederName}}(db *database.Database) *{{.SeederName}} {
	return &{{.SeederName}}{
		db: db,
	}
}

// Run executes the seeder
func (s *{{.SeederName}}) Run() error {
	log.Println("Seeding {{.ModelName}} table...")

	// Example: Create multiple records using factory
	factory := factories.New{{.ModelName}}Factory()
	
	// Create 10 {{.ModelName}} records
	for i := 0; i < 10; i++ {
		{{.ModelNameLower}} := factory.Make()
		if err := s.db.Default().Create(&{{.ModelNameLower}}).Error; err != nil {
			return fmt.Errorf("failed to create {{.ModelNameLower}}: %w", err)
		}
	}

	// Example: Create specific records
	specific{{.ModelName}} := &models.{{.ModelName}}{
		// Set specific field values here
		// Name:        "Example {{.ModelName}}",
		// Description: "This is an example {{.ModelNameLower}}",
		// IsActive:    true,
	}
	
	if err := s.db.Default().Create(specific{{.ModelName}}).Error; err != nil {
		return fmt.Errorf("failed to create specific {{.ModelNameLower}}: %w", err)
	}

	log.Printf("Successfully seeded {{.ModelName}} table with records")
	return nil
}

// Rollback removes seeded data (optional)
func (s *{{.SeederName}}) Rollback() error {
	log.Println("Rolling back {{.ModelName}} seeder...")
	
	// Example: Remove all records created by this seeder
	// Be careful with this in production!
	if err := s.db.Default().Where("1 = 1").Delete(&models.{{.ModelName}}{}).Error; err != nil {
		return fmt.Errorf("failed to rollback {{.ModelNameLower}} seeder: %w", err)
	}

	log.Println("Successfully rolled back {{.ModelName}} seeder")
	return nil
}

// GetName returns the seeder name
func (s *{{.SeederName}}) GetName() string {
	return "{{.SeederName}}"
}

// GetDependencies returns seeders that should run before this one
func (s *{{.SeederName}}) GetDependencies() []string {
	return []string{
		// Add seeder dependencies here
		// Example: "UserSeeder", "RoleSeeder"
	}
}
`

	t := template.Must(template.New("seeder").Parse(tmpl))
	var result strings.Builder
	t.Execute(&result, map[string]string{
		"SeederName":     seederName,
		"ModelName":      modelName,
		"ModelNameLower": strings.ToLower(modelName),
	})
	return result.String()
}
