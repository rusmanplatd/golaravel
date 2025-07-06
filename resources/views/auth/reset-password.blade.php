@extends('layouts.app')

@section('title', trans('auth.reset_password'))

@section('content')
<div class="container">
    <div class="row justify-content-center">
        <div class="col-md-8 col-lg-6">
            <div class="card shadow">
                <div class="card-header bg-info text-white text-center">
                    <h4 class="mb-0">{{ trans('auth.reset_password') }}</h4>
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
                    
                    <div class="text-center mb-4">
                        <i class="fas fa-lock fa-3x text-info mb-3"></i>
                        <p class="text-muted">{{ trans('auth.reset_password_message') }}</p>
                    </div>
                    
                    <form method="POST" action="{{ url('/reset-password') }}" id="resetPasswordForm">
                        @csrf
                        <input type="hidden" name="token" value="{{ token }}">
                        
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
                            <label for="password" class="form-label">{{ trans('auth.new_password') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('password')) is-invalid @endif" 
                                       id="password" 
                                       name="password" 
                                       required
                                       placeholder="{{ trans('auth.new_password') }}">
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
                        
                        <div class="d-grid gap-2">
                            <button type="submit" class="btn btn-info btn-lg text-white" id="resetPasswordButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="resetPasswordSpinner"></span>
                                {{ trans('auth.reset_password') }}
                            </button>
                        </div>
                    </form>
                    
                    <hr class="my-4">
                    
                    <div class="text-center">
                        <a href="{{ url('/login') }}" class="text-decoration-none">
                            <i class="fas fa-arrow-left me-1"></i>{{ trans('auth.back_to_login') }}
                        </a>
                    </div>
                </div>
            </div>
            
            <div class="card mt-4">
                <div class="card-body">
                    <h6 class="card-title">
                        <i class="fas fa-shield-alt text-success me-2"></i>{{ trans('auth.security_tips') }}
                    </h6>
                    <ul class="list-unstyled mb-0 small text-muted">
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.use_strong_password') }}</li>
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.avoid_common_passwords') }}</li>
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.dont_reuse_passwords') }}</li>
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.consider_password_manager') }}</li>
                    </ul>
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
        
        // Check password confirmation match
        const confirmationField = document.getElementById('password_confirmation');
        if (confirmationField.value && confirmationField.value !== password) {
            confirmationField.classList.add('is-invalid');
        } else if (confirmationField.value === password) {
            confirmationField.classList.remove('is-invalid');
            confirmationField.classList.add('is-valid');
        }
    });
    
    // Password confirmation validation
    const passwordConfirmationInput = document.getElementById('password_confirmation');
    passwordConfirmationInput.addEventListener('input', function() {
        const password = passwordInput.value;
        if (this.value && this.value !== password) {
            this.classList.add('is-invalid');
        } else if (this.value === password) {
            this.classList.remove('is-invalid');
            this.classList.add('is-valid');
        }
    });
    
    // Form submission with loading state
    const resetPasswordForm = document.getElementById('resetPasswordForm');
    const resetPasswordButton = document.getElementById('resetPasswordButton');
    const resetPasswordSpinner = document.getElementById('resetPasswordSpinner');
    
    resetPasswordForm.addEventListener('submit', function() {
        resetPasswordButton.disabled = true;
        resetPasswordSpinner.classList.remove('d-none');
        resetPasswordButton.innerHTML = '<span class="spinner-border spinner-border-sm" role="status"></span> {{ trans("auth.resetting") }}';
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

.btn:disabled {
    opacity: 0.65;
    cursor: not-allowed;
}

.card {
    border: none;
    border-radius: 15px;
}

.card-header {
    border-radius: 15px 15px 0 0;
}

.fa-lock {
    opacity: 0.7;
}
</style>
@endsection 