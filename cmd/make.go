package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var makeCmd = &cobra.Command{
	Use:   "make",
	Short: "Generate code files",
	Long:  `Generate various code files like controllers, models, middleware, etc.`,
}

var makeControllerCmd = &cobra.Command{
	Use:   "controller [name]",
	Short: "Generate a controller",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeController,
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

func init() {
	makeCmd.AddCommand(makeControllerCmd)
	makeCmd.AddCommand(makeModelCmd)
	makeCmd.AddCommand(makeMiddlewareCmd)
	makeCmd.AddCommand(makeServiceCmd)
	makeCmd.AddCommand(makeRepositoryCmd)

	makeControllerCmd.Flags().BoolP("api", "a", false, "Generate an API controller")
	makeModelCmd.Flags().BoolP("migration", "m", false, "Generate migration file")
}

func runMakeController(cmd *cobra.Command, args []string) error {
	name := args[0]
	isAPI, _ := cmd.Flags().GetBool("api")
	
	// Ensure name ends with "Controller"
	if !strings.HasSuffix(name, "Controller") {
		name += "Controller"
	}

	var dir string
	if isAPI {
		dir = "app/controllers/api"
	} else {
		dir = "app/controllers/web"
	}

	return generateFile(dir, name+".go", controllerTemplate, map[string]interface{}{
		"Name":  name,
		"IsAPI": isAPI,
	})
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

const controllerTemplate = `package {{if .IsAPI}}api{{else}}web{{end}}

import (
	"github.com/gin-gonic/gin"
	
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// {{.Name}} handles HTTP requests
type {{.Name}} struct {
	// Add dependencies here
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

{{if .IsAPI}}
// Index returns a list of resources
func (c *{{.Name}}) Index(ctx *gin.Context) {
	helpers.Success(ctx, gin.H{"message": "{{.Name}} index"})
}

// Show returns a specific resource
func (c *{{.Name}}) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	helpers.Success(ctx, gin.H{"id": id, "message": "{{.Name}} show"})
}

// Store creates a new resource
func (c *{{.Name}}) Store(ctx *gin.Context) {
	helpers.Created(ctx, gin.H{"message": "{{.Name}} created"})
}

// Update updates an existing resource
func (c *{{.Name}}) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	helpers.Updated(ctx, gin.H{"id": id, "message": "{{.Name}} updated"})
}

// Destroy deletes a resource
func (c *{{.Name}}) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	helpers.Deleted(ctx)
}
{{else}}
// Index displays the index page
func (c *{{.Name}}) Index(ctx *gin.Context) {
	ctx.HTML(200, "index.html", gin.H{
		"title": "{{.Name}}",
	})
}

// Show displays a specific resource
func (c *{{.Name}}) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.HTML(200, "show.html", gin.H{
		"title": "{{.Name}}",
		"id":    id,
	})
}
{{end}}
`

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