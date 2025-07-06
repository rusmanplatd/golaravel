@extends('layouts.app')

@section('title', trans('auth.login'))

@section('content')
<div class="container">
    <div class="row justify-content-center">
        <div class="col-md-8 col-lg-6">
            <div class="card shadow">
                <div class="card-header bg-primary text-white text-center">
                    <h4 class="mb-0">{{ trans('auth.login') }}</h4>
                </div>
                
                <div class="card-body p-4">
                    @if(session('error'))
                        <div class="alert alert-danger alert-dismissible fade show" role="alert">
                            {{ session('error') }}
                            <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
                        </div>
                    @endif
                    
                    @if(session('success'))
                        <div class="alert alert-success alert-dismissible fade show" role="alert">
                            {{ session('success') }}
                            <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
                        </div>
                    @endif
                    
                    <form method="POST" action="{{ url('/login') }}" id="loginForm">
                        @csrf
                        
                        <div class="mb-3">
                            <label for="email" class="form-label">{{ trans('auth.email') }}</label>
                            <input type="email" 
                                   class="form-control @if(errors().has('email')) is-invalid @endif" 
                                   id="email" 
                                   name="email" 
                                   value="{{ old('email') }}" 
                                   required 
                                   autofocus
                                   placeholder="{{ trans('auth.email') }}">
                            
                            @if(errors().has('email'))
                                <div class="invalid-feedback">
                                    @foreach(errors().get('email') as $error)
                                        {{ $error }}
                                    @endforeach
                                </div>
                            @endif
                        </div>
                        
                        <div class="mb-3">
                            <label for="password" class="form-label">{{ trans('auth.password_field') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('password')) is-invalid @endif" 
                                       id="password" 
                                       name="password" 
                                       required
                                       placeholder="{{ trans('auth.password_field') }}">
                                <button class="btn btn-outline-secondary" type="button" id="togglePassword">
                                    <i class="fas fa-eye" id="toggleIcon"></i>
                                </button>
                                
                                @if(errors().has('password'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('password') as $error)
                                            {{ $error }}
                                        @endforeach
                                    </div>
                                @endif
                            </div>
                        </div>
                        
                        <div class="mb-3 form-check">
                            <input type="checkbox" 
                                   class="form-check-input" 
                                   id="remember" 
                                   name="remember" 
                                   {{ old('remember') ? 'checked' : '' }}>
                            <label class="form-check-label" for="remember">
                                {{ trans('auth.remember_me') }}
                            </label>
                        </div>
                        
                        <div class="d-grid gap-2">
                            <button type="submit" class="btn btn-primary btn-lg" id="loginButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="loginSpinner"></span>
                                {{ trans('auth.login') }}
                            </button>
                        </div>
                    </form>
                    
                    <hr class="my-4">
                    
                    <div class="text-center">
                        <a href="{{ url('/password/reset') }}" class="text-decoration-none">
                            {{ trans('auth.forgot_password') }}
                        </a>
                    </div>
                    
                    @guest
                        <div class="text-center mt-3">
                            <p class="mb-0">{{ trans('auth.no_account') }}
                                <a href="{{ url('/register') }}" class="text-decoration-none">
                                    {{ trans('auth.register') }}
                                </a>
                            </p>
                        </div>
                    @endguest
                </div>
            </div>
            
            @if(config('app.env') !== 'production')
                <div class="card mt-4">
                    <div class="card-header bg-info text-white">
                        <h6 class="mb-0">{{ trans('messages.demo_credentials') }}</h6>
                    </div>
                    <div class="card-body">
                        <div class="row">
                            <div class="col-md-6">
                                <h6>{{ trans('messages.admin_user') }}</h6>
                                <p class="mb-1"><strong>{{ trans('auth.email') }}:</strong> admin@golaravel.com</p>
                                <p class="mb-0"><strong>{{ trans('auth.password_field') }}:</strong> password</p>
                            </div>
                            <div class="col-md-6">
                                <h6>{{ trans('messages.regular_user') }}</h6>
                                <p class="mb-1"><strong>{{ trans('auth.email') }}:</strong> user@golaravel.com</p>
                                <p class="mb-0"><strong>{{ trans('auth.password_field') }}:</strong> password</p>
                            </div>
                        </div>
                        
                        <div class="mt-3">
                            <button type="button" class="btn btn-sm btn-outline-primary" onclick="fillDemo('admin')">
                                {{ trans('messages.fill_admin') }}
                            </button>
                            <button type="button" class="btn btn-sm btn-outline-secondary" onclick="fillDemo('user')">
                                {{ trans('messages.fill_user') }}
                            </button>
                        </div>
                    </div>
                </div>
            @endif
        </div>
    </div>
</div>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Password toggle functionality
    const togglePassword = document.getElementById('togglePassword');
    const passwordField = document.getElementById('password');
    const toggleIcon = document.getElementById('toggleIcon');
    
    togglePassword.addEventListener('click', function() {
        const type = passwordField.getAttribute('type') === 'password' ? 'text' : 'password';
        passwordField.setAttribute('type', type);
        
        if (type === 'password') {
            toggleIcon.classList.remove('fa-eye-slash');
            toggleIcon.classList.add('fa-eye');
        } else {
            toggleIcon.classList.remove('fa-eye');
            toggleIcon.classList.add('fa-eye-slash');
        }
    });
    
    // Form submission with loading state
    const loginForm = document.getElementById('loginForm');
    const loginButton = document.getElementById('loginButton');
    const loginSpinner = document.getElementById('loginSpinner');
    
    loginForm.addEventListener('submit', function() {
        loginButton.disabled = true;
        loginSpinner.classList.remove('d-none');
        loginButton.innerHTML = '<span class="spinner-border spinner-border-sm" role="status"></span> {{ trans("auth.logging_in") }}';
    });
    
    // Auto-dismiss alerts after 5 seconds
    const alerts = document.querySelectorAll('.alert');
    alerts.forEach(alert => {
        setTimeout(() => {
            if (alert.classList.contains('show')) {
                alert.classList.remove('show');
                setTimeout(() => alert.remove(), 150);
            }
        }, 5000);
    });
});

@if(config('app.env') !== 'production')
// Demo credential filling
function fillDemo(type) {
    const emailField = document.getElementById('email');
    const passwordField = document.getElementById('password');
    
    if (type === 'admin') {
        emailField.value = 'admin@golaravel.com';
        passwordField.value = 'password';
    } else {
        emailField.value = 'user@golaravel.com';
        passwordField.value = 'password';
    }
    
    // Add visual feedback
    emailField.classList.add('bg-light');
    passwordField.classList.add('bg-light');
    
    setTimeout(() => {
        emailField.classList.remove('bg-light');
        passwordField.classList.remove('bg-light');
    }, 1000);
}
@endif
</script>
@endsection 