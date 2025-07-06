@extends('layouts.app')

@section('title', 'Tenant Details - ' . $tenant.Name)

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-building text-primary me-2"></i>
                {{ $tenant.Name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.index') }}">Tenants</a></li>
                    <li class="breadcrumb-item active">{{ $tenant.Name }}</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.tenants.edit', $tenant.ID) }}" class="btn btn-warning">
                <i class="fas fa-edit me-1"></i> Edit
            </a>
            <a href="{{ route('admin.tenants.users', $tenant.ID) }}" class="btn btn-primary">
                <i class="fas fa-users me-1"></i> Manage Users
            </a>
            <div class="dropdown">
                <button class="btn btn-secondary dropdown-toggle" type="button" data-bs-toggle="dropdown">
                    <i class="fas fa-cog me-1"></i> Actions
                </button>
                <ul class="dropdown-menu">
                    <li><a class="dropdown-item" href="#" onclick="duplicateTenant()">
                        <i class="fas fa-copy me-2"></i> Duplicate
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="exportTenantData()">
                        <i class="fas fa-download me-2"></i> Export Data
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="viewAuditLog()">
                        <i class="fas fa-history me-2"></i> Audit Log
                    </a></li>
                    <li><hr class="dropdown-divider"></li>
                    <li><a class="dropdown-item" href="#" onclick="toggleTenantStatus()">
                        @if($tenant.IsActive)
                            <i class="fas fa-pause me-2"></i> Suspend
                        @else
                            <i class="fas fa-play me-2"></i> Activate
                        @endif
                    </a></li>
                    <li><a class="dropdown-item text-danger" href="#" onclick="deleteTenant()">
                        <i class="fas fa-trash me-2"></i> Delete
                    </a></li>
                </ul>
            </div>
        </div>
    </div>

    <!-- Tenant Info Card -->
    <div class="row mb-4">
        <div class="col-md-8">
            <div class="card shadow-sm h-100">
                <div class="card-body">
                    <div class="row align-items-center">
                        <div class="col-md-3 text-center">
                            <div class="tenant-logo mb-3">
                                @if(!empty($tenant.Logo))
                                    <img src="{{ $tenant.Logo }}" alt="{{ $tenant.Name }}" class="img-fluid rounded-circle" style="max-width: 120px;">
                                @else
                                    <div class="bg-primary rounded-circle d-inline-flex align-items-center justify-content-center" style="width: 120px; height: 120px;">
                                        <span class="text-white fw-bold" style="font-size: 2.5rem;">{{ substr($tenant.Name, 0, 2) }}</span>
                                    </div>
                                @endif
                            </div>
                            <div class="tenant-status">
                                @if($tenant.IsActive)
                                    <span class="badge bg-success fs-6">
                                        <i class="fas fa-check me-1"></i> Active
                                    </span>
                                @else
                                    <span class="badge bg-danger fs-6">
                                        <i class="fas fa-times me-1"></i> Suspended
                                    </span>
                                @endif
                            </div>
                        </div>
                        <div class="col-md-9">
                            <h3 class="mb-3">{{ $tenant.Name }}</h3>
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label class="form-label text-muted">Slug</label>
                                        <p class="mb-0">{{ $tenant.Slug }}</p>
                                    </div>
                                    @if(!empty($tenant.Domain))
                                        <div class="mb-3">
                                            <label class="form-label text-muted">Domain</label>
                                            <p class="mb-0">
                                                <a href="http://{{ $tenant.Domain }}" target="_blank" class="text-decoration-none">
                                                    <i class="fas fa-external-link-alt me-1"></i>
                                                    {{ $tenant.Domain }}
                                                </a>
                                            </p>
                                        </div>
                                    @endif
                                    @if(!empty($tenant.Description))
                                        <div class="mb-3">
                                            <label class="form-label text-muted">Description</label>
                                            <p class="mb-0">{{ $tenant.Description }}</p>
                                        </div>
                                    @endif
                                </div>
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label class="form-label text-muted">Created</label>
                                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($tenant.CreatedAt)) }}</p>
                                    </div>
                                    <div class="mb-3">
                                        <label class="form-label text-muted">Last Updated</label>
                                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($tenant.UpdatedAt)) }}</p>
                                    </div>
                                    @if(!empty($tenant.Settings))
                                        <div class="mb-3">
                                            <label class="form-label text-muted">Settings</label>
                                            <p class="mb-0">
                                                <span class="badge bg-info">{{ count($tenant.Settings) }} configured</span>
                                            </p>
                                        </div>
                                    @endif
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-md-4">
            <div class="card shadow-sm h-100">
                <div class="card-header bg-primary text-white">
                    <h6 class="mb-0">
                        <i class="fas fa-chart-bar me-2"></i>
                        Quick Stats
                    </h6>
                </div>
                <div class="card-body">
                    <div class="row text-center">
                        <div class="col-6 mb-3">
                            <h3 class="text-primary mb-0">{{ $stats['users'] ?? 0 }}</h3>
                            <small class="text-muted">Total Users</small>
                        </div>
                        <div class="col-6 mb-3">
                            <h3 class="text-success mb-0">{{ $stats['active_users'] ?? 0 }}</h3>
                            <small class="text-muted">Active Users</small>
                        </div>
                        <div class="col-6 mb-3">
                            <h3 class="text-warning mb-0">{{ $stats['roles'] ?? 0 }}</h3>
                            <small class="text-muted">Roles</small>
                        </div>
                        <div class="col-6 mb-3">
                            <h3 class="text-info mb-0">{{ $stats['permissions'] ?? 0 }}</h3>
                            <small class="text-muted">Permissions</small>
                        </div>
                    </div>
                    <hr>
                    <div class="text-center">
                        <small class="text-muted">Last Activity</small>
                        <p class="mb-0">{{ $stats['last_activity'] ?? 'No recent activity' }}</p>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Management Sections -->
    <div class="row">
        <!-- Users Management -->
        <div class="col-md-6 mb-4">
            <div class="card shadow-sm h-100">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="mb-0">
                            <i class="fas fa-users me-2"></i>
                            Users Management
                        </h6>
                        <a href="{{ route('admin.tenants.users', $tenant.ID) }}" class="btn btn-sm btn-primary">
                            <i class="fas fa-cog me-1"></i> Manage
                        </a>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($recent_users) && count($recent_users) > 0)
                        <div class="list-group list-group-flush">
                            @foreach($recent_users as $user)
                                <div class="list-group-item border-0 px-0 py-2">
                                    <div class="d-flex align-items-center">
                                        <div class="avatar avatar-sm me-3">
                                            @if(!empty($user.Avatar))
                                                <img src="{{ $user.Avatar }}" alt="{{ $user.Name }}" class="avatar-img rounded-circle">
                                            @else
                                                <div class="avatar-initial bg-secondary rounded-circle text-white">
                                                    {{ substr($user.Name, 0, 1) }}
                                                </div>
                                            @endif
                                        </div>
                                        <div class="flex-grow-1">
                                            <h6 class="mb-0">{{ $user.Name }}</h6>
                                            <small class="text-muted">{{ $user.Email }}</small>
                                        </div>
                                        <div>
                                            <span class="badge bg-primary">{{ $user.Role ?? 'Member' }}</span>
                                        </div>
                                    </div>
                                </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-users fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No users found</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>

        <!-- Roles & Permissions -->
        <div class="col-md-6 mb-4">
            <div class="card shadow-sm h-100">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="mb-0">
                            <i class="fas fa-shield-alt me-2"></i>
                            Roles & Permissions
                        </h6>
                        <a href="{{ route('admin.roles.index') }}" class="btn btn-sm btn-warning">
                            <i class="fas fa-cog me-1"></i> Manage
                        </a>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($tenant_roles) && count($tenant_roles) > 0)
                        <div class="list-group list-group-flush">
                            @foreach($tenant_roles as $role)
                                <div class="list-group-item border-0 px-0 py-2">
                                    <div class="d-flex justify-content-between align-items-center">
                                        <div>
                                            <h6 class="mb-0">{{ $role.Name }}</h6>
                                            <small class="text-muted">{{ count($role.Permissions ?? []) }} permissions</small>
                                        </div>
                                        <div>
                                            <span class="badge bg-info">{{ $role.UserCount ?? 0 }} users</span>
                                        </div>
                                    </div>
                                </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-shield-alt fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">Using default roles</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>

    <!-- Activity Log -->
    <div class="row">
        <div class="col-12">
            <div class="card shadow-sm">
                <div class="card-header bg-light">
                    <div class="d-flex justify-content-between align-items-center">
                        <h6 class="mb-0">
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
                                            @if(!empty($activity.CauserID))
                                                by {{ $activity.CauserName ?? 'System' }}
                                            @endif
                                        </small>
                                    </div>
                                </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-4">
                            <i class="fas fa-history fa-3x text-muted mb-3"></i>
                            <h5 class="text-muted">No recent activity</h5>
                            <p class="text-muted">Activity will appear here as users interact with the tenant.</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.avatar {
    width: 2.5rem;
    height: 2.5rem;
}

.avatar-sm {
    width: 2rem;
    height: 2rem;
}

.avatar-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.avatar-initial {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    font-weight: 600;
    text-transform: uppercase;
}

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
function duplicateTenant() {
    if (confirm('Create a duplicate of this tenant with the same settings?')) {
        // Implementation would create a form and submit
        console.log('Duplicating tenant {{ $tenant.ID }}');
    }
}

function exportTenantData() {
    window.location.href = '{{ route("admin.tenants.export", $tenant.ID) }}';
}

function viewAuditLog() {
    window.open('{{ route("admin.tenants.audit", $tenant.ID) }}', '_blank');
}

function viewFullAuditLog() {
    window.open('{{ route("admin.tenants.audit", $tenant.ID) }}', '_blank');
}

function toggleTenantStatus() {
    const action = {{ $tenant.IsActive ? 'false' : 'true' }};
    const actionText = action ? 'activate' : 'suspend';
    
    if (confirm(`Are you sure you want to ${actionText} this tenant?`)) {
        // Create and submit form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = '{{ route("admin.tenants.toggle-status", $tenant.ID) }}';
        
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

function deleteTenant() {
    const tenantName = '{{ $tenant.Name }}';
    const userInput = prompt(`This action cannot be undone. To confirm, please type the tenant name: ${tenantName}`);
    
    if (userInput === tenantName) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = '{{ route("admin.tenants.destroy", $tenant.ID) }}';
        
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
        alert('Tenant name does not match. Deletion cancelled.');
    }
}
</script>
@endsection 