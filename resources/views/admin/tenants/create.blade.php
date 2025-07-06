@extends('layouts.app')

@section('title', 'Create Tenant')

@section('content')
<div class="container-fluid">
    <!-- Header -->
    <div class="d-flex justify-content-between align-items-center mb-4">
        <div>
            <h1 class="h2 text-dark fw-bold">
                <i class="fas fa-plus text-primary me-2"></i>
                Create New Tenant
            </h1>
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb">
                    <li class="breadcrumb-item"><a href="{{ route('admin.dashboard') }}">Admin</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('admin.tenants.index') }}">Tenants</a></li>
                    <li class="breadcrumb-item active">Create</li>
                </ol>
            </nav>
        </div>
        <div class="d-flex gap-2">
            <a href="{{ route('admin.tenants.index') }}" class="btn btn-outline-secondary">
                <i class="fas fa-arrow-left me-1"></i> Back to Tenants
            </a>
        </div>
    </div>

    <div class="row justify-content-center">
        <div class="col-lg-8">
            <div class="card shadow">
                <div class="card-header bg-white py-3">
                    <h6 class="m-0 font-weight-bold text-primary">Tenant Information</h6>
                </div>
                <div class="card-body">
                    <form method="POST" action="{{ route('admin.tenants.store') }}" id="createTenantForm" enctype="multipart/form-data">
                        @csrf

                        <!-- Basic Information -->
                        <div class="row mb-4">
                            <div class="col-12">
                                <h6 class="text-primary mb-3">
                                    <i class="fas fa-info-circle me-2"></i>Basic Information
                                </h6>
                            </div>
                            
                            <div class="col-md-6 mb-3">
                                <label for="name" class="form-label">
                                    Tenant Name <span class="text-danger">*</span>
                                </label>
                                <input type="text" class="form-control" id="name" name="name" 
                                       value="{{ old('name') }}" required>
                                <div class="form-text">The display name for this tenant</div>
                                @error('name')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-md-6 mb-3">
                                <label for="slug" class="form-label">
                                    Slug <span class="text-danger">*</span>
                                </label>
                                <div class="input-group">
                                    <span class="input-group-text">
                                        <i class="fas fa-link"></i>
                                    </span>
                                    <input type="text" class="form-control" id="slug" name="slug" 
                                           value="{{ old('slug') }}" required>
                                </div>
                                <div class="form-text">URL-friendly identifier (auto-generated from name)</div>
                                <div id="slugPreview" class="small text-muted mt-1"></div>
                                @error('slug')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-12 mb-3">
                                <label for="description" class="form-label">Description</label>
                                <textarea class="form-control" id="description" name="description" 
                                          rows="3" placeholder="Brief description of this tenant...">{{ old('description') }}</textarea>
                                <div class="form-text">Optional description for this tenant</div>
                                @error('description')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>
                        </div>

                        <!-- Domain Configuration -->
                        <div class="row mb-4">
                            <div class="col-12">
                                <h6 class="text-primary mb-3">
                                    <i class="fas fa-globe me-2"></i>Domain Configuration
                                </h6>
                            </div>

                            <div class="col-md-8 mb-3">
                                <label for="domain" class="form-label">Custom Domain</label>
                                <div class="input-group">
                                    <span class="input-group-text">
                                        <i class="fas fa-globe"></i>
                                    </span>
                                    <input type="text" class="form-control" id="domain" name="domain" 
                                           value="{{ old('domain') }}" placeholder="example.com">
                                </div>
                                <div class="form-text">
                                    Optional custom domain for this tenant. Leave empty to use subdomain.
                                </div>
                                @error('domain')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-md-4 mb-3">
                                <label for="is_active" class="form-label">Status</label>
                                <select class="form-select" id="is_active" name="is_active">
                                    <option value="1" {{ old('is_active', '1') == '1' ? 'selected' : '' }}>Active</option>
                                    <option value="0" {{ old('is_active') == '0' ? 'selected' : '' }}>Inactive</option>
                                </select>
                                <div class="form-text">Tenant activation status</div>
                            </div>

                            <div class="col-12">
                                <div class="alert alert-info">
                                    <i class="fas fa-info-circle me-2"></i>
                                    <strong>Domain Setup:</strong> 
                                    If you specify a custom domain, make sure to configure DNS records to point to your server. 
                                    Without a custom domain, the tenant will be accessible via subdomain: 
                                    <code id="subdomainPreview">slug.{{ request()->getHost() }}</code>
                                </div>
                            </div>
                        </div>

                        <!-- Tenant Settings -->
                        <div class="row mb-4">
                            <div class="col-12">
                                <h6 class="text-primary mb-3">
                                    <i class="fas fa-cogs me-2"></i>Tenant Settings
                                </h6>
                            </div>

                            <div class="col-md-6 mb-3">
                                <label for="logo" class="form-label">Logo</label>
                                <input type="file" class="form-control" id="logo" name="logo" 
                                       accept="image/*">
                                <div class="form-text">Upload tenant logo (optional)</div>
                                @error('logo')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-md-6 mb-3">
                                <label for="expires_at" class="form-label">Expiration Date</label>
                                <input type="date" class="form-control" id="expires_at" name="expires_at" 
                                       value="{{ old('expires_at') }}">
                                <div class="form-text">Optional expiration date for this tenant</div>
                                @error('expires_at')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-12">
                                <div class="row">
                                    <div class="col-md-6">
                                        <div class="form-check">
                                            <input class="form-check-input" type="checkbox" id="allow_custom_domains" 
                                                   name="settings[allow_custom_domains]" value="1"
                                                   {{ old('settings.allow_custom_domains') ? 'checked' : '' }}>
                                            <label class="form-check-label" for="allow_custom_domains">
                                                Allow Custom Domains
                                            </label>
                                        </div>
                                    </div>
                                    <div class="col-md-6">
                                        <div class="form-check">
                                            <input class="form-check-input" type="checkbox" id="allow_user_registration" 
                                                   name="settings[allow_user_registration]" value="1"
                                                   {{ old('settings.allow_user_registration', '1') ? 'checked' : '' }}>
                                            <label class="form-check-label" for="allow_user_registration">
                                                Allow User Registration
                                            </label>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Initial Owner -->
                        <div class="row mb-4">
                            <div class="col-12">
                                <h6 class="text-primary mb-3">
                                    <i class="fas fa-user-crown me-2"></i>Initial Owner (Optional)
                                </h6>
                            </div>

                            <div class="col-md-6 mb-3">
                                <label for="owner_name" class="form-label">Owner Name</label>
                                <input type="text" class="form-control" id="owner_name" name="owner_name" 
                                       value="{{ old('owner_name') }}" placeholder="John Doe">
                                <div class="form-text">Name of the initial tenant owner</div>
                                @error('owner_name')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-md-6 mb-3">
                                <label for="owner_email" class="form-label">Owner Email</label>
                                <input type="email" class="form-control" id="owner_email" name="owner_email" 
                                       value="{{ old('owner_email') }}" placeholder="john@example.com">
                                <div class="form-text">Email of the initial tenant owner</div>
                                @error('owner_email')
                                    <div class="text-danger small">{{ $message }}</div>
                                @enderror
                            </div>

                            <div class="col-12">
                                <div class="alert alert-warning">
                                    <i class="fas fa-exclamation-triangle me-2"></i>
                                    <strong>Owner Setup:</strong> 
                                    If you specify owner details, a new user account will be created (if it doesn't exist) 
                                    and automatically assigned as the tenant owner. Leave empty to assign ownership later.
                                </div>
                            </div>
                        </div>

                        <!-- Preview -->
                        <div class="row mb-4">
                            <div class="col-12">
                                <h6 class="text-primary mb-3">
                                    <i class="fas fa-eye me-2"></i>Preview
                                </h6>
                                <div class="card bg-light">
                                    <div class="card-body">
                                        <div class="row">
                                            <div class="col-md-6">
                                                <h6>Tenant Information</h6>
                                                <ul class="list-unstyled">
                                                    <li><strong>Name:</strong> <span id="previewName">—</span></li>
                                                    <li><strong>Slug:</strong> <span id="previewSlug">—</span></li>
                                                    <li><strong>Status:</strong> <span id="previewStatus">Active</span></li>
                                                </ul>
                                            </div>
                                            <div class="col-md-6">
                                                <h6>Access URLs</h6>
                                                <ul class="list-unstyled">
                                                    <li><strong>Subdomain:</strong> <span id="previewSubdomain">—</span></li>
                                                    <li><strong>Custom Domain:</strong> <span id="previewDomain">—</span></li>
                                                </ul>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Form Actions -->
                        <div class="row">
                            <div class="col-12">
                                <div class="d-flex justify-content-between">
                                    <a href="{{ route('admin.tenants.index') }}" class="btn btn-outline-secondary">
                                        <i class="fas fa-times me-1"></i> Cancel
                                    </a>
                                    <div class="d-flex gap-2">
                                        <button type="button" class="btn btn-outline-primary" onclick="previewTenant()">
                                            <i class="fas fa-eye me-1"></i> Preview
                                        </button>
                                        <button type="submit" class="btn btn-primary" id="submitBtn">
                                            <i class="fas fa-save me-1"></i> Create Tenant
                                        </button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
</div>

<style>
.border-left-primary {
    border-left: 0.25rem solid #4e73df !important;
}

.form-control:focus {
    border-color: #4e73df;
    box-shadow: 0 0 0 0.2rem rgba(78, 115, 223, 0.25);
}

.btn-primary {
    background-color: #4e73df;
    border-color: #4e73df;
}

.btn-primary:hover {
    background-color: #2e59d9;
    border-color: #2e59d9;
}

.text-primary {
    color: #4e73df !important;
}

.alert-info {
    background-color: #d1ecf1;
    border-color: #bee5eb;
    color: #0c5460;
}

.alert-warning {
    background-color: #fff3cd;
    border-color: #ffeaa7;
    color: #856404;
}

.card {
    transition: all 0.3s ease;
}

.form-control, .form-select {
    transition: all 0.3s ease;
}

.form-control:focus, .form-select:focus {
    transform: translateY(-1px);
}

.btn {
    transition: all 0.3s ease;
}

.btn:hover {
    transform: translateY(-1px);
}

#slugPreview {
    opacity: 0;
    transition: opacity 0.3s ease;
}

#slugPreview.show {
    opacity: 1;
}
</style>
@endsection

@section('scripts')
<script>
document.addEventListener('DOMContentLoaded', function() {
    const nameInput = document.getElementById('name');
    const slugInput = document.getElementById('slug');
    const domainInput = document.getElementById('domain');
    const isActiveSelect = document.getElementById('is_active');
    const form = document.getElementById('createTenantForm');
    const submitBtn = document.getElementById('submitBtn');

    // Auto-generate slug from name
    nameInput.addEventListener('input', function() {
        const name = this.value;
        const slug = name.toLowerCase()
            .replace(/[^a-z0-9]+/g, '-')
            .replace(/^-+|-+$/g, '');
        
        slugInput.value = slug;
        updatePreview();
        updateSlugPreview();
    });

    // Update preview when slug changes
    slugInput.addEventListener('input', function() {
        updatePreview();
        updateSlugPreview();
    });

    // Update preview when domain changes
    domainInput.addEventListener('input', updatePreview);
    isActiveSelect.addEventListener('change', updatePreview);

    function updateSlugPreview() {
        const slug = slugInput.value;
        const slugPreview = document.getElementById('slugPreview');
        
        if (slug) {
            slugPreview.textContent = `URL: ${slug}.{{ request()->getHost() }}`;
            slugPreview.classList.add('show');
        } else {
            slugPreview.classList.remove('show');
        }
    }

    function updatePreview() {
        const name = nameInput.value || '—';
        const slug = slugInput.value || '—';
        const domain = domainInput.value || '—';
        const isActive = isActiveSelect.value === '1' ? 'Active' : 'Inactive';

        document.getElementById('previewName').textContent = name;
        document.getElementById('previewSlug').textContent = slug;
        document.getElementById('previewStatus').textContent = isActive;
        document.getElementById('previewDomain').textContent = domain;
        
        const subdomainText = slug !== '—' ? `${slug}.{{ request()->getHost() }}` : '—';
        document.getElementById('previewSubdomain').textContent = subdomainText;
        document.getElementById('subdomainPreview').textContent = subdomainText;
    }

    // Form validation
    form.addEventListener('submit', function(e) {
        const name = nameInput.value.trim();
        const slug = slugInput.value.trim();

        if (!name || !slug) {
            e.preventDefault();
            alert('Please fill in all required fields.');
            return;
        }

        // Validate slug format
        const slugRegex = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
        if (!slugRegex.test(slug)) {
            e.preventDefault();
            alert('Slug must contain only lowercase letters, numbers, and hyphens.');
            return;
        }

        // Show loading state
        submitBtn.disabled = true;
        submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Creating...';
    });

    // Logo preview
    const logoInput = document.getElementById('logo');
    logoInput.addEventListener('change', function(e) {
        const file = e.target.files[0];
        if (file) {
            const reader = new FileReader();
            reader.onload = function(e) {
                // You could add logo preview here
                console.log('Logo selected:', file.name);
            };
            reader.readAsDataURL(file);
        }
    });

    // Initialize preview
    updatePreview();
});

function previewTenant() {
    const name = document.getElementById('name').value;
    const slug = document.getElementById('slug').value;
    const domain = document.getElementById('domain').value;
    
    if (!name || !slug) {
        alert('Please fill in the tenant name and slug first.');
        return;
    }

    // Show preview modal or expand preview section
    const previewSection = document.querySelector('.card.bg-light');
    previewSection.scrollIntoView({ behavior: 'smooth' });
    
    // Add highlight effect
    previewSection.style.boxShadow = '0 0 20px rgba(78, 115, 223, 0.3)';
    setTimeout(() => {
        previewSection.style.boxShadow = '';
    }, 2000);
}

// Validate domain format
document.getElementById('domain').addEventListener('input', function() {
    const domain = this.value;
    const domainRegex = /^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i;
    
    if (domain && !domainRegex.test(domain)) {
        this.setCustomValidity('Please enter a valid domain name');
    } else {
        this.setCustomValidity('');
    }
});

// Validate slug format
document.getElementById('slug').addEventListener('input', function() {
    const slug = this.value;
    const slugRegex = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
    
    if (slug && !slugRegex.test(slug)) {
        this.setCustomValidity('Slug must contain only lowercase letters, numbers, and hyphens');
    } else {
        this.setCustomValidity('');
    }
});
</script>
@endsection 