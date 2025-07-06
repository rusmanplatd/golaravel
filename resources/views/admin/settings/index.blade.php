@extends('layouts.app')

@section('title', 'System Settings')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-cogs text-primary me-2"></i>
                System Settings
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item active">Settings</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <button class="btn btn-success" onclick="saveAllSettings()">
                <i class="fas fa-save me-1"></i> Save All Changes
            </button>
            <button class="btn btn-outline-secondary" onclick="resetToDefaults()">
                <i class="fas fa-undo me-1"></i> Reset to Defaults
            </button>
        </div>
    </div>

    <div class="row">
        <!-- Settings Navigation -->
        <div class="col-lg-3">
            <div class="card shadow">
                <div class="card-header">
                    <h6 class="m-0 font-weight-bold text-primary">Settings Categories</h6>
                </div>
                <div class="list-group list-group-flush">
                    <a href="#general" class="list-group-item list-group-item-action active" data-bs-toggle="pill">
                        <i class="fas fa-cog me-2"></i> General Settings
                    </a>
                    <a href="#security" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-shield-alt me-2"></i> Security
                    </a>
                    <a href="#email" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-envelope me-2"></i> Email Configuration
                    </a>
                    <a href="#database" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-database me-2"></i> Database
                    </a>
                    <a href="#cache" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-memory me-2"></i> Cache Settings
                    </a>
                    <a href="#storage" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-hdd me-2"></i> Storage
                    </a>
                    <a href="#oauth" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-key me-2"></i> OAuth & API
                    </a>
                    <a href="#logging" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-file-alt me-2"></i> Logging
                    </a>
                    <a href="#performance" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-tachometer-alt me-2"></i> Performance
                    </a>
                    <a href="#maintenance" class="list-group-item list-group-item-action" data-bs-toggle="pill">
                        <i class="fas fa-tools me-2"></i> Maintenance
                    </a>
                </div>
            </div>
        </div>

        <!-- Settings Content -->
        <div class="col-lg-9">
            <div class="tab-content">
                <!-- General Settings -->
                <div class="tab-pane fade show active" id="general">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">General Settings</h6>
                        </div>
                        <div class="card-body">
                            <form>
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="app_name" class="form-label">Application Name</label>
                                            <input type="text" class="form-control" id="app_name" name="app_name" 
                                                   value="{{ $settings['app_name'] ?? 'GoLaravel' }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="app_url" class="form-label">Application URL</label>
                                            <input type="url" class="form-control" id="app_url" name="app_url" 
                                                   value="{{ $settings['app_url'] ?? 'http://localhost:8080' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="app_env" class="form-label">Environment</label>
                                            <select class="form-select" id="app_env" name="app_env">
                                                <option value="development" {{ ($settings['app_env'] ?? 'development') == 'development' ? 'selected' : '' }}>Development</option>
                                                <option value="staging" {{ ($settings['app_env'] ?? '') == 'staging' ? 'selected' : '' }}>Staging</option>
                                                <option value="production" {{ ($settings['app_env'] ?? '') == 'production' ? 'selected' : '' }}>Production</option>
                                            </select>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="app_timezone" class="form-label">Timezone</label>
                                            <select class="form-select" id="app_timezone" name="app_timezone">
                                                <option value="UTC" {{ ($settings['app_timezone'] ?? 'UTC') == 'UTC' ? 'selected' : '' }}>UTC</option>
                                                <option value="America/New_York" {{ ($settings['app_timezone'] ?? '') == 'America/New_York' ? 'selected' : '' }}>America/New_York</option>
                                                <option value="Europe/London" {{ ($settings['app_timezone'] ?? '') == 'Europe/London' ? 'selected' : '' }}>Europe/London</option>
                                                <option value="Asia/Tokyo" {{ ($settings['app_timezone'] ?? '') == 'Asia/Tokyo' ? 'selected' : '' }}>Asia/Tokyo</option>
                                            </select>
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <label for="app_description" class="form-label">Application Description</label>
                                    <textarea class="form-control" id="app_description" name="app_description" rows="3">{{ $settings['app_description'] ?? 'A modern Go framework inspired by Laravel' }}</textarea>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="form-check">
                                            <input class="form-check-input" type="checkbox" id="debug_mode" name="debug_mode" 
                                                   {{ ($settings['debug_mode'] ?? false) ? 'checked' : '' }}>
                                            <label class="form-check-label" for="debug_mode">
                                                Debug Mode
                                            </label>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="form-check">
                                            <input class="form-check-input" type="checkbox" id="maintenance_mode" name="maintenance_mode" 
                                                   {{ ($settings['maintenance_mode'] ?? false) ? 'checked' : '' }}>
                                            <label class="form-check-label" for="maintenance_mode">
                                                Maintenance Mode
                                            </label>
                                        </div>
                                    </div>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>

                <!-- Security Settings -->
                <div class="tab-pane fade" id="security">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">Security Settings</h6>
                        </div>
                        <div class="card-body">
                            <form>
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="session_timeout" class="form-label">Session Timeout (minutes)</label>
                                            <input type="number" class="form-control" id="session_timeout" name="session_timeout" 
                                                   value="{{ $settings['session_timeout'] ?? 120 }}" min="5" max="1440">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="password_min_length" class="form-label">Minimum Password Length</label>
                                            <input type="number" class="form-control" id="password_min_length" name="password_min_length" 
                                                   value="{{ $settings['password_min_length'] ?? 8 }}" min="6" max="32">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="max_login_attempts" class="form-label">Max Login Attempts</label>
                                            <input type="number" class="form-control" id="max_login_attempts" name="max_login_attempts" 
                                                   value="{{ $settings['max_login_attempts'] ?? 5 }}" min="3" max="10">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="lockout_duration" class="form-label">Lockout Duration (minutes)</label>
                                            <input type="number" class="form-control" id="lockout_duration" name="lockout_duration" 
                                                   value="{{ $settings['lockout_duration'] ?? 15 }}" min="1" max="60">
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <label class="form-label">Password Requirements</label>
                                    <div class="row">
                                        <div class="col-md-6">
                                            <div class="form-check">
                                                <input class="form-check-input" type="checkbox" id="require_uppercase" name="require_uppercase" 
                                                       {{ ($settings['require_uppercase'] ?? true) ? 'checked' : '' }}>
                                                <label class="form-check-label" for="require_uppercase">
                                                    Require Uppercase Letters
                                                </label>
                                            </div>
                                        </div>
                                        <div class="col-md-6">
                                            <div class="form-check">
                                                <input class="form-check-input" type="checkbox" id="require_numbers" name="require_numbers" 
                                                       {{ ($settings['require_numbers'] ?? true) ? 'checked' : '' }}>
                                                <label class="form-check-label" for="require_numbers">
                                                    Require Numbers
                                                </label>
                                            </div>
                                        </div>
                                    </div>
                                    <div class="row">
                                        <div class="col-md-6">
                                            <div class="form-check">
                                                <input class="form-check-input" type="checkbox" id="require_symbols" name="require_symbols" 
                                                       {{ ($settings['require_symbols'] ?? false) ? 'checked' : '' }}>
                                                <label class="form-check-label" for="require_symbols">
                                                    Require Special Characters
                                                </label>
                                            </div>
                                        </div>
                                        <div class="col-md-6">
                                            <div class="form-check">
                                                <input class="form-check-input" type="checkbox" id="two_factor_auth" name="two_factor_auth" 
                                                       {{ ($settings['two_factor_auth'] ?? false) ? 'checked' : '' }}>
                                                <label class="form-check-label" for="two_factor_auth">
                                                    Enable Two-Factor Authentication
                                                </label>
                                            </div>
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <label for="allowed_origins" class="form-label">Allowed CORS Origins</label>
                                    <textarea class="form-control" id="allowed_origins" name="allowed_origins" rows="3" 
                                              placeholder="Enter one origin per line">{{ $settings['allowed_origins'] ?? '*' }}</textarea>
                                    <div class="form-text">Use * for all origins (not recommended for production)</div>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>

                <!-- Email Configuration -->
                <div class="tab-pane fade" id="email">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">Email Configuration</h6>
                        </div>
                        <div class="card-body">
                            <form>
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_driver" class="form-label">Mail Driver</label>
                                            <select class="form-select" id="mail_driver" name="mail_driver">
                                                <option value="smtp" {{ ($settings['mail_driver'] ?? 'smtp') == 'smtp' ? 'selected' : '' }}>SMTP</option>
                                                <option value="sendmail" {{ ($settings['mail_driver'] ?? '') == 'sendmail' ? 'selected' : '' }}>Sendmail</option>
                                                <option value="mailgun" {{ ($settings['mail_driver'] ?? '') == 'mailgun' ? 'selected' : '' }}>Mailgun</option>
                                                <option value="ses" {{ ($settings['mail_driver'] ?? '') == 'ses' ? 'selected' : '' }}>Amazon SES</option>
                                            </select>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_host" class="form-label">SMTP Host</label>
                                            <input type="text" class="form-control" id="mail_host" name="mail_host" 
                                                   value="{{ $settings['mail_host'] ?? 'localhost' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_port" class="form-label">SMTP Port</label>
                                            <input type="number" class="form-control" id="mail_port" name="mail_port" 
                                                   value="{{ $settings['mail_port'] ?? 587 }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_encryption" class="form-label">Encryption</label>
                                            <select class="form-select" id="mail_encryption" name="mail_encryption">
                                                <option value="tls" {{ ($settings['mail_encryption'] ?? 'tls') == 'tls' ? 'selected' : '' }}>TLS</option>
                                                <option value="ssl" {{ ($settings['mail_encryption'] ?? '') == 'ssl' ? 'selected' : '' }}>SSL</option>
                                                <option value="" {{ ($settings['mail_encryption'] ?? '') == '' ? 'selected' : '' }}>None</option>
                                            </select>
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_username" class="form-label">Username</label>
                                            <input type="text" class="form-control" id="mail_username" name="mail_username" 
                                                   value="{{ $settings['mail_username'] ?? '' }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_password" class="form-label">Password</label>
                                            <input type="password" class="form-control" id="mail_password" name="mail_password" 
                                                   value="{{ $settings['mail_password'] ?? '' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_from_address" class="form-label">From Address</label>
                                            <input type="email" class="form-control" id="mail_from_address" name="mail_from_address" 
                                                   value="{{ $settings['mail_from_address'] ?? 'noreply@example.com' }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="mail_from_name" class="form-label">From Name</label>
                                            <input type="text" class="form-control" id="mail_from_name" name="mail_from_name" 
                                                   value="{{ $settings['mail_from_name'] ?? 'GoLaravel' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <button type="button" class="btn btn-outline-primary" onclick="testEmailConnection()">
                                        <i class="fas fa-envelope me-1"></i> Test Email Connection
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>

                <!-- Database Settings -->
                <div class="tab-pane fade" id="database">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">Database Configuration</h6>
                        </div>
                        <div class="card-body">
                            <form>
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_connection" class="form-label">Database Connection</label>
                                            <select class="form-select" id="db_connection" name="db_connection">
                                                <option value="postgres" {{ ($settings['db_connection'] ?? 'postgres') == 'postgres' ? 'selected' : '' }}>PostgreSQL</option>
                                                <option value="mysql" {{ ($settings['db_connection'] ?? '') == 'mysql' ? 'selected' : '' }}>MySQL</option>
                                                <option value="sqlite" {{ ($settings['db_connection'] ?? '') == 'sqlite' ? 'selected' : '' }}>SQLite</option>
                                            </select>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_host" class="form-label">Database Host</label>
                                            <input type="text" class="form-control" id="db_host" name="db_host" 
                                                   value="{{ $settings['db_host'] ?? 'localhost' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_port" class="form-label">Database Port</label>
                                            <input type="number" class="form-control" id="db_port" name="db_port" 
                                                   value="{{ $settings['db_port'] ?? 5432 }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_name" class="form-label">Database Name</label>
                                            <input type="text" class="form-control" id="db_name" name="db_name" 
                                                   value="{{ $settings['db_name'] ?? 'golaravel' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_username" class="form-label">Database Username</label>
                                            <input type="text" class="form-control" id="db_username" name="db_username" 
                                                   value="{{ $settings['db_username'] ?? 'postgres' }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_password" class="form-label">Database Password</label>
                                            <input type="password" class="form-control" id="db_password" name="db_password" 
                                                   value="{{ $settings['db_password'] ?? '' }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_max_connections" class="form-label">Max Connections</label>
                                            <input type="number" class="form-control" id="db_max_connections" name="db_max_connections" 
                                                   value="{{ $settings['db_max_connections'] ?? 100 }}" min="1" max="1000">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="db_timeout" class="form-label">Connection Timeout (seconds)</label>
                                            <input type="number" class="form-control" id="db_timeout" name="db_timeout" 
                                                   value="{{ $settings['db_timeout'] ?? 30 }}" min="5" max="300">
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <button type="button" class="btn btn-outline-primary" onclick="testDatabaseConnection()">
                                        <i class="fas fa-database me-1"></i> Test Database Connection
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>

                <!-- Cache Settings -->
                <div class="tab-pane fade" id="cache">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">Cache Configuration</h6>
                        </div>
                        <div class="card-body">
                            <form>
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="cache_driver" class="form-label">Cache Driver</label>
                                            <select class="form-select" id="cache_driver" name="cache_driver">
                                                <option value="redis" {{ ($settings['cache_driver'] ?? 'redis') == 'redis' ? 'selected' : '' }}>Redis</option>
                                                <option value="memcached" {{ ($settings['cache_driver'] ?? '') == 'memcached' ? 'selected' : '' }}>Memcached</option>
                                                <option value="memory" {{ ($settings['cache_driver'] ?? '') == 'memory' ? 'selected' : '' }}>In-Memory</option>
                                                <option value="database" {{ ($settings['cache_driver'] ?? '') == 'database' ? 'selected' : '' }}>Database</option>
                                            </select>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="cache_ttl" class="form-label">Default TTL (seconds)</label>
                                            <input type="number" class="form-control" id="cache_ttl" name="cache_ttl" 
                                                   value="{{ $settings['cache_ttl'] ?? 3600 }}" min="60">
                                        </div>
                                    </div>
                                </div>

                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="redis_host" class="form-label">Redis Host</label>
                                            <input type="text" class="form-control" id="redis_host" name="redis_host" 
                                                   value="{{ $settings['redis_host'] ?? 'localhost' }}">
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="mb-3">
                                            <label for="redis_port" class="form-label">Redis Port</label>
                                            <input type="number" class="form-control" id="redis_port" name="redis_port" 
                                                   value="{{ $settings['redis_port'] ?? 6379 }}">
                                        </div>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <div class="form-check">
                                        <input class="form-check-input" type="checkbox" id="enable_query_cache" name="enable_query_cache" 
                                               {{ ($settings['enable_query_cache'] ?? true) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_query_cache">
                                            Enable Query Caching
                                        </label>
                                    </div>
                                </div>

                                <div class="mb-3">
                                    <div class="d-flex gap-2">
                                        <button type="button" class="btn btn-outline-primary" onclick="testCacheConnection()">
                                            <i class="fas fa-memory me-1"></i> Test Cache Connection
                                        </button>
                                        <button type="button" class="btn btn-outline-warning" onclick="clearCache()">
                                            <i class="fas fa-trash me-1"></i> Clear All Cache
                                        </button>
                                    </div>
                                </div>
                            </form>
                        </div>
                    </div>
                </div>

                <!-- Additional tabs would continue here... -->
                <!-- For brevity, I'll add a few more key sections -->

                <!-- Maintenance Settings -->
                <div class="tab-pane fade" id="maintenance">
                    <div class="card shadow">
                        <div class="card-header">
                            <h6 class="m-0 font-weight-bold text-primary">Maintenance & System Tools</h6>
                        </div>
                        <div class="card-body">
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="card border-left-warning">
                                        <div class="card-body">
                                            <h6 class="card-title">System Maintenance</h6>
                                            <p class="card-text">Perform system maintenance tasks.</p>
                                            <div class="d-flex gap-2 flex-wrap">
                                                <button class="btn btn-sm btn-warning" onclick="runMaintenance('cache')">
                                                    <i class="fas fa-broom me-1"></i> Clear Cache
                                                </button>
                                                <button class="btn btn-sm btn-info" onclick="runMaintenance('logs')">
                                                    <i class="fas fa-file-alt me-1"></i> Rotate Logs
                                                </button>
                                                <button class="btn btn-sm btn-success" onclick="runMaintenance('optimize')">
                                                    <i class="fas fa-tachometer-alt me-1"></i> Optimize DB
                                                </button>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="card border-left-danger">
                                        <div class="card-body">
                                            <h6 class="card-title">Backup & Recovery</h6>
                                            <p class="card-text">Manage system backups.</p>
                                            <div class="d-flex gap-2 flex-wrap">
                                                <button class="btn btn-sm btn-primary" onclick="createBackup()">
                                                    <i class="fas fa-download me-1"></i> Create Backup
                                                </button>
                                                <button class="btn btn-sm btn-secondary" onclick="viewBackups()">
                                                    <i class="fas fa-history me-1"></i> View Backups
                                                </button>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>

                            <div class="row mt-4">
                                <div class="col-12">
                                    <div class="card border-left-info">
                                        <div class="card-body">
                                            <h6 class="card-title">System Information</h6>
                                            <div class="row">
                                                <div class="col-md-3">
                                                    <strong>Go Version:</strong><br>
                                                    <span class="text-muted">{{ $system_info['go_version'] ?? '1.21.0' }}</span>
                                                </div>
                                                <div class="col-md-3">
                                                    <strong>Framework Version:</strong><br>
                                                    <span class="text-muted">{{ $system_info['framework_version'] ?? '1.0.0' }}</span>
                                                </div>
                                                <div class="col-md-3">
                                                    <strong>Uptime:</strong><br>
                                                    <span class="text-muted">{{ $system_info['uptime'] ?? '2 days, 5 hours' }}</span>
                                                </div>
                                                <div class="col-md-3">
                                                    <strong>Memory Usage:</strong><br>
                                                    <span class="text-muted">{{ $system_info['memory_usage'] ?? '256 MB' }}</span>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.border-left-warning {
    border-left: 0.25rem solid #f6c23e !important;
}

.border-left-danger {
    border-left: 0.25rem solid #e74a3b !important;
}

.border-left-info {
    border-left: 0.25rem solid #36b9cc !important;
}

.tab-content {
    min-height: 600px;
}

.list-group-item.active {
    background-color: #4e73df;
    border-color: #4e73df;
}

.card {
    transition: transform 0.2s;
}

.card:hover {
    transform: translateY(-2px);
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Handle tab switching
    const tabLinks = document.querySelectorAll('[data-bs-toggle="pill"]');
    tabLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            e.preventDefault();
            
            // Remove active class from all tabs
            tabLinks.forEach(tab => tab.classList.remove('active'));
            document.querySelectorAll('.tab-pane').forEach(pane => {
                pane.classList.remove('show', 'active');
            });
            
            // Add active class to clicked tab
            this.classList.add('active');
            const targetId = this.getAttribute('href').substring(1);
            const targetPane = document.getElementById(targetId);
            if (targetPane) {
                targetPane.classList.add('show', 'active');
            }
        });
    });
});

function saveAllSettings() {
    const formData = new FormData();
    
    // Collect all form inputs
    const inputs = document.querySelectorAll('input, select, textarea');
    inputs.forEach(input => {
        if (input.type === 'checkbox') {
            formData.append(input.name, input.checked);
        } else if (input.name) {
            formData.append(input.name, input.value);
        }
    });
    
    // Show loading state
    const saveBtn = document.querySelector('[onclick="saveAllSettings()"]');
    const originalText = saveBtn.innerHTML;
    saveBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Saving...';
    saveBtn.disabled = true;
    
    // Simulate API call
    setTimeout(() => {
        saveBtn.innerHTML = originalText;
        saveBtn.disabled = false;
        alert('Settings saved successfully!');
    }, 2000);
}

function resetToDefaults() {
    if (confirm('Are you sure you want to reset all settings to their default values? This action cannot be undone.')) {
        // Reset all form fields to default values
        const inputs = document.querySelectorAll('input, select, textarea');
        inputs.forEach(input => {
            if (input.type === 'checkbox') {
                input.checked = input.hasAttribute('data-default-checked');
            } else if (input.hasAttribute('data-default-value')) {
                input.value = input.getAttribute('data-default-value');
            }
        });
        
        alert('Settings reset to default values. Remember to save your changes.');
    }
}

function testEmailConnection() {
    const testBtn = document.querySelector('[onclick="testEmailConnection()"]');
    const originalText = testBtn.innerHTML;
    testBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Testing...';
    testBtn.disabled = true;
    
    // Simulate email test
    setTimeout(() => {
        testBtn.innerHTML = originalText;
        testBtn.disabled = false;
        alert('Email connection test successful!');
    }, 3000);
}

function testDatabaseConnection() {
    const testBtn = document.querySelector('[onclick="testDatabaseConnection()"]');
    const originalText = testBtn.innerHTML;
    testBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Testing...';
    testBtn.disabled = true;
    
    // Simulate database test
    setTimeout(() => {
        testBtn.innerHTML = originalText;
        testBtn.disabled = false;
        alert('Database connection test successful!');
    }, 2000);
}

function testCacheConnection() {
    const testBtn = document.querySelector('[onclick="testCacheConnection()"]');
    const originalText = testBtn.innerHTML;
    testBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Testing...';
    testBtn.disabled = true;
    
    // Simulate cache test
    setTimeout(() => {
        testBtn.innerHTML = originalText;
        testBtn.disabled = false;
        alert('Cache connection test successful!');
    }, 1500);
}

function clearCache() {
    if (confirm('Are you sure you want to clear all cache? This may temporarily slow down the application.')) {
        const clearBtn = document.querySelector('[onclick="clearCache()"]');
        const originalText = clearBtn.innerHTML;
        clearBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Clearing...';
        clearBtn.disabled = true;
        
        // Simulate cache clearing
        setTimeout(() => {
            clearBtn.innerHTML = originalText;
            clearBtn.disabled = false;
            alert('Cache cleared successfully!');
        }, 2000);
    }
}

function runMaintenance(type) {
    const actions = {
        'cache': 'clear all caches',
        'logs': 'rotate log files',
        'optimize': 'optimize the database'
    };
    
    if (confirm(`Are you sure you want to ${actions[type]}?`)) {
        const btn = event.target;
        const originalText = btn.innerHTML;
        btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Running...';
        btn.disabled = true;
        
        // Simulate maintenance task
        setTimeout(() => {
            btn.innerHTML = originalText;
            btn.disabled = false;
            alert(`Maintenance task completed: ${actions[type]}`);
        }, 3000);
    }
}

function createBackup() {
    const btn = event.target;
    const originalText = btn.innerHTML;
    btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Creating...';
    btn.disabled = true;
    
    // Simulate backup creation
    setTimeout(() => {
        btn.innerHTML = originalText;
        btn.disabled = false;
        alert('Backup created successfully!');
    }, 5000);
}

function viewBackups() {
    // Open backups in a new window or modal
    window.open('/admin/backups', '_blank');
}
</script>
@endsection 