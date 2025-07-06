-- Create OAuth personal access clients table
-- This table stores references to personal access clients
CREATE TABLE oauth_personal_access_clients (
    id CHAR(26) PRIMARY KEY,
    client_id CHAR(26) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE UNIQUE INDEX idx_oauth_personal_access_clients_client_id ON oauth_personal_access_clients(client_id);
CREATE INDEX idx_oauth_personal_access_clients_deleted_at ON oauth_personal_access_clients(deleted_at);

-- Add foreign key constraints
ALTER TABLE oauth_personal_access_clients ADD CONSTRAINT fk_oauth_personal_access_clients_client_id 
    FOREIGN KEY (client_id) REFERENCES oauth_clients(id) ON DELETE CASCADE;
ALTER TABLE oauth_personal_access_clients ADD CONSTRAINT fk_oauth_personal_access_clients_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_personal_access_clients ADD CONSTRAINT fk_oauth_personal_access_clients_updated_by 
    FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE oauth_personal_access_clients ADD CONSTRAINT fk_oauth_personal_access_clients_deleted_by 
    FOREIGN KEY (deleted_by) REFERENCES users(id) ON DELETE SET NULL; 