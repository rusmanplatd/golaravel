-- +goose Up
-- +goose StatementBegin
CREATE TABLE notification_preferences (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    channel VARCHAR(100) NOT NULL,
    email_enabled BOOLEAN DEFAULT TRUE,
    push_enabled BOOLEAN DEFAULT TRUE,
    browser_enabled BOOLEAN DEFAULT TRUE,
    slack_enabled BOOLEAN DEFAULT FALSE,
    quiet_hours_start TIME,
    quiet_hours_end TIME,
    timezone VARCHAR(50) DEFAULT 'UTC',
    digest_enabled BOOLEAN DEFAULT FALSE,
    digest_frequency VARCHAR(20) DEFAULT 'daily',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26),
    
    -- Foreign key constraints
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (created_by) REFERENCES users(id),
    FOREIGN KEY (updated_by) REFERENCES users(id),
    FOREIGN KEY (deleted_by) REFERENCES users(id)
);

-- Create unique constraint
ALTER TABLE notification_preferences ADD CONSTRAINT uk_notification_preferences_user_channel UNIQUE (user_id, channel);

-- Create indexes
CREATE INDEX idx_notification_preferences_user_id ON notification_preferences (user_id);
CREATE INDEX idx_notification_preferences_channel ON notification_preferences (channel);
CREATE INDEX idx_notification_preferences_deleted_at ON notification_preferences (deleted_at);

-- Check constraints
ALTER TABLE notification_preferences ADD CONSTRAINT chk_notification_preferences_digest_frequency 
    CHECK (digest_frequency IN ('daily', 'weekly', 'monthly'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notification_preferences;
-- +goose StatementEnd 