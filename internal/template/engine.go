package template

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TemplateEngine defines the template engine interface
type TemplateEngine interface {
	// Render renders a template with data
	Render(name string, data interface{}) (string, error)
	// RenderToWriter renders a template to a writer
	RenderToWriter(w io.Writer, name string, data interface{}) error
	// AddTemplate adds a template from string
	AddTemplate(name, content string) error
	// LoadTemplates loads templates from directory
	LoadTemplates(dir string) error
	// SetLayout sets the default layout
	SetLayout(layout string)
	// AddFunction adds a custom template function
	AddFunction(name string, fn interface{})
	// HasTemplate checks if a template exists
	HasTemplate(name string) bool
	// GetTemplate gets a template by name
	GetTemplate(name string) (*template.Template, error)
	// ClearCache clears the template cache
	ClearCache()
}

// BladeEngine implements a Blade-like template engine
type BladeEngine struct {
	mu            sync.RWMutex
	templates     map[string]*template.Template
	compiled      map[string]string
	viewsPath     string
	defaultLayout string
	functions     template.FuncMap
	logger        logger.Logger
	debug         bool
	composerMgr   *ViewComposerManager
	directiveMgr  *DirectiveManager
}

// NewBladeEngine creates a new Blade template engine
func NewBladeEngine(viewsPath string, logger logger.Logger, debug bool) *BladeEngine {
	engine := &BladeEngine{
		templates:    make(map[string]*template.Template),
		compiled:     make(map[string]string),
		viewsPath:    viewsPath,
		functions:    make(template.FuncMap),
		logger:       logger,
		debug:        debug,
		composerMgr:  NewViewComposerManager(),
		directiveMgr: NewDirectiveManager(),
	}

	// Add default template functions
	engine.addDefaultFunctions()

	return engine
}

// Render renders a template with data
func (e *BladeEngine) Render(name string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := e.RenderToWriter(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderToWriter renders a template to a writer
func (e *BladeEngine) RenderToWriter(w io.Writer, name string, data interface{}) error {
	tmpl, err := e.GetTemplate(name)
	if err != nil {
		return err
	}

	// Ensure data is a map for template context
	templateData := e.prepareTemplateData(data)

	// Apply view composers
	templateData = e.composerMgr.ComposeView(name, templateData)

	return tmpl.Execute(w, templateData)
}

// AddTemplate adds a template from string
func (e *BladeEngine) AddTemplate(name, content string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Compile Blade syntax to Go template syntax
	compiled, err := e.compileBladeTemplate(content)
	if err != nil {
		return fmt.Errorf("failed to compile template %s: %w", name, err)
	}

	// Store compiled template
	e.compiled[name] = compiled

	// Create Go template
	tmpl := template.New(name).Funcs(e.functions)
	tmpl, err = tmpl.Parse(compiled)
	if err != nil {
		return fmt.Errorf("failed to parse compiled template %s: %w", name, err)
	}

	e.templates[name] = tmpl

	if e.debug && e.logger != nil {
		e.logger.Debug("Template added",
			logger.String("name", name),
			logger.Int("size", len(content)))
	}

	return nil
}

// LoadTemplates loads templates from directory
func (e *BladeEngine) LoadTemplates(dir string) error {
	if dir == "" {
		dir = e.viewsPath
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Only process .blade.php or .blade files
		if !strings.HasSuffix(path, ".blade.php") && !strings.HasSuffix(path, ".blade") {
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

		// Remove .blade.php or .blade extension
		name := strings.TrimSuffix(relPath, ".blade.php")
		name = strings.TrimSuffix(name, ".blade")

		// Convert path separators to dots for template names
		name = strings.ReplaceAll(name, string(filepath.Separator), ".")

		// Add template
		if err := e.AddTemplate(name, string(content)); err != nil {
			return fmt.Errorf("failed to add template %s: %w", name, err)
		}

		return nil
	})
}

// SetLayout sets the default layout
func (e *BladeEngine) SetLayout(layout string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.defaultLayout = layout
}

// AddFunction adds a custom template function
func (e *BladeEngine) AddFunction(name string, fn interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.functions[name] = fn
}

// HasTemplate checks if a template exists
func (e *BladeEngine) HasTemplate(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	_, exists := e.templates[name]
	return exists
}

// GetTemplate gets a template by name
func (e *BladeEngine) GetTemplate(name string) (*template.Template, error) {
	e.mu.RLock()
	tmpl, exists := e.templates[name]
	e.mu.RUnlock()

	if !exists {
		// Try to load template from file
		templatePath := filepath.Join(e.viewsPath, name+".blade.php")
		if _, err := os.Stat(templatePath); err == nil {
			if err := e.LoadTemplates(filepath.Dir(templatePath)); err != nil {
				return nil, fmt.Errorf("failed to load template %s: %w", name, err)
			}

			e.mu.RLock()
			tmpl, exists = e.templates[name]
			e.mu.RUnlock()
		}

		if !exists {
			return nil, fmt.Errorf("template %s not found", name)
		}
	}

	return tmpl, nil
}

// ClearCache clears the template cache
func (e *BladeEngine) ClearCache() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.templates = make(map[string]*template.Template)
	e.compiled = make(map[string]string)
}

// GetComposerManager returns the view composer manager
func (e *BladeEngine) GetComposerManager() *ViewComposerManager {
	return e.composerMgr
}

// GetDirectiveManager returns the custom directive manager
func (e *BladeEngine) GetDirectiveManager() *DirectiveManager {
	return e.directiveMgr
}

// Composer registers a view composer
func (e *BladeEngine) Composer(views []string, composer ViewComposer) {
	e.composerMgr.Composer(views, composer)
}

// ComposerFunc registers a function as a view composer
func (e *BladeEngine) ComposerFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.ComposerFunc(views, fn)
}

// Creator registers a view creator
func (e *BladeEngine) Creator(views []string, creator ViewCreator) {
	e.composerMgr.Creator(views, creator)
}

// CreatorFunc registers a function as a view creator
func (e *BladeEngine) CreatorFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	e.composerMgr.CreatorFunc(views, fn)
}

// Share adds global data that will be available to all views
func (e *BladeEngine) Share(key string, value interface{}) {
	e.composerMgr.Share(key, value)
}

// ShareMany adds multiple global data items
func (e *BladeEngine) ShareMany(data map[string]interface{}) {
	e.composerMgr.ShareMany(data)
}

// Directive registers a custom directive
func (e *BladeEngine) Directive(name string, handler DirectiveHandler) {
	e.directiveMgr.Directive(name, handler)
}

// HasDirective checks if a directive exists
func (e *BladeEngine) HasDirective(name string) bool {
	return e.directiveMgr.HasDirective(name)
}

// RemoveDirective removes a custom directive
func (e *BladeEngine) RemoveDirective(name string) {
	e.directiveMgr.RemoveDirective(name)
}

// ListDirectives returns all registered directive names
func (e *BladeEngine) ListDirectives() []string {
	return e.directiveMgr.ListDirectives()
}

// compileBladeTemplate compiles Blade syntax to Go template syntax
func (e *BladeEngine) compileBladeTemplate(content string) (string, error) {
	// Apply custom directives first
	compiled := e.directiveMgr.CompileDirectives(content)

	// Handle @extends directive
	compiled = e.compileExtends(compiled)

	// Handle @section and @endsection directives
	compiled = e.compileSections(compiled)

	// Handle @yield directive
	compiled = e.compileYield(compiled)

	// Handle @include directive
	compiled = e.compileInclude(compiled)

	// Handle @if, @elseif, @else, @endif directives
	compiled = e.compileConditionals(compiled)

	// Handle @foreach, @endforeach directives
	compiled = e.compileLoops(compiled)

	// Handle @forelse, @empty, @endforelse directives
	compiled = e.compileForelse(compiled)

	// Handle @switch, @case, @default, @endswitch directives
	compiled = e.compileSwitch(compiled)

	// Handle @unless, @endunless directives
	compiled = e.compileUnless(compiled)

	// Handle @isset, @endisset directives
	compiled = e.compileIsset(compiled)

	// Handle @empty, @endempty directives
	compiled = e.compileEmpty(compiled)

	// Handle @auth, @endauth directives
	compiled = e.compileAuth(compiled)

	// Handle @guest, @endguest directives
	compiled = e.compileGuest(compiled)

	// Handle @component, @endcomponent directives
	compiled = e.compileComponent(compiled)

	// Handle @slot, @endslot directives
	compiled = e.compileSlot(compiled)

	// Handle @stack, @push, @endpush, @prepend, @endprepend directives
	compiled = e.compileStacks(compiled)

	// Handle @csrf directive
	compiled = e.compileCsrf(compiled)

	// Handle @method directive
	compiled = e.compileMethod(compiled)

	// Handle variable echoing {{ }} and {!! !!}
	compiled = e.compileEcho(compiled)

	// Handle @php and @endphp directives (convert to Go comments)
	compiled = e.compilePhp(compiled)

	return compiled, nil
}

// compileExtends handles @extends directive
func (e *BladeEngine) compileExtends(content string) string {
	re := regexp.MustCompile(`@extends\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	return re.ReplaceAllString(content, `{{template "$1" .}}`)
}

// compileSections handles @section and @endsection directives
func (e *BladeEngine) compileSections(content string) string {
	// @section('name')
	sectionRe := regexp.MustCompile(`@section\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = sectionRe.ReplaceAllString(content, `{{define "$1"}}`)

	// @endsection
	endSectionRe := regexp.MustCompile(`@endsection`)
	content = endSectionRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileYield handles @yield directive
func (e *BladeEngine) compileYield(content string) string {
	// @yield('name')
	yieldRe := regexp.MustCompile(`@yield\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = yieldRe.ReplaceAllString(content, `{{template "$1" .}}`)

	// @yield('name', 'default')
	yieldDefaultRe := regexp.MustCompile(`@yield\s*\(\s*['"]([^'"]+)['"]\s*,\s*['"]([^'"]*)['"]\s*\)`)
	content = yieldDefaultRe.ReplaceAllString(content, `{{if (index . "$1")}}{{template "$1" .}}{{else}}$2{{end}}`)

	return content
}

// compileInclude handles @include directive
func (e *BladeEngine) compileInclude(content string) string {
	// @include('template')
	includeRe := regexp.MustCompile(`@include\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = includeRe.ReplaceAllString(content, `{{template "$1" .}}`)

	// @include('template', ['var' => 'value'])
	includeWithDataRe := regexp.MustCompile(`@include\s*\(\s*['"]([^'"]+)['"]\s*,\s*\[([^\]]+)\]\s*\)`)
	content = includeWithDataRe.ReplaceAllString(content, `{{template "$1" .}}`)

	return content
}

// compileConditionals handles @if, @elseif, @else, @endif directives
func (e *BladeEngine) compileConditionals(content string) string {
	// @if($condition)
	ifRe := regexp.MustCompile(`@if\s*\(\s*([^)]+)\s*\)`)
	content = ifRe.ReplaceAllString(content, `{{if $1}}`)

	// @elseif($condition)
	elseifRe := regexp.MustCompile(`@elseif\s*\(\s*([^)]+)\s*\)`)
	content = elseifRe.ReplaceAllString(content, `{{else if $1}}`)

	// @else
	elseRe := regexp.MustCompile(`@else`)
	content = elseRe.ReplaceAllString(content, `{{else}}`)

	// @endif
	endifRe := regexp.MustCompile(`@endif`)
	content = endifRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileLoops handles @foreach, @endforeach directives
func (e *BladeEngine) compileLoops(content string) string {
	// @foreach($items as $item)
	foreachRe := regexp.MustCompile(`@foreach\s*\(\s*([^)]+)\s+as\s+([^)]+)\s*\)`)
	content = foreachRe.ReplaceAllString(content, `{{range $2 := $1}}`)

	// @endforeach
	endforeachRe := regexp.MustCompile(`@endforeach`)
	content = endforeachRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileForelse handles @forelse, @empty, @endforelse directives
func (e *BladeEngine) compileForelse(content string) string {
	// @forelse($items as $item)
	forelseRe := regexp.MustCompile(`@forelse\s*\(\s*([^)]+)\s+as\s+([^)]+)\s*\)`)
	content = forelseRe.ReplaceAllString(content, `{{if $1}}{{range $2 := $1}}`)

	// @empty (within @forelse)
	emptyRe := regexp.MustCompile(`@empty`)
	content = emptyRe.ReplaceAllString(content, `{{end}}{{else}}`)

	// @endforelse
	endforelseRe := regexp.MustCompile(`@endforelse`)
	content = endforelseRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileSwitch handles @switch, @case, @default, @endswitch directives
func (e *BladeEngine) compileSwitch(content string) string {
	// @switch($variable)
	switchRe := regexp.MustCompile(`@switch\s*\(\s*([^)]+)\s*\)`)
	content = switchRe.ReplaceAllString(content, `{{$switch := $1}}`)

	// @case($value)
	caseRe := regexp.MustCompile(`@case\s*\(\s*([^)]+)\s*\)`)
	content = caseRe.ReplaceAllString(content, `{{if eq $switch $1}}`)

	// @default
	defaultRe := regexp.MustCompile(`@default`)
	content = defaultRe.ReplaceAllString(content, `{{else}}`)

	// @break
	breakRe := regexp.MustCompile(`@break`)
	content = breakRe.ReplaceAllString(content, `{{end}}`)

	// @endswitch
	endswitchRe := regexp.MustCompile(`@endswitch`)
	content = endswitchRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileUnless handles @unless, @endunless directives
func (e *BladeEngine) compileUnless(content string) string {
	// @unless($condition)
	unlessRe := regexp.MustCompile(`@unless\s*\(\s*([^)]+)\s*\)`)
	content = unlessRe.ReplaceAllString(content, `{{if not $1}}`)

	// @endunless
	endunlessRe := regexp.MustCompile(`@endunless`)
	content = endunlessRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileIsset handles @isset, @endisset directives
func (e *BladeEngine) compileIsset(content string) string {
	// @isset($var)
	issetRe := regexp.MustCompile(`@isset\s*\(\s*([^)]+)\s*\)`)
	content = issetRe.ReplaceAllString(content, `{{if $1}}`)

	// @endisset
	endissetRe := regexp.MustCompile(`@endisset`)
	content = endissetRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileEmpty handles @empty, @endempty directives
func (e *BladeEngine) compileEmpty(content string) string {
	// @empty($var)
	emptyRe := regexp.MustCompile(`@empty\s*\(\s*([^)]+)\s*\)`)
	content = emptyRe.ReplaceAllString(content, `{{if not $1}}`)

	// @endempty
	endemptyRe := regexp.MustCompile(`@endempty`)
	content = endemptyRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileAuth handles @auth, @endauth directives
func (e *BladeEngine) compileAuth(content string) string {
	// @auth
	authRe := regexp.MustCompile(`@auth`)
	content = authRe.ReplaceAllString(content, `{{if .IsAuthenticated}}`)

	// @endauth
	endauthRe := regexp.MustCompile(`@endauth`)
	content = endauthRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileGuest handles @guest, @endguest directives
func (e *BladeEngine) compileGuest(content string) string {
	// @guest
	guestRe := regexp.MustCompile(`@guest`)
	content = guestRe.ReplaceAllString(content, `{{if not .IsAuthenticated}}`)

	// @endguest
	endguestRe := regexp.MustCompile(`@endguest`)
	content = endguestRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileCsrf handles @csrf directive
func (e *BladeEngine) compileCsrf(content string) string {
	csrfRe := regexp.MustCompile(`@csrf`)
	return csrfRe.ReplaceAllString(content, `<input type="hidden" name="_token" value="{{.CSRFToken}}">`)
}

// compileMethod handles @method directive
func (e *BladeEngine) compileMethod(content string) string {
	// @method('PUT')
	methodRe := regexp.MustCompile(`@method\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	return methodRe.ReplaceAllString(content, `<input type="hidden" name="_method" value="$1">`)
}

// compileEcho handles {{ }} and {!! !!} variable echoing
func (e *BladeEngine) compileEcho(content string) string {
	// {!! $var !!} - unescaped output
	unescapedRe := regexp.MustCompile(`\{!!\s*([^}]+)\s*!!\}`)
	content = unescapedRe.ReplaceAllString(content, `{{$1}}`)

	// {{ $var }} - escaped output
	escapedRe := regexp.MustCompile(`\{\{\s*([^}]+)\s*\}\}`)
	content = escapedRe.ReplaceAllString(content, `{{$1 | html}}`)

	return content
}

// compilePhp handles @php and @endphp directives
func (e *BladeEngine) compilePhp(content string) string {
	// @php
	phpRe := regexp.MustCompile(`@php`)
	content = phpRe.ReplaceAllString(content, `{{/* PHP:`)

	// @endphp
	endphpRe := regexp.MustCompile(`@endphp`)
	content = endphpRe.ReplaceAllString(content, `*/}}`)

	return content
}

// compileComponent handles @component, @endcomponent directives
func (e *BladeEngine) compileComponent(content string) string {
	// @component('component.name', ['prop' => 'value'])
	componentRe := regexp.MustCompile(`@component\s*\(\s*['"]([^'"]+)['"]\s*(?:,\s*\[([^\]]*)\])?\s*\)`)
	content = componentRe.ReplaceAllString(content, `{{template "$1" .}}`)

	// @endcomponent
	endcomponentRe := regexp.MustCompile(`@endcomponent`)
	content = endcomponentRe.ReplaceAllString(content, ``)

	return content
}

// compileSlot handles @slot, @endslot directives
func (e *BladeEngine) compileSlot(content string) string {
	// @slot('name')
	slotRe := regexp.MustCompile(`@slot\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = slotRe.ReplaceAllString(content, `{{define "$1"}}`)

	// @endslot
	endslotRe := regexp.MustCompile(`@endslot`)
	content = endslotRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// compileStacks handles @stack, @push, @endpush, @prepend, @endprepend directives
func (e *BladeEngine) compileStacks(content string) string {
	// @stack('name')
	stackRe := regexp.MustCompile(`@stack\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = stackRe.ReplaceAllString(content, `{{template "stack-$1" .}}`)

	// @push('name')
	pushRe := regexp.MustCompile(`@push\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = pushRe.ReplaceAllString(content, `{{define "push-$1"}}`)

	// @endpush
	endpushRe := regexp.MustCompile(`@endpush`)
	content = endpushRe.ReplaceAllString(content, `{{end}}`)

	// @prepend('name')
	prependRe := regexp.MustCompile(`@prepend\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	content = prependRe.ReplaceAllString(content, `{{define "prepend-$1"}}`)

	// @endprepend
	endprependRe := regexp.MustCompile(`@endprepend`)
	content = endprependRe.ReplaceAllString(content, `{{end}}`)

	return content
}

// prepareTemplateData prepares data for template rendering
func (e *BladeEngine) prepareTemplateData(data interface{}) map[string]interface{} {
	templateData := make(map[string]interface{})

	// If data is already a map, use it directly
	if dataMap, ok := data.(map[string]interface{}); ok {
		templateData = dataMap
	} else {
		// Otherwise, wrap it in a map
		templateData["data"] = data
	}

	// Add common template variables
	templateData["IsAuthenticated"] = false // This would be set by middleware
	templateData["CSRFToken"] = ""          // This would be set by middleware

	return templateData
}

// addDefaultFunctions adds default template functions
func (e *BladeEngine) addDefaultFunctions() {
	e.functions["html"] = template.HTMLEscapeString
	e.functions["js"] = template.JSEscapeString
	e.functions["url"] = func(path string) string {
		return path // This would be enhanced with proper URL generation
	}
	e.functions["asset"] = func(path string) string {
		return "/assets/" + path
	}
	e.functions["route"] = func(name string, params ...interface{}) string {
		return "/" + name // This would be enhanced with proper route generation
	}
	e.functions["old"] = func(key string, defaultValue ...interface{}) interface{} {
		// This would return old input values from flash data
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}
	e.functions["config"] = func(key string, defaultValue ...interface{}) interface{} {
		// This would return config values
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}
	e.functions["env"] = func(key string, defaultValue ...interface{}) interface{} {
		// This would return environment variables
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}
	e.functions["trans"] = func(key string, params ...interface{}) string {
		// This would integrate with the localization system
		return key
	}
	e.functions["choice"] = func(key string, count int, params ...interface{}) string {
		// This would integrate with the localization system for pluralization
		return key
	}
}

// Global template engine instance
var globalEngine *BladeEngine

// SetGlobalEngine sets the global template engine
func SetGlobalEngine(engine *BladeEngine) {
	globalEngine = engine
}

// GetGlobalEngine gets the global template engine
func GetGlobalEngine() *BladeEngine {
	return globalEngine
}

// Global helper functions

// Render renders a template globally
func Render(name string, data interface{}) (string, error) {
	if globalEngine != nil {
		return globalEngine.Render(name, data)
	}
	return "", fmt.Errorf("template engine not initialized")
}

// RenderToWriter renders a template to a writer globally
func RenderToWriter(w io.Writer, name string, data interface{}) error {
	if globalEngine != nil {
		return globalEngine.RenderToWriter(w, name, data)
	}
	return fmt.Errorf("template engine not initialized")
}

// HasTemplate checks if a template exists globally
func HasTemplate(name string) bool {
	if globalEngine != nil {
		return globalEngine.HasTemplate(name)
	}
	return false
}
