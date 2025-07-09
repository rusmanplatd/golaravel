package template

import (
	"net/http"

	"github.com/gin-gonic/gin/render"
)

// BladeRender implements gin's render.HTMLRender interface using our BladeEngine
type BladeRender struct {
	engine *BladeEngine
}

// NewBladeRender creates a new Blade renderer
func NewBladeRender(engine *BladeEngine) *BladeRender {
	return &BladeRender{
		engine: engine,
	}
}

// Instance implements render.HTMLRender interface
func (r *BladeRender) Instance(name string, data interface{}) render.Render {
	return &BladeInstance{
		engine:   r.engine,
		template: name,
		data:     data,
	}
}

// BladeInstance represents a single Blade template render instance
type BladeInstance struct {
	engine   *BladeEngine
	template string
	data     interface{}
}

// Render implements render.Render interface
func (b *BladeInstance) Render(w http.ResponseWriter) error {
	b.WriteContentType(w)
	return b.engine.RenderToWriter(w, b.template, b.data)
}

// WriteContentType implements render.Render interface
func (b *BladeInstance) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
	}
}

// LoadHTMLGlob loads templates from a glob pattern
func (r *BladeRender) LoadHTMLGlob(pattern string) {
	// Our engine loads templates from directory, so this is a no-op
	// Templates are loaded via the engine's LoadTemplates method
}

// LoadHTMLFiles loads templates from files
func (r *BladeRender) LoadHTMLFiles(files ...string) {
	// Our engine loads templates from directory, so this is a no-op
	// Templates are loaded via the engine's LoadTemplates method
}

// SetFuncMap sets template functions
func (r *BladeRender) SetFuncMap(funcMap map[string]interface{}) {
	// Add functions to the engine
	for name, fn := range funcMap {
		r.engine.AddFunction(name, fn)
	}
}
