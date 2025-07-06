@extends('layouts.app')

@section('title', 'Role Management')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-user-tag text-success me-2"></i>
                Role Management
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Roles</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.roles.create') }}" class="btn btn-success">
                <i class="fas fa-plus me-1"></i> Create Role
            </a>
            <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-info">
                <i class="fas fa-key me-1"></i> Manage Permissions
            </a>
        </div>
    </div>

    <!-- Filters -->
    <div class="card shadow-sm mb-4">
        <div class="card-body">
            <form method="GET" action="{{ route('admin.roles.index') }}" class="row g-3">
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
                    <label for="search" class="form-label">Search Roles</label>
                    <input type="text" class="form-control" id="search" name="search" 
                           value="{{ request('search') }}" placeholder="Search by name...">
                </div>
                <div class="col-md-3">
                    <label for="sort" class="form-label">Sort By</label>
                    <select class="form-select" id="sort" name="sort">
                        <option value="name" {{ request('sort') == 'name' ? 'selected' : '' }}>Name</option>
                        <option value="guard_name" {{ request('sort') == 'guard_name' ? 'selected' : '' }}>Guard</option>
                        <option value="created_at" {{ request('sort') == 'created_at' ? 'selected' : '' }}>Created Date</option>
                    </select>
                </div>
                <div class="col-md-3 d-flex align-items-end gap-2">
                    <button type="submit" class="btn btn-primary">
                        <i class="fas fa-filter me-1"></i> Filter
                    </button>
                    <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-secondary">
                        <i class="fas fa-times me-1"></i> Clear
                    </a>
                </div>
            </form>
        </div>
    </div>

    <!-- Role Stats -->
    <div class="row mb-4">
        <div class="col-md-3">
            <div class="card bg-success text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">Total Roles</h6>
                            <h3 class="mb-0">{{ count($roles ?? []) }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-user-tag fa-2x opacity-75"></i>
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
                            <h6 class="card-title">Web Roles</h6>
                            <h3 class="mb-0">
                                @php
                                    $webRoles = 0;
                                    if (isset($roles)) {
                                        foreach ($roles as $role) {
                                            if ($role.GuardName === 'web') $webRoles++;
                                        }
                                    }
                                @endphp
                                {{ $webRoles }}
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
            <div class="card bg-info text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">API Roles</h6>
                            <h3 class="mb-0">{{ count($roles ?? []) - $webRoles }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-code fa-2x opacity-75"></i>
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
                            <h6 class="card-title">Avg Permissions</h6>
                            <h3 class="mb-0">
                                @php
                                    $totalPermissions = 0;
                                    $roleCount = count($roles ?? []);
                                    if ($roleCount > 0) {
                                        foreach ($roles as $role) {
                                            $totalPermissions += count($role.Permissions ?? []);
                                        }
                                        $avgPermissions = round($totalPermissions / $roleCount);
                                    } else {
                                        $avgPermissions = 0;
                                    }
                                @endphp
                                {{ $avgPermissions }}
                            </h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-key fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Roles Grid -->
    <div class="row">
        @if(isset($roles) && count($roles) > 0)
            @foreach($roles as $role)
                <div class="col-lg-4 col-md-6 mb-4">
                    <div class="card h-100 shadow-sm role-card" data-role-id="{{ $role.ID }}">
                        <div class="card-header bg-white py-3">
                            <div class="d-flex justify-content-between align-items-center">
                                <div>
                                    <h6 class="mb-0 fw-bold">{{ $role.Name }}</h6>
                                    <span class="badge bg-{{ $role.GuardName === 'web' ? 'primary' : 'info' }}">
                                        {{ ucfirst($role.GuardName) }}
                                    </span>
                                </div>
                                <div class="dropdown">
                                    <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                            type="button" data-bs-toggle="dropdown">
                                        <i class="fas fa-ellipsis-v"></i>
                                    </button>
                                    <ul class="dropdown-menu">
                                        <li>
                                            <a class="dropdown-item" href="{{ route('admin.roles.show', $role.ID) }}">
                                                <i class="fas fa-eye me-2"></i> View Details
                                            </a>
                                        </li>
                                        <li>
                                            <a class="dropdown-item" href="{{ route('admin.roles.edit', $role.ID) }}">
                                                <i class="fas fa-edit me-2"></i> Edit Role
                                            </a>
                                        </li>
                                        <li>
                                            <a class="dropdown-item" href="#" onclick="duplicateRole('{{ $role.ID }}')">
                                                <i class="fas fa-copy me-2"></i> Duplicate
                                            </a>
                                        </li>
                                        <li><hr class="dropdown-divider"></li>
                                        <li>
                                            <a class="dropdown-item text-danger" href="#" 
                                               onclick="deleteRole('{{ $role.ID }}', '{{ $role.Name }}')">
                                                <i class="fas fa-trash me-2"></i> Delete
                                            </a>
                                        </li>
                                    </ul>
                                </div>
                            </div>
                        </div>
                        <div class="card-body">
                            @if(!empty($role.Description))
                                <p class="text-muted small mb-3">{{ $role.Description }}</p>
                            @endif
                            
                            <div class="mb-3">
                                <div class="d-flex justify-content-between align-items-center mb-2">
                                    <span class="small text-muted">Permissions</span>
                                    <span class="badge bg-success">{{ count($role.Permissions ?? []) }}</span>
                                </div>
                                
                                @if(count($role.Permissions ?? []) > 0)
                                    <div class="permissions-preview">
                                        @php
                                            $permissionGroups = [];
                                            foreach ($role.Permissions ?? [] as $permission) {
                                                $parts = explode('.', $permission.Name);
                                                $group = $parts[0] ?? 'other';
                                                if (!isset($permissionGroups[$group])) {
                                                    $permissionGroups[$group] = 0;
                                                }
                                                $permissionGroups[$group]++;
                                            }
                                        @endphp
                                        
                                        @foreach($permissionGroups as $group => $count)
                                            <span class="badge bg-light text-dark me-1 mb-1">
                                                {{ $group }} ({{ $count }})
                                            </span>
                                        @endforeach
                                        
                                        @if(count($permissionGroups) > 4)
                                            <span class="badge bg-secondary">
                                                +{{ count($permissionGroups) - 4 }} more
                                            </span>
                                        @endif
                                    </div>
                                @else
                                    <div class="text-center py-2">
                                        <i class="fas fa-key text-muted"></i>
                                        <p class="text-muted small mb-0">No permissions assigned</p>
                                    </div>
                                @endif
                            </div>

                            <div class="d-flex justify-content-between align-items-center">
                                <small class="text-muted">
                                    <i class="fas fa-calendar me-1"></i>
                                    {{ date('M j, Y', strtotime($role.CreatedAt)) }}
                                </small>
                                <div class="btn-group btn-group-sm">
                                    <a href="{{ route('admin.roles.show', $role.ID) }}" 
                                       class="btn btn-outline-primary" title="View">
                                        <i class="fas fa-eye"></i>
                                    </a>
                                    <a href="{{ route('admin.roles.edit', $role.ID) }}" 
                                       class="btn btn-outline-secondary" title="Edit">
                                        <i class="fas fa-edit"></i>
                                    </a>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            @endforeach
        @else
            <div class="col-12">
                <div class="card">
                    <div class="card-body text-center py-5">
                        <i class="fas fa-user-tag fa-4x text-muted mb-3"></i>
                        <h4 class="text-muted">No roles found</h4>
                        @if(!empty(request('search')) || !empty(request('guard')))
                            <p class="text-muted">No roles match your search criteria.</p>
                            <a href="{{ route('admin.roles.index') }}" class="btn btn-outline-primary">
                                <i class="fas fa-times me-1"></i> Clear Filters
                            </a>
                        @else
                            <p class="text-muted">Get started by creating your first role.</p>
                            <a href="{{ route('admin.roles.create') }}" class="btn btn-success">
                                <i class="fas fa-plus me-1"></i> Create First Role
                            </a>
                        @endif
                    </div>
                </div>
            </div>
        @endif
    </div>

    <!-- Quick Actions -->
    <div class="row mt-4">
        <div class="col-12">
            <div class="card shadow-sm">
                <div class="card-header bg-white py-3">
                    <h6 class="m-0 font-weight-bold text-primary">Quick Actions</h6>
                </div>
                <div class="card-body">
                    <div class="row">
                        <div class="col-md-3 mb-3">
                            <a href="{{ route('admin.roles.create') }}" class="btn btn-success w-100 py-3">
                                <i class="fas fa-plus fa-2x mb-2 d-block"></i>
                                Create New Role
                            </a>
                        </div>
                        <div class="col-md-3 mb-3">
                            <a href="{{ route('admin.permissions.index') }}" class="btn btn-info w-100 py-3">
                                <i class="fas fa-key fa-2x mb-2 d-block"></i>
                                Manage Permissions
                            </a>
                        </div>
                        <div class="col-md-3 mb-3">
                            <button class="btn btn-outline-primary w-100 py-3" onclick="exportRoles()">
                                <i class="fas fa-download fa-2x mb-2 d-block"></i>
                                Export Roles
                            </button>
                        </div>
                        <div class="col-md-3 mb-3">
                            <button class="btn btn-outline-secondary w-100 py-3" onclick="importRoles()">
                                <i class="fas fa-upload fa-2x mb-2 d-block"></i>
                                Import Roles
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.role-card {
    transition: all 0.3s ease;
    border: 1px solid #e3e6f0;
}

.role-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 0.5rem 1rem rgba(0, 0, 0, 0.15) !important;
}

.permissions-preview {
    max-height: 80px;
    overflow-y: auto;
}

.permissions-preview::-webkit-scrollbar {
    width: 4px;
}

.permissions-preview::-webkit-scrollbar-track {
    background: #f1f1f1;
    border-radius: 2px;
}

.permissions-preview::-webkit-scrollbar-thumb {
    background: #888;
    border-radius: 2px;
}

.permissions-preview::-webkit-scrollbar-thumb:hover {
    background: #555;
}

.badge {
    font-size: 0.7em;
}

.btn-group-sm .btn {
    padding: 0.25rem 0.5rem;
    font-size: 0.875rem;
}

.card-header {
    border-bottom: 1px solid rgba(0, 0, 0, 0.125);
}

.dropdown-toggle::after {
    display: none;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Add animation to role cards
    const roleCards = document.querySelectorAll('.role-card');
    roleCards.forEach((card, index) => {
        setTimeout(() => {
            card.style.opacity = '0';
            card.style.transform = 'translateY(20px)';
            card.style.transition = 'opacity 0.5s ease, transform 0.5s ease';
            
            setTimeout(() => {
                card.style.opacity = '1';
                card.style.transform = 'translateY(0)';
            }, 100);
        }, index * 100);
    });
});

function deleteRole(roleId, roleName) {
    if (confirm(`Are you sure you want to delete the role "${roleName}"? This action cannot be undone and will remove this role from all users.`)) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `/admin/roles/${roleId}`;
        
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

function duplicateRole(roleId) {
    if (confirm('Create a copy of this role?')) {
        // Implementation would make AJAX call to duplicate role
        console.log('Duplicating role:', roleId);
        // For now, redirect to create page with role data
        window.location.href = `/admin/roles/create?duplicate=${roleId}`;
    }
}

function exportRoles() {
    // Implementation would create export request
    console.log('Exporting roles...');
    
    // Create download link
    const link = document.createElement('a');
    link.href = '/admin/roles/export';
    link.download = 'roles-export.json';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

function importRoles() {
    // Create file input
    const fileInput = document.createElement('input');
    fileInput.type = 'file';
    fileInput.accept = '.json';
    fileInput.style.display = 'none';
    
    fileInput.addEventListener('change', function(e) {
        const file = e.target.files[0];
        if (file) {
            if (confirm(`Import roles from "${file.name}"? This may overwrite existing roles.`)) {
                // Implementation would handle file upload
                console.log('Importing roles from:', file.name);
                
                // Create form and submit
                const form = document.createElement('form');
                form.method = 'POST';
                form.action = '/admin/roles/import';
                form.enctype = 'multipart/form-data';
                
                const csrfToken = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
                const csrfInput = document.createElement('input');
                csrfInput.type = 'hidden';
                csrfInput.name = '_token';
                csrfInput.value = csrfToken;
                
                const fileInputClone = fileInput.cloneNode(true);
                fileInputClone.style.display = 'none';
                
                form.appendChild(csrfInput);
                form.appendChild(fileInputClone);
                document.body.appendChild(form);
                form.submit();
            }
        }
    });
    
    document.body.appendChild(fileInput);
    fileInput.click();
    document.body.removeChild(fileInput);
}

// Filter form auto-submit
document.getElementById('guard').addEventListener('change', function() {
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