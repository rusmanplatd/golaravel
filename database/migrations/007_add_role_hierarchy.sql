-- Migration: Add role hierarchy support
-- File: 007_add_role_hierarchy.sql

-- Add parent_id column to roles table for hierarchy
ALTER TABLE roles ADD COLUMN parent_id CHAR(26) NULL;
ALTER TABLE roles ADD COLUMN level INTEGER DEFAULT 0;
ALTER TABLE roles ADD COLUMN path TEXT DEFAULT '';

-- Add foreign key constraint
ALTER TABLE roles ADD CONSTRAINT fk_roles_parent_id 
    FOREIGN KEY (parent_id) REFERENCES roles(id) ON DELETE SET NULL;

-- Add indexes for better performance
CREATE INDEX idx_roles_parent_id ON roles(parent_id);
CREATE INDEX idx_roles_level ON roles(level);
CREATE INDEX idx_roles_path ON roles(path);

-- Add check constraint to prevent circular references
ALTER TABLE roles ADD CONSTRAINT chk_roles_no_self_parent 
    CHECK (parent_id != id); 