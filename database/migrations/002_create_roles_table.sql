-- Create roles table
CREATE TABLE IF NOT EXISTS roles (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    guard_name VARCHAR(255) DEFAULT 'web' NOT NULL,
    description TEXT,
    parent_id CHAR(26) NULL,
    level INTEGER DEFAULT 0,
    path TEXT DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL,
    
    -- Unique constraint on name and guard
    CONSTRAINT unique_role_guard UNIQUE (name, guard_name)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_roles_name ON roles(name);
CREATE INDEX IF NOT EXISTS idx_roles_guard_name ON roles(guard_name);
CREATE INDEX IF NOT EXISTS idx_roles_parent_id ON roles(parent_id);
CREATE INDEX IF NOT EXISTS idx_roles_level ON roles(level);
CREATE INDEX IF NOT EXISTS idx_roles_path ON roles(path);
CREATE INDEX IF NOT EXISTS idx_roles_created_at ON roles(created_at);
CREATE INDEX IF NOT EXISTS idx_roles_deleted_at ON roles(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_roles_name_guard ON roles(name, guard_name);
CREATE INDEX IF NOT EXISTS idx_roles_guard_level ON roles(guard_name, level);

-- Add foreign key constraint for hierarchy
ALTER TABLE roles ADD CONSTRAINT fk_roles_parent_id 
    FOREIGN KEY (parent_id) REFERENCES roles(id) ON DELETE SET NULL;

-- Add check constraint to prevent circular references
ALTER TABLE roles ADD CONSTRAINT chk_roles_no_self_parent 
    CHECK (parent_id != id);

-- Add comments
COMMENT ON TABLE roles IS 'System roles for authorization and permission management';
COMMENT ON COLUMN roles.id IS 'ULID primary key';
COMMENT ON COLUMN roles.name IS 'Unique name of the role within guard';
COMMENT ON COLUMN roles.guard_name IS 'Guard context (web, api, etc.)';
COMMENT ON COLUMN roles.description IS 'Human-readable description of the role';
COMMENT ON COLUMN roles.parent_id IS 'Parent role ID for hierarchy';
COMMENT ON COLUMN roles.level IS 'Hierarchy level (0 = root, 1 = child, etc.)';
COMMENT ON COLUMN roles.path IS 'Materialized path for efficient hierarchy queries';
COMMENT ON COLUMN roles.created_at IS 'When the record was created';
COMMENT ON COLUMN roles.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN roles.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN roles.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN roles.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN roles.deleted_by IS 'Who soft deleted the record (user ID)'; 