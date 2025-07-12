package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// MeetingResource represents a resource attached to a meeting
type MeetingResource struct {
	ID        string       `json:"id" gorm:"primaryKey;type:char(26)"`
	MeetingID string       `json:"meeting_id" gorm:"type:char(26);index"`
	Title     string       `json:"title" gorm:"not null"`
	Type      ResourceType `json:"type" gorm:"type:varchar(20);default:'document';index"`
	URL       string       `json:"url"`
	FileID    string       `json:"file_id,omitempty" gorm:"type:char(26);index"`
	Required  bool         `json:"required" gorm:"default:false"`
	SortOrder int          `json:"sort_order" gorm:"default:0"`

	// Audit fields
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time  `json:"updated_at"`
	UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`

	// Relationships
	Meeting Meeting `json:"meeting,omitempty" gorm:"foreignKey:MeetingID"`
	File    *File   `json:"file,omitempty" gorm:"foreignKey:FileID"`
}

// TableName returns the table name for the MeetingResource model
func (MeetingResource) TableName() string {
	return "meeting_resources"
}

// BeforeCreate hook to generate ULID for new records
func (mr *MeetingResource) BeforeCreate(tx *gorm.DB) error {
	if mr.ID == "" {
		mr.ID = ulid.Make().String()
	}
	return nil
}

// BreakoutRoomConfig represents configuration for breakout rooms
type BreakoutRoomConfig struct {
	Enabled      bool             `json:"enabled"`
	RoomCount    int              `json:"room_count"`
	RoomCapacity int              `json:"room_capacity"`
	AutoAssign   bool             `json:"auto_assign"`
	Duration     int              `json:"duration"` // Duration in minutes
	Rooms        []BreakoutRoom   `json:"rooms"`
	Assignments  []RoomAssignment `json:"assignments"`
}

// BreakoutRoom represents a breakout room
type BreakoutRoom struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

// RoomAssignment represents a user assignment to a breakout room
type RoomAssignment struct {
	UserID string `json:"user_id"`
	RoomID string `json:"room_id"`
}
