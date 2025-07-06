-- Create user_permissions table for direct user permissions
CREATE TABLE IF NOT EXISTS user_permissions (
    user_id CHAR(26) NOT NULL,
    permission_id CHAR(26) NOT NULL,
    team_id CHAR(26) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    FOREIGN KEY (team_id) REFERENCES tenants(id) ON DELETE CASCADE
);

-- Create unique constraint to prevent duplicate user-permission assignments
-- This handles both cases: with team_id and without team_id (NULL)
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_permissions_unique ON user_permissions(user_id, permission_id, team_id);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_user_permissions_user_id ON user_permissions(user_id);
CREATE INDEX IF NOT EXISTS idx_user_permissions_permission_id ON user_permissions(permission_id);
CREATE INDEX IF NOT EXISTS idx_user_permissions_team_id ON user_permissions(team_id);

-- Add comments
COMMENT ON TABLE user_permissions IS 'Direct user permissions with optional tenant scoping';
COMMENT ON COLUMN user_permissions.user_id IS 'Foreign key to users table';
COMMENT ON COLUMN user_permissions.permission_id IS 'Foreign key to permissions table';
COMMENT ON COLUMN user_permissions.team_id IS 'Optional foreign key to tenants table for tenant-scoped permissions'; 