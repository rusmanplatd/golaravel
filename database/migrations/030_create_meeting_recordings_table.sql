-- Create meeting recordings table
CREATE TABLE IF NOT EXISTS meeting_recordings (
    id CHAR(26) PRIMARY KEY,
    meeting_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress',
    format VARCHAR(10) DEFAULT 'mp4',
    duration INTEGER DEFAULT 0,
    file_size BIGINT DEFAULT 0,
    storage_path VARCHAR(255) NOT NULL,
    public_url VARCHAR(255),
    download_url VARCHAR(255),
    thumbnail_url VARCHAR(255),
    processing_id VARCHAR(255),
    started_at TIMESTAMP NOT NULL,
    ended_at TIMESTAMP,
    processed_at TIMESTAMP,
    is_public BOOLEAN DEFAULT FALSE,
    require_auth BOOLEAN DEFAULT TRUE,
    access_code VARCHAR(50),
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26),
    CONSTRAINT fk_meeting_recordings_meeting FOREIGN KEY (meeting_id) REFERENCES meetings(id) ON DELETE CASCADE
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_meeting_recordings_meeting_id ON meeting_recordings(meeting_id);
CREATE INDEX IF NOT EXISTS idx_meeting_recordings_status ON meeting_recordings(status);
CREATE INDEX IF NOT EXISTS idx_meeting_recordings_started_at ON meeting_recordings(started_at);
CREATE INDEX IF NOT EXISTS idx_meeting_recordings_ended_at ON meeting_recordings(ended_at);
CREATE INDEX IF NOT EXISTS idx_meeting_recordings_deleted_at ON meeting_recordings(deleted_at);

-- Add comment
COMMENT ON TABLE meeting_recordings IS 'Stores information about meeting recordings'; 