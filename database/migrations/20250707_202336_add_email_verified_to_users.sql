-- add_email_verified_to_users migration
-- Created: 20250707_202336

-- Up migration
-- Add column(s) to users table
ALTER TABLE users ADD COLUMN status VARCHAR(50) DEFAULT 'active' NOT NULL;
ALTER TABLE users ADD COLUMN status_updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- Create index for new column
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- Add comment
COMMENT ON COLUMN users.status IS 'Status of the users record';
COMMENT ON COLUMN users.status_updated_at IS 'When the status was last updated';

-- Down migration
-- Remove column(s) from users table
-- DROP INDEX IF EXISTS idx_users_status;
-- ALTER TABLE users DROP COLUMN status_updated_at;
-- ALTER TABLE users DROP COLUMN status;
