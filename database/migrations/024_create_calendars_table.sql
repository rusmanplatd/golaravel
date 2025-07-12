-- Create calendars table
CREATE TABLE IF NOT EXISTS calendars (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    color VARCHAR(50) DEFAULT '#3788d8',
    is_default BOOLEAN DEFAULT FALSE,
    is_visible BOOLEAN DEFAULT TRUE,
    
    user_id CHAR(26) NOT NULL,
    
    is_public BOOLEAN DEFAULT FALSE,
    share_url VARCHAR(255),
    
    metadata JSONB,
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for calendars table
CREATE INDEX IF NOT EXISTS idx_calendars_user_id ON calendars(user_id);
CREATE INDEX IF NOT EXISTS idx_calendars_is_default ON calendars(is_default);
CREATE INDEX IF NOT EXISTS idx_calendars_is_public ON calendars(is_public);
CREATE INDEX IF NOT EXISTS idx_calendars_deleted_at ON calendars(deleted_at);

-- Create calendar_events table
CREATE TABLE IF NOT EXISTS calendar_events (
    id CHAR(26) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    location VARCHAR(255),
    type VARCHAR(20) NOT NULL DEFAULT 'personal',
    color VARCHAR(50) DEFAULT '#3788d8',
    
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    is_all_day BOOLEAN DEFAULT FALSE,
    time_zone VARCHAR(50) DEFAULT 'UTC',
    
    is_recurring BOOLEAN DEFAULT FALSE,
    recurrence_rule TEXT,
    recurrence_end_date TIMESTAMP,
    
    is_private BOOLEAN DEFAULT FALSE,
    is_busy BOOLEAN DEFAULT TRUE,
    is_remindable BOOLEAN DEFAULT TRUE,
    reminder_time INTEGER DEFAULT 15,
    
    user_id CHAR(26) NOT NULL,
    calendar_id CHAR(26),
    meeting_id CHAR(26),
    
    metadata JSONB,
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for calendar_events table
CREATE INDEX IF NOT EXISTS idx_calendar_events_type ON calendar_events(type);
CREATE INDEX IF NOT EXISTS idx_calendar_events_start_time ON calendar_events(start_time);
CREATE INDEX IF NOT EXISTS idx_calendar_events_end_time ON calendar_events(end_time);
CREATE INDEX IF NOT EXISTS idx_calendar_events_is_recurring ON calendar_events(is_recurring);
CREATE INDEX IF NOT EXISTS idx_calendar_events_user_id ON calendar_events(user_id);
CREATE INDEX IF NOT EXISTS idx_calendar_events_calendar_id ON calendar_events(calendar_id);
CREATE INDEX IF NOT EXISTS idx_calendar_events_meeting_id ON calendar_events(meeting_id);
CREATE INDEX IF NOT EXISTS idx_calendar_events_deleted_at ON calendar_events(deleted_at);

-- Create calendar_event_attendees table (many-to-many)
CREATE TABLE IF NOT EXISTS calendar_event_attendees (
    event_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    response TEXT,
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    
    PRIMARY KEY (event_id, user_id)
);

-- Create indexes for calendar_event_attendees table
CREATE INDEX IF NOT EXISTS idx_calendar_event_attendees_event_id ON calendar_event_attendees(event_id);
CREATE INDEX IF NOT EXISTS idx_calendar_event_attendees_user_id ON calendar_event_attendees(user_id);
CREATE INDEX IF NOT EXISTS idx_calendar_event_attendees_status ON calendar_event_attendees(status);

-- Create calendar_shares table (many-to-many)
CREATE TABLE IF NOT EXISTS calendar_shares (
    calendar_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    permission VARCHAR(20) NOT NULL DEFAULT 'read',
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by CHAR(26) NOT NULL,
    
    PRIMARY KEY (calendar_id, user_id)
);

-- Create indexes for calendar_shares table
CREATE INDEX IF NOT EXISTS idx_calendar_shares_calendar_id ON calendar_shares(calendar_id);
CREATE INDEX IF NOT EXISTS idx_calendar_shares_user_id ON calendar_shares(user_id);
CREATE INDEX IF NOT EXISTS idx_calendar_shares_permission ON calendar_shares(permission);

-- Add foreign key constraints
ALTER TABLE calendars
    ADD CONSTRAINT fk_calendars_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

ALTER TABLE calendar_events
    ADD CONSTRAINT fk_calendar_events_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

ALTER TABLE calendar_events
    ADD CONSTRAINT fk_calendar_events_calendar
    FOREIGN KEY (calendar_id)
    REFERENCES calendars(id)
    ON DELETE SET NULL;

ALTER TABLE calendar_events
    ADD CONSTRAINT fk_calendar_events_meeting
    FOREIGN KEY (meeting_id)
    REFERENCES meetings(id)
    ON DELETE SET NULL;

ALTER TABLE calendar_event_attendees
    ADD CONSTRAINT fk_calendar_event_attendees_event
    FOREIGN KEY (event_id)
    REFERENCES calendar_events(id)
    ON DELETE CASCADE;

ALTER TABLE calendar_event_attendees
    ADD CONSTRAINT fk_calendar_event_attendees_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

ALTER TABLE calendar_shares
    ADD CONSTRAINT fk_calendar_shares_calendar
    FOREIGN KEY (calendar_id)
    REFERENCES calendars(id)
    ON DELETE CASCADE;

ALTER TABLE calendar_shares
    ADD CONSTRAINT fk_calendar_shares_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE; 