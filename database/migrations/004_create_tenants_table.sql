-- Create tenants table
CREATE TABLE IF NOT EXISTS tenants (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    domain VARCHAR(255) UNIQUE,
    description TEXT,
    logo VARCHAR(500),
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    settings JSONB,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26),
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_tenants_name ON tenants(name);
CREATE INDEX IF NOT EXISTS idx_tenants_slug ON tenants(slug);
CREATE INDEX IF NOT EXISTS idx_tenants_domain ON tenants(domain);
CREATE INDEX IF NOT EXISTS idx_tenants_is_active ON tenants(is_active);
CREATE INDEX IF NOT EXISTS idx_tenants_expires_at ON tenants(expires_at);
CREATE INDEX IF NOT EXISTS idx_tenants_created_at ON tenants(created_at);
CREATE INDEX IF NOT EXISTS idx_tenants_deleted_at ON tenants(deleted_at);

-- Add comments
COMMENT ON TABLE tenants IS 'Multi-tenant organizations/companies';
COMMENT ON COLUMN tenants.id IS 'ULID primary key';
COMMENT ON COLUMN tenants.name IS 'Display name of the tenant';
COMMENT ON COLUMN tenants.slug IS 'URL-friendly identifier';
COMMENT ON COLUMN tenants.domain IS 'Custom domain for the tenant';
COMMENT ON COLUMN tenants.description IS 'Description of the tenant';
COMMENT ON COLUMN tenants.logo IS 'Logo URL for the tenant';
COMMENT ON COLUMN tenants.is_active IS 'Whether the tenant is active';
COMMENT ON COLUMN tenants.settings IS 'JSON settings for the tenant';
COMMENT ON COLUMN tenants.expires_at IS 'Expiration date for the tenant'; 