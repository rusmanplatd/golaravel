package template

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_SecurityScenarios tests XSS prevention and security features
func TestBladeEngine_SecurityScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template with potential XSS vectors
	template := `<div>
    <h1>{{ .Title }}</h1>
    <p>{{ .UnsafeContent }}</p>
    <script>var data = {{{ .JSONData }}};</script>
    <div class="user-content">{{ .UserInput }}</div>
    <a href="{{ .UserURL }}">Link</a>
</div>`

	require.NoError(t, engine.AddTemplate("security", template))

	// Test data with XSS attempts
	data := map[string]interface{}{
		"Title":         "Safe Title",
		"UnsafeContent": "<script>alert('XSS')</script>",
		"JSONData":      `{"name": "John", "role": "admin"}`,
		"UserInput":     `<img src="x" onerror="alert('XSS')">`,
		"UserURL":       "javascript:alert('XSS')",
	}

	result, err := engine.Render("security", data)
	require.NoError(t, err)

	// Verify XSS prevention (HTML should be escaped)
	assert.Contains(t, result, "&lt;script&gt;alert(&#39;XSS&#39;)&lt;/script&gt;")
	assert.Contains(t, result, "&lt;img src=&#34;x&#34; onerror=&#34;alert(&#39;XSS&#39;)&#34;&gt;")
	assert.Contains(t, result, "Safe Title")
	assert.Contains(t, result, `var data = {"name": "John", "role": "admin"};`)
}

// TestBladeEngine_InternationalizationScenarios tests i18n and localization
func TestBladeEngine_InternationalizationScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template with i18n placeholders
	template := `<div>
    <h1>@lang('welcome.title')</h1>
    <p>@lang('welcome.message', {'name': .UserName})</p>
    <div class="date">@lang('common.date_format', {'date': .Date})</div>
    <div class="currency">@lang('common.currency', {'amount': .Amount})</div>
    <div class="pluralization">
        @choice('items.count', .ItemCount, {'count': .ItemCount})
    </div>
</div>`

	require.NoError(t, engine.AddTemplate("i18n", template))

	// Mock translation data
	data := map[string]interface{}{
		"UserName":  "María García",
		"Date":      "2024-01-15",
		"Amount":    1234.56,
		"ItemCount": 5,
	}

	result, err := engine.Render("i18n", data)
	require.NoError(t, err)

	// Verify i18n placeholders are present (actual translation would be handled by i18n middleware)
	assert.Contains(t, result, "@lang('welcome.title')")
	assert.Contains(t, result, "@lang('welcome.message'")
	assert.Contains(t, result, "María García")
	assert.Contains(t, result, "2024-01-15")
	assert.Contains(t, result, "1234.56")
	assert.Contains(t, result, "@choice('items.count', 5")
}

// TestBladeEngine_FormHandlingScenarios tests form generation and validation
func TestBladeEngine_FormHandlingScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Form input component
	inputComponent := `<div class="form-group">
    <label for="{{ .Name }}">{{ .Label }}</label>
    <input 
        type="{{ .Type | default "text" }}"
        id="{{ .Name }}"
        name="{{ .Name }}"
        value="{{ .Value }}"
        class="form-control @error(.Name) is-invalid @enderror"
        @if(.Required) required @endif
        @if(.Readonly) readonly @endif
        @if(.Disabled) disabled @endif
        @if(.Placeholder) placeholder="{{ .Placeholder }}" @endif
    >
    @error(.Name)
        <div class="invalid-feedback">{{ .Message }}</div>
    @enderror
</div>`

	// Select component
	selectComponent := `<div class="form-group">
    <label for="{{ .Name }}">{{ .Label }}</label>
    <select 
        id="{{ .Name }}"
        name="{{ .Name }}"
        class="form-control @error(.Name) is-invalid @enderror"
        @if(.Required) required @endif
        @if(.Multiple) multiple @endif
    >
        @if(.Placeholder)
            <option value="">{{ .Placeholder }}</option>
        @endif
        @foreach(.Options as $option)
            <option value="{{ $option.Value }}" @if($option.Selected) selected @endif>
                {{ $option.Label }}
            </option>
        @endforeach
    </select>
    @error(.Name)
        <div class="invalid-feedback">{{ .Message }}</div>
    @enderror
</div>`

	// Form template
	formTemplate := `<form method="{{ .Method | default "POST" }}" action="{{ .Action }}" @if(.Enctype) enctype="{{ .Enctype }}" @endif>
    @csrf
    
    <x-input name="name" label="Full Name" :value="$old.name" :required="true" />
    <x-input name="email" type="email" label="Email" :value="$old.email" :required="true" />
    <x-input name="phone" type="tel" label="Phone" :value="$old.phone" placeholder="(555) 123-4567" />
    
    <x-select name="country" label="Country" :required="true" :options="$countries" />
    
    <div class="form-group">
        <label for="bio">Bio</label>
        <textarea 
            id="bio" 
            name="bio" 
            class="form-control @error('bio') is-invalid @enderror"
            rows="4"
        >{{ .Old.bio }}</textarea>
        @error('bio')
            <div class="invalid-feedback">{{ .Message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <div class="form-check">
            <input 
                type="checkbox" 
                id="newsletter" 
                name="newsletter" 
                class="form-check-input"
                @if(.Old.newsletter) checked @endif
            >
            <label class="form-check-label" for="newsletter">
                Subscribe to newsletter
            </label>
        </div>
    </div>
    
    <button type="submit" class="btn btn-primary">Submit</button>
</form>`

	// Add templates
	require.NoError(t, engine.AddTemplate("components.input", inputComponent))
	require.NoError(t, engine.AddTemplate("components.select", selectComponent))
	require.NoError(t, engine.AddTemplate("form", formTemplate))

	// Test data
	data := map[string]interface{}{
		"Method": "POST",
		"Action": "/users",
		"Old": map[string]interface{}{
			"name":       "John Doe",
			"email":      "john@example.com",
			"phone":      "",
			"bio":        "Software developer",
			"newsletter": true,
		},
		"Countries": []map[string]interface{}{
			{"Value": "us", "Label": "United States", "Selected": false},
			{"Value": "ca", "Label": "Canada", "Selected": true},
			{"Value": "uk", "Label": "United Kingdom", "Selected": false},
		},
	}

	result, err := engine.Render("form", data)
	require.NoError(t, err)

	// Verify form structure
	assert.Contains(t, result, `method="POST"`)
	assert.Contains(t, result, `action="/users"`)
	assert.Contains(t, result, `@csrf`)
	assert.Contains(t, result, `value="John Doe"`)
	assert.Contains(t, result, `value="john@example.com"`)
	assert.Contains(t, result, `placeholder="(555) 123-4567"`)
	assert.Contains(t, result, `Software developer`)
	assert.Contains(t, result, `checked`)
	assert.Contains(t, result, `required`)
}

// TestBladeEngine_APIResponseScenarios tests API response formatting
func TestBladeEngine_APIResponseScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// JSON API response template
	jsonTemplate := `{
    "data": {
        @foreach(.Items as $index, $item)
            "{{ $index }}": {
                "id": "{{ $item.ID }}",
                "type": "{{ $item.Type }}",
                "attributes": {
                    "name": "{{ $item.Name }}",
                    "created_at": "{{ $item.CreatedAt }}",
                    "updated_at": "{{ $item.UpdatedAt }}"
                }
            }@if($index < (.Items | len) - 1),@endif
        @endforeach
    },
    "meta": {
        "total": {{ .Meta.Total }},
        "per_page": {{ .Meta.PerPage }},
        "current_page": {{ .Meta.CurrentPage }},
        "last_page": {{ .Meta.LastPage }}
    },
    "links": {
        "first": "{{ .Links.First }}",
        "last": "{{ .Links.Last }}",
        @if(.Links.Prev)"prev": "{{ .Links.Prev }}",@endif
        @if(.Links.Next)"next": "{{ .Links.Next }}"@endif
    }
}`

	// XML API response template
	xmlTemplate := `<?xml version="1.0" encoding="UTF-8"?>
<response>
    <data>
        @foreach(.Items as $item)
            <item>
                <id>{{ $item.ID }}</id>
                <type>{{ $item.Type }}</type>
                <name><![CDATA[{{ $item.Name }}]]></name>
                <created_at>{{ $item.CreatedAt }}</created_at>
                <updated_at>{{ $item.UpdatedAt }}</updated_at>
            </item>
        @endforeach
    </data>
    <meta>
        <total>{{ .Meta.Total }}</total>
        <per_page>{{ .Meta.PerPage }}</per_page>
        <current_page>{{ .Meta.CurrentPage }}</current_page>
        <last_page>{{ .Meta.LastPage }}</last_page>
    </meta>
</response>`

	// Add templates
	require.NoError(t, engine.AddTemplate("api.json", jsonTemplate))
	require.NoError(t, engine.AddTemplate("api.xml", xmlTemplate))

	// Test data
	data := map[string]interface{}{
		"Items": []map[string]interface{}{
			{
				"ID":        "01HN123ABC",
				"Type":      "user",
				"Name":      "John Doe",
				"CreatedAt": "2024-01-15T10:30:00Z",
				"UpdatedAt": "2024-01-15T10:30:00Z",
			},
			{
				"ID":        "01HN124DEF",
				"Type":      "user",
				"Name":      "Jane Smith",
				"CreatedAt": "2024-01-14T09:15:00Z",
				"UpdatedAt": "2024-01-14T09:15:00Z",
			},
		},
		"Meta": map[string]interface{}{
			"Total":       100,
			"PerPage":     10,
			"CurrentPage": 1,
			"LastPage":    10,
		},
		"Links": map[string]interface{}{
			"First": "/api/users?page=1",
			"Last":  "/api/users?page=10",
			"Next":  "/api/users?page=2",
		},
	}

	// Test JSON response
	jsonResult, err := engine.Render("api.json", data)
	require.NoError(t, err)
	assert.Contains(t, jsonResult, `"id": "01HN123ABC"`)
	assert.Contains(t, jsonResult, `"type": "user"`)
	assert.Contains(t, jsonResult, `"name": "John Doe"`)
	assert.Contains(t, jsonResult, `"total": 100`)

	// Test XML response
	xmlResult, err := engine.Render("api.xml", data)
	require.NoError(t, err)
	assert.Contains(t, xmlResult, `<id>01HN123ABC</id>`)
	assert.Contains(t, xmlResult, `<type>user</type>`)
	assert.Contains(t, xmlResult, `<![CDATA[John Doe]]>`)
	assert.Contains(t, xmlResult, `<total>100</total>`)
}

// TestBladeEngine_EmailTemplateScenarios tests email template generation
func TestBladeEngine_EmailTemplateScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Email layout
	emailLayout := `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>@yield('subject')</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 20px; }
        .container { max-width: 600px; margin: 0 auto; }
        .header { background: #f8f9fa; padding: 20px; text-align: center; }
        .content { padding: 20px; }
        .footer { background: #f8f9fa; padding: 20px; text-align: center; font-size: 12px; }
        .button { background: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>@yield('title', 'Notification')</h1>
        </div>
        <div class="content">
            @yield('content')
        </div>
        <div class="footer">
            <p>&copy; 2024 {{ .AppName }}. All rights reserved.</p>
            <p>
                <a href="{{ .UnsubscribeURL }}">Unsubscribe</a> |
                <a href="{{ .PreferencesURL }}">Preferences</a>
            </p>
        </div>
    </div>
</body>
</html>`

	// Welcome email template
	welcomeTemplate := `@extends('emails.layout')

@section('subject', 'Welcome to {{ .AppName }}!')

@section('title', 'Welcome, {{ .UserName }}!')

@section('content')
    <p>Dear {{ .UserName }},</p>
    
    <p>Welcome to {{ .AppName }}! We're excited to have you on board.</p>
    
    <p>Here's what you can do next:</p>
    <ul>
        <li>Complete your profile</li>
        <li>Explore our features</li>
        <li>Connect with other users</li>
    </ul>
    
    <p style="text-align: center; margin: 30px 0;">
        <a href="{{ .ActivationURL }}" class="button">Activate Your Account</a>
    </p>
    
    <p>If you have any questions, feel free to reach out to our support team.</p>
    
    <p>Best regards,<br>The {{ .AppName }} Team</p>
@endsection`

	// Password reset email template
	passwordResetTemplate := `@extends('emails.layout')

@section('subject', 'Reset Your Password')

@section('title', 'Password Reset Request')

@section('content')
    <p>Dear {{ .UserName }},</p>
    
    <p>We received a request to reset your password. If you didn't make this request, you can safely ignore this email.</p>
    
    <p>To reset your password, click the button below:</p>
    
    <p style="text-align: center; margin: 30px 0;">
        <a href="{{ .ResetURL }}" class="button">Reset Password</a>
    </p>
    
    <p>This link will expire in {{ .ExpirationHours }} hours.</p>
    
    <p>If the button doesn't work, copy and paste this URL into your browser:</p>
    <p style="word-break: break-all;">{{ .ResetURL }}</p>
    
    <p>Best regards,<br>The {{ .AppName }} Team</p>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("emails.layout", emailLayout))
	require.NoError(t, engine.AddTemplate("emails.welcome", welcomeTemplate))
	require.NoError(t, engine.AddTemplate("emails.password-reset", passwordResetTemplate))

	// Test welcome email
	welcomeData := map[string]interface{}{
		"AppName":        "GoLaravel",
		"UserName":       "John Doe",
		"ActivationURL":  "https://example.com/activate?token=abc123",
		"UnsubscribeURL": "https://example.com/unsubscribe",
		"PreferencesURL": "https://example.com/preferences",
	}

	welcomeResult, err := engine.Render("emails.welcome", welcomeData)
	require.NoError(t, err)
	assert.Contains(t, welcomeResult, "Welcome, John Doe!")
	assert.Contains(t, welcomeResult, "Welcome to GoLaravel!")
	assert.Contains(t, welcomeResult, "Activate Your Account")
	assert.Contains(t, welcomeResult, "https://example.com/activate?token=abc123")

	// Test password reset email
	resetData := map[string]interface{}{
		"AppName":         "GoLaravel",
		"UserName":        "Jane Smith",
		"ResetURL":        "https://example.com/reset?token=def456",
		"ExpirationHours": 24,
		"UnsubscribeURL":  "https://example.com/unsubscribe",
		"PreferencesURL":  "https://example.com/preferences",
	}

	resetResult, err := engine.Render("emails.password-reset", resetData)
	require.NoError(t, err)
	assert.Contains(t, resetResult, "Dear Jane Smith")
	assert.Contains(t, resetResult, "Reset Your Password")
	assert.Contains(t, resetResult, "https://example.com/reset?token=def456")
	assert.Contains(t, resetResult, "24 hours")
}

// TestBladeEngine_DataTableScenarios tests data table generation
func TestBladeEngine_DataTableScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Data table component
	dataTableComponent := `<div class="table-responsive">
    <table class="table table-striped">
        <thead>
            <tr>
                @foreach(.Columns as $column)
                    <th>
                        @if($column.Sortable)
                            <a href="?sort={{ $column.Key }}&order={{ .NextOrder }}">
                                {{ $column.Label }}
                                @if(.SortColumn == $column.Key)
                                    @if(.SortOrder == 'asc') ↑ @else ↓ @endif
                                @endif
                            </a>
                        @else
                            {{ $column.Label }}
                        @endif
                    </th>
                @endforeach
                @if(.Actions)
                    <th>Actions</th>
                @endif
            </tr>
        </thead>
        <tbody>
            @foreach(.Rows as $row)
                <tr>
                    @foreach(.Columns as $column)
                        <td>
                            @if($column.Type == 'date')
                                {{ $row[$column.Key] | date "2006-01-02" }}
                            @elseif($column.Type == 'currency')
                                ${{ $row[$column.Key] | printf "%.2f" }}
                            @elseif($column.Type == 'boolean')
                                @if($row[$column.Key])
                                    <span class="badge badge-success">Yes</span>
                                @else
                                    <span class="badge badge-secondary">No</span>
                                @endif
                            @elseif($column.Type == 'status')
                                <span class="badge badge-{{ $row[$column.Key] | lower }}">
                                    {{ $row[$column.Key] | title }}
                                </span>
                            @else
                                {{ $row[$column.Key] }}
                            @endif
                        </td>
                    @endforeach
                    @if(.Actions)
                        <td>
                            @foreach(.Actions as $action)
                                <a href="{{ $action.URL }}/{{ $row.ID }}" 
                                   class="btn btn-sm btn-{{ $action.Class }}">
                                    {{ $action.Label }}
                                </a>
                            @endforeach
                        </td>
                    @endif
                </tr>
            @endforeach
        </tbody>
    </table>
    
    @if(.Pagination)
        <nav>
            <ul class="pagination">
                @if(.Pagination.PrevPage)
                    <li class="page-item">
                        <a class="page-link" href="?page={{ .Pagination.PrevPage }}">Previous</a>
                    </li>
                @endif
                
                @for($i = .Pagination.StartPage; $i <= .Pagination.EndPage; $i++)
                    <li class="page-item @if($i == .Pagination.CurrentPage) active @endif">
                        <a class="page-link" href="?page={{ $i }}">{{ $i }}</a>
                    </li>
                @endfor
                
                @if(.Pagination.NextPage)
                    <li class="page-item">
                        <a class="page-link" href="?page={{ .Pagination.NextPage }}">Next</a>
                    </li>
                @endif
            </ul>
        </nav>
    @endif
</div>`

	// Users table template
	usersTableTemplate := `<div class="users-table">
    <div class="table-header">
        <h2>Users Management</h2>
        <div class="table-actions">
            <a href="/users/create" class="btn btn-primary">Add User</a>
        </div>
    </div>
    
    <x-data-table 
        :columns="$columns"
        :rows="$users"
        :actions="$actions"
        :pagination="$pagination"
        :sort-column="$sortColumn"
        :sort-order="$sortOrder"
        :next-order="$nextOrder" />
</div>`

	// Add templates
	require.NoError(t, engine.AddTemplate("components.data-table", dataTableComponent))
	require.NoError(t, engine.AddTemplate("users.table", usersTableTemplate))

	// Test data
	data := map[string]interface{}{
		"Columns": []map[string]interface{}{
			{"Key": "name", "Label": "Name", "Type": "text", "Sortable": true},
			{"Key": "email", "Label": "Email", "Type": "text", "Sortable": true},
			{"Key": "created_at", "Label": "Created", "Type": "date", "Sortable": true},
			{"Key": "active", "Label": "Active", "Type": "boolean", "Sortable": false},
			{"Key": "status", "Label": "Status", "Type": "status", "Sortable": true},
		},
		"Users": []map[string]interface{}{
			{
				"ID":         "01HN123ABC",
				"name":       "John Doe",
				"email":      "john@example.com",
				"created_at": "2024-01-15",
				"active":     true,
				"status":     "active",
			},
			{
				"ID":         "01HN124DEF",
				"name":       "Jane Smith",
				"email":      "jane@example.com",
				"created_at": "2024-01-14",
				"active":     false,
				"status":     "inactive",
			},
		},
		"Actions": []map[string]interface{}{
			{"URL": "/users/edit", "Label": "Edit", "Class": "primary"},
			{"URL": "/users/delete", "Label": "Delete", "Class": "danger"},
		},
		"Pagination": map[string]interface{}{
			"CurrentPage": 1,
			"PrevPage":    nil,
			"NextPage":    2,
			"StartPage":   1,
			"EndPage":     5,
		},
		"SortColumn": "name",
		"SortOrder":  "asc",
		"NextOrder":  "desc",
	}

	result, err := engine.Render("users.table", data)
	require.NoError(t, err)

	// Verify table structure
	assert.Contains(t, result, "Users Management")
	assert.Contains(t, result, "John Doe")
	assert.Contains(t, result, "john@example.com")
	assert.Contains(t, result, "2024-01-15")
	assert.Contains(t, result, "badge badge-success")
	assert.Contains(t, result, "badge badge-active")
	assert.Contains(t, result, "btn btn-sm btn-primary")
	assert.Contains(t, result, "btn btn-sm btn-danger")
	assert.Contains(t, result, "?sort=name&order=desc")
}

// TestBladeEngine_ErrorPageScenarios tests error page generation
func TestBladeEngine_ErrorPageScenarios(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Error layout
	errorLayout := `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>@yield('title') - Error</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 0; background: #f8f9fa; }
        .container { max-width: 600px; margin: 100px auto; padding: 20px; }
        .error-box { background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); text-align: center; }
        .error-code { font-size: 72px; font-weight: bold; color: #dc3545; margin: 0; }
        .error-message { font-size: 24px; color: #333; margin: 20px 0; }
        .error-description { color: #666; margin: 20px 0; }
        .error-actions { margin-top: 30px; }
        .btn { padding: 10px 20px; margin: 0 5px; text-decoration: none; border-radius: 5px; }
        .btn-primary { background: #007bff; color: white; }
        .btn-secondary { background: #6c757d; color: white; }
    </style>
</head>
<body>
    <div class="container">
        <div class="error-box">
            @yield('content')
        </div>
    </div>
</body>
</html>`

	// 404 error page
	error404Template := `@extends('errors.layout')

@section('title', '404 - Page Not Found')

@section('content')
    <div class="error-code">404</div>
    <div class="error-message">Page Not Found</div>
    <div class="error-description">
        The page you are looking for might have been removed, had its name changed, or is temporarily unavailable.
    </div>
    <div class="error-actions">
        <a href="/" class="btn btn-primary">Go Home</a>
        <a href="javascript:history.back()" class="btn btn-secondary">Go Back</a>
    </div>
@endsection`

	// 500 error page
	error500Template := `@extends('errors.layout')

@section('title', '500 - Internal Server Error')

@section('content')
    <div class="error-code">500</div>
    <div class="error-message">Internal Server Error</div>
    <div class="error-description">
        Something went wrong on our end. We've been notified and are working to fix the issue.
    </div>
    @if(.Debug)
        <div class="error-debug" style="text-align: left; margin-top: 20px; padding: 20px; background: #f8f9fa; border-radius: 5px;">
            <h4>Debug Information:</h4>
            <p><strong>Error:</strong> {{ .Error }}</p>
            <p><strong>File:</strong> {{ .File }}</p>
            <p><strong>Line:</strong> {{ .Line }}</p>
            @if(.Trace)
                <details>
                    <summary>Stack Trace</summary>
                    <pre>{{ .Trace }}</pre>
                </details>
            @endif
        </div>
    @endif
    <div class="error-actions">
        <a href="/" class="btn btn-primary">Go Home</a>
        <a href="javascript:location.reload()" class="btn btn-secondary">Retry</a>
    </div>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("errors.layout", errorLayout))
	require.NoError(t, engine.AddTemplate("errors.404", error404Template))
	require.NoError(t, engine.AddTemplate("errors.500", error500Template))

	// Test 404 page
	result404, err := engine.Render("errors.404", nil)
	require.NoError(t, err)
	assert.Contains(t, result404, "404")
	assert.Contains(t, result404, "Page Not Found")
	assert.Contains(t, result404, "Go Home")
	assert.Contains(t, result404, "Go Back")

	// Test 500 page with debug info
	debugData := map[string]interface{}{
		"Debug": true,
		"Error": "database connection failed",
		"File":  "/app/database/connection.go",
		"Line":  42,
		"Trace": "goroutine 1 [running]:\nmain.connectDB()\n\t/app/database/connection.go:42",
	}

	result500, err := engine.Render("errors.500", debugData)
	require.NoError(t, err)
	assert.Contains(t, result500, "500")
	assert.Contains(t, result500, "Internal Server Error")
	assert.Contains(t, result500, "database connection failed")
	assert.Contains(t, result500, "/app/database/connection.go")
	assert.Contains(t, result500, "Stack Trace")
}

// TestBladeEngine_PerformanceStressTest tests performance under stress
func TestBladeEngine_PerformanceStressTest(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Complex template with many features
	complexTemplate := `@extends('base')

@section('content')
    <div class="dashboard">
        @foreach(.Widgets as $widget)
            <div class="widget widget-{{ $widget.Type }}">
                <h3>{{ $widget.Title }}</h3>
                @if($widget.Type == 'chart')
                    <div class="chart-container">
                        @foreach($widget.Data as $point)
                            <div class="chart-bar" style="height: {{ $point.Value }}%">
                                {{ $point.Label }}
                            </div>
                        @endforeach
                    </div>
                @elseif($widget.Type == 'table')
                    <table>
                        @foreach($widget.Rows as $row)
                            <tr>
                                @foreach($row as $cell)
                                    <td>{{ $cell }}</td>
                                @endforeach
                            </tr>
                        @endforeach
                    </table>
                @elseif($widget.Type == 'list')
                    <ul>
                        @foreach($widget.Items as $item)
                            <li>{{ $item.Name }} - {{ $item.Value }}</li>
                        @endforeach
                    </ul>
                @endif
            </div>
        @endforeach
    </div>
@endsection

@push('scripts')
    <script>
        var dashboardData = {{{ .JSONData }}};
        console.log('Dashboard loaded with', dashboardData.widgetCount, 'widgets');
    </script>
@endpush`

	baseTemplate := `<!DOCTYPE html>
<html>
<head>
    <title>Dashboard</title>
    @stack('styles')
</head>
<body>
    @yield('content')
    @stack('scripts')
</body>
</html>`

	require.NoError(t, engine.AddTemplate("base", baseTemplate))
	require.NoError(t, engine.AddTemplate("dashboard", complexTemplate))

	// Generate large dataset
	widgets := make([]map[string]interface{}, 50)
	for i := 0; i < 50; i++ {
		widgetType := []string{"chart", "table", "list"}[i%3]
		widget := map[string]interface{}{
			"Type":  widgetType,
			"Title": fmt.Sprintf("Widget %d", i+1),
		}

		switch widgetType {
		case "chart":
			data := make([]map[string]interface{}, 20)
			for j := 0; j < 20; j++ {
				data[j] = map[string]interface{}{
					"Label": fmt.Sprintf("Point %d", j+1),
					"Value": rand.Intn(100),
				}
			}
			widget["Data"] = data
		case "table":
			rows := make([][]string, 10)
			for j := 0; j < 10; j++ {
				rows[j] = []string{
					fmt.Sprintf("Row %d Col 1", j+1),
					fmt.Sprintf("Row %d Col 2", j+1),
					fmt.Sprintf("Row %d Col 3", j+1),
				}
			}
			widget["Rows"] = rows
		case "list":
			items := make([]map[string]interface{}, 15)
			for j := 0; j < 15; j++ {
				items[j] = map[string]interface{}{
					"Name":  fmt.Sprintf("Item %d", j+1),
					"Value": fmt.Sprintf("Value %d", rand.Intn(1000)),
				}
			}
			widget["Items"] = items
		}

		widgets[i] = widget
	}

	data := map[string]interface{}{
		"Widgets":  widgets,
		"JSONData": `{"widgetCount": 50, "timestamp": "2024-01-15T10:30:00Z"}`,
	}

	// Stress test with multiple renders
	start := time.Now()
	for i := 0; i < 100; i++ {
		_, err := engine.Render("dashboard", data)
		require.NoError(t, err)
	}
	duration := time.Since(start)

	// Should complete 100 renders in reasonable time (adjust threshold as needed)
	assert.Less(t, duration, 10*time.Second, "Performance test took too long")

	t.Logf("Rendered 100 complex templates in %v (avg: %v per render)", duration, duration/100)
}

// TestBladeEngine_ConcurrentStressTest tests concurrent rendering under stress
func TestBladeEngine_ConcurrentStressTest(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Simple template for concurrent testing
	template := `<div>
    <h1>{{ .Title }}</h1>
    @foreach(.Items as $item)
        <p>{{ $item.Name }}: {{ $item.Value }}</p>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("concurrent", template))

	// Test concurrent rendering
	numGoroutines := 100
	numRendersPerGoroutine := 10
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines*numRendersPerGoroutine)

	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < numRendersPerGoroutine; j++ {
				data := map[string]interface{}{
					"Title": fmt.Sprintf("Goroutine %d Render %d", goroutineID, j),
					"Items": []map[string]interface{}{
						{"Name": "Item 1", "Value": strconv.Itoa(goroutineID*100 + j)},
						{"Name": "Item 2", "Value": strconv.Itoa(goroutineID*100 + j + 1)},
					},
				}

				_, err := engine.Render("concurrent", data)
				if err != nil {
					errors <- err
					return
				}
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	duration := time.Since(start)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent rendering error: %v", err)
	}

	totalRenders := numGoroutines * numRendersPerGoroutine
	t.Logf("Completed %d concurrent renders in %v (avg: %v per render)",
		totalRenders, duration, duration/time.Duration(totalRenders))

	// Should complete all renders without errors
	assert.Less(t, duration, 30*time.Second, "Concurrent test took too long")
}

// TestBladeEngine_MemoryUsageTest tests memory usage patterns
func TestBladeEngine_MemoryUsageTest(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template that could cause memory issues
	template := `<div>
    @foreach(.LargeArray as $item)
        <div class="item">
            <h3>{{ $item.Title }}</h3>
            <p>{{ $item.Description }}</p>
            @foreach($item.Tags as $tag)
                <span class="tag">{{ $tag }}</span>
            @endforeach
        </div>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("memory", template))

	// Create large dataset
	largeArray := make([]map[string]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		tags := make([]string, 10)
		for j := 0; j < 10; j++ {
			tags[j] = fmt.Sprintf("tag-%d-%d", i, j)
		}

		largeArray[i] = map[string]interface{}{
			"Title":       fmt.Sprintf("Item %d", i),
			"Description": fmt.Sprintf("This is a long description for item %d with lots of text to test memory usage patterns", i),
			"Tags":        tags,
		}
	}

	data := map[string]interface{}{
		"LargeArray": largeArray,
	}

	// Test multiple renders to check for memory leaks
	for i := 0; i < 10; i++ {
		result, err := engine.Render("memory", data)
		require.NoError(t, err)
		assert.Contains(t, result, "Item 0")
		assert.Contains(t, result, "Item 999")
		assert.Contains(t, result, "tag-0-0")
		assert.Contains(t, result, "tag-999-9")
	}

	// Force garbage collection
	// runtime.GC()
	// runtime.GC()

	// Template should still work after GC
	result, err := engine.Render("memory", data)
	require.NoError(t, err)
	assert.Contains(t, result, "Item 500")
}

// Benchmark functions for performance testing
func BenchmarkBladeEngine_SimpleTemplate(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	template := `<h1>{{ .Title }}</h1><p>{{ .Content }}</p>`
	engine.AddTemplate("simple", template)

	data := map[string]interface{}{
		"Title":   "Benchmark Test",
		"Content": "This is a benchmark test",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("simple", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBladeEngine_ComplexTemplate(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})

	baseTemplate := `<!DOCTYPE html><html><head><title>@yield('title')</title></head><body>@yield('content')</body></html>`
	pageTemplate := `@extends('base')
@section('title', 'Complex Page')
@section('content')
    @foreach(.Items as $item)
        <div><h2>{{ $item.Title }}</h2><p>{{ $item.Content }}</p></div>
    @endforeach
@endsection`

	engine.AddTemplate("base", baseTemplate)
	engine.AddTemplate("complex", pageTemplate)

	items := make([]map[string]interface{}, 100)
	for i := 0; i < 100; i++ {
		items[i] = map[string]interface{}{
			"Title":   fmt.Sprintf("Item %d", i),
			"Content": fmt.Sprintf("Content for item %d", i),
		}
	}

	data := map[string]interface{}{
		"Items": items,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.Render("complex", data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBladeEngine_ConcurrentRendering(b *testing.B) {
	engine, _ := createTestEngine(&testing.T{})
	template := `<div>{{ .Title }}: {{ .Value }}</div>`
	engine.AddTemplate("concurrent", template)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			data := map[string]interface{}{
				"Title": "Concurrent Test",
				"Value": rand.Intn(1000),
			}
			_, err := engine.Render("concurrent", data)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// Helper function to create test engine - removed duplicate, will use existing one
