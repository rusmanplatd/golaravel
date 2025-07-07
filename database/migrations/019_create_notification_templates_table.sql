-- +goose Up
-- +goose StatementBegin
CREATE TABLE notification_templates (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'info',
    channel VARCHAR(100),
    action_url VARCHAR(500),
    action_text VARCHAR(100),
    icon_url VARCHAR(500),
    priority INTEGER DEFAULT 0,
    variables JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26),
    
    -- Foreign key constraints
    FOREIGN KEY (created_by) REFERENCES users(id),
    FOREIGN KEY (updated_by) REFERENCES users(id),
    FOREIGN KEY (deleted_by) REFERENCES users(id)
);

-- Create indexes
CREATE INDEX idx_notification_templates_name ON notification_templates (name);
CREATE INDEX idx_notification_templates_type ON notification_templates (type);
CREATE INDEX idx_notification_templates_channel ON notification_templates (channel);
CREATE INDEX idx_notification_templates_is_active ON notification_templates (is_active);
CREATE INDEX idx_notification_templates_deleted_at ON notification_templates (deleted_at);

-- Check constraints
ALTER TABLE notification_templates ADD CONSTRAINT chk_notification_templates_type 
    CHECK (type IN ('info', 'success', 'warning', 'error', 'system'));

ALTER TABLE notification_templates ADD CONSTRAINT chk_notification_templates_priority 
    CHECK (priority >= 0 AND priority <= 10);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notification_templates;
-- +goose StatementEnd 