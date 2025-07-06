-- Create email verification tokens table
CREATE TABLE IF NOT EXISTS email_verification_tokens (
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
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_email ON email_verification_tokens(email);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_token ON email_verification_tokens(token);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_user_id ON email_verification_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_expires_at ON email_verification_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_deleted_at ON email_verification_tokens(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_email_used ON email_verification_tokens(email, is_used);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_token_expires ON email_verification_tokens(token, expires_at);

-- Add comments
COMMENT ON TABLE email_verification_tokens IS 'Email verification tokens for user registration';
COMMENT ON COLUMN email_verification_tokens.id IS 'ULID primary key';
COMMENT ON COLUMN email_verification_tokens.email IS 'Email address for verification';
COMMENT ON COLUMN email_verification_tokens.token IS 'Unique verification token';
COMMENT ON COLUMN email_verification_tokens.expires_at IS 'When the token expires';
COMMENT ON COLUMN email_verification_tokens.used_at IS 'When the token was used';
COMMENT ON COLUMN email_verification_tokens.is_used IS 'Whether the token has been used';
COMMENT ON COLUMN email_verification_tokens.user_id IS 'Foreign key to users table'; 