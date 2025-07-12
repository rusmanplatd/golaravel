-- Add status field to calendar_events table
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'confirmed';

-- Add online meeting and LiveKit integration fields to calendar_events table
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS is_online BOOLEAN DEFAULT FALSE;
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS meeting_url VARCHAR(255);
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS meeting_join_code VARCHAR(50);
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS livekit_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS livekit_room VARCHAR(255);

-- Add index for is_online and status
CREATE INDEX IF NOT EXISTS idx_calendar_events_is_online ON calendar_events(is_online);
CREATE INDEX IF NOT EXISTS idx_calendar_events_status ON calendar_events(status);

-- Add LiveKit permissions to calendar_event_attendees
ALTER TABLE calendar_event_attendees ADD COLUMN IF NOT EXISTS can_publish BOOLEAN DEFAULT TRUE;
ALTER TABLE calendar_event_attendees ADD COLUMN IF NOT EXISTS can_subscribe BOOLEAN DEFAULT TRUE;
ALTER TABLE calendar_event_attendees ADD COLUMN IF NOT EXISTS can_publish_data BOOLEAN DEFAULT TRUE;
ALTER TABLE calendar_event_attendees ADD COLUMN IF NOT EXISTS joined_at TIMESTAMP;
ALTER TABLE calendar_event_attendees ADD COLUMN IF NOT EXISTS left_at TIMESTAMP; 