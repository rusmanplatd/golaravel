-- Create device code records table
CREATE TABLE IF NOT EXISTS device_code_records (
    id CHAR(26) PRIMARY KEY,
    device_code VARCHAR(255) UNIQUE NOT NULL,
    user_code VARCHAR(20) UNIQUE NOT NULL,
    client_id CHAR(26) NOT NULL,
    user_id CHAR(26),
    scope TEXT,
    audience VARCHAR(255),
    state VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    last_polled_at TIMESTAMP WITH TIME ZONE,
    poll_count INTEGER NOT NULL DEFAULT 0,
    authorized_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_device_code_records_client_id FOREIGN KEY (client_id) REFERENCES oauth_clients(id) ON DELETE CASCADE,
    CONSTRAINT fk_device_code_records_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

-- Create indexes for device code records table
CREATE INDEX IF NOT EXISTS idx_device_code_records_device_code ON device_code_records(device_code);
CREATE INDEX IF NOT EXISTS idx_device_code_records_user_code ON device_code_records(user_code);
CREATE INDEX IF NOT EXISTS idx_device_code_records_client_id ON device_code_records(client_id);
CREATE INDEX IF NOT EXISTS idx_device_code_records_user_id ON device_code_records(user_id);
CREATE INDEX IF NOT EXISTS idx_device_code_records_status ON device_code_records(status);
CREATE INDEX IF NOT EXISTS idx_device_code_records_expires_at ON device_code_records(expires_at);
CREATE INDEX IF NOT EXISTS idx_device_code_records_created_at ON device_code_records(created_at);

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_device_code_records_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_device_code_records_updated_at
    BEFORE UPDATE ON device_code_records
    FOR EACH ROW
    EXECUTE FUNCTION update_device_code_records_updated_at();

-- Add constraints for device code status
ALTER TABLE device_code_records 
ADD CONSTRAINT check_device_code_status 
CHECK (status IN ('pending', 'authorized', 'expired', 'denied'));

-- Add constraint for user code format (alphanumeric with dash)
ALTER TABLE device_code_records 
ADD CONSTRAINT check_user_code_format 
CHECK (user_code ~ '^[A-Z0-9]{4}-[A-Z0-9]{4}$');

-- Add constraint for device code length
ALTER TABLE device_code_records 
ADD CONSTRAINT check_device_code_length 
CHECK (LENGTH(device_code) >= 32);

-- Add constraint for expires_at must be in the future when created
ALTER TABLE device_code_records 
ADD CONSTRAINT check_expires_at_future 
CHECK (expires_at > created_at);

-- Add constraint for poll_count non-negative
ALTER TABLE device_code_records 
ADD CONSTRAINT check_poll_count_non_negative 
CHECK (poll_count >= 0);

-- Add constraint for authorized_at must be before expires_at if set
ALTER TABLE device_code_records 
ADD CONSTRAINT check_authorized_at_before_expires 
CHECK (authorized_at IS NULL OR authorized_at <= expires_at);

-- Add partial index for active device codes (pending status and not expired)
CREATE INDEX IF NOT EXISTS idx_device_code_records_active 
ON device_code_records(client_id, created_at) 
WHERE status = 'pending' AND expires_at > CURRENT_TIMESTAMP;

-- Add partial index for cleanup (expired codes)
CREATE INDEX IF NOT EXISTS idx_device_code_records_expired 
ON device_code_records(expires_at) 
WHERE expires_at <= CURRENT_TIMESTAMP;

-- Add comments for documentation
COMMENT ON TABLE device_code_records IS 'Device authorization flow records (RFC 8628)';
COMMENT ON COLUMN device_code_records.device_code IS 'Unique device code for polling';
COMMENT ON COLUMN device_code_records.user_code IS 'Human-readable code for user verification';
COMMENT ON COLUMN device_code_records.status IS 'Authorization status: pending, authorized, expired, denied';
COMMENT ON COLUMN device_code_records.scope IS 'Requested OAuth scopes';
COMMENT ON COLUMN device_code_records.audience IS 'Intended audience for the token';
COMMENT ON COLUMN device_code_records.state IS 'Optional state parameter';
COMMENT ON COLUMN device_code_records.expires_at IS 'When the device code expires';
COMMENT ON COLUMN device_code_records.last_polled_at IS 'Last time device polled for token';
COMMENT ON COLUMN device_code_records.poll_count IS 'Number of times device has polled';
COMMENT ON COLUMN device_code_records.authorized_at IS 'When user authorized the device';

-- Create a view for active device codes
CREATE OR REPLACE VIEW active_device_codes AS
SELECT 
    id,
    device_code,
    user_code,
    client_id,
    user_id,
    scope,
    audience,
    state,
    status,
    expires_at,
    last_polled_at,
    poll_count,
    authorized_at,
    created_at,
    updated_at,
    EXTRACT(EPOCH FROM (expires_at - CURRENT_TIMESTAMP)) AS seconds_until_expiry
FROM device_code_records
WHERE status = 'pending' 
  AND expires_at > CURRENT_TIMESTAMP;

COMMENT ON VIEW active_device_codes IS 'View of active (non-expired, pending) device codes';

-- Create a function to cleanup expired device codes
CREATE OR REPLACE FUNCTION cleanup_expired_device_codes()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM device_code_records 
    WHERE expires_at <= CURRENT_TIMESTAMP;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION cleanup_expired_device_codes() IS 'Function to cleanup expired device codes, returns count of deleted records';

-- Create a function to get device code statistics
CREATE OR REPLACE FUNCTION get_device_code_stats()
RETURNS TABLE(
    total_codes BIGINT,
    pending_codes BIGINT,
    authorized_codes BIGINT,
    expired_codes BIGINT,
    denied_codes BIGINT,
    avg_poll_count NUMERIC,
    max_poll_count INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) AS total_codes,
        COUNT(*) FILTER (WHERE status = 'pending') AS pending_codes,
        COUNT(*) FILTER (WHERE status = 'authorized') AS authorized_codes,
        COUNT(*) FILTER (WHERE status = 'expired') AS expired_codes,
        COUNT(*) FILTER (WHERE status = 'denied') AS denied_codes,
        ROUND(AVG(poll_count), 2) AS avg_poll_count,
        MAX(poll_count) AS max_poll_count
    FROM device_code_records;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_device_code_stats() IS 'Function to get comprehensive statistics about device codes'; 