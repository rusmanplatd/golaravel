-- Create OAuth authorization codes table
-- This table stores OAuth2 authorization codes
CREATE TABLE oauth_auth_codes (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    client_id CHAR(26) NOT NULL,
    scopes TEXT NULL,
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
CREATE INDEX idx_oauth_auth_codes_user_id ON oauth_auth_codes(user_id);
CREATE INDEX idx_oauth_auth_codes_client_id ON oauth_auth_codes(client_id);
CREATE INDEX idx_oauth_auth_codes_revoked ON oauth_auth_codes(revoked);
CREATE INDEX idx_oauth_auth_codes_expires_at ON oauth_auth_codes(expires_at);
CREATE INDEX idx_oauth_auth_codes_deleted_at ON oauth_auth_codes(deleted_at);

-- Add foreign key constraints
ALTER TABLE oauth_auth_codes ADD CONSTRAINT fk_oauth_auth_codes_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE oauth_auth_codes ADD CONSTRAINT fk_oauth_auth_codes_client_id 
    FOREIGN KEY (client_id) REFERENCES oauth_clients(id) ON DELETE CASCADE;
ALTER TABLE oauth_auth_codes ADD CONSTRAINT fk_oauth_auth_codes_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_auth_codes ADD CONSTRAINT fk_oauth_auth_codes_updated_by 
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_auth_codes ADD CONSTRAINT fk_oauth_auth_codes_deleted_by 
    FOREIGN KEY (deleted_by) REFERENCES users(id) ON DELETE SET NULL; 