-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    email_verified_at TIMESTAMP NULL,
    password VARCHAR(255) NOT NULL,
    remember_token VARCHAR(100) NULL,
    avatar VARCHAR(500) NULL,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    last_login_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_email_verified_at ON users(email_verified_at);
CREATE INDEX IF NOT EXISTS idx_users_last_login_at ON users(last_login_at);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_users_email_active ON users(email, is_active);
CREATE INDEX IF NOT EXISTS idx_users_active_verified ON users(is_active, email_verified_at);

-- Add comments
COMMENT ON TABLE users IS 'System users with authentication and profile information';
COMMENT ON COLUMN users.id IS 'ULID primary key';
COMMENT ON COLUMN users.name IS 'Full name of the user';
COMMENT ON COLUMN users.email IS 'Unique email address for authentication';
COMMENT ON COLUMN users.email_verified_at IS 'Timestamp when email was verified';
COMMENT ON COLUMN users.password IS 'Hashed password';
COMMENT ON COLUMN users.remember_token IS 'Token for remember me functionality';
COMMENT ON COLUMN users.avatar IS 'Profile picture URL';
COMMENT ON COLUMN users.is_active IS 'Whether the user account is active';
COMMENT ON COLUMN users.last_login_at IS 'Timestamp of last successful login';
COMMENT ON COLUMN users.created_at IS 'When the record was created';
COMMENT ON COLUMN users.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN users.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN users.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN users.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN users.deleted_by IS 'Who soft deleted the record (user ID)'; 