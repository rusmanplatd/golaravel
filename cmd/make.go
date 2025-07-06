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
	Use:   "migration [name]",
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

func init() {
	makeCmd.AddCommand(makeModelCmd)
	makeCmd.AddCommand(makeMiddlewareCmd)
	makeCmd.AddCommand(makeServiceCmd)
	makeCmd.AddCommand(makeRepositoryCmd)
	makeCmd.AddCommand(makeRequestCmd)
	makeCmd.AddCommand(makeResourceCmd)
	makeCmd.AddCommand(makeSeederCmd)
	makeCmd.AddCommand(makeMigrationCmd)
	makeCmd.AddCommand(makeObserverCmd)

	makeModelCmd.Flags().BoolP("migration", "m", false, "Generate migration file")
	makeResourceCmd.Flags().BoolP("collection", "c", false, "Generate collection resource")
	makeMigrationCmd.Flags().StringP("table", "t", "", "Table name for migration")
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

	// Generate timestamp prefix
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s.go", timestamp, strings.ToLower(name))

	return generateFile("database/migrations", filename, migrationTemplate, map[string]interface{}{
		"Name":      name,
		"Table":     table,
		"Timestamp": timestamp,
	})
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

// Description returns the migration description
func (m *{{.Name}}) Description() string {
	{{if .Table}}
	return "Create {{.Table}} table"
	{{else}}
	return "{{.Name}} migration"
	{{end}}
}

// Timestamp returns the migration timestamp
func (m *{{.Name}}) Timestamp() string {
	return "{{.Timestamp}}"
}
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
	// Example: Common validation, data transformation, etc.
	
	return nil
}

// AfterSave is called after saving (create or update)
func (o *{{.Name}}) AfterSave(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterSave called")
	
	// Add your logic here
	// Example: Update search index, invalidate cache, etc.
	
	return nil
}

// BeforeFind is called before finding records
func (o *{{.Name}}) BeforeFind(db *gorm.DB) error {
	log.Printf("{{.Name}}: BeforeFind called")
	
	// Add your logic here
	// Example: Apply global scopes, add conditions, etc.
	
	return nil
}

// AfterFind is called after finding records
func (o *{{.Name}}) AfterFind(db *gorm.DB) error {
	log.Printf("{{.Name}}: AfterFind called")
	
	// Add your logic here
	// Example: Load additional data, transform results, etc.
	
	return nil
}

// Register registers the observer with GORM
func (o *{{.Name}}) Register(db *gorm.DB) error {
	// Register callbacks for the model
	// Replace 'models.YourModel' with your actual model
	
	// Create callbacks
	if err := db.Callback().Create().Before("gorm:create").Register("{{.Name}}:before_create", o.BeforeCreate); err != nil {
		return err
	}
	if err := db.Callback().Create().After("gorm:create").Register("{{.Name}}:after_create", o.AfterCreate); err != nil {
		return err
	}
	
	// Update callbacks
	if err := db.Callback().Update().Before("gorm:update").Register("{{.Name}}:before_update", o.BeforeUpdate); err != nil {
		return err
	}
	if err := db.Callback().Update().After("gorm:update").Register("{{.Name}}:after_update", o.AfterUpdate); err != nil {
		return err
	}
	
	// Delete callbacks
	if err := db.Callback().Delete().Before("gorm:delete").Register("{{.Name}}:before_delete", o.BeforeDelete); err != nil {
		return err
	}
	if err := db.Callback().Delete().After("gorm:delete").Register("{{.Name}}:after_delete", o.AfterDelete); err != nil {
		return err
	}
	
	// Save callbacks (before create/update)
	if err := db.Callback().Create().Before("gorm:create").Register("{{.Name}}:before_save", o.BeforeSave); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:update").Register("{{.Name}}:before_save", o.BeforeSave); err != nil {
		return err
	}
	
	// Save callbacks (after create/update)
	if err := db.Callback().Create().After("gorm:create").Register("{{.Name}}:after_save", o.AfterSave); err != nil {
		return err
	}
	if err := db.Callback().Update().After("gorm:update").Register("{{.Name}}:after_save", o.AfterSave); err != nil {
		return err
	}
	
	// Find callbacks
	if err := db.Callback().Query().Before("gorm:query").Register("{{.Name}}:before_find", o.BeforeFind); err != nil {
		return err
	}
	if err := db.Callback().Query().After("gorm:query").Register("{{.Name}}:after_find", o.AfterFind); err != nil {
		return err
	}
	
	return nil
}
`
