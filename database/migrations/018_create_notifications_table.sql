-- +goose Up
-- +goose StatementBegin
CREATE TABLE notifications (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'info',
    status VARCHAR(20) NOT NULL DEFAULT 'unread',
    data JSONB,
    channel VARCHAR(100),
    action_url VARCHAR(500),
    action_text VARCHAR(100),
    icon_url VARCHAR(500),
    priority INTEGER DEFAULT 0,
    expires_at TIMESTAMP,
    read_at TIMESTAMP,
    archived_at TIMESTAMP,
    related_type VARCHAR(100),
    related_id CHAR(26),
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

-- Create indexes
CREATE INDEX idx_notifications_user_id ON notifications (user_id);
CREATE INDEX idx_notifications_status ON notifications (status);
CREATE INDEX idx_notifications_type ON notifications (type);
CREATE INDEX idx_notifications_channel ON notifications (channel);
CREATE INDEX idx_notifications_created_at ON notifications (created_at);
CREATE INDEX idx_notifications_priority ON notifications (priority);
CREATE INDEX idx_notifications_expires_at ON notifications (expires_at);
CREATE INDEX idx_notifications_related ON notifications (related_type, related_id);
CREATE INDEX idx_notifications_deleted_at ON notifications (deleted_at);

-- Composite indexes for common queries
CREATE INDEX idx_notifications_user_status ON notifications (user_id, status);
CREATE INDEX idx_notifications_user_channel ON notifications (user_id, channel);
CREATE INDEX idx_notifications_user_created ON notifications (user_id, created_at DESC);

-- Check constraints
ALTER TABLE notifications ADD CONSTRAINT chk_notifications_type 
    CHECK (type IN ('info', 'success', 'warning', 'error', 'system'));

ALTER TABLE notifications ADD CONSTRAINT chk_notifications_status 
    CHECK (status IN ('unread', 'read', 'archived'));

ALTER TABLE notifications ADD CONSTRAINT chk_notifications_priority 
    CHECK (priority >= 0 AND priority <= 10);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notifications;
-- +goose StatementEnd 