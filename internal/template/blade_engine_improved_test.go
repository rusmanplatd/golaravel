package template

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_ImprovedInheritance tests the improved inheritance system
func TestBladeEngine_ImprovedInheritance(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base layout
	baseLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'Default Title')</title>
    @stack('head')
</head>
<body>
    <header>@yield('header')</header>
    <main>@yield('content')</main>
    <footer>@yield('footer', 'Default Footer')</footer>
    @stack('scripts')
</body>
</html>`

	// App layout extending base
	appLayout := `@extends('base')

@section('header')
    <nav>App Navigation</nav>
@endsection

@section('footer')
    @parent
    <p>App Footer</p>
@endsection

@push('head')
    <link rel="stylesheet" href="app.css">
@endpush`

	// Page extending app layout
	pageTemplate := `@extends('app')

@section('title', 'Test Page')

@section('content')
    <h1>{{ .Title }}</h1>
    <p>{{ .Content }}</p>
@endsection

@section('footer')
    @parent
    <p>Page Footer</p>
@endsection

@push('scripts')
    <script src="page.js"></script>
@endpush`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseLayout))
	require.NoError(t, engine.AddTemplate("app", appLayout))
	require.NoError(t, engine.AddTemplate("page", pageTemplate))

	// Test data
	data := map[string]interface{}{
		"Title":   "Welcome",
		"Content": "This is a test page",
	}

	result, err := engine.Render("page", data)
	require.NoError(t, err)

	// Verify inheritance works correctly
	assert.Contains(t, result, "<title>Test Page</title>")
	assert.Contains(t, result, "<h1>Welcome</h1>")
	assert.Contains(t, result, "<p>This is a test page</p>")
	assert.Contains(t, result, "<nav>App Navigation</nav>")
	assert.Contains(t, result, "Default Footer")
	assert.Contains(t, result, "App Footer")
	assert.Contains(t, result, "Page Footer")
	assert.Contains(t, result, `<link rel="stylesheet" href="app.css">`)
	assert.Contains(t, result, `<script src="page.js"></script>`)
}

// TestBladeEngine_ImprovedComponents tests the improved component system
func TestBladeEngine_ImprovedComponents(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Alert component
	alertComponent := `<div class="alert alert-{{ .Type | default "info" }}">
    @if(.Dismissible)
        <button class="close" data-dismiss="alert">&times;</button>
    @endif
    <strong>{{ .Title }}</strong>
    {{ .Slot }}
</div>`

	// Card component with named slots
	cardComponent := `<div class="card">
    @if(.Header)
        <div class="card-header">{{ .Header }}</div>
    @endif
    <div class="card-body">
        @if(.Title)
            <h5 class="card-title">{{ .Title }}</h5>
        @endif
        {{ .Slot | safeHTML }}
    </div>
    @if(.Footer)
        <div class="card-footer">{{ .Footer }}</div>
    @endif
</div>`

	// Button component
	buttonComponent := `<button type="{{ .Type | default "button" }}" 
    class="btn btn-{{ .Variant | default "primary" }}"
    @if(.Disabled) disabled @endif>
    {{ .Slot }}
</button>`

	// Main template using components (simplified)
	mainTemplate := `<div class="container">
    <x-alert type="success" title="Success!" :dismissible="true">
        Your action was completed successfully.
    </x-alert>
    
    <x-card title="User Profile">
        Static content for now
    </x-card>
</div>`

	// Add component templates
	require.NoError(t, engine.AddTemplate("components.alert", alertComponent))
	require.NoError(t, engine.AddTemplate("components.card", cardComponent))
	require.NoError(t, engine.AddTemplate("components.button", buttonComponent))
	require.NoError(t, engine.AddTemplate("main", mainTemplate))

	// Test data
	data := map[string]interface{}{
		"User": map[string]interface{}{
			"Name":  "John Doe",
			"Email": "john@example.com",
		},
	}

	result, err := engine.Render("main", data)
	require.NoError(t, err)

	// Verify component rendering
	assert.Contains(t, result, `class="alert alert-success"`)
	assert.Contains(t, result, `<strong>Success!</strong>`)
	assert.Contains(t, result, `data-dismiss="alert"`)
	assert.Contains(t, result, `<div class="card">`)
	assert.Contains(t, result, `<h5 class="card-title">User Profile</h5>`)
	assert.Contains(t, result, `Static content for now`)
}

// TestBladeEngine_ConditionalAttributes tests conditional attribute handling
func TestBladeEngine_ConditionalAttributes(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div class="base @if(.Active) active @endif @if(.Error) error @endif">
    <button :disabled="$disabled" :class="$buttonClass">
        {{ .Text }}
    </button>
</div>`

	require.NoError(t, engine.AddTemplate("conditional", template))

	data := map[string]interface{}{
		"Active":      true,
		"Error":       false,
		"Disabled":    true,
		"ButtonClass": "btn-primary",
		"Text":        "Click me",
	}

	result, err := engine.Render("conditional", data)
	require.NoError(t, err)

	assert.Contains(t, result, `class="base active"`)
	assert.Contains(t, result, `disabled`)
	assert.Contains(t, result, `btn-primary`)
	assert.Contains(t, result, `Click me`)
}

// TestBladeEngine_NestedComponents tests nested component rendering
func TestBladeEngine_NestedComponents(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Outer component
	outerComponent := `<div class="outer">
    <h2>{{ .Title }}</h2>
    {{ .Slot }}
</div>`

	// Inner component
	innerComponent := `<div class="inner">
    <p>{{ .Content }}</p>
</div>`

	// Template with nested components
	template := `<x-outer title="Outer Title">
    <x-inner content="Inner Content 1" />
    <x-inner content="Inner Content 2" />
</x-outer>`

	require.NoError(t, engine.AddTemplate("components.outer", outerComponent))
	require.NoError(t, engine.AddTemplate("components.inner", innerComponent))
	require.NoError(t, engine.AddTemplate("nested", template))

	result, err := engine.Render("nested", nil)
	require.NoError(t, err)

	assert.Contains(t, result, `<div class="outer">`)
	assert.Contains(t, result, `<h2>Outer Title</h2>`)
	assert.Contains(t, result, `<div class="inner">`)
	assert.Contains(t, result, `<p>Inner Content 1</p>`)
	assert.Contains(t, result, `<p>Inner Content 2</p>`)
}

// TestBladeEngine_ComplexLoopsAndConditions tests complex loops and conditions
func TestBladeEngine_ComplexLoopsAndConditions(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div class="posts">
    @foreach(.Posts as $post)
        <article class="post">
            <h3>{{ $post.Title }}</h3>
            @if($post.Published)
                <p class="published">Published: {{ $post.PublishedAt }}</p>
            @else
                <p class="draft">Draft</p>
            @endif
            
            @if($post.Tags)
                <div class="tags">
                    @foreach($post.Tags as $tag)
                        <span class="tag">{{ $tag }}</span>
                    @endforeach
                </div>
            @endif
            
            <div class="content">{{ $post.Content }}</div>
            
            @if($post.Comments)
                <div class="comments">
                    <h4>Comments ({{ len($post.Comments) }})</h4>
                    @foreach($post.Comments as $comment)
                        <div class="comment">
                            <strong>{{ $comment.Author }}</strong>: {{ $comment.Content }}
                        </div>
                    @endforeach
                </div>
            @endif
        </article>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("complex", template))

	data := map[string]interface{}{
		"Posts": []map[string]interface{}{
			{
				"Title":       "First Post",
				"Published":   true,
				"PublishedAt": "2024-01-01",
				"Tags":        []string{"tech", "go"},
				"Content":     "This is the first post content.",
				"Comments": []map[string]interface{}{
					{
						"Author":  "Alice",
						"Content": "Great post!",
					},
					{
						"Author":  "Bob",
						"Content": "Thanks for sharing.",
					},
				},
			},
			{
				"Title":     "Second Post",
				"Published": false,
				"Content":   "This is a draft post.",
			},
		},
	}

	result, err := engine.Render("complex", data)
	require.NoError(t, err)

	assert.Contains(t, result, `<h3>First Post</h3>`)
	assert.Contains(t, result, `<p class="published">Published: 2024-01-01</p>`)
	assert.Contains(t, result, `<span class="tag">tech</span>`)
	assert.Contains(t, result, `<span class="tag">go</span>`)
	assert.Contains(t, result, `<h4>Comments (2)</h4>`)
	assert.Contains(t, result, `<strong>Alice</strong>: Great post!`)
	assert.Contains(t, result, `<strong>Bob</strong>: Thanks for sharing.`)
	assert.Contains(t, result, `<h3>Second Post</h3>`)
	assert.Contains(t, result, `<p class="draft">Draft</p>`)
}

// TestBladeEngine_ImprovedErrorHandling tests error handling in complex scenarios
func TestBladeEngine_ImprovedErrorHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test missing template
	_, err := engine.Render("nonexistent", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "template nonexistent not found")

	// Test circular inheritance
	template1 := `@extends('template2')
<div>Template 1</div>`

	template2 := `@extends('template1')
<div>Template 2</div>`

	require.NoError(t, engine.AddTemplate("template1", template1))
	require.NoError(t, engine.AddTemplate("template2", template2))

	_, err = engine.Render("template1", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "circular inheritance detected")
}

// TestBladeEngine_CachePerformance tests cache performance improvements
func TestBladeEngine_CachePerformance(t *testing.T) {
	engine, _ := createTestEngine(t)
	engine.cacheEnabled = true

	template := `<div>{{ .Message }}</div>`
	require.NoError(t, engine.AddTemplate("cache_test", template))

	data := map[string]interface{}{
		"Message": "Hello World",
	}

	// First render - should compile and cache
	result1, err := engine.Render("cache_test", data)
	require.NoError(t, err)
	assert.Contains(t, result1, "Hello World")

	// Second render - should use cache
	result2, err := engine.Render("cache_test", data)
	require.NoError(t, err)
	assert.Equal(t, result1, result2)

	// Verify cache hit
	metrics := engine.GetMetrics()
	assert.Greater(t, metrics.cacheHits, int64(0))
}

// TestBladeEngine_StackManagement tests stack management for @push/@prepend
func TestBladeEngine_StackManagement(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base template
	baseTemplate := `<html>
<head>
    @stack('styles')
</head>
<body>
    @yield('content')
    @stack('scripts')
</body>
</html>`

	// Child template
	childTemplate := `@extends('base')

@push('styles')
    <link rel="stylesheet" href="child.css">
@endpush

@prepend('styles')
    <link rel="stylesheet" href="base.css">
@endprepend

@section('content')
    <h1>Child Content</h1>
@endsection

@push('scripts')
    <script src="child.js"></script>
@endpush`

	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("child", childTemplate))

	result, err := engine.Render("child", nil)
	require.NoError(t, err)

	// Verify stack order (prepend should come first)
	assert.Contains(t, result, `<link rel="stylesheet" href="base.css">`)
	assert.Contains(t, result, `<link rel="stylesheet" href="child.css">`)
	assert.Contains(t, result, `<script src="child.js"></script>`)

	// Verify prepend comes before push
	basePos := strings.Index(result, "base.css")
	childPos := strings.Index(result, "child.css")
	assert.Less(t, basePos, childPos)
}

// TestBladeEngine_ImprovedTemplateValidation tests template validation
func TestBladeEngine_ImprovedTemplateValidation(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Valid template
	validTemplate := `<div>{{ .Message }}</div>`
	require.NoError(t, engine.AddTemplate("valid", validTemplate))

	errors := engine.ValidateTemplate("valid")
	assert.Empty(t, errors)

	// Invalid template with missing dependency
	invalidTemplate := `@extends('nonexistent')
<div>Content</div>`
	require.NoError(t, engine.AddTemplate("invalid", invalidTemplate))

	errors = engine.ValidateTemplate("invalid")
	assert.NotEmpty(t, errors)
}

// BenchmarkBladeEngine_ImprovedRendering benchmarks the improved rendering performance
func BenchmarkBladeEngine_ImprovedRendering(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	engine.cacheEnabled = true

	// Complex template with inheritance and components
	baseTemplate := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title')</title>
    @stack('styles')
</head>
<body>
    @yield('content')
    @stack('scripts')
</body>
</html>`

	childTemplate := `@extends('base')

@section('title', 'Benchmark Test')

@section('content')
    <div class="container">
        @foreach(.Items as $item)
            <x-card title="{{ $item.Title }}">
                {{ $item.Content }}
            </x-card>
        @endforeach
    </div>
@endsection

@push('styles')
    <link rel="stylesheet" href="app.css">
@endpush`

	cardComponent := `<div class="card">
    <h3>{{ .Title }}</h3>
    <div class="content">{{ .Slot }}</div>
</div>`

	engine.AddTemplate("base", baseTemplate)
	engine.AddTemplate("child", childTemplate)
	engine.AddTemplate("components.card", cardComponent)

	data := map[string]interface{}{
		"Items": make([]map[string]interface{}, 100),
	}

	// Initialize test data
	for i := 0; i < 100; i++ {
		data["Items"].([]map[string]interface{})[i] = map[string]interface{}{
			"Title":   "Item " + string(rune(i)),
			"Content": "Content for item " + string(rune(i)),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("child", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// TestBladeEngine_ComponentAttributeTypes tests different component attribute types
func TestBladeEngine_ComponentAttributeTypes(t *testing.T) {
	engine, _ := createTestEngine(t)

	component := `<div 
    class="{{ .Class }}"
    data-value="{{ .Value }}"
    @if(.Disabled) disabled @endif
    @if(.Required) required @endif>
    {{ .Slot }}
</div>`

	template := `<x-test 
    class="btn btn-primary"
    :value="$dynamicValue"
    disabled
    :required="$isRequired">
    Button Text
</x-test>`

	require.NoError(t, engine.AddTemplate("components.test", component))
	require.NoError(t, engine.AddTemplate("test", template))

	data := map[string]interface{}{
		"DynamicValue": "test-value",
		"IsRequired":   true,
	}

	result, err := engine.Render("test", data)
	require.NoError(t, err)

	assert.Contains(t, result, `class="btn btn-primary"`)
	assert.Contains(t, result, `data-value="test-value"`)
	assert.Contains(t, result, `disabled`)
	assert.Contains(t, result, `required`)
	assert.Contains(t, result, `Button Text`)
}
