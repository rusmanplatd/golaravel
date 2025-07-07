-- +goose Up
-- +goose StatementBegin
CREATE TABLE notification_deliveries (
    id CHAR(26) PRIMARY KEY,
    notification_id CHAR(26) NOT NULL,
    channel VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    delivered_at TIMESTAMP,
    failed_at TIMESTAMP,
    error TEXT,
    attempts INTEGER DEFAULT 0,
    max_attempts INTEGER DEFAULT 3,
    next_attempt_at TIMESTAMP,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26),
    
    -- Foreign key constraints
    -- Note: notification_id FK will be added after notifications table is created
    FOREIGN KEY (created_by) REFERENCES users(id),
    FOREIGN KEY (updated_by) REFERENCES users(id),
    FOREIGN KEY (deleted_by) REFERENCES users(id)
);

-- Create indexes
CREATE INDEX idx_notification_deliveries_notification_id ON notification_deliveries (notification_id);
CREATE INDEX idx_notification_deliveries_channel ON notification_deliveries (channel);
CREATE INDEX idx_notification_deliveries_status ON notification_deliveries (status);
CREATE INDEX idx_notification_deliveries_next_attempt_at ON notification_deliveries (next_attempt_at);
CREATE INDEX idx_notification_deliveries_deleted_at ON notification_deliveries (deleted_at);

-- Composite indexes for common queries
CREATE INDEX idx_notification_deliveries_notification_channel ON notification_deliveries (notification_id, channel);
CREATE INDEX idx_notification_deliveries_status_next_attempt ON notification_deliveries (status, next_attempt_at);

-- Note: Foreign key constraint for notification_id will be added in a separate migration
-- to avoid transaction dependency issues

-- Check constraints
ALTER TABLE notification_deliveries ADD CONSTRAINT chk_notification_deliveries_status 
    CHECK (status IN ('pending', 'sent', 'delivered', 'failed', 'cancelled'));

ALTER TABLE notification_deliveries ADD CONSTRAINT chk_notification_deliveries_attempts 
    CHECK (attempts >= 0);

ALTER TABLE notification_deliveries ADD CONSTRAINT chk_notification_deliveries_max_attempts 
    CHECK (max_attempts > 0);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notification_deliveries;
-- +goose StatementEnd 