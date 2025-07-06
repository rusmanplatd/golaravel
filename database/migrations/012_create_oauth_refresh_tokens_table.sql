-- Create OAuth refresh tokens table
-- This table stores OAuth2 refresh tokens
CREATE TABLE oauth_refresh_tokens (
    id CHAR(26) PRIMARY KEY,
    access_token_id CHAR(26) NOT NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX idx_oauth_refresh_tokens_access_token_id ON oauth_refresh_tokens(access_token_id);
CREATE INDEX idx_oauth_refresh_tokens_revoked ON oauth_refresh_tokens(revoked);
CREATE INDEX idx_oauth_refresh_tokens_expires_at ON oauth_refresh_tokens(expires_at);
CREATE INDEX idx_oauth_refresh_tokens_deleted_at ON oauth_refresh_tokens(deleted_at);

-- Add foreign key constraints
ALTER TABLE oauth_refresh_tokens ADD CONSTRAINT fk_oauth_refresh_tokens_access_token_id 
    FOREIGN KEY (access_token_id) REFERENCES oauth_access_tokens(id) ON DELETE CASCADE;
ALTER TABLE oauth_refresh_tokens ADD CONSTRAINT fk_oauth_refresh_tokens_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_refresh_tokens ADD CONSTRAINT fk_oauth_refresh_tokens_updated_by 
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_refresh_tokens ADD CONSTRAINT fk_oauth_refresh_tokens_deleted_by 
    FOREIGN KEY (deleted_by) REFERENCES users(id) ON DELETE SET NULL; 