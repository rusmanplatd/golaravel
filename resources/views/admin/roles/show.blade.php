@extends('layouts.app')

@section('title', 'Role Details')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-user-tag text-primary me-2"></i>
                Role: {{ $role->name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.roles.index') }}">Roles</a></li>
                    <li class="breadcrumb-item active">{{ $role->name }}</li>
                </ol>
            </nav>
        </div>
        <div>
            <a href="{{ route('admin.roles.edit', $role->id) }}" class="btn btn-warning me-2">
                <i class="fas fa-edit me-1"></i> Edit Role
            </a>
            <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Roles
            </a>
        </div>
    </div>

    <div class="row">
        <!-- Role Information -->
        <div class="col-lg-4">
            <div class="card shadow-sm">
                <div class="card-header bg-primary text-white">
                    <h5 class="card-title mb-0">
                        <i class="fas fa-info-circle me-2"></i>
                        Role Information
                    </h5>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <label class="form-label text-muted">Name</label>
                        <div class="fw-bold">{{ $role->name }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Guard</label>
                        <div>
                            <span class="badge bg-{{ $role->guard_name == 'web' ? 'primary' : 'success' }} fs-6">
                                {{ ucfirst($role->guard_name) }}
                            </span>
                        </div>
                    </div>
                    
                    @if($role->description)
                        <div class="mb-3">
                            <label class="form-label text-muted">Description</label>
                            <div>{{ $role->description }}</div>
                        </div>
                    @endif
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Created</label>
                        <div>{{ $role->created_at->format('M j, Y \a\t g:i A') }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Last Updated</label>
                        <div>{{ $role->updated_at->format('M j, Y \a\t g:i A') }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Role ID</label>
                        <div class="font-monospace small">{{ $role->id }}</div>
                    </div>
                </div>
            </div>

            <!-- Statistics -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-success text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-chart-bar me-2"></i>
                        Statistics
                    </h6>
                </div>
                <div class="card-body">
                    <div class="row text-center">
                        <div class="col-6">
                            <div class="border-end">
                                <h3 class="text-primary mb-0">{{ $role->users_count ?? 0 }}</h3>
                                <small class="text-muted">Users</small>
                            </div>
                        </div>
                        <div class="col-6">
                            <h3 class="text-success mb-0">{{ $role->permissions_count ?? 0 }}</h3>
                            <small class="text-muted">Permissions</small>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Actions -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-warning text-dark">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-cogs me-2"></i>
                        Actions
                    </h6>
                </div>
                <div class="card-body">
                    <div class="d-grid gap-2">
                        <a href="{{ route('admin.roles.edit', $role->id) }}" class="btn btn-warning">
                            <i class="fas fa-edit me-1"></i> Edit Role
                        </a>
                        <button type="button" class="btn btn-info" onclick="copyRoleId()">
                            <i class="fas fa-copy me-1"></i> Copy Role ID
                        </button>
                        @if($role->name !== 'super-admin')
                            <button type="button" class="btn btn-outline-danger" 
                                    onclick="confirmDelete('{{ $role->id }}', '{{ $role->name }}')">
                                <i class="fas fa-trash me-1"></i> Delete Role
                            </button>
                        @endif
                    </div>
                </div>
            </div>
        </div>

        <!-- Permissions -->
        <div class="col-lg-8">
            <div class="card shadow-sm">
                <div class="card-header bg-white py-3">
                    <div class="d-flex justify-content-between align-items-center">
                        <h5 class="card-title mb-0">
                            <i class="fas fa-key text-success me-2"></i>
                            Permissions ({{ count($role->permissions ?? []) }})
                        </h5>
                        <a href="{{ route('admin.roles.edit', $role->id) }}" class="btn btn-sm btn-outline-primary">
                            <i class="fas fa-edit me-1"></i> Manage Permissions
                        </a>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($role->permissions) && count($role->permissions) > 0)
                        @php
                            $groupedPermissions = collect($role->permissions)->groupBy(function($permission) {
                                return explode('.', $permission->name)[0];
                            });
                        @endphp
                        
                        @foreach($groupedPermissions as $group => $permissions)
                            <div class="mb-4">
                                <h6 class="text-primary border-bottom pb-2">
                                    <i class="fas fa-folder me-2"></i>
                                    {{ ucfirst(str_replace('_', ' ', $group)) }} Permissions
                                </h6>
                                <div class="row">
                                    @foreach($permissions as $permission)
                                        <div class="col-md-6 col-lg-4 mb-2">
                                            <div class="d-flex align-items-center">
                                                <i class="fas fa-check-circle text-success me-2"></i>
                                                <span class="small">{{ $permission->name }}</span>
                                            </div>
                                        </div>
                                    @endforeach
                                </div>
                            </div>
                        @endforeach
                    @else
                        <div class="text-center py-5 text-muted">
                            <i class="fas fa-key fa-3x mb-3"></i>
                            <h5>No Permissions Assigned</h5>
                            <p>This role doesn't have any permissions assigned yet.</p>
                            <a href="{{ route('admin.roles.edit', $role->id) }}" class="btn btn-primary">
                                <i class="fas fa-plus me-1"></i> Assign Permissions
                            </a>
                        </div>
                    @endif
                </div>
            </div>

            <!-- Users with this Role -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-white py-3">
                    <div class="d-flex justify-content-between align-items-center">
                        <h5 class="card-title mb-0">
                            <i class="fas fa-users text-info me-2"></i>
                            Users with this Role ({{ count($role->users ?? []) }})
                        </h5>
                        <div>
                            <button type="button" class="btn btn-sm btn-outline-success" onclick="assignUserModal()">
                                <i class="fas fa-plus me-1"></i> Assign User
                            </button>
                        </div>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($role->users) && count($role->users) > 0)
                        <div class="table-responsive">
                            <table class="table table-hover">
                                <thead class="table-light">
                                    <tr>
                                        <th>User</th>
                                        <th>Email</th>
                                        <th>Status</th>
                                        <th>Assigned</th>
                                        <th>Actions</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    @foreach($role->users as $user)
                                        <tr>
                                            <td>
                                                <div class="d-flex align-items-center">
                                                    <div class="avatar-sm bg-primary rounded-circle d-flex align-items-center justify-content-center text-white me-3">
                                                        {{ strtoupper(substr($user->name, 0, 1)) }}
                                                    </div>
                                                    <div>
                                                        <div class="fw-bold">{{ $user->name }}</div>
                                                        <small class="text-muted">ID: {{ $user->id }}</small>
                                                    </div>
                                                </div>
                                            </td>
                                            <td>{{ $user->email }}</td>
                                            <td>
                                                <span class="badge bg-{{ $user->is_active ? 'success' : 'secondary' }}">
                                                    {{ $user->is_active ? 'Active' : 'Inactive' }}
                                                </span>
                                            </td>
                                            <td>
                                                <small class="text-muted">
                                                    {{ $user->pivot->created_at ?? 'N/A' }}
                                                </small>
                                            </td>
                                            <td>
                                                <div class="btn-group btn-group-sm">
                                                    <a href="{{ route('admin.users.show', $user->id) }}" class="btn btn-outline-info">
                                                        <i class="fas fa-eye"></i>
                                                    </a>
                                                    <button type="button" class="btn btn-outline-danger" 
                                                            onclick="confirmRemoveUser('{{ $user->id }}', '{{ $user->name }}', '{{ $role->id }}')">
                                                        <i class="fas fa-times"></i>
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                    @endforeach
                                </tbody>
                            </table>
                        </div>
                    @else
                        <div class="text-center py-5 text-muted">
                            <i class="fas fa-users fa-3x mb-3"></i>
                            <h5>No Users Assigned</h5>
                            <p>No users have been assigned to this role yet.</p>
                            <button type="button" class="btn btn-primary" onclick="assignUserModal()">
                                <i class="fas fa-plus me-1"></i> Assign Users
                            </button>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>
</div>

<!-- Delete Confirmation Modal -->
<div class="modal fade" id="deleteModal" tabindex="-1" aria-labelledby="deleteModalLabel" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="deleteModalLabel">
                    <i class="fas fa-exclamation-triangle text-danger me-2"></i>
                    Confirm Delete
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <p>Are you sure you want to delete the role <strong id="deleteRoleName"></strong>?</p>
                <div class="alert alert-warning">
                    <i class="fas fa-exclamation-triangle me-2"></i>
                    This action cannot be undone. All users with this role will lose their permissions.
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <form id="deleteForm" method="POST" style="display: inline;">
                    @csrf
                    @method('DELETE')
                    <button type="submit" class="btn btn-danger">
                        <i class="fas fa-trash me-1"></i> Delete Role
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>

<!-- Remove User Modal -->
<div class="modal fade" id="removeUserModal" tabindex="-1" aria-labelledby="removeUserModalLabel" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="removeUserModalLabel">
                    <i class="fas fa-user-times text-warning me-2"></i>
                    Remove User from Role
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <p>Are you sure you want to remove <strong id="removeUserName"></strong> from the role <strong>{{ $role->name }}</strong>?</p>
                <div class="alert alert-info">
                    <i class="fas fa-info-circle me-2"></i>
                    The user will lose all permissions associated with this role.
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <form id="removeUserForm" method="POST" style="display: inline;">
                    @csrf
                    @method('DELETE')
                    <button type="submit" class="btn btn-warning">
                        <i class="fas fa-user-times me-1"></i> Remove User
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>

<!-- Assign User Modal -->
<div class="modal fade" id="assignUserModal" tabindex="-1" aria-labelledby="assignUserModalLabel" aria-hidden="true">
    <div class="modal-dialog modal-lg">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="assignUserModalLabel">
                    <i class="fas fa-user-plus text-success me-2"></i>
                    Assign Users to Role
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <form id="assignUserForm" method="POST" action="{{ route('admin.roles.assign-users', $role->id) }}">
                    @csrf
                    <div class="mb-3">
                        <label for="users" class="form-label">Select Users</label>
                        <select class="form-select" id="users" name="users[]" multiple required>
                            @if(isset($availableUsers))
                                @foreach($availableUsers as $user)
                                    <option value="{{ $user->id }}">{{ $user->name }} ({{ $user->email }})</option>
                                @endforeach
                            @endif
                        </select>
                        <div class="form-text">Hold Ctrl/Cmd to select multiple users</div>
                    </div>
                </form>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <button type="submit" form="assignUserForm" class="btn btn-success">
                    <i class="fas fa-user-plus me-1"></i> Assign Users
                </button>
            </div>
        </div>
    </div>
</div>

<script>
function copyRoleId() {
    const roleId = '{{ $role->id }}';
    navigator.clipboard.writeText(roleId).then(function() {
        // Show success message
        const btn = event.target.closest('button');
        const originalText = btn.innerHTML;
        btn.innerHTML = '<i class="fas fa-check me-1"></i> Copied!';
        btn.classList.remove('btn-info');
        btn.classList.add('btn-success');
        
        setTimeout(function() {
            btn.innerHTML = originalText;
            btn.classList.remove('btn-success');
            btn.classList.add('btn-info');
        }, 2000);
    });
}

function confirmDelete(roleId, roleName) {
    document.getElementById('deleteRoleName').textContent = roleName;
    document.getElementById('deleteForm').action = '/admin/roles/' + roleId;
    new bootstrap.Modal(document.getElementById('deleteModal')).show();
}

function confirmRemoveUser(userId, userName, roleId) {
    document.getElementById('removeUserName').textContent = userName;
    document.getElementById('removeUserForm').action = '/admin/roles/' + roleId + '/users/' + userId;
    new bootstrap.Modal(document.getElementById('removeUserModal')).show();
}

function assignUserModal() {
    new bootstrap.Modal(document.getElementById('assignUserModal')).show();
}
</script>

<style>
.avatar-sm {
    width: 40px;
    height: 40px;
    font-size: 14px;
}
</style>
@endsection 