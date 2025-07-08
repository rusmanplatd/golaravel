package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// FileVariantType represents the type of file variant
type FileVariantType string

const (
	FileVariantTypeThumbnail  FileVariantType = "thumbnail"
	FileVariantTypeSmall      FileVariantType = "small"
	FileVariantTypeMedium     FileVariantType = "medium"
	FileVariantTypeLarge      FileVariantType = "large"
	FileVariantTypeOriginal   FileVariantType = "original"
	FileVariantTypeWebp       FileVariantType = "webp"
	FileVariantTypeCompressed FileVariantType = "compressed"
)

// FileVariant represents a variant of a file (thumbnail, compressed, etc.)
type FileVariant struct {
	BaseModel

	// File reference
	FileID string `json:"file_id" gorm:"type:char(26);not null;index"`
	File   *File  `json:"file,omitempty" gorm:"foreignKey:FileID"`

	// Variant information
	Type        FileVariantType `json:"type" gorm:"not null;index"`
	Name        string          `json:"name" gorm:"not null"`
	Description string          `json:"description"`
	Format      string          `json:"format" gorm:"not null"` // Added missing field

	// File properties
	Path      string `json:"path" gorm:"not null"`
	URL       string `json:"url" gorm:"not null"`
	Filename  string `json:"filename" gorm:"not null"`
	Extension string `json:"extension" gorm:"not null"`
	MimeType  string `json:"mime_type" gorm:"not null"`

	// Size information
	Size   int64 `json:"size" gorm:"not null"`
	Width  *int  `json:"width,omitempty"`
	Height *int  `json:"height,omitempty"`

	// Quality and compression
	Quality     *int    `json:"quality,omitempty"`
	Compression *string `json:"compression,omitempty"`

	// Processing information
	ProcessingStatus string     `json:"processing_status" gorm:"default:'pending'"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	ProcessingError  string     `json:"processing_error"`

	// Storage information
	StorageProvider string                 `json:"storage_provider" gorm:"not null"`
	StoragePath     string                 `json:"storage_path" gorm:"not null"`
	Metadata        map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
}

// TableName returns the table name for the FileVariant model
func (FileVariant) TableName() string {
	return "file_variants"
}

// BeforeCreate hook to generate ULID
func (fv *FileVariant) BeforeCreate(tx *gorm.DB) error {
	if fv.ID == "" {
		fv.ID = ulid.Make().String()
	}
	return nil
}

// IsImage checks if the variant is an image
func (fv *FileVariant) IsImage() bool {
	return fv.Width != nil && fv.Height != nil
}

// GetDimensions returns width and height if available
func (fv *FileVariant) GetDimensions() (int, int) {
	if fv.Width != nil && fv.Height != nil {
		return *fv.Width, *fv.Height
	}
	return 0, 0
}

// IsProcessed checks if the variant has been processed
func (fv *FileVariant) IsProcessed() bool {
	return fv.ProcessingStatus == "completed"
}

// IsFailed checks if the variant processing failed
func (fv *FileVariant) IsFailed() bool {
	return fv.ProcessingStatus == "failed"
}

// MarkAsProcessed marks the variant as successfully processed
func (fv *FileVariant) MarkAsProcessed() {
	now := time.Now()
	fv.ProcessingStatus = "completed"
	fv.ProcessedAt = &now
	fv.ProcessingError = ""
}

// MarkAsFailed marks the variant processing as failed
func (fv *FileVariant) MarkAsFailed(error string) {
	fv.ProcessingStatus = "failed"
	fv.ProcessingError = error
}

// GetMetadata gets a value from variant metadata
func (fv *FileVariant) GetMetadata(key string) interface{} {
	if fv.Metadata == nil {
		return nil
	}
	return fv.Metadata[key]
}

// SetMetadata sets a value in variant metadata
func (fv *FileVariant) SetMetadata(key string, value interface{}) {
	if fv.Metadata == nil {
		fv.Metadata = make(map[string]interface{})
	}
	fv.Metadata[key] = value
}
