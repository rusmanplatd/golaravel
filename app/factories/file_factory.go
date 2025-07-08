package factories

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// FileFactory provides factory methods for creating File models
type FileFactory struct {
	count      int
	states     []string
	attributes map[string]interface{}
	sequences  map[string]func(int) interface{}
}

// NewFileFactory creates a new FileFactory instance
func NewFileFactory() *FileFactory {
	return &FileFactory{
		count:      1,
		states:     []string{},
		attributes: make(map[string]interface{}),
		sequences:  make(map[string]func(int) interface{}),
	}
}

// Count sets the number of models to create
func (f *FileFactory) Count(count int) *FileFactory {
	f.count = count
	return f
}

// State applies a predefined state to the factory
func (f *FileFactory) State(state string) *FileFactory {
	f.states = append(f.states, state)
	return f
}

// With sets custom attributes for the factory
func (f *FileFactory) With(attributes map[string]interface{}) *FileFactory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Sequence defines a sequence function for an attribute
func (f *FileFactory) Sequence(attribute string, fn func(int) interface{}) *FileFactory {
	f.sequences[attribute] = fn
	return f
}

// Make creates models without persisting them
func (f *FileFactory) Make() []*models.File {
	files := make([]*models.File, f.count)
	for i := 0; i < f.count; i++ {
		files[i] = f.makeOne(i + 1)
	}
	return files
}

// MakeOne creates a single model without persisting it
func (f *FileFactory) MakeOne(index int) *models.File {
	return f.makeOne(index)
}

// Create creates and persists models to the database
func (f *FileFactory) Create() []*models.File {
	files := f.Make()
	// Here you would typically save to database
	return files
}

// CreateOne creates and persists a single model to the database
func (f *FileFactory) CreateOne() *models.File {
	file := f.makeOne(1)
	// Here you would typically save to database
	return file
}

// makeOne creates a single file model
func (f *FileFactory) makeOne(index int) *models.File {
	now := time.Now()

	file := &models.File{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			CreatedBy: f.getCreatedBy(),
			UpdatedAt: now,
			UpdatedBy: f.getCreatedBy(),
		},
		Name:          f.getName(index),
		OriginalName:  f.getOriginalName(index),
		Path:          f.getPath(index),
		URL:           f.getURL(index),
		Size:          f.getSize(),
		MimeType:      f.getMimeType(),
		Extension:     f.getExtension(),
		Type:          f.getType(),
		Status:        f.getStatus(),
		Disk:          f.getDisk(),
		Directory:     f.getDirectory(),
		Metadata:      f.getMetadata(),
		Width:         f.getWidth(),
		Height:        f.getHeight(),
		UserID:        f.getUserID(),
		IsPublic:      f.getIsPublic(),
		ExpiresAt:     f.getExpiresAt(),
		DownloadCount: f.getDownloadCount(),
		ParentID:      f.getParentID(),
		CategoryID:    f.getCategoryID(),
	}

	// Apply custom attributes
	f.applyCustomAttributes(file, index)

	// Apply states
	f.applyStates(file)

	return file
}

// Default attribute generators
func (f *FileFactory) getName(index int) string {
	if fn, exists := f.sequences["name"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["name"]; exists {
		return val.(string)
	}
	return fmt.Sprintf("file_%d_%s", index, ulid.Make().String()[:8])
}

func (f *FileFactory) getOriginalName(index int) string {
	if val, exists := f.attributes["original_name"]; exists {
		return val.(string)
	}
	names := []string{"document.pdf", "image.jpg", "video.mp4", "audio.mp3", "archive.zip", "spreadsheet.xlsx"}
	return randomString(names)
}

func (f *FileFactory) getPath(index int) string {
	if val, exists := f.attributes["path"]; exists {
		return val.(string)
	}
	return fmt.Sprintf("uploads/%d/%s", time.Now().Year(), f.getName(index))
}

func (f *FileFactory) getURL(index int) string {
	if val, exists := f.attributes["url"]; exists {
		return val.(string)
	}
	return fmt.Sprintf("https://example.com/storage/%s", f.getPath(index))
}

func (f *FileFactory) getSize() int64 {
	if val, exists := f.attributes["size"]; exists {
		return val.(int64)
	}
	// Random size between 1KB and 10MB
	return int64(rand.Intn(10*1024*1024) + 1024)
}

func (f *FileFactory) getMimeType() string {
	if val, exists := f.attributes["mime_type"]; exists {
		return val.(string)
	}
	mimeTypes := []string{
		"image/jpeg", "image/png", "image/gif", "image/webp",
		"video/mp4", "video/avi", "video/mov",
		"audio/mp3", "audio/wav", "audio/flac",
		"application/pdf", "application/msword", "application/vnd.ms-excel",
		"application/zip", "application/json", "text/plain",
	}
	return randomString(mimeTypes)
}

func (f *FileFactory) getExtension() string {
	if val, exists := f.attributes["extension"]; exists {
		return val.(string)
	}
	extensions := []string{"jpg", "png", "gif", "webp", "mp4", "avi", "mov", "mp3", "wav", "flac", "pdf", "doc", "xls", "zip", "json", "txt"}
	return randomString(extensions)
}

func (f *FileFactory) getType() models.FileType {
	if val, exists := f.attributes["type"]; exists {
		return val.(models.FileType)
	}
	types := []models.FileType{
		models.FileTypeImage,
		models.FileTypeVideo,
		models.FileTypeAudio,
		models.FileTypeDocument,
		models.FileTypeArchive,
		models.FileTypeOther,
	}
	return types[rand.Intn(len(types))]
}

func (f *FileFactory) getStatus() models.FileStatus {
	if val, exists := f.attributes["status"]; exists {
		return val.(models.FileStatus)
	}
	statuses := []models.FileStatus{
		models.FileStatusUploading,
		models.FileStatusProcessing,
		models.FileStatusReady,
		models.FileStatusFailed,
		models.FileStatusDeleted,
	}
	return statuses[rand.Intn(len(statuses))]
}

func (f *FileFactory) getDisk() string {
	if val, exists := f.attributes["disk"]; exists {
		return val.(string)
	}
	disks := []string{"local", "s3", "gcs", "azure"}
	return randomString(disks)
}

func (f *FileFactory) getDirectory() string {
	if val, exists := f.attributes["directory"]; exists {
		return val.(string)
	}
	return fmt.Sprintf("uploads/%d", time.Now().Year())
}

func (f *FileFactory) getHash() string {
	if val, exists := f.attributes["hash"]; exists {
		return val.(string)
	}
	// Generate a fake SHA256 hash
	return fmt.Sprintf("%x", rand.Uint64())
}

func (f *FileFactory) getUserID() string {
	if fn, exists := f.sequences["user_id"]; exists {
		return fn(1).(string) // Assuming index 1 for user_id sequence
	}
	if val, exists := f.attributes["user_id"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *FileFactory) getIsPublic() bool {
	if val, exists := f.attributes["is_public"]; exists {
		return val.(bool)
	}
	// 30% chance of being public
	return rand.Float64() < 0.3
}

func (f *FileFactory) getIsTemporary() bool {
	if val, exists := f.attributes["is_temporary"]; exists {
		return val.(bool)
	}
	// 10% chance of being temporary
	return rand.Float64() < 0.1
}

func (f *FileFactory) getExpiresAt() *time.Time {
	if val, exists := f.attributes["expires_at"]; exists {
		if val == nil {
			return nil
		}
		t := val.(time.Time)
		return &t
	}
	// Only if temporary
	if f.getIsTemporary() {
		t := time.Now().Add(time.Hour * 24 * 7) // 7 days
		return &t
	}
	return nil
}

func (f *FileFactory) getDownloadCount() int64 {
	if val, exists := f.attributes["download_count"]; exists {
		return val.(int64)
	}
	return int64(rand.Intn(1000))
}

func (f *FileFactory) getParentID() *string {
	if val, exists := f.attributes["parent_id"]; exists {
		if val == nil {
			return nil
		}
		parentID := val.(string)
		return &parentID
	}
	// 20% chance of having a parent (for variants/thumbnails)
	if rand.Float64() < 0.2 {
		parentID := ulid.Make().String()
		return &parentID
	}
	return nil
}

func (f *FileFactory) getCategoryID() *string {
	if val, exists := f.attributes["category_id"]; exists {
		if val == nil {
			return nil
		}
		categoryID := val.(string)
		return &categoryID
	}
	// 60% chance of having a category
	if rand.Float64() < 0.6 {
		categoryID := ulid.Make().String()
		return &categoryID
	}
	return nil
}

func (f *FileFactory) getLastAccessedAt() *time.Time {
	if val, exists := f.attributes["last_accessed_at"]; exists {
		if val == nil {
			return nil
		}
		t := val.(time.Time)
		return &t
	}
	// 70% chance of being accessed
	if rand.Float64() < 0.7 {
		t := time.Now().Add(-time.Duration(rand.Intn(30*24)) * time.Hour)
		return &t
	}
	return nil
}

func (f *FileFactory) getMetadata() map[string]interface{} {
	if val, exists := f.attributes["metadata"]; exists {
		return val.(map[string]interface{})
	}
	return map[string]interface{}{
		"source":      randomString([]string{"upload", "import", "generated", "migrated"}),
		"quality":     randomString([]string{"high", "medium", "low"}),
		"compression": rand.Float64(),
		"device":      randomString([]string{"camera", "scanner", "phone", "tablet", "desktop"}),
	}
}

func (f *FileFactory) getAlt() *string {
	if val, exists := f.attributes["alt"]; exists {
		if val == nil {
			return nil
		}
		alt := val.(string)
		return &alt
	}
	// Only for images
	if f.getType() == models.FileTypeImage {
		alt := "Sample image description"
		return &alt
	}
	return nil
}

func (f *FileFactory) getCaption() *string {
	if val, exists := f.attributes["caption"]; exists {
		if val == nil {
			return nil
		}
		caption := val.(string)
		return &caption
	}
	// 30% chance of having a caption
	if rand.Float64() < 0.3 {
		caption := "Sample file caption"
		return &caption
	}
	return nil
}

func (f *FileFactory) getDescription() *string {
	if val, exists := f.attributes["description"]; exists {
		if val == nil {
			return nil
		}
		description := val.(string)
		return &description
	}
	// 20% chance of having a description
	if rand.Float64() < 0.2 {
		description := "Sample file description with more details"
		return &description
	}
	return nil
}

func (f *FileFactory) getWidth() *int {
	if val, exists := f.attributes["width"]; exists {
		if val == nil {
			return nil
		}
		width := val.(int)
		return &width
	}
	// Only for images and videos
	if f.getType() == models.FileTypeImage || f.getType() == models.FileTypeVideo {
		width := rand.Intn(1920) + 100
		return &width
	}
	return nil
}

func (f *FileFactory) getHeight() *int {
	if val, exists := f.attributes["height"]; exists {
		if val == nil {
			return nil
		}
		height := val.(int)
		return &height
	}
	// Only for images and videos
	if f.getType() == models.FileTypeImage || f.getType() == models.FileTypeVideo {
		height := rand.Intn(1080) + 100
		return &height
	}
	return nil
}

func (f *FileFactory) getDuration() *float64 {
	if val, exists := f.attributes["duration"]; exists {
		if val == nil {
			return nil
		}
		duration := val.(float64)
		return &duration
	}
	// Only for audio and video
	if f.getType() == models.FileTypeAudio || f.getType() == models.FileTypeVideo {
		duration := rand.Float64() * 3600 // Up to 1 hour
		return &duration
	}
	return nil
}

func (f *FileFactory) getThumbnail() *string {
	if val, exists := f.attributes["thumbnail"]; exists {
		if val == nil {
			return nil
		}
		thumbnail := val.(string)
		return &thumbnail
	}
	// Only for images and videos
	if f.getType() == models.FileTypeImage || f.getType() == models.FileTypeVideo {
		thumbnail := fmt.Sprintf("thumbnails/%s_thumb.jpg", f.getName(1))
		return &thumbnail
	}
	return nil
}

func (f *FileFactory) getPreview() *string {
	if val, exists := f.attributes["preview"]; exists {
		if val == nil {
			return nil
		}
		preview := val.(string)
		return &preview
	}
	// 40% chance of having a preview
	if rand.Float64() < 0.4 {
		preview := fmt.Sprintf("previews/%s_preview.jpg", f.getName(1))
		return &preview
	}
	return nil
}

func (f *FileFactory) getVariants() map[string]interface{} {
	if val, exists := f.attributes["variants"]; exists {
		return val.(map[string]interface{})
	}
	// Only for images
	if f.getType() == models.FileTypeImage {
		return map[string]interface{}{
			"small":  map[string]interface{}{"width": 150, "height": 150, "url": "variants/small.jpg"},
			"medium": map[string]interface{}{"width": 300, "height": 300, "url": "variants/medium.jpg"},
			"large":  map[string]interface{}{"width": 800, "height": 600, "url": "variants/large.jpg"},
		}
	}
	return nil
}

func (f *FileFactory) getCreatedBy() string {
	if val, exists := f.attributes["created_by"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

// Apply custom attributes to the file
func (f *FileFactory) applyCustomAttributes(file *models.File, index int) {
	// Apply sequence functions
	for attr, fn := range f.sequences {
		value := fn(index)
		switch attr {
		case "name":
			file.Name = value.(string)
		case "user_id":
			file.UserID = value.(string)
		case "type":
			file.Type = value.(models.FileType)
		case "status":
			file.Status = value.(models.FileStatus)
		case "size":
			file.Size = value.(int64)
		}
	}

	// Apply direct attributes
	for attr, value := range f.attributes {
		switch attr {
		case "name":
			file.Name = value.(string)
		case "original_name":
			file.OriginalName = value.(string)
		case "path":
			file.Path = value.(string)
		case "url":
			file.URL = value.(string)
		case "size":
			file.Size = value.(int64)
		case "mime_type":
			file.MimeType = value.(string)
		case "extension":
			file.Extension = value.(string)
		case "type":
			file.Type = value.(models.FileType)
		case "status":
			file.Status = value.(models.FileStatus)
		case "disk":
			file.Disk = value.(string)
		case "directory":
			file.Directory = value.(string)
		case "user_id":
			file.UserID = value.(string)
		case "is_public":
			file.IsPublic = value.(bool)
		case "download_count":
			file.DownloadCount = value.(int64)
		case "metadata":
			file.Metadata = value.(map[string]interface{})
		case "width":
			if value == nil {
				file.Width = nil
			} else {
				width := value.(int)
				file.Width = &width
			}
		case "height":
			if value == nil {
				file.Height = nil
			} else {
				height := value.(int)
				file.Height = &height
			}
		case "expires_at":
			if value == nil {
				file.ExpiresAt = nil
			} else {
				expiresAt := value.(time.Time)
				file.ExpiresAt = &expiresAt
			}
		case "parent_id":
			if value == nil {
				file.ParentID = nil
			} else {
				parentID := value.(string)
				file.ParentID = &parentID
			}
		case "category_id":
			if value == nil {
				file.CategoryID = nil
			} else {
				categoryID := value.(string)
				file.CategoryID = &categoryID
			}
		}
	}
}

// Apply predefined states to the file
func (f *FileFactory) applyStates(file *models.File) {
	for _, state := range f.states {
		switch state {
		case "image":
			file.Type = models.FileTypeImage
			file.MimeType = "image/jpeg"
			file.Extension = "jpg"
			width := 1920
			height := 1080
			file.Width = &width
			file.Height = &height
		case "video":
			file.Type = models.FileTypeVideo
			file.MimeType = "video/mp4"
			file.Extension = "mp4"
			file.Size = int64(rand.Intn(100000000) + 10000000) // 10MB - 100MB
		case "audio":
			file.Type = models.FileTypeAudio
			file.MimeType = "audio/mpeg"
			file.Extension = "mp3"
			file.Size = int64(rand.Intn(10000000) + 1000000) // 1MB - 10MB
		case "document":
			file.Type = models.FileTypeDocument
			file.MimeType = "application/pdf"
			file.Extension = "pdf"
			file.Size = int64(rand.Intn(5000000) + 100000) // 100KB - 5MB
		case "public":
			file.IsPublic = true
		case "private":
			file.IsPublic = false
		case "temporary":
			expiresAt := time.Now().Add(24 * time.Hour)
			file.ExpiresAt = &expiresAt
		}
	}
}

// Predefined factory methods for common use cases

// Image creates an image file
func (f *FileFactory) Image() *FileFactory {
	return f.State("image")
}

// Video creates a video file
func (f *FileFactory) Video() *FileFactory {
	return f.State("video")
}

// Audio creates an audio file
func (f *FileFactory) Audio() *FileFactory {
	return f.State("audio")
}

// Document creates a document file
func (f *FileFactory) Document() *FileFactory {
	return f.State("document")
}

// Public creates a public file
func (f *FileFactory) Public() *FileFactory {
	return f.State("public")
}

// Private creates a private file
func (f *FileFactory) Private() *FileFactory {
	return f.State("private")
}

// Temporary creates a temporary file
func (f *FileFactory) Temporary() *FileFactory {
	return f.State("temporary")
}

// Processing creates a processing file
func (f *FileFactory) Processing() *FileFactory {
	return f.State("processing")
}

// Failed creates a failed file
func (f *FileFactory) Failed() *FileFactory {
	return f.State("failed")
}

// Large creates a large file
func (f *FileFactory) Large() *FileFactory {
	return f.State("large")
}

// Small creates a small file
func (f *FileFactory) Small() *FileFactory {
	return f.State("small")
}

// ForUser creates files for a specific user
func (f *FileFactory) ForUser(userID string) *FileFactory {
	return f.With(map[string]interface{}{"user_id": userID})
}

// WithName creates files with specific name
func (f *FileFactory) WithName(name string) *FileFactory {
	return f.With(map[string]interface{}{"name": name})
}

// WithType creates files with specific type
func (f *FileFactory) WithType(fileType models.FileType) *FileFactory {
	return f.With(map[string]interface{}{"type": fileType})
}

// WithStatus creates files with specific status
func (f *FileFactory) WithStatus(status models.FileStatus) *FileFactory {
	return f.With(map[string]interface{}{"status": status})
}

// SequentialNames creates files with sequential names
func (f *FileFactory) SequentialNames(prefix string) *FileFactory {
	return f.Sequence("name", func(index int) interface{} {
		return fmt.Sprintf("%s_%d", prefix, index)
	})
}

// SequentialUsers creates files for sequential users
func (f *FileFactory) SequentialUsers(userIDPrefix string) *FileFactory {
	return f.Sequence("user_id", func(index int) interface{} {
		return userIDPrefix + ulid.Make().String()[len(userIDPrefix):]
	})
}
