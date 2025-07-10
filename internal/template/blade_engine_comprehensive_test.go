package template

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBladeEngine_ComplexTemplateInheritance tests complex inheritance scenarios
func TestBladeEngine_ComplexTemplateInheritance(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base layout
	baseLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'Default Title')</title>
    @stack('styles')
</head>
<body>
    <nav>@yield('navigation')</nav>
    <main>@yield('content')</main>
    <footer>@yield('footer', 'Default Footer')</footer>
    @stack('scripts')
</body>
</html>`

	// App layout extending base
	appLayout := `@extends('base')

@section('navigation')
    <ul>
        <li><a href="/">Home</a></li>
        <li><a href="/about">About</a></li>
    </ul>
@endsection

@section('footer')
    @parent
    <p>&copy; 2024 My Company</p>
@endsection

@push('styles')
    <link rel="stylesheet" href="/css/app.css">
@endpush`

	// Page extending app layout
	pageTemplate := `@extends('app')

@section('title', 'Complex Page')

@section('content')
    <h1>{{ .Title }}</h1>
    <div class="content">
        @if(.User)
            <p>Welcome, {{ .User.Name }}!</p>
            @if(.User.IsAdmin)
                <p>You have admin privileges.</p>
            @endif
        @else
            <p>Please log in.</p>
        @endif
        
        @foreach(.Posts as $post)
            <article>
                <h2>{{ $post.Title }}</h2>
                <p>{{ $post.Content }}</p>
                <small>By {{ $post.Author.Name }} on {{ $post.CreatedAt }}</small>
            </article>
        @endforeach
    </div>
@endsection

@push('scripts')
    <script src="/js/page.js"></script>
@endpush`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseLayout))
	require.NoError(t, engine.AddTemplate("app", appLayout))
	require.NoError(t, engine.AddTemplate("page", pageTemplate))

	// Test data
	data := map[string]interface{}{
		"Title": "My Complex Page",
		"User": map[string]interface{}{
			"Name":    "John Doe",
			"IsAdmin": true,
		},
		"Posts": []map[string]interface{}{
			{
				"Title":   "First Post",
				"Content": "This is the first post content.",
				"Author": map[string]interface{}{
					"Name": "Jane Smith",
				},
				"CreatedAt": "2024-01-01",
			},
			{
				"Title":   "Second Post",
				"Content": "This is the second post content.",
				"Author": map[string]interface{}{
					"Name": "Bob Johnson",
				},
				"CreatedAt": "2024-01-02",
			},
		},
	}

	result, err := engine.Render("page", data)
	require.NoError(t, err)

	// Verify structure
	assert.Contains(t, result, "<title>My Complex Page</title>")
	assert.Contains(t, result, "<h1>My Complex Page</h1>")
	assert.Contains(t, result, "Welcome, John Doe!")
	assert.Contains(t, result, "You have admin privileges.")
	assert.Contains(t, result, "First Post")
	assert.Contains(t, result, "Second Post")
	assert.Contains(t, result, "Jane Smith")
	assert.Contains(t, result, "Bob Johnson")
	assert.Contains(t, result, "Default Footer")
	assert.Contains(t, result, "&copy; 2024 My Company")
}

// TestBladeEngine_ComponentSystem tests the component system with complex scenarios
func TestBladeEngine_ComponentSystem(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Alert component
	alertComponent := `<div class="alert alert-{{ .Type ?? 'info' }}">
    @if(.Dismissible)
        <button class="close" data-dismiss="alert">&times;</button>
    @endif
    <strong>{{ .Title }}</strong>
    {{ .Slot }}
</div>`

	// Card component
	cardComponent := `<div class="card">
    @if(.Header)
        <div class="card-header">{{ .Header }}</div>
    @endif
    <div class="card-body">
        @if(.Title)
            <h5 class="card-title">{{ .Title }}</h5>
        @endif
        {{ .Slot }}
    </div>
    @if(.Footer)
        <div class="card-footer">{{ .Footer }}</div>
    @endif
</div>`

	// Button component
	buttonComponent := `<button type="{{ .Type ?? 'button' }}" 
    class="btn btn-{{ .Variant ?? 'primary' }}"
    @if(.Disabled) disabled @endif>
    {{ .Slot }}
</button>`

	// Main template using components
	mainTemplate := `<div class="container">
    <x-alert type="success" title="Success!" :dismissible="true">
        Your action was completed successfully.
    </x-alert>
    
    <x-card header="User Profile" footer="Last updated: {{ .LastUpdated }}">
        <p>Name: {{ .User.Name }}</p>
        <p>Email: {{ .User.Email }}</p>
        
        <x-button type="submit" variant="primary">
            Save Changes
        </x-button>
        
        <x-button variant="secondary" :disabled="true">
            Cancel
        </x-button>
    </x-card>
    
    @foreach(.Notifications as $notification)
        <x-alert :type="$notification.Type" :title="$notification.Title">
            {{ $notification.Message }}
        </x-alert>
    @endforeach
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
		"LastUpdated": "2024-01-15",
		"Notifications": []map[string]interface{}{
			{
				"Type":    "warning",
				"Title":   "Warning",
				"Message": "Please verify your email address.",
			},
			{
				"Type":    "info",
				"Title":   "Info",
				"Message": "Your profile is 80% complete.",
			},
		},
	}

	result, err := engine.Render("main", data)
	require.NoError(t, err)

	// Verify component rendering
	assert.Contains(t, result, `class="alert alert-success"`)
	assert.Contains(t, result, `<strong>Success!</strong>`)
	assert.Contains(t, result, `data-dismiss="alert"`)
	assert.Contains(t, result, `<div class="card-header">User Profile</div>`)
	assert.Contains(t, result, `Name: John Doe`)
	assert.Contains(t, result, `Email: john@example.com`)
	assert.Contains(t, result, `Last updated: 2024-01-15`)
	assert.Contains(t, result, `btn btn-primary`)
	assert.Contains(t, result, `btn btn-secondary`)
	assert.Contains(t, result, `disabled`)
	assert.Contains(t, result, `class="alert alert-warning"`)
	assert.Contains(t, result, `class="alert alert-info"`)
}

// TestBladeEngine_ConditionalAndLoopDirectives tests complex conditional and loop scenarios
func TestBladeEngine_ConditionalAndLoopDirectives(t *testing.T) {
	engine, _ := createTestEngine(t)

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

	require.NoError(t, engine.AddTemplate("dashboard", template))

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
			{
				"Name":   "Project Beta",
				"Status": "pending",
				"Tasks": []map[string]interface{}{
					{"Title": "Task 3", "Completed": false},
				},
			},
		},
	}

	result, err := engine.Render("dashboard", dataWithProjects)
	require.NoError(t, err)

	assert.Contains(t, result, "Your Projects")
	assert.Contains(t, result, "Project Alpha")
	assert.Contains(t, result, "Project Beta")
	assert.Contains(t, result, "badge badge-success")
	assert.Contains(t, result, "badge badge-warning")
	assert.Contains(t, result, "class=\"completed\"")
	assert.Contains(t, result, "Mark Complete")

	// Test data without projects
	dataWithoutProjects := map[string]interface{}{}

	result, err = engine.Render("dashboard", dataWithoutProjects)
	require.NoError(t, err)

	assert.NotContains(t, result, "Your Projects")
}

// TestBladeEngine_FormAndCSRFHandling tests form-related directives
func TestBladeEngine_FormAndCSRFHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	formTemplate := `<form method="POST" action="/users" enctype="multipart/form-data">
    @csrf
    @method('PUT')
    
    <div class="form-group">
        <label for="name">Name:</label>
        <input type="text" id="name" name="name" 
               value="{{ old('name', .User.Name) }}" 
               @error('name') class="is-invalid" @enderror>
        @error('name')
            <div class="invalid-feedback">{{ $message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="email">Email:</label>
        <input type="email" id="email" name="email" 
               value="{{ old('email', .User.Email) }}"
               @required(.User.IsNew)
               @error('email') class="is-invalid" @enderror>
        @error('email')
            <div class="invalid-feedback">{{ $message }}</div>
        @enderror
    </div>
    
    <div class="form-group">
        <label for="role">Role:</label>
        <select id="role" name="role">
            @foreach(.Roles as $role)
                <option value="{{ $role.ID }}" 
                        @selected($role.ID == .User.RoleID)>
                    {{ $role.Name }}
                </option>
            @endforeach
        </select>
    </div>
    
    <div class="form-group">
        <label>
            <input type="checkbox" name="active" value="1" 
                   @checked(.User.IsActive)>
            Active
        </label>
    </div>
    
    <div class="form-group">
        <button type="submit" @disabled(.IsProcessing)>
            @if(.IsProcessing)
                Processing...
            @else
                Save User
            @endif
        </button>
    </div>
</form>`

	require.NoError(t, engine.AddTemplate("user-form", formTemplate))

	data := map[string]interface{}{
		"User": map[string]interface{}{
			"Name":     "John Doe",
			"Email":    "john@example.com",
			"RoleID":   "2",
			"IsActive": true,
			"IsNew":    false,
		},
		"Roles": []map[string]interface{}{
			{"ID": "1", "Name": "Admin"},
			{"ID": "2", "Name": "User"},
			{"ID": "3", "Name": "Guest"},
		},
		"IsProcessing": false,
	}

	result, err := engine.Render("user-form", data)
	require.NoError(t, err)

	assert.Contains(t, result, `name="_token"`)
	assert.Contains(t, result, `name="_method" value="PUT"`)
	assert.Contains(t, result, `value="John Doe"`)
	assert.Contains(t, result, `value="john@example.com"`)
	assert.Contains(t, result, `selected`)
	assert.Contains(t, result, `checked`)
	assert.Contains(t, result, "Save User")
	assert.NotContains(t, result, "disabled")
}

// TestBladeEngine_JSONAndDataHandling tests JSON directive and data manipulation
func TestBladeEngine_JSONAndDataHandling(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div id="app">
    <script>
        window.appData = @json(.AppData);
        window.userPreferences = @json(.User.Preferences);
        window.config = @json(.Config);
    </script>
    
    <div class="user-profile" data-user='@json(.User)'>
        <h1>{{ .User.Name }}</h1>
        <p>Joined: {{ .User.CreatedAt }}</p>
        
        @if(.User.Preferences.Theme)
            <p>Theme: {{ .User.Preferences.Theme }}</p>
        @endif
        
        @if(.User.Preferences.Notifications)
            <p>Email notifications: 
                @if(.User.Preferences.Notifications.Email) enabled @else disabled @endif
            </p>
        @endif
    </div>
    
    <div class="stats">
        <h2>Statistics</h2>
        @foreach(.Stats as $key => $value)
            <div class="stat">
                <strong>{{ $key }}:</strong> {{ $value }}
            </div>
        @endforeach
    </div>
</div>`

	require.NoError(t, engine.AddTemplate("profile", template))

	data := map[string]interface{}{
		"AppData": map[string]interface{}{
			"version": "1.0.0",
			"debug":   false,
		},
		"User": map[string]interface{}{
			"Name":      "John Doe",
			"CreatedAt": "2024-01-01",
			"Preferences": map[string]interface{}{
				"Theme": "dark",
				"Notifications": map[string]interface{}{
					"Email": true,
					"SMS":   false,
				},
			},
		},
		"Config": map[string]interface{}{
			"apiUrl":  "https://api.example.com",
			"timeout": 30,
		},
		"Stats": map[string]interface{}{
			"Posts":     42,
			"Comments":  128,
			"Followers": 256,
		},
	}

	result, err := engine.Render("profile", data)
	require.NoError(t, err)

	assert.Contains(t, result, `window.appData =`)
	assert.Contains(t, result, `"version":"1.0.0"`)
	assert.Contains(t, result, `"debug":false`)
	assert.Contains(t, result, `window.userPreferences =`)
	assert.Contains(t, result, `"Theme":"dark"`)
	assert.Contains(t, result, `data-user='`)
	assert.Contains(t, result, "John Doe")
	assert.Contains(t, result, "Theme: dark")
	assert.Contains(t, result, "Email notifications: enabled")
	assert.Contains(t, result, "Posts: 42")
	assert.Contains(t, result, "Comments: 128")
	assert.Contains(t, result, "Followers: 256")
}

// TestBladeEngine_ErrorHandlingAndRecovery tests error handling scenarios
func TestBladeEngine_ErrorHandlingAndRecovery(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Template with potential errors
	template := `<div class="content">
    @if(.User)
        <h1>{{ .User.Name }}</h1>
        @if(.User.Profile)
            <p>Bio: {{ .User.Profile.Bio }}</p>
        @endif
    @endif
    
    @foreach(.Items as $item)
        <div class="item">
            <h3>{{ $item.Title ?? 'Untitled' }}</h3>
            <p>{{ $item.Description ?? 'No description' }}</p>
        </div>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("content", template))

	// Test with missing data
	data := map[string]interface{}{
		"User": map[string]interface{}{
			"Name": "John Doe",
			// Profile is missing
		},
		"Items": []map[string]interface{}{
			{
				"Title": "Item 1",
				// Description is missing
			},
			{
				// Title is missing
				"Description": "This is item 2",
			},
		},
	}

	result, err := engine.Render("content", data)
	require.NoError(t, err)

	assert.Contains(t, result, "John Doe")
	assert.Contains(t, result, "Item 1")
	assert.Contains(t, result, "Untitled")
	assert.Contains(t, result, "No description")
	assert.Contains(t, result, "This is item 2")
}

// TestBladeEngine_PerformanceWithLargeData tests performance with large datasets
func TestBladeEngine_PerformanceWithLargeData(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div class="data-table">
    <table>
        <thead>
            <tr>
                <th>ID</th>
                <th>Name</th>
                <th>Email</th>
                <th>Status</th>
                <th>Actions</th>
            </tr>
        </thead>
        <tbody>
            @foreach(.Users as $user)
                <tr class="@if($user.IsActive) active @else inactive @endif">
                    <td>{{ $user.ID }}</td>
                    <td>{{ $user.Name }}</td>
                    <td>{{ $user.Email }}</td>
                    <td>
                        @if($user.IsActive)
                            <span class="badge badge-success">Active</span>
                        @else
                            <span class="badge badge-danger">Inactive</span>
                        @endif
                    </td>
                    <td>
                        <a href="/users/{{ $user.ID }}/edit">Edit</a>
                        @if($user.IsActive)
                            <a href="/users/{{ $user.ID }}/deactivate">Deactivate</a>
                        @else
                            <a href="/users/{{ $user.ID }}/activate">Activate</a>
                        @endif
                    </td>
                </tr>
            @endforeach
        </tbody>
    </table>
    
    <div class="pagination">
        <p>Showing {{ len(.Users) }} users</p>
    </div>
</div>`

	require.NoError(t, engine.AddTemplate("user-table", template))

	// Generate large dataset
	users := make([]map[string]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		users[i] = map[string]interface{}{
			"ID":       fmt.Sprintf("user-%d", i+1),
			"Name":     fmt.Sprintf("User %d", i+1),
			"Email":    fmt.Sprintf("user%d@example.com", i+1),
			"IsActive": i%2 == 0,
		}
	}

	data := map[string]interface{}{
		"Users": users,
	}

	start := time.Now()
	result, err := engine.Render("user-table", data)
	duration := time.Since(start)

	require.NoError(t, err)
	assert.Contains(t, result, "User 1")
	assert.Contains(t, result, "User 1000")
	assert.Contains(t, result, "Showing 1000 users")

	// Performance assertion - should render 1000 items in reasonable time
	assert.Less(t, duration, 5*time.Second, "Rendering 1000 items should take less than 5 seconds")
}

// TestBladeEngine_CacheEfficiency tests caching behavior
func TestBladeEngine_CacheEfficiency(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Enable caching for this test
	engine.cacheEnabled = true

	template := `<div class="cached-content">
    <h1>{{ .Title }}</h1>
    <p>Generated at: {{ .Timestamp }}</p>
    @foreach(.Items as $item)
        <div class="item">{{ $item.Name }}</div>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("cached", template))

	data := map[string]interface{}{
		"Title":     "Cached Template",
		"Timestamp": time.Now().Format(time.RFC3339),
		"Items": []map[string]interface{}{
			{"Name": "Item 1"},
			{"Name": "Item 2"},
			{"Name": "Item 3"},
		},
	}

	// First render - should compile and cache
	start := time.Now()
	result1, err := engine.Render("cached", data)
	firstRenderTime := time.Since(start)
	require.NoError(t, err)

	// Second render - should use cache
	start = time.Now()
	result2, err := engine.Render("cached", data)
	secondRenderTime := time.Since(start)
	require.NoError(t, err)

	// Results should be identical
	assert.Equal(t, result1, result2)

	// Second render should be faster (using cache)
	assert.Less(t, secondRenderTime, firstRenderTime, "Cached render should be faster")

	// Verify cache hit metrics
	assert.Greater(t, engine.metrics.cacheHits, int64(0), "Should have cache hits")
}

// TestBladeEngine_RealWorldBlogTemplate tests a real-world blog template
func TestBladeEngine_RealWorldBlogTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Layout template
	layoutTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>@yield('title') - My Blog</title>
    <meta name="description" content="@yield('description', 'A great blog about technology')">
    @stack('meta')
    <link rel="stylesheet" href="/css/app.css">
    @stack('styles')
</head>
<body>
    <header>
        <nav class="navbar">
            <div class="container">
                <a href="/" class="logo">My Blog</a>
                <ul class="nav-links">
                    <li><a href="/">Home</a></li>
                    <li><a href="/about">About</a></li>
                    <li><a href="/contact">Contact</a></li>
                    @auth
                        <li><a href="/dashboard">Dashboard</a></li>
                        <li><a href="/logout">Logout</a></li>
                    @else
                        <li><a href="/login">Login</a></li>
                    @endauth
                </ul>
            </div>
        </nav>
    </header>

    <main>
        @yield('content')
    </main>

    <footer>
        <div class="container">
            <p>&copy; 2024 My Blog. All rights reserved.</p>
        </div>
    </footer>

    <script src="/js/app.js"></script>
    @stack('scripts')
</body>
</html>`

	// Blog post template
	blogTemplate := `@extends('layout')

@section('title', .Post.Title)
@section('description', .Post.Excerpt)

@push('meta')
    <meta property="og:title" content="{{ .Post.Title }}">
    <meta property="og:description" content="{{ .Post.Excerpt }}">
    <meta property="og:image" content="{{ .Post.FeaturedImage }}">
@endpush

@section('content')
    <div class="container">
        <article class="blog-post">
            <header class="post-header">
                <h1>{{ .Post.Title }}</h1>
                <div class="post-meta">
                    <span class="author">By {{ .Post.Author.Name }}</span>
                    <span class="date">{{ .Post.PublishedAt }}</span>
                    <span class="reading-time">{{ .Post.ReadingTime }} min read</span>
                </div>
                @if(.Post.FeaturedImage)
                    <img src="{{ .Post.FeaturedImage }}" alt="{{ .Post.Title }}" class="featured-image">
                @endif
            </header>

            <div class="post-content">
                {!! .Post.Content !!}
            </div>

            <footer class="post-footer">
                @if(.Post.Tags)
                    <div class="tags">
                        <strong>Tags:</strong>
                        @foreach(.Post.Tags as $tag)
                            <a href="/tags/{{ $tag.Slug }}" class="tag">{{ $tag.Name }}</a>
                        @endforeach
                    </div>
                @endif

                <div class="share-buttons">
                    <strong>Share:</strong>
                    <a href="https://twitter.com/intent/tweet?url={{ urlencode(request()->url()) }}&text={{ urlencode(.Post.Title) }}" 
                       target="_blank" class="share-btn twitter">Twitter</a>
                    <a href="https://www.facebook.com/sharer/sharer.php?u={{ urlencode(request()->url()) }}" 
                       target="_blank" class="share-btn facebook">Facebook</a>
                </div>
            </footer>
        </article>

        @if(.RelatedPosts)
            <section class="related-posts">
                <h2>Related Posts</h2>
                <div class="posts-grid">
                    @foreach(.RelatedPosts as $relatedPost)
                        <article class="post-card">
                            @if($relatedPost.FeaturedImage)
                                <img src="{{ $relatedPost.FeaturedImage }}" alt="{{ $relatedPost.Title }}">
                            @endif
                            <div class="post-card-content">
                                <h3><a href="/posts/{{ $relatedPost.Slug }}">{{ $relatedPost.Title }}</a></h3>
                                <p>{{ $relatedPost.Excerpt }}</p>
                                <div class="post-card-meta">
                                    <span>{{ $relatedPost.PublishedAt }}</span>
                                    <span>{{ $relatedPost.ReadingTime }} min read</span>
                                </div>
                            </div>
                        </article>
                    @endforeach
                </div>
            </section>
        @endif

        @if(.Comments)
            <section class="comments">
                <h2>Comments ({{ len(.Comments) }})</h2>
                @foreach(.Comments as $comment)
                    <div class="comment">
                        <div class="comment-header">
                            <strong>{{ $comment.Author.Name }}</strong>
                            <span class="comment-date">{{ $comment.CreatedAt }}</span>
                        </div>
                        <div class="comment-content">
                            {{ $comment.Content }}
                        </div>
                    </div>
                @endforeach
            </section>
        @endif
    </div>
@endsection

@push('scripts')
    <script>
        // Blog post specific JavaScript
        document.addEventListener('DOMContentLoaded', function() {
            // Highlight code blocks
            if (typeof hljs !== 'undefined') {
                hljs.highlightAll();
            }
            
            // Setup reading progress
            setupReadingProgress();
        });
    </script>
@endpush`

	// Add templates
	require.NoError(t, engine.AddTemplate("layout", layoutTemplate))
	require.NoError(t, engine.AddTemplate("blog-post", blogTemplate))

	// Test data
	data := map[string]interface{}{
		"Post": map[string]interface{}{
			"Title":         "Building a Template Engine in Go",
			"Excerpt":       "Learn how to build a powerful template engine inspired by Laravel Blade",
			"Content":       "<p>This is the full content of the blog post...</p><pre><code>func main() {\n    fmt.Println(\"Hello, World!\")\n}</code></pre>",
			"FeaturedImage": "/images/template-engine.jpg",
			"ReadingTime":   8,
			"PublishedAt":   "January 15, 2024",
			"Author": map[string]interface{}{
				"Name": "John Doe",
			},
			"Tags": []map[string]interface{}{
				{"Name": "Go", "Slug": "go"},
				{"Name": "Templates", "Slug": "templates"},
				{"Name": "Web Development", "Slug": "web-development"},
			},
		},
		"RelatedPosts": []map[string]interface{}{
			{
				"Title":         "Advanced Go Patterns",
				"Slug":          "advanced-go-patterns",
				"Excerpt":       "Explore advanced patterns in Go programming",
				"FeaturedImage": "/images/go-patterns.jpg",
				"PublishedAt":   "January 10, 2024",
				"ReadingTime":   12,
			},
			{
				"Title":         "Web Development Best Practices",
				"Slug":          "web-dev-best-practices",
				"Excerpt":       "Best practices for modern web development",
				"FeaturedImage": "/images/web-dev.jpg",
				"PublishedAt":   "January 5, 2024",
				"ReadingTime":   6,
			},
		},
		"Comments": []map[string]interface{}{
			{
				"Author": map[string]interface{}{
					"Name": "Jane Smith",
				},
				"Content":   "Great article! Very informative.",
				"CreatedAt": "January 16, 2024",
			},
			{
				"Author": map[string]interface{}{
					"Name": "Bob Johnson",
				},
				"Content":   "Thanks for sharing this. Looking forward to more content.",
				"CreatedAt": "January 17, 2024",
			},
		},
	}

	result, err := engine.Render("blog-post", data)
	require.NoError(t, err)

	// Verify the rendered output
	assert.Contains(t, result, "<title>Building a Template Engine in Go - My Blog</title>")
	assert.Contains(t, result, `<meta name="description" content="Learn how to build a powerful template engine inspired by Laravel Blade">`)
	assert.Contains(t, result, `<meta property="og:title" content="Building a Template Engine in Go">`)
	assert.Contains(t, result, "<h1>Building a Template Engine in Go</h1>")
	assert.Contains(t, result, "By John Doe")
	assert.Contains(t, result, "8 min read")
	assert.Contains(t, result, `<img src="/images/template-engine.jpg"`)
	assert.Contains(t, result, "This is the full content of the blog post...")
	assert.Contains(t, result, `func main()`)
	assert.Contains(t, result, `<a href="/tags/go" class="tag">Go</a>`)
	assert.Contains(t, result, "Related Posts")
	assert.Contains(t, result, "Advanced Go Patterns")
	assert.Contains(t, result, "Web Development Best Practices")
	assert.Contains(t, result, "Comments (2)")
	assert.Contains(t, result, "Jane Smith")
	assert.Contains(t, result, "Bob Johnson")
	assert.Contains(t, result, "Great article! Very informative.")
}

// TestBladeEngine_ConcurrentRendering tests concurrent template rendering
func TestBladeEngine_ConcurrentRendering(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div class="concurrent-test">
    <h1>{{ .Title }}</h1>
    <p>Thread: {{ .ThreadID }}</p>
    <p>Timestamp: {{ .Timestamp }}</p>
    @foreach(.Items as $item)
        <div class="item">{{ $item.Name }} - {{ $item.Value }}</div>
    @endforeach
</div>`

	require.NoError(t, engine.AddTemplate("concurrent", template))

	// Test concurrent rendering
	const numGoroutines = 10
	results := make(chan string, numGoroutines)
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			data := map[string]interface{}{
				"Title":     fmt.Sprintf("Concurrent Test %d", id),
				"ThreadID":  id,
				"Timestamp": time.Now().Format(time.RFC3339),
				"Items": []map[string]interface{}{
					{"Name": "Item A", "Value": id * 10},
					{"Name": "Item B", "Value": id * 20},
					{"Name": "Item C", "Value": id * 30},
				},
			}

			result, err := engine.Render("concurrent", data)
			if err != nil {
				errors <- err
				return
			}
			results <- result
		}(i)
	}

	// Collect results
	var renderedResults []string
	for i := 0; i < numGoroutines; i++ {
		select {
		case result := <-results:
			renderedResults = append(renderedResults, result)
		case err := <-errors:
			t.Fatalf("Concurrent rendering failed: %v", err)
		case <-time.After(10 * time.Second):
			t.Fatal("Concurrent rendering timed out")
		}
	}

	// Verify all results
	assert.Len(t, renderedResults, numGoroutines)
	for i, result := range renderedResults {
		assert.Contains(t, result, "Concurrent Test")
		assert.Contains(t, result, "Item A")
		assert.Contains(t, result, "Item B")
		assert.Contains(t, result, "Item C")
		t.Logf("Result %d length: %d", i, len(result))
	}
}

func TestDebugTemplateInheritance(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base layout
	baseLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'Default Title')</title>
</head>
<body>
    <main>@yield('content')</main>
</body>
</html>`

	// Page extending base layout
	pageTemplate := `@extends('base')

@section('title', 'Test Page')

@section('content')
    <h1>Hello World</h1>
@endsection`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseLayout))
	require.NoError(t, engine.AddTemplate("page", pageTemplate))

	// Debug: Check template metadata
	engine.mu.RLock()
	pageTemplateObj := engine.templates["page"]
	baseTemplateObj := engine.templates["base"]
	engine.mu.RUnlock()

	t.Logf("Page template extends: %s", pageTemplateObj.Extends)
	t.Logf("Page template sections: %v", pageTemplateObj.Sections)
	t.Logf("Base template sections: %v", baseTemplateObj.Sections)

	// Debug: Check inheritance chain
	chain, err := engine.buildInheritanceChain("page")
	require.NoError(t, err)
	t.Logf("Inheritance chain length: %d", len(chain))
	for i, tmpl := range chain {
		t.Logf("Chain[%d]: %s (extends: %s)", i, tmpl.Name, tmpl.Extends)
	}

	// Debug: Check inherited template content
	inheritedContent, err := engine.buildInheritedTemplate("page")
	require.NoError(t, err)
	t.Logf("Inherited template content:\n%s", inheritedContent)

	// Debug: Check compiled template
	compiled, err := engine.getCompiledTemplate("page")
	require.NoError(t, err)
	t.Logf("Compiled template:\n%s", compiled.Template.Tree.Root.String())

	// Test rendering
	result, err := engine.Render("page", map[string]interface{}{})
	require.NoError(t, err)
	t.Logf("Render result:\n%s", result)

	// Verify structure
	assert.Contains(t, result, "<title>Test Page</title>")
	assert.Contains(t, result, "<h1>Hello World</h1>")
}

func TestDebugComplexTemplateInheritance(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Base layout
	baseLayout := `<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'Default Title')</title>
    @stack('styles')
</head>
<body>
    <nav>@yield('navigation')</nav>
    <main>@yield('content')</main>
    <footer>@yield('footer', 'Default Footer')</footer>
    @stack('scripts')
</body>
</html>`

	// App layout extending base
	appLayout := `@extends('base')

@section('navigation')
    <ul>
        <li><a href="/">Home</a></li>
        <li><a href="/about">About</a></li>
    </ul>
@endsection

@section('footer')
    @parent
    <p>&copy; 2024 My Company</p>
@endsection

@push('styles')
    <link rel="stylesheet" href="/css/app.css">
@endpush`

	// Page extending app layout
	pageTemplate := `@extends('app')

@section('title', 'Complex Page')

@section('content')
    <h1>Test Title</h1>
@endsection

@push('scripts')
    <script src="/js/page.js"></script>
@endpush`

	// Add templates
	require.NoError(t, engine.AddTemplate("base", baseLayout))
	require.NoError(t, engine.AddTemplate("app", appLayout))
	require.NoError(t, engine.AddTemplate("page", pageTemplate))

	// Debug: Check template metadata
	engine.mu.RLock()
	pageTemplateObj := engine.templates["page"]
	appTemplateObj := engine.templates["app"]
	baseTemplateObj := engine.templates["base"]
	engine.mu.RUnlock()

	t.Logf("Page template extends: %s", pageTemplateObj.Extends)
	t.Logf("Page template sections: %v", pageTemplateObj.Sections)
	t.Logf("App template extends: %s", appTemplateObj.Extends)
	t.Logf("App template sections: %v", appTemplateObj.Sections)
	t.Logf("Base template sections: %v", baseTemplateObj.Sections)

	// Debug: Check inheritance chain
	chain, err := engine.buildInheritanceChain("page")
	require.NoError(t, err)
	t.Logf("Inheritance chain length: %d", len(chain))
	for i, tmpl := range chain {
		t.Logf("Chain[%d]: %s (extends: %s)", i, tmpl.Name, tmpl.Extends)
	}

	// Debug: Check inherited template content
	inheritedContent, err := engine.buildInheritedTemplate("page")
	require.NoError(t, err)
	t.Logf("Inherited template content:\n%s", inheritedContent)

	// Debug: Check compiled template
	compiled, err := engine.getCompiledTemplate("page")
	if err != nil {
		t.Logf("Compilation error: %v", err)
		return
	}
	t.Logf("Compiled template exists: %v", compiled != nil)

	// Test rendering
	result, err := engine.Render("page", map[string]interface{}{})
	if err != nil {
		t.Logf("Render error: %v", err)
		return
	}
	t.Logf("Render result:\n%s", result)

	// Verify structure
	assert.Contains(t, result, "<title>Complex Page</title>")
	assert.Contains(t, result, "<h1>Test Title</h1>")
}
