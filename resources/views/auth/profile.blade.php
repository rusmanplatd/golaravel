@extends('layouts.app')

@section('title', trans('auth.profile'))

@section('content')
<div class="container">
    <div class="row">
        <!-- Profile Information -->
        <div class="col-md-8">
            <div class="card shadow">
                <div class="card-header bg-primary text-white">
                    <h5 class="mb-0">
                        <i class="fas fa-user me-2"></i>{{ trans('auth.profile_information') }}
                    </h5>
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
                    
                    <form method="POST" action="{{ url('/profile') }}" id="profileForm">
                        @csrf
                        @method('PUT')
                        
                        <div class="row">
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="name" class="form-label">{{ trans('auth.name') }}</label>
                                    <input type="text" 
                                           class="form-control @if(errors().has('name')) is-invalid @endif" 
                                           id="name" 
                                           name="name" 
                                           value="{{ old('name', user.name) }}" 
                                           required
                                           placeholder="{{ trans('auth.name') }}">
                                    
                                    @if(errors().has('name'))
                                        <div class="invalid-feedback">
                                            @foreach(errors().get('name') as $error)
                                                {{ $error }}
                                            @endforeach
                                        </div>
                                    @endif
                                </div>
                            </div>
                            
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="email" class="form-label">{{ trans('auth.email') }}</label>
                                    <input type="email" 
                                           class="form-control @if(errors().has('email')) is-invalid @endif" 
                                           id="email" 
                                           name="email" 
                                           value="{{ old('email', user.email) }}" 
                                           required
                                           placeholder="{{ trans('auth.email') }}">
                                    
                                    @if(errors().has('email'))
                                        <div class="invalid-feedback">
                                            @foreach(errors().get('email') as $error)
                                                {{ $error }}
                                            @endforeach
                                        </div>
                                    @endif
                                    
                                    @if(!user.email_verified_at)
                                        <div class="form-text text-warning">
                                            <i class="fas fa-exclamation-triangle me-1"></i>
                                            {{ trans('auth.email_not_verified') }}
                                            <a href="{{ url('/email/resend') }}" class="text-warning">{{ trans('auth.resend_verification') }}</a>
                                        </div>
                                    @else
                                        <div class="form-text text-success">
                                            <i class="fas fa-check-circle me-1"></i>
                                            {{ trans('auth.email_verified') }}
                                        </div>
                                    @endif
                                </div>
                            </div>
                        </div>
                        
                        <div class="d-flex justify-content-between">
                            <button type="submit" class="btn btn-primary" id="profileButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="profileSpinner"></span>
                                {{ trans('auth.update_profile') }}
                            </button>
                            
                            <a href="{{ url('/dashboard') }}" class="btn btn-outline-secondary">
                                {{ trans('auth.cancel') }}
                            </a>
                        </div>
                    </form>
                </div>
            </div>
            
            <!-- Change Password -->
            <div class="card shadow mt-4">
                <div class="card-header bg-warning text-dark">
                    <h5 class="mb-0">
                        <i class="fas fa-lock me-2"></i>{{ trans('auth.change_password') }}
                    </h5>
                </div>
                
                <div class="card-body p-4">
                    <form method="POST" action="{{ url('/change-password') }}" id="changePasswordForm">
                        @csrf
                        
                        <div class="mb-3">
                            <label for="current_password" class="form-label">{{ trans('auth.current_password') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('current_password')) is-invalid @endif" 
                                       id="current_password" 
                                       name="current_password" 
                                       required
                                       placeholder="{{ trans('auth.current_password') }}">
                                <button class="btn btn-outline-secondary" type="button" id="toggleCurrentPassword">
                                    <i class="fas fa-eye"></i>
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
                                    <i class="fas fa-eye"></i>
                                </button>
                                
                                @if(errors().has('new_password'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('new_password') as $error)
                                            {{ $error }}
                                        @endforeach
                                    </div>
                                @endif
                            </div>
                        </div>
                        
                        <div class="mb-3">
                            <label for="new_password_confirmation" class="form-label">{{ trans('auth.new_password_confirmation') }}</label>
                            <div class="input-group">
                                <input type="password" 
                                       class="form-control @if(errors().has('new_password_confirmation')) is-invalid @endif" 
                                       id="new_password_confirmation" 
                                       name="new_password_confirmation" 
                                       required
                                       placeholder="{{ trans('auth.new_password_confirmation') }}">
                                <button class="btn btn-outline-secondary" type="button" id="toggleNewPasswordConfirmation">
                                    <i class="fas fa-eye"></i>
                                </button>
                                
                                @if(errors().has('new_password_confirmation'))
                                    <div class="invalid-feedback">
                                        @foreach(errors().get('new_password_confirmation') as $error)
                                            {{ $error }}
                                        @endforeach
                                    </div>
                                @endif
                            </div>
                        </div>
                        
                        <button type="submit" class="btn btn-warning" id="changePasswordButton">
                            <span class="spinner-border spinner-border-sm d-none" role="status" id="changePasswordSpinner"></span>
                            {{ trans('auth.change_password') }}
                        </button>
                    </form>
                </div>
            </div>
        </div>
        
        <!-- Sidebar -->
        <div class="col-md-4">
            <!-- Account Status -->
            <div class="card shadow">
                <div class="card-header bg-info text-white">
                    <h6 class="mb-0">
                        <i class="fas fa-info-circle me-2"></i>{{ trans('auth.account_status') }}
                    </h6>
                </div>
                
                <div class="card-body">
                    <ul class="list-unstyled mb-0">
                        <li class="d-flex justify-content-between align-items-center mb-2">
                            <span>{{ trans('auth.status') }}:</span>
                            @if(user.is_active)
                                <span class="badge bg-success">{{ trans('auth.active') }}</span>
                            @else
                                <span class="badge bg-danger">{{ trans('auth.inactive') }}</span>
                            @endif
                        </li>
                        
                        <li class="d-flex justify-content-between align-items-center mb-2">
                            <span>{{ trans('auth.email_status') }}:</span>
                            @if(user.email_verified_at)
                                <span class="badge bg-success">{{ trans('auth.verified') }}</span>
                            @else
                                <span class="badge bg-warning">{{ trans('auth.unverified') }}</span>
                            @endif
                        </li>
                        
                        <li class="d-flex justify-content-between align-items-center mb-2">
                            <span>{{ trans('auth.member_since') }}:</span>
                            <small class="text-muted">{{ formatDate(user.created_at, 'M j, Y') }}</small>
                        </li>
                        
                        @if(user.last_login_at)
                            <li class="d-flex justify-content-between align-items-center">
                                <span>{{ trans('auth.last_login') }}:</span>
                                <small class="text-muted">{{ formatDate(user.last_login_at, 'M j, Y H:i') }}</small>
                            </li>
                        @endif
                    </ul>
                </div>
            </div>
            
            <!-- User Roles -->
            @if(user.roles && len(user.roles) > 0)
                <div class="card shadow mt-4">
                    <div class="card-header bg-secondary text-white">
                        <h6 class="mb-0">
                            <i class="fas fa-users me-2"></i>{{ trans('auth.roles') }}
                        </h6>
                    </div>
                    
                    <div class="card-body">
                        @foreach(user.roles as $role)
                            <span class="badge bg-primary me-1 mb-1">{{ formatRole(role.name) }}</span>
                        @endforeach
                    </div>
                </div>
            @endif
            
            <!-- Quick Actions -->
            <div class="card shadow mt-4">
                <div class="card-header bg-dark text-white">
                    <h6 class="mb-0">
                        <i class="fas fa-bolt me-2"></i>{{ trans('auth.quick_actions') }}
                    </h6>
                </div>
                
                <div class="card-body">
                    <div class="d-grid gap-2">
                        @if(!user.email_verified_at)
                            <a href="{{ url('/email/resend') }}" class="btn btn-outline-warning btn-sm">
                                <i class="fas fa-envelope me-1"></i>{{ trans('auth.verify_email') }}
                            </a>
                        @endif
                        
                        <a href="{{ url('/dashboard') }}" class="btn btn-outline-primary btn-sm">
                            <i class="fas fa-tachometer-alt me-1"></i>{{ trans('navigation.dashboard') }}
                        </a>
                        
                        <form method="POST" action="{{ url('/logout') }}" class="d-inline">
                            @csrf
                            <button type="submit" class="btn btn-outline-danger btn-sm w-100">
                                <i class="fas fa-sign-out-alt me-1"></i>{{ trans('auth.logout') }}
                            </button>
                        </form>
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
    // Password toggle functionality for all password fields
    const passwordToggles = [
        { toggle: 'toggleCurrentPassword', field: 'current_password' },
        { toggle: 'toggleNewPassword', field: 'new_password' },
        { toggle: 'toggleNewPasswordConfirmation', field: 'new_password_confirmation' }
    ];
    
    passwordToggles.forEach(item => {
        const toggleBtn = document.getElementById(item.toggle);
        const field = document.getElementById(item.field);
        const icon = toggleBtn.querySelector('i');
        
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
    });
    
    // Form submission with loading states
    const forms = [
        { form: 'profileForm', button: 'profileButton', spinner: 'profileSpinner', text: '{{ trans("auth.updating") }}' },
        { form: 'changePasswordForm', button: 'changePasswordButton', spinner: 'changePasswordSpinner', text: '{{ trans("auth.changing") }}' }
    ];
    
    forms.forEach(item => {
        const form = document.getElementById(item.form);
        const button = document.getElementById(item.button);
        const spinner = document.getElementById(item.spinner);
        
        if (form && button && spinner) {
            form.addEventListener('submit', function() {
                button.disabled = true;
                spinner.classList.remove('d-none');
                button.innerHTML = `<span class="spinner-border spinner-border-sm" role="status"></span> ${item.text}`;
            });
        }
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
    
    // Email validation
    const emailInput = document.getElementById('email');
    emailInput.addEventListener('blur', function() {
        if (this.value && !isValidEmail(this.value)) {
            this.classList.add('is-invalid');
        } else if (this.value) {
            this.classList.remove('is-invalid');
            this.classList.add('is-valid');
        }
    });
    
    // Password confirmation validation
    const newPassword = document.getElementById('new_password');
    const newPasswordConfirmation = document.getElementById('new_password_confirmation');
    
    if (newPassword && newPasswordConfirmation) {
        [newPassword, newPasswordConfirmation].forEach(field => {
            field.addEventListener('input', function() {
                if (newPassword.value && newPasswordConfirmation.value) {
                    if (newPassword.value !== newPasswordConfirmation.value) {
                        newPasswordConfirmation.classList.add('is-invalid');
                    } else {
                        newPasswordConfirmation.classList.remove('is-invalid');
                        newPasswordConfirmation.classList.add('is-valid');
                    }
                }
            });
        });
    }
});

function isValidEmail(email) {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
}
</script>

<style>
.btn:disabled {
    opacity: 0.65;
    cursor: not-allowed;
}

.is-valid {
    border-color: #198754;
}

.is-invalid {
    border-color: #dc3545;
}

.card {
    border: none;
    border-radius: 15px;
}

.card-header {
    border-radius: 15px 15px 0 0;
}

.badge {
    font-size: 0.8em;
}
</style>
@endsection 