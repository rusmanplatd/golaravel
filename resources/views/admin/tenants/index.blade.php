@extends('layouts.app')

@section('title', 'Tenant Management')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-building text-primary me-2"></i>
                Tenant Management
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Tenants</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.tenants.create') }}" class="btn btn-primary">
                <i class="fas fa-plus me-1"></i> Create Tenant
            </a>
            <button class="btn btn-outline-secondary" onclick="refreshData()">
                <i class="fas fa-sync-alt me-1"></i> Refresh
            </button>
        </div>
    </div>

    <!-- Filters and Search -->
    <div class="card shadow-sm mb-4">
        <div class="card-body">
            <form method="GET" action="{{ route('admin.tenants.index') }}" class="row g-3">
                <div class="col-md-4">
                    <label for="search" class="form-label">Search Tenants</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fas fa-search"></i></span>
                        <input type="text" class="form-control" id="search" name="search" 
                               value="{{ $search ?? '' }}" placeholder="Search by name, slug, or domain...">
                    </div>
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
                    <label for="limit" class="form-label">Per Page</label>
                    <select class="form-select" id="limit" name="limit">
                        <option value="10" {{ $limit == 10 ? 'selected' : '' }}>10</option>
                        <option value="20" {{ $limit == 20 ? 'selected' : '' }}>20</option>
                        <option value="50" {{ $limit == 50 ? 'selected' : '' }}>50</option>
                        <option value="100" {{ $limit == 100 ? 'selected' : '' }}>100</option>
                    </select>
                </div>
                <div class="col-md-4 d-flex align-items-end gap-2">
                    <button type="submit" class="btn btn-primary">
                        <i class="fas fa-filter me-1"></i> Filter
                    </button>
                    <a href="{{ route('admin.tenants.index') }}" class="btn btn-outline-secondary">
                        <i class="fas fa-times me-1"></i> Clear
                    </a>
                </div>
            </form>
        </div>
    </div>

    <!-- Stats -->
    <div class="row mb-4">
        <div class="col-md-3">
            <div class="card bg-primary text-white">
                <div class="card-body">
                    <div class="d-flex justify-content-between">
                        <div>
                            <h6 class="card-title">Total Tenants</h6>
                            <h3 class="mb-0">{{ count($tenants ?? []) }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-building fa-2x opacity-75"></i>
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
                            <h6 class="card-title">Active Tenants</h6>
                            <h3 class="mb-0">
                                @php
                                    $activeTenants = 0;
                                    if (isset($tenants)) {
                                        foreach ($tenants as $tenant) {
                                            if ($tenant.IsActive) $activeTenants++;
                                        }
                                    }
                                @endphp
                                {{ $activeTenants }}
                            </h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-check-circle fa-2x opacity-75"></i>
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
                            <h6 class="card-title">Inactive Tenants</h6>
                            <h3 class="mb-0">{{ count($tenants ?? []) - $activeTenants }}</h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-pause-circle fa-2x opacity-75"></i>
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
                            <h6 class="card-title">Custom Domains</h6>
                            <h3 class="mb-0">
                                @php
                                    $customDomains = 0;
                                    if (isset($tenants)) {
                                        foreach ($tenants as $tenant) {
                                            if (!empty($tenant.Domain)) $customDomains++;
                                        }
                                    }
                                @endphp
                                {{ $customDomains }}
                            </h3>
                        </div>
                        <div class="align-self-center">
                            <i class="fas fa-globe fa-2x opacity-75"></i>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Tenants Table -->
    <div class="card shadow">
        <div class="card-header bg-white py-3">
            <div class="d-flex justify-content-between align-items-center">
                <h6 class="m-0 font-weight-bold text-primary">Tenants List</h6>
                <div class="d-flex gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="exportTenants()">
                        <i class="fas fa-download me-1"></i> Export
                    </button>
                    <div class="dropdown">
                        <button class="btn btn-sm btn-outline-secondary dropdown-toggle" type="button" 
                                data-bs-toggle="dropdown">
                            <i class="fas fa-cog me-1"></i> Actions
                        </button>
                        <ul class="dropdown-menu">
                            <li><a class="dropdown-item" href="#" onclick="bulkActivate()">
                                <i class="fas fa-check me-2"></i> Bulk Activate
                            </a></li>
                            <li><a class="dropdown-item" href="#" onclick="bulkDeactivate()">
                                <i class="fas fa-pause me-2"></i> Bulk Deactivate
                            </a></li>
                            <li><hr class="dropdown-divider"></li>
                            <li><a class="dropdown-item text-danger" href="#" onclick="bulkDelete()">
                                <i class="fas fa-trash me-2"></i> Bulk Delete
                            </a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
        <div class="card-body p-0">
            @if(isset($tenants) && count($tenants) > 0)
                <div class="table-responsive">
                    <table class="table table-hover mb-0">
                        <thead class="bg-light">
                            <tr>
                                <th width="40">
                                    <div class="form-check">
                                        <input class="form-check-input" type="checkbox" id="selectAll">
                                    </div>
                                </th>
                                <th>Tenant</th>
                                <th>Domain</th>
                                <th>Users</th>
                                <th>Status</th>
                                <th>Created</th>
                                <th width="120">Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            @foreach($tenants as $tenant)
                            <tr data-tenant-id="{{ $tenant.ID }}">
                                <td>
                                    <div class="form-check">
                                        <input class="form-check-input tenant-checkbox" type="checkbox" 
                                               value="{{ $tenant.ID }}">
                                    </div>
                                </td>
                                <td>
                                    <div class="d-flex align-items-center">
                                        <div class="avatar avatar-sm me-3">
                                            @if(!empty($tenant.Logo))
                                                <img src="{{ $tenant.Logo }}" alt="{{ $tenant.Name }}" 
                                                     class="avatar-img rounded-circle">
                                            @else
                                                <div class="avatar-initial bg-primary rounded-circle">
                                                    {{ substr($tenant.Name, 0, 2) }}
                                                </div>
                                            @endif
                                        </div>
                                        <div>
                                            <h6 class="mb-0">
                                                <a href="{{ route('admin.tenants.show', $tenant.ID) }}" 
                                                   class="text-decoration-none">
                                                    {{ $tenant.Name }}
                                                </a>
                                            </h6>
                                            <small class="text-muted">{{ $tenant.Slug }}</small>
                                            @if(!empty($tenant.Description))
                                                <br><small class="text-muted">{{ Str::limit($tenant.Description, 50) }}</small>
                                            @endif
                                        </div>
                                    </div>
                                </td>
                                <td>
                                    @if(!empty($tenant.Domain))
                                        <a href="http://{{ $tenant.Domain }}" target="_blank" 
                                           class="text-decoration-none">
                                            <i class="fas fa-external-link-alt me-1"></i>
                                            {{ $tenant.Domain }}
                                        </a>
                                    @else
                                        <span class="text-muted">—</span>
                                    @endif
                                </td>
                                <td>
                                    <span class="badge bg-info">{{ count($tenant.Users ?? []) }} users</span>
                                    @if(count($tenant.Users ?? []) > 0)
                                        <br>
                                        <a href="{{ route('admin.tenants.users', $tenant.ID) }}" 
                                           class="small text-decoration-none">
                                            View users
                                        </a>
                                    @endif
                                </td>
                                <td>
                                    @if($tenant.IsActive)
                                        <span class="badge bg-success">
                                            <i class="fas fa-check me-1"></i> Active
                                        </span>
                                    @else
                                        <span class="badge bg-danger">
                                            <i class="fas fa-times me-1"></i> Inactive
                                        </span>
                                    @endif
                                    
                                    @if(isset($tenant.ExpiresAt) && $tenant.ExpiresAt)
                                        <br>
                                        <small class="text-warning">
                                            <i class="fas fa-clock me-1"></i>
                                            Expires {{ date('M j, Y', strtotime($tenant.ExpiresAt)) }}
                                        </small>
                                    @endif
                                </td>
                                <td>
                                    <span class="text-muted">{{ date('M j, Y', strtotime($tenant.CreatedAt)) }}</span>
                                    <br>
                                    <small class="text-muted">{{ date('g:i A', strtotime($tenant.CreatedAt)) }}</small>
                                </td>
                                <td>
                                    <div class="btn-group" role="group">
                                        <a href="{{ route('admin.tenants.show', $tenant.ID) }}" 
                                           class="btn btn-sm btn-outline-primary" title="View">
                                            <i class="fas fa-eye"></i>
                                        </a>
                                        <a href="{{ route('admin.tenants.edit', $tenant.ID) }}" 
                                           class="btn btn-sm btn-outline-secondary" title="Edit">
                                            <i class="fas fa-edit"></i>
                                        </a>
                                        <div class="dropdown">
                                            <button class="btn btn-sm btn-outline-secondary dropdown-toggle" 
                                                    type="button" data-bs-toggle="dropdown">
                                                <i class="fas fa-ellipsis-v"></i>
                                            </button>
                                            <ul class="dropdown-menu">
                                                <li>
                                                    <a class="dropdown-item" 
                                                       href="{{ route('admin.tenants.users', $tenant.ID) }}">
                                                        <i class="fas fa-users me-2"></i> Manage Users
                                                    </a>
                                                </li>
                                                <li>
                                                    <a class="dropdown-item" href="#" 
                                                       onclick="toggleStatus('{{ $tenant.ID }}', {{ $tenant.IsActive ? 'false' : 'true' }})">
                                                        @if($tenant.IsActive)
                                                            <i class="fas fa-pause me-2"></i> Deactivate
                                                        @else
                                                            <i class="fas fa-play me-2"></i> Activate
                                                        @endif
                                                    </a>
                                                </li>
                                                <li><hr class="dropdown-divider"></li>
                                                <li>
                                                    <a class="dropdown-item text-danger" href="#" 
                                                       onclick="deleteTenant('{{ $tenant.ID }}', '{{ $tenant.Name }}')">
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
                <div class="card-footer bg-white">
                    <div class="d-flex justify-content-between align-items-center">
                        <div class="text-muted">
                            Showing {{ count($tenants) }} of {{ count($tenants) }} tenants
                        </div>
                        <nav>
                            <ul class="pagination pagination-sm mb-0">
                                <li class="page-item {{ $currentPage <= 1 ? 'disabled' : '' }}">
                                    <a class="page-link" href="{{ route('admin.tenants.index', array_merge(request()->query(), ['page' => $currentPage - 1])) }}">
                                        Previous
                                    </a>
                                </li>
                                @for($i = max(1, $currentPage - 2); $i <= min($currentPage + 2, ceil(count($tenants) / $limit)); $i++)
                                    <li class="page-item {{ $i == $currentPage ? 'active' : '' }}">
                                        <a class="page-link" href="{{ route('admin.tenants.index', array_merge(request()->query(), ['page' => $i])) }}">
                                            {{ $i }}
                                        </a>
                                    </li>
                                @endfor
                                <li class="page-item {{ $currentPage >= ceil(count($tenants) / $limit) ? 'disabled' : '' }}">
                                    <a class="page-link" href="{{ route('admin.tenants.index', array_merge(request()->query(), ['page' => $currentPage + 1])) }}">
                                        Next
                                    </a>
                                </li>
                            </ul>
                        </nav>
                    </div>
                </div>
            @else
                <div class="text-center py-5">
                    <i class="fas fa-building fa-4x text-muted mb-3"></i>
                    <h4 class="text-muted">No tenants found</h4>
                    @if(!empty($search))
                        <p class="text-muted">No tenants match your search criteria.</p>
                        <a href="{{ route('admin.tenants.index') }}" class="btn btn-outline-primary">
                            <i class="fas fa-times me-1"></i> Clear Search
                        </a>
                    @else
                        <p class="text-muted">Get started by creating your first tenant.</p>
                        <a href="{{ route('admin.tenants.create') }}" class="btn btn-primary">
                            <i class="fas fa-plus me-1"></i> Create First Tenant
                        </a>
                    @endif
                </div>
            @endif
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
    color: white;
    text-transform: uppercase;
}

.table tbody tr:hover {
    background-color: rgba(0, 123, 255, 0.05);
}

.btn-group .dropdown-toggle::after {
    display: none;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Select all checkbox functionality
    const selectAllCheckbox = document.getElementById('selectAll');
    const tenantCheckboxes = document.querySelectorAll('.tenant-checkbox');

    if (selectAllCheckbox) {
        selectAllCheckbox.addEventListener('change', function() {
            tenantCheckboxes.forEach(checkbox => {
                checkbox.checked = this.checked;
            });
        });
    }

    // Update select all when individual checkboxes change
    tenantCheckboxes.forEach(checkbox => {
        checkbox.addEventListener('change', function() {
            const checkedCount = document.querySelectorAll('.tenant-checkbox:checked').length;
            selectAllCheckbox.checked = checkedCount === tenantCheckboxes.length;
            selectAllCheckbox.indeterminate = checkedCount > 0 && checkedCount < tenantCheckboxes.length;
        });
    });
});

function refreshData() {
    window.location.reload();
}

function toggleStatus(tenantId, newStatus) {
    if (confirm(`Are you sure you want to ${newStatus ? 'activate' : 'deactivate'} this tenant?`)) {
        // Implementation would make AJAX call to toggle status
        console.log(`Toggle tenant ${tenantId} to ${newStatus}`);
        // For now, just reload the page
        window.location.reload();
    }
}

function deleteTenant(tenantId, tenantName) {
    if (confirm(`Are you sure you want to delete the tenant "${tenantName}"? This action cannot be undone.`)) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `/admin/tenants/${tenantId}`;
        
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

function exportTenants() {
    const selectedTenants = Array.from(document.querySelectorAll('.tenant-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedTenants.length === 0) {
        alert('Please select tenants to export.');
        return;
    }
    
    // Implementation would create export request
    console.log('Exporting tenants:', selectedTenants);
}

function bulkActivate() {
    const selectedTenants = Array.from(document.querySelectorAll('.tenant-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedTenants.length === 0) {
        alert('Please select tenants to activate.');
        return;
    }
    
    if (confirm(`Activate ${selectedTenants.length} selected tenant(s)?`)) {
        // Implementation would make bulk AJAX call
        console.log('Bulk activating tenants:', selectedTenants);
    }
}

function bulkDeactivate() {
    const selectedTenants = Array.from(document.querySelectorAll('.tenant-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedTenants.length === 0) {
        alert('Please select tenants to deactivate.');
        return;
    }
    
    if (confirm(`Deactivate ${selectedTenants.length} selected tenant(s)?`)) {
        // Implementation would make bulk AJAX call
        console.log('Bulk deactivating tenants:', selectedTenants);
    }
}

function bulkDelete() {
    const selectedTenants = Array.from(document.querySelectorAll('.tenant-checkbox:checked'))
        .map(checkbox => checkbox.value);
    
    if (selectedTenants.length === 0) {
        alert('Please select tenants to delete.');
        return;
    }
    
    if (confirm(`Delete ${selectedTenants.length} selected tenant(s)? This action cannot be undone.`)) {
        // Implementation would make bulk AJAX call
        console.log('Bulk deleting tenants:', selectedTenants);
    }
}
</script>
@endsection 