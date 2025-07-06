-- Create permissions table
CREATE TABLE IF NOT EXISTS permissions (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    guard_name VARCHAR(255) DEFAULT 'web' NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL,
    
    -- Unique constraint on name and guard
    CONSTRAINT unique_permission_guard UNIQUE (name, guard_name)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_permissions_name ON permissions(name);
CREATE INDEX IF NOT EXISTS idx_permissions_guard_name ON permissions(guard_name);
CREATE INDEX IF NOT EXISTS idx_permissions_created_at ON permissions(created_at);
CREATE INDEX IF NOT EXISTS idx_permissions_deleted_at ON permissions(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_permissions_name_guard ON permissions(name, guard_name);

-- Add comments
COMMENT ON TABLE permissions IS 'System permissions for fine-grained access control';
COMMENT ON COLUMN permissions.id IS 'ULID primary key';
COMMENT ON COLUMN permissions.name IS 'Unique name of the permission within guard';
COMMENT ON COLUMN permissions.guard_name IS 'Guard context (web, api, etc.)';
COMMENT ON COLUMN permissions.description IS 'Human-readable description of the permission';
COMMENT ON COLUMN permissions.created_at IS 'When the record was created';
COMMENT ON COLUMN permissions.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN permissions.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN permissions.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN permissions.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN permissions.deleted_by IS 'Who soft deleted the record (user ID)'; 