package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var makeServiceCmd = &cobra.Command{
	Use:   "make:service [name]",
	Short: "Create a new service",
	Long:  `Create a new service with optional model binding, repository injection, and interface generation.`,
	Args:  cobra.ExactArgs(1),
	Run:   runMakeService,
}

var (
	serviceModel      string
	serviceRepository string
	serviceInterface  bool
	serviceSingleton  bool
)

func init() {
	makeServiceCmd.Flags().StringVar(&serviceModel, "model", "", "Generate service for specific model")
	makeServiceCmd.Flags().StringVar(&serviceRepository, "repository", "", "Inject repository into service")
	makeServiceCmd.Flags().BoolVar(&serviceInterface, "interface", false, "Generate service interface")
	makeServiceCmd.Flags().BoolVar(&serviceSingleton, "singleton", false, "Register service as singleton")
}

func runMakeService(cmd *cobra.Command, args []string) {
	name := args[0]

	// Ensure name ends with Service
	if !strings.HasSuffix(name, "Service") {
		name += "Service"
	}

	servicePath := filepath.Join("app", "services", strings.ToLower(name)+".go")

	// Check if service already exists
	if _, err := os.Stat(servicePath); err == nil {
		fmt.Printf("Service %s already exists!\n", name)
		return
	}

	// Create service directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(servicePath), 0755); err != nil {
		fmt.Printf("Error creating service directory: %v\n", err)
		return
	}

	// Generate service content
	content, err := generateServiceContent(name)
	if err != nil {
		fmt.Printf("Error generating service content: %v\n", err)
		return
	}

	// Write service file
	if err := os.WriteFile(servicePath, []byte(content), 0644); err != nil {
		fmt.Printf("Error writing service file: %v\n", err)
		return
	}

	fmt.Printf("Service %s created successfully.\n", name)

	// Generate related files if requested
	if serviceModel != "" {
		generateModelIfNotExists(serviceModel)
	}

	if serviceRepository != "" {
		generateRepositoryIfNotExists(serviceRepository)
	}
}

func generateServiceContent(name string) (string, error) {
	var tmpl *template.Template
	var err error

	if serviceModel != "" {
		tmpl, err = template.New("model-service").Parse(modelServiceTemplate)
	} else {
		tmpl, err = template.New("basic-service").Parse(basicServiceTemplate)
	}

	if err != nil {
		return "", err
	}

	data := struct {
		Name       string
		Model      string
		Repository string
		Interface  bool
		Singleton  bool
	}{
		Name:       name,
		Model:      serviceModel,
		Repository: serviceRepository,
		Interface:  serviceInterface,
		Singleton:  serviceSingleton,
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func generateRepositoryIfNotExists(repositoryName string) {
	repositoryPath := filepath.Join("app", "repositories", strings.ToLower(repositoryName)+"_repository.go")
	if _, err := os.Stat(repositoryPath); err == nil {
		return // Repository already exists
	}

	fmt.Printf("Generating repository %s...\n", repositoryName)
	// This would call the make:repository command
}

// Service templates

const basicServiceTemplate = `package services

import (
	{{if .Repository}}"github.com/rusman-plat-d/golaravel/app/repositories"{{end}}
	{{if .Model}}"github.com/rusman-plat-d/golaravel/app/models"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

{{if .Interface}}// {{.Name}}Interface defines the service contract
type {{.Name}}Interface interface {
	// TODO: Define your service methods here
	GetData() (interface{}, error)
	ProcessData(data interface{}) error
}{{end}}

// {{.Name}} handles business logic
type {{.Name}} struct {
	{{if .Repository}}{{.Repository}}Repository repositories.{{.Repository}}RepositoryInterface{{end}}
	logger logger.Logger
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Repository}}{{.Repository}}Repository repositories.{{.Repository}}RepositoryInterface, {{end}}logger logger.Logger) {{if .Interface}}{{.Name}}Interface{{else}}*{{.Name}}{{end}} {
	return &{{.Name}}{
		{{if .Repository}}{{.Repository}}Repository: {{.Repository}}Repository,{{end}}
		logger: logger,
	}
}

// GetData retrieves data
func (s *{{.Name}}) GetData() (interface{}, error) {
	s.logger.Debug("Getting data from {{.Name}}")
	
	// TODO: Implement your business logic here
	{{if .Repository}}
	// Example: Use repository to get data
	// return s.{{.Repository}}Repository.GetAll()
	{{end}}
	
	return nil, nil
}

// ProcessData processes data
func (s *{{.Name}}) ProcessData(data interface{}) error {
	s.logger.Debug("Processing data in {{.Name}}")
	
	// TODO: Implement your business logic here
	{{if .Repository}}
	// Example: Use repository to save data
	// return s.{{.Repository}}Repository.Create(data)
	{{end}}
	
	return nil
}
`

const modelServiceTemplate = `package services

import (
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/models"
	{{if .Repository}}"github.com/rusman-plat-d/golaravel/app/repositories"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

{{if .Interface}}// {{.Name}}Interface defines the service contract
type {{.Name}}Interface interface {
	GetAll() ([]models.{{.Model}}, error)
	GetByID(id string) (*models.{{.Model}}, error)
	Create(data *models.{{.Model}}) (*models.{{.Model}}, error)
	Update(id string, data *models.{{.Model}}) (*models.{{.Model}}, error)
	Delete(id string) error
	GetPaginated(page, limit int) ([]models.{{.Model}}, int, error)
}{{end}}

// {{.Name}} handles {{.Model}} business logic
type {{.Name}} struct {
	{{if .Repository}}{{.Repository}}Repository repositories.{{.Repository}}RepositoryInterface{{end}}
	logger logger.Logger
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Repository}}{{.Repository}}Repository repositories.{{.Repository}}RepositoryInterface, {{end}}logger logger.Logger) {{if .Interface}}{{.Name}}Interface{{else}}*{{.Name}}{{end}} {
	return &{{.Name}}{
		{{if .Repository}}{{.Repository}}Repository: {{.Repository}}Repository,{{end}}
		logger: logger,
	}
}

// GetAll retrieves all {{.Model}} records
func (s *{{.Name}}) GetAll() ([]models.{{.Model}}, error) {
	s.logger.Debug("Getting all {{.Model}} records")
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.GetAll()
	{{else}}
	// TODO: Implement database query
	return []models.{{.Model}}{}, nil
	{{end}}
}

// GetByID retrieves a {{.Model}} by ID
func (s *{{.Name}}) GetByID(id string) (*models.{{.Model}}, error) {
	s.logger.Debug("Getting {{.Model}} by ID", logger.String("id", id))
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.GetByID(id)
	{{else}}
	// TODO: Implement database query
	return nil, fmt.Errorf("{{.Model}} not found")
	{{end}}
}

// Create creates a new {{.Model}}
func (s *{{.Name}}) Create(data *models.{{.Model}}) (*models.{{.Model}}, error) {
	s.logger.Debug("Creating new {{.Model}}")
	
	// TODO: Add validation logic here
	if err := s.validate(data); err != nil {
		return nil, err
	}
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.Create(data)
	{{else}}
	// TODO: Implement database creation
	return data, nil
	{{end}}
}

// Update updates an existing {{.Model}}
func (s *{{.Name}}) Update(id string, data *models.{{.Model}}) (*models.{{.Model}}, error) {
	s.logger.Debug("Updating {{.Model}}", logger.String("id", id))
	
	// TODO: Add validation logic here
	if err := s.validate(data); err != nil {
		return nil, err
	}
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.Update(id, data)
	{{else}}
	// TODO: Implement database update
	return data, nil
	{{end}}
}

// Delete deletes a {{.Model}}
func (s *{{.Name}}) Delete(id string) error {
	s.logger.Debug("Deleting {{.Model}}", logger.String("id", id))
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.Delete(id)
	{{else}}
	// TODO: Implement database deletion
	return nil
	{{end}}
}

// GetPaginated retrieves paginated {{.Model}} records
func (s *{{.Name}}) GetPaginated(page, limit int) ([]models.{{.Model}}, int, error) {
	s.logger.Debug("Getting paginated {{.Model}} records", 
		logger.Int("page", page), 
		logger.Int("limit", limit))
	
	{{if .Repository}}
	return s.{{.Repository}}Repository.GetPaginated(page, limit)
	{{else}}
	// TODO: Implement paginated database query
	return []models.{{.Model}}{}, 0, nil
	{{end}}
}

// validate validates {{.Model}} data
func (s *{{.Name}}) validate(data *models.{{.Model}}) error {
	// TODO: Implement validation logic
	// You can use the validation package here
	
	if data == nil {
		return fmt.Errorf("{{.Model}} data cannot be nil")
	}
	
	return nil
}

// Business logic methods

// Process{{.Model}} processes {{.Model}} with business logic
func (s *{{.Name}}) Process{{.Model}}(data *models.{{.Model}}) error {
	s.logger.Debug("Processing {{.Model}} with business logic")
	
	// TODO: Implement your specific business logic here
	// Examples:
	// - Send notifications
	// - Update related records
	// - Trigger events
	// - Calculate derived values
	
	return nil
}

// Validate{{.Model}}Rules validates {{.Model}} against business rules
func (s *{{.Name}}) Validate{{.Model}}Rules(data *models.{{.Model}}) error {
	s.logger.Debug("Validating {{.Model}} business rules")
	
	// TODO: Implement business rule validation
	// Examples:
	// - Check permissions
	// - Validate business constraints
	// - Check data integrity
	
	return nil
}
`
