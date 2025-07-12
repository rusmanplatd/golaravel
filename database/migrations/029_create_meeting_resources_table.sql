-- Create meeting resources table
CREATE TABLE IF NOT EXISTS meeting_resources (
    id CHAR(26) PRIMARY KEY,
    meeting_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    type VARCHAR(20) DEFAULT 'document',
    url VARCHAR(255),
    file_id CHAR(26),
    required BOOLEAN DEFAULT FALSE,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for meeting_resources table
CREATE INDEX IF NOT EXISTS idx_meeting_resources_meeting_id ON meeting_resources(meeting_id);
CREATE INDEX IF NOT EXISTS idx_meeting_resources_type ON meeting_resources(type);
CREATE INDEX IF NOT EXISTS idx_meeting_resources_file_id ON meeting_resources(file_id);

-- Add foreign key constraints
ALTER TABLE meeting_resources
    ADD CONSTRAINT fk_meeting_resources_meeting
    FOREIGN KEY (meeting_id)
    REFERENCES meetings(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_resources
    ADD CONSTRAINT fk_meeting_resources_file
    FOREIGN KEY (file_id)
    REFERENCES files(id)
    ON DELETE SET NULL;

-- Add agenda field to meetings table
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS agenda TEXT;

-- Add columns for breakout rooms
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS has_breakout_rooms BOOLEAN DEFAULT FALSE;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS breakout_room_config JSONB; 