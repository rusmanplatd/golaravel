package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// MeetingTemplateCategory represents the category of a meeting template
type MeetingTemplateCategory string

const (
	MeetingTemplateCategoryStandard  MeetingTemplateCategory = "standard"
	MeetingTemplateCategoryInterview MeetingTemplateCategory = "interview"
	MeetingTemplateCategoryStandup   MeetingTemplateCategory = "standup"
	MeetingTemplateCategoryTraining  MeetingTemplateCategory = "training"
	MeetingTemplateCategoryWebinar   MeetingTemplateCategory = "webinar"
	MeetingTemplateCategoryBoard     MeetingTemplateCategory = "board"
	MeetingTemplateCategoryCustom    MeetingTemplateCategory = "custom"
)

// MeetingTemplate represents a template for creating meetings
type MeetingTemplate struct {
	BaseModel

	// Template details
	Name        string                  `json:"name" gorm:"not null"`
	Description string                  `json:"description" gorm:"type:text"`
	Category    MeetingTemplateCategory `json:"category" gorm:"type:varchar(20);default:'standard';index"`
	IsDefault   bool                    `json:"is_default" gorm:"default:false"`

	// Meeting configuration
	Duration       int    `json:"duration" gorm:"default:60"` // Duration in minutes
	Location       string `json:"location"`
	MeetingType    string `json:"meeting_type" gorm:"default:'standard'"`
	IsOnline       bool   `json:"is_online" gorm:"default:true"`
	IsPrivate      bool   `json:"is_private" gorm:"default:false"`
	LiveKitEnabled bool   `json:"livekit_enabled" gorm:"default:false"`
	TimeZone       string `json:"time_zone" gorm:"default:'UTC'"`

	// Agenda template
	AgendaTemplate string `json:"agenda_template" gorm:"type:text"`

	// Owner information
	OwnerID string `json:"owner_id" gorm:"type:char(26);not null;index"`
	Owner   *User  `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`

	// Organization scope
	OrganizationWide bool    `json:"organization_wide" gorm:"default:false"`
	TenantID         string  `json:"tenant_id,omitempty" gorm:"type:char(26);index"`
	Tenant           *Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`

	// Additional data
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`

	// Relationships
	DefaultParticipants []MeetingTemplateParticipant `json:"default_participants,omitempty" gorm:"foreignKey:TemplateID"`
	DefaultResources    []MeetingTemplateResource    `json:"default_resources,omitempty" gorm:"foreignKey:TemplateID"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`
}

// MeetingTemplateParticipant represents a default participant in a meeting template
type MeetingTemplateParticipant struct {
	ID         string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	TemplateID string                 `json:"template_id" gorm:"type:char(26);index"`
	UserID     string                 `json:"user_id" gorm:"type:char(26);index"`
	Email      string                 `json:"email" gorm:"index"`
	Role       MeetingParticipantRole `json:"role" gorm:"not null;default:'attendee'"`
	Required   bool                   `json:"required" gorm:"default:true"`

	// LiveKit permissions
	CanPublish     bool `json:"can_publish" gorm:"default:true"`
	CanSubscribe   bool `json:"can_subscribe" gorm:"default:true"`
	CanPublishData bool `json:"can_publish_data" gorm:"default:true"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Template MeetingTemplate `json:"template" gorm:"foreignKey:TemplateID"`
	User     *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// ResourceType represents the type of meeting resource
type ResourceType string

const (
	ResourceTypeAgenda       ResourceType = "agenda"
	ResourceTypeDocument     ResourceType = "document"
	ResourceTypePresentation ResourceType = "presentation"
	ResourceTypeImage        ResourceType = "image"
	ResourceTypeVideo        ResourceType = "video"
	ResourceTypeLink         ResourceType = "link"
	ResourceTypeForm         ResourceType = "form"
	ResourceTypeOther        ResourceType = "other"
)

// MeetingTemplateResource represents a default resource in a meeting template
type MeetingTemplateResource struct {
	ID         string       `json:"id" gorm:"primaryKey;type:char(26)"`
	TemplateID string       `json:"template_id" gorm:"type:char(26);index"`
	Title      string       `json:"title" gorm:"not null"`
	Type       ResourceType `json:"type" gorm:"type:varchar(20);default:'document';index"`
	URL        string       `json:"url"`
	FileID     string       `json:"file_id,omitempty" gorm:"type:char(26);index"`
	Required   bool         `json:"required" gorm:"default:false"`
	SortOrder  int          `json:"sort_order" gorm:"default:0"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	Template MeetingTemplate `json:"template" gorm:"foreignKey:TemplateID"`
	File     *File           `json:"file,omitempty" gorm:"foreignKey:FileID"`
}

// TableName returns the table name for the MeetingTemplate model
func (MeetingTemplate) TableName() string {
	return "meeting_templates"
}

// TableName returns the table name for the MeetingTemplateParticipant model
func (MeetingTemplateParticipant) TableName() string {
	return "meeting_template_participants"
}

// TableName returns the table name for the MeetingTemplateResource model
func (MeetingTemplateResource) TableName() string {
	return "meeting_template_resources"
}

// BeforeCreate hook to generate ULID for new records
func (mt *MeetingTemplate) BeforeCreate(tx *gorm.DB) error {
	if mt.ID == "" {
		mt.ID = ulid.Make().String()
	}
	if mt.Metadata == nil {
		mt.Metadata = make(map[string]interface{})
	}
	return nil
}

// BeforeCreate hook to generate ULID for new records
func (mtp *MeetingTemplateParticipant) BeforeCreate(tx *gorm.DB) error {
	if mtp.ID == "" {
		mtp.ID = ulid.Make().String()
	}
	return nil
}

// BeforeCreate hook to generate ULID for new records
func (mtr *MeetingTemplateResource) BeforeCreate(tx *gorm.DB) error {
	if mtr.ID == "" {
		mtr.ID = ulid.Make().String()
	}
	return nil
}

// CreateMeetingFromTemplate creates a new meeting from this template
func (mt *MeetingTemplate) CreateMeetingFromTemplate(startTime time.Time, organizerID string) *Meeting {
	// Calculate end time based on duration
	endTime := startTime.Add(time.Duration(mt.Duration) * time.Minute)

	meeting := &Meeting{
		Title:          mt.Name,
		Description:    mt.Description,
		Location:       mt.Location,
		Status:         MeetingStatusScheduled,
		Type:           MeetingType(mt.MeetingType),
		StartTime:      startTime,
		EndTime:        endTime,
		TimeZone:       mt.TimeZone,
		IsPrivate:      mt.IsPrivate,
		IsOnline:       mt.IsOnline,
		LiveKitEnabled: mt.LiveKitEnabled,
		OrganizerID:    organizerID,
		Metadata:       make(map[string]interface{}),
	}

	// Copy metadata
	if mt.Metadata != nil {
		for k, v := range mt.Metadata {
			meeting.Metadata[k] = v
		}
	}

	// Add template reference to metadata
	meeting.Metadata["template_id"] = mt.ID
	meeting.Metadata["template_name"] = mt.Name

	return meeting
}
