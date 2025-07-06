@extends('layouts.app')

@section('title', 'Edit Tenant - ' . $tenant.Name)

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-edit text-warning me-2"></i>
                Edit Tenant
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.index') }}">Tenants</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.show', $tenant.ID) }}">{{ $tenant.Name }}</a></li>
                    <li class="breadcrumb-item active">Edit</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.tenants.show', $tenant.ID) }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Tenant
            </a>
        </div>
    </div>

    <div class="row">
        <div class="col-lg-8">
            <!-- Main Edit Form -->
            <div class="card shadow">
                <div class="card-header bg-white py-3">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-building me-2"></i>
                        Tenant Information
                    </h6>
                </div>
                <div class="card-body">
                    <form method="POST" action="{{ route('admin.tenants.update', $tenant.ID) }}" enctype="multipart/form-data" id="editTenantForm">
                        @csrf
                        @method('PUT')
                        
                        <div class="row">
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="name" class="form-label">
                                        Tenant Name <span class="text-danger">*</span>
                                    </label>
                                    <input type="text" class="form-control" id="name" name="name" 
                                           value="{{ old('name', $tenant.Name) }}" required>
                                    <div class="invalid-feedback" id="name-error"></div>
                                </div>
                            </div>
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="slug" class="form-label">
                                        Slug <span class="text-danger">*</span>
                                    </label>
                                    <input type="text" class="form-control" id="slug" name="slug" 
                                           value="{{ old('slug', $tenant.Slug) }}" required>
                                    <div class="form-text">Used in URLs and database identification</div>
                                    <div class="invalid-feedback" id="slug-error"></div>
                                </div>
                            </div>
                        </div>

                        <div class="mb-3">
                            <label for="description" class="form-label">Description</label>
                            <textarea class="form-control" id="description" name="description" rows="3">{{ old('description', $tenant.Description) }}</textarea>
                            <div class="form-text">Brief description of the tenant's purpose or business</div>
                        </div>

                        <div class="row">
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="domain" class="form-label">Custom Domain</label>
                                    <input type="text" class="form-control" id="domain" name="domain" 
                                           value="{{ old('domain', $tenant.Domain) }}" placeholder="example.com">
                                    <div class="form-text">Optional custom domain for this tenant</div>
                                    <div class="invalid-feedback" id="domain-error"></div>
                                </div>
                            </div>
                            <div class="col-md-6">
                                <div class="mb-3">
                                    <label for="logo" class="form-label">Logo</label>
                                    <input type="file" class="form-control" id="logo" name="logo" accept="image/*">
                                    <div class="form-text">Upload a new logo (JPG, PNG, GIF - max 2MB)</div>
                                </div>
                            </div>
                        </div>

                        <!-- Current Logo Display -->
                        @if(!empty($tenant.Logo))
                            <div class="mb-3">
                                <label class="form-label">Current Logo</label>
                                <div class="d-flex align-items-center">
                                    <img src="{{ $tenant.Logo }}" alt="Current Logo" class="img-thumbnail me-3" style="max-width: 100px;">
                                    <div>
                                        <p class="mb-1">Current logo</p>
                                        <button type="button" class="btn btn-sm btn-outline-danger" onclick="removeLogo()">
                                            <i class="fas fa-trash me-1"></i> Remove Logo
                                        </button>
                                    </div>
                                </div>
                                <input type="hidden" name="remove_logo" id="remove_logo" value="0">
                            </div>
                        @endif

                        <!-- Status -->
                        <div class="mb-3">
                            <div class="form-check form-switch">
                                <input class="form-check-input" type="checkbox" id="is_active" name="is_active" 
                                       value="1" {{ old('is_active', $tenant.IsActive) ? 'checked' : '' }}>
                                <label class="form-check-label" for="is_active">
                                    Active Tenant
                                </label>
                            </div>
                            <div class="form-text">Inactive tenants cannot be accessed by users</div>
                        </div>

                        <!-- Settings Section -->
                        <div class="mb-4">
                            <h6 class="text-primary mb-3">
                                <i class="fas fa-cogs me-2"></i>
                                Tenant Settings
                            </h6>
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="max_users" class="form-label">Maximum Users</label>
                                        <input type="number" class="form-control" id="max_users" name="settings[max_users]" 
                                               value="{{ old('settings.max_users', $tenant.Settings['max_users'] ?? '') }}" 
                                               min="1" placeholder="Unlimited">
                                        <div class="form-text">Leave empty for unlimited users</div>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="storage_limit" class="form-label">Storage Limit (GB)</label>
                                        <input type="number" class="form-control" id="storage_limit" name="settings[storage_limit]" 
                                               value="{{ old('settings.storage_limit', $tenant.Settings['storage_limit'] ?? '') }}" 
                                               min="1" step="0.1" placeholder="Unlimited">
                                        <div class="form-text">Leave empty for unlimited storage</div>
                                    </div>
                                </div>
                            </div>
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="timezone" class="form-label">Default Timezone</label>
                                        <select class="form-select" id="timezone" name="settings[timezone]">
                                            <option value="">Select Timezone</option>
                                            <option value="UTC" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'UTC' ? 'selected' : '' }}>UTC</option>
                                            <option value="America/New_York" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'America/New_York' ? 'selected' : '' }}>Eastern Time</option>
                                            <option value="America/Chicago" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'America/Chicago' ? 'selected' : '' }}>Central Time</option>
                                            <option value="America/Denver" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'America/Denver' ? 'selected' : '' }}>Mountain Time</option>
                                            <option value="America/Los_Angeles" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'America/Los_Angeles' ? 'selected' : '' }}>Pacific Time</option>
                                            <option value="Europe/London" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'Europe/London' ? 'selected' : '' }}>London</option>
                                            <option value="Europe/Paris" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'Europe/Paris' ? 'selected' : '' }}>Paris</option>
                                            <option value="Asia/Tokyo" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'Asia/Tokyo' ? 'selected' : '' }}>Tokyo</option>
                                            <option value="Asia/Shanghai" {{ old('settings.timezone', $tenant.Settings['timezone'] ?? '') == 'Asia/Shanghai' ? 'selected' : '' }}>Shanghai</option>
                                        </select>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="mb-3">
                                        <label for="language" class="form-label">Default Language</label>
                                        <select class="form-select" id="language" name="settings[language]">
                                            <option value="">Select Language</option>
                                            <option value="en" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'en' ? 'selected' : '' }}>English</option>
                                            <option value="es" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'es' ? 'selected' : '' }}>Spanish</option>
                                            <option value="fr" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'fr' ? 'selected' : '' }}>French</option>
                                            <option value="de" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'de' ? 'selected' : '' }}>German</option>
                                            <option value="it" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'it' ? 'selected' : '' }}>Italian</option>
                                            <option value="pt" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'pt' ? 'selected' : '' }}>Portuguese</option>
                                            <option value="ja" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'ja' ? 'selected' : '' }}>Japanese</option>
                                            <option value="zh" {{ old('settings.language', $tenant.Settings['language'] ?? '') == 'zh' ? 'selected' : '' }}>Chinese</option>
                                        </select>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Feature Toggles -->
                        <div class="mb-4">
                            <h6 class="text-primary mb-3">
                                <i class="fas fa-toggle-on me-2"></i>
                                Feature Settings
                            </h6>
                            <div class="row">
                                <div class="col-md-6">
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_api" name="settings[enable_api]" 
                                               value="1" {{ old('settings.enable_api', $tenant.Settings['enable_api'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_api">
                                            Enable API Access
                                        </label>
                                    </div>
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_webhooks" name="settings[enable_webhooks]" 
                                               value="1" {{ old('settings.enable_webhooks', $tenant.Settings['enable_webhooks'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_webhooks">
                                            Enable Webhooks
                                        </label>
                                    </div>
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_notifications" name="settings[enable_notifications]" 
                                               value="1" {{ old('settings.enable_notifications', $tenant.Settings['enable_notifications'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_notifications">
                                            Enable Notifications
                                        </label>
                                    </div>
                                </div>
                                <div class="col-md-6">
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_file_uploads" name="settings[enable_file_uploads]" 
                                               value="1" {{ old('settings.enable_file_uploads', $tenant.Settings['enable_file_uploads'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_file_uploads">
                                            Enable File Uploads
                                        </label>
                                    </div>
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_audit_log" name="settings[enable_audit_log]" 
                                               value="1" {{ old('settings.enable_audit_log', $tenant.Settings['enable_audit_log'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_audit_log">
                                            Enable Audit Logging
                                        </label>
                                    </div>
                                    <div class="form-check mb-2">
                                        <input class="form-check-input" type="checkbox" id="enable_two_factor" name="settings[enable_two_factor]" 
                                               value="1" {{ old('settings.enable_two_factor', $tenant.Settings['enable_two_factor'] ?? false) ? 'checked' : '' }}>
                                        <label class="form-check-label" for="enable_two_factor">
                                            Enable Two-Factor Authentication
                                        </label>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Action Buttons -->
                        <div class="d-flex justify-content-between">
                            <a href="{{ route('admin.tenants.show', $tenant.ID) }}" class="btn btn-secondary">
                                <i class="fas fa-times me-1"></i> Cancel
                            </a>
                            <div class="d-flex gap-2">
                                <button type="button" class="btn btn-outline-primary" onclick="previewChanges()">
                                    <i class="fas fa-eye me-1"></i> Preview Changes
                                </button>
                                <button type="submit" class="btn btn-warning">
                                    <i class="fas fa-save me-1"></i> Update Tenant
                                </button>
                            </div>
                        </div>
                    </form>
                </div>
            </div>
        </div>

        <!-- Sidebar -->
        <div class="col-lg-4">
            <!-- Current Status -->
            <div class="card shadow mb-4">
                <div class="card-header bg-light">
                    <h6 class="m-0 font-weight-bold text-primary">
                        <i class="fas fa-info-circle me-2"></i>
                        Current Status
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <label class="form-label text-muted">Status</label>
                        <div>
                            @if($tenant.IsActive)
                                <span class="badge bg-success fs-6">
                                    <i class="fas fa-check me-1"></i> Active
                                </span>
                            @else
                                <span class="badge bg-danger fs-6">
                                    <i class="fas fa-times me-1"></i> Inactive
                                </span>
                            @endif
                        </div>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Created</label>
                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($tenant.CreatedAt)) }}</p>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Last Updated</label>
                        <p class="mb-0">{{ date('M j, Y g:i A', strtotime($tenant.UpdatedAt)) }}</p>
                    </div>
                    <div class="mb-3">
                        <label class="form-label text-muted">Current Users</label>
                        <p class="mb-0">{{ $tenant.UserCount ?? 0 }} users</p>
                    </div>
                </div>
            </div>

            <!-- Danger Zone -->
            <div class="card shadow border-danger">
                <div class="card-header bg-danger text-white">
                    <h6 class="m-0 font-weight-bold">
                        <i class="fas fa-exclamation-triangle me-2"></i>
                        Danger Zone
                    </h6>
                </div>
                <div class="card-body">
                    <div class="mb-3">
                        <h6 class="text-danger">Suspend Tenant</h6>
                        <p class="text-muted small">Temporarily disable access to this tenant.</p>
                        <button type="button" class="btn btn-outline-warning btn-sm" onclick="suspendTenant()">
                            <i class="fas fa-pause me-1"></i> Suspend
                        </button>
                    </div>
                    <hr>
                    <div>
                        <h6 class="text-danger">Delete Tenant</h6>
                        <p class="text-muted small">Permanently delete this tenant and all associated data.</p>
                        <button type="button" class="btn btn-outline-danger btn-sm" onclick="deleteTenant()">
                            <i class="fas fa-trash me-1"></i> Delete
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.form-check-input:checked {
    background-color: #007bff;
    border-color: #007bff;
}

.card-hover {
    transition: all 0.3s ease;
}

.card-hover:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
}

.is-invalid {
    border-color: #dc3545;
}

.is-valid {
    border-color: #28a745;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    // Auto-generate slug from name
    const nameInput = document.getElementById('name');
    const slugInput = document.getElementById('slug');
    
    nameInput.addEventListener('input', function() {
        if (!slugInput.dataset.manuallyEdited) {
            const slug = this.value
                .toLowerCase()
                .replace(/[^a-z0-9]+/g, '-')
                .replace(/^-+|-+$/g, '');
            slugInput.value = slug;
        }
    });
    
    slugInput.addEventListener('input', function() {
        this.dataset.manuallyEdited = 'true';
    });
    
    // Domain validation
    const domainInput = document.getElementById('domain');
    domainInput.addEventListener('blur', function() {
        validateDomain(this.value);
    });
    
    // Form validation
    const form = document.getElementById('editTenantForm');
    form.addEventListener('submit', function(e) {
        if (!validateForm()) {
            e.preventDefault();
        }
    });
    
    // Logo preview
    const logoInput = document.getElementById('logo');
    logoInput.addEventListener('change', function() {
        previewLogo(this);
    });
});

function validateDomain(domain) {
    const domainInput = document.getElementById('domain');
    const errorDiv = document.getElementById('domain-error');
    
    if (domain && !isValidDomain(domain)) {
        domainInput.classList.add('is-invalid');
        errorDiv.textContent = 'Please enter a valid domain name';
        return false;
    } else {
        domainInput.classList.remove('is-invalid');
        domainInput.classList.add('is-valid');
        errorDiv.textContent = '';
        return true;
    }
}

function isValidDomain(domain) {
    const pattern = /^[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9](?:\.[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9])*$/;
    return pattern.test(domain);
}

function validateForm() {
    let isValid = true;
    
    // Validate required fields
    const requiredFields = ['name', 'slug'];
    requiredFields.forEach(field => {
        const input = document.getElementById(field);
        const errorDiv = document.getElementById(field + '-error');
        
        if (!input.value.trim()) {
            input.classList.add('is-invalid');
            errorDiv.textContent = 'This field is required';
            isValid = false;
        } else {
            input.classList.remove('is-invalid');
            input.classList.add('is-valid');
            errorDiv.textContent = '';
        }
    });
    
    // Validate domain if provided
    const domain = document.getElementById('domain').value;
    if (domain && !validateDomain(domain)) {
        isValid = false;
    }
    
    return isValid;
}

function previewLogo(input) {
    if (input.files && input.files[0]) {
        const reader = new FileReader();
        reader.onload = function(e) {
            // Create preview element if it doesn't exist
            let preview = document.getElementById('logo-preview');
            if (!preview) {
                preview = document.createElement('div');
                preview.id = 'logo-preview';
                preview.className = 'mt-2';
                input.parentNode.appendChild(preview);
            }
            
            preview.innerHTML = `
                <img src="${e.target.result}" alt="Logo Preview" class="img-thumbnail" style="max-width: 100px;">
                <button type="button" class="btn btn-sm btn-outline-danger ms-2" onclick="clearLogoPreview()">
                    <i class="fas fa-times"></i>
                </button>
            `;
        };
        reader.readAsDataURL(input.files[0]);
    }
}

function clearLogoPreview() {
    const preview = document.getElementById('logo-preview');
    const logoInput = document.getElementById('logo');
    
    if (preview) {
        preview.remove();
    }
    logoInput.value = '';
}

function removeLogo() {
    if (confirm('Are you sure you want to remove the current logo?')) {
        document.getElementById('remove_logo').value = '1';
        
        // Hide current logo display
        const logoDisplay = event.target.closest('.mb-3');
        logoDisplay.style.display = 'none';
        
        // Show confirmation
        const confirmation = document.createElement('div');
        confirmation.className = 'alert alert-info';
        confirmation.innerHTML = '<i class="fas fa-info-circle me-2"></i>Logo will be removed when you save the tenant.';
        logoDisplay.parentNode.insertBefore(confirmation, logoDisplay.nextSibling);
    }
}

function previewChanges() {
    const form = document.getElementById('editTenantForm');
    const formData = new FormData(form);
    
    // Create a preview modal or window
    let preview = 'Changes to be saved:\n\n';
    
    for (let [key, value] of formData.entries()) {
        if (key !== '_token' && key !== '_method') {
            preview += `${key}: ${value}\n`;
        }
    }
    
    alert(preview);
}

function suspendTenant() {
    if (confirm('Are you sure you want to suspend this tenant? Users will not be able to access it.')) {
        // Implementation would make API call to suspend tenant
        console.log('Suspending tenant {{ $tenant.ID }}');
    }
}

function deleteTenant() {
    const tenantName = '{{ $tenant.Name }}';
    const userInput = prompt(`This action cannot be undone. To confirm, please type the tenant name: ${tenantName}`);
    
    if (userInput === tenantName) {
        // Create and submit delete form
        const form = document.createElement('form');
        form.method = 'POST';
        form.action = '{{ route("admin.tenants.destroy", $tenant.ID) }}';
        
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
    } else if (userInput !== null) {
        alert('Tenant name does not match. Deletion cancelled.');
    }
}

// Real-time validation feedback
document.querySelectorAll('input, select, textarea').forEach(input => {
    input.addEventListener('blur', function() {
        if (this.hasAttribute('required') && !this.value.trim()) {
            this.classList.add('is-invalid');
        } else if (this.value.trim()) {
            this.classList.remove('is-invalid');
            this.classList.add('is-valid');
        }
    });
});
</script>
@endsection 