@extends('layouts.app')

@section('title', 'Activity Log')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-history text-primary me-2"></i>
                Activity Log
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Activity Log</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <div class="dropdown">
                <button class="btn btn-outline-primary dropdown-toggle" type="button" data-bs-toggle="dropdown">
                    <i class="fas fa-download me-1"></i> Export
                </button>
                <ul class="dropdown-menu">
                    <li><a class="dropdown-item" href="#" onclick="exportLogs('csv')">
                        <i class="fas fa-file-csv me-2"></i> Export as CSV
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="exportLogs('excel')">
                        <i class="fas fa-file-excel me-2"></i> Export as Excel
                    </a></li>
                    <li><a class="dropdown-item" href="#" onclick="exportLogs('json')">
                        <i class="fas fa-file-code me-2"></i> Export as JSON
                    </a></li>
                </ul>
            </div>
            <button class="btn btn-outline-danger" onclick="cleanupOldLogs()">
                <i class="fas fa-trash me-1"></i> Cleanup Old Logs
            </button>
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
                                Total Activities
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['total_activities'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-list fa-2x text-gray-300"></i>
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
                                Today's Activities
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['today_activities'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-calendar-day fa-2x text-gray-300"></i>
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
                                Active Users
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['active_users'] ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-users fa-2x text-gray-300"></i>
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
                                Log Size
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $stats['log_size'] ?? '0 MB' }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-database fa-2x text-gray-300"></i>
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
                Filter Activity Log
            </h6>
        </div>
        <div class="card-body">
            <form method="GET" action="{{ route('admin.activity.index') }}" class="row g-3">
                <div class="col-md-2">
                    <label for="search" class="form-label">Search</label>
                    <input type="text" class="form-control" id="search" name="search" 
                           value="{{ request('search') }}" placeholder="Description, user...">
                </div>
                <div class="col-md-2">
                    <label for="log_name" class="form-label">Log Type</label>
                    <select class="form-select" id="log_name" name="log_name">
                        <option value="">All Types</option>
                        <option value="auth" {{ request('log_name') == 'auth' ? 'selected' : '' }}>Authentication</option>
                        <option value="user" {{ request('log_name') == 'user' ? 'selected' : '' }}>User Actions</option>
                        <option value="tenant" {{ request('log_name') == 'tenant' ? 'selected' : '' }}>Tenant Actions</option>
                        <option value="role" {{ request('log_name') == 'role' ? 'selected' : '' }}>Role Actions</option>
                        <option value="permission" {{ request('log_name') == 'permission' ? 'selected' : '' }}>Permission Actions</option>
                        <option value="system" {{ request('log_name') == 'system' ? 'selected' : '' }}>System Events</option>
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="event" class="form-label">Event</label>
                    <select class="form-select" id="event" name="event">
                        <option value="">All Events</option>
                        <option value="created" {{ request('event') == 'created' ? 'selected' : '' }}>Created</option>
                        <option value="updated" {{ request('event') == 'updated' ? 'selected' : '' }}>Updated</option>
                        <option value="deleted" {{ request('event') == 'deleted' ? 'selected' : '' }}>Deleted</option>
                        <option value="login" {{ request('event') == 'login' ? 'selected' : '' }}>Login</option>
                        <option value="logout" {{ request('event') == 'logout' ? 'selected' : '' }}>Logout</option>
                        <option value="failed_login" {{ request('event') == 'failed_login' ? 'selected' : '' }}>Failed Login</option>
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="user_id" class="form-label">User</label>
                    <select class="form-select" id="user_id" name="user_id">
                        <option value="">All Users</option>
                        @if(isset($users))
                            @foreach($users as $user)
                                <option value="{{ $user.ID }}" {{ request('user_id') == $user.ID ? 'selected' : '' }}>
                                    {{ $user.Name }}
                                </option>
                            @endforeach
                        @endif
                    </select>
                </div>
                <div class="col-md-2">
                    <label for="date_from" class="form-label">From Date</label>
                    <input type="date" class="form-control" id="date_from" name="date_from" 
                           value="{{ request('date_from') }}">
                </div>
                <div class="col-md-2">
                    <label for="date_to" class="form-label">To Date</label>
                    <input type="date" class="form-control" id="date_to" name="date_to" 
                           value="{{ request('date_to') }}">
                </div>
                <div class="col-12">
                    <button type="submit" class="btn btn-primary">
                        <i class="fas fa-search me-1"></i> Apply Filters
                    </button>
                    <a href="{{ route('admin.activity.index') }}" class="btn btn-outline-secondary">
                        <i class="fas fa-times me-1"></i> Clear Filters
                    </a>
                </div>
            </form>
        </div>
    </div>

    <!-- Activity Log Table -->
    <div class="card shadow">
        <div class="card-header py-3">
            <h6 class="m-0 font-weight-bold text-primary">Activity Entries</h6>
        </div>
        <div class="card-body p-0">
            @if(isset($activities) && count($activities) > 0)
                <div class="table-responsive">
                    <table class="table table-hover mb-0">
                        <thead class="bg-light">
                            <tr>
                                <th width="50">Type</th>
                                <th>Description</th>
                                <th>User</th>
                                <th>Subject</th>
                                <th>Event</th>
                                <th>Date</th>
                                <th width="100">Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            @foreach($activities as $activity)
                            <tr>
                                <td>
                                    <span class="badge bg-{{ getLogTypeBadgeColor($activity.LogName) }}">
                                        {{ ucfirst($activity.LogName) }}
                                    </span>
                                </td>
                                <td>
                                    <div class="activity-description">
                                        <strong>{{ $activity.Description }}</strong>
                                        @if(!empty($activity.Properties))
                                            <br>
                                            <small class="text-muted">
                                                @foreach($activity.Properties as $key => $value)
                                                    <span class="badge bg-light text-dark me-1">{{ $key }}: {{ $value }}</span>
                                                @endforeach
                                            </small>
                                        @endif
                                    </div>
                                </td>
                                <td>
                                    @if(!empty($activity.CauserID))
                                        <div class="d-flex align-items-center">
                                            <div class="avatar avatar-sm me-2">
                                                <div class="avatar-initial bg-primary rounded-circle">
                                                    {{ substr($activity.CauserName ?? 'U', 0, 1) }}
                                                </div>
                                            </div>
                                            <div>
                                                <h6 class="mb-0 small">{{ $activity.CauserName ?? 'Unknown User' }}</h6>
                                                <small class="text-muted">{{ $activity.CauserType ?? 'User' }}</small>
                                            </div>
                                        </div>
                                    @else
                                        <span class="text-muted">System</span>
                                    @endif
                                </td>
                                <td>
                                    @if(!empty($activity.SubjectID))
                                        <div>
                                            <strong>{{ $activity.SubjectName ?? $activity.SubjectID }}</strong>
                                            <br>
                                            <small class="text-muted">{{ $activity.SubjectType }}</small>
                                        </div>
                                    @else
                                        <span class="text-muted">N/A</span>
                                    @endif
                                </td>
                                <td>
                                    <span class="badge bg-{{ getEventBadgeColor($activity.Event) }}">
                                        {{ ucfirst($activity.Event) }}
                                    </span>
                                </td>
                                <td>
                                    <span class="text-muted">{{ date('M j, Y', strtotime($activity.CreatedAt)) }}</span>
                                    <br>
                                    <small class="text-muted">{{ date('g:i A', strtotime($activity.CreatedAt)) }}</small>
                                </td>
                                <td>
                                    <div class="btn-group" role="group">
                                        <button class="btn btn-sm btn-outline-primary" 
                                                onclick="viewActivityDetails('{{ $activity.ID }}')" title="View Details">
                                            <i class="fas fa-eye"></i>
                                        </button>
                                        <button class="btn btn-sm btn-outline-danger" 
                                                onclick="deleteActivity('{{ $activity.ID }}')" title="Delete">
                                            <i class="fas fa-trash"></i>
                                        </button>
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
                                Showing {{ $pagination['from'] }} to {{ $pagination['to'] }} of {{ $pagination['total'] }} activities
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
                    <i class="fas fa-history fa-4x text-muted mb-3"></i>
                    <h4 class="text-muted">No activity found</h4>
                    @if(!empty(request('search')) || !empty(request('log_name')) || !empty(request('event')))
                        <p class="text-muted">No activities match your search criteria.</p>
                        <a href="{{ route('admin.activity.index') }}" class="btn btn-outline-primary">
                            <i class="fas fa-times me-1"></i> Clear Filters
                        </a>
                    @else
                        <p class="text-muted">No activities have been logged yet.</p>
                    @endif
                </div>
            @endif
        </div>
    </div>
</div>

<!-- Activity Details Modal -->
<div class="modal fade" id="activityDetailsModal" tabindex="-1">
    <div class="modal-dialog modal-lg">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">
                    <i class="fas fa-info-circle me-2"></i>
                    Activity Details
                </h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
            </div>
            <div class="modal-body" id="activityDetailsContent">
                <!-- Content will be loaded dynamically -->
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

<style>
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

.avatar {
    width: 2rem;
    height: 2rem;
}

.avatar-sm {
    width: 1.5rem;
    height: 1.5rem;
}

.avatar-initial {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    font-weight: 600;
    color: white;
    font-size: 0.75rem;
}

.activity-description {
    max-width: 300px;
}

.table tbody tr:hover {
    background-color: rgba(0, 123, 255, 0.05);
}

.text-xs {
    font-size: 0.7rem;
}

@php
function getLogTypeBadgeColor($logName) {
    switch($logName) {
        case 'auth': return 'warning';
        case 'user': return 'primary';
        case 'tenant': return 'info';
        case 'role': return 'success';
        case 'permission': return 'secondary';
        case 'system': return 'danger';
        default: return 'dark';
    }
}

function getEventBadgeColor($event) {
    switch($event) {
        case 'created': return 'success';
        case 'updated': return 'info';
        case 'deleted': return 'danger';
        case 'login': return 'primary';
        case 'logout': return 'secondary';
        case 'failed_login': return 'warning';
        default: return 'dark';
    }
}
@endphp
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Auto-submit filters on change
    const filterSelects = document.querySelectorAll('#log_name, #event, #user_id');
    filterSelects.forEach(select => {
        select.addEventListener('change', function() {
            this.form.submit();
        });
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

function viewActivityDetails(activityId) {
    // Fetch activity details via AJAX
    fetch(`/admin/activity/${activityId}`)
        .then(response => response.json())
        .then(data => {
            const content = document.getElementById('activityDetailsContent');
            content.innerHTML = `
                <div class="row">
                    <div class="col-md-6">
                        <h6>Basic Information</h6>
                        <table class="table table-sm">
                            <tr><td><strong>ID:</strong></td><td>${data.ID}</td></tr>
                            <tr><td><strong>Log Name:</strong></td><td>${data.LogName}</td></tr>
                            <tr><td><strong>Description:</strong></td><td>${data.Description}</td></tr>
                            <tr><td><strong>Event:</strong></td><td>${data.Event}</td></tr>
                            <tr><td><strong>Created At:</strong></td><td>${data.CreatedAt}</td></tr>
                        </table>
                    </div>
                    <div class="col-md-6">
                        <h6>Subject & Causer</h6>
                        <table class="table table-sm">
                            <tr><td><strong>Subject Type:</strong></td><td>${data.SubjectType || 'N/A'}</td></tr>
                            <tr><td><strong>Subject ID:</strong></td><td>${data.SubjectID || 'N/A'}</td></tr>
                            <tr><td><strong>Causer Type:</strong></td><td>${data.CauserType || 'N/A'}</td></tr>
                            <tr><td><strong>Causer ID:</strong></td><td>${data.CauserID || 'N/A'}</td></tr>
                        </table>
                    </div>
                </div>
                ${data.Properties ? `
                    <div class="mt-3">
                        <h6>Properties</h6>
                        <pre class="bg-light p-3 rounded">${JSON.stringify(data.Properties, null, 2)}</pre>
                    </div>
                ` : ''}
            `;
            
            const modal = new bootstrap.Modal(document.getElementById('activityDetailsModal'));
            modal.show();
        })
        .catch(error => {
            console.error('Error:', error);
            alert('Failed to load activity details');
        });
}

function deleteActivity(activityId) {
    if (confirm('Are you sure you want to delete this activity log entry? This action cannot be undone.')) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = `/admin/activity/${activityId}`;
        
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

function exportLogs(format) {
    const params = new URLSearchParams(window.location.search);
    params.set('format', format);
    
    window.location.href = `/admin/activity/export?${params.toString()}`;
}

function cleanupOldLogs() {
    const days = prompt('Delete activity logs older than how many days? (Enter number of days)');
    if (days && !isNaN(days) && parseInt(days) > 0) {
        if (confirm(`Are you sure you want to delete all activity logs older than ${days} days? This action cannot be undone.`)) {
            // Create and submit cleanup form
            const form = document.createElement('form');
            form.method = 'POST';
            form.action = '/admin/activity/cleanup';
            
            const csrfToken = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
            const csrfInput = document.createElement('input');
            csrfInput.type = 'hidden';
            csrfInput.name = '_token';
            csrfInput.value = csrfToken;
            
            const daysInput = document.createElement('input');
            daysInput.type = 'hidden';
            daysInput.name = 'days';
            daysInput.value = days;
            
            form.appendChild(csrfInput);
            form.appendChild(daysInput);
            document.body.appendChild(form);
            form.submit();
        }
    }
}
</script>
@endsection 