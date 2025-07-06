-- Create activity_logs table for audit trail
CREATE TABLE IF NOT EXISTS activity_logs (
    id CHAR(26) PRIMARY KEY,
    log_name VARCHAR(255) NULL,
    description TEXT NOT NULL,
    subject_type VARCHAR(255) NULL,
    subject_id CHAR(26) NULL,
    causer_type VARCHAR(255) NULL,
    causer_id CHAR(26) NULL,
    properties JSONB NULL,
    event VARCHAR(255) NULL,
    batch_id CHAR(26) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_activity_logs_log_name ON activity_logs(log_name);
CREATE INDEX IF NOT EXISTS idx_activity_logs_subject_type ON activity_logs(subject_type);
CREATE INDEX IF NOT EXISTS idx_activity_logs_subject_id ON activity_logs(subject_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_causer_type ON activity_logs(causer_type);
CREATE INDEX IF NOT EXISTS idx_activity_logs_causer_id ON activity_logs(causer_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_event ON activity_logs(event);
CREATE INDEX IF NOT EXISTS idx_activity_logs_batch_id ON activity_logs(batch_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at ON activity_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_activity_logs_deleted_at ON activity_logs(deleted_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_activity_logs_subject ON activity_logs(subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_causer ON activity_logs(causer_type, causer_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_log_event ON activity_logs(log_name, event);
CREATE INDEX IF NOT EXISTS idx_activity_logs_causer_created ON activity_logs(causer_id, created_at);

-- Add foreign key constraints where applicable
ALTER TABLE activity_logs ADD CONSTRAINT fk_activity_logs_causer_user
    FOREIGN KEY (causer_id) REFERENCES users(id) ON DELETE SET NULL;

-- Add comments
COMMENT ON TABLE activity_logs IS 'Activity log for audit trail and system monitoring';
COMMENT ON COLUMN activity_logs.id IS 'ULID primary key';
COMMENT ON COLUMN activity_logs.log_name IS 'Name of the log channel';
COMMENT ON COLUMN activity_logs.description IS 'Human-readable description of the activity';
COMMENT ON COLUMN activity_logs.subject_type IS 'Type of the subject (model class name)';
COMMENT ON COLUMN activity_logs.subject_id IS 'ID of the subject record';
COMMENT ON COLUMN activity_logs.causer_type IS 'Type of the causer (usually User)';
COMMENT ON COLUMN activity_logs.causer_id IS 'ID of the user who caused the activity';
COMMENT ON COLUMN activity_logs.properties IS 'Additional properties as JSON';
COMMENT ON COLUMN activity_logs.event IS 'Type of event (created, updated, deleted, etc.)';
COMMENT ON COLUMN activity_logs.batch_id IS 'Batch ID for grouping related activities';
COMMENT ON COLUMN activity_logs.created_at IS 'When the record was created';
COMMENT ON COLUMN activity_logs.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN activity_logs.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN activity_logs.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN activity_logs.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN activity_logs.deleted_by IS 'Who soft deleted the record (user ID)'; 