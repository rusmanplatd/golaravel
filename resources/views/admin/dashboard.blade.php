@extends('layouts.app')

@section('title', 'Admin Dashboard')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <h1 class="h2 text-dark fw-bold">
            <i class="fas fa-tachometer-alt text-primary me-2"></i>
            Admin Dashboard
        </h1>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.tenants.create') }}" class="btn btn-primary">
                <i class="fas fa-plus me-1"></i> New Tenant
            </a>
            <a href="{{ route('admin.roles.create') }}" class="btn btn-outline-primary">
                <i class="fas fa-plus me-1"></i> New Role
            </a>
        </div>
    </div>

    <!-- Stats Cards -->
    <div class="row mb-4">
        <div class="col-xl-3 col-md-6 mb-4">
            <div class="card border-left-primary shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-primary text-uppercase mb-1">
                                Total Tenants
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $tenantCount ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-building fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
                <div class="card-footer bg-light">
                    <a href="{{ route('admin.tenants.index') }}" class="text-decoration-none small">
                        View All Tenants <i class="fas fa-arrow-right"></i>
                    </a>
                </div>
            </div>
        </div>

        <div class="col-xl-3 col-md-6 mb-4">
            <div class="card border-left-success shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-success text-uppercase mb-1">
                                Total Roles
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $roleCount ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-user-tag fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
                <div class="card-footer bg-light">
                    <a href="{{ route('admin.roles.index') }}" class="text-decoration-none small">
                        Manage Roles <i class="fas fa-arrow-right"></i>
                    </a>
                </div>
            </div>
        </div>

        <div class="col-xl-3 col-md-6 mb-4">
            <div class="card border-left-info shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-info text-uppercase mb-1">
                                Total Permissions
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $permissionCount ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-key fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
                <div class="card-footer bg-light">
                    <a href="{{ route('admin.permissions.index') }}" class="text-decoration-none small">
                        Manage Permissions <i class="fas fa-arrow-right"></i>
                    </a>
                </div>
            </div>
        </div>

        <div class="col-xl-3 col-md-6 mb-4">
            <div class="card border-left-warning shadow h-100 py-2">
                <div class="card-body">
                    <div class="row no-gutters align-items-center">
                        <div class="col mr-2">
                            <div class="text-xs font-weight-bold text-warning text-uppercase mb-1">
                                Active Users
                            </div>
                            <div class="h5 mb-0 font-weight-bold text-gray-800">{{ $userCount ?? 0 }}</div>
                        </div>
                        <div class="col-auto">
                            <i class="fas fa-users fa-2x text-gray-300"></i>
                        </div>
                    </div>
                </div>
                <div class="card-footer bg-light">
                    <a href="{{ route('admin.users.index') }}" class="text-decoration-none small">
                        Manage Users <i class="fas fa-arrow-right"></i>
                    </a>
                </div>
            </div>
        </div>
    </div>

    <!-- Analytics Charts -->
    <div class="row mb-4">
        <!-- User Growth Chart -->
        <div class="col-xl-8">
            <div class="card shadow mb-4">
                <div class="card-header py-3 d-flex flex-row align-items-center justify-content-between">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-chart-line me-2"></i>
                        User Growth Analytics
                    </h6>
                    <div class="dropdown no-arrow">
                        <a class="dropdown-toggle" href="#" role="button" data-bs-toggle="dropdown">
                            <i class="fas fa-ellipsis-v fa-sm fa-fw text-gray-400"></i>
                        </a>
                        <div class="dropdown-menu dropdown-menu-right shadow">
                            <div class="dropdown-header">Export Options:</div>
                            <a class="dropdown-item" href="#" onclick="exportChart('user-growth', 'png')">
                                <i class="fas fa-image fa-sm fa-fw mr-2 text-gray-400"></i>
                                Export as PNG
                            </a>
                            <a class="dropdown-item" href="#" onclick="exportChart('user-growth', 'pdf')">
                                <i class="fas fa-file-pdf fa-sm fa-fw mr-2 text-gray-400"></i>
                                Export as PDF
                            </a>
                        </div>
                    </div>
                </div>
                <div class="card-body">
                    <div class="chart-container">
                        <canvas id="userGrowthChart" width="100%" height="40"></canvas>
                    </div>
                </div>
            </div>
        </div>

        <!-- Activity Distribution -->
        <div class="col-xl-4">
            <div class="card shadow mb-4">
                <div class="card-header py-3">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-chart-pie me-2"></i>
                        Activity Distribution
                    </h6>
                </div>
                <div class="card-body">
                    <div class="chart-container">
                        <canvas id="activityPieChart" width="100%" height="200"></canvas>
                    </div>
                    <div class="mt-3">
                        <div class="small">
                            <span class="mr-2">
                                <i class="fas fa-circle text-primary"></i> User Actions
                            </span>
                            <span class="mr-2">
                                <i class="fas fa-circle text-success"></i> System Events
                            </span>
                            <span class="mr-2">
                                <i class="fas fa-circle text-info"></i> API Calls
                            </span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Performance Metrics -->
    <div class="row mb-4">
        <!-- Response Time Chart -->
        <div class="col-xl-6">
            <div class="card shadow mb-4">
                <div class="card-header py-3">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-tachometer-alt me-2"></i>
                        Response Time Metrics
                    </h6>
                </div>
                <div class="card-body">
                    <div class="chart-container">
                        <canvas id="responseTimeChart" width="100%" height="200"></canvas>
                    </div>
                </div>
            </div>
        </div>

        <!-- Top Active Tenants -->
        <div class="col-xl-6">
            <div class="card shadow mb-4">
                <div class="card-header py-3">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-building me-2"></i>
                        Top Active Tenants
                    </h6>
                </div>
                <div class="card-body">
                    @if(isset($top_tenants) && count($top_tenants) > 0)
                        @foreach($top_tenants as $index => $tenant)
                            <div class="d-flex align-items-center mb-3">
                                <div class="tenant-rank me-3">
                                    <span class="badge bg-primary rounded-pill">{{ $index + 1 }}</span>
                                </div>
                                <div class="tenant-info flex-grow-1">
                                    <h6 class="mb-0">{{ $tenant.Name }}</h6>
                                    <small class="text-muted">{{ $tenant.UserCount ?? 0 }} users</small>
                                </div>
                                <div class="tenant-activity">
                                    <div class="progress" style="width: 100px; height: 6px;">
                                        <div class="progress-bar" role="progressbar" 
                                             style="width: {{ $tenant.ActivityPercent ?? 0 }}%" 
                                             aria-valuenow="{{ $tenant.ActivityPercent ?? 0 }}" 
                                             aria-valuemin="0" aria-valuemax="100"></div>
                                    </div>
                                    <small class="text-muted">{{ $tenant.ActivityScore ?? 0 }} actions</small>
                                </div>
                            </div>
                        @endforeach
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-building fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No tenant activity data</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>

    <!-- Quick Actions & Recent Activity -->
    <div class="row">
        <!-- Quick Actions -->
        <div class="col-lg-6 mb-4">
            <div class="card shadow">
                <div class="card-header py-3 d-flex flex-row align-items-center justify-content-between">
                    <h6 class="m-0 font-weight-bold text-primary">Quick Actions</h6>
                </div>
                <div class="card-body">
                    <div class="row">
                        <div class="col-md-6 mb-3">
                            <a href="{{ route('admin.tenants.create') }}" class="btn btn-outline-primary w-100 py-3">
                                <i class="fas fa-building fa-2x mb-2 d-block"></i>
                                Create New Tenant
                            </a>
                        </div>
                        <div class="col-md-6 mb-3">
                            <a href="{{ route('admin.roles.create') }}" class="btn btn-outline-success w-100 py-3">
                                <i class="fas fa-user-tag fa-2x mb-2 d-block"></i>
                                Create New Role
                            </a>
                        </div>
                        <div class="col-md-6 mb-3">
                            <a href="{{ route('admin.permissions.create') }}" class="btn btn-outline-info w-100 py-3">
                                <i class="fas fa-key fa-2x mb-2 d-block"></i>
                                Create Permission
                            </a>
                        </div>
                        <div class="col-md-6 mb-3">
                            <a href="{{ route('admin.users.index') }}" class="btn btn-outline-warning w-100 py-3">
                                <i class="fas fa-users fa-2x mb-2 d-block"></i>
                                Manage Users
                            </a>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Recent Tenants -->
        <div class="col-lg-6 mb-4">
            <div class="card shadow">
                <div class="card-header py-3 d-flex flex-row align-items-center justify-content-between">
                    <h6 class="m-0 font-weight-bold text-primary">Recent Tenants</h6>
                    <a href="{{ route('admin.tenants.index') }}" class="btn btn-sm btn-primary">View All</a>
                </div>
                <div class="card-body">
                    @if(isset($tenants) && count($tenants) > 0)
                        <div class="table-responsive">
                            <table class="table table-sm">
                                <thead>
                                    <tr>
                                        <th>Name</th>
                                        <th>Status</th>
                                        <th>Users</th>
                                        <th>Actions</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    @foreach(array_slice($tenants, 0, 5) as $tenant)
                                    <tr>
                                        <td>
                                            <div class="d-flex align-items-center">
                                                <div class="avatar avatar-sm me-2">
                                                    <div class="avatar-initial bg-primary rounded-circle">
                                                        {{ substr($tenant.Name, 0, 1) }}
                                                    </div>
                                                </div>
                                                <div>
                                                    <h6 class="mb-0 small">{{ $tenant.Name }}</h6>
                                                    <small class="text-muted">{{ $tenant.Slug }}</small>
                                                </div>
                                            </div>
                                        </td>
                                        <td>
                                            @if($tenant.IsActive)
                                                <span class="badge bg-success">Active</span>
                                            @else
                                                <span class="badge bg-danger">Inactive</span>
                                            @endif
                                        </td>
                                        <td>
                                            <span class="badge bg-info">{{ count($tenant.Users ?? []) }}</span>
                                        </td>
                                        <td>
                                            <a href="{{ route('admin.tenants.show', $tenant.ID) }}" class="btn btn-sm btn-outline-primary">
                                                <i class="fas fa-eye"></i>
                                            </a>
                                        </td>
                                    </tr>
                                    @endforeach
                                </tbody>
                            </table>
                        </div>
                    @else
                        <div class="text-center py-4">
                            <i class="fas fa-building fa-3x text-muted mb-3"></i>
                            <h5 class="text-muted">No tenants found</h5>
                            <p class="text-muted">Create your first tenant to get started.</p>
                            <a href="{{ route('admin.tenants.create') }}" class="btn btn-primary">
                                <i class="fas fa-plus me-1"></i> Create Tenant
                            </a>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>

    <!-- Roles and Permissions Overview -->
    <div class="row">
        <!-- Roles Overview -->
        <div class="col-lg-6 mb-4">
            <div class="card shadow">
                <div class="card-header py-3 d-flex flex-row align-items-center justify-content-between">
                    <h6 class="m-0 font-weight-bold text-success">Roles Overview</h6>
                    <a href="{{ route('admin.roles.index') }}" class="btn btn-sm btn-success">Manage Roles</a>
                </div>
                <div class="card-body">
                    @if(isset($roles) && count($roles) > 0)
                        <div class="row">
                            @foreach(array_slice($roles, 0, 6) as $role)
                            <div class="col-md-6 mb-3">
                                <div class="card border-left-success">
                                    <div class="card-body py-2">
                                        <div class="d-flex justify-content-between align-items-center">
                                            <div>
                                                <h6 class="mb-1">{{ $role.Name }}</h6>
                                                <small class="text-muted">{{ $role.GuardName }}</small>
                                            </div>
                                            <div class="text-end">
                                                <span class="badge bg-success">{{ count($role.Permissions ?? []) }}</span>
                                                <br>
                                                <small class="text-muted">permissions</small>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-user-tag fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No roles configured</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>

        <!-- Permissions Overview -->
        <div class="col-lg-6 mb-4">
            <div class="card shadow">
                <div class="card-header py-3 d-flex flex-row align-items-center justify-content-between">
                    <h6 class="m-0 font-weight-bold text-info">Permissions Overview</h6>
                    <a href="{{ route('admin.permissions.index') }}" class="btn btn-sm btn-info">Manage Permissions</a>
                </div>
                <div class="card-body">
                    @if(isset($permissions) && count($permissions) > 0)
                        <div class="permission-groups">
                            @php
                                $groupedPermissions = [];
                                foreach($permissions as $permission) {
                                    $parts = explode('.', $permission.Name);
                                    $group = $parts[0] ?? 'other';
                                    if (!isset($groupedPermissions[$group])) {
                                        $groupedPermissions[$group] = 0;
                                    }
                                    $groupedPermissions[$group]++;
                                }
                            @endphp
                            
                            @foreach($groupedPermissions as $group => $count)
                            <div class="d-flex justify-content-between align-items-center mb-2">
                                <div>
                                    <h6 class="mb-0 text-capitalize">{{ $group }}</h6>
                                    <small class="text-muted">{{ $count }} permissions</small>
                                </div>
                                <div class="progress" style="width: 100px; height: 8px;">
                                    <div class="progress-bar bg-info" style="width: {{ min(100, ($count / max(1, count($permissions))) * 100) }}%"></div>
                                </div>
                            </div>
                            @endforeach
                        </div>
                    @else
                        <div class="text-center py-3">
                            <i class="fas fa-key fa-2x text-muted mb-2"></i>
                            <p class="text-muted mb-0">No permissions configured</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>
    </div>

    <!-- System Status -->
    <div class="row">
        <div class="col-12">
            <div class="card shadow">
                <div class="card-header py-3">
                    <h6 class="m-0 font-weight-bold text-primary">System Status</h6>
                </div>
                <div class="card-body">
                    <div class="row">
                        <div class="col-md-3 text-center">
                            <i class="fas fa-database fa-2x text-success mb-2"></i>
                            <h6>Database</h6>
                            <span class="badge bg-success">Connected</span>
                        </div>
                        <div class="col-md-3 text-center">
                            <i class="fas fa-shield-alt fa-2x text-success mb-2"></i>
                            <h6>Security</h6>
                            <span class="badge bg-success">Active</span>
                        </div>
                        <div class="col-md-3 text-center">
                            <i class="fas fa-sync fa-2x text-info mb-2"></i>
                            <h6>Cache</h6>
                            <span class="badge bg-info">Enabled</span>
                        </div>
                        <div class="col-md-3 text-center">
                            <i class="fas fa-envelope fa-2x text-warning mb-2"></i>
                            <h6>Mail</h6>
                            <span class="badge bg-warning">Configured</span>
                        </div>
                    </div>
                </div>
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

.border-left-info {
    border-left: 0.25rem solid #36b9cc !important;
}

.border-left-warning {
    border-left: 0.25rem solid #f6c23e !important;
}

.avatar {
    width: 2rem;
    height: 2rem;
}

.avatar-initial {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    font-weight: 600;
    color: white;
}

.card {
    transition: transform 0.2s;
}

.card:hover {
    transform: translateY(-2px);
}

.btn:hover {
    transform: translateY(-1px);
}
</style>
@endsection

@section('scripts')
<!-- Chart.js -->
<script src="https://cdn.jsdelivr.net/npm/chart.js"></script>

<script>
document.addEventListener('DOMContentLoaded', function() {
    // Add animation to stats cards
    const cards = document.querySelectorAll('.card');
    cards.forEach((card, index) => {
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

    // User Growth Chart
    const userGrowthCtx = document.getElementById('userGrowthChart');
    if (userGrowthCtx) {
        const userGrowthChart = new Chart(userGrowthCtx.getContext('2d'), {
            type: 'line',
            data: {
                labels: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
                datasets: [{
                    label: 'New Users',
                    data: [12, 19, 3, 5, 2, 3, 20, 15, 18, 25, 30, 35],
                    borderColor: 'rgb(75, 192, 192)',
                    backgroundColor: 'rgba(75, 192, 192, 0.2)',
                    tension: 0.1
                }, {
                    label: 'Active Users',
                    data: [5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, 60],
                    borderColor: 'rgb(255, 99, 132)',
                    backgroundColor: 'rgba(255, 99, 132, 0.2)',
                    tension: 0.1
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    title: {
                        display: true,
                        text: 'User Growth Over Time'
                    },
                    legend: {
                        display: true,
                        position: 'top'
                    }
                },
                scales: {
                    y: {
                        beginAtZero: true
                    }
                }
            }
        });
    }

    // Activity Distribution Pie Chart
    const activityPieCtx = document.getElementById('activityPieChart');
    if (activityPieCtx) {
        const activityPieChart = new Chart(activityPieCtx.getContext('2d'), {
            type: 'pie',
            data: {
                labels: ['User Actions', 'System Events', 'API Calls'],
                datasets: [{
                    data: [45, 30, 25],
                    backgroundColor: [
                        'rgba(54, 162, 235, 0.8)',
                        'rgba(75, 192, 192, 0.8)',
                        'rgba(255, 206, 86, 0.8)'
                    ],
                    borderColor: [
                        'rgba(54, 162, 235, 1)',
                        'rgba(75, 192, 192, 1)',
                        'rgba(255, 206, 86, 1)'
                    ],
                    borderWidth: 2
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        display: false
                    }
                }
            }
        });
    }

    // Response Time Chart
    const responseTimeCtx = document.getElementById('responseTimeChart');
    if (responseTimeCtx) {
        const responseTimeChart = new Chart(responseTimeCtx.getContext('2d'), {
            type: 'bar',
            data: {
                labels: ['API', 'Database', 'Cache', 'External', 'Authentication'],
                datasets: [{
                    label: 'Response Time (ms)',
                    data: [120, 45, 15, 200, 80],
                    backgroundColor: [
                        'rgba(255, 99, 132, 0.8)',
                        'rgba(54, 162, 235, 0.8)',
                        'rgba(255, 206, 86, 0.8)',
                        'rgba(75, 192, 192, 0.8)',
                        'rgba(153, 102, 255, 0.8)'
                    ],
                    borderColor: [
                        'rgba(255, 99, 132, 1)',
                        'rgba(54, 162, 235, 1)',
                        'rgba(255, 206, 86, 1)',
                        'rgba(75, 192, 192, 1)',
                        'rgba(153, 102, 255, 1)'
                    ],
                    borderWidth: 1
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        display: false
                    }
                },
                scales: {
                    y: {
                        beginAtZero: true,
                        title: {
                            display: true,
                            text: 'Response Time (ms)'
                        }
                    }
                }
            }
        });
    }

    // Auto-refresh stats every 30 seconds
    setInterval(() => {
        // You could add AJAX calls here to refresh stats
        console.log('Stats could be refreshed here');
    }, 30000);
});

// Export chart functionality
function exportChart(chartType, format) {
    let chart;
    switch(chartType) {
        case 'user-growth':
            chart = Chart.getChart('userGrowthChart');
            break;
        case 'activity-pie':
            chart = Chart.getChart('activityPieChart');
            break;
        case 'response-time':
            chart = Chart.getChart('responseTimeChart');
            break;
    }
    
    if (chart) {
        const url = chart.toBase64Image();
        const link = document.createElement('a');
        link.download = `${chartType}-chart.${format}`;
        link.href = url;
        link.click();
    }
}
</script>
@endsection 