@extends('layouts.app')

@section('title', trans('auth.change_password'))

@section('content')
<div class="container">
    <div class="row justify-content-center">
        <div class="col-md-8 col-lg-6">
            <div class="card shadow">
                <div class="card-header bg-warning text-dark text-center">
                    <h4 class="mb-0">{{ trans('auth.change_password') }}</h4>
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
                        <i class="fas fa-key fa-3x text-warning mb-3"></i>
                        <p class="text-muted">{{ trans('auth.change_password_message') }}</p>
                    </div>
                    
                    <form method="POST" action="{{ url('/auth/change-password') }}" id="changePasswordForm">
                        @csrf
                        
                        <div class="mb-3">
                            <label for="current_password" class="form-label">{{ trans('auth.current_password') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('current_password')) is-invalid @endif" 
                                       id="current_password" 
                                       name="current_password" 
                                       required
                                       autofocus
                                       placeholder="{{ trans('auth.current_password') }}">
                                <button class="btn btn-outline-secondary" type="button" id="toggleCurrentPassword">
                                    <i class="fas fa-eye" id="toggleCurrentIcon"></i>
                                </button>
                                
                                @if(errors().has('current_password'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('current_password') as $error)
                                            {{ $error }}
                                        @endforeach
                                    </div>
                                @endif
                            </div>
                        </div>
                        
                        <div class="mb-3">
                            <label for="new_password" class="form-label">{{ trans('auth.new_password') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('new_password')) is-invalid @endif" 
                                       id="new_password" 
                                       name="new_password" 
                                       required
                                       placeholder="{{ trans('auth.new_password') }}">
                                <button class="btn btn-outline-secondary" type="button" id="toggleNewPassword">
                                    <i class="fas fa-eye" id="toggleNewIcon"></i>
                                </button>
                                
                                @if(errors().has('new_password'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('new_password') as $error)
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
                            <button type="submit" class="btn btn-warning btn-lg text-white" id="changePasswordButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="changePasswordSpinner"></span>
                                {{ trans('auth.change_password') }}
                            </button>
                        </div>
                    </form>
                    
                    <hr class="my-4">
                    
                    <div class="text-center">
                        <a href="{{ url('/auth/profile') }}" class="text-decoration-none">
                            <i class="fas fa-arrow-left me-1"></i>{{ trans('auth.back_to_profile') }}
                        </a>
                    </div>
                    
                    <div class="text-center mt-3">
                        <a href="{{ url('/dashboard') }}" class="text-decoration-none">
                            <i class="fas fa-tachometer-alt me-1"></i>{{ trans('navigation.dashboard') }}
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
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.change_password_regularly') }}</li>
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
    const passwordToggles = [
        { toggle: 'toggleCurrentPassword', field: 'current_password', icon: 'toggleCurrentIcon' },
        { toggle: 'toggleNewPassword', field: 'new_password', icon: 'toggleNewIcon' },
        { toggle: 'togglePasswordConfirmation', field: 'password_confirmation', icon: 'toggleConfirmationIcon' }
    ];
    
    passwordToggles.forEach(item => {
        const toggleBtn = document.getElementById(item.toggle);
        const field = document.getElementById(item.field);
        const icon = document.getElementById(item.icon);
        
        if (toggleBtn && field && icon) {
            toggleBtn.addEventListener('click', function() {
                const type = field.getAttribute('type') === 'password' ? 'text' : 'password';
                field.setAttribute('type', type);
                
                if (type === 'password') {
                    icon.classList.remove('fa-eye-slash');
                    icon.classList.add('fa-eye');
                } else {
                    icon.classList.remove('fa-eye');
                    icon.classList.add('fa-eye-slash');
                }
            });
        }
    });
    
    // Form submission with loading state
    const form = document.getElementById('changePasswordForm');
    const button = document.getElementById('changePasswordButton');
    const spinner = document.getElementById('changePasswordSpinner');
    
    if (form && button && spinner) {
        form.addEventListener('submit', function() {
            button.disabled = true;
            spinner.classList.remove('d-none');
            button.innerHTML = spinner.outerHTML + ' {{ trans("auth.changing") }}...';
        });
    }
    
    // Password strength indicator
    const newPasswordField = document.getElementById('new_password');
    if (newPasswordField) {
        newPasswordField.addEventListener('input', function() {
            const password = this.value;
            const strengthIndicator = document.createElement('div');
            strengthIndicator.className = 'mt-2';
            
            // Remove existing indicator
            const existing = this.parentNode.parentNode.querySelector('.password-strength');
            if (existing) {
                existing.remove();
            }
            
            if (password.length > 0) {
                const strength = calculatePasswordStrength(password);
                strengthIndicator.className += ' password-strength';
                strengthIndicator.innerHTML = `
                    <div class="progress" style="height: 5px;">
                        <div class="progress-bar ${getStrengthColor(strength)}" 
                             role="progressbar" 
                             style="width: ${strength}%" 
                             aria-valuenow="${strength}" 
                             aria-valuemin="0" 
                             aria-valuemax="100">
                        </div>
                    </div>
                    <small class="text-muted">${getStrengthText(strength)}</small>
                `;
                this.parentNode.parentNode.appendChild(strengthIndicator);
            }
        });
    }
    
    function calculatePasswordStrength(password) {
        let strength = 0;
        
        // Length
        if (password.length >= 8) strength += 25;
        if (password.length >= 12) strength += 25;
        
        // Character types
        if (/[a-z]/.test(password)) strength += 10;
        if (/[A-Z]/.test(password)) strength += 10;
        if (/[0-9]/.test(password)) strength += 15;
        if (/[^A-Za-z0-9]/.test(password)) strength += 15;
        
        return Math.min(strength, 100);
    }
    
    function getStrengthColor(strength) {
        if (strength < 30) return 'bg-danger';
        if (strength < 60) return 'bg-warning';
        if (strength < 80) return 'bg-info';
        return 'bg-success';
    }
    
    function getStrengthText(strength) {
        if (strength < 30) return '{{ trans("auth.password_weak") }}';
        if (strength < 60) return '{{ trans("auth.password_fair") }}';
        if (strength < 80) return '{{ trans("auth.password_good") }}';
        return '{{ trans("auth.password_strong") }}';
    }
});
</script>
@endsection 