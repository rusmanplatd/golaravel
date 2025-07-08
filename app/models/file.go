package models

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// FileType represents the type of file
type FileType string

const (
	FileTypeImage    FileType = "image"
	FileTypeVideo    FileType = "video"
	FileTypeAudio    FileType = "audio"
	FileTypeDocument FileType = "document"
	FileTypeArchive  FileType = "archive"
	FileTypeOther    FileType = "other"
)

// FileStatus represents the status of a file
type FileStatus string

const (
	FileStatusUploading  FileStatus = "uploading"
	FileStatusProcessing FileStatus = "processing"
	FileStatusReady      FileStatus = "ready"
	FileStatusFailed     FileStatus = "failed"
	FileStatusDeleted    FileStatus = "deleted"
)

// FileShareType represents the type of file share
type FileShareType string

const (
	FileShareTypePublic   FileShareType = "public"
	FileShareTypePrivate  FileShareType = "private"
	FileShareTypePassword FileShareType = "password"
	FileShareTypeExpiring FileShareType = "expiring"
	FileShareTypeLimited  FileShareType = "limited"
)

// File represents a file in the system
type File struct {
	BaseModel

	// Basic file information
	Name         string     `json:"name" gorm:"not null"`
	Filename     string     `json:"filename" gorm:"not null"` // Added missing field
	OriginalName string     `json:"original_name" gorm:"not null"`
	Path         string     `json:"path" gorm:"not null;index"`
	URL          string     `json:"url" gorm:"not null"`
	ThumbnailURL string     `json:"thumbnail_url"` // Added missing field
	Size         int64      `json:"size" gorm:"not null"`
	MimeType     string     `json:"mime_type" gorm:"not null"`
	Extension    string     `json:"extension" gorm:"not null"`
	Type         FileType   `json:"type" gorm:"not null;index"`
	Status       FileStatus `json:"status" gorm:"not null;default:'ready';index"`
	Hash         string     `json:"hash" gorm:"index"` // Added missing field

	// Storage information
	Disk        string `json:"disk" gorm:"not null;default:'local'"`
	Directory   string `json:"directory" gorm:"index"`
	Folder      string `json:"folder" gorm:"index"`               // Added missing field
	IsTemporary bool   `json:"is_temporary" gorm:"default:false"` // Added missing field

	// File metadata
	Description string                 `json:"description"` // Added missing field
	AltText     string                 `json:"alt_text"`    // Added missing field
	Metadata    map[string]interface{} `json:"metadata" gorm:"type:jsonb"`

	// Image/Video specific fields
	Width  *int `json:"width,omitempty"`
	Height *int `json:"height,omitempty"`

	// Owner information
	UserID string `json:"user_id" gorm:"type:char(26);index"`
	User   *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Security and access
	IsPublic      bool       `json:"is_public" gorm:"default:false;index"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty" gorm:"index"`
	DownloadCount int64      `json:"download_count" gorm:"default:0"`

	// File relationships (for variants, thumbnails, etc.)
	ParentID *string `json:"parent_id,omitempty" gorm:"type:char(26);index"`
	Parent   *File   `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []File  `json:"children,omitempty" gorm:"foreignKey:ParentID"`

	// Tags and categories
	Tags       []FileTag     `json:"tags,omitempty" gorm:"many2many:file_file_tags;"`
	CategoryID *string       `json:"category_id,omitempty" gorm:"type:char(26);index"`
	Category   *FileCategory `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

// TableName returns the table name for the File model
func (File) TableName() string {
	return "files"
}

// BeforeCreate hook to generate ULID and set defaults
func (f *File) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = ulid.Make().String()
	}

	// Set file type based on mime type
	if f.Type == "" {
		f.Type = f.DetermineFileType()
	}

	// Set extension if not provided
	if f.Extension == "" {
		f.Extension = strings.ToLower(filepath.Ext(f.OriginalName))
		if f.Extension != "" && f.Extension[0] == '.' {
			f.Extension = f.Extension[1:] // Remove the dot
		}
	}

	return nil
}

// DetermineFileType determines the file type based on mime type
func (f *File) DetermineFileType() FileType {
	switch {
	case strings.HasPrefix(f.MimeType, "image/"):
		return FileTypeImage
	case strings.HasPrefix(f.MimeType, "video/"):
		return FileTypeVideo
	case strings.HasPrefix(f.MimeType, "audio/"):
		return FileTypeAudio
	case strings.Contains(f.MimeType, "pdf") ||
		strings.Contains(f.MimeType, "document") ||
		strings.Contains(f.MimeType, "text") ||
		strings.Contains(f.MimeType, "officedocument"):
		return FileTypeDocument
	case strings.Contains(f.MimeType, "zip") ||
		strings.Contains(f.MimeType, "archive") ||
		strings.Contains(f.MimeType, "compressed"):
		return FileTypeArchive
	default:
		return FileTypeOther
	}
}

// IsImage checks if the file is an image
func (f *File) IsImage() bool {
	return f.Type == FileTypeImage
}

// IsVideo checks if the file is a video
func (f *File) IsVideo() bool {
	return f.Type == FileTypeVideo
}

// IsDocument checks if the file is a document
func (f *File) IsDocument() bool {
	return f.Type == FileTypeDocument
}

// IsExpired checks if the file has expired
func (f *File) IsExpired() bool {
	if f.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*f.ExpiresAt)
}

// GetHumanReadableSize returns a human-readable file size
func (f *File) GetHumanReadableSize() string {
	const unit = 1024
	if f.Size < unit {
		return fmt.Sprintf("%d B", f.Size)
	}
	div, exp := int64(unit), 0
	for n := f.Size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(f.Size)/float64(div), "KMGTPE"[exp])
}

// IncrementDownloadCount increments the download counter
func (f *File) IncrementDownloadCount() {
	f.DownloadCount++
}

// GetMetadata gets a metadata value
func (f *File) GetMetadata(key string) interface{} {
	if f.Metadata == nil {
		return nil
	}
	return f.Metadata[key]
}

// SetMetadata sets a metadata value
func (f *File) SetMetadata(key string, value interface{}) {
	if f.Metadata == nil {
		f.Metadata = make(map[string]interface{})
	}
	f.Metadata[key] = value
}

// FileCategory represents a file category
type FileCategory struct {
	BaseModel
	Name        string         `json:"name" gorm:"not null;unique"`
	Description string         `json:"description"`
	Color       string         `json:"color" gorm:"default:'#6B7280'"`
	Icon        string         `json:"icon"`
	ParentID    *string        `json:"parent_id,omitempty" gorm:"type:char(26);index"`
	Parent      *FileCategory  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children    []FileCategory `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Files       []File         `json:"files,omitempty" gorm:"foreignKey:CategoryID"`
}

// TableName returns the table name for the FileCategory model
func (FileCategory) TableName() string {
	return "file_categories"
}

// BeforeCreate hook to generate ULID
func (fc *FileCategory) BeforeCreate(tx *gorm.DB) error {
	if fc.ID == "" {
		fc.ID = ulid.Make().String()
	}
	return nil
}

// FileTag represents a file tag
type FileTag struct {
	BaseModel
	Name        string `json:"name" gorm:"not null;unique"`
	Description string `json:"description"`
	Color       string `json:"color" gorm:"default:'#3B82F6'"`
	Files       []File `json:"files,omitempty" gorm:"many2many:file_file_tags;"`
}

// TableName returns the table name for the FileTag model
func (FileTag) TableName() string {
	return "file_tags"
}

// BeforeCreate hook to generate ULID
func (ft *FileTag) BeforeCreate(tx *gorm.DB) error {
	if ft.ID == "" {
		ft.ID = ulid.Make().String()
	}
	return nil
}

// FileShare represents a file share link
type FileShare struct {
	BaseModel
	FileID        string     `json:"file_id" gorm:"type:char(26);not null;index"`
	File          *File      `json:"file,omitempty" gorm:"foreignKey:FileID"`
	Name          string     `json:"name" gorm:"not null"` // Added missing field
	Token         string     `json:"token" gorm:"unique;not null"`
	Password      *string    `json:"password,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty" gorm:"index"`
	MaxDownloads  *int       `json:"max_downloads,omitempty"`
	DownloadCount int        `json:"download_count" gorm:"default:0"`
	IsActive      bool       `json:"is_active" gorm:"default:true;index"`
	SharedByID    string     `json:"shared_by_id" gorm:"type:char(26);not null"`
	SharedBy      *User      `json:"shared_by,omitempty" gorm:"foreignKey:SharedByID"`
}

// TableName returns the table name for the FileShare model
func (FileShare) TableName() string {
	return "file_shares"
}

// BeforeCreate hook to generate ULID and token
func (fs *FileShare) BeforeCreate(tx *gorm.DB) error {
	if fs.ID == "" {
		fs.ID = ulid.Make().String()
	}
	if fs.Token == "" {
		fs.Token = ulid.Make().String()
	}
	return nil
}

// IsExpired checks if the share has expired
func (fs *FileShare) IsExpired() bool {
	if fs.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*fs.ExpiresAt)
}

// HasReachedDownloadLimit checks if the download limit has been reached
func (fs *FileShare) HasReachedDownloadLimit() bool {
	if fs.MaxDownloads == nil {
		return false
	}
	return fs.DownloadCount >= *fs.MaxDownloads
}

// CanDownload checks if the file can be downloaded
func (fs *FileShare) CanDownload() bool {
	return fs.IsActive && !fs.IsExpired() && !fs.HasReachedDownloadLimit()
}

// FileUploadSession represents a file upload session for chunked uploads
type FileUploadSession struct {
	BaseModel

	// Session information
	SessionToken string `json:"session_token" gorm:"unique;not null;index"`
	UserID       string `json:"user_id" gorm:"type:char(26);not null;index"`
	User         *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// File information
	FileName     string `json:"file_name" gorm:"not null"`
	FileSize     int64  `json:"file_size" gorm:"not null"`
	MimeType     string `json:"mime_type" gorm:"not null"`
	ChunkSize    int64  `json:"chunk_size" gorm:"not null"`
	TotalChunks  int    `json:"total_chunks" gorm:"not null"`
	UploadedSize int64  `json:"uploaded_size" gorm:"default:0"`

	// Session status
	Status       string     `json:"status" gorm:"not null;default:'pending'"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	ExpiresAt    time.Time  `json:"expires_at" gorm:"not null;index"`
	LastActivity time.Time  `json:"last_activity" gorm:"not null"`

	// Upload tracking
	UploadedChunks []int                  `json:"uploaded_chunks" gorm:"type:jsonb"`
	Metadata       map[string]interface{} `json:"metadata,omitempty" gorm:"type:jsonb"`
	TempPath       string                 `json:"temp_path,omitempty"`

	// Error information
	ErrorMessage string     `json:"error_message,omitempty"`
	FailedAt     *time.Time `json:"failed_at,omitempty"`
}

// TableName returns the table name for the FileUploadSession model
func (FileUploadSession) TableName() string {
	return "file_upload_sessions"
}

// BeforeCreate hook to generate ULID for new records
func (fus *FileUploadSession) BeforeCreate(tx *gorm.DB) error {
	if fus.ID == "" {
		fus.ID = ulid.Make().String()
	}
	if fus.SessionToken == "" {
		fus.SessionToken = ulid.Make().String()
	}
	return nil
}

// IsCompleted checks if the upload session is completed
func (fus *FileUploadSession) IsCompleted() bool {
	return fus.Status == "completed"
}

// IsExpired checks if the upload session has expired
func (fus *FileUploadSession) IsExpired() bool {
	return time.Now().After(fus.ExpiresAt)
}

// IsFailed checks if the upload session has failed
func (fus *FileUploadSession) IsFailed() bool {
	return fus.Status == "failed"
}

// GetProgress returns the upload progress as a percentage
func (fus *FileUploadSession) GetProgress() float64 {
	if fus.FileSize == 0 {
		return 0
	}
	return float64(fus.UploadedSize) / float64(fus.FileSize) * 100
}

// GetUploadedChunkCount returns the number of uploaded chunks
func (fus *FileUploadSession) GetUploadedChunkCount() int {
	return len(fus.UploadedChunks)
}

// IsChunkUploaded checks if a specific chunk has been uploaded
func (fus *FileUploadSession) IsChunkUploaded(chunkIndex int) bool {
	for _, chunk := range fus.UploadedChunks {
		if chunk == chunkIndex {
			return true
		}
	}
	return false
}

// AddUploadedChunk adds a chunk to the uploaded chunks list
func (fus *FileUploadSession) AddUploadedChunk(chunkIndex int) {
	if !fus.IsChunkUploaded(chunkIndex) {
		fus.UploadedChunks = append(fus.UploadedChunks, chunkIndex)
	}
}

// GetMissingChunks returns the list of missing chunks
func (fus *FileUploadSession) GetMissingChunks() []int {
	var missing []int
	for i := 0; i < fus.TotalChunks; i++ {
		if !fus.IsChunkUploaded(i) {
			missing = append(missing, i)
		}
	}
	return missing
}

// IsAllChunksUploaded checks if all chunks have been uploaded
func (fus *FileUploadSession) IsAllChunksUploaded() bool {
	return len(fus.UploadedChunks) == fus.TotalChunks
}
