-- Create user_tenants junction table
CREATE TABLE IF NOT EXISTS user_tenants (
    user_id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    role VARCHAR(50) DEFAULT 'member' NOT NULL,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26),
    PRIMARY KEY (user_id, tenant_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_user_tenants_user_id ON user_tenants(user_id);
CREATE INDEX IF NOT EXISTS idx_user_tenants_tenant_id ON user_tenants(tenant_id);
CREATE INDEX IF NOT EXISTS idx_user_tenants_role ON user_tenants(role);
CREATE INDEX IF NOT EXISTS idx_user_tenants_is_active ON user_tenants(is_active);
CREATE INDEX IF NOT EXISTS idx_user_tenants_joined_at ON user_tenants(joined_at);
CREATE INDEX IF NOT EXISTS idx_user_tenants_created_at ON user_tenants(created_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_user_tenants_user_active ON user_tenants(user_id, is_active);
CREATE INDEX IF NOT EXISTS idx_user_tenants_tenant_active ON user_tenants(tenant_id, is_active);
CREATE INDEX IF NOT EXISTS idx_user_tenants_user_role ON user_tenants(user_id, role);
CREATE INDEX IF NOT EXISTS idx_user_tenants_tenant_role ON user_tenants(tenant_id, role);

-- Add comments
COMMENT ON TABLE user_tenants IS 'Many-to-many relationship between users and tenants';
COMMENT ON COLUMN user_tenants.user_id IS 'Foreign key to users table';
COMMENT ON COLUMN user_tenants.tenant_id IS 'Foreign key to tenants table';
COMMENT ON COLUMN user_tenants.role IS 'User role within the tenant (owner, admin, member, viewer)';
COMMENT ON COLUMN user_tenants.is_active IS 'Whether the user is active in this tenant';
COMMENT ON COLUMN user_tenants.joined_at IS 'When the user joined the tenant'; 