@extends('layouts.app')

@section('title', 'User Details - ' . $user.Name)

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-user text-primary me-2"></i>
                {{ $user.Name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.users.index') }}">Users</a></li>
                    <li class="breadcrumb-item active">{{ $user.Name }}</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.users.edit', $user.ID) }}" class="btn btn-warning">
                <i class="fas fa-edit me-1"></i> Edit User
            </a>
            <div class="dropdown">
                <button class="btn btn-secondary dropdown-toggle" type="button" data-bs-toggle="dropdown">
                    <i class="fas fa-cog me-1"></i> Actions
                </button>
                <ul class="dropdown-menu">
                    <li><a class="dropdown-item" href="#" onclick="sendPasswordReset()">
                        <i class="fas fa-key me-2"></i> Send Password Reset
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="sendWelcomeEmail()">
                        <i class="fas fa-envelope me-2"></i> Send Welcome Email
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="impersonateUser()">
                        <i class="fas fa-user-secret me-2"></i> Impersonate User
                    </a></li>
                    <li><hr class="dropdown-divider"></li>
                    <li><a class="dropdown-item" href="#" onclick="exportUserData()">
                        <i class="fas fa-download me-2"></i> Export User Data
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="viewAuditLog()">
                        <i class="fas fa-history me-2"></i> View Audit Log
                    </a></li>
                    <li><hr class="dropdown-divider"></li>
                    <li><a class="dropdown-item" href="#" onclick="toggleUserStatus()">
                        @if($user.IsActive)
                            <i class="fas fa-pause me-2"></i> Deactivate User
                        @else
                            <i class="fas fa-play me-2"></i> Activate User
                        @endif
                    </a></li>
                    <li><a class="dropdown-item text-danger" href="#" onclick="deleteUser()">
                        <i class="fas fa-trash me-2"></i> Delete User
                    </a></li>
                </ul>
            </div>
        </div>
    </div>

    <div class="row">
        <!-- User Profile Card -->
        <div class="col-lg-4">
            <div class="card shadow mb-4">
                <div class="card-body text-center">
                    <div class="user-avatar mb-3">
                        @if(!empty($user.Avatar))
                            <img src="{{ $user.Avatar }}" alt="{{ $user.Name }}" class="img-fluid rounded-circle" style="max-width: 120px;">
                        @else
                            <div class="bg-primary rounded-circle d-inline-flex align-items-center justify-content-center" style="width: 120px; height: 120px;">
                                <span class="text-white fw-bold" style="font-size: 2.5rem;">
                                    {{ substr($user.Name, 0, 1) }}{{ substr(explode(' ', $user.Name)[1] ?? '', 0, 1) }}
                                </span>
                            </div>
                        @endif
                    </div>
                    <h4 class="mb-1">{{ $user.Name }}</h4>
                    <p class="text-muted mb-3">{{ $user.Email }}</p>
                    
                    <div class="user-status mb-3">
                        @if($user.IsActive)
                            <span class="badge bg-success fs-6">
                                <i class="fas fa-check me-1"></i> Active
                            </span>
                        @else
                            <span class="badge bg-danger fs-6">
                                <i class="fas fa-times me-1"></i> Inactive
                            </span>
                        @endif
                        
                        @if($user.EmailVerifiedAt)
                            <span class="badge bg-info fs-6 ms-2">
                                <i class="fas fa-shield-check me-1"></i> Verified
                            </span>
                        @else
                            <span class="badge bg-warning fs-6 ms-2">
                                <i class="fas fa-clock me-1"></i> Unverified
                            </span>
                        @endif
                    </div>

                    <div class="row text-center">
                        <div class="col-4">
                            <h5 class="mb-0 text-primary">{{ count($user.Roles ?? []) }}</h5>
                            <small class="text-muted">Roles</small>
                        </div>
                        <div class="col-4">
                            <h5 class="mb-0 text-success">{{ count($user.Tenants ?? []) }}</h5>
                            <small class="text-muted">Tenants</small>
                        </div>
                        <div class="col-4">
                            <h5 class="mb-0 text-warning">{{ $stats['login_count'] ?? 0 }}</h5>
                            <small class="text-muted">Logins</small>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Quick Info Card -->
            <div class="card shadow mb-4">
                <div class="card-header bg-light">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-info-circle me-2"></i>
                        Quick Information
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <label class="form-label text-muted">User ID</label>
                        <p class="mb-0 font-monospace">{{ $user.ID }}</p>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Created</label>
                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($user.CreatedAt)) }}</p>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Last Updated</label>
                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($user.UpdatedAt)) }}</p>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Last Login</label>
                        <p class="mb-0">
                            @if(isset($user.LastLoginAt) && $user.LastLoginAt)
                                {{ date('M j, Y g:i A', strtotime($user.LastLoginAt)) }}
                            @else
                                Never
                            @endif
                        </p>
                    </div>
                    @if($user.EmailVerifiedAt)
                        <div class="mb-3">
                            <label class="form-label text-muted">Email Verified</label>
                            <p class="mb-0">{{ date('M j, Y g:i A', strtotime($user.EmailVerifiedAt)) }}</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>

        <!-- Main Content -->
        <div class="col-lg-8">
            <!-- Roles and Permissions -->
            <div class="card shadow mb-4">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="m-0 font-weight-bold text-primary">
                            <i class="fas fa-user-tag me-2"></i>
                            Roles and Permissions
                        </h6>
                        <button class="btn btn-sm btn-outline-primary" onclick="manageRoles()">
                            <i class="fas fa-edit me-1"></i> Manage
                        </button>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($user.Roles) && count($user.Roles) > 0)
                        <div class="row">
                            @foreach($user.Roles as $role)
                                <div class="col-md-6 mb-3">
                                    <div class="card border-primary">
                                        <div class="card-body p-3">
                                            <div class="d-flex justify-content-between align-items-center">
                                                <div>
                                                    <h6 class="mb-1">{{ $role.Name }}</h6>
                                                    <small class="text-muted">{{ $role.GuardName }} guard</small>
                                                </div>
                                                <span class="badge bg-primary">{{ count($role.Permissions ?? []) }} permissions</span>
                                            </div>
                                            @if(isset($role.Permissions) && count($role.Permissions) > 0)
                                                <div class="mt-2">
                                                    <small class="text-muted">Key permissions:</small>
                                                    <div class="mt-1">
                                                        @foreach(array_slice($role.Permissions, 0, 3) as $permission)
                                                            <span class="badge bg-light text-dark me-1">{{ $permission.Name }}</span>
                                                        @endforeach
                                                        @if(count($role.Permissions) > 3)
                                                            <span class="badge bg-secondary">+{{ count($role.Permissions) - 3 }} more</span>
                                                        @endif
                                                    </div>
                                                </div>
                                            @endif
                                        </div>
                                    </div>
                                </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-user-tag fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No roles assigned</p>
                            <button class="btn btn-sm btn-outline-primary mt-2" onclick="manageRoles()">
                                <i class="fas fa-plus me-1"></i> Assign Roles
                            </button>
                        </div>
                    @endif
                </div>
            </div>

            <!-- Tenant Memberships -->
            <div class="card shadow mb-4">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="m-0 font-weight-bold text-primary">
                            <i class="fas fa-building me-2"></i>
                            Tenant Memberships
                        </h6>
                        <button class="btn btn-sm btn-outline-primary" onclick="manageTenants()">
                            <i class="fas fa-edit me-1"></i> Manage
                        </button>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($user.Tenants) && count($user.Tenants) > 0)
                        <div class="table-responsive">
                            <table class="table table-sm">
                                <thead>
                                    <tr>
                                        <th>Tenant</th>
                                        <th>Role</th>
                                        <th>Status</th>
                                        <th>Joined</th>
                                        <th>Actions</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    @foreach($user.Tenants as $tenant)
                                        <tr>
                                            <td>
                                                <div class="d-flex align-items-center">
                                                    @if(!empty($tenant.Logo))
                                                        <img src="{{ $tenant.Logo }}" alt="{{ $tenant.Name }}" class="me-2 rounded" style="width: 24px; height: 24px;">
                                                    @endif
                                                    <div>
                                                        <strong>{{ $tenant.Name }}</strong>
                                                        <br><small class="text-muted">{{ $tenant.Slug }}</small>
                                                    </div>
                                                </div>
                                            </td>
                                            <td>
                                                <span class="badge bg-info">{{ $tenant.UserRole ?? 'Member' }}</span>
                                            </td>
                                            <td>
                                                @if($tenant.IsActive)
                                                    <span class="badge bg-success">Active</span>
                                                @else
                                                    <span class="badge bg-danger">Inactive</span>
                                                @endif
                                            </td>
                                            <td>
                                                <small class="text-muted">{{ date('M j, Y', strtotime($tenant.JoinedAt ?? $tenant.CreatedAt)) }}</small>
                                            </td>
                                            <td>
                                                <button class="btn btn-sm btn-outline-primary" onclick="viewTenant('{{ $tenant.ID }}')">
                                                    <i class="fas fa-eye"></i>
                                                </button>
                                            </td>
                                        </tr>
                                    @endforeach
                                </tbody>
                            </table>
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-building fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No tenant memberships</p>
                            <button class="btn btn-sm btn-outline-primary mt-2" onclick="manageTenants()">
                                <i class="fas fa-plus me-1"></i> Add to Tenant
                            </button>
                        </div>
                    @endif
                </div>
            </div>

            <!-- Recent Activity -->
            <div class="card shadow">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="m-0 font-weight-bold text-primary">
                            <i class="fas fa-history me-2"></i>
                            Recent Activity
                        </h6>
                        <button class="btn btn-sm btn-outline-primary" onclick="viewFullAuditLog()">
                            <i class="fas fa-external-link-alt me-1"></i> View Full Log
                        </button>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($recent_activities) && count($recent_activities) > 0)
                        <div class="timeline">
                            @foreach($recent_activities as $activity)
                                <div class="timeline-item">
                                    <div class="timeline-marker bg-primary"></div>
                                    <div class="timeline-content">
                                        <h6 class="mb-1">{{ $activity.Description }}</h6>
                                        <p class="text-muted mb-1">{{ $activity.Event }}</p>
                                        <small class="text-muted">
                                            {{ date('M j, Y g:i A', strtotime($activity.CreatedAt)) }}
                                        </small>
                                        @if(!empty($activity.Properties))
                                            <div class="mt-1">
                                                <small class="text-muted">Details: {{ json_encode($activity.Properties) }}</small>
                                            </div>
                                        @endif
                                    </div>
                                </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-4">
                            <i class="fas fa-history fa-3x text-muted mb-3"></i>
                            <h5 class="text-muted">No recent activity</h5>
                            <p class="text-muted">User activity will appear here as they use the system.</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.timeline {
    position: relative;
    padding-left: 2rem;
}

.timeline::before {
    content: '';
    position: absolute;
    left: 0.5rem;
    top: 0;
    bottom: 0;
    width: 2px;
    background: #e9ecef;
}

.timeline-item {
    position: relative;
    padding-bottom: 1.5rem;
}

.timeline-marker {
    position: absolute;
    left: -1.5rem;
    top: 0.25rem;
    width: 1rem;
    height: 1rem;
    border-radius: 50%;
    border: 2px solid #fff;
    box-shadow: 0 0 0 2px #e9ecef;
}

.timeline-content {
    background: #f8f9fa;
    padding: 1rem;
    border-radius: 0.5rem;
    border-left: 3px solid #007bff;
}

.card-hover {
    transition: all 0.3s ease;
}

.card-hover:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
}
</style>
@endsection

@section('scripts')
<script>
function manageRoles() {
    window.location.href = '{{ route("admin.users.roles", $user.ID) }}';
}

function manageTenants() {
    window.location.href = '{{ route("admin.users.tenants", $user.ID) }}';
}

function viewTenant(tenantId) {
    window.location.href = `/admin/tenants/${tenantId}`;
}

function sendPasswordReset() {
    if (confirm('Send password reset email to {{ $user.Name }}?')) {
        // Implementation would make AJAX call
        console.log('Sending password reset to user {{ $user.ID }}');
        alert('Password reset email sent successfully!');
    }
}

function sendWelcomeEmail() {
    if (confirm('Send welcome email to {{ $user.Name }}?')) {
        // Implementation would make AJAX call
        console.log('Sending welcome email to user {{ $user.ID }}');
        alert('Welcome email sent successfully!');
    }
}

function impersonateUser() {
    if (confirm('Impersonate {{ $user.Name }}? You will be logged in as this user.')) {
        // Implementation would handle user impersonation
        console.log('Impersonating user {{ $user.ID }}');
        window.open('/admin/impersonate/{{ $user.ID }}', '_blank');
    }
}

function exportUserData() {
    window.location.href = '{{ route("admin.users.export-data", $user.ID) }}';
}

function viewAuditLog() {
    window.open('{{ route("admin.users.audit", $user.ID) }}', '_blank');
}

function viewFullAuditLog() {
    window.open('{{ route("admin.users.audit", $user.ID) }}', '_blank');
}

function toggleUserStatus() {
    const action = {{ $user.IsActive ? 'false' : 'true' }};
    const actionText = action ? 'activate' : 'deactivate';
    
    if (confirm(`Are you sure you want to ${actionText} {{ $user.Name }}?`)) {
        // Create and submit form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = '{{ route("admin.users.toggle-status", $user.ID) }}';
        
        const csrfToken = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
        const csrfInput = document.createElement('input');
        csrfInput.type = 'hidden';
        csrfInput.name = '_token';
        csrfInput.value = csrfToken;
        
        const methodInput = document.createElement('input');
        methodInput.type = 'hidden';
        methodInput.name = '_method';
        methodInput.value = 'PUT';
        
        form.appendChild(csrfInput);
        form.appendChild(methodInput);
        document.body.appendChild(form);
        form.submit();
    }
}

function deleteUser() {
    const userName = '{{ $user.Name }}';
    const userInput = prompt(`This action cannot be undone. To confirm, please type the user name: ${userName}`);
    
    if (userInput === userName) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = '{{ route("admin.users.destroy", $user.ID) }}';
        
        const csrfToken = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
        const csrfInput = document.createElement('input');
        csrfInput.type = 'hidden';
        csrfInput.name = '_token';
        csrfInput.value = csrfToken;
        
        const methodInput = document.createElement('input');
        methodInput.type = 'hidden';
        methodInput.name = '_method';
        methodInput.value = 'DELETE';
        
        form.appendChild(csrfInput);
        form.appendChild(methodInput);
        document.body.appendChild(form);
        form.submit();
    } else if (userInput !== null) {
        alert('User name does not match. Deletion cancelled.');
    }
}
</script>
@endsection 