@extends('layouts.app')

@section('title', 'Create Role')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-plus-circle text-success me-2"></i>
                Create Role
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.roles.index') }}">Roles</a></li>
                    <li class="breadcrumb-item active">Create</li>
                </ol>
            </nav>
        </div>
        <div>
            <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Roles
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
                        Role Information
                    </h5>
                </div>
                <div class="card-body">
                    <form method="POST" action="{{ route('admin.roles.store') }}" id="createRoleForm">
                        @csrf
                        
                        <div class="row mb-3">
                            <div class="col-md-6">
                                <label for="name" class="form-label">Role Name <span class="text-danger">*</span></label>
                                <input type="text" class="form-control @error('name') is-invalid @enderror" 
                                       id="name" name="name" value="{{ old('name') }}" 
                                       placeholder="Enter role name" required>
                                @error('name')
                                    <div class="invalid-feedback">{{ $message }}</div>
                                @enderror
                                <div class="form-text">Use lowercase with hyphens (e.g., content-manager)</div>
                            </div>
                            <div class="col-md-6">
                                <label for="guard_name" class="form-label">Guard <span class="text-danger">*</span></label>
                                <select class="form-select @error('guard_name') is-invalid @enderror" 
                                        id="guard_name" name="guard_name" required>
                                    <option value="">Select Guard</option>
                                    <option value="web" {{ old('guard_name') == 'web' ? 'selected' : '' }}>Web</option>
                                    <option value="api" {{ old('guard_name') == 'api' ? 'selected' : '' }}>API</option>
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
                                      placeholder="Enter role description">{{ old('description') }}</textarea>
                            @error('description')
                                <div class="invalid-feedback">{{ $message }}</div>
                            @enderror
                        </div>

                        <!-- Permission Assignment -->
                        <div class="mb-4">
                            <label class="form-label">Permissions</label>
                            <div class="card border">
                                <div class="card-header bg-light py-2">
                                    <div class="d-flex justify-content-between align-items-center">
                                        <h6 class="mb-0">Select Permissions</h6>
                                        <div>
                                            <button type="button" class="btn btn-sm btn-outline-primary me-2" 
                                                    onclick="selectAllPermissions()">
                                                Select All
                                            </button>
                                            <button type="button" class="btn btn-sm btn-outline-secondary" 
                                                    onclick="deselectAllPermissions()">
                                                Deselect All
                                            </button>
                                        </div>
                                    </div>
                                </div>
                                <div class="card-body" style="max-height: 400px; overflow-y: auto;">
                                    @if(isset($permissionGroups) && count($permissionGroups) > 0)
                                        @foreach($permissionGroups as $group => $permissions)
                                            <div class="permission-group mb-3">
                                                <div class="d-flex align-items-center mb-2">
                                                    <input type="checkbox" class="form-check-input group-checkbox me-2" 
                                                           id="group_{{ $group }}" onchange="toggleGroup('{{ $group }}')">
                                                    <label for="group_{{ $group }}" class="form-check-label fw-bold text-primary">
                                                        {{ ucfirst(str_replace('_', ' ', $group)) }}
                                                    </label>
                                                </div>
                                                <div class="ps-4">
                                                    <div class="row">
                                                        @foreach($permissions as $permission)
                                                            <div class="col-md-6 col-lg-4 mb-2">
                                                                <div class="form-check">
                                                                    <input type="checkbox" class="form-check-input permission-checkbox" 
                                                                           name="permissions[]" value="{{ $permission['id'] }}" 
                                                                           id="permission_{{ $permission['id'] }}"
                                                                           data-group="{{ $group }}"
                                                                           {{ in_array($permission['id'], old('permissions', [])) ? 'checked' : '' }}>
                                                                    <label class="form-check-label" for="permission_{{ $permission['id'] }}">
                                                                        {{ $permission['name'] }}
                                                                    </label>
                                                                </div>
                                                            </div>
                                                        @endforeach
                                                    </div>
                                                </div>
                                            </div>
                                            <hr class="my-3">
                                        @endforeach
                                    @else
                                        <div class="text-center py-4 text-muted">
                                            <i class="fas fa-key fa-2x mb-3"></i>
                                            <p>No permissions available. Create permissions first.</p>
                                            <a href="{{ route('admin.permissions.create') }}" class="btn btn-primary">
                                                Create Permissions
                                            </a>
                                        </div>
                                    @endif
                                </div>
                            </div>
                            @error('permissions')
                                <div class="text-danger small mt-1">{{ $message }}</div>
                            @enderror
                        </div>

                        <div class="d-flex justify-content-end gap-2">
                            <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-secondary">
                                <i class="fas fa-times me-1"></i> Cancel
                            </a>
                            <button type="submit" class="btn btn-success">
                                <i class="fas fa-save me-1"></i> Create Role
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>

        <div class="col-lg-4">
            <!-- Help Card -->
            <div class="card shadow-sm">
                <div class="card-header bg-info text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-info-circle me-2"></i>
                        Role Guidelines
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <h6 class="text-primary">Naming Convention</h6>
                        <ul class="small mb-0">
                            <li>Use lowercase letters</li>
                            <li>Separate words with hyphens</li>
                            <li>Be descriptive but concise</li>
                            <li>Examples: admin, content-manager, api-user</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Guard Types</h6>
                        <ul class="small mb-0">
                            <li><strong>Web:</strong> For browser-based users</li>
                            <li><strong>API:</strong> For API access and tokens</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Permission Groups</h6>
                        <ul class="small mb-0">
                            <li><strong>Users:</strong> User management permissions</li>
                            <li><strong>Roles:</strong> Role management permissions</li>
                            <li><strong>Tenants:</strong> Multi-tenant permissions</li>
                            <li><strong>Settings:</strong> System configuration</li>
                        </ul>
                    </div>
                </div>
            </div>

            <!-- Preview Card -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-success text-white">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-eye me-2"></i>
                        Role Preview
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-2">
                        <strong>Name:</strong> <span id="preview-name" class="text-muted">Not set</span>
                    </div>
                    <div class="mb-2">
                        <strong>Guard:</strong> <span id="preview-guard" class="text-muted">Not set</span>
                    </div>
                    <div class="mb-2">
                        <strong>Permissions:</strong> <span id="preview-permissions" class="text-muted">0 selected</span>
                    </div>
                </div>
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
    
    // Update permission count
    function updatePermissionCount() {
        const checked = document.querySelectorAll('.permission-checkbox:checked').length;
        document.getElementById('preview-permissions').textContent = checked + ' selected';
    }
    
    document.querySelectorAll('.permission-checkbox').forEach(function(checkbox) {
        checkbox.addEventListener('change', updatePermissionCount);
    });
    
    // Initial count
    updatePermissionCount();
});

function selectAllPermissions() {
    document.querySelectorAll('.permission-checkbox').forEach(function(checkbox) {
        checkbox.checked = true;
    });
    document.querySelectorAll('.group-checkbox').forEach(function(checkbox) {
        checkbox.checked = true;
    });
    updatePermissionCount();
}

function deselectAllPermissions() {
    document.querySelectorAll('.permission-checkbox').forEach(function(checkbox) {
        checkbox.checked = false;
    });
    document.querySelectorAll('.group-checkbox').forEach(function(checkbox) {
        checkbox.checked = false;
    });
    updatePermissionCount();
}

function toggleGroup(group) {
    const groupCheckbox = document.getElementById('group_' + group);
    const permissions = document.querySelectorAll('.permission-checkbox[data-group="' + group + '"]');
    
    permissions.forEach(function(checkbox) {
        checkbox.checked = groupCheckbox.checked;
    });
    
    updatePermissionCount();
}

function updatePermissionCount() {
    const checked = document.querySelectorAll('.permission-checkbox:checked').length;
    document.getElementById('preview-permissions').textContent = checked + ' selected';
}
</script>
@endsection 