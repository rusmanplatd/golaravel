@extends('layouts.app')

@section('title', trans('auth.register'))

@section('content')
<div class="container">
    <div class="row justify-content-center">
        <div class="col-md-8 col-lg-6">
            <div class="card shadow">
                <div class="card-header bg-success text-white text-center">
                    <h4 class="mb-0">{{ trans('auth.register') }}</h4>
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
                    
                    <form method="POST" action="{{ url('/register') }}" id="registerForm">
                        @csrf
                        
                        <div class="mb-3">
                            <label for="name" class="form-label">{{ trans('auth.name') }}</label>
                            <input type="text" 
                                   class="form-control @if(errors().has('name')) is-invalid @endif" 
                                   id="name" 
                                   name="name" 
                                   value="{{ old('name') }}" 
                                   required 
                                   autofocus
                                   placeholder="{{ trans('auth.name') }}">
                            
                            @if(errors().has('name'))
                                <div class="invalid-feedback">
                                    @foreach(errors().get('name') as $error)
                                        {{ $error }}
                                    @endforeach
                                </div>
                            @endif
                        </div>
                        
                        <div class="mb-3">
                            <label for="email" class="form-label">{{ trans('auth.email') }}</label>
                            <input type="email" 
                                   class="form-control @if(errors().has('email')) is-invalid @endif" 
                                   id="email" 
                                   name="email" 
                                   value="{{ old('email') }}" 
                                   required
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
                            <div class="form-text">
                                {{ trans('auth.password_requirements') }}
                            </div>
                        </div>
                        
                        <div class="mb-3">
                            <label for="password_confirmation" class="form-label">{{ trans('auth.password_confirmation') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('password_confirmation')) is-invalid @endif" 
                                       id="password_confirmation" 
                                       name="password_confirmation" 
                                       required
                                       placeholder="{{ trans('auth.password_confirmation') }}">
                                <button class="btn btn-outline-secondary" type="button" id="togglePasswordConfirmation">
                                    <i class="fas fa-eye" id="toggleConfirmationIcon"></i>
                                </button>
                                
                                @if(errors().has('password_confirmation'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('password_confirmation') as $error)
                                            {{ $error }}
                                        @endforeach
                                    </div>
                                @endif
                            </div>
                        </div>
                        
                        <div class="mb-3 form-check">
                            <input type="checkbox" 
                                   class="form-check-input @if(errors().has('terms')) is-invalid @endif" 
                                   id="terms" 
                                   name="terms" 
                                   required
                                   {{ old('terms') ? 'checked' : '' }}>
                            <label class="form-check-label" for="terms">
                                {{ trans('auth.agree_to') }} 
                                <a href="{{ url('/terms') }}" target="_blank">{{ trans('auth.terms_of_service') }}</a> 
                                {{ trans('auth.and') }} 
                                <a href="{{ url('/privacy') }}" target="_blank">{{ trans('auth.privacy_policy') }}</a>
                            </label>
                            
                            @if(errors().has('terms'))
                                <div class="invalid-feedback">
                                    @foreach(errors().get('terms') as $error)
                                        {{ $error }}
                                    @endforeach
                                </div>
                            @endif
                        </div>
                        
                        <div class="d-grid gap-2">
                            <button type="submit" class="btn btn-success btn-lg" id="registerButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="registerSpinner"></span>
                                {{ trans('auth.register') }}
                            </button>
                        </div>
                    </form>
                    
                    <hr class="my-4">
                    
                    <div class="text-center">
                        <p class="mb-0">{{ trans('auth.already_have_account') }}
                            <a href="{{ url('/login') }}" class="text-decoration-none">
                                {{ trans('auth.login') }}
                            </a>
                        </p>
                    </div>
                </div>
            </div>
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
    
    // Password confirmation toggle functionality
    const togglePasswordConfirmation = document.getElementById('togglePasswordConfirmation');
    const passwordConfirmationField = document.getElementById('password_confirmation');
    const toggleConfirmationIcon = document.getElementById('toggleConfirmationIcon');
    
    togglePasswordConfirmation.addEventListener('click', function() {
        const type = passwordConfirmationField.getAttribute('type') === 'password' ? 'text' : 'password';
        passwordConfirmationField.setAttribute('type', type);
        
        if (type === 'password') {
            toggleConfirmationIcon.classList.remove('fa-eye-slash');
            toggleConfirmationIcon.classList.add('fa-eye');
        } else {
            toggleConfirmationIcon.classList.remove('fa-eye');
            toggleConfirmationIcon.classList.add('fa-eye-slash');
        }
    });
    
    // Password strength indicator
    const passwordInput = document.getElementById('password');
    const strengthIndicator = document.createElement('div');
    strengthIndicator.className = 'password-strength mt-2';
    passwordInput.parentNode.appendChild(strengthIndicator);
    
    passwordInput.addEventListener('input', function() {
        const password = this.value;
        const strength = calculatePasswordStrength(password);
        updateStrengthIndicator(strengthIndicator, strength);
    });
    
    // Form submission with loading state
    const registerForm = document.getElementById('registerForm');
    const registerButton = document.getElementById('registerButton');
    const registerSpinner = document.getElementById('registerSpinner');
    
    registerForm.addEventListener('submit', function() {
        registerButton.disabled = true;
        registerSpinner.classList.remove('d-none');
        registerButton.innerHTML = '<span class="spinner-border spinner-border-sm" role="status"></span> {{ trans("auth.registering") }}';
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
    
    // Real-time validation feedback
    const inputs = document.querySelectorAll('input[required]');
    inputs.forEach(input => {
        input.addEventListener('blur', function() {
            validateField(this);
        });
        
        input.addEventListener('input', function() {
            if (this.classList.contains('is-invalid')) {
                validateField(this);
            }
        });
    });
});

function calculatePasswordStrength(password) {
    let strength = 0;
    
    if (password.length >= 8) strength += 1;
    if (password.match(/[a-z]/)) strength += 1;
    if (password.match(/[A-Z]/)) strength += 1;
    if (password.match(/[0-9]/)) strength += 1;
    if (password.match(/[^a-zA-Z0-9]/)) strength += 1;
    
    return strength;
}

function updateStrengthIndicator(indicator, strength) {
    const levels = ['Very Weak', 'Weak', 'Fair', 'Good', 'Strong'];
    const colors = ['#dc3545', '#fd7e14', '#ffc107', '#198754', '#0d6efd'];
    
    indicator.innerHTML = `
        <div class="progress" style="height: 5px;">
            <div class="progress-bar" role="progressbar" 
                 style="width: ${(strength / 5) * 100}%; background-color: ${colors[strength - 1] || '#dc3545'}">
            </div>
        </div>
        <small class="text-muted">${levels[strength - 1] || 'Very Weak'}</small>
    `;
}

function validateField(field) {
    // Simple client-side validation
    if (field.hasAttribute('required') && !field.value.trim()) {
        field.classList.add('is-invalid');
        return false;
    }
    
    if (field.type === 'email' && field.value && !isValidEmail(field.value)) {
        field.classList.add('is-invalid');
        return false;
    }
    
    field.classList.remove('is-invalid');
    field.classList.add('is-valid');
    return true;
}

function isValidEmail(email) {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
}
</script>

<style>
.password-strength {
    margin-top: 0.5rem;
}

.is-valid {
    border-color: #198754;
}

.is-invalid {
    border-color: #dc3545;
}

.form-check-input:invalid {
    border-color: #dc3545;
}

.btn:disabled {
    opacity: 0.65;
    cursor: not-allowed;
}
</style>
@endsection 