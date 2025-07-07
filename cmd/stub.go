package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// Stub command group
var stubCmd = &cobra.Command{
	Use:   "stub",
	Short: "Stub management commands",
	Long:  `Manage and customize code generation stubs.`,
}

// stub:publish command
var stubPublishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish all stubs that are available for customization",
	Long:  `Publish all stubs that are available for customization to the stubs directory.`,
	RunE:  runStubPublish,
}

func init() {
	rootCmd.AddCommand(stubCmd)
	stubCmd.AddCommand(stubPublishCmd)

	// Add flags for stub:publish
	stubPublishCmd.Flags().BoolP("force", "f", false, "Overwrite any existing files")
	stubPublishCmd.Flags().BoolP("existing", "e", false, "Publish and overwrite only the files that have already been published")
}

// StubTemplate represents a stub template
type StubTemplate struct {
	Name        string
	Path        string
	Description string
	Content     string
}

func runStubPublish(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	existing, _ := cmd.Flags().GetBool("existing")

	if verbose {
		printInfo("Publishing stubs...")
	}

	// Get all available stubs
	stubs := getAvailableStubs()

	// Create stubs directory
	stubsDir := "stubs"
	if err := os.MkdirAll(stubsDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create stubs directory: %v", err))
		return err
	}

	published := 0
	skipped := 0

	for _, stub := range stubs {
		stubPath := filepath.Join(stubsDir, stub.Name)

		// Check if file exists
		if _, err := os.Stat(stubPath); err == nil {
			if existing {
				// Overwrite existing file
			} else if !force {
				if verbose {
					printInfo(fmt.Sprintf("Skipping %s (already exists)", stub.Name))
				}
				skipped++
				continue
			}
		} else if existing {
			// Skip if we're only publishing existing files
			skipped++
			continue
		}

		// Write stub content
		if err := os.WriteFile(stubPath, []byte(stub.Content), 0644); err != nil {
			printError(fmt.Sprintf("Failed to write %s: %v", stub.Name, err))
			continue
		}

		if verbose {
			printSuccess(fmt.Sprintf("Published: %s", stub.Name))
		}
		published++
	}

	printInfo(fmt.Sprintf("Stub publishing completed: %d published, %d skipped", published, skipped))

	if published > 0 {
		printSuccess("Stubs published successfully")
		printInfo("You can now customize the stubs in the 'stubs' directory")
	}

	return nil
}

func getAvailableStubs() []StubTemplate {
	return []StubTemplate{
		{
			Name:        "controller.stub",
			Description: "Controller class stub",
			Content:     getControllerStub(),
		},
		{
			Name:        "controller.api.stub",
			Description: "API controller class stub",
			Content:     getAPIControllerStub(),
		},
		{
			Name:        "controller.nested.stub",
			Description: "Nested resource controller class stub",
			Content:     getNestedControllerStub(),
		},
		{
			Name:        "controller.plain.stub",
			Description: "Plain controller class stub",
			Content:     getPlainControllerStub(),
		},
		{
			Name:        "model.stub",
			Description: "Eloquent model stub",
			Content:     getModelStub(),
		},
		{
			Name:        "model.pivot.stub",
			Description: "Pivot model stub",
			Content:     getPivotModelStub(),
		},
		{
			Name:        "migration.stub",
			Description: "Migration stub",
			Content:     getMigrationStub(),
		},
		{
			Name:        "migration.create.stub",
			Description: "Create table migration stub",
			Content:     getCreateMigrationStub(),
		},
		{
			Name:        "migration.update.stub",
			Description: "Update table migration stub",
			Content:     getUpdateMigrationStub(),
		},
		{
			Name:        "seeder.stub",
			Description: "Database seeder stub",
			Content:     getSeederStub(),
		},
		{
			Name:        "factory.stub",
			Description: "Model factory stub",
			Content:     getFactoryStub(),
		},
		{
			Name:        "middleware.stub",
			Description: "Middleware stub",
			Content:     getMiddlewareStub(),
		},
		{
			Name:        "request.stub",
			Description: "Form request stub",
			Content:     getRequestStub(),
		},
		{
			Name:        "resource.stub",
			Description: "Resource stub",
			Content:     getResourceStub(),
		},
		{
			Name:        "resource.collection.stub",
			Description: "Resource collection stub",
			Content:     getResourceCollectionStub(),
		},
		{
			Name:        "rule.stub",
			Description: "Validation rule stub",
			Content:     getRuleStub(),
		},
		{
			Name:        "job.stub",
			Description: "Job stub",
			Content:     getJobStub(),
		},
		{
			Name:        "job.queued.stub",
			Description: "Queued job stub",
			Content:     getQueuedJobStub(),
		},
		{
			Name:        "listener.stub",
			Description: "Event listener stub",
			Content:     getListenerStub(),
		},
		{
			Name:        "listener.queued.stub",
			Description: "Queued event listener stub",
			Content:     getQueuedListenerStub(),
		},
		{
			Name:        "event.stub",
			Description: "Event stub",
			Content:     getEventStub(),
		},
		{
			Name:        "mail.stub",
			Description: "Mailable stub",
			Content:     getMailStub(),
		},
		{
			Name:        "notification.stub",
			Description: "Notification stub",
			Content:     getNotificationStub(),
		},
		{
			Name:        "policy.stub",
			Description: "Policy stub",
			Content:     getPolicyStub(),
		},
		{
			Name:        "provider.stub",
			Description: "Service provider stub",
			Content:     getProviderStub(),
		},
		{
			Name:        "test.stub",
			Description: "Test stub",
			Content:     getTestStub(),
		},
		{
			Name:        "test.unit.stub",
			Description: "Unit test stub",
			Content:     getUnitTestStub(),
		},
		{
			Name:        "command.stub",
			Description: "Console command stub",
			Content:     getCommandStub(),
		},
	}
}

func getControllerStub() string {
	return `package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type {{ .Name }}Controller struct {
	// Add your dependencies here
}

func New{{ .Name }}Controller() *{{ .Name }}Controller {
	return &{{ .Name }}Controller{}
}

func (c *{{ .Name }}Controller) Index(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} index",
	})
}

func (c *{{ .Name }}Controller) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} show",
		"id":      id,
	})
}

func (c *{{ .Name }}Controller) Create(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "{{ .Name }} created",
	})
}

func (c *{{ .Name }}Controller) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} updated",
		"id":      id,
	})
}

func (c *{{ .Name }}Controller) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} deleted",
		"id":      id,
	})
}
`
}

func getAPIControllerStub() string {
	return `package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type {{ .Name }}Controller struct {
	// Add your dependencies here
}

func New{{ .Name }}Controller() *{{ .Name }}Controller {
	return &{{ .Name }}Controller{}
}

func (c *{{ .Name }}Controller) Index(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"data": []interface{}{},
	})
}

func (c *{{ .Name }}Controller) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"id": id,
		},
	})
}

func (c *{{ .Name }}Controller) Store(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"message": "{{ .Name }} created",
		},
	})
}

func (c *{{ .Name }}Controller) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"id":      id,
			"message": "{{ .Name }} updated",
		},
	})
}

func (c *{{ .Name }}Controller) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} deleted",
		"id":      id,
	})
}
`
}

func getNestedControllerStub() string {
	return `package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type {{ .Name }}Controller struct {
	// Add your dependencies here
}

func New{{ .Name }}Controller() *{{ .Name }}Controller {
	return &{{ .Name }}Controller{}
}

func (c *{{ .Name }}Controller) Index(ctx *gin.Context) {
	{{ .Parent | lower }}ID := ctx.Param("{{ .Parent | snake_case }}_id")
	ctx.JSON(http.StatusOK, gin.H{
		"{{ .Parent | lower }}_id": {{ .Parent | lower }}ID,
		"data": []interface{}{},
	})
}

func (c *{{ .Name }}Controller) Show(ctx *gin.Context) {
	{{ .Parent | lower }}ID := ctx.Param("{{ .Parent | snake_case }}_id")
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"{{ .Parent | lower }}_id": {{ .Parent | lower }}ID,
		"id": id,
	})
}

func (c *{{ .Name }}Controller) Create(ctx *gin.Context) {
	{{ .Parent | lower }}ID := ctx.Param("{{ .Parent | snake_case }}_id")
	ctx.JSON(http.StatusCreated, gin.H{
		"{{ .Parent | lower }}_id": {{ .Parent | lower }}ID,
		"message": "{{ .Name }} created",
	})
}

func (c *{{ .Name }}Controller) Update(ctx *gin.Context) {
	{{ .Parent | lower }}ID := ctx.Param("{{ .Parent | snake_case }}_id")
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"{{ .Parent | lower }}_id": {{ .Parent | lower }}ID,
		"id": id,
		"message": "{{ .Name }} updated",
	})
}

func (c *{{ .Name }}Controller) Delete(ctx *gin.Context) {
	{{ .Parent | lower }}ID := ctx.Param("{{ .Parent | snake_case }}_id")
	id := ctx.Param("id")
	ctx.JSON(http.StatusOK, gin.H{
		"{{ .Parent | lower }}_id": {{ .Parent | lower }}ID,
		"id": id,
		"message": "{{ .Name }} deleted",
	})
}
`
}

func getPlainControllerStub() string {
	return `package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type {{ .Name }}Controller struct {
	// Add your dependencies here
}

func New{{ .Name }}Controller() *{{ .Name }}Controller {
	return &{{ .Name }}Controller{}
}

func (c *{{ .Name }}Controller) Handle(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "{{ .Name }} controller",
	})
}
`
}

func getModelStub() string {
	return `package models

import (
	"time"
)

type {{ .Name }} struct {
	BaseModel
	// Add your model fields here
	Name        string    ` + "`" + `json:"name" gorm:"not null"` + "`" + `
	Description string    ` + "`" + `json:"description"` + "`" + `
	IsActive    bool      ` + "`" + `json:"is_active" gorm:"default:true"` + "`" + `
}

// TableName returns the table name for the model
func ({{ .Name | lower }} *{{ .Name }}) TableName() string {
	return "{{ .Name | snake_case | plural }}"
}

// Validate validates the model
func ({{ .Name | lower }} *{{ .Name }}) Validate() error {
	// Add your validation logic here
	return nil
}
`
}

func getPivotModelStub() string {
	return `package models

type {{ .Name }} struct {
	// Add your pivot fields here
	{{ .FirstModel }}ID  string ` + "`" + `json:"{{ .FirstModel | snake_case }}_id" gorm:"primaryKey;type:char(26)"` + "`" + `
	{{ .SecondModel }}ID string ` + "`" + `json:"{{ .SecondModel | snake_case }}_id" gorm:"primaryKey;type:char(26)"` + "`" + `
	
	// Relationships
	{{ .FirstModel }}  {{ .FirstModel }}  ` + "`" + `json:"{{ .FirstModel | snake_case }}" gorm:"foreignKey:{{ .FirstModel }}ID"` + "`" + `
	{{ .SecondModel }} {{ .SecondModel }} ` + "`" + `json:"{{ .SecondModel | snake_case }}" gorm:"foreignKey:{{ .SecondModel }}ID"` + "`" + `
}

// TableName returns the table name for the pivot model
func ({{ .Name | lower }} *{{ .Name }}) TableName() string {
	return "{{ .Name | snake_case }}"
}
`
}

func getMigrationStub() string {
	return `-- Migration: {{ .Name }}
-- Created: {{ .Date }}

-- Up migration
CREATE TABLE IF NOT EXISTS {{ .Table }} (
    id CHAR(26) PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by CHAR(26),
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Down migration
-- DROP TABLE IF EXISTS {{ .Table }};
`
}

func getCreateMigrationStub() string {
	return `-- Migration: Create {{ .Table }} table
-- Created: {{ .Date }}

-- Up migration
CREATE TABLE {{ .Table }} (
    id CHAR(26) PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by CHAR(26),
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
    
    -- Add your columns here
);

-- Indexes
-- CREATE INDEX idx_{{ .Table }}_created_at ON {{ .Table }}(created_at);
-- CREATE INDEX idx_{{ .Table }}_deleted_at ON {{ .Table }}(deleted_at);

-- Down migration
-- DROP TABLE IF EXISTS {{ .Table }};
`
}

func getUpdateMigrationStub() string {
	return `-- Migration: Update {{ .Table }} table
-- Created: {{ .Date }}

-- Up migration
-- ALTER TABLE {{ .Table }} ADD COLUMN new_column VARCHAR(255);
-- ALTER TABLE {{ .Table }} MODIFY COLUMN existing_column VARCHAR(500);
-- ALTER TABLE {{ .Table }} DROP COLUMN old_column;

-- Down migration
-- ALTER TABLE {{ .Table }} DROP COLUMN new_column;
-- ALTER TABLE {{ .Table }} MODIFY COLUMN existing_column VARCHAR(255);
-- ALTER TABLE {{ .Table }} ADD COLUMN old_column VARCHAR(255);
`
}

func getSeederStub() string {
	return `package seeders

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"gorm.io/gorm"
)

type {{ .Name }}Seeder struct{}

func (s *{{ .Name }}Seeder) Run(db *gorm.DB) error {
	// Add your seeding logic here
	
	{{ .Model | lower }}s := []models.{{ .Model }}{
		{
			Name:        "Sample {{ .Model }}",
			Description: "This is a sample {{ .Model | lower }}",
			IsActive:    true,
		},
		// Add more sample data
	}

	for _, {{ .Model | lower }} := range {{ .Model | lower }}s {
		if err := db.Create(&{{ .Model | lower }}).Error; err != nil {
			return err
		}
	}

	return nil
}

func (s *{{ .Name }}Seeder) Rollback(db *gorm.DB) error {
	// Add your rollback logic here
	return db.Where("1 = 1").Delete(&models.{{ .Model }}{}).Error
}
`
}

func getFactoryStub() string {
	return `package factories

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/factories"
)

func {{ .Name }}Factory() *factories.Factory {
	return factories.NewFactory(func() interface{} {
		return &models.{{ .Model }}{
			Name:        "Sample {{ .Model }}",
			Description: "Generated by factory",
			IsActive:    true,
		}
	}).States(map[string]func(interface{}){
		"inactive": func(model interface{}) {
			if m, ok := model.(*models.{{ .Model }}); ok {
				m.IsActive = false
			}
		},
		"with_description": func(model interface{}) {
			if m, ok := model.(*models.{{ .Model }}); ok {
				m.Description = "Custom description from state"
			}
		},
	})
}
`
}

func getMiddlewareStub() string {
	return `package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func {{ .Name }}() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add your middleware logic here
		
		// Example: Check some condition
		// if !someCondition {
		//     c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		//     c.Abort()
		//     return
		// }

		c.Next()
	}
}
`
}

func getRequestStub() string {
	return `package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type {{ .Name }}Request struct {
	// Add your request fields here
	Name        string ` + "`" + `json:"name" validate:"required,min=3,max=255"` + "`" + `
	Description string ` + "`" + `json:"description" validate:"max=1000"` + "`" + `
	IsActive    *bool  ` + "`" + `json:"is_active"` + "`" + `
}

func (r *{{ .Name }}Request) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	validate := validator.New()
	return validate.Struct(r)
}

func (r *{{ .Name }}Request) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:3|max:255",
		"description": "max:1000",
		"is_active":   "boolean",
	}
}

func (r *{{ .Name }}Request) Messages() map[string]string {
	return map[string]string{
		"name.required": "The name field is required.",
		"name.min":      "The name must be at least 3 characters.",
		"name.max":      "The name may not be greater than 255 characters.",
	}
}
`
}

func getResourceStub() string {
	return `package resources

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

type {{ .Name }}Resource struct {
	*models.{{ .Model }}
}

func New{{ .Name }}Resource({{ .Model | lower }} *models.{{ .Model }}) *{{ .Name }}Resource {
	return &{{ .Name }}Resource{{{ .Model }}: {{ .Model | lower }}}
}

func (r *{{ .Name }}Resource) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":          r.ID,
		"name":        r.Name,
		"description": r.Description,
		"is_active":   r.IsActive,
		"created_at":  r.CreatedAt,
		"updated_at":  r.UpdatedAt,
	}
}

func (r *{{ .Name }}Resource) ToJSON() map[string]interface{} {
	return r.ToMap()
}
`
}

func getResourceCollectionStub() string {
	return `package resources

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

type {{ .Name }}Collection struct {
	{{ .Model | plural }} []*models.{{ .Model }}
}

func New{{ .Name }}Collection({{ .Model | lower | plural }} []*models.{{ .Model }}) *{{ .Name }}Collection {
	return &{{ .Name }}Collection{{{ .Model | plural }}: {{ .Model | lower | plural }}}
}

func (c *{{ .Name }}Collection) ToMap() map[string]interface{} {
	data := make([]map[string]interface{}, len(c.{{ .Model | plural }}))
	
	for i, {{ .Model | lower }} := range c.{{ .Model | plural }} {
		resource := New{{ .Name | replace "Collection" "" }}Resource({{ .Model | lower }})
		data[i] = resource.ToMap()
	}

	return map[string]interface{}{
		"data": data,
	}
}

func (c *{{ .Name }}Collection) ToJSON() map[string]interface{} {
	return c.ToMap()
}
`
}

func getRuleStub() string {
	return `package rules

import (
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
)

// {{ .Name }} validation rule
func {{ .Name }}(fl validator.FieldLevel) bool {
	value := fl.Field()
	
	// Add your validation logic here
	switch value.Kind() {
	case reflect.String:
		// Example: Check if string meets certain criteria
		str := value.String()
		return len(str) > 0 // Replace with your logic
	default:
		return false
	}
}

// Register{{ .Name }} registers the {{ .Name }} validation rule
func Register{{ .Name }}(validate *validator.Validate) error {
	return validate.RegisterValidation("{{ .Name | snake_case }}", {{ .Name }})
}

// {{ .Name }}Message returns the error message for the {{ .Name }} rule
func {{ .Name }}Message(field string, value interface{}) string {
	return fmt.Sprintf("The %s field is invalid.", field)
}
`
}

func getJobStub() string {
	return `package jobs

import (
	"context"
	"fmt"
)

type {{ .Name }}Job struct {
	// Add your job properties here
	Data map[string]interface{}
}

func New{{ .Name }}Job(data map[string]interface{}) *{{ .Name }}Job {
	return &{{ .Name }}Job{
		Data: data,
	}
}

func (j *{{ .Name }}Job) Handle(ctx context.Context) error {
	// Add your job logic here
	fmt.Printf("Processing {{ .Name }}Job with data: %+v\n", j.Data)
	
	// Simulate some work
	// time.Sleep(time.Second)
	
	return nil
}

func (j *{{ .Name }}Job) Failed(ctx context.Context, err error) {
	// Handle job failure
	fmt.Printf("{{ .Name }}Job failed: %v\n", err)
}
`
}

func getQueuedJobStub() string {
	return `package jobs

import (
	"context"
	"fmt"
	"time"
)

type {{ .Name }}Job struct {
	// Add your job properties here
	Data map[string]interface{}
}

func New{{ .Name }}Job(data map[string]interface{}) *{{ .Name }}Job {
	return &{{ .Name }}Job{
		Data: data,
	}
}

func (j *{{ .Name }}Job) Handle(ctx context.Context) error {
	// Add your job logic here
	fmt.Printf("Processing queued {{ .Name }}Job with data: %+v\n", j.Data)
	
	// Simulate some work
	time.Sleep(100 * time.Millisecond)
	
	return nil
}

func (j *{{ .Name }}Job) Failed(ctx context.Context, err error) {
	// Handle job failure
	fmt.Printf("{{ .Name }}Job failed: %v\n", err)
}

func (j *{{ .Name }}Job) Queue() string {
	return "default"
}

func (j *{{ .Name }}Job) Delay() time.Duration {
	return 0
}

func (j *{{ .Name }}Job) MaxTries() int {
	return 3
}
`
}

func getListenerStub() string {
	return `package listeners

import (
	"context"
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/events"
)

type {{ .Name }}Listener struct {
	// Add your listener dependencies here
}

func New{{ .Name }}Listener() *{{ .Name }}Listener {
	return &{{ .Name }}Listener{}
}

func (l *{{ .Name }}Listener) Handle(ctx context.Context, event interface{}) error {
	// Type assert the event
	switch e := event.(type) {
	case *events.{{ .Event }}:
		return l.handle{{ .Event }}(ctx, e)
	default:
		return fmt.Errorf("unsupported event type: %T", event)
	}
}

func (l *{{ .Name }}Listener) handle{{ .Event }}(ctx context.Context, event *events.{{ .Event }}) error {
	// Add your event handling logic here
	fmt.Printf("Handling {{ .Event }} event: %+v\n", event)
	
	return nil
}
`
}

func getQueuedListenerStub() string {
	return `package listeners

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/app/events"
)

type {{ .Name }}Listener struct {
	// Add your listener dependencies here
}

func New{{ .Name }}Listener() *{{ .Name }}Listener {
	return &{{ .Name }}Listener{}
}

func (l *{{ .Name }}Listener) Handle(ctx context.Context, event interface{}) error {
	// Type assert the event
	switch e := event.(type) {
	case *events.{{ .Event }}:
		return l.handle{{ .Event }}(ctx, e)
	default:
		return fmt.Errorf("unsupported event type: %T", event)
	}
}

func (l *{{ .Name }}Listener) handle{{ .Event }}(ctx context.Context, event *events.{{ .Event }}) error {
	// Add your event handling logic here
	fmt.Printf("Handling queued {{ .Event }} event: %+v\n", event)
	
	return nil
}

func (l *{{ .Name }}Listener) Queue() string {
	return "default"
}

func (l *{{ .Name }}Listener) Delay() time.Duration {
	return 0
}

func (l *{{ .Name }}Listener) MaxTries() int {
	return 3
}
`
}

func getEventStub() string {
	return `package events

import (
	"time"
)

type {{ .Name }} struct {
	// Add your event properties here
	Data      map[string]interface{}
	Timestamp time.Time
}

func New{{ .Name }}(data map[string]interface{}) *{{ .Name }} {
	return &{{ .Name }}{
		Data:      data,
		Timestamp: time.Now(),
	}
}

func (e *{{ .Name }}) GetName() string {
	return "{{ .Name | snake_case }}"
}

func (e *{{ .Name }}) GetData() map[string]interface{} {
	return e.Data
}

func (e *{{ .Name }}) ShouldBroadcast() bool {
	return false // Set to true if this event should be broadcasted
}

func (e *{{ .Name }}) BroadcastChannels() []string {
	return []string{
		// Add broadcast channels here
		// "channel.name",
	}
}
`
}

func getMailStub() string {
	return `package mail

import (
	"bytes"
	"html/template"
)

type {{ .Name }}Mail struct {
	// Add your mail properties here
	Data map[string]interface{}
}

func New{{ .Name }}Mail(data map[string]interface{}) *{{ .Name }}Mail {
	return &{{ .Name }}Mail{
		Data: data,
	}
}

func (m *{{ .Name }}Mail) Subject() string {
	return "{{ .Name | title | space_before_caps }}"
}

func (m *{{ .Name }}Mail) To() []string {
	// Return recipient email addresses
	if email, ok := m.Data["email"].(string); ok {
		return []string{email}
	}
	return []string{}
}

func (m *{{ .Name }}Mail) From() string {
	return "noreply@example.com"
}

func (m *{{ .Name }}Mail) Template() string {
	return "emails.{{ .Name | snake_case }}"
}

func (m *{{ .Name }}Mail) Build() (string, error) {
	tmpl := ` + "`" + `
<!DOCTYPE html>
<html>
<head>
    <title>{{.Subject}}</title>
</head>
<body>
    <h1>{{ .Name | title | space_before_caps }}</h1>
    <p>This is a sample email template.</p>
    {{range $key, $value := .Data}}
    <p><strong>{{$key}}:</strong> {{$value}}</p>
    {{end}}
</body>
</html>
` + "`" + `

	t, err := template.New("email").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	data := map[string]interface{}{
		"Subject": m.Subject(),
		"Data":    m.Data,
	}

	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
`
}

func getNotificationStub() string {
	return `package notifications

import (
	"github.com/rusman-plat-d/golaravel/app/mail"
)

type {{ .Name }}Notification struct {
	// Add your notification properties here
	Data map[string]interface{}
}

func New{{ .Name }}Notification(data map[string]interface{}) *{{ .Name }}Notification {
	return &{{ .Name }}Notification{
		Data: data,
	}
}

func (n *{{ .Name }}Notification) Via() []string {
	return []string{"mail", "database"}
}

func (n *{{ .Name }}Notification) ToMail(notifiable interface{}) interface{} {
	return mail.New{{ .Name | replace "Notification" "" }}Mail(n.Data)
}

func (n *{{ .Name }}Notification) ToDatabase(notifiable interface{}) map[string]interface{} {
	return map[string]interface{}{
		"title":   "{{ .Name | title | space_before_caps }}",
		"message": "You have a new notification",
		"data":    n.Data,
	}
}

func (n *{{ .Name }}Notification) ToArray(notifiable interface{}) map[string]interface{} {
	return n.ToDatabase(notifiable)
}
`
}

func getPolicyStub() string {
	return `package policies

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

type {{ .Name }}Policy struct {
	// Add your policy dependencies here
}

func New{{ .Name }}Policy() *{{ .Name }}Policy {
	return &{{ .Name }}Policy{}
}

func (p *{{ .Name }}Policy) ViewAny(user *models.User) bool {
	// Determine if the user can view any {{ .Model | lower | plural }}
	return true
}

func (p *{{ .Name }}Policy) View(user *models.User, {{ .Model | lower }} *models.{{ .Model }}) bool {
	// Determine if the user can view the {{ .Model | lower }}
	return true
}

func (p *{{ .Name }}Policy) Create(user *models.User) bool {
	// Determine if the user can create {{ .Model | lower | plural }}
	return true
}

func (p *{{ .Name }}Policy) Update(user *models.User, {{ .Model | lower }} *models.{{ .Model }}) bool {
	// Determine if the user can update the {{ .Model | lower }}
	return user.ID == {{ .Model | lower }}.CreatedBy
}

func (p *{{ .Name }}Policy) Delete(user *models.User, {{ .Model | lower }} *models.{{ .Model }}) bool {
	// Determine if the user can delete the {{ .Model | lower }}
	return user.ID == {{ .Model | lower }}.CreatedBy
}

func (p *{{ .Name }}Policy) Restore(user *models.User, {{ .Model | lower }} *models.{{ .Model }}) bool {
	// Determine if the user can restore the {{ .Model | lower }}
	return user.ID == {{ .Model | lower }}.CreatedBy
}

func (p *{{ .Name }}Policy) ForceDelete(user *models.User, {{ .Model | lower }} *models.{{ .Model }}) bool {
	// Determine if the user can permanently delete the {{ .Model | lower }}
	return false // Usually restricted to super admins
}
`
}

func getProviderStub() string {
	return `package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/container"
)

type {{ .Name }}ServiceProvider struct {
	// Add your provider properties here
}

func New{{ .Name }}ServiceProvider() *{{ .Name }}ServiceProvider {
	return &{{ .Name }}ServiceProvider{}
}

func (p *{{ .Name }}ServiceProvider) Register(container *container.Container) error {
	// Register services in the container
	
	// Example:
	// container.Bind("{{ .Name | snake_case }}.service", func(c *container.Container) interface{} {
	//     return services.New{{ .Name }}Service()
	// })

	return nil
}

func (p *{{ .Name }}ServiceProvider) Boot(container *container.Container) error {
	// Boot services after all providers have been registered
	
	// Example:
	// service := container.Make("{{ .Name | snake_case }}.service")
	// if s, ok := service.(interface{ Initialize() error }); ok {
	//     return s.Initialize()
	// }

	return nil
}

func (p *{{ .Name }}ServiceProvider) Provides() []string {
	return []string{
		// List the services this provider provides
		// "{{ .Name | snake_case }}.service",
	}
}
`
}

func getTestStub() string {
	return `package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test{{ .Name }}(t *testing.T) {
	// Add your test logic here
	
	t.Run("should pass", func(t *testing.T) {
		// Arrange
		expected := true
		
		// Act
		actual := true
		
		// Assert
		assert.Equal(t, expected, actual)
	})
	
	t.Run("should handle edge case", func(t *testing.T) {
		// Add edge case test
		assert.True(t, true)
	})
}

func Test{{ .Name }}_Integration(t *testing.T) {
	// Add integration test logic here
	
	t.Skip("Integration test - implement when needed")
}
`
}

func getUnitTestStub() string {
	return `package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock{{ .Name }} is a mock implementation
type Mock{{ .Name }} struct {
	mock.Mock
}

func (m *Mock{{ .Name }}) SomeMethod(param string) string {
	args := m.Called(param)
	return args.String(0)
}

func TestUnit{{ .Name }}(t *testing.T) {
	// Unit test with mocks
	
	t.Run("should call method with correct parameters", func(t *testing.T) {
		// Arrange
		mockObj := new(Mock{{ .Name }})
		mockObj.On("SomeMethod", "test").Return("result")
		
		// Act
		result := mockObj.SomeMethod("test")
		
		// Assert
		assert.Equal(t, "result", result)
		mockObj.AssertExpectations(t)
	})
}
`
}

func getCommandStub() string {
	return `package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var {{ .Name | lower }}Cmd = &cobra.Command{
	Use:   "{{ .Name | kebab_case }}",
	Short: "{{ .Name }} command description",
	Long:  ` + "`" + `{{ .Name }} command long description.` + "`" + `,
	RunE:  run{{ .Name }},
}

func init() {
	rootCmd.AddCommand({{ .Name | lower }}Cmd)
	
	// Add flags here
	// {{ .Name | lower }}Cmd.Flags().StringP("flag", "f", "", "Flag description")
	// {{ .Name | lower }}Cmd.Flags().BoolP("bool-flag", "b", false, "Boolean flag description")
}

func run{{ .Name }}(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Running {{ .Name }} command...")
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

	printSuccess("{{ .Name }} command completed successfully")
	return nil
}
`
}
