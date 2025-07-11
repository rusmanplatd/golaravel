package template

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// MockLogger implements logger.Logger for testing
type MockLogger struct {
	logs []string
}

func (m *MockLogger) Debug(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "DEBUG: "+msg)
}

func (m *MockLogger) Info(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "INFO: "+msg)
}

func (m *MockLogger) Warn(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "WARN: "+msg)
}

func (m *MockLogger) Error(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "ERROR: "+msg)
}

func (m *MockLogger) Fatal(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "FATAL: "+msg)
}

func (m *MockLogger) Emergency(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "EMERGENCY: "+msg)
}

func (m *MockLogger) Alert(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "ALERT: "+msg)
}

func (m *MockLogger) Critical(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "CRITICAL: "+msg)
}

func (m *MockLogger) Notice(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "NOTICE: "+msg)
}

func (m *MockLogger) Log(level logger.LogLevel, msg string, fields ...logger.Field) {
	m.logs = append(m.logs, fmt.Sprintf("LOG[%d]: %s", level, msg))
}

func (m *MockLogger) WithContext(ctx context.Context) logger.Logger {
	return m
}

func (m *MockLogger) WithFields(fields ...logger.Field) logger.Logger {
	return m
}

func (m *MockLogger) WithChannel(channel string) logger.Logger {
	return m
}

func (m *MockLogger) Channel(name string) logger.Logger {
	return m
}

func (m *MockLogger) Stack(channels ...string) logger.Logger {
	return m
}

func (m *MockLogger) Write(level logger.LogLevel, msg string, context map[string]interface{}) {
	m.logs = append(m.logs, fmt.Sprintf("WRITE[%d]: %s", level, msg))
}

func (m *MockLogger) Listen(callback func(logger.LogEntry)) {
	// No-op for testing
}

func (m *MockLogger) Profile(name string) func() {
	return func() {
		m.logs = append(m.logs, "PROFILE: "+name)
	}
}

func (m *MockLogger) Deprecation(msg string, fields ...logger.Field) {
	m.logs = append(m.logs, "DEPRECATION: "+msg)
}

func (m *MockLogger) When(condition bool) logger.ConditionalLogger {
	return &mockConditionalLogger{m, condition}
}

func (m *MockLogger) Unless(condition bool) logger.ConditionalLogger {
	return &mockConditionalLogger{m, !condition}
}

func (m *MockLogger) Sync() error {
	return nil
}

// mockConditionalLogger implements logger.ConditionalLogger for testing
type mockConditionalLogger struct {
	logger    *MockLogger
	condition bool
}

func (c *mockConditionalLogger) Debug(msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Debug(msg, fields...)
	}
}

func (c *mockConditionalLogger) Info(msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Info(msg, fields...)
	}
}

func (c *mockConditionalLogger) Warn(msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Warn(msg, fields...)
	}
}

func (c *mockConditionalLogger) Error(msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Error(msg, fields...)
	}
}

func (c *mockConditionalLogger) Fatal(msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Fatal(msg, fields...)
	}
}

func (c *mockConditionalLogger) Log(level logger.LogLevel, msg string, fields ...logger.Field) {
	if c.condition {
		c.logger.Log(level, msg, fields...)
	}
}

func (m *MockLogger) GetLogs() []string {
	return m.logs
}

func (m *MockLogger) ClearLogs() {
	m.logs = []string{}
}

// Test helper functions
func createTestEngine(t *testing.T) (*BladeEngine, *MockLogger) {
	mockLogger := &MockLogger{}
	tempDir := t.TempDir()

	engine := NewBladeEngine(tempDir, mockLogger, true)
	return engine, mockLogger
}

func TestNewBladeEngine(t *testing.T) {
	engine, logger := createTestEngine(t)

	assert.NotNil(t, engine)
	assert.NotNil(t, engine.templates)
	assert.NotNil(t, engine.templateCache)
	assert.NotNil(t, engine.functions)
	assert.NotNil(t, engine.composerMgr)
	assert.NotNil(t, engine.globalData)
	assert.NotNil(t, engine.directivesMgr)
	assert.NotNil(t, engine.stackMgr)
	assert.NotNil(t, engine.errorHandler)
	assert.NotNil(t, engine.metrics)
	assert.NotNil(t, engine.templateCache)
	assert.NotNil(t, engine.compilerOpts)
	assert.True(t, engine.debug)
	assert.False(t, engine.cacheEnabled)
	assert.Equal(t, logger, engine.logger)
}

func TestBladeEngine_AddTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	templateContent := `<h1>{{ .Title }}</h1>`
	err := engine.AddTemplate("test", templateContent)

	assert.NoError(t, err)
	assert.True(t, engine.HasTemplate("test"))

	template := engine.templates["test"]
	assert.NotNil(t, template)
	assert.Equal(t, "test", template.Name)
	assert.Equal(t, templateContent, template.Content)
	assert.NotEmpty(t, template.Hash)
	assert.NotNil(t, template.Sections)
	assert.NotNil(t, template.Dependencies)
	assert.NotNil(t, template.Components)
	assert.NotNil(t, template.Includes)
}

func TestBladeEngine_RenderSimpleTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	templateContent := `<h1>{{ .Title }}</h1>`
	err := engine.AddTemplate("simple", templateContent)
	require.NoError(t, err)

	data := map[string]interface{}{
		"Title": "Hello World",
	}

	result, err := engine.Render("simple", data)
	assert.NoError(t, err)
	assert.Contains(t, result, "<h1>Hello World</h1>")
}

func TestBladeEngine_RenderWithBladeDirectives(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected string
	}{
		{
			name:     "if directive",
			template: `@if(.Show)<p>Visible</p>@endif`,
			data:     map[string]interface{}{"Show": true},
			expected: "<p>Visible</p>",
		},
		{
			name:     "unless directive",
			template: `@unless(.Hide)<p>Visible</p>@endunless`,
			data:     map[string]interface{}{"Hide": false},
			expected: "<p>Visible</p>",
		},
		{
			name:     "foreach directive",
			template: `@foreach(.Items as $item)<li>{{ $item }}</li>@endforeach`,
			data:     map[string]interface{}{"Items": []string{"one", "two", "three"}},
			expected: "<li>one</li><li>two</li><li>three</li>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.AddTemplate(tt.name, tt.template)
			require.NoError(t, err)

			result, err := engine.Render(tt.name, tt.data)
			assert.NoError(t, err)
			assert.Contains(t, result, tt.expected)
		})
	}
}

func TestBladeEngine_RenderWithEchoStatements(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected string
	}{
		{
			name:     "escaped echo",
			template: `{{ .Name }}`,
			data:     map[string]interface{}{"Name": "John <script>"},
			expected: "John &lt;script&gt;",
		},
		{
			name:     "unescaped echo",
			template: `{!! .HTML !!}`,
			data:     map[string]interface{}{"HTML": "<strong>Bold</strong>"},
			expected: "<strong>Bold</strong>",
		},
		{
			name:     "null coalescing",
			template: `{{ .Name ?? "Guest" }}`,
			data:     map[string]interface{}{},
			expected: "Guest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.AddTemplate(tt.name, tt.template)
			require.NoError(t, err)

			result, err := engine.Render(tt.name, tt.data)
			assert.NoError(t, err)
			assert.Contains(t, result, tt.expected)
		})
	}
}

func TestBladeEngine_TemplateInheritance(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add layout template
	layoutContent := `
<html>
<head><title>@yield('title')</title></head>
<body>
@yield('content')
</body>
</html>`
	err := engine.AddTemplate("layout", layoutContent)
	require.NoError(t, err)

	// Add child template
	childContent := `
@extends('layout')
@section('title')Page Title@endsection
@section('content')
<h1>Hello World</h1>
@endsection`
	err = engine.AddTemplate("child", childContent)
	require.NoError(t, err)

	result, err := engine.Render("child", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Contains(t, result, "<title>Page Title</title>")
	assert.Contains(t, result, "<h1>Hello World</h1>")
}

func TestBladeEngine_Components(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add component template
	componentContent := `<div class="alert {{ .Type }}">{{ .Message }}</div>`
	err := engine.AddTemplate("components.alert", componentContent)
	require.NoError(t, err)

	// Add template using component
	templateContent := `<x-alert type="success" message="Success!" />`
	err = engine.AddTemplate("test", templateContent)
	require.NoError(t, err)

	result, err := engine.Render("test", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Contains(t, result, `class="alert success"`)
	assert.Contains(t, result, "Success!")
}

func TestBladeEngine_CustomHelpers(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected string
	}{
		{
			name:     "class helper",
			template: `<div class="{{ class "btn" (dict "btn-primary" .Primary) }}">Button</div>`,
			data:     map[string]interface{}{"Primary": true},
			expected: `class="btn btn-primary"`,
		},
		{
			name:     "selected helper",
			template: `<option {{ selected .IsSelected }}>Option</option>`,
			data:     map[string]interface{}{"IsSelected": true},
			expected: `selected`,
		},
		{
			name:     "money helper",
			template: `Price: {{ money .Price }}`,
			data:     map[string]interface{}{"Price": 99.99},
			expected: `Price: $99.99`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.AddTemplate(tt.name, tt.template)
			require.NoError(t, err)

			result, err := engine.Render(tt.name, tt.data)
			assert.NoError(t, err)
			assert.Contains(t, result, tt.expected)
		})
	}
}

func TestBladeEngine_LoadTemplatesFromDirectory(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Create test directory structure
	testDir := t.TempDir()

	// Create templates
	templates := map[string]string{
		"home.blade.html":              `<h1>Home</h1>`,
		"auth/login.blade.html":        `<form>Login</form>`,
		"components/button.blade.html": `<button>{{ .Text }}</button>`,
	}

	for path, content := range templates {
		fullPath := filepath.Join(testDir, path)
		err := os.MkdirAll(filepath.Dir(fullPath), 0755)
		require.NoError(t, err)

		err = os.WriteFile(fullPath, []byte(content), 0644)
		require.NoError(t, err)
	}

	// Load templates
	err := engine.LoadTemplates(testDir)
	assert.NoError(t, err)

	// Check templates were loaded
	assert.True(t, engine.HasTemplate("home"))
	assert.True(t, engine.HasTemplate("auth.login"))
	assert.True(t, engine.HasTemplate("components.button"))
}

func TestBladeEngine_ErrorHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test rendering non-existent template
	_, err := engine.Render("nonexistent", map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "template error")

	// Test template with syntax error
	err = engine.AddTemplate("syntax_error", `{{ .Name`)
	require.NoError(t, err)

	_, err = engine.Render("syntax_error", map[string]interface{}{})
	assert.Error(t, err)
}

func TestBladeEngine_Metrics(t *testing.T) {
	engine, _ := createTestEngine(t)

	err := engine.AddTemplate("test", `<h1>{{ .Title }}</h1>`)
	require.NoError(t, err)

	data := map[string]interface{}{"Title": "Test"}

	// Render template multiple times
	for i := 0; i < 3; i++ {
		_, err := engine.Render("test", data)
		assert.NoError(t, err)
	}

	// Check metrics
	metrics := engine.GetMetrics()
	assert.NotNil(t, metrics)
	assert.Equal(t, int64(3), metrics.renderCount["test"])
	assert.True(t, metrics.renderTime["test"] > 0)
	assert.True(t, metrics.cacheHits >= 0)
	assert.True(t, metrics.cacheMisses >= 0)
}

func TestBladeEngine_ViewComposers(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add a view composer
	engine.ComposerFunc([]string{"test"}, func(data map[string]interface{}) map[string]interface{} {
		data["ComposerData"] = "Added by composer"
		return data
	})

	err := engine.AddTemplate("test", `<p>{{ .ComposerData }}</p>`)
	require.NoError(t, err)

	result, err := engine.Render("test", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Contains(t, result, "Added by composer")
}

func TestBladeEngine_CustomDirectives(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add custom directive
	engine.directivesMgr.Directive("hello", func(args string) string {
		return fmt.Sprintf("Hello %s!", args)
	})

	err := engine.AddTemplate("test", `@hello("World")`)
	require.NoError(t, err)

	result, err := engine.Render("test", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Contains(t, result, "Hello World!")
}

func TestBladeEngine_TemplateValidation(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test validation of non-existent template
	errors := engine.ValidateTemplate("nonexistent")
	assert.Len(t, errors, 1)
	assert.Equal(t, ErrorDependency, errors[0].Type)
	assert.Equal(t, SeverityError, errors[0].Severity)

	// Test validation of valid template
	err := engine.AddTemplate("valid", `<h1>{{ .Title }}</h1>`)
	require.NoError(t, err)

	errors = engine.ValidateTemplate("valid")
	assert.Len(t, errors, 0)
}

func TestBladeEngine_CompilerOptions(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test default options
	opts := engine.GetCompilerOptions()
	assert.NotNil(t, opts)
	assert.False(t, opts.StrictMode)
	assert.True(t, opts.OptimizeOutput)
	assert.False(t, opts.PreserveComments)
	assert.True(t, opts.SourceMaps)
	assert.False(t, opts.MinifyOutput)
	assert.False(t, opts.ValidateHTML)

	// Test setting custom options
	newOpts := &CompilerOptions{
		StrictMode:       true,
		OptimizeOutput:   false,
		PreserveComments: true,
		SourceMaps:       false,
		MinifyOutput:     true,
		ValidateHTML:     true,
	}

	engine.SetCompilerOptions(newOpts)
	retrievedOpts := engine.GetCompilerOptions()
	assert.Equal(t, newOpts, retrievedOpts)
}

func TestBladeEngine_CustomErrorHandler(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Custom error handler
	customHandler := &CustomErrorHandler{
		prefix: "CUSTOM ERROR: ",
	}
	engine.SetErrorHandler(customHandler)

	// Test error handling
	_, err := engine.Render("nonexistent", map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CUSTOM ERROR:")
}

// Custom error handler for testing
type CustomErrorHandler struct {
	prefix string
}

func (h *CustomErrorHandler) HandleError(err error, template *BladeTemplate, context map[string]interface{}) error {
	return fmt.Errorf("%s%w", h.prefix, err)
}

func TestBladeEngine_CacheManagement(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Enable caching
	engine.cacheEnabled = true

	err := engine.AddTemplate("cached", `<h1>{{ .Title }}</h1>`)
	require.NoError(t, err)

	data := map[string]interface{}{"Title": "Test"}

	// First render (cache miss)
	_, err = engine.Render("cached", data)
	assert.NoError(t, err)

	// Second render (cache hit)
	_, err = engine.Render("cached", data)
	assert.NoError(t, err)

	// Clear cache
	engine.ClearCache()

	// Render after cache clear (cache miss again)
	_, err = engine.Render("cached", data)
	assert.NoError(t, err)

	metrics := engine.GetMetrics()
	assert.True(t, metrics.cacheHits > 0)
	assert.True(t, metrics.cacheMisses > 0)
}

func TestBladeEngine_GlobalData(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add global data
	engine.Share("AppName", "Test App")
	engine.Share("Version", "1.0.0")

	err := engine.AddTemplate("global", `<h1>{{ .AppName }} v{{ .Version }}</h1>`)
	require.NoError(t, err)

	result, err := engine.Render("global", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Contains(t, result, "Test App v1.0.0")
}

func TestBladeEngine_PerformanceMetrics(t *testing.T) {
	engine, _ := createTestEngine(t)

	err := engine.AddTemplate("perf", `<h1>{{ .Title }}</h1>`)
	require.NoError(t, err)

	data := map[string]interface{}{"Title": "Performance Test"}

	// Measure render time
	start := time.Now()
	_, err = engine.Render("perf", data)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.True(t, duration > 0)

	metrics := engine.GetMetrics()
	assert.True(t, metrics.renderTime["perf"] > 0)
	assert.Equal(t, int64(1), metrics.renderCount["perf"])
}

func TestBladeEngine_ThreadSafety(t *testing.T) {
	engine, _ := createTestEngine(t)

	err := engine.AddTemplate("concurrent", `<h1>{{ .ID }}</h1>`)
	require.NoError(t, err)

	// Test concurrent rendering
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			data := map[string]interface{}{"ID": id}
			result, err := engine.Render("concurrent", data)

			assert.NoError(t, err)
			assert.Contains(t, result, fmt.Sprintf("<h1>%d</h1>", id))
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// Benchmark tests
func BenchmarkBladeEngine_SimpleRender(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})

	err := engine.AddTemplate("bench", `<h1>{{ .Title }}</h1>`)
	if err != nil {
		b.Fatal(err)
	}

	data := map[string]interface{}{"Title": "Benchmark Test"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("bench", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBladeEngine_ComplexRender(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})

	template := `
@extends('layout')
@section('title'){{ .PageTitle }}@endsection
@section('content')
<div class="container">
	@if(.ShowHeader)
		<h1>{{ .Title }}</h1>
	@endif
	
	@foreach(.Items as $item)
		<div class="item">
			<h3>{{ $item.Name }}</h3>
			<p>{{ $item.Description }}</p>
		</div>
	@endforeach
</div>
@endsection`

	err := engine.AddTemplate("complex", template)
	if err != nil {
		b.Fatal(err)
	}

	data := map[string]interface{}{
		"PageTitle":  "Complex Page",
		"Title":      "Complex Template",
		"ShowHeader": true,
		"Items": []map[string]interface{}{
			{"Name": "Item 1", "Description": "First item"},
			{"Name": "Item 2", "Description": "Second item"},
			{"Name": "Item 3", "Description": "Third item"},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("complex", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBladeEngine_CachedRender(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	engine.cacheEnabled = true

	err := engine.AddTemplate("cached", `<h1>{{ .Title }}</h1>`)
	if err != nil {
		b.Fatal(err)
	}

	data := map[string]interface{}{"Title": "Cached Test"}

	// Warm up cache
	_, err = engine.Render("cached", data)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("cached", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBladeEngine_CompileTime(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})

	template := `
<html>
<head><title>{{ .Title }}</title></head>
<body>
	@if(.ShowNav)
		<nav>{{ .NavItems }}</nav>
	@endif
	
	<main>
		@foreach(.Posts as $post)
			<article>
				<h2>{{ $post.Title }}</h2>
				<p>{{ $post.Content }}</p>
			</article>
		@endforeach
	</main>
</body>
</html>`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := engine.AddTemplate(fmt.Sprintf("compile_%d", i), template)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Test new features

func TestBladeEngine_TemplateCache(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Enable caching for this test
	engine.cacheEnabled = true

	// Test cache operations
	cache := engine.templateCache
	assert.NotNil(t, cache)
	assert.Equal(t, 0, cache.Size())

	// Add a template and compile it
	templateContent := `<h1>{{ .Title }}</h1>`
	err := engine.AddTemplate("test", templateContent)
	assert.NoError(t, err)

	// Render to trigger compilation and caching
	_, err = engine.Render("test", map[string]interface{}{"Title": "Test"})
	assert.NoError(t, err)

	// Check cache size
	assert.Greater(t, cache.Size(), 0)

	// Test cache retrieval
	compiled, exists := cache.Get("test")
	assert.True(t, exists)
	assert.NotNil(t, compiled)

	// Test cache deletion
	cache.Delete("test")
	_, exists = cache.Get("test")
	assert.False(t, exists)

	// Test cache clear
	cache.Set("test1", &CompiledTemplate{})
	cache.Set("test2", &CompiledTemplate{})
	assert.Equal(t, 2, cache.Size())

	cache.Clear()
	assert.Equal(t, 0, cache.Size())
}

func TestBladeEngine_MetricsOperations(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Add a template
	templateContent := `<h1>{{ .Title }}</h1>`
	err := engine.AddTemplate("test", templateContent)
	assert.NoError(t, err)

	// Render multiple times
	for i := 0; i < 5; i++ {
		_, err = engine.Render("test", map[string]interface{}{"Title": "Test"})
		assert.NoError(t, err)
	}

	// Check metrics
	metrics := engine.GetMetrics()
	assert.NotNil(t, metrics)
	assert.Equal(t, int64(5), metrics.GetRenderCount("test"))
	assert.Greater(t, metrics.GetTotalRenderTime("test"), time.Duration(0))
	assert.Greater(t, metrics.GetAverageRenderTime("test"), time.Duration(0))

	// Test top templates
	topTemplates := metrics.GetTopTemplates(10)
	assert.Contains(t, topTemplates, "test")

	// Test cache hit rate
	hitRate := metrics.GetCacheHitRate()
	assert.GreaterOrEqual(t, hitRate, 0.0)
	assert.LessOrEqual(t, hitRate, 1.0)

	// Test metrics reset
	metrics.Reset()
	assert.Equal(t, int64(0), metrics.GetRenderCount("test"))
}

func TestBladeEngine_HotReloadFeatures(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test hot reload status
	assert.True(t, engine.GetHotReloadStatus()) // Should be enabled in debug mode

	// Test disable hot reload
	engine.DisableHotReload()
	assert.False(t, engine.GetHotReloadStatus())

	// Test enable hot reload
	engine.EnableHotReload()
	assert.True(t, engine.GetHotReloadStatus())
}

func TestBladeEngine_SourceMapGeneration(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Enable source maps
	opts := engine.GetCompilerOptions()
	opts.SourceMaps = true
	engine.SetCompilerOptions(opts)

	// Add template
	templateContent := `<h1>{{ .Title }}</h1>
<p>{{ .Content }}</p>`
	err := engine.AddTemplate("sourcemap_test", templateContent)
	assert.NoError(t, err)

	// Render template
	_, err = engine.Render("sourcemap_test", map[string]interface{}{
		"Title":   "Test",
		"Content": "Test content",
	})
	assert.NoError(t, err)

	// Check if template has line map
	template := engine.templates["sourcemap_test"]
	assert.NotNil(t, template.LineMap)
	assert.NotEmpty(t, template.LineMap)
}

func TestBladeEngine_TemplateOptimization(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Enable optimization
	opts := engine.GetCompilerOptions()
	opts.OptimizeOutput = true
	opts.MinifyOutput = true
	engine.SetCompilerOptions(opts)

	// Add template with redundant content
	templateContent := `
<div>
    <p>    Test content    </p>
    <!-- This is a comment -->
    <span>More content</span>
</div>
`
	err := engine.AddTemplate("optimization_test", templateContent)
	assert.NoError(t, err)

	// Render template
	result, err := engine.Render("optimization_test", map[string]interface{}{})
	assert.NoError(t, err)

	// Check that output is optimized (less whitespace)
	assert.Less(t, len(result), len(templateContent))
}

// Benchmark new features

func BenchmarkBladeEngine_CacheOperations(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	cache := engine.templateCache

	compiled := &CompiledTemplate{
		CompiledAt: time.Now(),
		Hash:       "test-hash",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("template-%d", i%100)
		cache.Set(key, compiled)
		cache.Get(key)
	}
}

func BenchmarkBladeEngine_MetricsCollection(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})

	templateContent := `<h1>{{ .Title }}</h1>`
	engine.AddTemplate("benchmark", templateContent)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.Render("benchmark", map[string]interface{}{"Title": "Test"})
	}
}

func TestBladeEngine_ComprehensiveFunctionality(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test simple rendering
	t.Run("SimpleRendering", func(t *testing.T) {
		template := `<h1>{{ .Title }}</h1>`
		err := engine.AddTemplate("simple", template)
		require.NoError(t, err)

		data := map[string]interface{}{"Title": "Hello World"}
		result, err := engine.Render("simple", data)
		require.NoError(t, err)
		assert.Contains(t, result, "<h1>Hello World</h1>")
	})

	// Test if directive
	t.Run("IfDirective", func(t *testing.T) {
		template := `@if(.Show)<p>Visible</p>@endif`
		err := engine.AddTemplate("if-test", template)
		require.NoError(t, err)

		data := map[string]interface{}{"Show": true}
		result, err := engine.Render("if-test", data)
		require.NoError(t, err)
		assert.Contains(t, result, "<p>Visible</p>")
	})

	// Test foreach directive with proper data
	t.Run("ForeachDirective", func(t *testing.T) {
		template := `@foreach(.Items as $item)<li>{{ $item }}</li>@endforeach`
		err := engine.AddTemplate("foreach-test", template)
		require.NoError(t, err)

		data := map[string]interface{}{
			"Items": []string{"Item 1", "Item 2", "Item 3"},
		}
		result, err := engine.Render("foreach-test", data)
		require.NoError(t, err)
		assert.Contains(t, result, "<li>Item 1</li>")
		assert.Contains(t, result, "<li>Item 2</li>")
		assert.Contains(t, result, "<li>Item 3</li>")
	})

	// Test complex template with multiple features
	t.Run("ComplexTemplate", func(t *testing.T) {
		template := `<div>
@if(.User)
	<h1>Welcome {{ .User.Name }}</h1>
	@if(.User.Posts)
		<ul>
		@foreach(.User.Posts as $post)
			<li>{{ $post.Title }}</li>
		@endforeach
		</ul>
	@endif
@else
	<p>Please log in</p>
@endif
</div>`
		err := engine.AddTemplate("complex-test", template)
		require.NoError(t, err)

		data := map[string]interface{}{
			"User": map[string]interface{}{
				"Name": "John Doe",
				"Posts": []map[string]interface{}{
					{"Title": "First Post"},
					{"Title": "Second Post"},
				},
			},
		}
		result, err := engine.Render("complex-test", data)
		require.NoError(t, err)
		assert.Contains(t, result, "Welcome John Doe")
		assert.Contains(t, result, "<li>First Post</li>")
		assert.Contains(t, result, "<li>Second Post</li>")
		assert.NotContains(t, result, "Please log in")
	})
}

func TestBladeEngine_DebugForeachIssue(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test the exact same template as in the comprehensive test that works
	template := `@foreach(.Items as $item)<li>{{ $item }}</li>@endforeach`

	fmt.Printf("Template: %s\n", template)

	err := engine.AddTemplate("debug-foreach", template)
	require.NoError(t, err)

	// Check what the compiled template looks like
	bladeTemplate := engine.templates["debug-foreach"]
	fmt.Printf("Blade template content: %s\n", bladeTemplate.Content)

	// Manually compile to see the result
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	compiled, err := compiler.compile(bladeTemplate)
	require.NoError(t, err)
	fmt.Printf("Compiled template: %s\n", compiled)

	data := map[string]interface{}{
		"Items": []string{"Item 1", "Item 2", "Item 3"},
	}

	result, err := engine.Render("debug-foreach", data)
	if err != nil {
		fmt.Printf("Render error: %v\n", err)
	} else {
		fmt.Printf("Render result: %s\n", result)
	}
}

func TestBladeEngine_DebugEchoIssue(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test simple echo first
	template1 := `<h1>{{ .Title }}</h1>`
	err := engine.AddTemplate("simple-echo", template1)
	require.NoError(t, err)

	data := map[string]interface{}{"Title": "Hello World"}
	result, err := engine.Render("simple-echo", data)
	if err != nil {
		fmt.Printf("Simple echo error: %v\n", err)
	} else {
		fmt.Printf("Simple echo result: %s\n", result)
	}

	// Test null coalescing echo
	template2 := `<p>{{ .Description ?? "No description" }}</p>`
	fmt.Printf("Null coalescing template: %s\n", template2)

	err = engine.AddTemplate("null-coalescing", template2)
	require.NoError(t, err)

	// Check what the compiled template looks like
	bladeTemplate := engine.templates["null-coalescing"]
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	compiled, err := compiler.compile(bladeTemplate)
	require.NoError(t, err)
	fmt.Printf("Null coalescing compiled: %s\n", compiled)

	data2 := map[string]interface{}{}
	result, err = engine.Render("null-coalescing", data2)
	if err != nil {
		fmt.Printf("Null coalescing error: %v\n", err)
	} else {
		fmt.Printf("Null coalescing result: %s\n", result)
	}

	// Test unescaped echo
	template3 := `{!! .HtmlContent !!}`
	fmt.Printf("Unescaped template: %s\n", template3)

	err = engine.AddTemplate("unescaped", template3)
	require.NoError(t, err)

	bladeTemplate3 := engine.templates["unescaped"]
	compiled3, err := compiler.compile(bladeTemplate3)
	require.NoError(t, err)
	fmt.Printf("Unescaped compiled: %s\n", compiled3)

	data3 := map[string]interface{}{"HtmlContent": "<strong>Bold</strong>"}
	result, err = engine.Render("unescaped", data3)
	if err != nil {
		fmt.Printf("Unescaped error: %v\n", err)
	} else {
		fmt.Printf("Unescaped result: %s\n", result)
	}
}

func TestDebugCanDirectiveIssue(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Simple template with just @can directive
	simpleTemplate := `@can('manage-users')
<a href="/admin/users">Manage Users</a>
@endcan`

	err := engine.AddTemplate("debug-can", simpleTemplate)
	require.NoError(t, err)

	// Try to render and see what happens
	result, err := engine.Render("debug-can", map[string]interface{}{})
	if err != nil {
		t.Logf("Error rendering template: %v", err)

		// Let's check what was compiled by inspecting the compiled template
		compiledTemplate, compileErr := engine.getCompiledTemplate("debug-can")
		if compileErr != nil {
			t.Logf("Error getting compiled template: %v", compileErr)
		} else {
			t.Logf("Compiled template exists: %v", compiledTemplate != nil)
			if compiledTemplate != nil && compiledTemplate.Template != nil {
				// Try to get the template definition
				t.Logf("Template name: %s", compiledTemplate.Template.Name())
			}
		}
	} else {
		t.Logf("Render result: %s", result)
	}
}

func TestDebugCompiledOutput(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template similar to the failing one but smaller
	template := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
        </div>
    @endauth
</div>`

	err := engine.AddTemplate("debug-compiled", template)
	require.NoError(t, err)

	// Get the compiled template to see what was actually generated
	compiledTemplate, err := engine.getCompiledTemplate("debug-compiled")
	require.NoError(t, err)

	// Check if we can access the template definition
	if compiledTemplate != nil && compiledTemplate.Template != nil {
		// Try to get the template text (this might not work directly)
		t.Logf("Template name: %s", compiledTemplate.Template.Name())

		// Let's try to render with debug enabled
		engine.debug = true
		result, err := engine.Render("debug-compiled", map[string]interface{}{})
		if err != nil {
			t.Logf("Render error: %v", err)
		} else {
			t.Logf("Render result: %s", result)
		}
	}
}

func TestDebugFailingTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Use the exact template from the failing test
	template := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
            @cannot('manage-settings')
                <p>You don't have permission to manage settings.</p>
            @endcannot
        </div>
    @endauth
    
    @guest
        <div class="login-prompt">
            <p>Please log in to access your dashboard.</p>
        </div>
    @endguest
    
    @isset(.Projects)
        <div class="projects">
            <h3>Your Projects</h3>
            @forelse(.Projects as $project)
                <div class="project">
                    <h4>{{ $project.Name }}</h4>
                    <p>Status: 
                        @switch($project.Status)
                            @case('active')
                                <span class="badge badge-success">Active</span>
                                @break
                            @case('pending')
                                <span class="badge badge-warning">Pending</span>
                                @break
                            @case('inactive')
                                <span class="badge badge-danger">Inactive</span>
                                @break
                            @default
                                <span class="badge badge-secondary">Unknown</span>
                        @endswitch
                    </p>
                    @if($project.Tasks)
                        <ul class="tasks">
                            @foreach($project.Tasks as $task)
                                <li class="@if($task.Completed) completed @endif">
                                    {{ $task.Title }}
                                    @unless($task.Completed)
                                        <button class="btn-complete">Mark Complete</button>
                                    @endunless
                                </li>
                            @endforeach
                        </ul>
                    @endif
                </div>
            @empty
                <p>No projects found.</p>
            @endforelse
        </div>
    @endisset
    
    @env('production')
        <div class="production-notice">
            <p>You are viewing the production environment.</p>
        </div>
    @endenv
    
    @production
        <script>
            // Production analytics
            gtag('config', 'GA_TRACKING_ID');
        </script>
    @endproduction
</div>`

	err := engine.AddTemplate("failing-dashboard", template)
	require.NoError(t, err)

	// Try to get the blade template to see the compiled content
	bladeTemplate := engine.templates["failing-dashboard"]
	if bladeTemplate != nil {
		t.Logf("Blade template content length: %d", len(bladeTemplate.Content))
		t.Logf("Blade template compiled code length: %d", len(bladeTemplate.CompiledCode))
		if bladeTemplate.CompiledCode != "" {
			t.Logf("Compiled code:\n%s", bladeTemplate.CompiledCode)
		}
	}

	// Test data with projects
	dataWithProjects := map[string]interface{}{
		"Projects": []map[string]interface{}{
			{
				"Name":   "Project Alpha",
				"Status": "active",
				"Tasks": []map[string]interface{}{
					{"Title": "Task 1", "Completed": true},
					{"Title": "Task 2", "Completed": false},
				},
			},
		},
	}

	result, err := engine.Render("failing-dashboard", dataWithProjects)
	if err != nil {
		t.Logf("Render error: %v", err)
	} else {
		t.Logf("Render successful, result length: %d", len(result))
	}
}

func TestDebugManualCompilation(t *testing.T) {
	engine, _ := createTestEngine(t)
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	// Start with just the problematic part
	template := `@can('manage-users')
<a href="/admin/users">Manage Users</a>
@endcan`

	// Create a blade template
	bladeTemplate := &BladeTemplate{
		Name:         "manual-test",
		Content:      template,
		Sections:     make(map[string]string),
		Dependencies: []string{},
		Components:   []string{},
		Includes:     []string{},
	}

	// Manually compile
	compiled, err := compiler.compile(bladeTemplate)
	require.NoError(t, err)

	t.Logf("Original template:\n%s", template)
	t.Logf("Compiled template:\n%s", compiled)

	// Now try with more context
	complexTemplate := `@auth('admin')
@can('manage-users')
<a href="/admin/users">Manage Users</a>
@endcan
@endauth`

	bladeTemplate2 := &BladeTemplate{
		Name:         "manual-test-2",
		Content:      complexTemplate,
		Sections:     make(map[string]string),
		Dependencies: []string{},
		Components:   []string{},
		Includes:     []string{},
	}

	compiled2, err := compiler.compile(bladeTemplate2)
	require.NoError(t, err)

	t.Logf("Complex template:\n%s", complexTemplate)
	t.Logf("Complex compiled:\n%s", compiled2)
}

func TestDebugIncrementalTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test 1: Just the auth and can section
	template1 := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
            @cannot('manage-settings')
                <p>You don't have permission to manage settings.</p>
            @endcannot
        </div>
    @endauth
</div>`

	err := engine.AddTemplate("test1", template1)
	require.NoError(t, err)

	_, err = engine.Render("test1", map[string]interface{}{})
	if err != nil {
		t.Logf("Test 1 failed: %v", err)
	} else {
		t.Logf("Test 1 passed")
	}

	// Test 2: Add guest section
	template2 := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
            @cannot('manage-settings')
                <p>You don't have permission to manage settings.</p>
            @endcannot
        </div>
    @endauth
    
    @guest
        <div class="login-prompt">
            <p>Please log in to access your dashboard.</p>
        </div>
    @endguest
</div>`

	err = engine.AddTemplate("test2", template2)
	require.NoError(t, err)

	_, err = engine.Render("test2", map[string]interface{}{})
	if err != nil {
		t.Logf("Test 2 failed: %v", err)
	} else {
		t.Logf("Test 2 passed")
	}

	// Test 3: Add isset section (this might be where the issue is)
	template3 := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
            @cannot('manage-settings')
                <p>You don't have permission to manage settings.</p>
            @endcannot
        </div>
    @endauth
    
    @guest
        <div class="login-prompt">
            <p>Please log in to access your dashboard.</p>
        </div>
    @endguest
    
    @isset(.Projects)
        <div class="projects">
            <h3>Your Projects</h3>
        </div>
    @endisset
</div>`

	err = engine.AddTemplate("test3", template3)
	require.NoError(t, err)

	_, err = engine.Render("test3", map[string]interface{}{})
	if err != nil {
		t.Logf("Test 3 failed: %v", err)
	} else {
		t.Logf("Test 3 passed")
	}
}

func TestDebugCompiledTemplateContent(t *testing.T) {
	engine, _ := createTestEngine(t)
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	// Use the exact failing template
	template := `<div class="dashboard">
    @auth('admin')
        <div class="admin-panel">
            <h2>Admin Panel</h2>
            @can('manage-users')
                <a href="/admin/users">Manage Users</a>
            @endcan
            @cannot('manage-settings')
                <p>You don't have permission to manage settings.</p>
            @endcannot
        </div>
    @endauth
</div>`

	// Create a blade template
	bladeTemplate := &BladeTemplate{
		Name:         "failing-test",
		Content:      template,
		Sections:     make(map[string]string),
		Dependencies: []string{},
		Components:   []string{},
		Includes:     []string{},
	}

	// Manually compile to see the exact output
	compiled, err := compiler.compile(bladeTemplate)
	require.NoError(t, err)

	t.Logf("Original template:\n%s", template)
	t.Logf("Compiled template:\n%s", compiled)

	// Count lines to find line 7
	lines := strings.Split(compiled, "\n")
	for i, line := range lines {
		t.Logf("Line %d: %s", i+1, line)
	}

	// Try to find any occurrence of "can" in the compiled template
	canOccurrences := strings.Count(compiled, "can")
	t.Logf("Number of 'can' occurrences in compiled template: %d", canOccurrences)

	// Find all matches of {{can...}}
	canRegex := regexp.MustCompile(`\{\{[^}]*can[^}]*\}\}`)
	canMatches := canRegex.FindAllString(compiled, -1)
	for i, match := range canMatches {
		t.Logf("Can match %d: %s", i+1, match)
	}
}
