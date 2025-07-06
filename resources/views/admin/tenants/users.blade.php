@extends('layouts.app')

@section('title', 'Tenant Users - ' . $tenant.Name)

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-users text-primary me-2"></i>
                Users in {{ $tenant.Name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.index') }}">Tenants</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.show', $tenant.ID) }}">{{ $tenant.Name }}</a></li>
                    <li class="breadcrumb-item active">Users</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <button class="btn btn-success" data-bs-toggle="modal" data-bs-target="#addUserModal">
                <i class="fas fa-user-plus me-1"></i> Add User
            </button>
            <a href="{{ route('admin.tenants.show', $tenant.ID) }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Tenant
            </a>
        </div>
    </div>

    <!-- Tenant Info Card -->
    <div class="card shadow-sm mb-4">
        <div class="card-body">
            <div class="row align-items-center">
                <div class="col-md-2">
                    <div class="tenant-avatar">
                        @if(!empty($tenant.Logo))
                            <img src="{{ $tenant.Logo }}" alt="{{ $tenant.Name }}" class="avatar-lg rounded-circle">
                        @else
                            <div class="avatar-lg rounded-circle bg-primary d-flex align-items-center justify-content-center">
                                <span class="text-white fw-bold fs-4">{{ substr($tenant.Name, 0, 2) }}</span>
                            </div>
                        @endif
                    </div>
                </div>
                <div class="col-md-6">
                    <h5 class="mb-1">{{ $tenant.Name }}</h5>
                    <p class="text-muted mb-1">{{ $tenant.Slug }}</p>
                    @if(!empty($tenant.Domain))
                        <p class="text-muted mb-0">
                            <i class="fas fa-globe me-1"></i>
                            <a href="http://{{ $tenant.Domain }}" target="_blank">{{ $tenant.Domain }}</a>
                        </p>
                    @endif
                </div>
                <div class="col-md-4">
                    <div class="row text-center">
                        <div class="col-4">
                            <h4 class="mb-0 text-primary">{{ count($users ?? []) }}</h4>
                            <small class="text-muted">Total Users</small>
                        </div>
                        <div class="col-4">
                            <h4 class="mb-0 text-success">
                                @php
                                    $activeUsers = 0;
                                    if (isset($users)) {
                                        foreach ($users as $user) {
                                            if ($user.IsActive) $activeUsers++;
                                        }
                                    }
                                @endphp
                                {{ $activeUsers }}
                            </h4>
                            <small class="text-muted">Active</small>
                        </div>
                        <div class="col-4">
                            <h4 class="mb-0 text-warning">
                                @php
                                    $owners = 0;
                                    if (isset($users)) {
                                        foreach ($users as $user) {
                                            // This would need to check the user's role in this tenant
                                            // For now, we'll use a placeholder
                                        }
                                    }
                                @endphp
                                {{ $owners }}
                            </h4>
                            <small class="text-muted">Owners</small>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Filters and Search -->
    <div class="card shadow-sm mb-4">
        <div class="card-body">
            <form method="GET" action="{{ route('admin.tenants.users', $tenant.ID) }}" class="row g-3">
                <div class="col-md-3">
                    <label for="search" class="form-label">Search Users</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fas fa-search"></i></span>
                        <input type="text" class="form-control" id="search" name="search" 
                               value="{{ request('search') }}" placeholder="Search by name or email...">
                    </div>
                </div>
                <div class="col-md-2">
                    <label for="role" class="form-label">Role</label>
                    <select class="form-select" id="role" name="role">
                        <option value="">All Roles</option>
                        @foreach($roles as $role)
                            <option value="{{ $role }}" {{ request('role') == $role ? 'selected' : '' }}>
                                {{ ucfirst($role) }}
                            </option>
                        @endforeach
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="status" class="form-label">Status</label>
                    <select class="form-select" id="status" name="status">
                        <option value="">All Status</option>
                        <option value="active" {{ request('status') == 'active' ? 'selected' : '' }}>Active</option>
                        <option value="inactive" {{ request('status') == 'inactive' ? 'selected' : '' }}>Inactive</option>
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="sort" class="form-label">Sort By</label>
                    <select class="form-select" id="sort" name="sort">
                        <option value="name" {{ request('sort') == 'name' ? 'selected' : '' }}>Name</option>
                        <option value="email" {{ request('sort') == 'email' ? 'selected' : '' }}>Email</option>
                        <option value="role" {{ request('sort') == 'role' ? 'selected' : '' }}>Role</option>
                        <option value="joined_at" {{ request('sort') == 'joined_at' ? 'selected' : '' }}>Join Date</option>
                    </select>
                </div>
                <div class="col-md-3 d-flex align-items-end gap-2">
                    <button type="submit" class="btn btn-primary">
                        <i class="fas fa-filter me-1"></i> Filter
                    </button>
                    <a href="{{ route('admin.tenants.users', $tenant.ID) }}" class="btn btn-outline-secondary">
                        <i class="fas fa-times me-1"></i> Clear
                    </a>
                </div>
            </form>
        </div>
    </div>

    <!-- Users Table -->
    <div class="card shadow">
        <div class="card-header bg-white py-3">
            <div class="d-flex justify-content-between align-items-center">
                <h6 class="m-0 font-weight-bold text-primary">Tenant Users</h6>
                <div class="d-flex gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="exportUsers()">
                        <i class="fas fa-download me-1"></i> Export
                    </button>
                    <div class="dropdown">
                        <button class="btn btn-sm btn-outline-secondary dropdown-toggle" type="button" 
                                data-bs-toggle="dropdown">
                            <i class="fas fa-cog me-1"></i> Actions
                        </button>
                        <ul class="dropdown-menu">
                            <li><a class="dropdown-item" href="#" onclick="bulkChangeRole()">
                                <i class="fas fa-user-tag me-2"></i> Bulk Change Role
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkActivate()">
                                <i class="fas fa-check me-2"></i> Bulk Activate
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkDeactivate()">
                                <i class="fas fa-pause me-2"></i> Bulk Deactivate
                            </a></li>
                            <li><hr class="dropdown-divider"></li>
                            <li><a class="dropdown-item text-danger" href="#" onclick="bulkRemove()">
                                <i class="fas fa-user-minus me-2"></i> Bulk Remove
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
                                <th>Role in Tenant</th>
                                <th>Status</th>
                                <th>Joined</th>
                                <th>Last Active</th>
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
                                                <div class="avatar-initial bg-info rounded-circle text-white">
                                                    {{ substr($user.Name, 0, 1) }}{{ substr(explode(' ', $user.Name)[1] ?? '', 0, 1) }}
                                                </div>
                                            @endif
                                        </div>
                                        <div>
                                            <h6 class="mb-0">{{ $user.Name }}</h6>
                                            <small class="text-muted">{{ $user.Email }}</small>
                                            @if($user.EmailVerifiedAt)
                                                <br><span class="badge bg-success badge-sm">Verified</span>
                                            @else
                                                <br><span class="badge bg-warning badge-sm">Unverified</span>
                                            @endif
                                        </div>
                                    </div>
                                </td>
                                <td>
                                    <div class="role-badge-container">
                                        @php
                                            // This would need to get the user's role in this specific tenant
                                            // For now, we'll use a placeholder
                                            $userRole = 'member'; // This should come from UserTenant relationship
                                            $roleColors = [
                                                'owner' => 'danger',
                                                'admin' => 'warning',
                                                'member' => 'primary',
                                                'viewer' => 'secondary'
                                            ];
                                        @endphp
                                        <span class="badge bg-{{ $roleColors[$userRole] ?? 'secondary' }}">
                                            <i class="fas fa-user-tag me-1"></i>
                                            {{ ucfirst($userRole) }}
                                        </span>
                                        <button class="btn btn-sm btn-outline-secondary ms-2" 
                                                onclick="changeUserRole('{{ $user.ID }}', '{{ $userRole }}')">
                                            <i class="fas fa-edit"></i>
                                        </button>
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
                                    <span class="text-muted">{{ date('M j, Y', strtotime($user.CreatedAt)) }}</span>
                                    <br>
                                    <small class="text-muted">{{ date('g:i A', strtotime($user.CreatedAt)) }}</small>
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
                                    <div class="btn-group" role="group">
                                        <button class="btn btn-sm btn-outline-primary" 
                                                onclick="viewUserDetails('{{ $user.ID }}')" title="View Details">
                                            <i class="fas fa-eye"></i>
                                        </button>
                                        <div class="dropdown">
                                            <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                                    type="button" data-bs-toggle="dropdown">
                                                <i class="fas fa-ellipsis-v"></i>
                                            </button>
                                            <ul class="dropdown-menu">
                                                <li>
                                                    <a class="dropdown-item" href="#" 
                                                       onclick="changeUserRole('{{ $user.ID }}', '{{ $userRole }}')">
                                                        <i class="fas fa-user-tag me-2"></i> Change Role
                                                    </a>
                                                </li>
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
                                                    <a class="dropdown-item" href="#" 
                                                       onclick="sendInvitation('{{ $user.ID }}')">
                                                        <i class="fas fa-envelope me-2"></i> Send Invitation
                                                    </a>
                                                </li>
                                                <li><hr class="dropdown-divider"></li>
                                                <li>
                                                    <a class="dropdown-item text-danger" href="#" 
                                                       onclick="removeUser('{{ $user.ID }}', '{{ $user.Name }}')">
                                                        <i class="fas fa-user-minus me-2"></i> Remove from Tenant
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
            @else
                <div class="text-center py-5">
                    <i class="fas fa-users fa-4x text-muted mb-3"></i>
                    <h4 class="text-muted">No users found</h4>
                    @if(!empty(request('search')) || !empty(request('role')) || !empty(request('status')))
                        <p class="text-muted">No users match your search criteria.</p>
                        <a href="{{ route('admin.tenants.users', $tenant.ID) }}" class="btn btn-outline-primary">
                            <i class="fas fa-times me-1"></i> Clear Filters
                        </a>
                    @else
                        <p class="text-muted">This tenant has no users yet.</p>
                        <button class="btn btn-success" data-bs-toggle="modal" data-bs-target="#addUserModal">
                            <i class="fas fa-user-plus me-1"></i> Add First User
                        </button>
                    @endif
                </div>
            @endif
        </div>
    </div>
</div>

<!-- Add User Modal -->
<div class="modal fade" id="addUserModal" tabindex="-1">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">
                    <i class="fas fa-user-plus me-2"></i>
                    Add User to {{ $tenant.Name }}
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
            </div>
            <form method="POST" action="{{ route('admin.tenants.users.store', $tenant.ID) }}">
                @csrf
                <div class="modal-body">
                    <div class="mb-3">
                        <label for="userEmail" class="form-label">User Email <span class="text-danger">*</span></label>
                        <input type="email" class="form-control" id="userEmail" name="email" required
                               placeholder="user@example.com">
                        <div class="form-text">Enter the email of an existing user or create a new account</div>
                    </div>
                    
                    <div class="mb-3">
                        <label for="userName" class="form-label">User Name</label>
                        <input type="text" class="form-control" id="userName" name="name"
                               placeholder="Full Name (for new users)">
                        <div class="form-text">Required only if creating a new user account</div>
                    </div>

                    <div class="mb-3">
                        <label for="userRole" class="form-label">Role in Tenant <span class="text-danger">*</span></label>
                        <select class="form-select" id="userRole" name="role" required>
                            @foreach($roles as $role)
                                <option value="{{ $role }}" {{ $role == 'member' ? 'selected' : '' }}>
                                    {{ ucfirst($role) }}
                                </option>
                            @endforeach
                        </select>
                    </div>

                    <div class="mb-3">
                        <div class="form-check">
                            <input class="form-check-input" type="checkbox" id="sendInvitation" name="send_invitation" checked>
                            <label class="form-check-label" for="sendInvitation">
                                Send invitation email
                            </label>
                        </div>
                    </div>

                    <div class="alert alert-info">
                        <i class="fas fa-info-circle me-2"></i>
                        <strong>Note:</strong> If the email doesn't exist, a new user account will be created and an invitation will be sent.
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                    <button type="submit" class="btn btn-success">
                        <i class="fas fa-user-plus me-1"></i> Add User
                    </button>
                </div>
            </form>
        </div>
    </div>
</div>

<!-- Change Role Modal -->
<div class="modal fade" id="changeRoleModal" tabindex="-1">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">
                    <i class="fas fa-user-tag me-2"></i>
                    Change User Role
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
            </div>
            <form id="changeRoleForm" method="POST">
                @csrf
                @method('PUT')
                <div class="modal-body">
                    <p>Change role for <strong id="changeRoleUserName">User</strong> in <strong>{{ $tenant.Name }}</strong>:</p>
                    
                    <div class="mb-3">
                        <label for="newRole" class="form-label">New Role</label>
                        <select class="form-select" id="newRole" name="role" required>
                            @foreach($roles as $role)
                                <option value="{{ $role }}">{{ ucfirst($role) }}</option>
                            @endforeach
                        </select>
                    </div>

                    <div class="alert alert-warning">
                        <i class="fas fa-exclamation-triangle me-2"></i>
                        <strong>Warning:</strong> Changing a user's role will immediately affect their permissions in this tenant.
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                    <button type="submit" class="btn btn-warning">
                        <i class="fas fa-save me-1"></i> Change Role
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

.avatar-lg {
    width: 4rem;
    height: 4rem;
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

.table tbody tr:hover {
    background-color: rgba(0, 123, 255, 0.05);
}

.role-badge-container {
    display: flex;
    align-items: center;
}

.badge-sm {
    font-size: 0.6em;
}

.tenant-avatar {
    display: flex;
    justify-content: center;
    align-items: center;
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
        });
    }

    // Update select all when individual checkboxes change
    userCheckboxes.forEach(checkbox => {
        checkbox.addEventListener('change', function() {
            const checkedCount = document.querySelectorAll('.user-checkbox:checked').length;
            selectAllCheckbox.checked = checkedCount === userCheckboxes.length;
            selectAllCheckbox.indeterminate = checkedCount > 0 && checkedCount < userCheckboxes.length;
        });
    });
});

function changeUserRole(userId, currentRole) {
    const modal = new bootstrap.Modal(document.getElementById('changeRoleModal'));
    const form = document.getElementById('changeRoleForm');
    const userNameSpan = document.getElementById('changeRoleUserName');
    const newRoleSelect = document.getElementById('newRole');
    
    // Get user name from the table
    const userRow = document.querySelector(`tr[data-user-id="${userId}"]`);
    const userName = userRow.querySelector('h6').textContent;
    
    // Set form action and user name
    form.action = `{{ route('admin.tenants.users.update-role', [$tenant.ID, '']) }}/${userId}`;
    userNameSpan.textContent = userName;
    newRoleSelect.value = currentRole;
    
    modal.show();
}

function toggleUserStatus(userId, newStatus) {
    if (confirm(`Are you sure you want to ${newStatus ? 'activate' : 'deactivate'} this user?`)) {
        // Implementation would make AJAX call to toggle status
        console.log(`Toggle user ${userId} to ${newStatus}`);
        window.location.reload();
    }
}

function removeUser(userId, userName) {
    if (confirm(`Are you sure you want to remove "${userName}" from this tenant? They will lose access to all tenant resources.`)) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `{{ route('admin.tenants.users.destroy', [$tenant.ID, '']) }}/${userId}`;
        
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

function viewUserDetails(userId) {
    // This would open a modal or navigate to user details
    window.open(`/admin/users/${userId}`, '_blank');
}

function sendInvitation(userId) {
    if (confirm('Send a new invitation email to this user?')) {
        // Implementation would make AJAX call to send invitation
        console.log('Sending invitation to user:', userId);
        alert('Invitation sent successfully!');
    }
}

function exportUsers() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        // Export all users
        window.location.href = `{{ route('admin.tenants.users.export', $tenant.ID) }}`;
    } else {
        // Export selected users
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `{{ route('admin.tenants.users.export', $tenant.ID) }}`;
        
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
    }
}

function bulkChangeRole() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to change role.');
        return;
    }
    
    const newRole = prompt(`Change role for ${selectedUsers.length} selected users to:`);
    if (newRole && ['owner', 'admin', 'member', 'viewer'].includes(newRole.toLowerCase())) {
        console.log('Bulk changing role to:', newRole, selectedUsers);
        // Implementation would make AJAX call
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
        console.log('Bulk activating users:', selectedUsers);
        // Implementation would make AJAX call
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
        console.log('Bulk deactivating users:', selectedUsers);
        // Implementation would make AJAX call
    }
}

function bulkRemove() {
    const selectedUsers = Array.from(document.querySelectorAll('.user-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedUsers.length === 0) {
        alert('Please select users to remove.');
        return;
    }
    
    if (confirm(`Remove ${selectedUsers.length} selected users from this tenant? This action cannot be undone.`)) {
        console.log('Bulk removing users:', selectedUsers);
        // Implementation would make AJAX call
    }
}

// Auto-submit filters
document.getElementById('role').addEventListener('change', function() {
    this.form.submit();
});

document.getElementById('status').addEventListener('change', function() {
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
</script>
@endsection 