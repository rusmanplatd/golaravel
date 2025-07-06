package template

import (
	"net/http"

	"github.com/gin-gonic/gin/render"
)

// BladeRender implements gin's HTMLRender interface for Blade templates
type BladeRender struct {
	engine *BladeEngine
}

// NewBladeRender creates a new Blade renderer for Gin
func NewBladeRender(engine *BladeEngine) *BladeRender {
	return &BladeRender{
		engine: engine,
	}
}

// Instance implements render.HTMLRender interface
func (r *BladeRender) Instance(name string, data interface{}) render.Render {
	return &BladeInstance{
		Template: name,
		Data:     data,
		engine:   r.engine,
	}
}

// BladeInstance represents a single template instance to be rendered
type BladeInstance struct {
	Template string
	Data     interface{}
	engine   *BladeEngine
}

// Render implements render.Render interface
func (r *BladeInstance) Render(w http.ResponseWriter) error {
	// Set content type
	r.WriteContentType(w)

	// Render template
	return r.engine.RenderToWriter(w, r.Template, r.Data)
}

// WriteContentType implements render.Render interface
func (r *BladeInstance) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
	}
}
