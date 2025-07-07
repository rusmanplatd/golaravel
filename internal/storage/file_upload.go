package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// UploadedFile represents a file uploaded via HTTP
type UploadedFile struct {
	File         *multipart.FileHeader `json:"-"`
	Filename     string                `json:"filename"`
	OriginalName string                `json:"original_name"`
	Size         int64                 `json:"size"`
	MimeType     string                `json:"mime_type"`
	Extension    string                `json:"extension"`
	TempPath     string                `json:"temp_path"`
	Error        error                 `json:"error,omitempty"`
	Hash         string                `json:"hash,omitempty"`
	Dimensions   *ImageDimensions      `json:"dimensions,omitempty"`
}

// ImageDimensions represents image dimensions
type ImageDimensions struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// FileUploadOptions contains options for file upload
type FileUploadOptions struct {
	MaxSize          int64                     `json:"max_size"`           // Maximum file size in bytes
	AllowedTypes     []string                  `json:"allowed_types"`      // Allowed MIME types
	AllowedExts      []string                  `json:"allowed_extensions"` // Allowed file extensions
	DisallowedTypes  []string                  `json:"disallowed_types"`   // Disallowed MIME types
	DisallowedExts   []string                  `json:"disallowed_extensions"`
	RequireImage     bool                      `json:"require_image"`     // Require file to be an image
	RequireDocument  bool                      `json:"require_document"`  // Require file to be a document
	MinImageWidth    int                       `json:"min_image_width"`   // Minimum image width
	MinImageHeight   int                       `json:"min_image_height"`  // Minimum image height
	MaxImageWidth    int                       `json:"max_image_width"`   // Maximum image width
	MaxImageHeight   int                       `json:"max_image_height"`  // Maximum image height
	GenerateHash     bool                      `json:"generate_hash"`     // Generate file hash
	HashType         string                    `json:"hash_type"`         // Hash algorithm (md5, sha1, sha256)
	SanitizeFilename bool                      `json:"sanitize_filename"` // Sanitize filename
	UniqueFilename   bool                      `json:"unique_filename"`   // Generate unique filename
	PreserveOriginal bool                      `json:"preserve_original"` // Preserve original filename
	CustomValidator  func(*UploadedFile) error `json:"-"`                 // Custom validation function
}

// DefaultUploadOptions returns default upload options
func DefaultUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize:          10 * 1024 * 1024, // 10MB
		AllowedTypes:     []string{},
		AllowedExts:      []string{},
		DisallowedTypes:  []string{},
		DisallowedExts:   []string{},
		RequireImage:     false,
		RequireDocument:  false,
		MinImageWidth:    0,
		MinImageHeight:   0,
		MaxImageWidth:    0,
		MaxImageHeight:   0,
		GenerateHash:     false,
		HashType:         "md5",
		SanitizeFilename: true,
		UniqueFilename:   false,
		PreserveOriginal: false,
		CustomValidator:  nil,
	}
}

// NewUploadedFile creates a new UploadedFile from multipart.FileHeader
func NewUploadedFile(fileHeader *multipart.FileHeader) *UploadedFile {
	ext := GetFileExtension(fileHeader.Filename)
	mimeType := GetMimeType(fileHeader.Filename)

	return &UploadedFile{
		File:         fileHeader,
		Filename:     fileHeader.Filename,
		OriginalName: fileHeader.Filename,
		Size:         fileHeader.Size,
		MimeType:     mimeType,
		Extension:    ext,
	}
}

// CreateUploadedFileFromGin creates an UploadedFile from Gin context
func CreateUploadedFileFromGin(c *gin.Context, fieldName string) (*UploadedFile, error) {
	fileHeader, err := c.FormFile(fieldName)
	if err != nil {
		return nil, fmt.Errorf("failed to get file from form: %w", err)
	}

	return NewUploadedFile(fileHeader), nil
}

// CreateUploadedFilesFromGin creates multiple UploadedFiles from Gin context
func CreateUploadedFilesFromGin(c *gin.Context, fieldName string) ([]*UploadedFile, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, fmt.Errorf("failed to get multipart form: %w", err)
	}

	files := form.File[fieldName]
	if len(files) == 0 {
		return nil, fmt.Errorf("no files found for field: %s", fieldName)
	}

	var uploadedFiles []*UploadedFile
	for _, fileHeader := range files {
		uploadedFile := NewUploadedFile(fileHeader)
		uploadedFiles = append(uploadedFiles, uploadedFile)
	}

	return uploadedFiles, nil
}

// Validate validates the uploaded file against the given options
func (uf *UploadedFile) Validate(options *FileUploadOptions) error {
	if options == nil {
		options = DefaultUploadOptions()
	}

	// Check file size
	if options.MaxSize > 0 && uf.Size > options.MaxSize {
		return fmt.Errorf("file size %s exceeds maximum allowed size %s",
			FormatFileSize(uf.Size), FormatFileSize(options.MaxSize))
	}

	// Check allowed MIME types
	if len(options.AllowedTypes) > 0 {
		allowed := false
		for _, allowedType := range options.AllowedTypes {
			if strings.EqualFold(uf.MimeType, allowedType) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("file type %s is not allowed", uf.MimeType)
		}
	}

	// Check allowed extensions
	if len(options.AllowedExts) > 0 {
		allowed := false
		for _, allowedExt := range options.AllowedExts {
			if strings.EqualFold(uf.Extension, allowedExt) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("file extension %s is not allowed", uf.Extension)
		}
	}

	// Check disallowed MIME types
	if len(options.DisallowedTypes) > 0 {
		for _, disallowedType := range options.DisallowedTypes {
			if strings.EqualFold(uf.MimeType, disallowedType) {
				return fmt.Errorf("file type %s is not allowed", uf.MimeType)
			}
		}
	}

	// Check disallowed extensions
	if len(options.DisallowedExts) > 0 {
		for _, disallowedExt := range options.DisallowedExts {
			if strings.EqualFold(uf.Extension, disallowedExt) {
				return fmt.Errorf("file extension %s is not allowed", uf.Extension)
			}
		}
	}

	// Check if image is required
	if options.RequireImage && !IsImage(uf.Filename) {
		return fmt.Errorf("file must be an image")
	}

	// Check if document is required
	if options.RequireDocument && !IsDocument(uf.Filename) {
		return fmt.Errorf("file must be a document")
	}

	// Custom validation
	if options.CustomValidator != nil {
		if err := options.CustomValidator(uf); err != nil {
			return err
		}
	}

	return nil
}

// Store stores the uploaded file to the specified path on the given disk
func (uf *UploadedFile) Store(path string, disk ...string) (string, error) {
	diskName := "local"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	return uf.StoreAs(path, uf.Filename, diskName)
}

// StoreAs stores the uploaded file with a custom name
func (uf *UploadedFile) StoreAs(path, name string, disk ...string) (string, error) {
	diskName := "local"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	storage := Disk(diskName)
	if storage == nil {
		return "", fmt.Errorf("disk %s not found", diskName)
	}

	// Open the uploaded file
	file, err := uf.File.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer file.Close()

	// Create the full path
	fullPath := filepath.Join(path, name)

	// Store the file
	if err := storage.PutFile(fullPath, file); err != nil {
		return "", fmt.Errorf("failed to store file: %w", err)
	}

	return fullPath, nil
}

// StorePublicly stores the uploaded file publicly
func (uf *UploadedFile) StorePublicly(path string, disk ...string) (string, error) {
	diskName := "public"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	storedPath, err := uf.Store(path, diskName)
	if err != nil {
		return "", err
	}

	// Set visibility to public
	storage := Disk(diskName)
	if storage != nil {
		storage.SetVisibility(storedPath, "public")
	}

	return storedPath, nil
}

// StorePubliclyAs stores the uploaded file publicly with a custom name
func (uf *UploadedFile) StorePubliclyAs(path, name string, disk ...string) (string, error) {
	diskName := "public"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	storedPath, err := uf.StoreAs(path, name, diskName)
	if err != nil {
		return "", err
	}

	// Set visibility to public
	storage := Disk(diskName)
	if storage != nil {
		storage.SetVisibility(storedPath, "public")
	}

	return storedPath, nil
}

// SaveToTemp saves the uploaded file to a temporary location
func (uf *UploadedFile) SaveToTemp() error {
	if uf.TempPath != "" {
		return nil // Already saved
	}

	// Create temp directory if it doesn't exist
	tempDir := filepath.Join(os.TempDir(), "golaravel_uploads")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}

	// Generate unique temp filename
	tempFilename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), uf.Filename)
	tempPath := filepath.Join(tempDir, tempFilename)

	// Open the uploaded file
	file, err := uf.File.Open()
	if err != nil {
		return fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer file.Close()

	// Create temp file
	tempFile, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tempFile.Close()

	// Copy content
	if _, err := io.Copy(tempFile, file); err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	uf.TempPath = tempPath
	return nil
}

// CleanupTemp removes the temporary file
func (uf *UploadedFile) CleanupTemp() error {
	if uf.TempPath == "" {
		return nil
	}

	err := os.Remove(uf.TempPath)
	uf.TempPath = ""
	return err
}

// GenerateHash generates a hash for the uploaded file
func (uf *UploadedFile) GenerateHash(hashType string) error {
	if uf.TempPath == "" {
		if err := uf.SaveToTemp(); err != nil {
			return err
		}
	}

	hash, err := GetFileHash(uf.TempPath, hashType)
	if err != nil {
		return err
	}

	uf.Hash = hash
	return nil
}

// GetClientOriginalName returns the original filename
func (uf *UploadedFile) GetClientOriginalName() string {
	return uf.OriginalName
}

// GetClientOriginalExtension returns the original file extension
func (uf *UploadedFile) GetClientOriginalExtension() string {
	return uf.Extension
}

// GetSize returns the file size
func (uf *UploadedFile) GetSize() int64 {
	return uf.Size
}

// GetMimeType returns the MIME type
func (uf *UploadedFile) GetMimeType() string {
	return uf.MimeType
}

// IsValid checks if the uploaded file is valid
func (uf *UploadedFile) IsValid() bool {
	return uf.File != nil && uf.Size > 0 && uf.Error == nil
}

// IsImage checks if the uploaded file is an image
func (uf *UploadedFile) IsImage() bool {
	return IsImage(uf.Filename)
}

// IsVideo checks if the uploaded file is a video
func (uf *UploadedFile) IsVideo() bool {
	return IsVideo(uf.Filename)
}

// IsAudio checks if the uploaded file is an audio file
func (uf *UploadedFile) IsAudio() bool {
	return IsAudio(uf.Filename)
}

// IsDocument checks if the uploaded file is a document
func (uf *UploadedFile) IsDocument() bool {
	return IsDocument(uf.Filename)
}

// FileUploadHandler handles file uploads with validation
type FileUploadHandler struct {
	options *FileUploadOptions
}

// NewFileUploadHandler creates a new file upload handler
func NewFileUploadHandler(options *FileUploadOptions) *FileUploadHandler {
	if options == nil {
		options = DefaultUploadOptions()
	}

	return &FileUploadHandler{
		options: options,
	}
}

// HandleUpload handles a single file upload
func (h *FileUploadHandler) HandleUpload(c *gin.Context, fieldName string) (*UploadedFile, error) {
	uploadedFile, err := CreateUploadedFileFromGin(c, fieldName)
	if err != nil {
		return nil, err
	}

	// Validate the file
	if err := uploadedFile.Validate(h.options); err != nil {
		return nil, err
	}

	// Process filename
	if h.options.SanitizeFilename {
		uploadedFile.Filename = SanitizeFilename(uploadedFile.Filename)
	}

	if h.options.UniqueFilename {
		uploadedFile.Filename = GenerateHashedFilename(uploadedFile.Filename, h.options.HashType)
	}

	// Generate hash if requested
	if h.options.GenerateHash {
		if err := uploadedFile.GenerateHash(h.options.HashType); err != nil {
			return nil, fmt.Errorf("failed to generate hash: %w", err)
		}
	}

	return uploadedFile, nil
}

// HandleMultipleUploads handles multiple file uploads
func (h *FileUploadHandler) HandleMultipleUploads(c *gin.Context, fieldName string) ([]*UploadedFile, error) {
	uploadedFiles, err := CreateUploadedFilesFromGin(c, fieldName)
	if err != nil {
		return nil, err
	}

	var validFiles []*UploadedFile
	var errors []error

	for _, uploadedFile := range uploadedFiles {
		// Validate the file
		if err := uploadedFile.Validate(h.options); err != nil {
			uploadedFile.Error = err
			errors = append(errors, err)
			continue
		}

		// Process filename
		if h.options.SanitizeFilename {
			uploadedFile.Filename = SanitizeFilename(uploadedFile.Filename)
		}

		if h.options.UniqueFilename {
			uploadedFile.Filename = GenerateHashedFilename(uploadedFile.Filename, h.options.HashType)
		}

		// Generate hash if requested
		if h.options.GenerateHash {
			if err := uploadedFile.GenerateHash(h.options.HashType); err != nil {
				uploadedFile.Error = err
				errors = append(errors, err)
				continue
			}
		}

		validFiles = append(validFiles, uploadedFile)
	}

	if len(errors) > 0 && len(validFiles) == 0 {
		return nil, fmt.Errorf("all files failed validation")
	}

	return uploadedFiles, nil
}

// UploadResponse represents the response for file uploads
type UploadResponse struct {
	Success bool                `json:"success"`
	Files   []*UploadedFileInfo `json:"files,omitempty"`
	Errors  []string            `json:"errors,omitempty"`
	Message string              `json:"message,omitempty"`
}

// UploadedFileInfo represents information about an uploaded file
type UploadedFileInfo struct {
	OriginalName string `json:"original_name"`
	Filename     string `json:"filename"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mime_type"`
	Extension    string `json:"extension"`
	Hash         string `json:"hash,omitempty"`
	URL          string `json:"url,omitempty"`
}

// ProcessUploadedFile processes an uploaded file and returns file info
func ProcessUploadedFile(uploadedFile *UploadedFile, storagePath string, disk ...string) (*UploadedFileInfo, error) {
	diskName := "local"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	// Store the file
	storedPath, err := uploadedFile.Store(storagePath, diskName)
	if err != nil {
		return nil, err
	}

	// Generate URL if possible
	storage := Disk(diskName)
	var url string
	if storage != nil {
		url, _ = storage.URL(storedPath)
	}

	return &UploadedFileInfo{
		OriginalName: uploadedFile.OriginalName,
		Filename:     uploadedFile.Filename,
		Path:         storedPath,
		Size:         uploadedFile.Size,
		MimeType:     uploadedFile.MimeType,
		Extension:    uploadedFile.Extension,
		Hash:         uploadedFile.Hash,
		URL:          url,
	}, nil
}

// Common upload validation presets

// ImageUploadOptions returns options for image uploads
func ImageUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize:          5 * 1024 * 1024, // 5MB
		AllowedTypes:     []string{"image/jpeg", "image/png", "image/gif", "image/webp"},
		AllowedExts:      []string{"jpg", "jpeg", "png", "gif", "webp"},
		RequireImage:     true,
		SanitizeFilename: true,
		GenerateHash:     true,
		HashType:         "md5",
	}
}

// DocumentUploadOptions returns options for document uploads
func DocumentUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize: 10 * 1024 * 1024, // 10MB
		AllowedTypes: []string{
			"application/pdf",
			"application/msword",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"text/plain",
			"text/csv",
		},
		AllowedExts:      []string{"pdf", "doc", "docx", "xls", "xlsx", "txt", "csv"},
		RequireDocument:  true,
		SanitizeFilename: true,
		GenerateHash:     true,
		HashType:         "sha256",
	}
}

// VideoUploadOptions returns options for video uploads
func VideoUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize:          50 * 1024 * 1024, // 50MB
		AllowedTypes:     []string{"video/mp4", "video/avi", "video/mov", "video/wmv", "video/webm"},
		AllowedExts:      []string{"mp4", "avi", "mov", "wmv", "webm"},
		SanitizeFilename: true,
		GenerateHash:     true,
		HashType:         "sha256",
	}
}

// AudioUploadOptions returns options for audio uploads
func AudioUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize:          20 * 1024 * 1024, // 20MB
		AllowedTypes:     []string{"audio/mpeg", "audio/wav", "audio/ogg", "audio/mp3"},
		AllowedExts:      []string{"mp3", "wav", "ogg", "m4a"},
		SanitizeFilename: true,
		GenerateHash:     true,
		HashType:         "md5",
	}
}

// RestrictedUploadOptions returns options with security restrictions
func RestrictedUploadOptions() *FileUploadOptions {
	return &FileUploadOptions{
		MaxSize: 2 * 1024 * 1024, // 2MB
		DisallowedTypes: []string{
			"application/x-executable",
			"application/x-msdownload",
			"application/x-dosexec",
			"application/x-sh",
			"application/x-php",
			"text/x-php",
			"application/javascript",
			"text/javascript",
		},
		DisallowedExts: []string{
			"exe", "bat", "cmd", "com", "pif", "scr", "vbs", "js", "jar",
			"php", "php3", "php4", "php5", "phtml", "pl", "py", "rb", "sh",
			"cgi", "asp", "aspx", "jsp",
		},
		SanitizeFilename: true,
		UniqueFilename:   true,
		GenerateHash:     true,
		HashType:         "sha256",
	}
}

// FileUploadMiddleware provides middleware for file upload handling
type FileUploadMiddleware struct {
	options *FileUploadOptions
}

// NewFileUploadMiddleware creates a new file upload middleware
func NewFileUploadMiddleware(options *FileUploadOptions) *FileUploadMiddleware {
	if options == nil {
		options = DefaultUploadOptions()
	}
	return &FileUploadMiddleware{options: options}
}

// Handler returns a Gin middleware function
func (m *FileUploadMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check content type
		contentType := c.GetHeader("Content-Type")
		if !strings.HasPrefix(contentType, "multipart/form-data") {
			c.JSON(400, gin.H{"error": "Content-Type must be multipart/form-data"})
			c.Abort()
			return
		}

		// Check content length
		contentLength := c.Request.ContentLength
		if m.options.MaxSize > 0 && contentLength > m.options.MaxSize {
			c.JSON(413, gin.H{
				"error": fmt.Sprintf("Request body too large. Maximum size: %s",
					FormatFileSize(m.options.MaxSize)),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ChunkedUploadSession represents a chunked upload session
type ChunkedUploadSession struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	TotalSize  int64     `json:"total_size"`
	ChunkSize  int64     `json:"chunk_size"`
	ChunkCount int       `json:"chunk_count"`
	UploadedAt time.Time `json:"uploaded_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	TempDir    string    `json:"temp_dir"`
	Chunks     []bool    `json:"chunks"`
	Complete   bool      `json:"complete"`
	FinalPath  string    `json:"final_path,omitempty"`
}

// ChunkedUploadManager manages chunked file uploads
type ChunkedUploadManager struct {
	tempDir  string
	sessions map[string]*ChunkedUploadSession
}

// NewChunkedUploadManager creates a new chunked upload manager
func NewChunkedUploadManager(tempDir string) *ChunkedUploadManager {
	if tempDir == "" {
		tempDir = os.TempDir()
	}

	return &ChunkedUploadManager{
		tempDir:  tempDir,
		sessions: make(map[string]*ChunkedUploadSession),
	}
}

// InitiateUpload initiates a new chunked upload session
func (m *ChunkedUploadManager) InitiateUpload(filename string, totalSize, chunkSize int64) (*ChunkedUploadSession, error) {
	sessionID := GenerateHashedFilename(filename+time.Now().String(), "md5")
	chunkCount := int((totalSize + chunkSize - 1) / chunkSize) // Ceiling division

	session := &ChunkedUploadSession{
		ID:         sessionID,
		Filename:   filename,
		TotalSize:  totalSize,
		ChunkSize:  chunkSize,
		ChunkCount: chunkCount,
		UploadedAt: time.Now(),
		ExpiresAt:  time.Now().Add(24 * time.Hour), // 24 hour expiry
		TempDir:    filepath.Join(m.tempDir, sessionID),
		Chunks:     make([]bool, chunkCount),
		Complete:   false,
	}

	// Create temporary directory
	if err := os.MkdirAll(session.TempDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	m.sessions[sessionID] = session
	return session, nil
}

// UploadChunk uploads a chunk of the file
func (m *ChunkedUploadManager) UploadChunk(sessionID string, chunkIndex int, data []byte) error {
	session, exists := m.sessions[sessionID]
	if !exists {
		return fmt.Errorf("upload session not found")
	}

	if time.Now().After(session.ExpiresAt) {
		return fmt.Errorf("upload session expired")
	}

	if chunkIndex >= session.ChunkCount {
		return fmt.Errorf("invalid chunk index")
	}

	// Write chunk to file
	chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%d", chunkIndex))
	if err := os.WriteFile(chunkPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write chunk: %w", err)
	}

	session.Chunks[chunkIndex] = true

	// Check if all chunks are uploaded
	allUploaded := true
	for _, uploaded := range session.Chunks {
		if !uploaded {
			allUploaded = false
			break
		}
	}

	if allUploaded {
		if err := m.assembleFile(session); err != nil {
			return fmt.Errorf("failed to assemble file: %w", err)
		}
		session.Complete = true
	}

	return nil
}

// assembleFile assembles all chunks into the final file
func (m *ChunkedUploadManager) assembleFile(session *ChunkedUploadSession) error {
	finalPath := filepath.Join(session.TempDir, session.Filename)
	finalFile, err := os.Create(finalPath)
	if err != nil {
		return err
	}
	defer finalFile.Close()

	// Concatenate all chunks
	for i := 0; i < session.ChunkCount; i++ {
		chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%d", i))
		chunkData, err := os.ReadFile(chunkPath)
		if err != nil {
			return err
		}

		if _, err := finalFile.Write(chunkData); err != nil {
			return err
		}

		// Remove chunk file
		os.Remove(chunkPath)
	}

	session.FinalPath = finalPath
	return nil
}

// GetSession returns an upload session by ID
func (m *ChunkedUploadManager) GetSession(sessionID string) (*ChunkedUploadSession, bool) {
	session, exists := m.sessions[sessionID]
	return session, exists
}

// CleanupExpiredSessions removes expired upload sessions
func (m *ChunkedUploadManager) CleanupExpiredSessions() error {
	now := time.Now()
	for sessionID, session := range m.sessions {
		if now.After(session.ExpiresAt) {
			// Remove temp directory
			os.RemoveAll(session.TempDir)
			delete(m.sessions, sessionID)
		}
	}
	return nil
}

// FileUploadProgress represents upload progress
type FileUploadProgress struct {
	SessionID      string  `json:"session_id"`
	Filename       string  `json:"filename"`
	BytesUploaded  int64   `json:"bytes_uploaded"`
	TotalBytes     int64   `json:"total_bytes"`
	Percentage     float64 `json:"percentage"`
	ChunksUploaded int     `json:"chunks_uploaded"`
	TotalChunks    int     `json:"total_chunks"`
	Complete       bool    `json:"complete"`
}

// GetProgress returns the upload progress for a session
func (m *ChunkedUploadManager) GetProgress(sessionID string) (*FileUploadProgress, error) {
	session, exists := m.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("upload session not found")
	}

	chunksUploaded := 0
	for _, uploaded := range session.Chunks {
		if uploaded {
			chunksUploaded++
		}
	}

	bytesUploaded := int64(chunksUploaded) * session.ChunkSize
	if chunksUploaded == session.ChunkCount && session.Complete {
		bytesUploaded = session.TotalSize
	}

	percentage := float64(bytesUploaded) / float64(session.TotalSize) * 100

	return &FileUploadProgress{
		SessionID:      sessionID,
		Filename:       session.Filename,
		BytesUploaded:  bytesUploaded,
		TotalBytes:     session.TotalSize,
		Percentage:     percentage,
		ChunksUploaded: chunksUploaded,
		TotalChunks:    session.ChunkCount,
		Complete:       session.Complete,
	}, nil
}
