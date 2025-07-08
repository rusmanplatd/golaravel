@extends('layouts.simple')

@section('title', 'Welcome to GoLaravel')

@section('styles')
<style>
    .hero-section {
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        color: white;
        padding: 100px 0;
        text-align: center;
    }
    
    .feature-card {
        transition: transform 0.3s ease;
        border: none;
        box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
    }
    
    .feature-card:hover {
        transform: translateY(-5px);
    }
    
    .feature-icon {
        font-size: 3rem;
        color: #667eea;
        margin-bottom: 1rem;
    }
</style>
@endsection

@section('content')
<div class="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center">
    <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center">
            <h1 class="text-4xl font-bold text-gray-900 sm:text-5xl md:text-6xl">
                Welcome to <span class="text-indigo-600">GoLaravel</span>
            </h1>
            <p class="mt-3 max-w-md mx-auto text-base text-gray-500 sm:text-lg md:mt-5 md:text-xl md:max-w-3xl">
                A Go framework inspired by Laravel's architecture, providing MVC pattern, routing, middleware, ORM-like functionality, and CLI tools.
            </p>
            <div class="mt-5 max-w-md mx-auto sm:flex sm:justify-center md:mt-8">
                <div class="rounded-md shadow">
                    <a href="/auth/login" class="w-full flex items-center justify-center px-8 py-3 border border-transparent text-base font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 md:py-4 md:text-lg md:px-10">
                        Get Started
                    </a>
                </div>
                <div class="mt-3 rounded-md shadow sm:mt-0 sm:ml-3">
                    <a href="/auth/register" class="w-full flex items-center justify-center px-8 py-3 border border-transparent text-base font-medium rounded-md text-indigo-600 bg-white hover:bg-gray-50 md:py-4 md:text-lg md:px-10">
                        Register
                    </a>
                </div>
            </div>
        </div>

        <div class="mt-20">
            <div class="grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-3">
                <div class="pt-6">
                    <div class="flow-root bg-white rounded-lg px-6 pb-8">
                        <div class="-mt-6">
                            <div>
                                <span class="inline-flex items-center justify-center p-3 bg-indigo-500 rounded-md shadow-lg">
                                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                                    </svg>
                                </span>
                            </div>
                            <h3 class="mt-8 text-lg font-medium text-gray-900 tracking-tight">Fast & Efficient</h3>
                            <p class="mt-5 text-base text-gray-500">
                                Built with Go's performance in mind, providing lightning-fast response times and efficient resource usage.
                            </p>
                        </div>
                    </div>
                </div>

                <div class="pt-6">
                    <div class="flow-root bg-white rounded-lg px-6 pb-8">
                        <div class="-mt-6">
                            <div>
                                <span class="inline-flex items-center justify-center p-3 bg-indigo-500 rounded-md shadow-lg">
                                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
                                    </svg>
                                </span>
                            </div>
                            <h3 class="mt-8 text-lg font-medium text-gray-900 tracking-tight">Laravel-like Architecture</h3>
                            <p class="mt-5 text-base text-gray-500">
                                Familiar MVC pattern with controllers, models, middleware, and services that Laravel developers will recognize.
                            </p>
                        </div>
                    </div>
                </div>

                <div class="pt-6">
                    <div class="flow-root bg-white rounded-lg px-6 pb-8">
                        <div class="-mt-6">
                            <div>
                                <span class="inline-flex items-center justify-center p-3 bg-indigo-500 rounded-md shadow-lg">
                                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                                    </svg>
                                </span>
                            </div>
                            <h3 class="mt-8 text-lg font-medium text-gray-900 tracking-tight">Secure by Default</h3>
                            <p class="mt-5 text-base text-gray-500">
                                Built-in authentication, authorization, CSRF protection, and OAuth2 support to keep your application secure.
                            </p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>

<div class="container my-5">
    <div class="row text-center mb-5">
        <div class="col-12">
            <h2 class="display-5 fw-bold mb-3">Why Choose GoLaravel?</h2>
            <p class="lead text-muted">Experience the best of both worlds: Laravel's elegance with Go's performance</p>
        </div>
    </div>
    
    <div class="row g-4">
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">🚀</div>
                    <h5 class="card-title fw-bold">High Performance</h5>
                    <p class="card-text text-muted">Built on Go's powerful runtime, delivering exceptional performance and low memory usage for your applications.</p>
                </div>
            </div>
        </div>
        
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">🎨</div>
                    <h5 class="card-title fw-bold">Elegant Syntax</h5>
                    <p class="card-text text-muted">Laravel-inspired syntax that makes Go development more enjoyable and productive with familiar patterns.</p>
                </div>
            </div>
        </div>
        
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">🔧</div>
                    <h5 class="card-title fw-bold">Rich Features</h5>
                    <p class="card-text text-muted">Complete toolkit including ORM, authentication, queues, events, broadcasting, and more out of the box.</p>
                </div>
            </div>
        </div>
        
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">🛡️</div>
                    <h5 class="card-title fw-bold">Security First</h5>
                    <p class="card-text text-muted">Built-in security features including CSRF protection, authentication, authorization, and input validation.</p>
                </div>
            </div>
        </div>
        
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">📊</div>
                    <h5 class="card-title fw-bold">Database ORM</h5>
                    <p class="card-text text-muted">Powerful ORM with migrations, relationships, and query builder for seamless database operations.</p>
                </div>
            </div>
        </div>
        
        <div class="col-md-4">
            <div class="card feature-card h-100">
                <div class="card-body text-center p-4">
                    <div class="feature-icon">🌐</div>
                    <h5 class="card-title fw-bold">Multi-Tenant</h5>
                    <p class="card-text text-muted">Built-in multi-tenancy support for building SaaS applications with tenant isolation.</p>
                </div>
            </div>
        </div>
    </div>
</div>

<div class="bg-light py-5">
    <div class="container">
        <div class="row align-items-center">
            <div class="col-md-6">
                <h3 class="fw-bold mb-3">Ready to Get Started?</h3>
                <p class="lead text-muted mb-4">
                    GoLaravel makes it easy to build modern web applications with Go. 
                    Start your journey today and experience the power of elegant Go development.
                </p>
                
                @unless(config('app.env') === 'production')
                    <div class="alert alert-info">
                        <strong>Development Mode:</strong> You're running in {{ config('app.env') }} environment.
                    </div>
                @endunless
                
                <a href="https://github.com/rusman-plat-d/golaravel" class="btn btn-primary btn-lg">
                    View Documentation
                </a>
            </div>
            
            <div class="col-md-6">
                <div class="bg-dark text-white p-4 rounded">
                    <h6 class="text-light mb-3">Quick Start</h6>
                    <pre class="text-light mb-0"><code>git clone https://github.com/rusman-plat-d/golaravel.git
cd golaravel
go mod download
go run main.go serve</code></pre>
                </div>
            </div>
        </div>
    </div>
</div>

@if(config('app.debug'))
    <div class="container my-5">
        <div class="row">
            <div class="col-12">
                <div class="alert alert-warning">
                    <h5>Debug Information</h5>
                    <ul class="mb-0">
                        <li>Environment: {{ config('app.env') }}</li>
                        <li>Debug Mode: {{ config('app.debug') ? 'Enabled' : 'Disabled' }}</li>
                        <li>Current Time: {{ date('Y-m-d H:i:s') }}</li>
                        <li>Language: {{ trans('messages.welcome') !== 'messages.welcome' ? 'Loaded' : 'Not Loaded' }}</li>
                    </ul>
                </div>
            </div>
        </div>
    </div>
@endif
@endsection

@section('scripts')
<script>
    // Add some interactive features
    document.addEventListener('DOMContentLoaded', function() {
        // Smooth scrolling for anchor links
        document.querySelectorAll('a[href^="#"]').forEach(anchor => {
            anchor.addEventListener('click', function (e) {
                e.preventDefault();
                const target = document.querySelector(this.getAttribute('href'));
                if (target) {
                    target.scrollIntoView({
                        behavior: 'smooth'
                    });
                }
            });
        });
        
        // Add animation to feature cards
        const cards = document.querySelectorAll('.feature-card');
        const observer = new IntersectionObserver((entries) => {
            entries.forEach(entry => {
                if (entry.isIntersecting) {
                    entry.target.style.opacity = '1';
                    entry.target.style.transform = 'translateY(0)';
                }
            });
        });
        
        cards.forEach(card => {
            card.style.opacity = '0';
            card.style.transform = 'translateY(20px)';
            card.style.transition = 'opacity 0.6s ease, transform 0.6s ease';
            observer.observe(card);
        });
    });
</script>
@endsection 