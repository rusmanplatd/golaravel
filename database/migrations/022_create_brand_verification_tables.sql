-- Create client verification table
CREATE TABLE IF NOT EXISTS client_verifications (
    id CHAR(26) PRIMARY KEY,
    client_id CHAR(26) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    level VARCHAR(50) NOT NULL DEFAULT 'basic',
    domain VARCHAR(255) NOT NULL,
    business_name VARCHAR(255),
    business_address TEXT,
    contact_email VARCHAR(255) NOT NULL,
    contact_phone VARCHAR(50),
    website_url VARCHAR(255) NOT NULL,
    privacy_policy_url VARCHAR(255) NOT NULL,
    terms_of_service_url VARCHAR(255) NOT NULL,
    logo_url VARCHAR(255),
    description TEXT NOT NULL,
    categories JSONB,
    requested_scopes JSONB,
    verification_token VARCHAR(255) NOT NULL,
    domain_verified BOOLEAN NOT NULL DEFAULT FALSE,
    submitted_at TIMESTAMP WITH TIME ZONE NOT NULL,
    reviewed_at TIMESTAMP WITH TIME ZONE,
    verified_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    reviewer_id CHAR(26),
    review_notes TEXT,
    rejection_reason TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_client_verifications_client_id FOREIGN KEY (client_id) REFERENCES oauth_clients(id) ON DELETE CASCADE,
    CONSTRAINT fk_client_verifications_reviewer_id FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE SET NULL
);

-- Create indexes for client verification table
CREATE INDEX IF NOT EXISTS idx_client_verifications_client_id ON client_verifications(client_id);
CREATE INDEX IF NOT EXISTS idx_client_verifications_status ON client_verifications(status);
CREATE INDEX IF NOT EXISTS idx_client_verifications_domain ON client_verifications(domain);
CREATE INDEX IF NOT EXISTS idx_client_verifications_submitted_at ON client_verifications(submitted_at);
CREATE INDEX IF NOT EXISTS idx_client_verifications_level ON client_verifications(level);

-- Create verification documents table
CREATE TABLE IF NOT EXISTS verification_documents (
    id CHAR(26) PRIMARY KEY,
    verification_id CHAR(26) NOT NULL,
    document_type VARCHAR(100) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    uploaded_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_verification_documents_verification_id FOREIGN KEY (verification_id) REFERENCES client_verifications(id) ON DELETE CASCADE
);

-- Create indexes for verification documents table
CREATE INDEX IF NOT EXISTS idx_verification_documents_verification_id ON verification_documents(verification_id);
CREATE INDEX IF NOT EXISTS idx_verification_documents_document_type ON verification_documents(document_type);

-- Create verification audit log table
CREATE TABLE IF NOT EXISTS verification_audit_logs (
    id CHAR(26) PRIMARY KEY,
    verification_id CHAR(26) NOT NULL,
    action VARCHAR(100) NOT NULL,
    actor_id CHAR(26),
    actor_type VARCHAR(50) NOT NULL,
    details JSONB DEFAULT '{}',
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_verification_audit_logs_verification_id FOREIGN KEY (verification_id) REFERENCES client_verifications(id) ON DELETE CASCADE,
    CONSTRAINT fk_verification_audit_logs_actor_id FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL
);

-- Create indexes for verification audit log table
CREATE INDEX IF NOT EXISTS idx_verification_audit_logs_verification_id ON verification_audit_logs(verification_id);
CREATE INDEX IF NOT EXISTS idx_verification_audit_logs_action ON verification_audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_verification_audit_logs_actor_id ON verification_audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS idx_verification_audit_logs_created_at ON verification_audit_logs(created_at);

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_client_verifications_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_client_verifications_updated_at
    BEFORE UPDATE ON client_verifications
    FOR EACH ROW
    EXECUTE FUNCTION update_client_verifications_updated_at();

-- Add constraints for verification status
ALTER TABLE client_verifications 
ADD CONSTRAINT check_verification_status 
CHECK (status IN ('pending', 'in_review', 'verified', 'rejected', 'suspended', 'expired'));

-- Add constraints for verification level
ALTER TABLE client_verifications 
ADD CONSTRAINT check_verification_level 
CHECK (level IN ('basic', 'standard', 'enterprise'));

-- Add constraints for actor type
ALTER TABLE verification_audit_logs 
ADD CONSTRAINT check_actor_type 
CHECK (actor_type IN ('user', 'admin', 'system'));

-- Add constraint for domain format (basic validation)
ALTER TABLE client_verifications 
ADD CONSTRAINT check_domain_format 
CHECK (domain ~ '^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$');

-- Add constraint for email format
ALTER TABLE client_verifications 
ADD CONSTRAINT check_contact_email_format 
CHECK (contact_email ~ '^[A-Za-z0-9._%-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,4}$');

-- Add unique constraint for active verifications per client
CREATE UNIQUE INDEX IF NOT EXISTS idx_client_verifications_unique_active 
ON client_verifications(client_id) 
WHERE status IN ('pending', 'in_review');

-- Add comments for documentation
COMMENT ON TABLE client_verifications IS 'OAuth client brand verification records';
COMMENT ON COLUMN client_verifications.status IS 'Verification status: pending, in_review, verified, rejected, suspended, expired';
COMMENT ON COLUMN client_verifications.level IS 'Verification level: basic, standard, enterprise';
COMMENT ON COLUMN client_verifications.domain IS 'Domain to be verified for the OAuth client';
COMMENT ON COLUMN client_verifications.verification_token IS 'Token used for domain verification';
COMMENT ON COLUMN client_verifications.categories IS 'JSON array of application categories';
COMMENT ON COLUMN client_verifications.requested_scopes IS 'JSON array of OAuth scopes requested';
COMMENT ON COLUMN client_verifications.metadata IS 'Additional verification metadata';

COMMENT ON TABLE verification_documents IS 'Documents uploaded for brand verification';
COMMENT ON COLUMN verification_documents.document_type IS 'Type of document: business_license, tax_document, incorporation_certificate, etc.';

COMMENT ON TABLE verification_audit_logs IS 'Audit trail for brand verification process';
COMMENT ON COLUMN verification_audit_logs.action IS 'Action performed: submitted, reviewed, approved, rejected, etc.';
COMMENT ON COLUMN verification_audit_logs.actor_type IS 'Type of actor: user, admin, system'; 