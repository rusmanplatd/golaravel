-- add_status_to_users migration
-- Created: 20250707_202227

-- Up migration
CREATE TABLE IF NOT EXISTS users (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- Add comments
COMMENT ON TABLE users IS 'add_status_to_users table';
COMMENT ON COLUMN users.id IS 'ULID primary key';
COMMENT ON COLUMN users.name IS 'Name of the users record';
COMMENT ON COLUMN users.description IS 'Description of the users record';
COMMENT ON COLUMN users.is_active IS 'Whether the record is active';
COMMENT ON COLUMN users.created_at IS 'When the record was created';
COMMENT ON COLUMN users.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN users.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN users.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN users.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN users.deleted_by IS 'Who soft deleted the record (user ID)';

-- Down migration
DROP TABLE IF EXISTS users;
