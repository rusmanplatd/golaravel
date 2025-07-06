package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var makeControllerCmd = &cobra.Command{
	Use:   "make:controller [name]",
	Short: "Create a new controller",
	Long:  `Create a new controller with optional resource methods, API methods, and middleware.`,
	Args:  cobra.ExactArgs(1),
	Run:   runMakeController,
}

var (
	controllerResource   bool
	controllerAPI        bool
	controllerMiddleware string
	controllerModel      string
	controllerService    string
	controllerInvokable  bool
	controllerParent     string
)

func init() {
	makeControllerCmd.Flags().BoolVarP(&controllerResource, "resource", "r", false, "Generate a resource controller")
	makeControllerCmd.Flags().BoolVar(&controllerAPI, "api", false, "Generate an API controller")
	makeControllerCmd.Flags().StringVarP(&controllerMiddleware, "middleware", "m", "", "Apply middleware to controller")
	makeControllerCmd.Flags().StringVar(&controllerModel, "model", "", "Generate controller for specific model")
	makeControllerCmd.Flags().StringVar(&controllerService, "service", "", "Inject service into controller")
	makeControllerCmd.Flags().BoolVar(&controllerInvokable, "invokable", false, "Generate single action controller")
	makeControllerCmd.Flags().StringVar(&controllerParent, "parent", "", "Generate nested resource controller")
}

func runMakeController(cmd *cobra.Command, args []string) {
	name := args[0]

	// Ensure name ends with Controller
	if !strings.HasSuffix(name, "Controller") {
		name += "Controller"
	}

	// Determine controller type and path
	var controllerPath string
	if controllerAPI {
		controllerPath = filepath.Join("app", "controllers", "api", name+".go")
	} else {
		controllerPath = filepath.Join("app", "controllers", "web", name+".go")
	}

	// Check if controller already exists
	if _, err := os.Stat(controllerPath); err == nil {
		fmt.Printf("Controller %s already exists!\n", name)
		return
	}

	// Create controller directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(controllerPath), 0755); err != nil {
		fmt.Printf("Error creating controller directory: %v\n", err)
		return
	}

	// Generate controller content
	content, err := generateControllerContent(name)
	if err != nil {
		fmt.Printf("Error generating controller content: %v\n", err)
		return
	}

	// Write controller file
	if err := os.WriteFile(controllerPath, []byte(content), 0644); err != nil {
		fmt.Printf("Error writing controller file: %v\n", err)
		return
	}

	fmt.Printf("Controller %s created successfully.\n", name)

	// Generate related files if requested
	if controllerModel != "" {
		generateModelIfNotExists(controllerModel)
	}

	if controllerService != "" {
		generateServiceIfNotExists(controllerService)
	}
}

func generateControllerContent(name string) (string, error) {
	var tmpl *template.Template
	var err error

	if controllerInvokable {
		tmpl, err = template.New("invokable").Parse(invokableControllerTemplate)
	} else if controllerResource {
		if controllerAPI {
			tmpl, err = template.New("api-resource").Parse(apiResourceControllerTemplate)
		} else {
			tmpl, err = template.New("resource").Parse(resourceControllerTemplate)
		}
	} else {
		tmpl, err = template.New("basic").Parse(basicControllerTemplate)
	}

	if err != nil {
		return "", err
	}

	data := struct {
		Name       string
		Package    string
		Model      string
		Service    string
		Middleware string
		Parent     string
		API        bool
	}{
		Name:       name,
		Package:    getPackageName(controllerAPI),
		Model:      controllerModel,
		Service:    controllerService,
		Middleware: controllerMiddleware,
		Parent:     controllerParent,
		API:        controllerAPI,
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func getPackageName(isAPI bool) string {
	if isAPI {
		return "api"
	}
	return "web"
}

func generateModelIfNotExists(modelName string) {
	modelPath := filepath.Join("app", "models", strings.ToLower(modelName)+".go")
	if _, err := os.Stat(modelPath); err == nil {
		return // Model already exists
	}

	// Generate model using make:model command
	fmt.Printf("Generating model %s...\n", modelName)
	// This would call the make:model command
}

func generateServiceIfNotExists(serviceName string) {
	servicePath := filepath.Join("app", "services", strings.ToLower(serviceName)+"_service.go")
	if _, err := os.Stat(servicePath); err == nil {
		return // Service already exists
	}

	// Generate service using make:service command
	fmt.Printf("Generating service %s...\n", serviceName)
	// This would call the make:service command
}

// Controller templates

const basicControllerTemplate = `package {{.Package}}

import (
	"net/http"

	"github.com/gin-gonic/gin"
	{{if .Service}}"github.com/rusman-plat-d/golaravel/app/services"{{end}}
	{{if .Model}}"github.com/rusman-plat-d/golaravel/app/models"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles HTTP requests
type {{.Name}} struct {
	{{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}) *{{.Name}} {
	return &{{.Name}}{
		{{if .Service}}{{.Service}}Service: {{.Service}}Service,{{end}}
	}
}

// Handle handles the request
func (c *{{.Name}}) Handle(ctx *gin.Context) {
	// TODO: Implement your logic here
	response.Success(ctx, gin.H{
		"message": "Hello from {{.Name}}",
	})
}
`

const invokableControllerTemplate = `package {{.Package}}

import (
	"net/http"

	"github.com/gin-gonic/gin"
	{{if .Service}}"github.com/rusman-plat-d/golaravel/app/services"{{end}}
	{{if .Model}}"github.com/rusman-plat-d/golaravel/app/models"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles a single action
type {{.Name}} struct {
	{{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}) *{{.Name}} {
	return &{{.Name}}{
		{{if .Service}}{{.Service}}Service: {{.Service}}Service,{{end}}
	}
}

// __invoke handles the single action
func (c *{{.Name}}) __invoke(ctx *gin.Context) {
	// TODO: Implement your logic here
	response.Success(ctx, gin.H{
		"message": "Hello from {{.Name}}",
	})
}
`

const resourceControllerTemplate = `package {{.Package}}

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	{{if .Service}}"github.com/rusman-plat-d/golaravel/app/services"{{end}}
	{{if .Model}}"github.com/rusman-plat-d/golaravel/app/models"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles resource operations
type {{.Name}} struct {
	{{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}) *{{.Name}} {
	return &{{.Name}}{
		{{if .Service}}{{.Service}}Service: {{.Service}}Service,{{end}}
	}
}

// Index displays a listing of the resource
func (c *{{.Name}}) Index(ctx *gin.Context) {
	// TODO: Implement index logic
	response.Success(ctx, gin.H{
		"message": "Index method",
	})
}

// Show displays the specified resource
func (c *{{.Name}}) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement show logic
	response.Success(ctx, gin.H{
		"message": "Show method",
		"id":      id,
	})
}

// Create shows the form for creating a new resource
func (c *{{.Name}}) Create(ctx *gin.Context) {
	// TODO: Implement create form logic
	response.Success(ctx, gin.H{
		"message": "Create form",
	})
}

// Store stores a newly created resource
func (c *{{.Name}}) Store(ctx *gin.Context) {
	// TODO: Implement store logic
	response.Success(ctx, gin.H{
		"message": "Store method",
	})
}

// Edit shows the form for editing the specified resource
func (c *{{.Name}}) Edit(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement edit form logic
	response.Success(ctx, gin.H{
		"message": "Edit form",
		"id":      id,
	})
}

// Update updates the specified resource
func (c *{{.Name}}) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement update logic
	response.Success(ctx, gin.H{
		"message": "Update method",
		"id":      id,
	})
}

// Destroy removes the specified resource
func (c *{{.Name}}) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement destroy logic
	response.Success(ctx, gin.H{
		"message": "Destroy method",
		"id":      id,
	})
}
`

const apiResourceControllerTemplate = `package {{.Package}}

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	{{if .Service}}"github.com/rusman-plat-d/golaravel/app/services"{{end}}
	{{if .Model}}"github.com/rusman-plat-d/golaravel/app/models"{{end}}
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles API resource operations
type {{.Name}} struct {
	{{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}({{if .Service}}{{.Service}}Service services.{{.Service}}ServiceInterface{{end}}) *{{.Name}} {
	return &{{.Name}}{
		{{if .Service}}{{.Service}}Service: {{.Service}}Service,{{end}}
	}
}

// Index displays a listing of the resource
func (c *{{.Name}}) Index(ctx *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	
	// TODO: Implement index logic with pagination
	response.Success(ctx, gin.H{
		"data": []interface{}{},
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": 0,
		},
	})
}

// Show displays the specified resource
func (c *{{.Name}}) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement show logic
	response.Success(ctx, gin.H{
		"data": gin.H{
			"id": id,
		},
	})
}

// Store stores a newly created resource
func (c *{{.Name}}) Store(ctx *gin.Context) {
	// TODO: Implement store logic with validation
	response.Success(ctx, gin.H{
		"message": "Resource created successfully",
		"data":    gin.H{},
	})
}

// Update updates the specified resource
func (c *{{.Name}}) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement update logic with validation
	response.Success(ctx, gin.H{
		"message": "Resource updated successfully",
		"data": gin.H{
			"id": id,
		},
	})
}

// Destroy removes the specified resource
func (c *{{.Name}}) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	
	// TODO: Implement destroy logic
	response.Success(ctx, gin.H{
		"message": "Resource deleted successfully",
	})
}
`
