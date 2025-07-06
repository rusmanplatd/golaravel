-- Create user_roles junction table
CREATE TABLE IF NOT EXISTS user_roles (
    user_id CHAR(26) NOT NULL,
    role_id CHAR(26) NOT NULL,
    team_id CHAR(26) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (team_id) REFERENCES tenants(id) ON DELETE CASCADE
);

-- Create unique constraint to prevent duplicate user-role assignments
-- This handles both cases: with team_id and without team_id (NULL)
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_unique ON user_roles(user_id, role_id, team_id);

-- Alternative approach: separate unique constraints for NULL and non-NULL team_id
-- CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_unique_with_team ON user_roles(user_id, role_id, team_id) WHERE team_id IS NOT NULL;
-- CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_unique_without_team ON user_roles(user_id, role_id) WHERE team_id IS NULL;

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_team_id ON user_roles(team_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_created_at ON user_roles(created_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_user_roles_user_team ON user_roles(user_id, team_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role_team ON user_roles(role_id, team_id);

-- Add comments
COMMENT ON TABLE user_roles IS 'Many-to-many relationship between users and roles with optional tenant scoping';
COMMENT ON COLUMN user_roles.user_id IS 'Foreign key to users table';
COMMENT ON COLUMN user_roles.role_id IS 'Foreign key to roles table';
COMMENT ON COLUMN user_roles.team_id IS 'Optional foreign key to tenants table for tenant-scoped roles';
COMMENT ON COLUMN user_roles.created_at IS 'When the relationship was created';
COMMENT ON COLUMN user_roles.updated_at IS 'When the relationship was last updated'; 