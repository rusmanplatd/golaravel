-- Create email verification tokens table
CREATE TABLE IF NOT EXISTS email_verification_tokens (
    id CHAR(26) PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP NULL,
    is_used BOOLEAN DEFAULT FALSE,
    user_id CHAR(26) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL,
    
    INDEX idx_email_verification_tokens_email (email),
    INDEX idx_email_verification_tokens_token (token),
    INDEX idx_email_verification_tokens_user_id (user_id),
    INDEX idx_email_verification_tokens_expires_at (expires_at),
    INDEX idx_email_verification_tokens_deleted_at (deleted_at),
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
); 