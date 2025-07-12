-- Create meetings table
CREATE TABLE IF NOT EXISTS meetings (
    id CHAR(26) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    location VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled',
    
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    is_all_day BOOLEAN DEFAULT FALSE,
    time_zone VARCHAR(50) DEFAULT 'UTC',
    
    is_recurring BOOLEAN DEFAULT FALSE,
    recurrence_rule TEXT,
    recurrence_end_date TIMESTAMP,
    
    is_private BOOLEAN DEFAULT FALSE,
    is_online BOOLEAN DEFAULT FALSE,
    meeting_url VARCHAR(255),
    join_code VARCHAR(50),
    
    organizer_id CHAR(26) NOT NULL,
    
    related_type VARCHAR(255),
    related_id CHAR(26),
    
    metadata JSONB,
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for meetings table
CREATE INDEX IF NOT EXISTS idx_meetings_status ON meetings(status);
CREATE INDEX IF NOT EXISTS idx_meetings_start_time ON meetings(start_time);
CREATE INDEX IF NOT EXISTS idx_meetings_end_time ON meetings(end_time);
CREATE INDEX IF NOT EXISTS idx_meetings_is_recurring ON meetings(is_recurring);
CREATE INDEX IF NOT EXISTS idx_meetings_is_online ON meetings(is_online);
CREATE INDEX IF NOT EXISTS idx_meetings_organizer_id ON meetings(organizer_id);
CREATE INDEX IF NOT EXISTS idx_meetings_related_type ON meetings(related_type);
CREATE INDEX IF NOT EXISTS idx_meetings_related_id ON meetings(related_id);
CREATE INDEX IF NOT EXISTS idx_meetings_deleted_at ON meetings(deleted_at);

-- Create meeting_participants table (many-to-many)
CREATE TABLE IF NOT EXISTS meeting_participants (
    meeting_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    role VARCHAR(20) NOT NULL DEFAULT 'attendee',
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    
    PRIMARY KEY (meeting_id, user_id)
);

-- Create indexes for meeting_participants table
CREATE INDEX IF NOT EXISTS idx_meeting_participants_meeting_id ON meeting_participants(meeting_id);
CREATE INDEX IF NOT EXISTS idx_meeting_participants_user_id ON meeting_participants(user_id);
CREATE INDEX IF NOT EXISTS idx_meeting_participants_status ON meeting_participants(status);
CREATE INDEX IF NOT EXISTS idx_meeting_participants_role ON meeting_participants(role);

-- Add foreign key constraints
ALTER TABLE meetings
    ADD CONSTRAINT fk_meetings_organizer
    FOREIGN KEY (organizer_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_participants
    ADD CONSTRAINT fk_meeting_participants_meeting
    FOREIGN KEY (meeting_id)
    REFERENCES meetings(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_participants
    ADD CONSTRAINT fk_meeting_participants_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE; 