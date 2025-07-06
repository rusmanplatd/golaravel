@extends('layouts.app')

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
<div class="hero-section">
    <div class="container">
        <h1 class="display-4 fw-bold mb-4">{{ trans('messages.welcome', ['app' => config('app.name', 'GoLaravel')]) }}</h1>
        <p class="lead mb-4">A Laravel-inspired Go web framework that brings elegant syntax and powerful features to Go development.</p>
        
        @guest
            <div class="mt-4">
                <a href="{{ url('/register') }}" class="btn btn-light btn-lg me-3">{{ trans('auth.register') }}</a>
                <a href="{{ url('/login') }}" class="btn btn-outline-light btn-lg">{{ trans('auth.login') }}</a>
            </div>
        @else
            <div class="mt-4">
                <a href="{{ url('/dashboard') }}" class="btn btn-light btn-lg">{{ trans('navigation.dashboard') }}</a>
            </div>
        @endguest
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