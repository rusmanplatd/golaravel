-- Add LiveKit integration fields to meetings table
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS type VARCHAR(20) DEFAULT 'standard';
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS livekit_room VARCHAR(255);
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS livekit_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS recording_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS recording_url VARCHAR(255);
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS recording_started TIMESTAMP;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS recording_ended TIMESTAMP;

-- Add index for livekit_room
CREATE INDEX IF NOT EXISTS idx_meetings_livekit_room ON meetings(livekit_room);
CREATE INDEX IF NOT EXISTS idx_meetings_type ON meetings(type);

-- Add LiveKit permissions to meeting_participants
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS can_publish BOOLEAN DEFAULT TRUE;
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS can_subscribe BOOLEAN DEFAULT TRUE;
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS can_publish_data BOOLEAN DEFAULT TRUE;
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS joined_at TIMESTAMP;
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS left_at TIMESTAMP;
ALTER TABLE meeting_participants ADD COLUMN IF NOT EXISTS notes TEXT; 