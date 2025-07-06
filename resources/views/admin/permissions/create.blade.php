@extends('layouts.app')

@section('title', 'Create Permission')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-plus-circle text-success me-2"></i>
                Create Permission
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.permissions.index') }}">Permissions</a></li>
                    <li class="breadcrumb-item active">Create</li>
                </ol>
            </nav>
        </div>
        <div>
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
                    <form method="POST" action="{{ route('admin.permissions.store') }}" id="createPermissionForm">
                        @csrf
                        
                        <div class="row mb-3">
                            <div class="col-md-6">
                                <label for="name" class="form-label">Permission Name <span class="text-danger">*</span></label>
                                <input type="text" class="form-control @error('name') is-invalid @enderror" 
                                       id="name" name="name" value="{{ old('name') }}" 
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
                                      placeholder="Enter permission description">{{ old('description') }}</textarea>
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
                                <option value="users" {{ old('category') == 'users' ? 'selected' : '' }}>Users</option>
                                <option value="roles" {{ old('category') == 'roles' ? 'selected' : '' }}>Roles</option>
                                <option value="permissions" {{ old('category') == 'permissions' ? 'selected' : '' }}>Permissions</option>
                                <option value="tenants" {{ old('category') == 'tenants' ? 'selected' : '' }}>Tenants</option>
                                <option value="settings" {{ old('category') == 'settings' ? 'selected' : '' }}>Settings</option>
                                <option value="dashboard" {{ old('category') == 'dashboard' ? 'selected' : '' }}>Dashboard</option>
                                <option value="activity" {{ old('category') == 'activity' ? 'selected' : '' }}>Activity</option>
                                <option value="api" {{ old('category') == 'api' ? 'selected' : '' }}>API</option>
                                <option value="files" {{ old('category') == 'files' ? 'selected' : '' }}>Files</option>
                                <option value="reports" {{ old('category') == 'reports' ? 'selected' : '' }}>Reports</option>
                                <option value="audit" {{ old('category') == 'audit' ? 'selected' : '' }}>Audit</option>
                                <option value="other" {{ old('category') == 'other' ? 'selected' : '' }}>Other</option>
                            </select>
                            @error('category')
                                <div class="invalid-feedback">{{ $message }}</div>
                            @enderror
                            <div class="form-text">Categories help organize permissions</div>
                        </div>

                        <!-- Quick Permission Templates -->
                        <div class="mb-4">
                            <label class="form-label">Quick Templates</label>
                            <div class="card border">
                                <div class="card-header bg-light py-2">
                                    <h6 class="mb-0">Common Permission Patterns</h6>
                                </div>
                                <div class="card-body">
                                    <div class="row">
                                        <div class="col-md-6">
                                            <div class="mb-3">
                                                <h6 class="text-primary">CRUD Operations</h6>
                                                <div class="btn-group-vertical d-grid gap-1">
                                                    <button type="button" class="btn btn-sm btn-outline-primary" 
                                                            onclick="applyTemplate('create')">
                                                        Create Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-primary" 
                                                            onclick="applyTemplate('read')">
                                                        Read Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-primary" 
                                                            onclick="applyTemplate('update')">
                                                        Update Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-primary" 
                                                            onclick="applyTemplate('delete')">
                                                        Delete Template
                                                    </button>
                                                </div>
                                            </div>
                                        </div>
                                        <div class="col-md-6">
                                            <div class="mb-3">
                                                <h6 class="text-primary">Management</h6>
                                                <div class="btn-group-vertical d-grid gap-1">
                                                    <button type="button" class="btn btn-sm btn-outline-success" 
                                                            onclick="applyTemplate('manage')">
                                                        Manage Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-success" 
                                                            onclick="applyTemplate('admin')">
                                                        Admin Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-success" 
                                                            onclick="applyTemplate('export')">
                                                        Export Template
                                                    </button>
                                                    <button type="button" class="btn btn-sm btn-outline-success" 
                                                            onclick="applyTemplate('import')">
                                                        Import Template
                                                    </button>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2">
                            <a href="{{ route('admin.permissions.index') }}" class="btn btn-outline-secondary">
                                <i class="fas fa-times me-1"></i> Cancel
                            </a>
                            <button type="submit" class="btn btn-success">
                                <i class="fas fa-save me-1"></i> Create Permission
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
                            <li>Examples: users.create, posts.edit, settings.manage</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Common Patterns</h6>
                        <ul class="small mb-0">
                            <li><strong>CRUD:</strong> create, read, update, delete</li>
                            <li><strong>Management:</strong> manage, admin, moderate</li>
                            <li><strong>Actions:</strong> export, import, publish</li>
                            <li><strong>Access:</strong> view, access, browse</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Guard Types</h6>
                        <ul class="small mb-0">
                            <li><strong>Web:</strong> For browser-based users</li>
                            <li><strong>API:</strong> For API access and tokens</li>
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
                        <strong>Name:</strong> <span id="preview-name" class="text-muted">Not set</span>
                    </div>
                    <div class="mb-2">
                        <strong>Guard:</strong> <span id="preview-guard" class="text-muted">Not set</span>
                    </div>
                    <div class="mb-2">
                        <strong>Category:</strong> <span id="preview-category" class="text-muted">Not set</span>
                    </div>
                    <div class="mb-2">
                        <strong>Valid:</strong> <span id="preview-valid" class="text-muted">-</span>
                    </div>
                </div>
            </div>

            <!-- Examples Card -->
            <div class="card shadow-sm mt-4">
                <div class="card-header bg-warning text-dark">
                    <h6 class="card-title mb-0">
                        <i class="fas fa-lightbulb me-2"></i>
                        Examples
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <h6 class="text-primary">User Management</h6>
                        <ul class="small mb-0">
                            <li>users.create</li>
                            <li>users.read</li>
                            <li>users.update</li>
                            <li>users.delete</li>
                            <li>users.manage</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">Content Management</h6>
                        <ul class="small mb-0">
                            <li>posts.create</li>
                            <li>posts.publish</li>
                            <li>posts.moderate</li>
                            <li>comments.manage</li>
                        </ul>
                    </div>
                    
                    <div class="mb-3">
                        <h6 class="text-primary">System Access</h6>
                        <ul class="small mb-0">
                            <li>dashboard.access</li>
                            <li>settings.manage</li>
                            <li>reports.view</li>
                            <li>audit.access</li>
                        </ul>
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
        const name = this.value;
        document.getElementById('preview-name').textContent = name || 'Not set';
        validatePermissionName(name);
    });
    
    document.getElementById('guard_name').addEventListener('change', function() {
        document.getElementById('preview-guard').textContent = this.value || 'Not set';
    });
    
    document.getElementById('category').addEventListener('change', function() {
        document.getElementById('preview-category').textContent = this.value || 'Not set';
    });
});

function validatePermissionName(name) {
    const validElement = document.getElementById('preview-valid');
    
    if (!name) {
        validElement.textContent = '-';
        validElement.className = 'text-muted';
        return;
    }
    
    // Check if it follows dot notation pattern
    const dotPattern = /^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$/;
    
    if (dotPattern.test(name)) {
        validElement.textContent = '✓ Valid';
        validElement.className = 'text-success';
    } else {
        validElement.textContent = '✗ Invalid format';
        validElement.className = 'text-danger';
    }
}

function applyTemplate(type) {
    const nameInput = document.getElementById('name');
    const categorySelect = document.getElementById('category');
    const descriptionInput = document.getElementById('description');
    
    // Get the base resource name (everything before the last dot, or the whole string)
    let baseName = nameInput.value;
    if (baseName.includes('.')) {
        baseName = baseName.substring(0, baseName.lastIndexOf('.'));
    }
    
    // If no base name, use 'resource' as default
    if (!baseName) {
        baseName = 'resource';
    }
    
    let newName = '';
    let description = '';
    let category = '';
    
    switch (type) {
        case 'create':
            newName = baseName + '.create';
            description = 'Create new ' + baseName;
            category = baseName;
            break;
        case 'read':
            newName = baseName + '.read';
            description = 'View ' + baseName;
            category = baseName;
            break;
        case 'update':
            newName = baseName + '.update';
            description = 'Update ' + baseName;
            category = baseName;
            break;
        case 'delete':
            newName = baseName + '.delete';
            description = 'Delete ' + baseName;
            category = baseName;
            break;
        case 'manage':
            newName = baseName + '.manage';
            description = 'Manage ' + baseName;
            category = baseName;
            break;
        case 'admin':
            newName = baseName + '.admin';
            description = 'Admin access to ' + baseName;
            category = baseName;
            break;
        case 'export':
            newName = baseName + '.export';
            description = 'Export ' + baseName;
            category = baseName;
            break;
        case 'import':
            newName = baseName + '.import';
            description = 'Import ' + baseName;
            category = baseName;
            break;
    }
    
    nameInput.value = newName;
    descriptionInput.value = description;
    
    // Set category if it exists in the dropdown
    const categoryOptions = Array.from(categorySelect.options);
    const matchingOption = categoryOptions.find(option => option.value === category);
    if (matchingOption) {
        categorySelect.value = category;
    }
    
    // Trigger change events to update preview
    nameInput.dispatchEvent(new Event('input'));
    categorySelect.dispatchEvent(new Event('change'));
}
</script>
@endsection 