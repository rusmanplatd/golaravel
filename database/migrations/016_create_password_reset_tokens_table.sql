-- Create password reset tokens table
CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id CHAR(26) PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP NULL,
    is_used BOOLEAN DEFAULT FALSE,
    user_id CHAR(26) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL,
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_email ON password_reset_tokens(email);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_token ON password_reset_tokens(token);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_user_id ON password_reset_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_expires_at ON password_reset_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_deleted_at ON password_reset_tokens(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_email_used ON password_reset_tokens(email, is_used);
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_token_expires ON password_reset_tokens(token, expires_at);

-- Add comments
COMMENT ON TABLE password_reset_tokens IS 'Password reset tokens for user authentication';
COMMENT ON COLUMN password_reset_tokens.id IS 'ULID primary key';
COMMENT ON COLUMN password_reset_tokens.email IS 'Email address for password reset';
COMMENT ON COLUMN password_reset_tokens.token IS 'Unique reset token';
COMMENT ON COLUMN password_reset_tokens.expires_at IS 'When the token expires';
COMMENT ON COLUMN password_reset_tokens.used_at IS 'When the token was used';
COMMENT ON COLUMN password_reset_tokens.is_used IS 'Whether the token has been used';
COMMENT ON COLUMN password_reset_tokens.user_id IS 'Foreign key to users table';  