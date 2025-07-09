# Blade Templating Engine

GoLaravel now includes a powerful Blade templating engine that brings Laravel's familiar syntax to Go. This engine compiles Blade templates to Go templates while maintaining all the features you love about Blade.

## Features

- **Laravel Blade Syntax**: All major Blade directives (@if, @foreach, @extends, etc.)
- **Template Inheritance**: Extend layouts and define sections
- **Blade Components**: Reusable UI components with `<x-component>` syntax
- **Template Compilation**: Compiles Blade to Go templates with caching
- **Laravel Helpers**: csrf_token(), old(), asset(), url(), and more
- **Custom Directives**: Add your own Blade directives
- **View Composers**: Inject data into specific views

## Basic Usage

### Template Files

Blade templates should use the `.blade.html` extension and be placed in the `resources/views` directory:

```
resources/views/
├── layouts/
│   └── base.blade.html
├── components/
│   └── alert.blade.html
├── dashboard.blade.html
└── welcome.blade.html
```

### Displaying Data

```blade
<!-- Escaped output -->
{{ $name }}
{{ $user->Name }}

<!-- Unescaped output -->
{!! $htmlContent !!}

<!-- With default values -->
{{ $name ?? 'Guest' }}
{{ $user->Name ?? 'Unknown User' }}
```

## Control Structures

### If Statements

```blade
@if($user->isAdmin())
    <p>Welcome, Administrator!</p>
@elseif($user->isEditor())
    <p>Welcome, Editor!</p>
@else
    <p>Welcome, User!</p>
@endif

@unless($user->isGuest())
    <p>You are logged in!</p>
@endunless
```

### Loops

```blade
@foreach($users as $user)
    <p>{{ $user->Name }}</p>
@endforeach

@forelse($posts as $post)
    <h3>{{ $post->Title }}</h3>
@empty
    <p>No posts found.</p>
@endforelse

@for($i = 0; $i < 10; $i++)
    <p>Item {{ $i }}</p>
@endfor
```

### Loop Variables

```blade
@foreach($users as $user)
    @if($loop->first)
        <p>This is the first user</p>
    @endif
    
    <p>{{ $loop->iteration }}. {{ $user->Name }}</p>
    
    @if($loop->last)
        <p>This is the last user</p>
    @endif
@endforeach
```

## Template Inheritance

### Defining Layouts

Create a base layout in `resources/views/layouts/base.blade.html`:

```blade
<!DOCTYPE html>
<html>
<head>
    <title>@yield('title', 'GoLaravel')</title>
    @yield('head')
</head>
<body>
    <nav>
        <!-- Navigation -->
    </nav>
    
    <main>
        @yield('content')
    </main>
    
    <footer>
        <!-- Footer -->
    </footer>
    
    @yield('scripts')
</body>
</html>
```

### Extending Layouts

```blade
@extends('layouts.base')

@section('title', 'Dashboard')

@section('head')
    <link href="{{ asset('css/dashboard.css') }}" rel="stylesheet">
@endsection

@section('content')
    <h1>Dashboard</h1>
    <p>Welcome to your dashboard!</p>
@endsection

@section('scripts')
    <script src="{{ asset('js/dashboard.js') }}"></script>
@endsection
```

## Blade Components

### Creating Components

Create a component in `resources/views/components/alert.blade.html`:

```blade
@php
    $classes = [
        'alert',
        'alert-' . ($type ?? 'primary'),
        $dismissible ?? false ? 'alert-dismissible' : '',
        $class ?? ''
    ];
@endphp

<div class="{{ implode(' ', array_filter($classes)) }}" role="alert">
    @if($dismissible ?? false)
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    @endif
    
    @if($icon ?? false)
        <i class="bi bi-{{ $icon }} me-2"></i>
    @endif
    
    {{ $slot ?? $message ?? '' }}
</div>
```

### Using Components

```blade
<!-- Basic usage -->
<x-alert type="success" message="Operation completed successfully!" />

<!-- With slot content -->
<x-alert type="warning" icon="exclamation-triangle">
    This is a warning message with custom content.
</x-alert>

<!-- With attributes -->
<x-alert 
    type="danger" 
    icon="x-circle" 
    dismissible="true"
    class="mb-4"
>
    An error occurred while processing your request.
</x-alert>
```

## Authentication Directives

```blade
@auth
    <p>Welcome, {{ $user->Name }}!</p>
@endauth

@guest
    <p><a href="{{ url('/login') }}">Please log in</a></p>
@endguest

@auth('admin')
    <p>Welcome, Administrator!</p>
@endauth
```

## Authorization Directives

```blade
@can('edit_posts')
    <a href="{{ url('/posts/edit') }}">Edit Post</a>
@endcan

@cannot('delete_posts')
    <p>You cannot delete posts.</p>
@endcannot
```

## Environment Directives

```blade
@production
    <script src="{{ asset('js/app.min.js') }}"></script>
@endproduction

@env('local', 'staging')
    <div class="debug-toolbar">Debug mode enabled</div>
@endenv
```

## Including Sub-views

```blade
@include('partials.header')

@include('partials.sidebar', ['active' => 'dashboard'])

@includeIf('partials.ads')

@includeWhen($showAds, 'partials.ads')

@includeFirst(['partials.custom-header', 'partials.header'])
```

## Helper Functions

### CSRF Protection

```blade
<form method="POST" action="{{ url('/submit') }}">
    @csrf
    @method('PUT')
    
    <!-- Form fields -->
</form>
```

### URLs and Assets

```blade
<a href="{{ url('/dashboard') }}">Dashboard</a>
<a href="{{ route('users.show', $user->ID) }}">View User</a>
<img src="{{ asset('images/logo.png') }}" alt="Logo">
```

### Old Input

```blade
<input type="text" name="name" value="{{ old('name') }}">
<input type="email" name="email" value="{{ old('email', $user->Email) }}">
```

### Error Handling

```blade
@error('name')
    <div class="text-danger">{{ $message }}</div>
@enderror

@if($errors->any())
    <div class="alert alert-danger">
        <ul>
            @foreach($errors->all() as $error)
                <li>{{ $error }}</li>
            @endforeach
        </ul>
    </div>
@endif
```

## Advanced Features

### JSON Output

```blade
<script>
    var config = @json($config);
    var user = @json($user);
</script>
```

### PHP Code Blocks

```blade
@php
    $classes = ['btn', 'btn-primary'];
    if ($active) {
        $classes[] = 'active';
    }
@endphp

<button class="{{ implode(' ', $classes) }}">Click me</button>
```

### Custom Directives

You can register custom directives in your service provider:

```go
// In your service provider
engine.AddDirective("datetime", func(args string) string {
    return fmt.Sprintf("{{%s | datetime}}", args)
})
```

Then use them in templates:

```blade
@datetime($post->CreatedAt)
```

### View Composers

Register view composers to inject data into specific views:

```go
// In your service provider
engine.Composer([]string{"dashboard"}, func(data map[string]interface{}) map[string]interface{} {
    data["notifications"] = getNotifications()
    return data
})
```

## Performance

### Template Caching

The Blade engine automatically caches compiled templates in production mode. To clear the cache:

```bash
go run main.go view:clear
```

### Optimization Tips

1. Use `@once` directive for content that should only be rendered once
2. Prefer `@isset` over `@if(isset($var))`
3. Use view composers for data that's needed across multiple views
4. Cache expensive operations in view composers

## Migration from Legacy Templates

### Converting Go Templates to Blade

**Before (Go Template):**
```html
{{if .user}}
    <p>Welcome, {{.user.Name}}!</p>
{{else}}
    <p>Please log in</p>
{{end}}
```

**After (Blade):**
```blade
@if($user)
    <p>Welcome, {{ $user->Name }}!</p>
@else
    <p>Please log in</p>
@endif
```

### Template Inheritance

**Before:**
```html
{{define "content"}}
    <h1>Dashboard</h1>
{{end}}
{{template "base" .}}
```

**After:**
```blade
@extends('layouts.base')

@section('content')
    <h1>Dashboard</h1>
@endsection
```

## Configuration

The Blade engine can be configured in your service provider:

```go
engine := template.NewBladeEngine(viewsPath, logger, debug)

// Add custom functions
engine.AddFunction("formatCurrency", func(amount float64) string {
    return fmt.Sprintf("$%.2f", amount)
})

// Enable/disable caching
engine.SetCacheEnabled(!debug)

// Add component paths
engine.AddComponentPath("resources/views/custom-components")
```

## Best Practices

1. **File Organization**: Keep layouts in `layouts/`, components in `components/`, and page templates in logical subdirectories
2. **Component Design**: Make components reusable with sensible defaults
3. **Template Inheritance**: Use a consistent layout structure across your application
4. **Security**: Always escape output unless you specifically need unescaped HTML
5. **Performance**: Use view composers for expensive operations rather than inline PHP
6. **Naming**: Use kebab-case for component names and snake_case for variables

## Troubleshooting

### Common Issues

1. **Template not found**: Ensure the file exists and uses `.blade.html` extension
2. **Compilation errors**: Check Blade syntax and ensure all directives are properly closed
3. **Variable not defined**: Use null coalescing operator `??` for optional variables
4. **Component not rendering**: Verify component file exists in `components/` directory

### Debug Mode

Enable debug mode to see detailed compilation information:

```go
engine := template.NewBladeEngine(viewsPath, logger, true) // debug = true
```

This will log template compilation steps and help identify issues.

## Examples

See the example templates in `resources/views/` for complete working examples of:
- Layout inheritance (`layouts/base.blade.html`)
- Dashboard with components (`dashboard.blade.html`)
- Welcome page with features (`welcome.blade.html`)
- Reusable alert component (`components/alert.blade.html`)

The Blade templating engine brings the power and familiarity of Laravel's templating system to GoLaravel, making it easier to build beautiful, maintainable web applications. 