@extends('layouts.app')

@section('title', 'Permission Management')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-key text-info me-2"></i>
                Permission Management
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Permissions</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.permissions.create') }}" class="btn btn-info">
                <i class="fas fa-plus me-1"></i> Create Permission
            </a>
            <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-success">
                <i class="fas fa-user-tag me-1"></i> Manage Roles
            </a>
        </div>
    </div>

    <!-- Filters -->
    <div class="card shadow-sm mb-4">
        <div class="card-body">
            <form method="GET" action="{{ route('admin.permissions.index') }}" class="row g-3">
                <div class="col-md-3">
                    <label for="guard" class="form-label">Guard</label>
                    <select class="form-select" id="guard" name="guard">
                        <option value="">All Guards</option>
                        @foreach($guards as $guard)
                            <option value="{{ $guard }}" {{ $currentGuard == $guard ? 'selected' : '' }}>
                                {{ ucfirst($guard) }}
                            </option>
                        @endforeach
                    </select>
                </div>
                <div class="col-md-3">
                    <label for="group" class="form-label">Group</label>
                    <select class="form-select" id="group" name="group">
                        <option value="">All Groups</option>
                        @foreach($permissionGroups as $group)
                            <option value="{{ $group }}" {{ $currentGroup == $group ? 'selected' : '' }}>
                                {{ ucfirst($group) }}
                            </option>
                        @endforeach
                    </select>
                </div>
                <div class="col-md-3">
                    <label for="search" class="form-label">Search</label>
                    <input type="text" class="form-control" id="search" name="search" 
                           value="{{ request('search') }}" placeholder="Search permissions...">
                </div>
                <div class="col-md-3 d-flex align-items-end gap-2">
                    <button type="submit" class="btn btn-primary">
                        <i class="fas fa-filter me-1"></i> Filter
                    </button>
                    <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-secondary">
                        <i class="fas fa-times me-1"></i> Clear
                    </a>
                </div>
            </form>
        </div>
    </div>

    <!-- Permission Stats -->
    <div class="row mb-4">
        <div class="col-md-3">
            <div class="card bg-info text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">Total Permissions</h6>
                            <h3 class="mb-0">{{ count($permissions ?? []) }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-key fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-md-3">
            <div class="card bg-primary text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">Permission Groups</h6>
                            <h3 class="mb-0">{{ count($permissionGroups ?? []) }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-layer-group fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-md-3">
            <div class="card bg-success text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">Web Permissions</h6>
                            <h3 class="mb-0">
                                @php
                                    $webPermissions = 0;
                                    if (isset($permissions)) {
                                        foreach ($permissions as $permission) {
                                            if ($permission.GuardName === 'web') $webPermissions++;
                                        }
                                    }
                                @endphp
                                {{ $webPermissions }}
                            </h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-globe fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-md-3">
            <div class="card bg-warning text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">API Permissions</h6>
                            <h3 class="mb-0">{{ count($permissions ?? []) - $webPermissions }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-code fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Permissions by Groups -->
    @if(isset($groupedPermissions) && count($groupedPermissions) > 0)
        @foreach($groupedPermissions as $groupName => $groupPermissions)
            <div class="card shadow-sm mb-4">
                <div class="card-header bg-white py-3">
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <h6 class="m-0 font-weight-bold text-info">
                                <i class="fas fa-{{ getGroupIcon($groupName) }} me-2"></i>
                                {{ ucfirst($groupName) }} Permissions
                            </h6>
                            <small class="text-muted">{{ count($groupPermissions) }} permissions</small>
                        </div>
                        <div class="d-flex gap-2">
                            <button class="btn btn-sm btn-outline-info" onclick="toggleGroup('{{ $groupName }}')">
                                <i class="fas fa-eye me-1"></i> <span id="toggle-{{ $groupName }}">Collapse</span>
                            </button>
                            <div class="dropdown">
                                <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                        type="button" data-bs-toggle="dropdown">
                                    <i class="fas fa-cog"></i>
                                </button>
                                <ul class="dropdown-menu">
                                    <li>
                                        <a class="dropdown-item" href="#" onclick="selectGroupPermissions('{{ $groupName }}')">
                                            <i class="fas fa-check-square me-2"></i> Select All
                                        </a>
                                    </li>
                                    <li>
                                        <a class="dropdown-item" href="#" onclick="exportGroupPermissions('{{ $groupName }}')">
                                            <i class="fas fa-download me-2"></i> Export Group
                                        </a>
                                    </li>
                                </ul>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="card-body permission-group" id="group-{{ $groupName }}">
                    <div class="row">
                        @foreach($groupPermissions as $permission)
                            <div class="col-lg-4 col-md-6 mb-3">
                                <div class="card border-left-info h-100">
                                    <div class="card-body py-3">
                                        <div class="d-flex justify-content-between align-items-start">
                                            <div class="flex-grow-1">
                                                <h6 class="mb-1">
                                                    <input type="checkbox" class="form-check-input me-2 permission-checkbox" 
                                                           value="{{ $permission.ID }}" data-group="{{ $groupName }}">
                                                    {{ $permission.Name }}
                                                </h6>
                                                <span class="badge bg-{{ $permission.GuardName === 'web' ? 'primary' : 'info' }} mb-2">
                                                    {{ ucfirst($permission.GuardName) }}
                                                </span>
                                                @if(!empty($permission.Description))
                                                    <p class="text-muted small mb-2">{{ $permission.Description }}</p>
                                                @endif
                                                <small class="text-muted">
                                                    <i class="fas fa-calendar me-1"></i>
                                                    {{ date('M j, Y', strtotime($permission.CreatedAt)) }}
                                                </small>
                                            </div>
                                            <div class="dropdown">
                                                <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                                        type="button" data-bs-toggle="dropdown">
                                                    <i class="fas fa-ellipsis-v"></i>
                                                </button>
                                                <ul class="dropdown-menu">
                                                    <li>
                                                        <a class="dropdown-item" href="{{ route('admin.permissions.show', $permission.ID) }}">
                                                            <i class="fas fa-eye me-2"></i> View Details
                                                        </a>
                                                    </li>
                                                    <li>
                                                        <a class="dropdown-item" href="{{ route('admin.permissions.edit', $permission.ID) }}">
                                                            <i class="fas fa-edit me-2"></i> Edit
                                                        </a>
                                                    </li>
                                                    <li>
                                                        <a class="dropdown-item" href="#" onclick="viewRoles('{{ $permission.ID }}')">
                                                            <i class="fas fa-user-tag me-2"></i> View Roles
                                                        </a>
                                                    </li>
                                                    <li><hr class="dropdown-divider"></li>
                                                    <li>
                                                        <a class="dropdown-item text-danger" href="#" 
                                                           onclick="deletePermission('{{ $permission.ID }}', '{{ $permission.Name }}')">
                                                            <i class="fas fa-trash me-2"></i> Delete
                                                        </a>
                                                    </li>
                                                </ul>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        @endforeach
                    </div>
                </div>
            </div>
        @endforeach
    @else
        <!-- No Permissions Found -->
        <div class="card">
            <div class="card-body text-center py-5">
                <i class="fas fa-key fa-4x text-muted mb-3"></i>
                <h4 class="text-muted">No permissions found</h4>
                @if(!empty(request('search')) || !empty(request('guard')) || !empty(request('group')))
                    <p class="text-muted">No permissions match your search criteria.</p>
                    <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-primary">
                        <i class="fas fa-times me-1"></i> Clear Filters
                    </a>
                @else
                    <p class="text-muted">Get started by creating your first permission.</p>
                    <a href="{{ route('admin.permissions.create') }}" class="btn btn-info">
                        <i class="fas fa-plus me-1"></i> Create First Permission
                    </a>
                @endif
            </div>
        </div>
    @endif

    <!-- Bulk Actions -->
    <div class="card shadow-sm mt-4">
        <div class="card-header bg-white py-3">
            <h6 class="m-0 font-weight-bold text-primary">Bulk Actions</h6>
        </div>
        <div class="card-body">
            <div class="row">
                <div class="col-md-3 mb-3">
                    <button class="btn btn-outline-primary w-100" onclick="selectAllPermissions()">
                        <i class="fas fa-check-square me-1"></i> Select All
                    </button>
                </div>
                <div class="col-md-3 mb-3">
                    <button class="btn btn-outline-secondary w-100" onclick="clearSelection()">
                        <i class="fas fa-times me-1"></i> Clear Selection
                    </button>
                </div>
                <div class="col-md-3 mb-3">
                    <button class="btn btn-outline-success w-100" onclick="bulkAssignToRole()">
                        <i class="fas fa-user-tag me-1"></i> Assign to Role
                    </button>
                </div>
                <div class="col-md-3 mb-3">
                    <button class="btn btn-outline-danger w-100" onclick="bulkDeletePermissions()">
                        <i class="fas fa-trash me-1"></i> Delete Selected
                    </button>
                </div>
            </div>
            <div id="selectionInfo" class="alert alert-info mt-3" style="display: none;">
                <i class="fas fa-info-circle me-2"></i>
                <span id="selectionCount">0</span> permissions selected
            </div>
        </div>
    </div>
</div>

@php
function getGroupIcon($group) {
    $icons = [
        'users' => 'users',
        'roles' => 'user-tag',
        'permissions' => 'key',
        'tenants' => 'building',
        'settings' => 'cogs',
        'dashboard' => 'tachometer-alt',
        'api' => 'code',
        'files' => 'file',
        'reports' => 'chart-bar',
        'audit' => 'history',
        'activity' => 'activity',
        'other' => 'ellipsis-h'
    ];
    return $icons[$group] ?? 'key';
}
@endphp

<style>
.border-left-info {
    border-left: 0.25rem solid #36b9cc !important;
}

.permission-group {
    transition: all 0.3s ease;
}

.permission-group.collapsed {
    display: none;
}

.card {
    transition: all 0.3s ease;
}

.card:hover {
    transform: translateY(-2px);
}

.permission-checkbox {
    transform: scale(1.2);
}

.form-check-input:checked {
    background-color: #36b9cc;
    border-color: #36b9cc;
}

.badge {
    font-size: 0.7em;
}

.dropdown-toggle::after {
    display: none;
}

.alert {
    transition: all 0.3s ease;
}

.text-info {
    color: #36b9cc !important;
}

.bg-info {
    background-color: #36b9cc !important;
}

.btn-info {
    background-color: #36b9cc;
    border-color: #36b9cc;
}

.btn-info:hover {
    background-color: #2c9faf;
    border-color: #2c9faf;
}

.btn-outline-info {
    color: #36b9cc;
    border-color: #36b9cc;
}

.btn-outline-info:hover {
    background-color: #36b9cc;
    border-color: #36b9cc;
    color: white;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    updateSelectionInfo();
    
    // Add event listeners to all permission checkboxes
    document.querySelectorAll('.permission-checkbox').forEach(checkbox => {
        checkbox.addEventListener('change', updateSelectionInfo);
    });
});

function toggleGroup(groupName) {
    const group = document.getElementById(`group-${groupName}`);
    const toggleText = document.getElementById(`toggle-${groupName}`);
    
    if (group.style.display === 'none') {
        group.style.display = 'block';
        toggleText.textContent = 'Collapse';
    } else {
        group.style.display = 'none';
        toggleText.textContent = 'Expand';
    }
}

function selectGroupPermissions(groupName) {
    const checkboxes = document.querySelectorAll(`input[data-group="${groupName}"]`);
    checkboxes.forEach(checkbox => {
        checkbox.checked = true;
    });
    updateSelectionInfo();
}

function selectAllPermissions() {
    const checkboxes = document.querySelectorAll('.permission-checkbox');
    checkboxes.forEach(checkbox => {
        checkbox.checked = true;
    });
    updateSelectionInfo();
}

function clearSelection() {
    const checkboxes = document.querySelectorAll('.permission-checkbox');
    checkboxes.forEach(checkbox => {
        checkbox.checked = false;
    });
    updateSelectionInfo();
}

function updateSelectionInfo() {
    const selectedCheckboxes = document.querySelectorAll('.permission-checkbox:checked');
    const count = selectedCheckboxes.length;
    const selectionInfo = document.getElementById('selectionInfo');
    const selectionCount = document.getElementById('selectionCount');
    
    selectionCount.textContent = count;
    
    if (count > 0) {
        selectionInfo.style.display = 'block';
    } else {
        selectionInfo.style.display = 'none';
    }
}

function bulkAssignToRole() {
    const selectedPermissions = Array.from(document.querySelectorAll('.permission-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedPermissions.length === 0) {
        alert('Please select permissions to assign.');
        return;
    }
    
    // This would open a modal to select role
    const roleName = prompt(`Assign ${selectedPermissions.length} selected permissions to which role?`);
    if (roleName) {
        console.log('Assigning permissions to role:', roleName, selectedPermissions);
        // Implementation would make AJAX call to assign permissions
    }
}

function bulkDeletePermissions() {
    const selectedPermissions = Array.from(document.querySelectorAll('.permission-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedPermissions.length === 0) {
        alert('Please select permissions to delete.');
        return;
    }
    
    if (confirm(`Delete ${selectedPermissions.length} selected permissions? This action cannot be undone.`)) {
        console.log('Deleting permissions:', selectedPermissions);
        // Implementation would make AJAX call to delete permissions
    }
}

function deletePermission(permissionId, permissionName) {
    if (confirm(`Are you sure you want to delete the permission "${permissionName}"? This action cannot be undone and will remove this permission from all roles.`)) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `/admin/permissions/${permissionId}`;
        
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

function viewRoles(permissionId) {
    // This would open a modal or navigate to show roles with this permission
    window.location.href = `/admin/permissions/${permissionId}`;
}

function exportGroupPermissions(groupName) {
    const groupPermissions = Array.from(document.querySelectorAll(`input[data-group="${groupName}"]`))
        .map(checkbox => checkbox.value);
    
    console.log('Exporting group permissions:', groupName, groupPermissions);
    
    // Create download link
    const link = document.createElement('a');
    link.href = `/admin/permissions/export?group=${groupName}`;
    link.download = `${groupName}-permissions.json`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

// Filter form auto-submit
document.getElementById('guard').addEventListener('change', function() {
    this.form.submit();
});

document.getElementById('group').addEventListener('change', function() {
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