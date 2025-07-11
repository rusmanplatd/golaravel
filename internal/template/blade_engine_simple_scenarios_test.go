package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_BasicScenarios tests basic functionality that should work
func TestBladeEngine_BasicScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected []string
	}{
		{
			name:     "Simple variable output",
			template: `<h1>{{ .Title }}</h1>`,
			data: map[string]interface{}{
				"Title": "Hello World",
			},
			expected: []string{"<h1>Hello World</h1>"},
		},
		{
			name:     "Multiple variables",
			template: `<div>{{ .Name }} - {{ .Age }}</div>`,
			data: map[string]interface{}{
				"Name": "John",
				"Age":  30,
			},
			expected: []string{"John", "30"},
		},
		{
			name:     "Simple if condition",
			template: `@if(.Show)<div>Visible</div>@endif`,
			data: map[string]interface{}{
				"Show": true,
			},
			expected: []string{"<div>Visible</div>"},
		},
		{
			name:     "If condition false",
			template: `@if(.Show)<div>Visible</div>@endif`,
			data: map[string]interface{}{
				"Show": false,
			},
			expected: []string{},
		},
		{
			name:     "If-else condition",
			template: `@if(.Show)<div>Visible</div>@else<div>Hidden</div>@endif`,
			data: map[string]interface{}{
				"Show": false,
			},
			expected: []string{"<div>Hidden</div>"},
		},
		{
			name:     "Simple loop",
			template: `@foreach(.Items as $item)<li>{{ $item }}</li>@endforeach`,
			data: map[string]interface{}{
				"Items": []interface{}{"A", "B", "C"},
			},
			expected: []string{"<li>A</li>", "<li>B</li>", "<li>C</li>"},
		},
		{
			name:     "Loop with objects",
			template: `@foreach(.Users as $user)<div>{{ $user.Name }}</div>@endforeach`,
			data: map[string]interface{}{
				"Users": []interface{}{
					map[string]interface{}{"Name": "Alice"},
					map[string]interface{}{"Name": "Bob"},
				},
			},
			expected: []string{"<div>Alice</div>", "<div>Bob</div>"},
		},
		{
			name:     "Nested data access",
			template: `<p>{{ .User.Profile.Name }}</p>`,
			data: map[string]interface{}{
				"User": map[string]interface{}{
					"Profile": map[string]interface{}{
						"Name": "John Doe",
					},
				},
			},
			expected: []string{"<p>John Doe</p>"},
		},
		{
			name:     "HTML content (should be escaped)",
			template: `<div>{{ .Content }}</div>`,
			data: map[string]interface{}{
				"Content": "<script>alert('xss')</script>",
			},
			expected: []string{"&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;"},
		},
		{
			name:     "Mixed content",
			template: `<div class="container"><h1>{{ .Title }}</h1><p>{{ .Description }}</p></div>`,
			data: map[string]interface{}{
				"Title":       "Welcome",
				"Description": "This is a test page",
			},
			expected: []string{"Welcome", "This is a test page", "container"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templateName := "basic_" + tt.name
			require.NoError(t, engine.AddTemplate(templateName, tt.template))

			result, err := engine.Render(templateName, tt.data)
			require.NoError(t, err)

			for _, expected := range tt.expected {
				assert.Contains(t, result, expected, "Expected content not found in result: %s", result)
			}
		})
	}
}

// TestBladeEngine_TemplateInheritanceBasic tests basic template inheritance
func TestBladeEngine_TemplateInheritanceBasic(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Simple base template
	baseTemplate := `<html>
<head><title>@yield('title', 'Default Title')</title></head>
<body>@yield('content')</body>
</html>`

	// Child template
	childTemplate := `@extends('base')
@section('title', 'Child Title')
@section('content')
<h1>Child Content</h1>
@endsection`

	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("child", childTemplate))

	result, err := engine.Render("child", nil)
	require.NoError(t, err)

	assert.Contains(t, result, "<title>Child Title</title>")
	assert.Contains(t, result, "<h1>Child Content</h1>")
}

// TestBladeEngine_ComponentsBasic tests basic component functionality
func TestBladeEngine_ComponentsBasic(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Simple component
	alertComponent := `<div class="alert">{{ .Slot }}</div>`

	// Template using component
	mainTemplate := `<x-alert>This is an alert</x-alert>`

	require.NoError(t, engine.AddTemplate("components.alert", alertComponent))
	require.NoError(t, engine.AddTemplate("main", mainTemplate))

	result, err := engine.Render("main", nil)
	require.NoError(t, err)

	assert.Contains(t, result, `<div class="alert">This is an alert</div>`)
}

// TestBladeEngine_StacksBasic tests basic stack functionality
func TestBladeEngine_StacksBasic(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base template with stack
	baseTemplate := `<html>
<head>@stack('scripts')</head>
<body>@yield('content')</body>
</html>`

	// Child template with push
	childTemplate := `@extends('base')
@push('scripts')
<script src="app.js"></script>
@endpush
@section('content')
<h1>Content</h1>
@endsection`

	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("child", childTemplate))

	result, err := engine.Render("child", nil)
	require.NoError(t, err)

	assert.Contains(t, result, `<script src="app.js"></script>`)
	assert.Contains(t, result, `<h1>Content</h1>`)
}

// TestBladeEngine_ErrorHandlingBasic tests basic error handling
func TestBladeEngine_ErrorHandlingBasic(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test rendering non-existent template
	_, err := engine.Render("nonexistent", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	// Test with nil data (should not error)
	simpleTemplate := `<h1>{{ .Title }}</h1>`
	require.NoError(t, engine.AddTemplate("simple", simpleTemplate))

	result, err := engine.Render("simple", nil)
	require.NoError(t, err)
	assert.Contains(t, result, "<h1></h1>") // Empty title should render as empty
}

// TestBladeEngine_RealWorldForm tests a realistic form scenario
func TestBladeEngine_RealWorldForm(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Form template
	formTemplate := `<form method="POST" action="/submit">
<div class="form-group">
    <label for="name">Name:</label>
    <input type="text" id="name" name="name" value="{{ .Name }}" required>
</div>
<div class="form-group">
    <label for="email">Email:</label>
    <input type="email" id="email" name="email" value="{{ .Email }}" required>
</div>
<div class="form-group">
    <label for="message">Message:</label>
    <textarea id="message" name="message" required>{{ .Message }}</textarea>
</div>
<button type="submit">Submit</button>
</form>`

	require.NoError(t, engine.AddTemplate("form", formTemplate))

	data := map[string]interface{}{
		"Name":    "John Doe",
		"Email":   "john@example.com",
		"Message": "Hello world!",
	}

	result, err := engine.Render("form", data)
	require.NoError(t, err)

	assert.Contains(t, result, `value="John Doe"`)
	assert.Contains(t, result, `value="john@example.com"`)
	assert.Contains(t, result, `Hello world!`)
	assert.Contains(t, result, `method="POST"`)
	assert.Contains(t, result, `action="/submit"`)
}

// TestBladeEngine_RealWorldList tests a realistic list scenario
func TestBladeEngine_RealWorldList(t *testing.T) {
	engine, _ := createTestEngine(t)

	// List template
	listTemplate := `<div class="user-list">
<h2>Users ({{ .Users | len }})</h2>
<ul>
@foreach(.Users as $user)
    <li class="user-item">
        <strong>{{ $user.Name }}</strong> - {{ $user.Email }}
        @if($user.Active)
            <span class="badge active">Active</span>
        @else
            <span class="badge inactive">Inactive</span>
        @endif
    </li>
@endforeach
</ul>
</div>`

	require.NoError(t, engine.AddTemplate("list", listTemplate))

	data := map[string]interface{}{
		"Users": []interface{}{
			map[string]interface{}{
				"Name":   "Alice",
				"Email":  "alice@example.com",
				"Active": true,
			},
			map[string]interface{}{
				"Name":   "Bob",
				"Email":  "bob@example.com",
				"Active": false,
			},
			map[string]interface{}{
				"Name":   "Charlie",
				"Email":  "charlie@example.com",
				"Active": true,
			},
		},
	}

	result, err := engine.Render("list", data)
	require.NoError(t, err)

	assert.Contains(t, result, "Users (3)")
	assert.Contains(t, result, "Alice")
	assert.Contains(t, result, "alice@example.com")
	assert.Contains(t, result, "badge active")
	assert.Contains(t, result, "Bob")
	assert.Contains(t, result, "badge inactive")
	assert.Contains(t, result, "Charlie")
}

// TestBladeEngine_RealWorldDashboard tests a realistic dashboard scenario
func TestBladeEngine_RealWorldDashboard(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Dashboard template
	dashboardTemplate := `<div class="dashboard">
<header>
    <h1>Welcome, {{ .User.Name }}!</h1>
    <p>Last login: {{ .User.LastLogin }}</p>
</header>

<div class="stats">
    <div class="stat-card">
        <h3>{{ .Stats.Orders }}</h3>
        <p>Total Orders</p>
    </div>
    <div class="stat-card">
        <h3>${{ .Stats.Revenue }}</h3>
        <p>Revenue</p>
    </div>
    <div class="stat-card">
        <h3>{{ .Stats.Customers }}</h3>
        <p>Customers</p>
    </div>
</div>

<div class="recent-orders">
    <h2>Recent Orders</h2>
    @if(.Orders)
        <table>
            <thead>
                <tr>
                    <th>Order ID</th>
                    <th>Customer</th>
                    <th>Amount</th>
                    <th>Status</th>
                </tr>
            </thead>
            <tbody>
                @foreach(.Orders as $order)
                    <tr>
                        <td>#{{ $order.ID }}</td>
                        <td>{{ $order.Customer }}</td>
                        <td>${{ $order.Amount }}</td>
                        <td class="status-{{ $order.Status }}">{{ $order.Status }}</td>
                    </tr>
                @endforeach
            </tbody>
        </table>
    @else
        <p>No recent orders</p>
    @endif
</div>
</div>`

	require.NoError(t, engine.AddTemplate("dashboard", dashboardTemplate))

	data := map[string]interface{}{
		"User": map[string]interface{}{
			"Name":      "John Admin",
			"LastLogin": "2024-01-15 10:30:00",
		},
		"Stats": map[string]interface{}{
			"Orders":    156,
			"Revenue":   "12,450.00",
			"Customers": 89,
		},
		"Orders": []interface{}{
			map[string]interface{}{
				"ID":       "ORD001",
				"Customer": "Alice Johnson",
				"Amount":   "299.99",
				"Status":   "completed",
			},
			map[string]interface{}{
				"ID":       "ORD002",
				"Customer": "Bob Smith",
				"Amount":   "149.50",
				"Status":   "pending",
			},
		},
	}

	result, err := engine.Render("dashboard", data)
	require.NoError(t, err)

	assert.Contains(t, result, "Welcome, John Admin!")
	assert.Contains(t, result, "Last login: 2024-01-15 10:30:00")
	assert.Contains(t, result, "<h3>156</h3>")
	assert.Contains(t, result, "<h3>$12,450.00</h3>")
	assert.Contains(t, result, "<h3>89</h3>")
	assert.Contains(t, result, "#ORD001")
	assert.Contains(t, result, "Alice Johnson")
	assert.Contains(t, result, "$299.99")
	assert.Contains(t, result, "status-completed")
	assert.Contains(t, result, "status-pending")
}
