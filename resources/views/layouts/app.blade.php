<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <meta name="csrf-token" content="{{ csrf_token }}">
    <title>@yield('title', 'GoLaravel Application')</title>
    
    <!-- Styles -->
    <link href="{{ asset('css/app.css') }}" rel="stylesheet">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" rel="stylesheet">
    
    @yield('styles')
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
        <div class="container">
            <a class="navbar-brand" href="{{ url('/') }}">
                {{ config('app.name', 'GoLaravel') }}
            </a>
            
            <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNav">
                <span class="navbar-toggler-icon"></span>
            </button>
            
            <div class="collapse navbar-collapse" id="navbarNav">
                <ul class="navbar-nav me-auto">
                    <li class="nav-item">
                        <a class="nav-link" href="{{ url('/') }}">{{ trans('navigation.home') }}</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="{{ url('/dashboard') }}">{{ trans('navigation.dashboard') }}</a>
                    </li>
                </ul>
                
                <ul class="navbar-nav">
                    @if(isAuthenticated .)
                        <li class="nav-item dropdown">
                            <a class="nav-link dropdown-toggle" href="#" id="navbarDropdown" role="button" data-bs-toggle="dropdown">
                                <i class="fas fa-user-circle me-1"></i>
                                {{ if .user }}{{ .user.Name }}{{ else }}User{{ end }}
                            </a>
                            <ul class="dropdown-menu">
                                <li><a class="dropdown-item" href="{{ url('/profile') }}">
                                    <i class="fas fa-user me-2"></i>{{ trans('navigation.profile') }}
                                </a></li>
                                @if(hasPermission . "settings.view")
                                    <li><a class="dropdown-item" href="{{ url('/settings') }}">
                                        <i class="fas fa-cog me-2"></i>{{ trans('navigation.settings') }}
                                    </a></li>
                                @endif
                                @if(hasRole . "admin")
                                    <li><a class="dropdown-item" href="{{ url('/admin') }}">
                                        <i class="fas fa-shield-alt me-2"></i>{{ trans('navigation.admin') }}
                                    </a></li>
                                @endif
                                <li><hr class="dropdown-divider"></li>
                                <li class="dropdown-item-text small">
                                    <div class="d-flex justify-content-between">
                                        <span>{{ trans('auth.role') }}:</span>
                                        <span class="badge bg-primary">
                                            {{ if .user.Roles }}{{ range .user.Roles }}{{ .Name }}{{ end }}{{ else }}User{{ end }}
                                        </span>
                                    </div>
                                </li>
                                <li><hr class="dropdown-divider"></li>
                                <li>
                                    <form method="POST" action="{{ url('/logout') }}">
                                        @csrf
                                        <button type="submit" class="dropdown-item text-danger">
                                            <i class="fas fa-sign-out-alt me-2"></i>{{ trans('auth.logout') }}
                                        </button>
                                    </form>
                                </li>
                            </ul>
                        </li>
                    @else
                        <li class="nav-item">
                            <a class="nav-link" href="{{ url('/login') }}">
                                <i class="fas fa-sign-in-alt me-1"></i>{{ trans('auth.login') }}
                            </a>
                        </li>
                        <li class="nav-item">
                            <a class="nav-link" href="{{ url('/register') }}">
                                <i class="fas fa-user-plus me-1"></i>{{ trans('auth.register') }}
                            </a>
                        </li>
                    @endif
                </ul>
            </div>
        </div>
    </nav>

    <main class="py-4">
        <!-- Flash Messages -->
        <div class="container">
            <!-- Success Messages -->
            @if(.flash_success)
                <div class="alert alert-success alert-dismissible fade show" role="alert">
                    <i class="fas fa-check-circle me-2"></i>
                    {{ .flash_success }}
                    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
                </div>
            @endif

            <!-- Error Messages -->
            @if(.flash_error)
                <div class="alert alert-danger alert-dismissible fade show" role="alert">
                    <i class="fas fa-exclamation-circle me-2"></i>
                    {{ .flash_error }}
                    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
                </div>
            @endif

            <!-- Warning Messages -->
            @if(.flash_warning)
                <div class="alert alert-warning alert-dismissible fade show" role="alert">
                    <i class="fas fa-exclamation-triangle me-2"></i>
                    {{ .flash_warning }}
                    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
                </div>
            @endif

            <!-- Info Messages -->
            @if(.flash_info)
                <div class="alert alert-info alert-dismissible fade show" role="alert">
                    <i class="fas fa-info-circle me-2"></i>
                    {{ .flash_info }}
                    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
                </div>
            @endif

            <!-- Validation Errors -->
            @if(.errors)
                <div class="alert alert-danger alert-dismissible fade show" role="alert">
                    <i class="fas fa-exclamation-circle me-2"></i>
                    <strong>{{ trans('validation.errors_occurred') }}</strong>
                    <ul class="mb-0 mt-2">
                        {{ range $field, $errors := .errors }}
                            {{ range $errors }}
                                <li>{{ . }}</li>
                            {{ end }}
                        {{ end }}
                    </ul>
                    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
                </div>
            @endif
        </div>

        @yield('content')
    </main>

    <footer class="bg-light text-center text-lg-start mt-5">
        <div class="container p-4">
            <div class="row">
                <div class="col-lg-6 col-md-12 mb-4 mb-md-0">
                    <h5 class="text-uppercase">{{ config('app.name', 'GoLaravel') }}</h5>
                    <p>
                        A Laravel-inspired Go web framework providing elegant syntax and powerful features.
                    </p>
                </div>
                
                <div class="col-lg-3 col-md-6 mb-4 mb-md-0">
                    <h5 class="text-uppercase">Links</h5>
                    <ul class="list-unstyled mb-0">
                        <li><a href="{{ url('/') }}" class="text-dark">{{ trans('navigation.home') }}</a></li>
                        <li><a href="{{ url('/about') }}" class="text-dark">{{ trans('navigation.about') }}</a></li>
                        <li><a href="{{ url('/contact') }}" class="text-dark">{{ trans('navigation.contact') }}</a></li>
                        <li><a href="{{ url('/help') }}" class="text-dark">{{ trans('navigation.help') }}</a></li>
                    </ul>
                </div>
                
                <div class="col-lg-3 col-md-6 mb-4 mb-md-0">
                    <h5 class="text-uppercase mb-0">{{ trans('navigation.contact') }}</h5>
                    <ul class="list-unstyled">
                        <li><a href="mailto:info@golaravel.com" class="text-dark">info@golaravel.com</a></li>
                        <li><a href="https://github.com/rusman-plat-d/golaravel" class="text-dark">GitHub</a></li>
                    </ul>
                </div>
            </div>
        </div>
        
        <div class="text-center p-3 bg-dark text-white">
            © {{ date('Y') }} {{ config('app.name', 'GoLaravel') }}. All rights reserved.
        </div>
    </footer>

    <!-- Scripts -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/js/bootstrap.bundle.min.js"></script>
    <script src="{{ asset('js/app.js') }}"></script>
    
    <!-- Flash Message Auto-dismiss -->
    <script>
    document.addEventListener('DOMContentLoaded', function() {
        // Auto-dismiss flash messages after 5 seconds
        const alerts = document.querySelectorAll('.alert');
        alerts.forEach(alert => {
            setTimeout(() => {
                if (alert.classList.contains('show')) {
                    const bsAlert = new bootstrap.Alert(alert);
                    bsAlert.close();
                }
            }, 5000);
        });

        // Add fade-out animation
        const style = document.createElement('style');
        style.textContent = `
            .alert {
                transition: opacity 0.3s ease-in-out;
            }
            .alert.fade-out {
                opacity: 0;
            }
        `;
        document.head.appendChild(style);
    });
    </script>
    
    @yield('scripts')
</body>
</html> 