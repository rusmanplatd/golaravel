package facades

import (
	"io"

	"github.com/rusman-plat-d/golaravel/internal/facades"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

// ViewFacade provides static access to template engine services
type ViewFacade struct {
	*facades.FacadeRoot
}

// NewViewFacade creates a new View facade
func NewViewFacade() *ViewFacade {
	return &ViewFacade{
		FacadeRoot: facades.NewFacadeRoot("template.engine"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *ViewFacade) GetFacadeAccessor() string {
	return "template.engine"
}

// Global View facade instance
var View = NewViewFacade()

// Make renders a template with data and returns the result as a string
func Make(name string, data interface{}) (string, error) {
	instance, err := View.GetInstance()
	if err != nil {
		return "", err
	}

	engine := instance.(template.TemplateEngine)
	return engine.Render(name, data)
}

// Render renders a template with data and returns the result as a string
func Render(name string, data interface{}) (string, error) {
	return Make(name, data)
}

// RenderToWriter renders a template to a writer
func RenderToWriter(w io.Writer, name string, data interface{}) error {
	instance, err := View.GetInstance()
	if err != nil {
		return err
	}

	engine := instance.(template.TemplateEngine)
	return engine.RenderToWriter(w, name, data)
}

// Exists checks if a template exists
func Exists(name string) bool {
	instance, err := View.GetInstance()
	if err != nil {
		return false
	}

	engine := instance.(template.TemplateEngine)
	return engine.HasTemplate(name)
}

// Share adds global template data
func Share(key string, value interface{}) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	if bladeEngine, ok := engine.(*template.BladeEngine); ok {
		bladeEngine.Share(key, value)
	}
}

// Composer adds view composers
func Composer(views []string, callback func(map[string]interface{}) map[string]interface{}) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	if bladeEngine, ok := engine.(*template.BladeEngine); ok {
		bladeEngine.ComposerFunc(views, callback)
	}
}

// Creator adds view creators
func Creator(views []string, callback func(map[string]interface{}) map[string]interface{}) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	if bladeEngine, ok := engine.(*template.BladeEngine); ok {
		bladeEngine.CreatorFunc(views, callback)
	}
}

// AddNamespace adds a namespace for templates
func AddNamespace(namespace, path string) {
	// This would be implemented to add template namespaces
	// For now, it's a placeholder
}

// AddExtension adds a file extension for templates
func AddExtension(extension string) {
	// This would be implemented to add template extensions
	// For now, it's a placeholder
}

// AddFunction adds a custom template function
func AddFunction(name string, fn interface{}) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	engine.AddFunction(name, fn)
}

// ClearCache clears the template cache
func ClearCache() {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	engine.ClearCache()
}

// SetLayout sets the default layout
func SetLayout(layout string) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	engine.SetLayout(layout)
}

// ShareMany adds multiple global data items
func ShareMany(data map[string]interface{}) {
	instance, err := View.GetInstance()
	if err != nil {
		return
	}

	engine := instance.(template.TemplateEngine)
	if bladeEngine, ok := engine.(*template.BladeEngine); ok {
		bladeEngine.ShareMany(data)
	}
}
