package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"
)

var makeCmd = &cobra.Command{
	Use:   "make",
	Short: "Generate code files",
	Long:  `Generate various code files like controllers, models, middleware, etc.`,
}

var makeModelCmd = &cobra.Command{
	Use:   "model [name]",
	Short: "Generate a model",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeModel,
}

var makeMiddlewareCmd = &cobra.Command{
	Use:   "middleware [name]",
	Short: "Generate middleware",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeMiddleware,
}

var makeServiceCmd = &cobra.Command{
	Use:   "service [name]",
	Short: "Generate a service",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeService,
}

var makeRepositoryCmd = &cobra.Command{
	Use:   "repository [name]",
	Short: "Generate a repository",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeRepository,
}

var makeRequestCmd = &cobra.Command{
	Use:   "request [name]",
	Short: "Generate a request validation struct",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeRequest,
}

var makeResourceCmd = &cobra.Command{
	Use:   "resource [name]",
	Short: "Generate a resource transformation struct",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeResource,
}

var makeSeederCmd = &cobra.Command{
	Use:   "seeder [name]",
	Short: "Generate a database seeder",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeSeeder,
}

var makeMigrationCmd = &cobra.Command{
	Use:   "make:migration [name]",
	Short: "Generate a database migration",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeMigration,
}

var makeObserverCmd = &cobra.Command{
	Use:   "observer [name]",
	Short: "Generate a model observer",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeObserver,
}

var makeControllerCmd = &cobra.Command{
	Use:   "controller [name]",
	Short: "Generate a controller",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeController,
}

var makeProviderCmd = &cobra.Command{
	Use:   "provider [name]",
	Short: "Generate a service provider",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeProvider,
}

var makeJobCmd = &cobra.Command{
	Use:   "job [name]",
	Short: "Generate a job",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeJob,
}

var makeListenerCmd = &cobra.Command{
	Use:   "listener [name]",
	Short: "Generate an event listener",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeListener,
}

var makeEventCmd = &cobra.Command{
	Use:   "event [name]",
	Short: "Generate an event",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeEvent,
}

var makePolicyCmd = &cobra.Command{
	Use:   "policy [name]",
	Short: "Generate a policy",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakePolicy,
}

var makeNotificationCmd = &cobra.Command{
	Use:   "notification [name]",
	Short: "Generate a notification",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeNotification,
}

var makeCommandCmd = &cobra.Command{
	Use:   "command [name]",
	Short: "Generate a console command",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeCommand,
}

func init() {
	makeCmd.AddCommand(makeModelCmd)
	makeCmd.AddCommand(makeControllerCmd)
	makeCmd.AddCommand(makeMiddlewareCmd)
	makeCmd.AddCommand(makeServiceCmd)
	makeCmd.AddCommand(makeRepositoryCmd)
	makeCmd.AddCommand(makeRequestCmd)
	makeCmd.AddCommand(makeResourceCmd)
	makeCmd.AddCommand(makeSeederCmd)
	makeCmd.AddCommand(makeMigrationCmd)
	makeCmd.AddCommand(makeObserverCmd)
	makeCmd.AddCommand(makeProviderCmd)
	makeCmd.AddCommand(makeJobCmd)
	makeCmd.AddCommand(makeListenerCmd)
	makeCmd.AddCommand(makeEventCmd)
	makeCmd.AddCommand(makePolicyCmd)
	makeCmd.AddCommand(makeNotificationCmd)
	makeCmd.AddCommand(makeCommandCmd)

	// Add make:migration as a separate root command
	rootCmd.AddCommand(makeMigrationCmd)

	makeModelCmd.Flags().BoolP("migration", "m", false, "Generate migration file")
	makeControllerCmd.Flags().BoolP("resource", "r", false, "Generate resource controller")
	makeControllerCmd.Flags().BoolP("api", "a", false, "Generate API controller")
	makeResourceCmd.Flags().BoolP("collection", "c", false, "Generate collection resource")
	makeMigrationCmd.Flags().StringP("table", "t", "", "Table name for migration")
	makeMigrationCmd.Flags().BoolP("create", "c", false, "Create a new table")
	makeJobCmd.Flags().BoolP("sync", "s", false, "Generate synchronous job")
	makeListenerCmd.Flags().StringP("event", "e", "", "Event class that listener handles")
	makeProviderCmd.Flags().BoolP("defer", "d", false, "Generate deferred service provider")
}

func runMakeModel(cmd *cobra.Command, args []string) error {
	name := args[0]
	migration, _ := cmd.Flags().GetBool("migration")

	err := generateFile("app/models", name+".go", modelTemplate, map[string]interface{}{
		"Name": name,
	})

	if err != nil {
		return err
	}

	if migration {
		printInfo("Migration generation not yet implemented")
	}

	return nil
}

func runMakeMiddleware(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Middleware"
	if !strings.HasSuffix(name, "Middleware") {
		name += "Middleware"
	}

	return generateFile("app/middleware", name+".go", middlewareTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeService(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Service"
	if !strings.HasSuffix(name, "Service") {
		name += "Service"
	}

	return generateFile("app/services", name+".go", serviceTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeRepository(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Repository"
	if !strings.HasSuffix(name, "Repository") {
		name += "Repository"
	}

	return generateFile("app/repositories", name+".go", repositoryTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeRequest(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Request"
	if !strings.HasSuffix(name, "Request") {
		name += "Request"
	}

	return generateFile("app/requests", name+".go", requestTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeResource(cmd *cobra.Command, args []string) error {
	name := args[0]
	collection, _ := cmd.Flags().GetBool("collection")

	// Ensure name ends with "Resource"
	if !strings.HasSuffix(name, "Resource") {
		name += "Resource"
	}

	template := resourceTemplate
	if collection {
		template = collectionResourceTemplate
	}

	return generateFile("app/resources", name+".go", template, map[string]interface{}{
		"Name":       name,
		"Collection": collection,
	})
}

func runMakeSeeder(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Seeder"
	if !strings.HasSuffix(name, "Seeder") {
		name += "Seeder"
	}

	return generateFile("database/seeders", name+".go", seederTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeMigration(cmd *cobra.Command, args []string) error {
	name := args[0]
	table, _ := cmd.Flags().GetString("table")
	create, _ := cmd.Flags().GetBool("create")

	// Generate timestamp prefix for migration file
	timestamp := time.Now().Format("20060102_150405")

	// Clean and format the migration name
	migrationName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	filename := fmt.Sprintf("%s_%s.sql", timestamp, migrationName)

	// Determine migration type and content
	var templateData map[string]interface{}
	var template string

	// Determine migration type
	migrationType := detectMigrationType(migrationName)

	if create || migrationType == "create_table" {
		// Creating a new table
		if table == "" {
			table = extractTableName(migrationName)
		}
		template = createTableMigrationTemplate
		templateData = map[string]interface{}{
			"Name":      name,
			"Table":     table,
			"Timestamp": timestamp,
		}
	} else if migrationType == "add_column" {
		// Adding column(s) to existing table
		if table == "" {
			table = extractTableName(migrationName)
		}
		template = addColumnMigrationTemplate
		templateData = map[string]interface{}{
			"Name":      name,
			"Table":     table,
			"Timestamp": timestamp,
		}
	} else if migrationType == "drop_column" {
		// Dropping column(s) from existing table
		if table == "" {
			table = extractTableName(migrationName)
		}
		template = dropColumnMigrationTemplate
		templateData = map[string]interface{}{
			"Name":      name,
			"Table":     table,
			"Timestamp": timestamp,
		}
	} else if migrationType == "add_index" {
		// Adding index to existing table
		if table == "" {
			table = extractTableName(migrationName)
		}
		template = addIndexMigrationTemplate
		templateData = map[string]interface{}{
			"Name":      name,
			"Table":     table,
			"Timestamp": timestamp,
		}
	} else {
		// Generic migration
		template = genericMigrationTemplate
		templateData = map[string]interface{}{
			"Name":      name,
			"Timestamp": timestamp,
		}
	}

	// Generate the migration file
	err := generateFile("database/migrations", filename, template, templateData)
	if err != nil {
		return err
	}

	printSuccess(fmt.Sprintf("Created migration: %s", filename))
	return nil
}

// detectMigrationType detects the type of migration based on the name
func detectMigrationType(migrationName string) string {
	if strings.HasPrefix(migrationName, "create_") && strings.HasSuffix(migrationName, "_table") {
		return "create_table"
	}

	if strings.HasPrefix(migrationName, "add_") && strings.Contains(migrationName, "_to_") {
		return "add_column"
	}

	if strings.HasPrefix(migrationName, "remove_") && strings.Contains(migrationName, "_from_") {
		return "drop_column"
	}

	if strings.HasPrefix(migrationName, "drop_") && strings.Contains(migrationName, "_from_") {
		return "drop_column"
	}

	if strings.HasPrefix(migrationName, "add_index_") || strings.Contains(migrationName, "_index") {
		return "add_index"
	}

	return "generic"
}

// extractTableName tries to extract table name from migration name
func extractTableName(migrationName string) string {
	// Handle common patterns like "create_users_table", "add_column_to_users", etc.
	if strings.HasPrefix(migrationName, "create_") && strings.HasSuffix(migrationName, "_table") {
		// Extract table name from "create_users_table"
		tableName := strings.TrimPrefix(migrationName, "create_")
		tableName = strings.TrimSuffix(tableName, "_table")
		return tableName
	}

	if strings.Contains(migrationName, "_to_") {
		// Extract table name from "add_column_to_users"
		parts := strings.Split(migrationName, "_to_")
		if len(parts) > 1 {
			return parts[len(parts)-1]
		}
	}

	if strings.Contains(migrationName, "_from_") {
		// Extract table name from "remove_column_from_users"
		parts := strings.Split(migrationName, "_from_")
		if len(parts) > 1 {
			return parts[len(parts)-1]
		}
	}

	// Default fallback
	return "table_name"
}

func runMakeObserver(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Observer"
	if !strings.HasSuffix(name, "Observer") {
		name += "Observer"
	}

	return generateFile("app/observers", name+".go", observerTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeController(cmd *cobra.Command, args []string) error {
	name := args[0]
	resource, _ := cmd.Flags().GetBool("resource")
	api, _ := cmd.Flags().GetBool("api")

	// Ensure name ends with "Controller"
	if !strings.HasSuffix(name, "Controller") {
		name += "Controller"
	}

	var template string
	var directory string

	if api {
		template = apiControllerTemplate
		directory = "app/controllers/api"
	} else {
		template = controllerTemplate
		directory = "app/controllers/web"
	}

	if resource {
		template = resourceControllerTemplate
		if api {
			directory = "app/controllers/api"
		}
	}

	return generateFile(directory, name+".go", template, map[string]interface{}{
		"Name":     name,
		"Resource": resource,
		"API":      api,
	})
}

func runMakeProvider(cmd *cobra.Command, args []string) error {
	name := args[0]
	defer_, _ := cmd.Flags().GetBool("defer")

	// Ensure name ends with "ServiceProvider"
	if !strings.HasSuffix(name, "ServiceProvider") {
		name += "ServiceProvider"
	}

	template := providerTemplate
	if defer_ {
		template = deferredProviderTemplate
	}

	return generateFile("app/providers", name+".go", template, map[string]interface{}{
		"Name":     name,
		"Deferred": defer_,
	})
}

func runMakeJob(cmd *cobra.Command, args []string) error {
	name := args[0]
	sync, _ := cmd.Flags().GetBool("sync")

	// Ensure name ends with "Job"
	if !strings.HasSuffix(name, "Job") {
		name += "Job"
	}

	template := jobTemplate
	if sync {
		template = syncJobTemplate
	}

	return generateFile("app/jobs", name+".go", template, map[string]interface{}{
		"Name": name,
		"Sync": sync,
	})
}

func runMakeListener(cmd *cobra.Command, args []string) error {
	name := args[0]
	event, _ := cmd.Flags().GetString("event")

	// Ensure name ends with "Listener"
	if !strings.HasSuffix(name, "Listener") {
		name += "Listener"
	}

	return generateFile("app/listeners", name+".go", listenerTemplate, map[string]interface{}{
		"Name":  name,
		"Event": event,
	})
}

func runMakeEvent(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Event"
	if !strings.HasSuffix(name, "Event") {
		name += "Event"
	}

	return generateFile("app/events", name+".go", eventTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakePolicy(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Policy"
	if !strings.HasSuffix(name, "Policy") {
		name += "Policy"
	}

	return generateFile("app/policies", name+".go", policyTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeNotification(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Notification"
	if !strings.HasSuffix(name, "Notification") {
		name += "Notification"
	}

	return generateFile("app/notifications", name+".go", notificationTemplate, map[string]interface{}{
		"Name": name,
	})
}

func runMakeCommand(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ensure name ends with "Command"
	if !strings.HasSuffix(name, "Command") {
		name += "Command"
	}

	return generateFile("cmd", name+".go", commandTemplate, map[string]interface{}{
		"Name": name,
	})
}

func generateFile(dir, filename string, tmpl string, data map[string]interface{}) error {
	// Ensure directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Check if file already exists
	filePath := filepath.Join(dir, filename)
	if checkFileExists(filePath) {
		printError(fmt.Sprintf("File %s already exists", filePath))
		return fmt.Errorf("file already exists")
	}

	// Parse template
	t, err := template.New("generator").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Create file
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filePath, err)
	}
	defer file.Close()

	// Execute template
	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	printSuccess(fmt.Sprintf("Generated %s", filePath))
	return nil
}

const modelTemplate = `package models

import (
	"gorm.io/gorm"
)

// {{.Name}} represents a {{.Name}} in the system
type {{.Name}} struct {
	BaseModel
	// Add your fields here
	Name        string ` + "`" + `json:"name" gorm:"not null" validate:"required,min=2,max=100"` + "`" + `
	Description string ` + "`" + `json:"description,omitempty"` + "`" + `
	IsActive    bool   ` + "`" + `json:"is_active" gorm:"default:true"` + "`" + `
}

// TableName returns the table name for the {{.Name}} model
func ({{.Name}}) TableName() string {
	return "{{.Name | lower}}s"
}

// BeforeCreate hook
func (m *{{.Name}}) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate to generate ULID
	if err := m.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}
	
	// Add custom logic here
	
	return nil
}

// BeforeUpdate hook
func (m *{{.Name}}) BeforeUpdate(tx *gorm.DB) error {
	// Add custom logic here
	return nil
}

// Add custom methods here
`

const middlewareTemplate = `package middleware

import (
	"github.com/gin-gonic/gin"
	
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// {{.Name}} is a middleware function
func {{.Name}}() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add your middleware logic here
		
		// Example: Check some condition
		// if !someCondition {
		//     helpers.Unauthorized(c, "Unauthorized")
		//     c.Abort()
		//     return
		// }
		
		// Continue to next handler
		c.Next()
	}
}
`

const serviceTemplate = `package services

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// {{.Name}}Interface defines the service interface
type {{.Name}}Interface interface {
	// Add your service methods here
	GetAll() ([]models.SomeModel, error)
	GetByID(id string) (*models.SomeModel, error)
	Create(data *models.SomeModel) error
	Update(id string, data *models.SomeModel) error
	Delete(id string) error
}

// {{.Name}} implements the {{.Name}}Interface
type {{.Name}} struct {
	repo *database.BaseRepository
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}(db *database.Database) {{.Name}}Interface {
	return &{{.Name}}{
		repo: database.NewBaseRepository(db.Default()),
	}
}

// GetAll retrieves all records
func (s *{{.Name}}) GetAll() ([]models.SomeModel, error) {
	var records []models.SomeModel
	err := s.repo.FindAll(&records)
	return records, err
}

// GetByID retrieves a record by ID
func (s *{{.Name}}) GetByID(id string) (*models.SomeModel, error) {
	var record models.SomeModel
	err := s.repo.FindByID(id, &record)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// Create creates a new record
func (s *{{.Name}}) Create(data *models.SomeModel) error {
	return s.repo.Create(data)
}

// Update updates an existing record
func (s *{{.Name}}) Update(id string, data *models.SomeModel) error {
	// Set the ID to ensure we're updating the correct record
	data.ID = id
	return s.repo.Update(data)
}

// Delete deletes a record
func (s *{{.Name}}) Delete(id string) error {
	var record models.SomeModel
	return s.repo.Delete(id, &record)
}
`

const repositoryTemplate = `package repositories

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// {{.Name}}Interface defines the repository interface
type {{.Name}}Interface interface {
	database.Repository
	// Add custom repository methods here
	FindByName(name string) (*models.SomeModel, error)
	FindActive() ([]models.SomeModel, error)
}

// {{.Name}} implements the {{.Name}}Interface
type {{.Name}} struct {
	*database.BaseRepository
	db *gorm.DB
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}(db *gorm.DB) {{.Name}}Interface {
	return &{{.Name}}{
		BaseRepository: database.NewBaseRepository(db),
		db:            db,
	}
}

// FindByName finds a record by name
func (r *{{.Name}}) FindByName(name string) (*models.SomeModel, error) {
	var record models.SomeModel
	err := r.db.Where("name = ?", name).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// FindActive finds all active records
func (r *{{.Name}}) FindActive() ([]models.SomeModel, error) {
	var records []models.SomeModel
	err := r.db.Where("is_active = ?", true).Find(&records).Error
	return records, err
}
`

const requestTemplate = `package requests

import (
	"github.com/gin-gonic/gin"
	
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// {{.Name}} handles validation for requests
type {{.Name}} struct {
	// Add your validation fields here
	Name        string ` + "`" + `json:"name" validate:"required,min=2,max=100"` + "`" + `
	Email       string ` + "`" + `json:"email" validate:"required,email"` + "`" + `
	Description string ` + "`" + `json:"description,omitempty" validate:"max=500"` + "`" + `
}

// Validate validates the request
func (r *{{.Name}}) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	return validation.ValidateStruct(r)
}

// Rules returns validation rules (Laravel-style)
func (r *{{.Name}}) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:2|max:100",
		"email":       "required|email",
		"description": "max:500",
	}
}

// Messages returns custom validation messages
func (r *{{.Name}}) Messages() map[string]string {
	return map[string]string{
		"name.required":    "The name field is required.",
		"name.min":         "The name must be at least 2 characters.",
		"name.max":         "The name may not be greater than 100 characters.",
		"email.required":   "The email field is required.",
		"email.email":      "The email must be a valid email address.",
		"description.max":  "The description may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *{{.Name}}) Authorize(c *gin.Context) bool {
	// Add your authorization logic here
	// Return true if authorized, false otherwise
	return true
}
`

const resourceTemplate = `package resources

import (
	"github.com/gin-gonic/gin"
	
	"github.com/rusman-plat-d/golaravel/app/models"
)

// {{.Name}} transforms model data for API responses
type {{.Name}} struct {
	// Add your resource fields here
	ID          string ` + "`" + `json:"id"` + "`" + `
	Name        string ` + "`" + `json:"name"` + "`" + `
	Description string ` + "`" + `json:"description,omitempty"` + "`" + `
	IsActive    bool   ` + "`" + `json:"is_active"` + "`" + `
	CreatedAt   string ` + "`" + `json:"created_at"` + "`" + `
	UpdatedAt   string ` + "`" + `json:"updated_at"` + "`" + `
}

// Transform transforms a model into resource format
func (r *{{.Name}}) Transform(model interface{}) map[string]interface{} {
	// Type assertion - replace with your actual model type
	// m := model.(*models.YourModel)
	
	return map[string]interface{}{
		"id":          "example-id",
		"name":        "example-name",
		"description": "example-description",
		"is_active":   true,
		"created_at":  "2023-01-01T00:00:00Z",
		"updated_at":  "2023-01-01T00:00:00Z",
	}
}

// Collection transforms a slice of models
func (r *{{.Name}}) Collection(models []interface{}) []map[string]interface{} {
	var result []map[string]interface{}
	for _, model := range models {
		result = append(result, r.Transform(model))
	}
	return result
}

// With adds additional data to the resource
func (r *{{.Name}}) With(c *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"version": "1.0",
		},
	}
}

// Additional includes additional relationships
func (r *{{.Name}}) Additional() map[string]interface{} {
	return map[string]interface{}{
		"links": map[string]interface{}{
			"self": "/api/resource",
		},
	}
}
`

const collectionResourceTemplate = `package resources

import (
	"github.com/gin-gonic/gin"
)

// {{.Name}} transforms collections of models for API responses
type {{.Name}} struct {
	// Add your collection configuration here
	perPage int
	page    int
	total   int
}

// New{{.Name}} creates a new collection resource
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{
		perPage: 15,
		page:    1,
		total:   0,
	}
}

// Transform transforms a collection of models
func (r *{{.Name}}) Transform(models []interface{}) map[string]interface{} {
	var data []map[string]interface{}
	
	for _, model := range models {
		// Transform each model - replace with your actual transformation logic
		data = append(data, map[string]interface{}{
			"id":          "example-id",
			"name":        "example-name",
			"description": "example-description",
			"is_active":   true,
			"created_at":  "2023-01-01T00:00:00Z",
			"updated_at":  "2023-01-01T00:00:00Z",
		})
	}
	
	return map[string]interface{}{
		"data": data,
		"meta": r.Meta(),
		"links": r.Links(),
	}
}

// Meta returns pagination metadata
func (r *{{.Name}}) Meta() map[string]interface{} {
	return map[string]interface{}{
		"current_page": r.page,
		"per_page":     r.perPage,
		"total":        r.total,
		"last_page":    (r.total + r.perPage - 1) / r.perPage,
	}
}

// Links returns pagination links
func (r *{{.Name}}) Links() map[string]interface{} {
	return map[string]interface{}{
		"first": "/api/resource?page=1",
		"last":  "/api/resource?page=" + string(rune((r.total+r.perPage-1)/r.perPage)),
		"prev":  nil,
		"next":  nil,
	}
}

// With adds additional data to the collection
func (r *{{.Name}}) With(c *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"version": "1.0",
		},
	}
}
`

const seederTemplate = `package seeders

import (
	"fmt"
	"log"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"gorm.io/gorm"
)

// {{.Name}} seeds data for testing and development
type {{.Name}} struct {
	db *gorm.DB
}

// New{{.Name}} creates a new seeder instance
func New{{.Name}}(db *gorm.DB) *{{.Name}} {
	return &{{.Name}}{
		db: db,
	}
}

// Run executes the seeder
func (s *{{.Name}}) Run() error {
	log.Printf("Running {{.Name}}...")

	// Example seeding logic - replace with your actual seeding
	if err := s.seedExampleData(); err != nil {
		return fmt.Errorf("failed to seed example data: %w", err)
	}

	log.Printf("{{.Name}} completed successfully")
	return nil
}

// seedExampleData seeds example data
func (s *{{.Name}}) seedExampleData() error {
	// Check if data already exists
	var count int64
	if err := s.db.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Printf("Data already exists, skipping seeding")
		return nil
	}

	// Use factories to create test data
	userFactory := factories.NewUserFactory()
	userFactory.SetDB(s.db)

	// Create admin user
	_, err := userFactory.State("admin").Create(map[string]interface{}{
		"Email": "admin@example.com",
		"Name":  "Administrator",
	})
	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	// Create regular users
	_, err = userFactory.Count(10).Create()
	if err != nil {
		return fmt.Errorf("failed to create regular users: %w", err)
	}

	return nil
}

// Rollback undoes the seeder (optional)
func (s *{{.Name}}) Rollback() error {
	log.Printf("Rolling back {{.Name}}...")

	// Example rollback logic - be careful with this in production
	if err := s.db.Where("email LIKE ?", "%@example.com").Delete(&models.User{}).Error; err != nil {
		return fmt.Errorf("failed to rollback users: %w", err)
	}

	log.Printf("{{.Name}} rollback completed")
	return nil
}

// Dependencies returns seeder dependencies (seeders that should run before this one)
func (s *{{.Name}}) Dependencies() []string {
	return []string{
		// "DatabaseSeeder",
		// "UserSeeder",
	}
}
`

const migrationTemplate = `package migrations

import (
	"gorm.io/gorm"
)

// {{.Name}} migration
type {{.Name}} struct{}

// Up runs the migration
func (m *{{.Name}}) Up(db *gorm.DB) error {
	// Add your migration logic here
	{{if .Table}}
	return db.Exec(` + "`" + `
		CREATE TABLE {{.Table}} (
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
			INDEX idx_{{.Table}}_created_at (created_at),
			INDEX idx_{{.Table}}_is_active (is_active),
			INDEX idx_{{.Table}}_deleted_at (deleted_at)
		)
	` + "`" + `).Error
	{{else}}
	// Example: Create table
	// return db.Exec(` + "`" + `CREATE TABLE example (id CHAR(26) PRIMARY KEY)` + "`" + `).Error
	
	// Example: Add column
	// return db.Exec(` + "`" + `ALTER TABLE users ADD COLUMN new_field VARCHAR(255)` + "`" + `).Error
	
	// Example: Create index
	// return db.Exec(` + "`" + `CREATE INDEX idx_users_email ON users (email)` + "`" + `).Error
	
	return nil
	{{end}}
}

// Down reverses the migration
func (m *{{.Name}}) Down(db *gorm.DB) error {
	// Add your rollback logic here
	{{if .Table}}
	return db.Exec(` + "`" + `DROP TABLE IF EXISTS {{.Table}}` + "`" + `).Error
	{{else}}
	// Example: Drop table
	// return db.Exec(` + "`" + `DROP TABLE IF EXISTS example` + "`" + `).Error
	
	// Example: Drop column
	// return db.Exec(` + "`" + `ALTER TABLE users DROP COLUMN new_field` + "`" + `).Error
	
	// Example: Drop index
	// return db.Exec(` + "`" + `DROP INDEX idx_users_email` + "`" + `).Error
	
	return nil
	{{end}}
}

// GetName returns the migration name
func (m *{{.Name}}) GetName() string {
	return "{{.Timestamp}}_{{.Name}}"
}
`

// SQL Migration Templates
const createTableMigrationTemplate = `-- {{.Name}} migration
-- Created: {{.Timestamp}}

-- Up migration
CREATE TABLE IF NOT EXISTS {{.Table}} (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_{{.Table}}_is_active ON {{.Table}}(is_active);
CREATE INDEX IF NOT EXISTS idx_{{.Table}}_created_at ON {{.Table}}(created_at);
CREATE INDEX IF NOT EXISTS idx_{{.Table}}_deleted_at ON {{.Table}}(deleted_at);

-- Add comments
COMMENT ON TABLE {{.Table}} IS '{{.Name}} table';
COMMENT ON COLUMN {{.Table}}.id IS 'ULID primary key';
COMMENT ON COLUMN {{.Table}}.name IS 'Name of the {{.Table}} record';
COMMENT ON COLUMN {{.Table}}.description IS 'Description of the {{.Table}} record';
COMMENT ON COLUMN {{.Table}}.is_active IS 'Whether the record is active';
COMMENT ON COLUMN {{.Table}}.created_at IS 'When the record was created';
COMMENT ON COLUMN {{.Table}}.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN {{.Table}}.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN {{.Table}}.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN {{.Table}}.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN {{.Table}}.deleted_by IS 'Who soft deleted the record (user ID)';

-- Down migration
DROP TABLE IF EXISTS {{.Table}};
`

const genericMigrationTemplate = `-- {{.Name}} migration
-- Created: {{.Timestamp}}

-- Up migration
-- Add your migration SQL here
-- Example: CREATE TABLE example (id CHAR(26) PRIMARY KEY);
-- Example: ALTER TABLE users ADD COLUMN new_field VARCHAR(255);
-- Example: CREATE INDEX idx_users_email ON users (email);

-- Down migration
-- Add your rollback SQL here
-- Example: DROP TABLE IF EXISTS example;
-- Example: ALTER TABLE users DROP COLUMN new_field;
-- Example: DROP INDEX idx_users_email;
`

const addColumnMigrationTemplate = `-- {{.Name}} migration
-- Created: {{.Timestamp}}

-- Up migration
-- Add column(s) to {{.Table}} table
ALTER TABLE {{.Table}} ADD COLUMN status VARCHAR(50) DEFAULT 'active' NOT NULL;
ALTER TABLE {{.Table}} ADD COLUMN status_updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- Create index for new column
CREATE INDEX IF NOT EXISTS idx_{{.Table}}_status ON {{.Table}}(status);

-- Add comment
COMMENT ON COLUMN {{.Table}}.status IS 'Status of the {{.Table}} record';
COMMENT ON COLUMN {{.Table}}.status_updated_at IS 'When the status was last updated';

-- Down migration
-- Remove column(s) from {{.Table}} table
-- DROP INDEX IF EXISTS idx_{{.Table}}_status;
-- ALTER TABLE {{.Table}} DROP COLUMN status_updated_at;
-- ALTER TABLE {{.Table}} DROP COLUMN status;
`

const dropColumnMigrationTemplate = `-- {{.Name}} migration
-- Created: {{.Timestamp}}

-- Up migration
-- Remove column(s) from {{.Table}} table
-- DROP INDEX IF EXISTS idx_{{.Table}}_column_name;
-- ALTER TABLE {{.Table}} DROP COLUMN column_name;

-- Down migration
-- Add column(s) back to {{.Table}} table
-- ALTER TABLE {{.Table}} ADD COLUMN column_name VARCHAR(255);
-- CREATE INDEX IF NOT EXISTS idx_{{.Table}}_column_name ON {{.Table}}(column_name);
`

const addIndexMigrationTemplate = `-- {{.Name}} migration
-- Created: {{.Timestamp}}

-- Up migration
-- Add index(es) to {{.Table}} table
CREATE INDEX IF NOT EXISTS idx_{{.Table}}_column_name ON {{.Table}}(column_name);
-- CREATE INDEX IF NOT EXISTS idx_{{.Table}}_composite ON {{.Table}}(column1, column2);

-- Down migration
-- Remove index(es) from {{.Table}} table
-- DROP INDEX IF EXISTS idx_{{.Table}}_column_name;
-- DROP INDEX IF EXISTS idx_{{.Table}}_composite;
`

const observerTemplate = `package observers

import (
	"log"

	"github.com/rusman-plat-d/golaravel/app/models"
	"gorm.io/gorm"
)

// {{.Name}} observes model events
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new observer instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// BeforeCreate is called before creating a model
func (o *{{.Name}}) BeforeCreate(db *gorm.DB) error {
	log.Printf("{{.Name}}: BeforeCreate called")
	
	// Add your logic here
	// Example: Validate data, set defaults, etc.
	
	return nil
}

// AfterCreate is called after creating a model
func (o *{{.Name}}) AfterCreate(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterCreate called")
	
	// Add your logic here
	// Example: Send notifications, log activity, etc.
	
	return nil
}

// BeforeUpdate is called before updating a model
func (o *{{.Name}}) BeforeUpdate(db *gorm.DB) error {
	log.Printf("{{.Name}}: BeforeUpdate called")
	
	// Add your logic here
	// Example: Validate changes, audit trail, etc.
	
	return nil
}

// AfterUpdate is called after updating a model
func (o *{{.Name}}) AfterUpdate(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterUpdate called")
	
	// Add your logic here
	// Example: Clear cache, send notifications, etc.
	
	return nil
}

// BeforeDelete is called before deleting a model
func (o *{{.Name}}) BeforeDelete(db *gorm.DB) error {
	log.Printf("{{.Name}}: BeforeDelete called")
	
	// Add your logic here
	// Example: Check dependencies, backup data, etc.
	
	return nil
}

// AfterDelete is called after deleting a model
func (o *{{.Name}}) AfterDelete(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterDelete called")
	
	// Add your logic here
	// Example: Clean up related data, log activity, etc.
	
	return nil
}

// BeforeSave is called before saving (create or update)
func (o *{{.Name}}) BeforeSave(db *gorm.DB) error {
	log.Printf("{{.Name}}: BeforeSave called")
	
	// Add your logic here
	
	return nil
}

// AfterSave is called after saving (create or update)
func (o *{{.Name}}) AfterSave(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterSave called")
	
	// Add your logic here
	
	return nil
}
`

const controllerTemplate = `package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// {{.Name}} handles web requests
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new controller instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Index displays a listing of the resource
func (ctrl *{{.Name}}) Index(c *gin.Context) {
	// Add your logic here
	c.HTML(http.StatusOK, "index", gin.H{
		"title": "{{.Name}}",
	})
}

// Show displays the specified resource
func (ctrl *{{.Name}}) Show(c *gin.Context) {
	id := c.Param("id")
	
	// Add your logic here
	c.HTML(http.StatusOK, "show", gin.H{
		"title": "{{.Name}} Details",
		"id":    id,
	})
}

// Create shows the form for creating a new resource
func (ctrl *{{.Name}}) Create(c *gin.Context) {
	// Add your logic here
	c.HTML(http.StatusOK, "create", gin.H{
		"title": "Create {{.Name}}",
	})
}

// Store handles the creation of a new resource
func (ctrl *{{.Name}}) Store(c *gin.Context) {
	// Add your validation and creation logic here
	
	// Example redirect after successful creation
	c.Redirect(http.StatusSeeOther, "/")
}

// Edit shows the form for editing the specified resource
func (ctrl *{{.Name}}) Edit(c *gin.Context) {
	id := c.Param("id")
	
	// Add your logic here
	c.HTML(http.StatusOK, "edit", gin.H{
		"title": "Edit {{.Name}}",
		"id":    id,
	})
}

// Update handles the updating of the specified resource
func (ctrl *{{.Name}}) Update(c *gin.Context) {
	id := c.Param("id")
	
	// Add your validation and update logic here
	
	// Example redirect after successful update
	c.Redirect(http.StatusSeeOther, "/"+id)
}

// Destroy handles the deletion of the specified resource
func (ctrl *{{.Name}}) Destroy(c *gin.Context) {
	id := c.Param("id")
	
	// Add your deletion logic here
	
	// Example redirect after successful deletion
	c.Redirect(http.StatusSeeOther, "/")
}
`

const apiControllerTemplate = `package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// {{.Name}} handles API requests
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new controller instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Index returns a listing of the resource
func (ctrl *{{.Name}}) Index(c *gin.Context) {
	// Add your logic here
	helpers.Success(c, gin.H{
		"message": "{{.Name}} index",
		"data":    []interface{}{},
	})
}

// Show returns the specified resource
func (ctrl *{{.Name}}) Show(c *gin.Context) {
	id := c.Param("id")
	
	// Add your logic here
	helpers.Success(c, gin.H{
		"message": "{{.Name}} details",
		"data": gin.H{
			"id": id,
		},
	})
}

// Store creates a new resource
func (ctrl *{{.Name}}) Store(c *gin.Context) {
	// Add your validation and creation logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} created successfully",
		"data":    gin.H{},
	})
}

// Update updates the specified resource
func (ctrl *{{.Name}}) Update(c *gin.Context) {
	id := c.Param("id")
	
	// Add your validation and update logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} updated successfully",
		"data": gin.H{
			"id": id,
		},
	})
}

// Destroy deletes the specified resource
func (ctrl *{{.Name}}) Destroy(c *gin.Context) {
	id := c.Param("id")
	
	// Add your deletion logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} deleted successfully",
	})
}
`

const resourceControllerTemplate = `package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// {{.Name}} handles resource API requests
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new controller instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Index returns a paginated listing of the resource
func (ctrl *{{.Name}}) Index(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	// Add your logic here
	helpers.Success(c, gin.H{
		"message": "{{.Name}} index",
		"data":    []interface{}{},
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       0,
			"total_pages": 0,
		},
	})
}

// Show returns the specified resource
func (ctrl *{{.Name}}) Show(c *gin.Context) {
	id := c.Param("id")
	
	// Add your logic here
	helpers.Success(c, gin.H{
		"message": "{{.Name}} details",
		"data": gin.H{
			"id": id,
		},
	})
}

// Store creates a new resource
func (ctrl *{{.Name}}) Store(c *gin.Context) {
	// Add your validation and creation logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} created successfully",
		"data":    gin.H{},
	})
}

// Update updates the specified resource
func (ctrl *{{.Name}}) Update(c *gin.Context) {
	id := c.Param("id")
	
	// Add your validation and update logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} updated successfully",
		"data": gin.H{
			"id": id,
		},
	})
}

// Destroy deletes the specified resource
func (ctrl *{{.Name}}) Destroy(c *gin.Context) {
	id := c.Param("id")
	
	// Add your deletion logic here
	
	helpers.Success(c, gin.H{
		"message": "{{.Name}} deleted successfully",
	})
}
`

const providerTemplate = `package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// {{.Name}} provides services to the application
type {{.Name}} struct{}

// New{{.Name}} creates a new service provider instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Register registers services in the container
func (p *{{.Name}}) Register(app *framework.Application) error {
	// Register your services here
	// Example:
	// app.Singleton("my.service", func() interface{} {
	//     return NewMyService()
	// })
	
	return nil
}

// Boot performs any necessary bootstrapping
func (p *{{.Name}}) Boot(app *framework.Application) error {
	// Perform any bootstrapping here
	// This is called after all providers are registered
	
	return nil
}
`

const deferredProviderTemplate = `package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// {{.Name}} provides deferred services to the application
type {{.Name}} struct{}

// New{{.Name}} creates a new deferred service provider instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Register registers services in the container
func (p *{{.Name}}) Register(app *framework.Application) error {
	// Register your deferred services here
	// These services will only be loaded when actually needed
	
	return nil
}

// Boot performs any necessary bootstrapping
func (p *{{.Name}}) Boot(app *framework.Application) error {
	// Perform any bootstrapping here
	// This is called after all providers are registered
	
	return nil
}

// Provides returns the services provided by this provider
func (p *{{.Name}}) Provides() []string {
	return []string{
		// List the services this provider provides
		// "my.service",
	}
}

// IsDeferred returns true if the provider is deferred
func (p *{{.Name}}) IsDeferred() bool {
	return true
}
`

const jobTemplate = `package jobs

import (
	"context"
	"log"

	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// {{.Name}} represents a job
type {{.Name}} struct {
	// Add job data here
	Data map[string]interface{}
}

// New{{.Name}} creates a new job instance
func New{{.Name}}(data map[string]interface{}) *{{.Name}} {
	return &{{.Name}}{
		Data: data,
	}
}

// Handle processes the job
func (j *{{.Name}}) Handle(ctx context.Context) error {
	log.Printf("Processing {{.Name}} job")
	
	// Add your job logic here
	
	log.Printf("{{.Name}} job completed")
	return nil
}

// Failed handles job failure
func (j *{{.Name}}) Failed(ctx context.Context, err error) {
	log.Printf("{{.Name}} job failed: %v", err)
	
	// Add failure handling logic here
	// Example: Send notification, log to error tracking, etc.
}

// MaxRetries returns the maximum number of retries
func (j *{{.Name}}) MaxRetries() int {
	return 3
}

// Queue returns the queue name
func (j *{{.Name}}) Queue() string {
	return "default"
}

// Delay returns the delay before processing
func (j *{{.Name}}) Delay() int {
	return 0 // seconds
}

// Priority returns the job priority
func (j *{{.Name}}) Priority() int {
	return queue.PriorityNormal
}
`

const syncJobTemplate = `package jobs

import (
	"context"
	"log"
)

// {{.Name}} represents a synchronous job
type {{.Name}} struct {
	// Add job data here
	Data map[string]interface{}
}

// New{{.Name}} creates a new synchronous job instance
func New{{.Name}}(data map[string]interface{}) *{{.Name}} {
	return &{{.Name}}{
		Data: data,
	}
}

// Handle processes the job synchronously
func (j *{{.Name}}) Handle(ctx context.Context) error {
	log.Printf("Processing {{.Name}} job synchronously")
	
	// Add your job logic here
	
	log.Printf("{{.Name}} job completed")
	return nil
}

// Failed handles job failure
func (j *{{.Name}}) Failed(ctx context.Context, err error) {
	log.Printf("{{.Name}} job failed: %v", err)
	
	// Add failure handling logic here
}

// Execute runs the job immediately (synchronous execution)
func (j *{{.Name}}) Execute() error {
	return j.Handle(context.Background())
}
`

const listenerTemplate = `package listeners

import (
	"log"

	"github.com/rusman-plat-d/golaravel/app/events"
)

// {{.Name}} handles events
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new listener instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Handle processes the event
func (l *{{.Name}}) Handle(event interface{}) error {
	log.Printf("{{.Name}}: Handling event")
	
	{{if .Event}}
	// Handle {{.Event}} event
	if e, ok := event.(*events.{{.Event}}); ok {
		return l.handle{{.Event}}(e)
	}
	{{else}}
	// Add your event handling logic here
	switch e := event.(type) {
	// case *events.SomeEvent:
	//     return l.handleSomeEvent(e)
	default:
		log.Printf("{{.Name}}: Unknown event type: %T", e)
	}
	{{end}}
	
	return nil
}

{{if .Event}}
// handle{{.Event}} handles the {{.Event}} event
func (l *{{.Name}}) handle{{.Event}}(event *events.{{.Event}}) error {
	log.Printf("{{.Name}}: Handling {{.Event}} event")
	
	// Add your specific event handling logic here
	
	return nil
}
{{end}}

// ShouldQueue returns true if the listener should be queued
func (l *{{.Name}}) ShouldQueue() bool {
	return false
}

// Queue returns the queue name for queued listeners
func (l *{{.Name}}) Queue() string {
	return "default"
}
`

const eventTemplate = `package events

import (
	"time"
)

// {{.Name}} represents an event
type {{.Name}} struct {
	// Add event data here
	Timestamp time.Time
	Data      map[string]interface{}
}

// New{{.Name}} creates a new event instance
func New{{.Name}}(data map[string]interface{}) *{{.Name}} {
	return &{{.Name}}{
		Timestamp: time.Now(),
		Data:      data,
	}
}

// GetName returns the event name
func (e *{{.Name}}) GetName() string {
	return "{{.Name}}"
}

// GetData returns the event data
func (e *{{.Name}}) GetData() map[string]interface{} {
	return e.Data
}

// GetTimestamp returns the event timestamp
func (e *{{.Name}}) GetTimestamp() time.Time {
	return e.Timestamp
}

// ShouldBroadcast returns true if the event should be broadcasted
func (e *{{.Name}}) ShouldBroadcast() bool {
	return false
}

// BroadcastOn returns the channels to broadcast on
func (e *{{.Name}}) BroadcastOn() []string {
	return []string{
		// "channel1",
		// "channel2",
	}
}

// BroadcastAs returns the event name for broadcasting
func (e *{{.Name}}) BroadcastAs() string {
	return "{{.Name}}"
}
`

const policyTemplate = `package policies

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

// {{.Name}} defines authorization policies
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new policy instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// ViewAny determines if the user can view any resources
func (p *{{.Name}}) ViewAny(user *models.User) bool {
	// Add your authorization logic here
	return true
}

// View determines if the user can view the resource
func (p *{{.Name}}) View(user *models.User, resource interface{}) bool {
	// Add your authorization logic here
	return true
}

// Create determines if the user can create resources
func (p *{{.Name}}) Create(user *models.User) bool {
	// Add your authorization logic here
	return true
}

// Update determines if the user can update the resource
func (p *{{.Name}}) Update(user *models.User, resource interface{}) bool {
	// Add your authorization logic here
	return true
}

// Delete determines if the user can delete the resource
func (p *{{.Name}}) Delete(user *models.User, resource interface{}) bool {
	// Add your authorization logic here
	return true
}

// Restore determines if the user can restore the resource
func (p *{{.Name}}) Restore(user *models.User, resource interface{}) bool {
	// Add your authorization logic here
	return true
}

// ForceDelete determines if the user can permanently delete the resource
func (p *{{.Name}}) ForceDelete(user *models.User, resource interface{}) bool {
	// Add your authorization logic here
	return false
}
`

const notificationTemplate = `package notifications

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/email"
)

// {{.Name}} represents a notification
type {{.Name}} struct {
	// Add notification data here
	Data map[string]interface{}
}

// New{{.Name}} creates a new notification instance
func New{{.Name}}(data map[string]interface{}) *{{.Name}} {
	return &{{.Name}}{
		Data: data,
	}
}

// Via returns the notification channels
func (n *{{.Name}}) Via(notifiable *models.User) []string {
	return []string{
		"mail",
		// "database",
		// "broadcast",
		// "sms",
	}
}

// ToMail builds the mail representation of the notification
func (n *{{.Name}}) ToMail(notifiable *models.User) *email.Message {
	return email.NewMessage().
		To(notifiable.Email).
		Subject("{{.Name}} Notification").
		Template("notifications.{{.Name | lower}}", n.Data)
}

// ToDatabase builds the database representation of the notification
func (n *{{.Name}}) ToDatabase(notifiable *models.User) map[string]interface{} {
	return map[string]interface{}{
		"message": "{{.Name}} notification",
		"data":    n.Data,
	}
}

// ToBroadcast builds the broadcast representation of the notification
func (n *{{.Name}}) ToBroadcast(notifiable *models.User) map[string]interface{} {
	return map[string]interface{}{
		"message": "{{.Name}} notification",
		"data":    n.Data,
	}
}

// ToSMS builds the SMS representation of the notification
func (n *{{.Name}}) ToSMS(notifiable *models.User) string {
	return "{{.Name}} notification"
}

// ShouldSend determines if the notification should be sent
func (n *{{.Name}}) ShouldSend(notifiable *models.User, channel string) bool {
	// Add your logic here
	return true
}
`

const commandTemplate = `package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var {{.Name | lower}}Cmd = &cobra.Command{
	Use:   "{{.Name | lower}}",
	Short: "{{.Name}} command description",
	Long:  ` + "`" + `{{.Name}} command long description.` + "`" + `,
	RunE:  run{{.Name}},
}

func init() {
	// Add flags here
	// {{.Name | lower}}Cmd.Flags().StringP("flag", "f", "", "Flag description")
	// {{.Name | lower}}Cmd.Flags().BoolP("bool-flag", "b", false, "Boolean flag description")
}

func run{{.Name}}(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Running {{.Name}} command...")
	}

	// Create application if needed
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application if needed
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Add your command logic here

	printSuccess("{{.Name}} command completed successfully")
	return nil
}`
