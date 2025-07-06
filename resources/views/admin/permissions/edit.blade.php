@extends('layouts.app')

@section('title', 'Edit Permission')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-edit text-warning me-2"></i>
                Edit Permission: {{ $permission->name }}
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.permissions.index') }}">Permissions</a></li>
                    <li class="breadcrumb-item active">Edit</li>
                </ol>
            </nav>
        </div>
        <div>
            <a href="{{ route('admin.permissions.show', $permission->id) }}" class="btn btn-outline-info me-2">
                <i class="fas fa-eye me-1"></i> View Permission
            </a>
            <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Permissions
            </a>
        </div>
    </div>

    <div class="row">
        <div class="col-lg-8">
            <!-- Main Form -->
            <div class="card shadow-sm">
                <div class="card-header bg-white py-3">
                    <h5 class="card-title mb-0">
                        <i class="fas fa-info-circle text-primary me-2"></i>
                        Permission Information
                    </h5>
                </div>
                <div class="card-body">
                    <form method="POST" action="{{ route('admin.permissions.update', $permission->id) }}" id="editPermissionForm">
                        @csrf
                        @method('PUT')
                        
                        <div class="row mb-3">
                            <div class="col-md-6">
                                <label for="name" class="form-label">Permission Name <span class="text-danger">*</span></label>
                                <input type="text" class="form-control @error('name') is-invalid @enderror" 
                                       id="name" name="name" value="{{ old('name', $permission->name) }}" 
                                       placeholder="Enter permission name" required>
                                @error('name')
                                    <div class="invalid-feedback">{{ $message }}</div>
                                @enderror
                                <div class="form-text">Use dot notation (e.g., users.create, posts.edit)</div>
                            </div>
                            <div class="col-md-6">
                                <label for="guard_name" class="form-label">Guard <span class="text-danger">*</span></label>
                                <select class="form-select @error('guard_name') is-invalid @enderror" 
                                        id="guard_name" name="guard_name" required>
                                    <option value="">Select Guard</option>
                                    <option value="web" {{ old('guard_name', $permission->guard_name) == 'web' ? 'selected' : '' }}>Web</option>
                                    <option value="api" {{ old('guard_name', $permission->guard_name) == 'api' ? 'selected' : '' }}>API</option>
                                </select>
                                @error('guard_name')
                                    <div class="invalid-feedback">{{ $message }}</div>
                                @enderror
                            </div>
                        </div>

                        <div class="mb-3">
                            <label for="description" class="form-label">Description</label>
                            <textarea class="form-control @error('description') is-invalid @enderror" 
                                      id="description" name="description" rows="3" 
                                      placeholder="Enter permission description">{{ old('description', $permission->description ?? '') }}</textarea>
                            @error('description')
                                <div class="invalid-feedback">{{ $message }}</div>
                            @enderror
                        </div>

                        <!-- Permission Category -->
                        <div class="mb-3">
                            <label for="category" class="form-label">Category</label>
                            <select class="form-select @error('category') is-invalid @enderror" 
                                    id="category" name="category">
                                <option value="">Select Category</option>
                                <option value="users" {{ old('category', $permission->category ?? '') == 'users' ? 'selected' : '' }}>Users</option>
                                <option value="roles" {{ old('category', $permission->category ?? '') == 'roles' ? 'selected' : '' }}>Roles</option>
                                <option value="permissions" {{ old('category', $permission->category ?? '') == 'permissions' ? 'selected' : '' }}>Permissions</option>
                                <option value="tenants" {{ old('category', $permission->category ?? '') == 'tenants' ? 'selected' : '' }}>Tenants</option>
                                <option value="settings" {{ old('category', $permission->category ?? '') == 'settings' ? 'selected' : '' }}>Settings</option>
                                <option value="dashboard" {{ old('category', $permission->category ?? '') == 'dashboard' ? 'selected' : '' }}>Dashboard</option>
                                <option value="activity" {{ old('category', $permission->category ?? '') == 'activity' ? 'selected' : '' }}>Activity</option>
                                <option value="api" {{ old('category', $permission->category ?? '') == 'api' ? 'selected' : '' }}>API</option>
                                <option value="files" {{ old('category', $permission->category ?? '') == 'files' ? 'selected' : '' }}>Files</option>
                                <option value="reports" {{ old('category', $permission->category ?? '') == 'reports' ? 'selected' : '' }}>Reports</option>
                                <option value="audit" {{ old('category', $permission->category ?? '') == 'audit' ? 'selected' : '' }}>Audit</option>
                                <option value="other" {{ old('category', $permission->category ?? '') == 'other' ? 'selected' : '' }}>Other</option>
                            </select>
                            @error('category')
                                <div class="invalid-feedback">{{ $message }}</div>
                            @enderror
                        </div>

                        <!-- Role Assignment -->
                        <div class="mb-4">
                            <label class="form-label">Assign to Roles</label>
                            <div class="card border">
                                <div class="card-header bg-light py-2">
                                    <div class="d-flex justify-content-between align-items-center">
                                        <h6 class="mb-0">Select Roles</h6>
                                        <div>
                                            <button type="button" class="btn btn-sm btn-outline-primary me-2" 
                                                    onclick="selectAllRoles()">
                                                Select All
                                            </button>
                                            <button type="button" class="btn btn-sm btn-outline-secondary" 
                                                    onclick="deselectAllRoles()">
                                                Deselect All
                                            </button>
                                        </div>
                                    </div>
                                </div>
                                <div class="card-body" style="max-height: 300px; overflow-y: auto;">
                                    @if(isset($roles) && count($roles) > 0)
                                        <div class="row">
                                            @foreach($roles as $role)
                                                <div class="col-md-6 col-lg-4 mb-2">
                                                    <div class="form-check">
                                                        <input type="checkbox" class="form-check-input role-checkbox" 
                                                               name="roles[]" value="{{ $role->id }}" 
                                                               id="role_{{ $role->id }}"
                                                               {{ in_array($role->id, old('roles', $permissionRoles ?? [])) ? 'checked' : '' }}>
                                                        <label class="form-check-label" for="role_{{ $role->id }}">
                                                            {{ $role->name }}
                                                            <span class="badge bg-{{ $role->guard_name == 'web' ? 'primary' : 'success' }} ms-1">
                                                                {{ $role->guard_name }}
                                                            </span>
                                                        </label>
                                                    </div>
                                                </div>
                                            @endforeach
                                        </div>
                                    @else
                                        <div class="text-center py-4 text-muted">
                                            <i class="fas fa-user-tag fa-2x mb-3"></i>
                                            <p>No roles available. Create roles first.</p>
                                            <a href="{{ route('admin.roles.create') }}" class="btn btn-primary">
                                                Create Roles
                                            </a>
                                        </div>
                                    @endif
                                </div>
                            </div>
                            @error('roles')
                                <div class="text-danger small mt-1">{{ $message }}</div>
                            @enderror
                        </div>

                        <div class="d-flex justify-content-between">
                            <div>
                                <button type="button" class="btn btn-outline-danger" 
                                        onclick="confirmDelete('{{ $permission->id }}', '{{ $permission->name }}')">
                                    <i class="fas fa-trash me-1"></i> Delete Permission
                                </button>
                            </div>
                            <div class="d-flex gap-2">
                                <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-secondary">
                                    <i class="fas fa-times me-1"></i> Cancel
                                </a>
                                <button type="submit" class="btn btn-warning">
                                    <i class="fas fa-save me-1"></i> Update Permission
                                </button>
                            </div>
                        </div>
                    </form>
                </div>
            </div>
        </div>

        <div class="col-lg-4">
            <!-- Permission Stats -->
            <div class="card shadow-sm">
                <div class="card-header bg-primary text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-chart-bar me-2"></i>
                        Permission Statistics
                    </h6>
                </div>
                <div class="card-body">
                    <div class="row text-center">
                        <div class="col-6">
                            <div class="border-end">
                                <h4 class="text-primary mb-0">{{ $permission->roles_count ?? 0 }}</h4>
                                <small class="text-muted">Roles</small>
                            </div>
                        </div>
                        <div class="col-6">
                            <h4 class="text-success mb-0">{{ $permission->users_count ?? 0 }}</h4>
                            <small class="text-muted">Users</small>
                        </div>
                    </div>
                    <hr>
                    <div class="small">
                        <div class="mb-2">
                            <strong>Created:</strong> {{ $permission->created_at->format('M j, Y') }}
                        </div>
                        <div class="mb-2">
                            <strong>Updated:</strong> {{ $permission->updated_at->format('M j, Y') }}
                        </div>
                        <div class="mb-2">
                            <strong>Guard:</strong> 
                            <span class="badge bg-{{ $permission->guard_name == 'web' ? 'primary' : 'success' }}">
                                {{ ucfirst($permission->guard_name) }}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Help Card -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-info text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-info-circle me-2"></i>
                        Permission Guidelines
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <h6 class="text-primary">Naming Convention</h6>
                        <ul class="small mb-0">
                            <li>Use dot notation for hierarchy</li>
                            <li>Start with resource name</li>
                            <li>Follow with action</li>
                            <li>Examples: users.create, posts.edit</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Common Actions</h6>
                        <ul class="small mb-0">
                            <li><strong>CRUD:</strong> create, read, update, delete</li>
                            <li><strong>Management:</strong> manage, admin, moderate</li>
                            <li><strong>Actions:</strong> export, import, publish</li>
                            <li><strong>Access:</strong> view, access, browse</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Role Assignment</h6>
                        <ul class="small mb-0">
                            <li>Assign permission to relevant roles</li>
                            <li>Consider guard compatibility</li>
                            <li>Review existing assignments</li>
                        </ul>
                    </div>
                </div>
            </div>

            <!-- Preview Card -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-success text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-eye me-2"></i>
                        Permission Preview
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-2">
                        <strong>Name:</strong> <span id="preview-name">{{ $permission->name }}</span>
                    </div>
                    <div class="mb-2">
                        <strong>Guard:</strong> <span id="preview-guard">{{ $permission->guard_name }}</span>
                    </div>
                    <div class="mb-2">
                        <strong>Category:</strong> <span id="preview-category">{{ $permission->category ?? 'Not set' }}</span>
                    </div>
                    <div class="mb-2">
                        <strong>Roles:</strong> <span id="preview-roles">0 selected</span>
                    </div>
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

<script>
document.addEventListener('DOMContentLoaded', function() {
    // Real-time preview updates
    document.getElementById('name').addEventListener('input', function() {
        document.getElementById('preview-name').textContent = this.value || 'Not set';
    });
    
    document.getElementById('guard_name').addEventListener('change', function() {
        document.getElementById('preview-guard').textContent = this.value || 'Not set';
    });
    
    document.getElementById('category').addEventListener('change', function() {
        document.getElementById('preview-category').textContent = this.value || 'Not set';
    });
    
    // Update role count
    function updateRoleCount() {
        const checked = document.querySelectorAll('.role-checkbox:checked').length;
        document.getElementById('preview-roles').textContent = checked + ' selected';
    }
    
    document.querySelectorAll('.role-checkbox').forEach(function(checkbox) {
        checkbox.addEventListener('change', updateRoleCount);
    });
    
    // Initial count
    updateRoleCount();
});

function selectAllRoles() {
    document.querySelectorAll('.role-checkbox').forEach(function(checkbox) {
        checkbox.checked = true;
    });
    updateRoleCount();
}

function deselectAllRoles() {
    document.querySelectorAll('.role-checkbox').forEach(function(checkbox) {
        checkbox.checked = false;
    });
    updateRoleCount();
}

function updateRoleCount() {
    const checked = document.querySelectorAll('.role-checkbox:checked').length;
    document.getElementById('preview-roles').textContent = checked + ' selected';
}

function confirmDelete(permissionId, permissionName) {
    document.getElementById('deletePermissionName').textContent = permissionName;
    document.getElementById('deleteForm').action = '/admin/permissions/' + permissionId;
    new bootstrap.Modal(document.getElementById('deleteModal')).show();
}
</script>
@endsection 