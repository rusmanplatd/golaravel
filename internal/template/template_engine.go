package template

import (
	"io"
)

// TemplateEngine defines the interface for template engines
type TemplateEngine interface {
	// Render renders a template with data and returns the result as a string
	Render(name string, data interface{}) (string, error)

	// RenderToWriter renders a template to a writer
	RenderToWriter(w io.Writer, name string, data interface{}) error

	// AddTemplate adds a template from string content
	AddTemplate(name, content string) error

	// LoadTemplates loads templates from a directory
	LoadTemplates(dir string) error

	// HasTemplate checks if a template exists
	HasTemplate(name string) bool

	// SetLayout sets the default layout (for engines that support it)
	SetLayout(layout string)

	// AddFunction adds a custom template function
	AddFunction(name string, fn interface{})

	// ClearCache clears the template cache
	ClearCache()
}
