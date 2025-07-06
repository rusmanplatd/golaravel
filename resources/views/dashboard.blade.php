@extends('layouts.app')

@section('title', trans('navigation.dashboard'))

@section('content')
<div class="container">
    <div class="row">
        <div class="col-12">
            <div class="d-flex justify-content-between align-items-center mb-4">
                <div>
                    <h1 class="h3 mb-0">{{ trans('navigation.dashboard') }}</h1>
                    <p class="text-muted mb-0">{{ trans('dashboard.welcome_back') }}, {{ user.name }}!</p>
                </div>
                <div>
                    <span class="badge bg-success">{{ trans('auth.online') }}</span>
                </div>
            </div>
        </div>
    </div>
    
    <!-- Quick Stats -->
    <div class="row mb-4">
        <div class="col-md-3 mb-3">
            <div class="card bg-primary text-white h-100">
                <div class="card-body">
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <h6 class="card-title mb-0">{{ trans('dashboard.account_status') }}</h6>
                            @if(user.is_active)
                                <h4 class="mb-0">{{ trans('auth.active') }}</h4>
                            @else
                                <h4 class="mb-0">{{ trans('auth.inactive') }}</h4>
                            @endif
                        </div>
                        <i class="fas fa-user-check fa-2x opacity-75"></i>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="col-md-3 mb-3">
            <div class="card bg-success text-white h-100">
                <div class="card-body">
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <h6 class="card-title mb-0">{{ trans('dashboard.email_status') }}</h6>
                            @if(user.email_verified_at)
                                <h4 class="mb-0">{{ trans('auth.verified') }}</h4>
                            @else
                                <h4 class="mb-0">{{ trans('auth.unverified') }}</h4>
                            @endif
                        </div>
                        <i class="fas fa-envelope-check fa-2x opacity-75"></i>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="col-md-3 mb-3">
            <div class="card bg-info text-white h-100">
                <div class="card-body">
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <h6 class="card-title mb-0">{{ trans('dashboard.member_since') }}</h6>
                            <h4 class="mb-0">{{ formatDate(user.created_at, 'M Y') }}</h4>
                        </div>
                        <i class="fas fa-calendar fa-2x opacity-75"></i>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="col-md-3 mb-3">
            <div class="card bg-warning text-dark h-100">
                <div class="card-body">
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <h6 class="card-title mb-0">{{ trans('dashboard.last_login') }}</h6>
                            @if(user.last_login_at)
                                <h4 class="mb-0">{{ formatDate(user.last_login_at, 'M j') }}</h4>
                            @else
                                <h4 class="mb-0">{{ trans('dashboard.first_time') }}</h4>
                            @endif
                        </div>
                        <i class="fas fa-clock fa-2x opacity-75"></i>
                    </div>
                </div>
            </div>
        </div>
    </div>
    
    <div class="row">
        <!-- Main Content -->
        <div class="col-md-8">
            <!-- Welcome Card -->
            <div class="card shadow mb-4">
                <div class="card-header bg-primary text-white">
                    <h5 class="mb-0">
                        <i class="fas fa-home me-2"></i>{{ trans('dashboard.welcome') }}
                    </h5>
                </div>
                
                <div class="card-body">
                    @if(!user.email_verified_at)
                        <div class="alert alert-warning" role="alert">
                            <h6 class="alert-heading">
                                <i class="fas fa-exclamation-triangle me-2"></i>{{ trans('dashboard.verify_email_title') }}
                            </h6>
                            <p class="mb-2">{{ trans('dashboard.verify_email_message') }}</p>
                            <a href="{{ url('/email/resend') }}" class="btn btn-warning btn-sm">
                                {{ trans('auth.resend_verification') }}
                            </a>
                        </div>
                    @endif
                    
                    <h6>{{ trans('dashboard.getting_started') }}</h6>
                    <p class="text-muted">{{ trans('dashboard.getting_started_message') }}</p>
                    
                    <div class="row">
                        <div class="col-md-6">
                            <div class="list-group list-group-flush">
                                <div class="list-group-item d-flex align-items-center">
                                    @if(user.email_verified_at)
                                        <i class="fas fa-check-circle text-success me-3"></i>
                                    @else
                                        <i class="fas fa-circle text-muted me-3"></i>
                                    @endif
                                    <span>{{ trans('dashboard.verify_email') }}</span>
                                </div>
                                
                                <div class="list-group-item d-flex align-items-center">
                                    <i class="fas fa-check-circle text-success me-3"></i>
                                    <span>{{ trans('dashboard.complete_profile') }}</span>
                                </div>
                                
                                <div class="list-group-item d-flex align-items-center">
                                    <i class="fas fa-circle text-muted me-3"></i>
                                    <span>{{ trans('dashboard.explore_features') }}</span>
                                </div>
                            </div>
                        </div>
                        
                        <div class="col-md-6">
                            <div class="text-center">
                                <i class="fas fa-rocket fa-4x text-primary mb-3"></i>
                                <h6>{{ trans('dashboard.ready_to_start') }}</h6>
                                <p class="text-muted small">{{ trans('dashboard.ready_message') }}</p>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            
            <!-- Recent Activity -->
            <div class="card shadow">
                <div class="card-header bg-secondary text-white">
                    <h5 class="mb-0">
                        <i class="fas fa-history me-2"></i>{{ trans('dashboard.recent_activity') }}
                    </h5>
                </div>
                
                <div class="card-body">
                    <div class="timeline">
                        <div class="timeline-item">
                            <div class="timeline-marker bg-success"></div>
                            <div class="timeline-content">
                                <h6 class="mb-1">{{ trans('dashboard.account_created') }}</h6>
                                <p class="text-muted mb-0 small">{{ formatDate(user.created_at, 'F j, Y \a\t g:i A') }}</p>
                            </div>
                        </div>
                        
                        @if(user.email_verified_at)
                            <div class="timeline-item">
                                <div class="timeline-marker bg-info"></div>
                                <div class="timeline-content">
                                    <h6 class="mb-1">{{ trans('dashboard.email_verified') }}</h6>
                                    <p class="text-muted mb-0 small">{{ formatDate(user.email_verified_at, 'F j, Y \a\t g:i A') }}</p>
                                </div>
                            </div>
                        @endif
                        
                        @if(user.last_login_at)
                            <div class="timeline-item">
                                <div class="timeline-marker bg-primary"></div>
                                <div class="timeline-content">
                                    <h6 class="mb-1">{{ trans('dashboard.last_login') }}</h6>
                                    <p class="text-muted mb-0 small">{{ formatDate(user.last_login_at, 'F j, Y \a\t g:i A') }}</p>
                                </div>
                            </div>
                        @endif
                    </div>
                </div>
            </div>
        </div>
        
        <!-- Sidebar -->
        <div class="col-md-4">
            <!-- User Profile Card -->
            <div class="card shadow mb-4">
                <div class="card-body text-center">
                    <div class="mb-3">
                        @if(user.avatar)
                            <img src="{{ user.avatar }}" alt="{{ user.name }}" class="rounded-circle mb-3" width="80" height="80">
                        @else
                            <div class="bg-primary text-white rounded-circle d-inline-flex align-items-center justify-content-center mb-3" style="width: 80px; height: 80px;">
                                <i class="fas fa-user fa-2x"></i>
                            </div>
                        @endif
                    </div>
                    
                    <h5 class="card-title">{{ user.name }}</h5>
                    <p class="card-text text-muted">{{ user.email }}</p>
                    
                    @if(user.roles && len(user.roles) > 0)
                        <div class="mb-3">
                            @foreach(user.roles as $role)
                                <span class="badge bg-primary me-1">{{ formatRole(role.name) }}</span>
                            @endforeach
                        </div>
                    @endif
                    
                    <div class="d-grid gap-2">
                        <a href="{{ url('/profile') }}" class="btn btn-outline-primary btn-sm">
                            <i class="fas fa-edit me-1"></i>{{ trans('auth.edit_profile') }}
                        </a>
                    </div>
                </div>
            </div>
            
            <!-- Quick Actions -->
            <div class="card shadow mb-4">
                <div class="card-header bg-dark text-white">
                    <h6 class="mb-0">
                        <i class="fas fa-bolt me-2"></i>{{ trans('dashboard.quick_actions') }}
                    </h6>
                </div>
                
                <div class="card-body">
                    <div class="d-grid gap-2">
                        @if(!user.email_verified_at)
                            <a href="{{ url('/email/resend') }}" class="btn btn-outline-warning btn-sm">
                                <i class="fas fa-envelope me-1"></i>{{ trans('auth.verify_email') }}
                            </a>
                        @endif
                        
                        <a href="{{ url('/profile') }}" class="btn btn-outline-primary btn-sm">
                            <i class="fas fa-user-edit me-1"></i>{{ trans('auth.update_profile') }}
                        </a>
                        
                        <a href="{{ url('/change-password') }}" class="btn btn-outline-warning btn-sm">
                            <i class="fas fa-key me-1"></i>{{ trans('auth.change_password') }}
                        </a>
                        
                        <hr class="my-2">
                        
                        <form method="POST" action="{{ url('/logout') }}" class="d-inline">
                            @csrf
                            <button type="submit" class="btn btn-outline-danger btn-sm w-100">
                                <i class="fas fa-sign-out-alt me-1"></i>{{ trans('auth.logout') }}
                            </button>
                        </form>
                    </div>
                </div>
            </div>
            
            <!-- System Info -->
            <div class="card shadow">
                <div class="card-header bg-info text-white">
                    <h6 class="mb-0">
                        <i class="fas fa-info-circle me-2"></i>{{ trans('dashboard.system_info') }}
                    </h6>
                </div>
                
                <div class="card-body">
                    <ul class="list-unstyled mb-0 small">
                        <li class="d-flex justify-content-between mb-1">
                            <span>{{ trans('dashboard.app_version') }}:</span>
                            <span class="text-muted">v1.0.0</span>
                        </li>
                        <li class="d-flex justify-content-between mb-1">
                            <span>{{ trans('dashboard.framework') }}:</span>
                            <span class="text-muted">GoLaravel</span>
                        </li>
                        <li class="d-flex justify-content-between mb-1">
                            <span>{{ trans('dashboard.environment') }}:</span>
                            <span class="text-muted">{{ config('app.env', 'production') }}</span>
                        </li>
                        <li class="d-flex justify-content-between">
                            <span>{{ trans('dashboard.server_time') }}:</span>
                            <span class="text-muted">{{ now() }}</span>
                        </li>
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
    // Auto-dismiss alerts after 10 seconds
    const alerts = document.querySelectorAll('.alert');
    alerts.forEach(alert => {
        setTimeout(() => {
            if (alert.classList.contains('show')) {
                alert.classList.remove('show');
                setTimeout(() => alert.remove(), 150);
            }
        }, 10000);
    });
    
    // Add some interactive elements
    const cards = document.querySelectorAll('.card');
    cards.forEach(card => {
        card.addEventListener('mouseenter', function() {
            this.style.transform = 'translateY(-2px)';
            this.style.transition = 'transform 0.2s ease-in-out';
        });
        
        card.addEventListener('mouseleave', function() {
            this.style.transform = 'translateY(0)';
        });
    });
});
</script>

<style>
.timeline {
    position: relative;
    padding-left: 30px;
}

.timeline::before {
    content: '';
    position: absolute;
    left: 15px;
    top: 0;
    bottom: 0;
    width: 2px;
    background: #e9ecef;
}

.timeline-item {
    position: relative;
    margin-bottom: 20px;
}

.timeline-marker {
    position: absolute;
    left: -22px;
    top: 0;
    width: 12px;
    height: 12px;
    border-radius: 50%;
    border: 2px solid #fff;
    box-shadow: 0 0 0 2px #e9ecef;
}

.timeline-content {
    padding-left: 20px;
}

.card {
    border: none;
    border-radius: 15px;
    transition: transform 0.2s ease-in-out;
}

.card-header {
    border-radius: 15px 15px 0 0;
}

.opacity-75 {
    opacity: 0.75;
}

.badge {
    font-size: 0.8em;
}

.btn-sm {
    font-size: 0.875rem;
}
</style>
@endsection 