package template

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// BladeEngine implements Laravel Blade-like template engine
type BladeEngine struct {
	mu             sync.RWMutex
	templates      map[string]*BladeTemplate
	templateCache  *TemplateCache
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
	stackMgr       *StackManager
	errorHandler   ErrorHandler
	metrics        *BladeMetrics
	compilerOpts   *CompilerOptions
	hotReload      bool
	watchedFiles   map[string]time.Time
	reloadChannel  chan string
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
	// New fields for improvements
	LineMap  map[int]int // Maps compiled line numbers to source line numbers
	Errors   []TemplateError
	Warnings []TemplateWarning
	Metadata map[string]interface{}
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
	engine               *BladeEngine
	directives           map[string]DirectiveCompiler
	components           map[string]ComponentCompiler
	verbatimPlaceholders map[string]string
	loopVariables        map[string]string   // Track loop variables for context-aware conversion
	loopVariablesStack   []map[string]string // Stack to handle nested loops
	// Switch statement context
	switchVariable    string
	switchCaseHandled bool
}

// DirectiveCompiler compiles Blade directives to Go template syntax
type DirectiveCompiler func(args string, content string) string

// ComponentCompiler compiles Blade components
type ComponentCompiler func(attributes map[string]string, slot string) string

// ErrorHandler handles template errors
type ErrorHandler interface {
	HandleError(err error, template *BladeTemplate, context map[string]interface{}) error
}

// BladeMetrics tracks template performance metrics
type BladeMetrics struct {
	mu             sync.RWMutex
	renderCount    map[string]int64
	renderTime     map[string]time.Duration
	compileCount   map[string]int64
	compileTime    map[string]time.Duration
	cacheHits      int64
	cacheMisses    int64
	errorCount     int64
	lastRenderTime time.Time
}

// TemplateCache provides advanced caching capabilities
type TemplateCache struct {
	mu           sync.RWMutex
	cache        map[string]*CacheEntry
	maxSize      int
	currentSize  int
	evictionFunc func(key string, entry *CacheEntry)
}

// CacheEntry represents a cached template entry
type CacheEntry struct {
	Template   *CompiledTemplate
	Size       int
	AccessTime time.Time
	HitCount   int64
}

// CompilerOptions provides compiler configuration
type CompilerOptions struct {
	StrictMode       bool
	OptimizeOutput   bool
	PreserveComments bool
	SourceMaps       bool
	MinifyOutput     bool
	ValidateHTML     bool
}

// TemplateError represents a template compilation or runtime error
type TemplateError struct {
	Message    string
	Line       int
	Column     int
	SourceLine string
	Type       ErrorType
	Severity   ErrorSeverity
}

// TemplateWarning represents a template warning
type TemplateWarning struct {
	Message    string
	Line       int
	Column     int
	SourceLine string
	Type       WarningType
}

// ErrorType represents the type of template error
type ErrorType string

const (
	ErrorSyntax      ErrorType = "syntax"
	ErrorCompilation ErrorType = "compilation"
	ErrorRuntime     ErrorType = "runtime"
	ErrorDependency  ErrorType = "dependency"
	ErrorValidation  ErrorType = "validation"
)

// ErrorSeverity represents error severity levels
type ErrorSeverity string

const (
	SeverityError   ErrorSeverity = "error"
	SeverityWarning ErrorSeverity = "warning"
	SeverityInfo    ErrorSeverity = "info"
)

// WarningType represents the type of template warning
type WarningType string

const (
	WarningDeprecated    WarningType = "deprecated"
	WarningPerformance   WarningType = "performance"
	WarningBestPractice  WarningType = "best_practice"
	WarningAccessibility WarningType = "accessibility"
)

// NewBladeEngine creates a new Blade template engine
func NewBladeEngine(viewsPath string, logger logger.Logger, debug bool) *BladeEngine {
	engine := &BladeEngine{
		templates:      make(map[string]*BladeTemplate),
		templateCache:  NewTemplateCache(1000), // 1000 templates max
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
		stackMgr:       NewStackManager(),
		// Initialize new fields
		errorHandler: NewDefaultErrorHandler(),
		metrics:      NewBladeMetrics(),
		compilerOpts: NewDefaultCompilerOptions(),
		// Hot reload initialization
		hotReload:     debug, // Enable hot reload in debug mode
		watchedFiles:  make(map[string]time.Time),
		reloadChannel: make(chan string, 100),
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

// NewBladeMetrics creates a new metrics tracker
func NewBladeMetrics() *BladeMetrics {
	return &BladeMetrics{
		renderCount:  make(map[string]int64),
		renderTime:   make(map[string]time.Duration),
		compileCount: make(map[string]int64),
		compileTime:  make(map[string]time.Duration),
	}
}

// GetRenderCount returns the render count for a template
func (m *BladeMetrics) GetRenderCount(name string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.renderCount[name]
}

// GetAverageRenderTime returns the average render time for a template
func (m *BladeMetrics) GetAverageRenderTime(name string) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := m.renderCount[name]
	if count == 0 {
		return 0
	}
	return m.renderTime[name] / time.Duration(count)
}

// GetTotalRenderTime returns the total render time for a template
func (m *BladeMetrics) GetTotalRenderTime(name string) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.renderTime[name]
}

// GetCompileCount returns the compile count for a template
func (m *BladeMetrics) GetCompileCount(name string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.compileCount[name]
}

// GetAverageCompileTime returns the average compile time for a template
func (m *BladeMetrics) GetAverageCompileTime(name string) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := m.compileCount[name]
	if count == 0 {
		return 0
	}
	return m.compileTime[name] / time.Duration(count)
}

// GetCacheHitRate returns the cache hit rate as a percentage
func (m *BladeMetrics) GetCacheHitRate() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := m.cacheHits + m.cacheMisses
	if total == 0 {
		return 0.0
	}
	return float64(m.cacheHits) / float64(total)
}

// GetTopTemplates returns the top N templates by render count
func (m *BladeMetrics) GetTopTemplates(n int) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	type templateCount struct {
		name  string
		count int64
	}

	var templates []templateCount
	for name, count := range m.renderCount {
		templates = append(templates, templateCount{name, count})
	}

	// Sort by count descending
	for i := 0; i < len(templates)-1; i++ {
		for j := i + 1; j < len(templates); j++ {
			if templates[j].count > templates[i].count {
				templates[i], templates[j] = templates[j], templates[i]
			}
		}
	}

	// Return top N
	var result []string
	for i := 0; i < n && i < len(templates); i++ {
		result = append(result, templates[i].name)
	}
	return result
}

// Reset resets all metrics
func (m *BladeMetrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.renderCount = make(map[string]int64)
	m.renderTime = make(map[string]time.Duration)
	m.compileCount = make(map[string]int64)
	m.compileTime = make(map[string]time.Duration)
	m.cacheHits = 0
	m.cacheMisses = 0
	m.errorCount = 0
	m.lastRenderTime = time.Time{}
}

// NewTemplateCache creates a new template cache
func NewTemplateCache(maxSize int) *TemplateCache {
	return &TemplateCache{
		cache:   make(map[string]*CacheEntry),
		maxSize: maxSize,
	}
}

// Get retrieves a template from cache
func (tc *TemplateCache) Get(key string) (*CompiledTemplate, bool) {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	entry, exists := tc.cache[key]
	if !exists {
		return nil, false
	}

	// Update access time and hit count
	entry.AccessTime = time.Now()
	entry.HitCount++

	return entry.Template, true
}

// Set stores a template in cache
func (tc *TemplateCache) Set(key string, template *CompiledTemplate) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// Check if we need to evict entries
	if tc.currentSize >= tc.maxSize {
		tc.evictOldest()
	}

	entry := &CacheEntry{
		Template:   template,
		Size:       1, // Simple size calculation
		AccessTime: time.Now(),
		HitCount:   0,
	}

	tc.cache[key] = entry
	tc.currentSize++
}

// Delete removes a template from cache
func (tc *TemplateCache) Delete(key string) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	if entry, exists := tc.cache[key]; exists {
		delete(tc.cache, key)
		tc.currentSize--
		if tc.evictionFunc != nil {
			tc.evictionFunc(key, entry)
		}
	}
}

// Clear removes all templates from cache
func (tc *TemplateCache) Clear() {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.cache = make(map[string]*CacheEntry)
	tc.currentSize = 0
}

// Size returns the current cache size
func (tc *TemplateCache) Size() int {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.currentSize
}

// SetEvictionFunc sets a custom eviction function
func (tc *TemplateCache) SetEvictionFunc(fn func(key string, entry *CacheEntry)) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.evictionFunc = fn
}

// evictOldest removes the oldest entry from cache
func (tc *TemplateCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range tc.cache {
		if oldestKey == "" || entry.AccessTime.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.AccessTime
		}
	}

	if oldestKey != "" {
		if tc.evictionFunc != nil {
			tc.evictionFunc(oldestKey, tc.cache[oldestKey])
		}
		delete(tc.cache, oldestKey)
		tc.currentSize--
	}
}

// NewDefaultCompilerOptions creates default compiler options
func NewDefaultCompilerOptions() *CompilerOptions {
	return &CompilerOptions{
		StrictMode:       false,
		OptimizeOutput:   true,
		PreserveComments: false,
		SourceMaps:       true,
		MinifyOutput:     false,
		ValidateHTML:     false,
	}
}

// NewDefaultErrorHandler creates a default error handler
func NewDefaultErrorHandler() ErrorHandler {
	return &DefaultErrorHandler{}
}

// DefaultErrorHandler provides default error handling
type DefaultErrorHandler struct{}

// HandleError handles template errors
func (h *DefaultErrorHandler) HandleError(err error, template *BladeTemplate, context map[string]interface{}) error {
	// Add context information to error
	if template != nil {
		return fmt.Errorf("template error in '%s': %w", template.Name, err)
	}
	return fmt.Errorf("template error: %w", err)
}

// Render renders a Blade template with data
func (e *BladeEngine) Render(name string, data interface{}) (string, error) {
	start := time.Now()
	defer func() {
		e.recordRenderTime(name, time.Since(start))
	}()

	var buf bytes.Buffer
	if err := e.RenderToWriter(&buf, name, data); err != nil {
		e.recordError()
		return "", e.errorHandler.HandleError(err, e.templates[name], map[string]interface{}{
			"template": name,
			"data":     data,
		})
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
		// First check the new template cache
		if compiled, exists := e.templateCache.Get(name); exists {
			// Check if cache is still valid
			if compiled.Hash == bladeTemplate.Hash {
				e.recordCacheHit()
				return compiled, nil
			}
			// Remove invalid cache entry
			e.templateCache.Delete(name)
		}

		e.recordCacheMiss()
	}

	// Build inherited template content if template extends another
	templateContent := bladeTemplate.Content
	if bladeTemplate.Extends != "" {
		inheritedContent, err := e.buildInheritedTemplate(name)
		if err != nil {
			return nil, fmt.Errorf("failed to build inherited template %s: %w", name, err)
		}
		templateContent = inheritedContent
	}

	// Compile template
	compiler := &BladeCompiler{engine: e}
	compiler.registerDirectives()

	// Create a temporary template with the inherited content
	tempTemplate := &BladeTemplate{
		Name:         bladeTemplate.Name,
		Path:         bladeTemplate.Path,
		Content:      templateContent,
		ModTime:      bladeTemplate.ModTime,
		Hash:         bladeTemplate.Hash,
		Extends:      "", // Clear extends since we've already processed inheritance
		Sections:     bladeTemplate.Sections,
		Components:   bladeTemplate.Components,
		Includes:     bladeTemplate.Includes,
		Dependencies: bladeTemplate.Dependencies,
		LineMap:      make(map[int]int), // Initialize LineMap for source map generation
	}

	compiledCode, err := compiler.compile(tempTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to compile template %s: %w", name, err)
	}

	// Store the compiled code in the original template for debugging
	bladeTemplate.CompiledCode = compiledCode

	// Transfer source map data back to the original template
	if e.compilerOpts.SourceMaps && tempTemplate.LineMap != nil {
		bladeTemplate.LineMap = tempTemplate.LineMap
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
		e.templateCache.Set(name, compiled)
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
	e.templateCache.Delete(name)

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
	e.templateCache.Clear()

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
			LineMap:      make(map[int]int),
			Errors:       []TemplateError{},
			Warnings:     []TemplateWarning{},
			Metadata:     make(map[string]interface{}),
		}

		// Parse template metadata
		e.parseTemplateMetadata(bladeTemplate)

		// Validate template and collect errors/warnings
		e.validateTemplate(bladeTemplate)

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

	// Extract @section directives - handle both inline and block sections

	// First, handle inline sections: @section('name', 'content')
	inlineSectionRegex := regexp.MustCompile(`@section\s*\(\s*['"]([^'"]+)['"]\s*,\s*['"]([^'"]*)['"]\s*\)`)
	inlineSectionMatches := inlineSectionRegex.FindAllStringSubmatch(content, -1)
	for _, match := range inlineSectionMatches {
		if len(match) > 2 {
			sectionName := match[1]
			sectionContent := match[2]
			template.Sections[sectionName] = sectionContent
		}
	}

	// Then, handle block sections: @section('name')...@endsection
	blockSectionRegex := regexp.MustCompile(`(?s)@section\s*\(\s*['"]([^'"]+)['"]\s*\)(.*?)@endsection`)
	blockSectionMatches := blockSectionRegex.FindAllStringSubmatch(content, -1)
	for _, match := range blockSectionMatches {
		if len(match) > 2 {
			sectionName := match[1]
			sectionContent := strings.TrimSpace(match[2])
			// Only add if not already set by inline section
			if _, exists := template.Sections[sectionName]; !exists {
				template.Sections[sectionName] = sectionContent
			}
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
	e.templateCache.Clear()
}

// ClearCache clears the template cache
func (e *BladeEngine) ClearCache() {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Clear compiled cache
	e.templateCache.Clear()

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

// Share adds global data that will be available to all templates
func (e *BladeEngine) Share(key string, value interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalData[key] = value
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

	// Convert data to map[string]interface{}
	switch d := data.(type) {
	case map[string]interface{}:
		templateData = make(map[string]interface{})
		for k, v := range d {
			templateData[k] = v
		}
	case nil:
		templateData = make(map[string]interface{})
	default:
		templateData = map[string]interface{}{"data": data}
	}

	// Add global data
	for k, v := range e.globalData {
		if _, exists := templateData[k]; !exists {
			templateData[k] = v
		}
	}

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
	e.functions["mod"] = func(a, b int) int {
		if b == 0 {
			return 0
		}
		return a % b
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

	// Component helper for attribute passing
	e.functions["componentDict"] = func(args ...interface{}) map[string]interface{} {
		result := make(map[string]interface{})
		for i := 0; i < len(args)-1; i += 2 {
			if key, ok := args[i].(string); ok && i+1 < len(args) {
				result[key] = args[i+1]
			}
		}
		return result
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

	// Authentication and authorization helpers
	e.functions["auth"] = func(guard ...string) bool {
		// This would integrate with authentication system
		// For now, return false to avoid template errors
		return false
	}

	e.functions["guest"] = func(guard ...string) bool {
		// This would integrate with authentication system
		// Return true if user is guest (not authenticated)
		return true
	}

	e.functions["can"] = func(permission string, resource ...interface{}) bool {
		// This would integrate with authorization system
		// For now, return false to avoid template errors
		return false
	}

	e.functions["cannot"] = func(permission string, resource ...interface{}) bool {
		// This would integrate with authorization system
		// Return opposite of can
		return true
	}

	// Environment helpers
	e.functions["env"] = func() string {
		// This would get from environment variables
		return "development"
	}

	// Component helpers
	e.functions["componentDict"] = func(args ...interface{}) map[string]interface{} {
		result := make(map[string]interface{})
		for i := 0; i < len(args)-1; i += 2 {
			if key, ok := args[i].(string); ok && i+1 < len(args) {
				result[key] = args[i+1]
			}
		}
		return result
	}

	// Helper functions for form elements
	e.functions["selected"] = func(condition bool) template.HTML {
		if condition {
			return template.HTML(" selected")
		}
		return ""
	}

	e.functions["checked"] = func(condition bool) template.HTML {
		if condition {
			return template.HTML(" checked")
		}
		return ""
	}

	e.functions["disabled"] = func(condition bool) template.HTML {
		if condition {
			return template.HTML(" disabled")
		}
		return ""
	}

	e.functions["readonly"] = func(condition bool) template.HTML {
		if condition {
			return template.HTML(" readonly")
		}
		return ""
	}

	e.functions["required"] = func(condition bool) template.HTML {
		if condition {
			return template.HTML(" required")
		}
		return ""
	}

	// CSS class helper
	e.functions["class"] = func(classes map[string]bool) string {
		var result []string
		for class, include := range classes {
			if include {
				result = append(result, class)
			}
		}
		return strings.Join(result, " ")
	}

	// Conditional class helper for single conditions
	e.functions["conditionalClass"] = func(condition bool, className string) string {
		if condition {
			return className
		}
		return ""
	}

	// Money formatting helper
	e.functions["money"] = func(amount interface{}) string {
		switch v := amount.(type) {
		case int:
			return fmt.Sprintf("$%.2f", float64(v)/100)
		case float64:
			return fmt.Sprintf("$%.2f", v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return fmt.Sprintf("$%.2f", f)
			}
		}
		return "$0.00"
	}

	// JSON helper
	e.functions["json"] = func(v interface{}) template.HTML {
		b, err := json.Marshal(v)
		if err != nil {
			return template.HTML("{}")
		}
		return template.HTML(string(b))
	}

	// Stack management helpers (placeholder implementations)
	e.functions["stack"] = func(name string) template.HTML {
		// This would integrate with stack management
		return template.HTML(fmt.Sprintf("<!-- Stack: %s -->", name))
	}

	e.functions["push"] = func(name string, content string) template.HTML {
		// This would integrate with stack management
		return template.HTML(fmt.Sprintf("<!-- Push to %s: %s -->", name, content))
	}

	e.functions["prepend"] = func(name string, content string) template.HTML {
		// This would integrate with stack management
		return template.HTML(fmt.Sprintf("<!-- Prepend to %s: %s -->", name, content))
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

// buildInheritanceChain builds the complete inheritance chain for a template
func (e *BladeEngine) buildInheritanceChain(templateName string) ([]*BladeTemplate, error) {
	var chain []*BladeTemplate
	visited := make(map[string]bool)

	current := templateName
	for current != "" {
		if visited[current] {
			return nil, fmt.Errorf("circular inheritance detected: %s", current)
		}
		visited[current] = true

		template, exists := e.templates[current]
		if !exists {
			return nil, fmt.Errorf("template %s not found in inheritance chain", current)
		}

		chain = append(chain, template)
		current = template.Extends
	}

	// Reverse the chain so parent templates come first
	for i := len(chain)/2 - 1; i >= 0; i-- {
		opp := len(chain) - 1 - i
		chain[i], chain[opp] = chain[opp], chain[i]
	}

	return chain, nil
}

// buildInheritedTemplate builds a complete template from inheritance chain
func (e *BladeEngine) buildInheritedTemplate(templateName string) (string, error) {
	chain, err := e.buildInheritanceChain(templateName)
	if err != nil {
		return "", err
	}

	if len(chain) == 0 {
		return "", fmt.Errorf("empty inheritance chain for template %s", templateName)
	}

	// If no inheritance, return the template as is
	if len(chain) == 1 {
		return chain[0].Content, nil
	}

	// Build the final template by merging parent and child templates
	finalTemplate := e.mergeTemplateChain(chain)

	return finalTemplate, nil
}

// mergeTemplateChain merges templates in inheritance chain
func (e *BladeEngine) mergeTemplateChain(chain []*BladeTemplate) string {
	if len(chain) == 0 {
		return ""
	}

	// Start with the root parent template
	result := chain[0].Content

	// Build section hierarchy from parent to child
	sectionHierarchy := make(map[string][]string) // section name -> list of content from parent to child

	// First, extract default content from @yield directives in the base template
	yieldDefaults := e.extractYieldDefaults(chain[0].Content)

	// Collect sections from all templates in order (parent to child)
	for _, template := range chain {
		for sectionName, sectionContent := range template.Sections {
			if sectionHierarchy[sectionName] == nil {
				sectionHierarchy[sectionName] = []string{}
				// Add default content from @yield if it exists
				if defaultContent, exists := yieldDefaults[sectionName]; exists {
					sectionHierarchy[sectionName] = append(sectionHierarchy[sectionName], defaultContent)
				}
			}
			sectionHierarchy[sectionName] = append(sectionHierarchy[sectionName], sectionContent)
		}
	}

	// Process sections and handle @parent directives
	finalSections := make(map[string]string)
	for sectionName, contentList := range sectionHierarchy {
		finalSections[sectionName] = e.processSectionHierarchy(contentList)
	}

	// Replace @yield directives with final section content
	result = e.replaceYieldDirectives(result, finalSections)

	// Handle stack content (@push/@prepend)
	result = e.processStackContent(result, chain)

	return result
}

// processSectionHierarchy processes a section hierarchy and handles @parent directives
func (e *BladeEngine) processSectionHierarchy(contentList []string) string {
	if len(contentList) == 0 {
		return ""
	}

	// Start with the last (child) content
	result := contentList[len(contentList)-1]

	// Work backwards through the hierarchy to resolve @parent directives
	for i := len(contentList) - 2; i >= 0; i-- {
		parentContent := contentList[i]

		// Replace @parent with the actual parent content
		if strings.Contains(result, "@parent") {
			// If this is the first replacement and no parent content exists,
			// we need to preserve any default content from @yield
			if parentContent == "" && i == 0 {
				// This means we're at the root and should preserve default content
				result = strings.ReplaceAll(result, "@parent", "")
			} else {
				result = strings.ReplaceAll(result, "@parent", parentContent)
			}
		}
	}

	return result
}

// replaceYieldDirectives replaces @yield directives with section content
func (e *BladeEngine) replaceYieldDirectives(content string, sections map[string]string) string {
	// Handle @yield with default content: @yield('section', 'default')
	yieldDefaultPattern := `@yield\s*\(\s*['"]([^'"]+)['"]\s*,\s*['"]([^'"]*)['"]\s*\)`
	yieldDefaultRegex := regexp.MustCompile(yieldDefaultPattern)
	content = yieldDefaultRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := yieldDefaultRegex.FindStringSubmatch(match)
		if len(matches) >= 3 {
			sectionName := matches[1]
			defaultContent := matches[2]

			if sectionContent, exists := sections[sectionName]; exists && sectionContent != "" {
				return sectionContent
			}
			return defaultContent
		}
		return match
	})

	// Handle simple @yield: @yield('section')
	simpleYieldPattern := `@yield\s*\(\s*['"]([^'"]+)['"]\s*\)`
	simpleYieldRegex := regexp.MustCompile(simpleYieldPattern)
	content = simpleYieldRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := simpleYieldRegex.FindStringSubmatch(match)
		if len(matches) >= 2 {
			sectionName := matches[1]
			if sectionContent, exists := sections[sectionName]; exists {
				return sectionContent
			}
		}
		return "" // Empty if section not found
	})

	return content
}

// processStackContent processes @push/@prepend and @stack directives
func (e *BladeEngine) processStackContent(content string, chain []*BladeTemplate) string {
	stacks := make(map[string][]string)

	// Collect @push content from all templates
	for _, template := range chain {
		templateContent := template.Content

		// Find @push blocks
		pushRegex := regexp.MustCompile(`(?s)@push\s*\(\s*['"]([^'"]+)['"]\s*\)(.*?)@endpush`)
		pushMatches := pushRegex.FindAllStringSubmatch(templateContent, -1)
		for _, match := range pushMatches {
			if len(match) > 2 {
				stackName := match[1]
				stackContent := strings.TrimSpace(match[2])
				if stacks[stackName] == nil {
					stacks[stackName] = []string{}
				}
				stacks[stackName] = append(stacks[stackName], stackContent)
			}
		}

		// Find @prepend blocks (prepend to beginning)
		prependRegex := regexp.MustCompile(`(?s)@prepend\s*\(\s*['"]([^'"]+)['"]\s*\)(.*?)@endprepend`)
		prependMatches := prependRegex.FindAllStringSubmatch(templateContent, -1)
		for _, match := range prependMatches {
			if len(match) > 2 {
				stackName := match[1]
				stackContent := strings.TrimSpace(match[2])
				if stacks[stackName] == nil {
					stacks[stackName] = []string{}
				}
				// Prepend to beginning
				stacks[stackName] = append([]string{stackContent}, stacks[stackName]...)
			}
		}
	}

	// Replace @stack directives with collected content
	stackPattern := `@stack\s*\(\s*['"]([^'"]+)['"]\s*\)`
	stackRegex := regexp.MustCompile(stackPattern)
	content = stackRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := stackRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			stackName := matches[1]
			if stackContent, exists := stacks[stackName]; exists && len(stackContent) > 0 {
				return strings.Join(stackContent, "\n")
			}
		}
		return ""
	})

	// Remove @push and @prepend blocks from the result
	pushRemoveRegex := regexp.MustCompile(`(?s)@push\s*\([^)]+\).*?@endpush`)
	content = pushRemoveRegex.ReplaceAllString(content, "")

	prependRemoveRegex := regexp.MustCompile(`(?s)@prepend\s*\([^)]+\).*?@endprepend`)
	content = prependRemoveRegex.ReplaceAllString(content, "")

	return content
}

// extractYieldDefaults extracts default content from @yield directives
func (e *BladeEngine) extractYieldDefaults(content string) map[string]string {
	defaults := make(map[string]string)

	// Extract @yield with default content: @yield('section', 'default')
	yieldDefaultPattern := `@yield\s*\(\s*['"]([^'"]+)['"]\s*,\s*['"]([^'"]*)['"]\s*\)`
	yieldDefaultRegex := regexp.MustCompile(yieldDefaultPattern)

	matches := yieldDefaultRegex.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) >= 3 {
			sectionName := match[1]
			defaultContent := match[2]
			defaults[sectionName] = defaultContent
		}
	}

	return defaults
}

// recordRenderTime records render time metrics
func (e *BladeEngine) recordRenderTime(name string, duration time.Duration) {
	e.metrics.mu.Lock()
	defer e.metrics.mu.Unlock()

	e.metrics.renderCount[name]++
	e.metrics.renderTime[name] += duration
	e.metrics.lastRenderTime = time.Now()
}

// recordCompileTime records compile time metrics
func (e *BladeEngine) recordCompileTime(name string, duration time.Duration) {
	e.metrics.mu.Lock()
	defer e.metrics.mu.Unlock()

	e.metrics.compileCount[name]++
	e.metrics.compileTime[name] += duration
}

// recordError records error metrics
func (e *BladeEngine) recordError() {
	e.metrics.mu.Lock()
	defer e.metrics.mu.Unlock()

	e.metrics.errorCount++
}

// recordCacheHit records cache hit metrics
func (e *BladeEngine) recordCacheHit() {
	e.metrics.mu.Lock()
	defer e.metrics.mu.Unlock()

	e.metrics.cacheHits++
}

// recordCacheMiss records cache miss metrics
func (e *BladeEngine) recordCacheMiss() {
	e.metrics.mu.Lock()
	defer e.metrics.mu.Unlock()

	e.metrics.cacheMisses++
}

// GetMetrics returns template metrics
func (e *BladeEngine) GetMetrics() *BladeMetrics {
	e.metrics.mu.RLock()
	defer e.metrics.mu.RUnlock()

	// Return a copy to prevent race conditions
	return &BladeMetrics{
		renderCount:    copyInt64Map(e.metrics.renderCount),
		renderTime:     copyDurationMap(e.metrics.renderTime),
		compileCount:   copyInt64Map(e.metrics.compileCount),
		compileTime:    copyDurationMap(e.metrics.compileTime),
		cacheHits:      e.metrics.cacheHits,
		cacheMisses:    e.metrics.cacheMisses,
		errorCount:     e.metrics.errorCount,
		lastRenderTime: e.metrics.lastRenderTime,
	}
}

// SetErrorHandler sets a custom error handler
func (e *BladeEngine) SetErrorHandler(handler ErrorHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.errorHandler = handler
}

// SetCompilerOptions sets compiler options
func (e *BladeEngine) SetCompilerOptions(opts *CompilerOptions) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.compilerOpts = opts
}

// GetCompilerOptions returns current compiler options
func (e *BladeEngine) GetCompilerOptions() *CompilerOptions {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return e.compilerOpts
}

// ValidateTemplate validates a template without rendering
func (e *BladeEngine) ValidateTemplate(name string) []TemplateError {
	e.mu.RLock()
	defer e.mu.RUnlock()

	template, exists := e.templates[name]
	if !exists {
		return []TemplateError{{
			Message:  fmt.Sprintf("Template '%s' not found", name),
			Type:     ErrorDependency,
			Severity: SeverityError,
		}}
	}

	return template.Errors
}

// validateTemplate validates a template during loading
func (e *BladeEngine) validateTemplate(template *BladeTemplate) {
	// Check for syntax errors
	e.validateSyntax(template)

	// Check for dependency errors
	e.validateDependencies(template)

	// Check for performance issues
	e.validatePerformance(template)

	// Check for best practices
	e.validateBestPractices(template)
}

// validateSyntax checks for syntax errors in the template
func (e *BladeEngine) validateSyntax(template *BladeTemplate) {
	// Basic syntax validation
	content := template.Content

	// Check for unmatched Blade directives
	directivePattern := `@(\w+)`
	directiveRegex := regexp.MustCompile(directivePattern)
	matches := directiveRegex.FindAllStringSubmatch(content, -1)

	openDirectives := make(map[string]int)
	for _, match := range matches {
		directive := match[1]

		// Check for ending directives
		if strings.HasPrefix(directive, "end") {
			startDirective := strings.TrimPrefix(directive, "end")
			if openDirectives[startDirective] > 0 {
				openDirectives[startDirective]--
			} else {
				template.Errors = append(template.Errors, TemplateError{
					Message:  fmt.Sprintf("Unexpected @%s directive", directive),
					Type:     ErrorSyntax,
					Severity: SeverityError,
				})
			}
		} else {
			// Check if this directive needs an ending
			endingDirectives := map[string]bool{
				"if": true, "unless": true, "foreach": true, "for": true,
				"while": true, "switch": true, "section": true, "auth": true,
				"guest": true, "production": true, "env": true, "isset": true,
				"error": true, "can": true, "cannot": true, "push": true,
				"prepend": true, "verbatim": true, "once": true, "php": true,
			}

			if endingDirectives[directive] {
				openDirectives[directive]++
			}
		}
	}

	// Check for unclosed directives
	for directive, count := range openDirectives {
		if count > 0 {
			template.Errors = append(template.Errors, TemplateError{
				Message:  fmt.Sprintf("Unclosed @%s directive", directive),
				Type:     ErrorSyntax,
				Severity: SeverityError,
			})
		}
	}
}

// validateDependencies checks for dependency errors
func (e *BladeEngine) validateDependencies(template *BladeTemplate) {
	for _, dep := range template.Dependencies {
		if !e.HasTemplate(dep) {
			template.Errors = append(template.Errors, TemplateError{
				Message:  fmt.Sprintf("Template dependency '%s' not found", dep),
				Type:     ErrorDependency,
				Severity: SeverityError,
			})
		}
	}
}

// validatePerformance checks for performance issues
func (e *BladeEngine) validatePerformance(template *BladeTemplate) {
	content := template.Content

	// Check for nested loops
	nestedLoopPattern := `@foreach.*@foreach`
	if matched, _ := regexp.MatchString(nestedLoopPattern, content); matched {
		template.Warnings = append(template.Warnings, TemplateWarning{
			Message: "Nested loops detected - consider optimization",
			Type:    WarningPerformance,
		})
	}

	// Check for excessive template size
	if len(content) > 10000 {
		template.Warnings = append(template.Warnings, TemplateWarning{
			Message: "Template is very large - consider breaking into smaller components",
			Type:    WarningPerformance,
		})
	}
}

// validateBestPractices checks for best practice violations
func (e *BladeEngine) validateBestPractices(template *BladeTemplate) {
	content := template.Content

	// Check for inline styles
	if matched, _ := regexp.MatchString(`style\s*=`, content); matched {
		template.Warnings = append(template.Warnings, TemplateWarning{
			Message: "Inline styles detected - consider using CSS classes",
			Type:    WarningBestPractice,
		})
	}

	// Check for missing alt attributes on images
	imgPattern := `<img(?![^>]*alt\s*=)[^>]*>`
	if matched, _ := regexp.MatchString(imgPattern, content); matched {
		template.Warnings = append(template.Warnings, TemplateWarning{
			Message: "Images without alt attributes detected",
			Type:    WarningAccessibility,
		})
	}
}

// GetTemplateWarnings returns warnings for a template
func (e *BladeEngine) GetTemplateWarnings(name string) []TemplateWarning {
	e.mu.RLock()
	defer e.mu.RUnlock()

	template, exists := e.templates[name]
	if !exists {
		return nil
	}

	return template.Warnings
}

// Helper functions for metrics
func copyInt64Map(original map[string]int64) map[string]int64 {
	copy := make(map[string]int64)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

func copyDurationMap(original map[string]time.Duration) map[string]time.Duration {
	copy := make(map[string]time.Duration)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

// EnableHotReload enables hot reload functionality
func (e *BladeEngine) EnableHotReload() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.hotReload = true
	if e.reloadChannel == nil {
		e.reloadChannel = make(chan string, 100)
	}

	// Start file watcher if not already running
	go e.watchFiles()
}

// DisableHotReload disables hot reload functionality
func (e *BladeEngine) DisableHotReload() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.hotReload = false
	if e.reloadChannel != nil {
		close(e.reloadChannel)
		e.reloadChannel = nil
	}
}

// watchFiles monitors template files for changes
func (e *BladeEngine) watchFiles() {
	if !e.hotReload {
		return
	}

	ticker := time.NewTicker(1 * time.Second) // Check every second
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			e.checkForFileChanges()
		case templateName := <-e.reloadChannel:
			e.reloadTemplate(templateName)
		}
	}
}

// checkForFileChanges checks if any watched files have changed
func (e *BladeEngine) checkForFileChanges() {
	e.mu.RLock()
	templates := make(map[string]*BladeTemplate)
	for name, template := range e.templates {
		templates[name] = template
	}
	e.mu.RUnlock()

	for name, template := range templates {
		if template.Path == "" {
			continue
		}

		info, err := os.Stat(template.Path)
		if err != nil {
			continue
		}

		// Check if file has been modified
		if info.ModTime().After(template.ModTime) {
			e.logger.Debug("Template file changed, reloading", logger.String("template", name))

			// Queue for reload
			select {
			case e.reloadChannel <- name:
			default:
				// Channel full, skip this reload
			}
		}
	}
}

// reloadTemplate reloads a specific template
func (e *BladeEngine) reloadTemplate(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	template, exists := e.templates[name]
	if !exists {
		return
	}

	// Read the file again
	content, err := os.ReadFile(template.Path)
	if err != nil {
		e.logger.Error("Failed to reload template", logger.String("template", name), logger.String("error", err.Error()))
		return
	}

	// Get file info
	info, err := os.Stat(template.Path)
	if err != nil {
		e.logger.Error("Failed to get template file info", logger.String("template", name), logger.String("error", err.Error()))
		return
	}

	// Update template
	template.Content = string(content)
	template.ModTime = info.ModTime()
	template.Hash = e.generateHash(string(content))
	template.Errors = []TemplateError{}
	template.Warnings = []TemplateWarning{}

	// Re-parse metadata
	e.parseTemplateMetadata(template)

	// Re-validate template
	e.validateTemplate(template)

	// Clear cache for this template
	e.templateCache.Delete(name)

	e.logger.Debug("Template reloaded successfully", logger.String("template", name))
}

// GetHotReloadStatus returns the current hot reload status
func (e *BladeEngine) GetHotReloadStatus() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.hotReload
}
