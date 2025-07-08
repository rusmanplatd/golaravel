package template

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// HTMLEngine implements TemplateEngine using Go's html/template
type HTMLEngine struct {
	mu          sync.RWMutex
	templates   *template.Template
	viewsPath   string
	functions   template.FuncMap
	logger      logger.Logger
	debug       bool
	composerMgr *ViewComposerManager
	globalData  map[string]interface{}
}

// NewHTMLEngine creates a new HTML template engine
func NewHTMLEngine(viewsPath string, logger logger.Logger, debug bool) *HTMLEngine {
	engine := &HTMLEngine{
		viewsPath:   viewsPath,
		functions:   make(template.FuncMap),
		logger:      logger,
		debug:       debug,
		composerMgr: NewViewComposerManager(),
		globalData:  make(map[string]interface{}),
	}

	// Add default template functions
	engine.addDefaultFunctions()

	return engine
}

// Render renders a template with data
func (e *HTMLEngine) Render(name string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := e.RenderToWriter(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderToWriter renders a template to a writer
func (e *HTMLEngine) RenderToWriter(w io.Writer, name string, data interface{}) error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.templates == nil {
		return fmt.Errorf("templates not loaded")
	}

	// Ensure data is a map for template context
	templateData := e.prepareTemplateData(data)

	// Apply view composers
	templateData = e.composerMgr.ComposeView(name, templateData)

	// Execute the template
	return e.templates.ExecuteTemplate(w, name, templateData)
}

// AddTemplate adds a template from string
func (e *HTMLEngine) AddTemplate(name, content string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Initialize templates if not exists
	if e.templates == nil {
		e.templates = template.New("").Funcs(e.functions)
	}

	// Create and parse the template
	_, err := e.templates.New(name).Parse(content)
	if err != nil {
		return fmt.Errorf("failed to parse template %s: %w", name, err)
	}

	if e.debug && e.logger != nil {
		e.logger.Debug("Template added",
			logger.String("name", name),
			logger.Int("size", len(content)))
	}

	return nil
}

// LoadTemplates loads templates from directory
func (e *HTMLEngine) LoadTemplates(dir string) error {
	if dir == "" {
		dir = e.viewsPath
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// Initialize templates
	e.templates = template.New("").Funcs(e.functions)

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Process .html, .htm, or .tmpl files
		if !strings.HasSuffix(path, ".html") &&
			!strings.HasSuffix(path, ".htm") &&
			!strings.HasSuffix(path, ".tmpl") {
			return nil
		}

		// Read template file
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read template file %s: %w", path, err)
		}

		// Get template name (relative to views directory)
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}

		// Remove file extension for template name
		name := strings.TrimSuffix(relPath, filepath.Ext(relPath))

		// Convert path separators to dots for template names
		name = strings.ReplaceAll(name, string(filepath.Separator), ".")

		// Parse template
		_, err = e.templates.New(name).Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		if e.debug && e.logger != nil {
			e.logger.Debug("Template loaded",
				logger.String("name", name),
				logger.String("path", path))
		}

		return nil
	})
}

// SetLayout sets the default layout (not used in html/template, kept for interface compatibility)
func (e *HTMLEngine) SetLayout(layout string) {
	// html/template doesn't have a concept of default layout like Blade
	// This is kept for interface compatibility
}

// AddFunction adds a custom template function
func (e *HTMLEngine) AddFunction(name string, fn interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.functions[name] = fn

	// If templates are already loaded, we need to reload them with new functions
	if e.templates != nil {
		// Store current template names for reloading
		if e.debug && e.logger != nil {
			e.logger.Debug("Template function added, templates will be reloaded",
				logger.String("function", name))
		}
	}
}

// HasTemplate checks if a template exists
func (e *HTMLEngine) HasTemplate(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.templates == nil {
		return false
	}

	tmpl := e.templates.Lookup(name)
	return tmpl != nil
}

// GetTemplate gets a template by name
func (e *HTMLEngine) GetTemplate(name string) (*template.Template, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.templates == nil {
		return nil, fmt.Errorf("templates not loaded")
	}

	tmpl := e.templates.Lookup(name)
	if tmpl == nil {
		return nil, fmt.Errorf("template %s not found", name)
	}

	return tmpl, nil
}

// ClearCache clears the template cache (reloads templates)
func (e *HTMLEngine) ClearCache() {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Clear templates to force reload
	e.templates = nil

	if e.debug && e.logger != nil {
		e.logger.Debug("Template cache cleared")
	}
}

// GetComposerManager returns the view composer manager
func (e *HTMLEngine) GetComposerManager() *ViewComposerManager {
	return e.composerMgr
}

// Composer registers a view composer for specific views
func (e *HTMLEngine) Composer(views []string, composer ViewComposer) {
	e.composerMgr.Composer(views, composer)
}

// ComposerFunc registers a function as a view composer
func (e *HTMLEngine) ComposerFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.ComposerFunc(views, fn)
}

// Creator registers a view creator for specific views
func (e *HTMLEngine) Creator(views []string, creator ViewCreator) {
	e.composerMgr.Creator(views, creator)
}

// CreatorFunc registers a function as a view creator
func (e *HTMLEngine) CreatorFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.CreatorFunc(views, fn)
}

// Share adds global template data
func (e *HTMLEngine) Share(key string, value interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalData[key] = value
	e.composerMgr.Share(key, value)
}

// ShareMany adds multiple global template data
func (e *HTMLEngine) ShareMany(data map[string]interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for key, value := range data {
		e.globalData[key] = value
	}
	e.composerMgr.ShareMany(data)
}

// prepareTemplateData prepares data for template rendering
func (e *HTMLEngine) prepareTemplateData(data interface{}) map[string]interface{} {
	var templateData map[string]interface{}

	// Convert data to map
	switch v := data.(type) {
	case map[string]interface{}:
		templateData = make(map[string]interface{})
		for key, value := range v {
			templateData[key] = value
		}
	case nil:
		templateData = make(map[string]interface{})
	default:
		templateData = map[string]interface{}{"data": data}
	}

	// Add global data
	e.mu.RLock()
	for key, value := range e.globalData {
		if _, exists := templateData[key]; !exists {
			templateData[key] = value
		}
	}
	e.mu.RUnlock()

	return templateData
}

// addDefaultFunctions adds default template functions
func (e *HTMLEngine) addDefaultFunctions() {
	// String manipulation functions
	e.functions["upper"] = strings.ToUpper
	e.functions["lower"] = strings.ToLower
	e.functions["title"] = strings.Title
	e.functions["trim"] = strings.TrimSpace
	e.functions["join"] = strings.Join
	e.functions["split"] = strings.Split
	e.functions["contains"] = strings.Contains
	e.functions["hasPrefix"] = strings.HasPrefix
	e.functions["hasSuffix"] = strings.HasSuffix
	e.functions["replace"] = strings.ReplaceAll

	// Utility functions
	e.functions["len"] = func(v interface{}) int {
		switch val := v.(type) {
		case string:
			return len(val)
		case []interface{}:
			return len(val)
		case map[string]interface{}:
			return len(val)
		default:
			return 0
		}
	}

	e.functions["default"] = func(defaultValue, value interface{}) interface{} {
		if value == nil || value == "" {
			return defaultValue
		}
		return value
	}

	e.functions["add"] = func(a, b int) int {
		return a + b
	}

	e.functions["sub"] = func(a, b int) int {
		return a - b
	}

	e.functions["mul"] = func(a, b int) int {
		return a * b
	}

	e.functions["div"] = func(a, b int) int {
		if b == 0 {
			return 0
		}
		return a / b
	}

	// Comparison functions
	e.functions["eq"] = func(a, b interface{}) bool {
		return a == b
	}

	e.functions["ne"] = func(a, b interface{}) bool {
		return a != b
	}

	e.functions["lt"] = func(a, b interface{}) bool {
		switch va := a.(type) {
		case int:
			if vb, ok := b.(int); ok {
				return va < vb
			}
		case float64:
			if vb, ok := b.(float64); ok {
				return va < vb
			}
		case string:
			if vb, ok := b.(string); ok {
				return va < vb
			}
		}
		return false
	}

	e.functions["le"] = func(a, b interface{}) bool {
		switch va := a.(type) {
		case int:
			if vb, ok := b.(int); ok {
				return va <= vb
			}
		case float64:
			if vb, ok := b.(float64); ok {
				return va <= vb
			}
		case string:
			if vb, ok := b.(string); ok {
				return va <= vb
			}
		}
		return false
	}

	e.functions["gt"] = func(a, b interface{}) bool {
		switch va := a.(type) {
		case int:
			if vb, ok := b.(int); ok {
				return va > vb
			}
		case float64:
			if vb, ok := b.(float64); ok {
				return va > vb
			}
		case string:
			if vb, ok := b.(string); ok {
				return va > vb
			}
		}
		return false
	}

	e.functions["ge"] = func(a, b interface{}) bool {
		switch va := a.(type) {
		case int:
			if vb, ok := b.(int); ok {
				return va >= vb
			}
		case float64:
			if vb, ok := b.(float64); ok {
				return va >= vb
			}
		case string:
			if vb, ok := b.(string); ok {
				return va >= vb
			}
		}
		return false
	}

	// Template inclusion helper
	e.functions["template"] = func(name string, data interface{}) (template.HTML, error) {
		var buf bytes.Buffer
		err := e.RenderToWriter(&buf, name, data)
		if err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil
	}

	// HTML helper
	e.functions["safeHTML"] = func(s string) template.HTML {
		return template.HTML(s)
	}

	// URL helper
	e.functions["url"] = func(path string) string {
		// This will be enhanced with actual URL generation
		if strings.HasPrefix(path, "/") {
			return path
		}
		return "/" + path
	}

	// Asset helper
	e.functions["asset"] = func(path string) string {
		// This will be enhanced with actual asset URL generation
		return "/assets/" + strings.TrimPrefix(path, "/")
	}
}

// SetGlobalHTMLEngine sets the global HTML engine instance
var globalHTMLEngine *HTMLEngine
var globalEngineMu sync.RWMutex

func SetGlobalHTMLEngine(engine *HTMLEngine) {
	globalEngineMu.Lock()
	defer globalEngineMu.Unlock()
	globalHTMLEngine = engine
}

func GetGlobalHTMLEngine() *HTMLEngine {
	globalEngineMu.RLock()
	defer globalEngineMu.RUnlock()
	return globalHTMLEngine
}

// Global template functions using the global engine
func RenderHTML(name string, data interface{}) (string, error) {
	engine := GetGlobalHTMLEngine()
	if engine == nil {
		return "", fmt.Errorf("global HTML template engine not set")
	}
	return engine.Render(name, data)
}

func RenderHTMLToWriter(w io.Writer, name string, data interface{}) error {
	engine := GetGlobalHTMLEngine()
	if engine == nil {
		return fmt.Errorf("global HTML template engine not set")
	}
	return engine.RenderToWriter(w, name, data)
}

func HasHTMLTemplate(name string) bool {
	engine := GetGlobalHTMLEngine()
	if engine == nil {
		return false
	}
	return engine.HasTemplate(name)
}
