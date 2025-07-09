package template

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// BladeEngine implements Laravel Blade-like template engine
type BladeEngine struct {
	mu             sync.RWMutex
	templates      map[string]*BladeTemplate
	compiledCache  map[string]*CompiledTemplate
	viewsPath      string
	cachePath      string
	functions      template.FuncMap
	logger         logger.Logger
	debug          bool
	cacheEnabled   bool
	composerMgr    *ViewComposerManager
	globalData     map[string]interface{}
	componentPaths []string
	directivesMgr  *DirectiveManager
}

// BladeTemplate represents a Blade template
type BladeTemplate struct {
	Name         string
	Path         string
	Content      string
	CompiledCode string
	Dependencies []string
	ModTime      time.Time
	Hash         string
	Extends      string
	Sections     map[string]string
	Components   []string
	Includes     []string
}

// CompiledTemplate represents a compiled template
type CompiledTemplate struct {
	Template     *template.Template
	CompiledAt   time.Time
	Hash         string
	Dependencies []string
}

// BladeCompiler handles Blade syntax compilation
type BladeCompiler struct {
	engine     *BladeEngine
	directives map[string]DirectiveCompiler
	components map[string]ComponentCompiler
}

// DirectiveCompiler compiles Blade directives to Go template syntax
type DirectiveCompiler func(args string, content string) string

// ComponentCompiler compiles Blade components
type ComponentCompiler func(attributes map[string]string, slot string) string

// NewBladeEngine creates a new Blade template engine
func NewBladeEngine(viewsPath string, logger logger.Logger, debug bool) *BladeEngine {
	engine := &BladeEngine{
		templates:      make(map[string]*BladeTemplate),
		compiledCache:  make(map[string]*CompiledTemplate),
		viewsPath:      viewsPath,
		cachePath:      filepath.Join(viewsPath, "../cache/views"),
		functions:      make(template.FuncMap),
		logger:         logger,
		debug:          debug,
		cacheEnabled:   !debug,
		composerMgr:    NewViewComposerManager(),
		globalData:     make(map[string]interface{}),
		componentPaths: []string{filepath.Join(viewsPath, "components")},
		directivesMgr:  NewDirectiveManager(),
	}

	// Add default template functions
	engine.addDefaultFunctions()

	// Add Blade-specific helper functions
	engine.addBladeHelpers()

	// Ensure cache directory exists
	if engine.cacheEnabled {
		os.MkdirAll(engine.cachePath, 0755)
	}

	return engine
}

// Render renders a Blade template with data
func (e *BladeEngine) Render(name string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := e.RenderToWriter(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderToWriter renders a Blade template to a writer
func (e *BladeEngine) RenderToWriter(w io.Writer, name string, data interface{}) error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.debug && e.logger != nil {
		e.logger.Debug("Rendering Blade template", logger.String("name", name))
	}

	// Get or compile template
	compiledTemplate, err := e.getCompiledTemplate(name)
	if err != nil {
		return fmt.Errorf("failed to get compiled template %s: %w", name, err)
	}

	// Prepare template data
	templateData := e.prepareTemplateData(data)

	// Apply view composers
	templateData = e.composerMgr.ComposeView(name, templateData)

	if e.debug && e.logger != nil {
		e.logger.Debug("Executing Blade template", logger.String("name", name))
	}

	// Execute the template
	return compiledTemplate.Template.Execute(w, templateData)
}

// getCompiledTemplate gets or compiles a template
func (e *BladeEngine) getCompiledTemplate(name string) (*CompiledTemplate, error) {
	// Check if template exists
	bladeTemplate, exists := e.templates[name]
	if !exists {
		return nil, fmt.Errorf("template %s not found", name)
	}

	// Check cache if enabled
	if e.cacheEnabled {
		if compiled, exists := e.compiledCache[name]; exists {
			// Check if cache is still valid
			if compiled.Hash == bladeTemplate.Hash {
				return compiled, nil
			}
		}
	}

	// Compile template
	compiler := &BladeCompiler{engine: e}
	compiler.registerDirectives()

	compiledCode, err := compiler.compile(bladeTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to compile template %s: %w", name, err)
	}

	// Create master template with all templates for cross-references
	masterTemplate := template.New("master").Funcs(e.functions)

	// Add all templates to master template
	for tplName, tpl := range e.templates {
		if tplName == name {
			// Parse the current template
			_, err = masterTemplate.New(tplName).Parse(compiledCode)
		} else {
			// Compile and parse other templates
			otherCompiler := &BladeCompiler{engine: e}
			otherCompiler.registerDirectives()
			otherCompiledCode, err := otherCompiler.compile(tpl)
			if err != nil {
				// If other template fails, just skip it for now
				continue
			}
			_, err = masterTemplate.New(tplName).Parse(otherCompiledCode)
		}
		if err != nil {
			if e.debug && e.logger != nil {
				e.logger.Debug("Failed to parse template",
					logger.String("name", tplName),
					logger.ErrorField(err))
			}
			// Continue with other templates
		}
	}

	// Get the specific template we want
	tmpl := masterTemplate.Lookup(name)
	if tmpl == nil {
		return nil, fmt.Errorf("failed to find template %s in master template", name)
	}

	// Create compiled template
	compiled := &CompiledTemplate{
		Template:     tmpl,
		CompiledAt:   time.Now(),
		Hash:         bladeTemplate.Hash,
		Dependencies: bladeTemplate.Dependencies,
	}

	// Cache if enabled
	if e.cacheEnabled {
		e.compiledCache[name] = compiled
	}

	return compiled, nil
}

// AddTemplate adds a Blade template from string
func (e *BladeEngine) AddTemplate(name, content string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	bladeTemplate := &BladeTemplate{
		Name:         name,
		Content:      content,
		ModTime:      time.Now(),
		Hash:         e.generateHash(content),
		Sections:     make(map[string]string),
		Dependencies: []string{},
		Components:   []string{},
		Includes:     []string{},
	}

	// Parse template metadata
	e.parseTemplateMetadata(bladeTemplate)

	e.templates[name] = bladeTemplate

	// Clear cache for this template
	delete(e.compiledCache, name)

	if e.debug && e.logger != nil {
		e.logger.Debug("Blade template added",
			logger.String("name", name),
			logger.String("extends", bladeTemplate.Extends),
			logger.Int("sections", len(bladeTemplate.Sections)))
	}

	return nil
}

// LoadTemplates loads Blade templates from directory
func (e *BladeEngine) LoadTemplates(dir string) error {
	if dir == "" {
		dir = e.viewsPath
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// Clear existing templates
	e.templates = make(map[string]*BladeTemplate)
	e.compiledCache = make(map[string]*CompiledTemplate)

	// Walk through directory and load templates
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Process .blade.php, .blade.html, or .blade files
		if !strings.HasSuffix(path, ".blade.php") &&
			!strings.HasSuffix(path, ".blade.html") &&
			!strings.HasSuffix(path, ".blade") &&
			!strings.HasSuffix(path, ".html") {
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
		// Remove .blade extension if present
		if strings.HasSuffix(name, ".blade") {
			name = strings.TrimSuffix(name, ".blade")
		}

		// Convert path separators to dots for template names
		name = strings.ReplaceAll(name, string(filepath.Separator), ".")

		// Create Blade template
		bladeTemplate := &BladeTemplate{
			Name:         name,
			Path:         path,
			Content:      string(content),
			ModTime:      info.ModTime(),
			Hash:         e.generateHash(string(content)),
			Sections:     make(map[string]string),
			Dependencies: []string{},
			Components:   []string{},
			Includes:     []string{},
		}

		// Parse template metadata
		e.parseTemplateMetadata(bladeTemplate)

		e.templates[name] = bladeTemplate

		if e.debug && e.logger != nil {
			e.logger.Debug("Blade template loaded",
				logger.String("name", name),
				logger.String("path", path),
				logger.String("extends", bladeTemplate.Extends),
				logger.Int("sections", len(bladeTemplate.Sections)))
		}

		return nil
	})

	return err
}

// parseTemplateMetadata parses template metadata like @extends, @section, etc.
func (e *BladeEngine) parseTemplateMetadata(template *BladeTemplate) {
	content := template.Content

	// Extract @extends directive
	extendsRegex := regexp.MustCompile(`@extends\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	if matches := extendsRegex.FindStringSubmatch(content); len(matches) > 1 {
		template.Extends = matches[1]
		template.Dependencies = append(template.Dependencies, matches[1])
	}

	// Extract @section directives
	sectionRegex := regexp.MustCompile(`(?s)@section\s*\(\s*['"]([^'"]+)['"]\s*\)(.*?)@endsection`)
	sectionMatches := sectionRegex.FindAllStringSubmatch(content, -1)
	for _, match := range sectionMatches {
		if len(match) > 2 {
			sectionName := match[1]
			sectionContent := strings.TrimSpace(match[2])
			template.Sections[sectionName] = sectionContent
		}
	}

	// Extract @include directives
	includeRegex := regexp.MustCompile(`@include\s*\(\s*['"]([^'"]+)['"]\s*(?:,\s*[^)]+)?\)`)
	includeMatches := includeRegex.FindAllStringSubmatch(content, -1)
	for _, match := range includeMatches {
		if len(match) > 1 {
			includeName := match[1]
			template.Includes = append(template.Includes, includeName)
			template.Dependencies = append(template.Dependencies, includeName)
		}
	}

	// Extract <x-component> tags
	componentRegex := regexp.MustCompile(`<x-([a-zA-Z0-9\-\.]+)`)
	componentMatches := componentRegex.FindAllStringSubmatch(content, -1)
	for _, match := range componentMatches {
		if len(match) > 1 {
			componentName := match[1]
			template.Components = append(template.Components, componentName)
			template.Dependencies = append(template.Dependencies, "components."+componentName)
		}
	}
}

// generateHash generates a hash for template content
func (e *BladeEngine) generateHash(content string) string {
	hash := md5.Sum([]byte(content))
	return fmt.Sprintf("%x", hash)
}

// HasTemplate checks if a Blade template exists
func (e *BladeEngine) HasTemplate(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()

	_, exists := e.templates[name]
	return exists
}

// SetLayout sets the default layout (not used in Blade engine)
func (e *BladeEngine) SetLayout(layout string) {
	// This method is a no-op for Blade templates
}

// AddFunction adds a custom template function
func (e *BladeEngine) AddFunction(name string, fn interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.functions[name] = fn

	// Clear compiled cache since functions changed
	e.compiledCache = make(map[string]*CompiledTemplate)
}

// ClearCache clears the template cache
func (e *BladeEngine) ClearCache() {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Clear compiled cache
	e.compiledCache = make(map[string]*CompiledTemplate)

	// Remove cache files if cache directory exists
	if e.cacheEnabled && e.cachePath != "" {
		os.RemoveAll(e.cachePath)
		os.MkdirAll(e.cachePath, 0755)
	}

	if e.debug && e.logger != nil {
		e.logger.Debug("Blade template cache cleared")
	}
}

// GetComposerManager returns the view composer manager
func (e *BladeEngine) GetComposerManager() *ViewComposerManager {
	return e.composerMgr
}

// Composer registers a view composer for specific views
func (e *BladeEngine) Composer(views []string, composer ViewComposer) {
	e.composerMgr.Composer(views, composer)
}

// ComposerFunc registers a function as a view composer
func (e *BladeEngine) ComposerFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.ComposerFunc(views, fn)
}

// Creator registers a view creator for specific views
func (e *BladeEngine) Creator(views []string, creator ViewCreator) {
	e.composerMgr.Creator(views, creator)
}

// CreatorFunc registers a function as a view creator
func (e *BladeEngine) CreatorFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.CreatorFunc(views, fn)
}

// Share adds global template data
func (e *BladeEngine) Share(key string, value interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalData[key] = value
	e.composerMgr.Share(key, value)
}

// ShareMany adds multiple global template data
func (e *BladeEngine) ShareMany(data map[string]interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for key, value := range data {
		e.globalData[key] = value
	}
	e.composerMgr.ShareMany(data)
}

// prepareTemplateData prepares data for template rendering
func (e *BladeEngine) prepareTemplateData(data interface{}) map[string]interface{} {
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
func (e *BladeEngine) addDefaultFunctions() {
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

	// Math functions
	e.functions["add"] = func(a, b int) int { return a + b }
	e.functions["sub"] = func(a, b int) int { return a - b }
	e.functions["mul"] = func(a, b int) int { return a * b }
	e.functions["div"] = func(a, b int) int {
		if b == 0 {
			return 0
		}
		return a / b
	}

	// Comparison functions
	e.functions["eq"] = func(a, b interface{}) bool { return a == b }
	e.functions["ne"] = func(a, b interface{}) bool { return a != b }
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

	// URL helpers
	e.functions["url"] = func(path string) string {
		if strings.HasPrefix(path, "/") {
			return path
		}
		return "/" + path
	}

	e.functions["asset"] = func(path string) string {
		return "/assets/" + strings.TrimPrefix(path, "/")
	}

	// Laravel-like helpers
	e.functions["old"] = func(key string, defaultValue ...interface{}) interface{} {
		// This would integrate with session/form data
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	e.functions["csrf_token"] = func() string {
		// This would integrate with CSRF token generation
		return "csrf-token-placeholder"
	}

	e.functions["csrf_field"] = func() template.HTML {
		return template.HTML(`<input type="hidden" name="_token" value="csrf-token-placeholder">`)
	}

	e.functions["method_field"] = func(method string) template.HTML {
		return template.HTML(fmt.Sprintf(`<input type="hidden" name="_method" value="%s">`, method))
	}
}

// SetGlobalBladeEngine sets the global Blade engine instance
var globalBladeEngine *BladeEngine
var globalBladeEngineMu sync.RWMutex

func SetGlobalBladeEngine(engine *BladeEngine) {
	globalBladeEngineMu.Lock()
	defer globalBladeEngineMu.Unlock()
	globalBladeEngine = engine
}

func GetGlobalBladeEngine() *BladeEngine {
	globalBladeEngineMu.RLock()
	defer globalBladeEngineMu.RUnlock()
	return globalBladeEngine
}

// Global template functions using the global Blade engine
func RenderBlade(name string, data interface{}) (string, error) {
	engine := GetGlobalBladeEngine()
	if engine == nil {
		return "", fmt.Errorf("global Blade template engine not set")
	}
	return engine.Render(name, data)
}

func RenderBladeToWriter(w io.Writer, name string, data interface{}) error {
	engine := GetGlobalBladeEngine()
	if engine == nil {
		return fmt.Errorf("global Blade template engine not set")
	}
	return engine.RenderToWriter(w, name, data)
}

func HasBladeTemplate(name string) bool {
	engine := GetGlobalBladeEngine()
	if engine == nil {
		return false
	}
	return engine.HasTemplate(name)
}
