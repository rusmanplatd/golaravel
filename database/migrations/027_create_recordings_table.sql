-- Create recordings table
CREATE TABLE IF NOT EXISTS recordings (
    id CHAR(26) PRIMARY KEY,
    external_id VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    type VARCHAR(20) DEFAULT 'composite',
    title VARCHAR(255) NOT NULL,
    url VARCHAR(255),
    file_size BIGINT DEFAULT 0,
    duration INTEGER DEFAULT 0,
    format VARCHAR(10) DEFAULT 'mp4',
    started_at TIMESTAMP NOT NULL,
    ended_at TIMESTAMP,
    related_type VARCHAR(50),
    related_id CHAR(26),
    livekit_room VARCHAR(255),
    livekit_sid VARCHAR(255),
    has_transcript BOOLEAN DEFAULT FALSE,
    transcript_url VARCHAR(255),
    transcript_status VARCHAR(20) DEFAULT 'pending',
    transcript_job_id VARCHAR(255),
    transcript_format VARCHAR(10) DEFAULT 'txt',
    transcript_locale VARCHAR(10) DEFAULT 'en-US',
    transcript_updated TIMESTAMP,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for recordings table
CREATE INDEX IF NOT EXISTS idx_recordings_external_id ON recordings(external_id);
CREATE INDEX IF NOT EXISTS idx_recordings_status ON recordings(status);
CREATE INDEX IF NOT EXISTS idx_recordings_type ON recordings(type);
CREATE INDEX IF NOT EXISTS idx_recordings_started_at ON recordings(started_at);
CREATE INDEX IF NOT EXISTS idx_recordings_ended_at ON recordings(ended_at);
CREATE INDEX IF NOT EXISTS idx_recordings_related_type ON recordings(related_type);
CREATE INDEX IF NOT EXISTS idx_recordings_related_id ON recordings(related_id);
CREATE INDEX IF NOT EXISTS idx_recordings_livekit_room ON recordings(livekit_room);
CREATE INDEX IF NOT EXISTS idx_recordings_livekit_sid ON recordings(livekit_sid);

-- Create recording_participants table
CREATE TABLE IF NOT EXISTS recording_participants (
    recording_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    identity VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    joined_at TIMESTAMP,
    left_at TIMESTAMP,
    duration INTEGER DEFAULT 0,
    speak_time INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    PRIMARY KEY (recording_id, user_id)
);

-- Create indexes for recording_participants table
CREATE INDEX IF NOT EXISTS idx_recording_participants_recording_id ON recording_participants(recording_id);
CREATE INDEX IF NOT EXISTS idx_recording_participants_user_id ON recording_participants(user_id);

-- Add foreign key constraints
ALTER TABLE recording_participants
    ADD CONSTRAINT fk_recording_participants_recording
    FOREIGN KEY (recording_id)
    REFERENCES recordings(id)
    ON DELETE CASCADE;

ALTER TABLE recording_participants
    ADD CONSTRAINT fk_recording_participants_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE; 