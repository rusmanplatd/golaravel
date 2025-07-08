package template

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin/render"
)

// HTMLRender implements gin's render.HTMLRender interface using our HTMLEngine
type HTMLRender struct {
	engine *HTMLEngine
}

// NewHTMLRender creates a new HTML renderer
func NewHTMLRender(engine *HTMLEngine) *HTMLRender {
	return &HTMLRender{
		engine: engine,
	}
}

// Instance implements render.HTMLRender interface
func (r *HTMLRender) Instance(name string, data interface{}) render.Render {
	return &HTMLInstance{
		engine:   r.engine,
		template: name,
		data:     data,
	}
}

// HTMLInstance represents a single template render instance
type HTMLInstance struct {
	engine   *HTMLEngine
	template string
	data     interface{}
}

// Render implements render.Render interface
func (h *HTMLInstance) Render(w http.ResponseWriter) error {
	h.WriteContentType(w)
	return h.engine.RenderToWriter(w, h.template, h.data)
}

// WriteContentType implements render.Render interface
func (h *HTMLInstance) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
	}
}

// LoadHTMLGlob loads templates from a glob pattern (compatibility function)
func (r *HTMLRender) LoadHTMLGlob(pattern string) {
	// This is for compatibility with Gin's LoadHTMLGlob
	// Our engine loads templates from directory, so this is a no-op
}

// LoadHTMLFiles loads templates from files (compatibility function)
func (r *HTMLRender) LoadHTMLFiles(files ...string) {
	// This is for compatibility with Gin's LoadHTMLFiles
	// Our engine loads templates from directory, so this is a no-op
}

// SetFuncMap sets template functions (compatibility function)
func (r *HTMLRender) SetFuncMap(funcMap template.FuncMap) {
	// Add functions to the engine
	for name, fn := range funcMap {
		r.engine.AddFunction(name, fn)
	}
}
