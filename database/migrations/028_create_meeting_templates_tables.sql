-- Create meeting templates table
CREATE TABLE IF NOT EXISTS meeting_templates (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(20) DEFAULT 'standard',
    is_default BOOLEAN DEFAULT FALSE,
    duration INTEGER DEFAULT 60,
    location VARCHAR(255),
    meeting_type VARCHAR(20) DEFAULT 'standard',
    is_online BOOLEAN DEFAULT TRUE,
    is_private BOOLEAN DEFAULT FALSE,
    livekit_enabled BOOLEAN DEFAULT FALSE,
    time_zone VARCHAR(50) DEFAULT 'UTC',
    agenda_template TEXT,
    owner_id CHAR(26) NOT NULL,
    organization_wide BOOLEAN DEFAULT FALSE,
    tenant_id CHAR(26),
    metadata JSONB,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for meeting_templates table
CREATE INDEX IF NOT EXISTS idx_meeting_templates_category ON meeting_templates(category);
CREATE INDEX IF NOT EXISTS idx_meeting_templates_owner_id ON meeting_templates(owner_id);
CREATE INDEX IF NOT EXISTS idx_meeting_templates_tenant_id ON meeting_templates(tenant_id);
CREATE INDEX IF NOT EXISTS idx_meeting_templates_is_default ON meeting_templates(is_default);

-- Create meeting template participants table
CREATE TABLE IF NOT EXISTS meeting_template_participants (
    id CHAR(26) PRIMARY KEY,
    template_id CHAR(26) NOT NULL,
    user_id CHAR(26),
    email VARCHAR(255),
    role VARCHAR(20) NOT NULL DEFAULT 'attendee',
    required BOOLEAN DEFAULT TRUE,
    can_publish BOOLEAN DEFAULT TRUE,
    can_subscribe BOOLEAN DEFAULT TRUE,
    can_publish_data BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL
);

-- Create indexes for meeting_template_participants table
CREATE INDEX IF NOT EXISTS idx_meeting_template_participants_template_id ON meeting_template_participants(template_id);
CREATE INDEX IF NOT EXISTS idx_meeting_template_participants_user_id ON meeting_template_participants(user_id);
CREATE INDEX IF NOT EXISTS idx_meeting_template_participants_email ON meeting_template_participants(email);

-- Create meeting template resources table
CREATE TABLE IF NOT EXISTS meeting_template_resources (
    id CHAR(26) PRIMARY KEY,
    template_id CHAR(26) NOT NULL,
    title VARCHAR(255) NOT NULL,
    type VARCHAR(20) DEFAULT 'document',
    url VARCHAR(255),
    file_id CHAR(26),
    required BOOLEAN DEFAULT FALSE,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL
);

-- Create indexes for meeting_template_resources table
CREATE INDEX IF NOT EXISTS idx_meeting_template_resources_template_id ON meeting_template_resources(template_id);
CREATE INDEX IF NOT EXISTS idx_meeting_template_resources_type ON meeting_template_resources(type);
CREATE INDEX IF NOT EXISTS idx_meeting_template_resources_file_id ON meeting_template_resources(file_id);

-- Add foreign key constraints
ALTER TABLE meeting_templates
    ADD CONSTRAINT fk_meeting_templates_owner
    FOREIGN KEY (owner_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_templates
    ADD CONSTRAINT fk_meeting_templates_tenant
    FOREIGN KEY (tenant_id)
    REFERENCES tenants(id)
    ON DELETE SET NULL;

ALTER TABLE meeting_template_participants
    ADD CONSTRAINT fk_meeting_template_participants_template
    FOREIGN KEY (template_id)
    REFERENCES meeting_templates(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_template_participants
    ADD CONSTRAINT fk_meeting_template_participants_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE SET NULL;

ALTER TABLE meeting_template_resources
    ADD CONSTRAINT fk_meeting_template_resources_template
    FOREIGN KEY (template_id)
    REFERENCES meeting_templates(id)
    ON DELETE CASCADE;

ALTER TABLE meeting_template_resources
    ADD CONSTRAINT fk_meeting_template_resources_file
    FOREIGN KEY (file_id)
    REFERENCES files(id)
    ON DELETE SET NULL; 