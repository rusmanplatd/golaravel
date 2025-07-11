package template

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_EdgeCaseTemplates tests edge cases in template syntax
func TestBladeEngine_EdgeCaseTemplates(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name        string
		template    string
		data        map[string]interface{}
		expected    []string
		notExpected []string
	}{
		{
			name:     "Empty template",
			template: "",
			data:     map[string]interface{}{"test": "value"},
			expected: []string{},
		},
		{
			name:     "Only whitespace",
			template: "   \n\t  \n  ",
			data:     map[string]interface{}{},
			expected: []string{},
		},
		{
			name:        "Template with only comments",
			template:    "{{-- This is a comment --}}\n{{-- Another comment --}}",
			data:        map[string]interface{}{},
			expected:    []string{},
			notExpected: []string{"This is a comment", "Another comment"},
		},
		{
			name:        "Nested comments",
			template:    "{{-- Outer comment {{-- Inner comment --}} --}}",
			data:        map[string]interface{}{},
			expected:    []string{},
			notExpected: []string{"Outer comment", "Inner comment"},
		},
		{
			name:     "Variables with special characters",
			template: `{{ .["special-key"] }} {{ .["key with spaces"] }} {{ .["key.with.dots"] }}`,
			data: map[string]interface{}{
				"special-key":     "special value",
				"key with spaces": "spaced value",
				"key.with.dots":   "dotted value",
			},
			expected: []string{"special value", "spaced value", "dotted value"},
		},
		{
			name:     "Empty loops",
			template: `@foreach(.EmptyArray as $item)<div>{{ $item }}</div>@endforeach`,
			data: map[string]interface{}{
				"EmptyArray": []interface{}{},
			},
			expected:    []string{},
			notExpected: []string{"<div>"},
		},
		{
			name:     "Deeply nested variables",
			template: `{{ .Level1.Level2.Level3.Level4.Value }}`,
			data: map[string]interface{}{
				"Level1": map[string]interface{}{
					"Level2": map[string]interface{}{
						"Level3": map[string]interface{}{
							"Level4": map[string]interface{}{
								"Value": "deep value",
							},
						},
					},
				},
			},
			expected: []string{"deep value"},
		},
		{
			name:     "Mixed quotes in strings",
			template: `<div title='{{ .Title }}' data-value="{{ .Value }}">Content</div>`,
			data: map[string]interface{}{
				"Title": "Test's Title",
				"Value": `Value with "quotes"`,
			},
			expected: []string{"Test's Title", `Value with "quotes"`},
		},
		{
			name:     "Conditional with complex expressions",
			template: `@if(.Count > 0 && .Active == true)<div>Active with {{ .Count }} items</div>@endif`,
			data: map[string]interface{}{
				"Count":  5,
				"Active": true,
			},
			expected: []string{"Active with 5 items"},
		},
		{
			name:     "Multiple consecutive directives",
			template: `@if(.Show)@foreach(.Items as $item){{ $item }}@endforeach@endif`,
			data: map[string]interface{}{
				"Show":  true,
				"Items": []interface{}{"A", "B", "C"},
			},
			expected: []string{"A", "B", "C"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "edge_case_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			for _, expected := range tt.expected {
				assert.Contains(t, result, expected, "Expected content not found")
			}

			for _, notExpected := range tt.notExpected {
				assert.NotContains(t, result, notExpected, "Unexpected content found")
			}
		})
	}
}

// TestBladeEngine_ErrorConditions tests various error conditions
func TestBladeEngine_ErrorConditions(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name          string
		template      string
		data          map[string]interface{}
		expectError   bool
		errorContains string
	}{
		{
			name:          "Missing template",
			template:      "",
			data:          map[string]interface{}{},
			expectError:   true,
			errorContains: "not found",
		},
		{
			name:          "Circular inheritance",
			template:      "@extends('circular2')",
			data:          map[string]interface{}{},
			expectError:   true,
			errorContains: "circular",
		},
		{
			name:          "Invalid directive syntax",
			template:      "@invalidDirective(unclosed",
			data:          map[string]interface{}{},
			expectError:   false, // Should not error, just pass through
			errorContains: "",
		},
		{
			name:          "Malformed echo",
			template:      "{{ .Value",
			data:          map[string]interface{}{"Value": "test"},
			expectError:   false, // Should not error, just pass through
			errorContains: "",
		},
		{
			name:          "Accessing nil pointer",
			template:      "{{ .Nil.Property }}",
			data:          map[string]interface{}{"Nil": nil},
			expectError:   false, // Should handle gracefully
			errorContains: "",
		},
		{
			name:          "Invalid JSON in template",
			template:      `<script>var data = {{{ .InvalidJSON }}};</script>`,
			data:          map[string]interface{}{"InvalidJSON": "invalid json"},
			expectError:   false,
			errorContains: "",
		},
	}

	// Add circular inheritance templates
	require.NoError(t, engine.AddTemplate("circular1", "@extends('circular2')"))
	require.NoError(t, engine.AddTemplate("circular2", "@extends('circular1')"))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "Missing template" {
				// Test rendering non-existent template
				_, err := engine.Render("nonexistent", tt.data)
				if tt.expectError {
					assert.Error(t, err)
					if tt.errorContains != "" {
						assert.Contains(t, err.Error(), tt.errorContains)
					}
				}
				return
			}

			if tt.name == "Circular inheritance" {
				// Test circular inheritance
				_, err := engine.Render("circular1", tt.data)
				if tt.expectError {
					assert.Error(t, err)
					if tt.errorContains != "" {
						assert.Contains(t, err.Error(), tt.errorContains)
					}
				}
				return
			}

			templateName := "error_test_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				assert.NoError(t, err)
				// For non-error cases, just verify we got some result
				assert.NotNil(t, result)
			}
		})
	}
}

// TestBladeEngine_BoundaryConditions tests boundary conditions
func TestBladeEngine_BoundaryConditions(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		verify   func(t *testing.T, result string)
	}{
		{
			name:     "Very long template",
			template: strings.Repeat("<div>{{ .Value }}</div>\n", 1000),
			data:     map[string]interface{}{"Value": "test"},
			verify: func(t *testing.T, result string) {
				count := strings.Count(result, "<div>test</div>")
				assert.Equal(t, 1000, count)
			},
		},
		{
			name:     "Very long variable value",
			template: `<div>{{ .LongValue }}</div>`,
			data: map[string]interface{}{
				"LongValue": strings.Repeat("A", 10000),
			},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, strings.Repeat("A", 10000))
			},
		},
		{
			name:     "Many nested loops",
			template: `@foreach(.L1 as $i1)@foreach(.L2 as $i2)@foreach(.L3 as $i3){{ $i1 }}-{{ $i2 }}-{{ $i3 }}@endforeach@endforeach@endforeach`,
			data: map[string]interface{}{
				"L1": []interface{}{1, 2},
				"L2": []interface{}{"A", "B"},
				"L3": []interface{}{"X", "Y"},
			},
			verify: func(t *testing.T, result string) {
				// Should have 2 * 2 * 2 = 8 combinations
				assert.Contains(t, result, "1-A-X")
				assert.Contains(t, result, "2-B-Y")
				count := strings.Count(result, "-")
				assert.Equal(t, 16, count) // 8 combinations * 2 dashes each
			},
		},
		{
			name:     "Zero values",
			template: `{{ .Zero }} {{ .EmptyString }} {{ .False }}`,
			data: map[string]interface{}{
				"Zero":        0,
				"EmptyString": "",
				"False":       false,
			},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "0")
				assert.Contains(t, result, "false")
				// Empty string should be present but not visible
			},
		},
		{
			name:     "Unicode and special characters",
			template: `<div>{{ .Unicode }}</div><div>{{ .Emoji }}</div><div>{{ .Special }}</div>`,
			data: map[string]interface{}{
				"Unicode": "Héllo Wörld 你好",
				"Emoji":   "🚀 🎉 💻",
				"Special": "<>&\"'",
			},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "Héllo Wörld 你好")
				assert.Contains(t, result, "🚀 🎉 💻")
				// Special characters should be escaped
				assert.Contains(t, result, "&lt;&gt;&amp;")
			},
		},
		{
			name:     "Large array iteration",
			template: `@foreach(.LargeArray as $item){{ $item }}@endforeach`,
			data: map[string]interface{}{
				"LargeArray": func() []interface{} {
					arr := make([]interface{}, 1000)
					for i := 0; i < 1000; i++ {
						arr[i] = i
					}
					return arr
				}(),
			},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "0")
				assert.Contains(t, result, "999")
				// Should have all numbers from 0 to 999
				for i := 0; i < 100; i += 10 {
					assert.Contains(t, result, string(rune('0'+i/10))+string(rune('0'+i%10)))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "boundary_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			tt.verify(t, result)
		})
	}
}

// TestBladeEngine_SpecialCharacterHandling tests handling of special characters
func TestBladeEngine_SpecialCharacterHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected []string
	}{
		{
			name:     "HTML entities",
			template: `{{ .HTMLContent }}`,
			data: map[string]interface{}{
				"HTMLContent": "<script>alert('test')</script>",
			},
			expected: []string{"&lt;script&gt;alert(&#39;test&#39;)&lt;/script&gt;"},
		},
		{
			name:     "Quotes and apostrophes",
			template: `<div title="{{ .Title }}" data-value='{{ .Value }}'>{{ .Content }}</div>`,
			data: map[string]interface{}{
				"Title":   `Title with "quotes"`,
				"Value":   "Value with 'apostrophes'",
				"Content": `Mixed "quotes" and 'apostrophes'`,
			},
			expected: []string{
				`Title with &#34;quotes&#34;`,
				`Value with &#39;apostrophes&#39;`,
				`Mixed &#34;quotes&#34; and &#39;apostrophes&#39;`,
			},
		},
		{
			name:     "Newlines and tabs",
			template: `<pre>{{ .MultilineText }}</pre>`,
			data: map[string]interface{}{
				"MultilineText": "Line 1\nLine 2\n\tTabbed line",
			},
			expected: []string{"Line 1\nLine 2\n\tTabbed line"},
		},
		{
			name:     "URL encoding",
			template: `<a href="{{ .URL }}">{{ .LinkText }}</a>`,
			data: map[string]interface{}{
				"URL":      "https://example.com/path?param=value&other=test",
				"LinkText": "Link with & ampersand",
			},
			expected: []string{
				"https://example.com/path?param=value&amp;other=test",
				"Link with &amp; ampersand",
			},
		},
		{
			name:     "Mathematical symbols",
			template: `<div>{{ .Math }}</div>`,
			data: map[string]interface{}{
				"Math": "2 < 3 > 1 & 4 ≥ 2",
			},
			expected: []string{"2 &lt; 3 &gt; 1 &amp; 4 ≥ 2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "special_chars_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			for _, expected := range tt.expected {
				assert.Contains(t, result, expected)
			}
		})
	}
}

// TestBladeEngine_TemplateInheritanceEdgeCases tests edge cases in template inheritance
func TestBladeEngine_TemplateInheritanceEdgeCases(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base template with multiple yield sections
	baseTemplate := `<html>
<head>@yield('head')</head>
<body>
    <header>@yield('header', 'Default Header')</header>
    <nav>@yield('nav')</nav>
    <main>@yield('content')</main>
    <aside>@yield('sidebar')</aside>
    <footer>@yield('footer', 'Default Footer')</footer>
</body>
</html>`

	// Child template that only defines some sections
	childTemplate := `@extends('base')

@section('head')
    <title>Child Page</title>
@endsection

@section('content')
    <h1>Child Content</h1>
@endsection

@section('sidebar')
    <p>Child Sidebar</p>
@endsection`

	// Grandchild template that overrides and extends
	grandchildTemplate := `@extends('child')

@section('head')
    @parent
    <meta name="description" content="Grandchild">
@endsection

@section('content')
    @parent
    <p>Grandchild additional content</p>
@endsection

@section('nav')
    <ul><li>Grandchild Nav</li></ul>
@endsection`

	// Template with empty sections
	emptySectionsTemplate := `@extends('base')

@section('head')@endsection

@section('content')@endsection

@section('sidebar')@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("child", childTemplate))
	require.NoError(t, engine.AddTemplate("grandchild", grandchildTemplate))
	require.NoError(t, engine.AddTemplate("empty", emptySectionsTemplate))

	// Test child template
	childResult, err := engine.Render("child", nil)
	require.NoError(t, err)
	assert.Contains(t, childResult, "<title>Child Page</title>")
	assert.Contains(t, childResult, "<h1>Child Content</h1>")
	assert.Contains(t, childResult, "<p>Child Sidebar</p>")
	assert.Contains(t, childResult, "Default Header")
	assert.Contains(t, childResult, "Default Footer")

	// Test grandchild template
	grandchildResult, err := engine.Render("grandchild", nil)
	require.NoError(t, err)
	assert.Contains(t, grandchildResult, "<title>Child Page</title>")
	assert.Contains(t, grandchildResult, `<meta name="description" content="Grandchild">`)
	assert.Contains(t, grandchildResult, "<h1>Child Content</h1>")
	assert.Contains(t, grandchildResult, "<p>Grandchild additional content</p>")
	assert.Contains(t, grandchildResult, "<ul><li>Grandchild Nav</li></ul>")

	// Test empty sections template
	emptyResult, err := engine.Render("empty", nil)
	require.NoError(t, err)
	assert.Contains(t, emptyResult, "Default Header")
	assert.Contains(t, emptyResult, "Default Footer")
	// Empty sections should not contain their default content
	assert.NotContains(t, emptyResult, "<title>")
}

// TestBladeEngine_ComponentEdgeCases tests edge cases in component handling
func TestBladeEngine_ComponentEdgeCases(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Component with no attributes
	simpleComponent := `<div class="simple">{{ .Slot }}</div>`

	// Component with optional attributes
	optionalComponent := `<div class="optional @if(.Class) {{ .Class }} @endif">
    @if(.Title)<h3>{{ .Title }}</h3>@endif
    {{ .Slot }}
</div>`

	// Component with complex attribute handling
	complexComponent := `<button 
    type="{{ .Type | default "button" }}"
    class="btn @if(.Variant) btn-{{ .Variant }} @endif @if(.Size) btn-{{ .Size }} @endif"
    @if(.Disabled) disabled @endif
    @if(.ID) id="{{ .ID }}" @endif
>
    @if(.Icon)<i class="icon-{{ .Icon }}"></i>@endif
    {{ .Slot }}
</button>`

	// Add components
	require.NoError(t, engine.AddTemplate("components.simple", simpleComponent))
	require.NoError(t, engine.AddTemplate("components.optional", optionalComponent))
	require.NoError(t, engine.AddTemplate("components.complex", complexComponent))

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected []string
	}{
		{
			name:     "Component with no attributes",
			template: `<x-simple>Hello World</x-simple>`,
			data:     map[string]interface{}{},
			expected: []string{`<div class="simple">Hello World</div>`},
		},
		{
			name:     "Component with some optional attributes",
			template: `<x-optional title="Test">Content</x-optional>`,
			data:     map[string]interface{}{},
			expected: []string{`<h3>Test</h3>`, `Content`},
		},
		{
			name:     "Component with all attributes",
			template: `<x-complex type="submit" variant="primary" size="lg" icon="save" :disabled="false" id="save-btn">Save</x-complex>`,
			data:     map[string]interface{}{},
			expected: []string{
				`type="submit"`,
				`btn-primary`,
				`btn-lg`,
				`icon-save`,
				`id="save-btn"`,
				`Save`,
			},
		},
		{
			name:     "Nested components",
			template: `<x-optional title="Outer"><x-simple>Inner</x-simple></x-optional>`,
			data:     map[string]interface{}{},
			expected: []string{`<h3>Outer</h3>`, `<div class="simple">Inner</div>`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "component_edge_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			for _, expected := range tt.expected {
				assert.Contains(t, result, expected)
			}
		})
	}
}

// TestBladeEngine_StackEdgeCases tests edge cases in stack handling
func TestBladeEngine_StackEdgeCases(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base template with multiple stacks
	baseTemplate := `<html>
<head>
    @stack('head')
    @stack('styles')
</head>
<body>
    @yield('content')
    @stack('scripts')
    @stack('footer-scripts')
</body>
</html>`

	// Template with various stack operations
	stackTemplate := `@extends('base')

@push('head')
    <meta name="first" content="1">
@endpush

@push('head')
    <meta name="second" content="2">
@endpush

@prepend('head')
    <meta name="prepended" content="0">
@endprepend

@push('styles')
    <link rel="stylesheet" href="style1.css">
@endpush

@push('scripts')
    <script src="script1.js"></script>
@endpush

@push('scripts')
    <script src="script2.js"></script>
@endpush

@section('content')
    <h1>Stack Test</h1>
    @push('scripts')
        <script>console.log('inline script');</script>
    @endpush
@endsection`

	// Template with empty stacks
	emptyStackTemplate := `@extends('base')

@push('head')@endpush

@push('styles')@endpush

@section('content')
    <h1>Empty Stacks</h1>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("stack-test", stackTemplate))
	require.NoError(t, engine.AddTemplate("empty-stack", emptyStackTemplate))

	// Test stack operations
	result, err := engine.Render("stack-test", nil)
	require.NoError(t, err)

	// Check order of head elements (prepend should come first)
	headIndex := strings.Index(result, `<meta name="prepended" content="0">`)
	firstIndex := strings.Index(result, `<meta name="first" content="1">`)
	secondIndex := strings.Index(result, `<meta name="second" content="2">`)

	assert.True(t, headIndex < firstIndex, "Prepended item should come before pushed items")
	assert.True(t, firstIndex < secondIndex, "First pushed item should come before second")

	// Check scripts are in correct order
	script1Index := strings.Index(result, `<script src="script1.js"></script>`)
	script2Index := strings.Index(result, `<script src="script2.js"></script>`)
	inlineIndex := strings.Index(result, `<script>console.log('inline script');</script>`)

	assert.True(t, script1Index < script2Index, "Scripts should be in push order")
	assert.True(t, script2Index < inlineIndex, "Inline script should come last")

	// Test empty stacks
	emptyResult, err := engine.Render("empty-stack", nil)
	require.NoError(t, err)
	assert.Contains(t, emptyResult, "<h1>Empty Stacks</h1>")
	assert.Contains(t, emptyResult, "<head>")
	assert.Contains(t, emptyResult, "</head>")
}

// TestBladeEngine_DirectiveEdgeCases tests edge cases in directive handling
func TestBladeEngine_DirectiveEdgeCases(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name        string
		template    string
		data        map[string]interface{}
		expected    []string
		notExpected []string
	}{
		{
			name:     "Nested if statements",
			template: `@if(.Outer)@if(.Inner)Both true@else Inner false @endif@else Outer false @endif`,
			data: map[string]interface{}{
				"Outer": true,
				"Inner": false,
			},
			expected:    []string{"Inner false"},
			notExpected: []string{"Both true", "Outer false"},
		},
		{
			name:     "Complex unless conditions",
			template: `@unless(.Hidden)@unless(.Disabled)Visible and enabled@endunless@endunless`,
			data: map[string]interface{}{
				"Hidden":   false,
				"Disabled": false,
			},
			expected: []string{"Visible and enabled"},
		},
		{
			name:     "Isset and empty checks",
			template: `@isset(.Value)Value is set: {{ .Value }}@endisset @empty(.EmptyValue)Empty value@endempty`,
			data: map[string]interface{}{
				"Value":      "test",
				"EmptyValue": "",
			},
			expected: []string{"Value is set: test", "Empty value"},
		},
		{
			name: "Switch statement with multiple cases",
			template: `@switch(.Status)
				@case('active')
					Status is active
					@break
				@case('inactive')
					Status is inactive
					@break
				@case('pending')
					Status is pending
					@break
				@default
					Unknown status
			@endswitch`,
			data: map[string]interface{}{
				"Status": "pending",
			},
			expected:    []string{"Status is pending"},
			notExpected: []string{"Status is active", "Status is inactive", "Unknown status"},
		},
		{
			name: "For loop with complex conditions",
			template: `@for($i = 0; $i < .Count; $i++)
				@if($i % 2 == 0)
					Even: {{ $i }}
				@else
					Odd: {{ $i }}
				@endif
			@endfor`,
			data: map[string]interface{}{
				"Count": 5,
			},
			expected: []string{"Even: 0", "Odd: 1", "Even: 2", "Odd: 3", "Even: 4"},
		},
		{
			name: "While loop with condition",
			template: `@while(.Counter < 3)
				Counter: {{ .Counter }}
				@php(.Counter++)
			@endwhile`,
			data: map[string]interface{}{
				"Counter": 0,
			},
			expected: []string{"Counter: 0", "Counter: 1", "Counter: 2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "directive_edge_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			for _, expected := range tt.expected {
				assert.Contains(t, result, expected)
			}

			for _, notExpected := range tt.notExpected {
				assert.NotContains(t, result, notExpected)
			}
		})
	}
}

// TestBladeEngine_WhitespaceHandling tests whitespace handling edge cases
func TestBladeEngine_WhitespaceHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		verify   func(t *testing.T, result string)
	}{
		{
			name: "Preserve important whitespace",
			template: `<pre>
Line 1
    Indented line
        Double indented
Line 4
</pre>`,
			data: map[string]interface{}{},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "Line 1\n    Indented line\n        Double indented\nLine 4")
			},
		},
		{
			name: "Directives with whitespace",
			template: `@if(.Show)
    <div>
        Content with proper indentation
    </div>
@endif`,
			data: map[string]interface{}{"Show": true},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "<div>")
				assert.Contains(t, result, "Content with proper indentation")
			},
		},
		{
			name:     "Mixed content with variables",
			template: `<p>Start {{ .Value }} middle {{ .Other }} end</p>`,
			data: map[string]interface{}{
				"Value": "FIRST",
				"Other": "SECOND",
			},
			verify: func(t *testing.T, result string) {
				assert.Contains(t, result, "Start FIRST middle SECOND end")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "whitespace_" + strings.ReplaceAll(tt.name, " ", "_")
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			tt.verify(t, result)
		})
	}
}
