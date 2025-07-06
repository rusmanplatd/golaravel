-- Create OAuth clients table
-- This table stores OAuth2 client applications
CREATE TABLE oauth_clients (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NULL,
    name VARCHAR(255) NOT NULL,
    secret VARCHAR(100) NULL,
    provider VARCHAR(255) NULL,
    redirect_uri TEXT NULL,
    personal_access_client BOOLEAN NOT NULL DEFAULT FALSE,
    password_client BOOLEAN NOT NULL DEFAULT FALSE,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX idx_oauth_clients_user_id ON oauth_clients(user_id);
CREATE INDEX idx_oauth_clients_personal_access_client ON oauth_clients(personal_access_client);
CREATE INDEX idx_oauth_clients_password_client ON oauth_clients(password_client);
CREATE INDEX idx_oauth_clients_revoked ON oauth_clients(revoked);
CREATE INDEX idx_oauth_clients_deleted_at ON oauth_clients(deleted_at);

-- Add foreign key constraints
ALTER TABLE oauth_clients ADD CONSTRAINT fk_oauth_clients_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE oauth_clients ADD CONSTRAINT fk_oauth_clients_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_clients ADD CONSTRAINT fk_oauth_clients_updated_by 
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_clients ADD CONSTRAINT fk_oauth_clients_deleted_by 
    FOREIGN KEY (deleted_by) REFERENCES users(id) ON DELETE SET NULL; 