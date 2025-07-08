package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// MakeControllerCommand generates controller files
type MakeControllerCommand struct {
	*framework.BaseCommand
}

// NewMakeControllerCommand creates a new make:controller command
func NewMakeControllerCommand() *MakeControllerCommand {
	cmd := &MakeControllerCommand{
		BaseCommand: framework.NewBaseCommand(
			"make:controller {name} {--resource} {--api} {--model=} {--parent=}",
			"Create a new controller class",
		),
	}
	return cmd
}

// Handle executes the command
func (c *MakeControllerCommand) Handle() error {
	name := c.Argument("arg0")
	if name == nil {
		c.Error("Controller name is required")
		return fmt.Errorf("controller name is required")
	}

	controllerName := name.(string)

	// Ensure name ends with "Controller"
	if !strings.HasSuffix(controllerName, "Controller") {
		controllerName += "Controller"
	}

	isResource := c.Option("resource") != nil
	isAPI := c.Option("api") != nil
	model := c.Option("model")
	parent := c.Option("parent")

	c.Info(fmt.Sprintf("Creating controller: %s", controllerName))

	// Determine directory and template
	var directory string
	var templateContent string

	if isAPI {
		directory = "app/controllers/api"
		templateContent = c.getAPIControllerTemplate()
	} else {
		directory = "app/controllers/web"
		templateContent = c.getWebControllerTemplate()
	}

	// Ensure directory exists
	if err := os.MkdirAll(directory, 0755); err != nil {
		c.Error(fmt.Sprintf("Failed to create directory: %v", err))
		return err
	}

	// Check if file already exists
	filename := strings.ToLower(strings.ReplaceAll(controllerName, "Controller", "")) + "_controller.go"
	filePath := filepath.Join(directory, filename)

	if _, err := os.Stat(filePath); err == nil {
		if !c.Confirm(fmt.Sprintf("Controller %s already exists. Overwrite?", filename)) {
			c.Warn("Operation cancelled")
			return nil
		}
	}

	// Prepare template data
	data := map[string]interface{}{
		"Name":       controllerName,
		"IsResource": isResource,
		"IsAPI":      isAPI,
		"Model":      model,
		"Parent":     parent,
		"Package":    c.getPackageName(directory),
	}

	// Generate file
	if err := c.generateFile(filePath, templateContent, data); err != nil {
		c.Error(fmt.Sprintf("Failed to generate controller: %v", err))
		return err
	}

	c.Success(fmt.Sprintf("Controller created successfully: %s", filePath))

	// Show next steps
	c.Line("")
	c.Info("Next steps:")
	c.Line("1. Define your routes in routes/web.go or routes/api.go")
	if isResource {
		c.Line("2. Implement the resource methods (Index, Show, Store, Update, Destroy)")
	} else {
		c.Line("2. Implement your controller methods")
	}
	if model != nil {
		c.Line(fmt.Sprintf("3. Make sure your %s model exists", model))
	}

	return nil
}

// generateFile creates a file from template
func (c *MakeControllerCommand) generateFile(filePath, templateContent string, data map[string]interface{}) error {
	tmpl, err := template.New("controller").Parse(templateContent)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// getPackageName determines the package name from directory
func (c *MakeControllerCommand) getPackageName(directory string) string {
	if strings.Contains(directory, "api") {
		return "api"
	}
	return "web"
}

// getWebControllerTemplate returns the web controller template
func (c *MakeControllerCommand) getWebControllerTemplate() string {
	if c.Option("resource") != nil {
		return c.getResourceControllerTemplate()
	}
	return `package {{.Package}}

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles HTTP requests for {{.Name | lower}}
type {{.Name}} struct {
	// Add your dependencies here
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{
		// Initialize dependencies
	}
}

// YourMethod handles your custom logic
func (c *{{.Name}}) YourMethod(ctx *gin.Context) {
	// Add your logic here
	response.Success(ctx, gin.H{
		"message": "Hello from {{.Name}}",
	})
}
`
}

// getAPIControllerTemplate returns the API controller template
func (c *MakeControllerCommand) getAPIControllerTemplate() string {
	if c.Option("resource") != nil {
		return c.getResourceControllerTemplate()
	}
	return `package {{.Package}}

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles API requests for {{.Name | lower}}
type {{.Name}} struct {
	// Add your dependencies here
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{
		// Initialize dependencies
	}
}

// YourMethod handles your custom API logic
func (c *{{.Name}}) YourMethod(ctx *gin.Context) {
	// Add your API logic here
	response.JSON(ctx, http.StatusOK, gin.H{
		"data": "Hello from {{.Name}}",
	})
}
`
}

// getResourceControllerTemplate returns the resource controller template
func (c *MakeControllerCommand) getResourceControllerTemplate() string {
	return `package {{.Package}}

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
{{if .Model}}	"github.com/rusman-plat-d/golaravel/app/models"{{end}}
)

// {{.Name}} handles HTTP requests for {{.Name | lower}}
type {{.Name}} struct {
	// Add your dependencies here
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{
		// Initialize dependencies
	}
}

// Index displays a listing of the resource
func (c *{{.Name}}) Index(ctx *gin.Context) {
	// Get all resources
	// Example: resources, err := c.service.GetAll()
	
	response.Success(ctx, gin.H{
		"data": []interface{}{},
		"meta": gin.H{
			"total": 0,
		},
	})
}

// Show displays the specified resource
func (c *{{.Name}}) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// Convert ID to appropriate type
	resourceID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid ID format")
		return
	}
	
	// Get resource by ID
	// Example: resource, err := c.service.GetByID(resourceID)
	
	response.Success(ctx, gin.H{
		"data": gin.H{
			"id": resourceID,
		},
	})
}

// Store stores a newly created resource
func (c *{{.Name}}) Store(ctx *gin.Context) {
	// Validate request
	// Example: var request requests.Create{{.Model}}Request
	// if err := ctx.ShouldBindJSON(&request); err != nil {
	//     response.ValidationError(ctx, err)
	//     return
	// }
	
	// Create resource
	// Example: resource, err := c.service.Create(request)
	
	response.Created(ctx, gin.H{
		"data": gin.H{
			"message": "Resource created successfully",
		},
	})
}

// Update updates the specified resource
func (c *{{.Name}}) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// Convert ID to appropriate type
	resourceID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid ID format")
		return
	}
	
	// Validate request
	// Example: var request requests.Update{{.Model}}Request
	// if err := ctx.ShouldBindJSON(&request); err != nil {
	//     response.ValidationError(ctx, err)
	//     return
	// }
	
	// Update resource
	// Example: resource, err := c.service.Update(resourceID, request)
	
	response.Success(ctx, gin.H{
		"data": gin.H{
			"id": resourceID,
			"message": "Resource updated successfully",
		},
	})
}

// Destroy removes the specified resource
func (c *{{.Name}}) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// Convert ID to appropriate type
	resourceID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid ID format")
		return
	}
	
	// Delete resource
	// Example: err := c.service.Delete(resourceID)
	
	response.Success(ctx, gin.H{
		"message": "Resource deleted successfully",
	})
}
`
}
