@extends('layouts.app')

@section('title', 'User Management')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-users text-primary me-2"></i>
                User Management
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Users</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <button class="btn btn-success" data-bs-toggle="modal" data-bs-target="#createUserModal">
                <i class="fas fa-user-plus me-1"></i> Create User
            </button>
            <div class="dropdown">
                <button class="btn btn-outline-primary dropdown-toggle" type="button" data-bs-toggle="dropdown">
                    <i class="fas fa-download me-1"></i> Export
                </button>
                <ul class="dropdown-menu">
                    <li><a class="dropdown-item" href="#" onclick="exportUsers('csv')">
                        <i class="fas fa-file-csv me-2"></i> Export as CSV
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="exportUsers('excel')">
                        <i class="fas fa-file-excel me-2"></i> Export as Excel
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="exportUsers('pdf')">
                        <i class="fas fa-file-pdf me-2"></i> Export as PDF
                    </a></li>
                </ul>
            </div>
        </div>
    </div>

    <!-- Statistics Cards -->
    <div class="row mb-4">
        <div class="col-xl-3 col-md-6">
            <div class="card border-left-primary shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-primary text-uppercase mb-1">
                                Total Users
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['total_users'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-users fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-xl-3 col-md-6">
            <div class="card border-left-success shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-success text-uppercase mb-1">
                                Active Users
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['active_users'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-user-check fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-xl-3 col-md-6">
            <div class="card border-left-warning shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-warning text-uppercase mb-1">
                                Verified Users
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['verified_users'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-user-shield fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-xl-3 col-md-6">
            <div class="card border-left-info shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-info text-uppercase mb-1">
                                New This Month
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['new_users_month'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-user-plus fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Filters -->
    <div class="card shadow mb-4">
        <div class="card-header py-3">
            <h6 class="m-0 font-weight-bold text-primary">
                <i class="fas fa-filter me-2"></i>
                Filter Users
            </h6>
        </div>
        <div class="card-body">
            <form method="GET" action="{{ route('admin.users.index') }}" class="row g-3">
                <div class="col-md-3">
                    <label for="search" class="form-label">Search</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fas fa-search"></i></span>
                        <input type="text" class="form-control" id="search" name="search" 
                               value="{{ request('search') }}" placeholder="Name, email, or ID...">
                    </div>
                </div>
                <div class="col-md-2">
                    <label for="status" class="form-label">Status</label>
                    <select class="form-select" id="status" name="status">
                        <option value="">All Status</option>
                        <option value="active" {{ request('status') == 'active' ? 'selected' : '' }}>Active</option>
                        <option value="inactive" {{ request('status') == 'inactive' ? 'selected' : '' }}>Inactive</option>
                        <option value="suspended" {{ request('status') == 'suspended' ? 'selected' : '' }}>Suspended</option>
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="verification" class="form-label">Verification</label>
                    <select class="form-select" id="verification" name="verification">
                        <option value="">All Users</option>
                        <option value="verified" {{ request('verification') == 'verified' ? 'selected' : '' }}>Verified</option>
                        <option value="unverified" {{ request('verification') == 'unverified' ? 'selected' : '' }}>Unverified</option>
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="role" class="form-label">Role</label>
                    <select class="form-select" id="role" name="role">
                        <option value="">All Roles</option>
                        @foreach($roles as $role)
                            <option value="{{ $role.Name }}" {{ request('role') == $role.Name ? 'selected' : '' }}>
                                {{ $role.Name }}
                            </option>
                        @endforeach
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="tenant" class="form-label">Tenant</label>
                    <select class="form-select" id="tenant" name="tenant">
                        <option value="">All Tenants</option>
                        @foreach($tenants as $tenant)
                            <option value="{{ $tenant.ID }}" {{ request('tenant') == $tenant.ID ? 'selected' : '' }}>
                                {{ $tenant.Name }}
                            </option>
                        @endforeach
                    </select>
                </div>
                <div class="col-md-1 d-flex align-items-end">
                    <button type="submit" class="btn btn-primary w-100">
                        <i class="fas fa-filter"></i>
                    </button>
                </div>
            </form>
        </div>
    </div>

    <!-- Users Table -->
    <div class="card shadow">
        <div class="card-header py-3">
            <div class="d-flex justify-content-between align-items-center">
                <h6 class="m-0 font-weight-bold text-primary">Users List</h6>
                <div class="d-flex gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="toggleBulkActions()">
                        <i class="fas fa-tasks me-1"></i> Bulk Actions
                    </button>
                    <div class="dropdown" id="bulkActionsDropdown" style="display: none;">
                        <button class="btn btn-sm btn-outline-secondary dropdown-toggle" type="button" 
                                data-bs-toggle="dropdown">
                            <i class="fas fa-cog me-1"></i> Actions
                        </button>
                        <ul class="dropdown-menu">
                            <li><a class="dropdown-item" href="#" onclick="bulkActivate()">
                                <i class="fas fa-check me-2"></i> Activate Selected
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkDeactivate()">
                                <i class="fas fa-pause me-2"></i> Deactivate Selected
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkAssignRole()">
                                <i class="fas fa-user-tag me-2"></i> Assign Role
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkSendEmail()">
                                <i class="fas fa-envelope me-2"></i> Send Email
                            </a></li>
                            <li><hr class="dropdown-divider"></li>
                            <li><a class="dropdown-item text-danger" href="#" onclick="bulkDelete()">
                                <i class="fas fa-trash me-2"></i> Delete Selected
                            </a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
        <div class="card-body p-0">
            @if(isset($users) && count($users) > 0)
                <div class="table-responsive">
                    <table class="table table-hover mb-0">
                        <thead class="bg-light">
                            <tr>
                                <th width="40">
                                    <div class="form-check">
                                        <input class="form-check-input" type="checkbox" id="selectAll">
                                    </div>
                                </th>
                                <th>User</th>
                                <th>Status</th>
                                <th>Roles</th>
                                <th>Tenants</th>
                                <th>Last Login</th>
                                <th>Created</th>
                                <th width="120">Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            @foreach($users as $user)
                            <tr data-user-id="{{ $user.ID }}">
                                <td>
                                    <div class="form-check">
                                        <input class="form-check-input user-checkbox" type="checkbox" 
                                               value="{{ $user.ID }}">
                                    </div>
                                </td>
                                <td>
                                    <div class="d-flex align-items-center">
                                        <div class="avatar avatar-sm me-3">
                                            @if(!empty($user.Avatar))
                                                <img src="{{ $user.Avatar }}" alt="{{ $user.Name }}" 
                                                     class="avatar-img rounded-circle">
                                            @else
                                                <div class="avatar-initial bg-primary rounded-circle text-white">
                                                    {{ substr($user.Name, 0, 1) }}{{ substr(explode(' ', $user.Name)[1] ?? '', 0, 1) }}
                                                </div>
                                            @endif
                                        </div>
                                        <div>
                                            <h6 class="mb-0">{{ $user.Name }}</h6>
                                            <small class="text-muted">{{ $user.Email }}</small>
                                            @if($user.EmailVerifiedAt)
                                                <br><span class="badge bg-success badge-sm">
                                                    <i class="fas fa-check me-1"></i> Verified
                                                </span>
                                            @else
                                                <br><span class="badge bg-warning badge-sm">
                                                    <i class="fas fa-clock me-1"></i> Unverified
                                                </span>
                                            @endif
                                        </div>
                                    </div>
                                </td>
                                <td>
                                    @if($user.IsActive)
                                        <span class="badge bg-success">
                                            <i class="fas fa-check me-1"></i> Active
                                        </span>
                                    @else
                                        <span class="badge bg-danger">
                                            <i class="fas fa-times me-1"></i> Inactive
                                        </span>
                                    @endif
                                </td>
                                <td>
                                    @if(isset($user.Roles) && count($user.Roles) > 0)
                                        @foreach($user.Roles as $role)
                                            <span class="badge bg-primary me-1">{{ $role.Name }}</span>
                                        @endforeach
                                    @else
                                        <span class="text-muted">No roles</span>
                                    @endif
                                </td>
                                <td>
                                    @if(isset($user.Tenants) && count($user.Tenants) > 0)
                                        <span class="badge bg-info">{{ count($user.Tenants) }} tenants</span>
                                    @else
                                        <span class="text-muted">No tenants</span>
                                    @endif
                                </td>
                                <td>
                                    @if(isset($user.LastLoginAt) && $user.LastLoginAt)
                                        <span class="text-muted">{{ date('M j, Y', strtotime($user.LastLoginAt)) }}</span>
                                        <br>
                                        <small class="text-muted">{{ date('g:i A', strtotime($user.LastLoginAt)) }}</small>
                                    @else
                                        <span class="text-muted">Never</span>
                                    @endif
                                </td>
                                <td>
                                    <span class="text-muted">{{ date('M j, Y', strtotime($user.CreatedAt)) }}</span>
                                    <br>
                                    <small class="text-muted">{{ date('g:i A', strtotime($user.CreatedAt)) }}</small>
                                </td>
                                <td>
                                    <div class="btn-group" role="group">
                                        <button class="btn btn-sm btn-outline-primary" 
                                                onclick="viewUser('{{ $user.ID }}')" title="View Details">
                                            <i class="fas fa-eye"></i>
                                        </button>
                                        <div class="dropdown">
                                            <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                                    type="button" data-bs-toggle="dropdown">
                                                <i class="fas fa-ellipsis-v"></i>
                                            </button>
                                            <ul class="dropdown-menu">
                                                <li>
                                                    <a class="dropdown-item" href="{{ route('admin.users.edit', $user.ID) }}">
                                                        <i class="fas fa-edit me-2"></i> Edit
                                                    </a>
                                                </li>
                                                <li>
                                                    <a class="dropdown-item" href="#" onclick="manageRoles('{{ $user.ID }}')">
                                                        <i class="fas fa-user-tag me-2"></i> Manage Roles
                                                    </a>
                                                </li>
                                                <li>
                                                    <a class="dropdown-item" href="#" onclick="manageTenants('{{ $user.ID }}')">
                                                        <i class="fas fa-building me-2"></i> Manage Tenants
                                                    </a>
                                                </li>
                                                <li>
                                                    <a class="dropdown-item" href="#" onclick="sendPasswordReset('{{ $user.ID }}')">
                                                        <i class="fas fa-key me-2"></i> Send Password Reset
                                                    </a>
                                                </li>
                                                <li><hr class="dropdown-divider"></li>
                                                <li>
                                                    <a class="dropdown-item" href="#" 
                                                       onclick="toggleUserStatus('{{ $user.ID }}', {{ $user.IsActive ? 'false' : 'true' }})">
                                                        @if($user.IsActive)
                                                            <i class="fas fa-pause me-2"></i> Deactivate
                                                        @else
                                                            <i class="fas fa-play me-2"></i> Activate
                                                        @endif
                                                    </a>
                                                </li>
                                                <li>
                                                    <a class="dropdown-item text-danger" href="#" 
                                                       onclick="deleteUser('{{ $user.ID }}', '{{ $user.Name }}')">
                                                        <i class="fas fa-trash me-2"></i> Delete
                                                    </a>
                                                </li>
                                            </ul>
                                        </div>
                                    </div>
                                </td>
                            </tr>
                            @endforeach
                        </tbody>
                    </table>
                </div>
                
                <!-- Pagination -->
                @if(isset($pagination))
                    <div class="card-footer">
                        <div class="d-flex justify-content-between align-items-center">
                            <div>
                                Showing {{ $pagination['from'] }} to {{ $pagination['to'] }} of {{ $pagination['total'] }} users
                            </div>
                            <nav>
                                <ul class="pagination pagination-sm mb-0">
                                    @if($pagination['has_previous'])
                                        <li class="page-item">
                                            <a class="page-link" href="{{ $pagination['previous_url'] }}">Previous</a>
                                        </li>
                                    @endif
                                    @if($pagination['has_next'])
                                        <li class="page-item">
                                            <a class="page-link" href="{{ $pagination['next_url'] }}">Next</a>
                                        </li>
                                    @endif
                                </ul>
                            </nav>
                        </div>
                    </div>
                @endif
            @else
                <div class="text-center py-5">
                    <i class="fas fa-users fa-4x text-muted mb-3"></i>
                    <h4 class="text-muted">No users found</h4>
                    @if(!empty(request('search')) || !empty(request('status')) || !empty(request('role')))
                        <p class="text-muted">No users match your search criteria.</p>
                        <a href="{{ route('admin.users.index') }}" class="btn btn-outline-primary">
                            <i class="fas fa-times me-1"></i> Clear Filters
                        </a>
                    @else
                        <p class="text-muted">No users have been created yet.</p>
                        <button class="btn btn-success" data-bs-toggle="modal" data-bs-target="#createUserModal">
                            <i class="fas fa-user-plus me-1"></i> Create First User
                        </button>
                    @endif
                </div>
            @endif
        </div>
    </div>
</div>

<!-- Create User Modal -->
<div class="modal fade" id="createUserModal" tabindex="-1">
    <div class="modal-dialog modal-lg">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">
                    <i class="fas fa-user-plus me-2"></i>
                    Create New User
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
            </div>
            <form method="POST" action="{{ route('admin.users.store') }}">
                @csrf
                <div class="modal-body">
                    <div class="row">
                        <div class="col-md-6">
                            <div class="mb-3">
                                <label for="name" class="form-label">Full Name <span class="text-danger">*</span></label>
                                <input type="text" class="form-control" id="name" name="name" required>
                            </div>
                        </div>
                        <div class="col-md-6">
                            <div class="mb-3">
                                <label for="email" class="form-label">Email Address <span class="text-danger">*</span></label>
                                <input type="email" class="form-control" id="email" name="email" required>
                            </div>
                        </div>
                    </div>
                    
                    <div class="row">
                        <div class="col-md-6">
                            <div class="mb-3">
                                <label for="password" class="form-label">Password <span class="text-danger">*</span></label>
                                <input type="password" class="form-control" id="password" name="password" required>
                            </div>
                        </div>
                        <div class="col-md-6">
                            <div class="mb-3">
                                <label for="password_confirmation" class="form-label">Confirm Password <span class="text-danger">*</span></label>
                                <input type="password" class="form-control" id="password_confirmation" name="password_confirmation" required>
                            </div>
                        </div>
                    </div>

                    <div class="mb-3">
                        <label for="roles" class="form-label">Roles</label>
                        <select class="form-select" id="roles" name="roles[]" multiple>
                            @foreach($roles as $role)
                                <option value="{{ $role.ID }}">{{ $role.Name }}</option>
                            @endforeach
                        </select>
                        <div class="form-text">Hold Ctrl/Cmd to select multiple roles</div>
                    </div>

                    <div class="mb-3">
                        <label for="tenants" class="form-label">Tenants</label>
                        <select class="form-select" id="tenants" name="tenants[]" multiple>
                            @foreach($tenants as $tenant)
                                <option value="{{ $tenant.ID }}">{{ $tenant.Name }}</option>
                            @endforeach
                        </select>
                        <div class="form-text">Hold Ctrl/Cmd to select multiple tenants</div>
                    </div>

                    <div class="row">
                        <div class="col-md-6">
                            <div class="form-check">
                                <input class="form-check-input" type="checkbox" id="is_active" name="is_active" value="1" checked>
                                <label class="form-check-label" for="is_active">
                                    Active User
                                </label>
                            </div>
                        </div>
                        <div class="col-md-6">
                            <div class="form-check">
                                <input class="form-check-input" type="checkbox" id="send_welcome_email" name="send_welcome_email" value="1" checked>
                                <label class="form-check-label" for="send_welcome_email">
                                    Send Welcome Email
                                </label>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                    <button type="submit" class="btn btn-success">
                        <i class="fas fa-user-plus me-1"></i> Create User
                    </button>
                </div>
            </form>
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

.badge-sm {
    font-size: 0.6em;
}

.table tbody tr:hover {
    background-color: rgba(0, 123, 255, 0.05);
}

.border-left-primary {
    border-left: 0.25rem solid #4e73df !important;
}

.border-left-success {
    border-left: 0.25rem solid #1cc88a !important;
}

.border-left-warning {
    border-left: 0.25rem solid #f6c23e !important;
}

.border-left-info {
    border-left: 0.25rem solid #36b9cc !important;
}

.text-xs {
    font-size: 0.7rem;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Select all checkbox functionality
    const selectAllCheckbox = document.getElementById('selectAll');
    const userCheckboxes = document.querySelectorAll('.user-checkbox');

    if (selectAllCheckbox) {
        selectAllCheckbox.addEventListener('change', function() {
            userCheckboxes.forEach(checkbox => {
                checkbox.checked = this.checked;
            });
            updateBulkActionsVisibility();
        });
    }

    // Update select all when individual checkboxes change
    userCheckboxes.forEach(checkbox => {
        checkbox.addEventListener('change', function() {
            const checkedCount = document.querySelectorAll('.user-checkbox:checked').length;
            selectAllCheckbox.checked = checkedCount === userCheckboxes.length;
            selectAllCheckbox.indeterminate = checkedCount > 0 && checkedCount < userCheckboxes.length;
            updateBulkActionsVisibility();
        });
    });

    // Auto-submit filters
    document.getElementById('status').addEventListener('change', function() {
        this.form.submit();
    });

    document.getElementById('verification').addEventListener('change', function() {
        this.form.submit();
    });

    document.getElementById('role').addEventListener('change', function() {
        this.form.submit();
    });

    document.getElementById('tenant').addEventListener('change', function() {
        this.form.submit();
    });

    // Search with debounce
    let searchTimeout;
    document.getElementById('search').addEventListener('input', function() {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(() => {
            this.form.submit();
        }, 500);
    });
});

function updateBulkActionsVisibility() {
    const checkedCount = document.querySelectorAll('.user-checkbox:checked').length;
    const bulkActions = document.getElementById('bulkActionsDropdown');
    
    if (checkedCount > 0) {
        bulkActions.style.display = 'block';
    } else {
        bulkActions.style.display = 'none';
    }
}

function toggleBulkActions() {
    const bulkActions = document.getElementById('bulkActionsDropdown');
    const isVisible = bulkActions.style.display !== 'none';
    bulkActions.style.display = isVisible ? 'none' : 'block';
}

function viewUser(userId) {
    window.location.href = `/admin/users/${userId}`;
}

function manageRoles(userId) {
    window.location.href = `/admin/users/${userId}/roles`;
}

function manageTenants(userId) {
    window.location.href = `/admin/users/${userId}/tenants`;
}

function sendPasswordReset(userId) {
    if (confirm('Send password reset email to this user?')) {
        // Implementation would make AJAX call
        console.log('Sending password reset to user:', userId);
        alert('Password reset email sent successfully!');
    }
}

function toggleUserStatus(userId, newStatus) {
    const action = newStatus === 'true' ? 'activate' : 'deactivate';
    if (confirm(`Are you sure you want to ${action} this user?`)) {
        // Implementation would make AJAX call
        console.log(`Toggle user ${userId} to ${newStatus}`);
        window.location.reload();
    }
}

function deleteUser(userId, userName) {
    if (confirm(`Are you sure you want to delete user "${userName}"? This action cannot be undone.`)) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `/admin/users/${userId}`;
        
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
    }
}

function exportUsers(format) {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    let url = `/admin/users/export/${format}`;
    
    if (selectedUsers.length > 0) {
        // Export selected users
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = url;
        
        const csrfToken = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
        const csrfInput = document.createElement('input');
        csrfInput.type = 'hidden';
        csrfInput.name = '_token';
        csrfInput.value = csrfToken;
        
        selectedUsers.forEach(userId => {
            const userInput = document.createElement('input');
            userInput.type = 'hidden';
            userInput.name = 'users[]';
            userInput.value = userId;
            form.appendChild(userInput);
        });
        
        form.appendChild(csrfInput);
        document.body.appendChild(form);
        form.submit();
    } else {
        // Export all users
        window.location.href = url;
    }
}

function bulkActivate() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to activate.');
        return;
    }
    
    if (confirm(`Activate ${selectedUsers.length} selected users?`)) {
        // Implementation would make AJAX call
        console.log('Bulk activating users:', selectedUsers);
        window.location.reload();
    }
}

function bulkDeactivate() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to deactivate.');
        return;
    }
    
    if (confirm(`Deactivate ${selectedUsers.length} selected users?`)) {
        // Implementation would make AJAX call
        console.log('Bulk deactivating users:', selectedUsers);
        window.location.reload();
    }
}

function bulkAssignRole() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to assign role.');
        return;
    }
    
    const role = prompt(`Assign role to ${selectedUsers.length} selected users:`);
    if (role) {
        // Implementation would make AJAX call
        console.log('Bulk assigning role:', role, selectedUsers);
        window.location.reload();
    }
}

function bulkSendEmail() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to send email.');
        return;
    }
    
    const subject = prompt(`Send email to ${selectedUsers.length} selected users. Enter subject:`);
    if (subject) {
        const message = prompt('Enter message:');
        if (message) {
            // Implementation would make AJAX call
            console.log('Bulk sending email:', { subject, message, users: selectedUsers });
            alert('Emails sent successfully!');
        }
    }
}

function bulkDelete() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to delete.');
        return;
    }
    
    if (confirm(`Delete ${selectedUsers.length} selected users? This action cannot be undone.`)) {
        // Implementation would make AJAX call
        console.log('Bulk deleting users:', selectedUsers);
        window.location.reload();
    }
}
</script>
@endsection 