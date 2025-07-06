@extends('layouts.app')

@section('title', 'Permission Details')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-key text-primary me-2"></i>
                Permission: {{ $permission->name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.permissions.index') }}">Permissions</a></li>
                    <li class="breadcrumb-item active">{{ $permission->name }}</li>
                </ol>
            </nav>
        </div>
        <div>
            <a href="{{ route('admin.permissions.edit', $permission->id) }}" class="btn btn-warning me-2">
                <i class="fas fa-edit me-1"></i> Edit Permission
            </a>
            <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Permissions
            </a>
        </div>
    </div>

    <div class="row">
        <!-- Permission Information -->
        <div class="col-lg-4">
            <div class="card shadow-sm">
                <div class="card-header bg-primary text-white">
                    <h5 class="card-title mb-0">
                        <i class="fas fa-info-circle me-2"></i>
                        Permission Information
                    </h5>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <label class="form-label text-muted">Name</label>
                        <div class="fw-bold">{{ $permission->name }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Guard</label>
                        <div>
                            <span class="badge bg-{{ $permission->guard_name == 'web' ? 'primary' : 'success' }} fs-6">
                                {{ ucfirst($permission->guard_name) }}
                            </span>
                        </div>
                    </div>
                    
                    @if($permission->category)
                        <div class="mb-3">
                            <label class="form-label text-muted">Category</label>
                            <div>
                                <span class="badge bg-info fs-6">{{ ucfirst($permission->category) }}</span>
                            </div>
                        </div>
                    @endif
                    
                    @if($permission->description)
                        <div class="mb-3">
                            <label class="form-label text-muted">Description</label>
                            <div>{{ $permission->description }}</div>
                        </div>
                    @endif
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Created</label>
                        <div>{{ $permission->created_at->format('M j, Y \a\t g:i A') }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Last Updated</label>
                        <div>{{ $permission->updated_at->format('M j, Y \a\t g:i A') }}</div>
                    </div>
                    
                    <div class="mb-3">
                        <label class="form-label text-muted">Permission ID</label>
                        <div class="font-monospace small">{{ $permission->id }}</div>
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
                                <h3 class="text-primary mb-0">{{ $permission->roles_count ?? 0 }}</h3>
                                <small class="text-muted">Roles</small>
                            </div>
                        </div>
                        <div class="col-6">
                            <h3 class="text-success mb-0">{{ $permission->users_count ?? 0 }}</h3>
                            <small class="text-muted">Users</small>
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
                        <a href="{{ route('admin.permissions.edit', $permission->id) }}" class="btn btn-warning">
                            <i class="fas fa-edit me-1"></i> Edit Permission
                        </a>
                        <button type="button" class="btn btn-info" onclick="copyPermissionId()">
                            <i class="fas fa-copy me-1"></i> Copy Permission ID
                        </button>
                        <button type="button" class="btn btn-outline-danger" 
                                onclick="confirmDelete('{{ $permission->id }}', '{{ $permission->name }}')">
                            <i class="fas fa-trash me-1"></i> Delete Permission
                        </button>
                    </div>
                </div>
            </div>
        </div>

        <!-- Roles and Users -->
        <div class="col-lg-8">
            <!-- Roles with this Permission -->
            <div class="card shadow-sm">
                <div class="card-header bg-white py-3">
                    <div class="d-flex justify-content-between align-items-center">
                        <h5 class="card-title mb-0">
                            <i class="fas fa-user-tag text-info me-2"></i>
                            Roles with this Permission ({{ count($permission->roles ?? []) }})
                        </h5>
                        <div>
                            <button type="button" class="btn btn-sm btn-outline-success" onclick="assignRoleModal()">
                                <i class="fas fa-plus me-1"></i> Assign Role
                            </button>
                        </div>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($permission->roles) && count($permission->roles) > 0)
                        <div class="table-responsive">
                            <table class="table table-hover">
                                <thead class="table-light">
                                    <tr>
                                        <th>Role</th>
                                        <th>Guard</th>
                                        <th>Users</th>
                                        <th>Created</th>
                                        <th>Actions</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    @foreach($permission->roles as $role)
                                        <tr>
                                            <td>
                                                <div class="d-flex align-items-center">
                                                    <div class="avatar-sm bg-primary rounded-circle d-flex align-items-center justify-content-center text-white me-3">
                                                        <i class="fas fa-user-tag"></i>
                                                    </div>
                                                    <div>
                                                        <div class="fw-bold">{{ $role->name }}</div>
                                                        <small class="text-muted">ID: {{ $role->id }}</small>
                                                    </div>
                                                </div>
                                            </td>
                                            <td>
                                                <span class="badge bg-{{ $role->guard_name == 'web' ? 'primary' : 'success' }}">
                                                    {{ ucfirst($role->guard_name) }}
                                                </span>
                                            </td>
                                            <td>
                                                <span class="badge bg-secondary">{{ $role->users_count ?? 0 }}</span>
                                            </td>
                                            <td>
                                                <small class="text-muted">
                                                    {{ $role->created_at->format('M j, Y') }}
                                                </small>
                                            </td>
                                            <td>
                                                <div class="btn-group btn-group-sm">
                                                    <a href="{{ route('admin.roles.show', $role->id) }}" class="btn btn-outline-info">
                                                        <i class="fas fa-eye"></i>
                                                    </a>
                                                    <button type="button" class="btn btn-outline-danger" 
                                                            onclick="confirmRevokeRole('{{ $role->id }}', '{{ $role->name }}', '{{ $permission->id }}')">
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
                            <i class="fas fa-user-tag fa-3x mb-3"></i>
                            <h5>No Roles Assigned</h5>
                            <p>This permission hasn't been assigned to any roles yet.</p>
                            <button type="button" class="btn btn-primary" onclick="assignRoleModal()">
                                <i class="fas fa-plus me-1"></i> Assign to Roles
                            </button>
                        </div>
                    @endif
                </div>
            </div>

            <!-- Users with this Permission (Direct) -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-white py-3">
                    <div class="d-flex justify-content-between align-items-center">
                        <h5 class="card-title mb-0">
                            <i class="fas fa-users text-warning me-2"></i>
                            Users with Direct Permission ({{ count($permission->users ?? []) }})
                        </h5>
                        <div>
                            <button type="button" class="btn btn-sm btn-outline-success" onclick="assignUserModal()">
                                <i class="fas fa-plus me-1"></i> Assign User
                            </button>
                        </div>
                    </div>
                </div>
                <div class="card-body">
                    @if(isset($permission->users) && count($permission->users) > 0)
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
                                    @foreach($permission->users as $user)
                                        <tr>
                                            <td>
                                                <div class="d-flex align-items-center">
                                                    <div class="avatar-sm bg-success rounded-circle d-flex align-items-center justify-content-center text-white me-3">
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
                                                            onclick="confirmRevokeUser('{{ $user->id }}', '{{ $user->name }}', '{{ $permission->id }}')">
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
                            <h5>No Direct User Assignments</h5>
                            <p>This permission hasn't been directly assigned to any users.</p>
                            <button type="button" class="btn btn-primary" onclick="assignUserModal()">
                                <i class="fas fa-plus me-1"></i> Assign to Users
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
                <p>Are you sure you want to delete the permission <strong id="deletePermissionName"></strong>?</p>
                <div class="alert alert-warning">
                    <i class="fas fa-exclamation-triangle me-2"></i>
                    This action cannot be undone. All roles and users with this permission will lose access.
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <form id="deleteForm" method="POST" style="display: inline;">
                    @csrf
                    @method('DELETE')
                    <button type="submit" class="btn btn-danger">
                        <i class="fas fa-trash me-1"></i> Delete Permission
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>

<!-- Revoke Role Modal -->
<div class="modal fade" id="revokeRoleModal" tabindex="-1" aria-labelledby="revokeRoleModalLabel" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="revokeRoleModalLabel">
                    <i class="fas fa-user-times text-warning me-2"></i>
                    Revoke Permission from Role
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <p>Are you sure you want to revoke the permission <strong>{{ $permission->name }}</strong> from the role <strong id="revokeRoleName"></strong>?</p>
                <div class="alert alert-info">
                    <i class="fas fa-info-circle me-2"></i>
                    All users with this role will lose this permission.
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <form id="revokeRoleForm" method="POST" style="display: inline;">
                    @csrf
                    @method('DELETE')
                    <button type="submit" class="btn btn-warning">
                        <i class="fas fa-user-times me-1"></i> Revoke Permission
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>

<!-- Revoke User Modal -->
<div class="modal fade" id="revokeUserModal" tabindex="-1" aria-labelledby="revokeUserModalLabel" aria-hidden="true">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="revokeUserModalLabel">
                    <i class="fas fa-user-times text-warning me-2"></i>
                    Revoke Permission from User
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <p>Are you sure you want to revoke the permission <strong>{{ $permission->name }}</strong> from <strong id="revokeUserName"></strong>?</p>
                <div class="alert alert-info">
                    <i class="fas fa-info-circle me-2"></i>
                    This will remove direct permission assignment. User may still have access via roles.
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <form id="revokeUserForm" method="POST" style="display: inline;">
                    @csrf
                    @method('DELETE')
                    <button type="submit" class="btn btn-warning">
                        <i class="fas fa-user-times me-1"></i> Revoke Permission
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>

<!-- Assign Role Modal -->
<div class="modal fade" id="assignRoleModal" tabindex="-1" aria-labelledby="assignRoleModalLabel" aria-hidden="true">
    <div class="modal-dialog modal-lg">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title" id="assignRoleModalLabel">
                    <i class="fas fa-user-plus text-success me-2"></i>
                    Assign Permission to Roles
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <form id="assignRoleForm" method="POST" action="{{ route('admin.permissions.assign-roles', $permission->id) }}">
                    @csrf
                    <div class="mb-3">
                        <label for="roles" class="form-label">Select Roles</label>
                        <select class="form-select" id="roles" name="roles[]" multiple required>
                            @if(isset($availableRoles))
                                @foreach($availableRoles as $role)
                                    <option value="{{ $role->id }}">{{ $role->name }} ({{ $role->guard_name }})</option>
                                @endforeach
                            @endif
                        </select>
                        <div class="form-text">Hold Ctrl/Cmd to select multiple roles</div>
                    </div>
                </form>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Cancel</button>
                <button type="submit" form="assignRoleForm" class="btn btn-success">
                    <i class="fas fa-user-plus me-1"></i> Assign Permission
                </button>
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
                    Assign Permission to Users
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <form id="assignUserForm" method="POST" action="{{ route('admin.permissions.assign-users', $permission->id) }}">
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
                    <i class="fas fa-user-plus me-1"></i> Assign Permission
                </button>
            </div>
        </div>
    </div>
</div>

<script>
function copyPermissionId() {
    const permissionId = '{{ $permission->id }}';
    navigator.clipboard.writeText(permissionId).then(function() {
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

function confirmDelete(permissionId, permissionName) {
    document.getElementById('deletePermissionName').textContent = permissionName;
    document.getElementById('deleteForm').action = '/admin/permissions/' + permissionId;
    new bootstrap.Modal(document.getElementById('deleteModal')).show();
}

function confirmRevokeRole(roleId, roleName, permissionId) {
    document.getElementById('revokeRoleName').textContent = roleName;
    document.getElementById('revokeRoleForm').action = '/admin/permissions/' + permissionId + '/roles/' + roleId;
    new bootstrap.Modal(document.getElementById('revokeRoleModal')).show();
}

function confirmRevokeUser(userId, userName, permissionId) {
    document.getElementById('revokeUserName').textContent = userName;
    document.getElementById('revokeUserForm').action = '/admin/permissions/' + permissionId + '/users/' + userId;
    new bootstrap.Modal(document.getElementById('revokeUserModal')).show();
}

function assignRoleModal() {
    new bootstrap.Modal(document.getElementById('assignRoleModal')).show();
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