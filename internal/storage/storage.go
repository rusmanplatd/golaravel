package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Storage interface provides Laravel-like storage operations
type Storage interface {
	// File operations
	Put(path string, contents []byte) error
	PutFile(path string, file io.Reader) error
	PutFileAs(path string, file io.Reader, name string) error
	Get(path string) ([]byte, error)
	GetStream(path string) (io.ReadCloser, error)
	Exists(path string) (bool, error)
	Missing(path string) (bool, error)
	Delete(path string) error
	DeleteDirectory(path string) error
	Copy(from, to string) error
	Move(from, to string) error

	// Directory operations
	Files(directory string) ([]string, error)
	AllFiles(directory string) ([]string, error)
	Directories(directory string) ([]string, error)
	AllDirectories(directory string) ([]string, error)
	MakeDirectory(path string) error

	// File information
	Size(path string) (int64, error)
	LastModified(path string) (time.Time, error)
	MimeType(path string) (string, error)

	// URL generation
	URL(path string) (string, error)
	TemporaryURL(path string, expiration time.Duration) (string, error)

	// Disk operations
	Path(path string) string

	// Visibility (for cloud storage)
	SetVisibility(path string, visibility string) error
	GetVisibility(path string) (string, error)
}

// StorageManager manages multiple storage disks
type StorageManager struct {
	disks       map[string]Storage
	defaultDisk string
	config      *Config
}

// Config represents storage configuration
type Config struct {
	Default string                `json:"default"`
	Disks   map[string]DiskConfig `json:"disks"`
}

// DiskConfig represents disk configuration
type DiskConfig struct {
	Driver     string                 `json:"driver"`
	Root       string                 `json:"root,omitempty"`
	URL        string                 `json:"url,omitempty"`
	Visibility string                 `json:"visibility,omitempty"`
	Options    map[string]interface{} `json:"options,omitempty"`
}

// NewStorageManager creates a new storage manager
func NewStorageManager(config *Config) (*StorageManager, error) {
	if config == nil {
		config = &Config{
			Default: "local",
			Disks: map[string]DiskConfig{
				"local": {
					Driver: "local",
					Root:   "storage/app",
				},
				"public": {
					Driver: "local",
					Root:   "storage/app/public",
					URL:    "/storage",
				},
			},
		}
	}

	manager := &StorageManager{
		disks:       make(map[string]Storage),
		defaultDisk: config.Default,
		config:      config,
	}

	// Initialize disks
	for name, diskConfig := range config.Disks {
		disk, err := manager.createDisk(diskConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create disk %s: %w", name, err)
		}
		manager.disks[name] = disk
	}

	return manager, nil
}

// createDisk creates a storage disk based on configuration
func (sm *StorageManager) createDisk(config DiskConfig) (Storage, error) {
	switch config.Driver {
	case "local":
		return NewLocalStorage(config)
	case "s3":
		return NewS3Storage(config)
	case "r2":
		return NewR2Storage(config)
	case "minio":
		return NewMinIOStorage(config)
	case "ftp":
		return NewFTPStorage(config)
	case "sftp":
		return NewSFTPStorage(config)
	case "azure":
		return NewAzureStorage(config)
	case "gcs":
		return NewGCSStorage(config)
	case "rackspace":
		return NewRackspaceStorage(config)
	default:
		return nil, fmt.Errorf("unsupported storage driver: %s", config.Driver)
	}
}

// Disk returns a specific storage disk
func (sm *StorageManager) Disk(name string) Storage {
	if disk, exists := sm.disks[name]; exists {
		return disk
	}
	return sm.disks[sm.defaultDisk]
}

// Default returns the default storage disk
func (sm *StorageManager) Default() Storage {
	return sm.Disk(sm.defaultDisk)
}

// Cloud returns the cloud storage disk (first cloud disk found)
func (sm *StorageManager) Cloud() Storage {
	for _, disk := range sm.disks {
		switch disk.(type) {
		case *S3Storage, *R2Storage, *MinIOStorage, *AzureStorage, *GCSStorage, *RackspaceStorage:
			return disk
		}
	}
	return sm.Default()
}

// Build returns a storage disk with custom configuration
func (sm *StorageManager) Build(config DiskConfig) (Storage, error) {
	return sm.createDisk(config)
}

// Global storage manager instance
var globalManager *StorageManager

// SetGlobalManager sets the global storage manager
func SetGlobalManager(manager *StorageManager) {
	globalManager = manager
}

// GetGlobalManager returns the global storage manager
func GetGlobalManager() *StorageManager {
	if globalManager == nil {
		manager, _ := NewStorageManager(nil)
		globalManager = manager
	}
	return globalManager
}

// Helper functions for global storage operations

// Disk returns a specific storage disk
func Disk(name string) Storage {
	return GetGlobalManager().Disk(name)
}

// Put stores content in the default disk
func Put(path string, contents []byte) error {
	return GetGlobalManager().Default().Put(path, contents)
}

// PutFile stores a file in the default disk
func PutFile(path string, file io.Reader) error {
	return GetGlobalManager().Default().PutFile(path, file)
}

// Get retrieves content from the default disk
func Get(path string) ([]byte, error) {
	return GetGlobalManager().Default().Get(path)
}

// Exists checks if a file exists in the default disk
func Exists(path string) (bool, error) {
	return GetGlobalManager().Default().Exists(path)
}

// Delete removes a file from the default disk
func Delete(path string) error {
	return GetGlobalManager().Default().Delete(path)
}

// URL generates a URL for a file in the default disk
func URL(path string) (string, error) {
	return GetGlobalManager().Default().URL(path)
}

// TemporaryURL generates a temporary URL for a file in the default disk
func TemporaryURL(path string, expiration time.Duration) (string, error) {
	return GetGlobalManager().Default().TemporaryURL(path, expiration)
}

// FileInfo represents file information
type FileInfo struct {
	Path         string    `json:"path"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	MimeType     string    `json:"mime_type"`
	Visibility   string    `json:"visibility,omitempty"`
}

// UploadedFile represents an uploaded file
type UploadedFile struct {
	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mime_type"`
	Path         string `json:"path"`
	Extension    string `json:"extension"`
}

// Store stores an uploaded file
func (uf *UploadedFile) Store(path string, disk ...string) (string, error) {
	diskName := "local"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	storage := Disk(diskName)
	file, err := os.Open(uf.Path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	storedPath := filepath.Join(path, uf.Filename)
	if err := storage.PutFile(storedPath, file); err != nil {
		return "", err
	}

	return storedPath, nil
}

// StoreAs stores an uploaded file with a custom name
func (uf *UploadedFile) StoreAs(path, name string, disk ...string) (string, error) {
	diskName := "local"
	if len(disk) > 0 {
		diskName = disk[0]
	}

	storage := Disk(diskName)
	file, err := os.Open(uf.Path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	storedPath := filepath.Join(path, name)
	if err := storage.PutFile(storedPath, file); err != nil {
		return "", err
	}

	return storedPath, nil
}

// StorePublicly stores an uploaded file publicly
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
	if err := storage.SetVisibility(storedPath, "public"); err != nil {
		return storedPath, err // Return path even if visibility setting fails
	}

	return storedPath, nil
}

// StorePubliclyAs stores an uploaded file publicly with a custom name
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
	if err := storage.SetVisibility(storedPath, "public"); err != nil {
		return storedPath, err // Return path even if visibility setting fails
	}

	return storedPath, nil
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
	return uf.Path != "" && uf.Size > 0
}

// Response represents a storage response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// StreamedResponse represents a streamed response
type StreamedResponse struct {
	Stream   io.ReadCloser `json:"-"`
	Filename string        `json:"filename"`
	MimeType string        `json:"mime_type"`
	Size     int64         `json:"size"`
}

// Close closes the streamed response
func (sr *StreamedResponse) Close() error {
	if sr.Stream != nil {
		return sr.Stream.Close()
	}
	return nil
}

// DirectoryListing represents a directory listing
type DirectoryListing struct {
	Path        string     `json:"path"`
	Files       []FileInfo `json:"files"`
	Directories []string   `json:"directories"`
}

// StorageEvent represents a storage event
type StorageEvent struct {
	Type      string                 `json:"type"`
	Path      string                 `json:"path"`
	Timestamp time.Time              `json:"timestamp"`
	Size      int64                  `json:"size,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// EventType constants
const (
	EventFileCreated = "file.created"
	EventFileUpdated = "file.updated"
	EventFileDeleted = "file.deleted"
	EventFileCopied  = "file.copied"
	EventFileMoved   = "file.moved"
	EventDirCreated  = "directory.created"
	EventDirDeleted  = "directory.deleted"
)

// EventHandler handles storage events
type EventHandler interface {
	Handle(event StorageEvent) error
}

// EventHandlerFunc is a function adapter for EventHandler
type EventHandlerFunc func(event StorageEvent) error

// Handle implements EventHandler
func (f EventHandlerFunc) Handle(event StorageEvent) error {
	return f(event)
}

// EventDispatcher dispatches storage events
type EventDispatcher struct {
	handlers map[string][]EventHandler
}

// NewEventDispatcher creates a new event dispatcher
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		handlers: make(map[string][]EventHandler),
	}
}

// Listen registers an event handler
func (ed *EventDispatcher) Listen(eventType string, handler EventHandler) {
	ed.handlers[eventType] = append(ed.handlers[eventType], handler)
}

// Dispatch dispatches an event
func (ed *EventDispatcher) Dispatch(event StorageEvent) {
	if handlers, exists := ed.handlers[event.Type]; exists {
		for _, handler := range handlers {
			go handler.Handle(event) // Handle events asynchronously
		}
	}
}

// Adapter provides a base implementation for storage adapters
type Adapter struct {
	config     DiskConfig
	dispatcher *EventDispatcher
}

// NewAdapter creates a new adapter
func NewAdapter(config DiskConfig) *Adapter {
	return &Adapter{
		config:     config,
		dispatcher: NewEventDispatcher(),
	}
}

// Config returns the adapter configuration
func (a *Adapter) Config() DiskConfig {
	return a.config
}

// Dispatcher returns the event dispatcher
func (a *Adapter) Dispatcher() *EventDispatcher {
	return a.dispatcher
}

// DispatchEvent dispatches a storage event
func (a *Adapter) DispatchEvent(eventType, path string, metadata map[string]interface{}) {
	event := StorageEvent{
		Type:      eventType,
		Path:      path,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	a.dispatcher.Dispatch(event)
}

// Visibility constants
const (
	VisibilityPublic  = "public"
	VisibilityPrivate = "private"
)

// StorageError represents a storage error
type StorageError struct {
	Op   string
	Path string
	Err  error
}

func (e *StorageError) Error() string {
	return fmt.Sprintf("storage %s %s: %v", e.Op, e.Path, e.Err)
}

// Unwrap returns the underlying error
func (e *StorageError) Unwrap() error {
	return e.Err
}

// Common error types
var (
	ErrNotFound     = fmt.Errorf("file not found")
	ErrNotSupported = fmt.Errorf("operation not supported")
	ErrInvalidPath  = fmt.Errorf("invalid path")
	ErrAccessDenied = fmt.Errorf("access denied")
)

// Helper functions

// IsNotFound checks if an error is a not found error
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	return err == ErrNotFound || os.IsNotExist(err)
}

// IsPermissionDenied checks if an error is a permission denied error
func IsPermissionDenied(err error) bool {
	if err == nil {
		return false
	}
	return err == ErrAccessDenied || os.IsPermission(err)
}

// NormalizePath normalizes a file path
func NormalizePath(path string) string {
	return filepath.Clean(path)
}

// ValidatePath validates a file path
func ValidatePath(path string) error {
	if path == "" {
		return ErrInvalidPath
	}

	// Check for path traversal attempts
	if filepath.IsAbs(path) {
		return ErrInvalidPath
	}

	cleanPath := filepath.Clean(path)
	if cleanPath != path {
		return ErrInvalidPath
	}

	return nil
}

// Context keys for storage operations
type contextKey string

const (
	ContextKeyTimeout    contextKey = "timeout"
	ContextKeyRetry      contextKey = "retry"
	ContextKeyMetadata   contextKey = "metadata"
	ContextKeyVisibility contextKey = "visibility"
)

// WithTimeout adds timeout to context
func WithTimeout(ctx context.Context, timeout time.Duration) context.Context {
	return context.WithValue(ctx, ContextKeyTimeout, timeout)
}

// WithRetry adds retry count to context
func WithRetry(ctx context.Context, retry int) context.Context {
	return context.WithValue(ctx, ContextKeyRetry, retry)
}

// WithMetadata adds metadata to context
func WithMetadata(ctx context.Context, metadata map[string]interface{}) context.Context {
	return context.WithValue(ctx, ContextKeyMetadata, metadata)
}

// WithVisibility adds visibility to context
func WithVisibility(ctx context.Context, visibility string) context.Context {
	return context.WithValue(ctx, ContextKeyVisibility, visibility)
}

// GetTimeout gets timeout from context
func GetTimeout(ctx context.Context) time.Duration {
	if timeout, ok := ctx.Value(ContextKeyTimeout).(time.Duration); ok {
		return timeout
	}
	return 30 * time.Second // Default timeout
}

// GetRetry gets retry count from context
func GetRetry(ctx context.Context) int {
	if retry, ok := ctx.Value(ContextKeyRetry).(int); ok {
		return retry
	}
	return 3 // Default retry count
}

// GetMetadata gets metadata from context
func GetMetadata(ctx context.Context) map[string]interface{} {
	if metadata, ok := ctx.Value(ContextKeyMetadata).(map[string]interface{}); ok {
		return metadata
	}
	return nil
}

// GetVisibility gets visibility from context
func GetVisibility(ctx context.Context) string {
	if visibility, ok := ctx.Value(ContextKeyVisibility).(string); ok {
		return visibility
	}
	return VisibilityPrivate // Default visibility
}
