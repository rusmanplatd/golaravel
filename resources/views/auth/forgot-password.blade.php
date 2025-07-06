@extends('layouts.app')

@section('title', trans('auth.forgot_password'))

@section('content')
<div class="container">
    <div class="row justify-content-center">
        <div class="col-md-8 col-lg-5">
            <div class="card shadow">
                <div class="card-header bg-warning text-dark text-center">
                    <h4 class="mb-0">{{ trans('auth.forgot_password') }}</h4>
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
                        <p class="text-muted">{{ trans('auth.forgot_password_message') }}</p>
                    </div>
                    
                    <form method="POST" action="{{ url('/forgot-password') }}" id="forgotPasswordForm">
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
                            
                            <div class="form-text">
                                {{ trans('auth.forgot_password_help') }}
                            </div>
                        </div>
                        
                        <div class="d-grid gap-2">
                            <button type="submit" class="btn btn-warning btn-lg" id="forgotPasswordButton">
                                <span class="spinner-border spinner-border-sm d-none" role="status" id="forgotPasswordSpinner"></span>
                                {{ trans('auth.send_reset_link') }}
                            </button>
                        </div>
                    </form>
                    
                    <hr class="my-4">
                    
                    <div class="text-center">
                        <a href="{{ url('/login') }}" class="text-decoration-none">
                            <i class="fas fa-arrow-left me-1"></i>{{ trans('auth.back_to_login') }}
                        </a>
                    </div>
                    
                    <div class="text-center mt-3">
                        <p class="mb-0 text-muted small">
                            {{ trans('auth.no_account') }}
                            <a href="{{ url('/register') }}" class="text-decoration-none">
                                {{ trans('auth.register') }}
                            </a>
                        </p>
                    </div>
                </div>
            </div>
            
            <div class="card mt-4">
                <div class="card-body">
                    <h6 class="card-title">
                        <i class="fas fa-info-circle text-info me-2"></i>{{ trans('auth.password_reset_info') }}
                    </h6>
                    <ul class="list-unstyled mb-0 small text-muted">
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.reset_link_expires') }}</li>
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.reset_link_secure') }}</li>
                        <li><i class="fas fa-check text-success me-2"></i>{{ trans('auth.check_spam_folder') }}</li>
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
    // Form submission with loading state
    const forgotPasswordForm = document.getElementById('forgotPasswordForm');
    const forgotPasswordButton = document.getElementById('forgotPasswordButton');
    const forgotPasswordSpinner = document.getElementById('forgotPasswordSpinner');
    
    forgotPasswordForm.addEventListener('submit', function() {
        forgotPasswordButton.disabled = true;
        forgotPasswordSpinner.classList.remove('d-none');
        forgotPasswordButton.innerHTML = '<span class="spinner-border spinner-border-sm" role="status"></span> {{ trans("auth.sending") }}';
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
    
    emailInput.addEventListener('input', function() {
        if (this.classList.contains('is-invalid') && isValidEmail(this.value)) {
            this.classList.remove('is-invalid');
            this.classList.add('is-valid');
        }
    });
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

.fa-key {
    opacity: 0.7;
}
</style>
@endsection 