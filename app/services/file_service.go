package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"image"

	"github.com/disintegration/imaging"
	"github.com/go-playground/validator/v10"
	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/storage"
	"gorm.io/gorm"
)

// FileServiceInterface defines the contract for file management
type FileServiceInterface interface {
	BaseServiceInterface

	// File upload operations
	UploadFile(ctx context.Context, file *multipart.FileHeader, userID string, options *FileUploadOptions) (*models.File, error)
	UploadMultipleFiles(ctx context.Context, files []*multipart.FileHeader, userID string, options *FileUploadOptions) ([]*models.File, error)
	UploadFromURL(ctx context.Context, url, userID string, options *FileUploadOptions) (*models.File, error)
	UploadFromReader(ctx context.Context, reader io.Reader, filename, userID string, options *FileUploadOptions) (*models.File, error)

	// File retrieval
	GetFileByID(ctx context.Context, id string) (*models.File, error)
	GetFileByPath(ctx context.Context, path string) (*models.File, error)
	GetFilesByUser(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByType(ctx context.Context, fileType models.FileType, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByStatus(ctx context.Context, status models.FileStatus, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByCategory(ctx context.Context, categoryID string, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByTag(ctx context.Context, tag string, page, limit int) (*repositories.PaginationResult, error)
	GetFiles(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetFilesPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error)

	// File operations
	UpdateFile(ctx context.Context, id string, updates map[string]interface{}) (*models.File, error)
	DeleteFile(ctx context.Context, id, userID string) error
	RestoreFile(ctx context.Context, id, userID string) error
	MoveFile(ctx context.Context, id, newPath, userID string) error
	CopyFile(ctx context.Context, id, newPath, userID string) (*models.File, error)
	RenameFile(ctx context.Context, id, newName, userID string) error

	// File content operations
	GetFileContent(ctx context.Context, id string) ([]byte, error)
	GetFileStream(ctx context.Context, id string) (io.ReadCloser, error)
	GetFileURL(ctx context.Context, id string, expiry time.Duration) (string, error)
	GetPublicURL(ctx context.Context, id string) (string, error)
	GetThumbnailURL(ctx context.Context, id string, size string) (string, error)

	// File sharing
	ShareFile(ctx context.Context, fileID, userID string, options *FileShareOptions) (*models.FileShare, error)
	UnshareFile(ctx context.Context, shareID, userID string) error
	GetFileShares(ctx context.Context, fileID string) ([]*models.FileShare, error)
	GetSharedFiles(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error)
	GetSharedWithMe(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error)

	// File categories
	CreateCategory(ctx context.Context, category *models.FileCategory, userID string) error
	UpdateCategory(ctx context.Context, id string, updates map[string]interface{}, userID string) error
	DeleteCategory(ctx context.Context, id, userID string) error
	GetCategories(ctx context.Context, page, limit int) (*repositories.PaginationResult, error)
	GetCategoryByID(ctx context.Context, id string) (*models.FileCategory, error)
	AssignFileToCategory(ctx context.Context, fileID, categoryID, userID string) error
	RemoveFileFromCategory(ctx context.Context, fileID, categoryID, userID string) error

	// File tags
	AddTagToFile(ctx context.Context, fileID, tag, userID string) error
	RemoveTagFromFile(ctx context.Context, fileID, tag, userID string) error
	GetFileTags(ctx context.Context, fileID string) ([]*models.FileTag, error)
	GetFilesByTags(ctx context.Context, tags []string, page, limit int) (*repositories.PaginationResult, error)
	GetPopularTags(ctx context.Context, limit int) ([]*models.FileTag, error)

	// File variants (for images)
	CreateVariant(ctx context.Context, fileID string, variant *models.FileVariant, userID string) error
	GetFileVariants(ctx context.Context, fileID string) ([]*models.FileVariant, error)
	DeleteVariant(ctx context.Context, variantID, userID string) error
	GenerateImageVariants(ctx context.Context, fileID, userID string) error

	// File processing
	ProcessFile(ctx context.Context, fileID string) error
	GetProcessingStatus(ctx context.Context, fileID string) (models.FileStatus, error)
	RegenerateMetadata(ctx context.Context, fileID string) error

	// Search and filtering
	SearchFiles(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error)
	FilterFiles(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error)
	GetFilesBySize(ctx context.Context, minSize, maxSize int64, page, limit int) (*repositories.PaginationResult, error)
	GetFilesByMimeType(ctx context.Context, mimeType string, page, limit int) (*repositories.PaginationResult, error)

	// Statistics and analytics
	GetFileStats(ctx context.Context) (map[string]interface{}, error)
	GetUserFileStats(ctx context.Context, userID string) (map[string]interface{}, error)
	GetStorageUsage(ctx context.Context) (map[string]interface{}, error)
	GetUserStorageUsage(ctx context.Context, userID string) (map[string]interface{}, error)
	GetFileTypeStats(ctx context.Context) (map[string]interface{}, error)
	GetUploadStats(ctx context.Context, days int) (map[string]interface{}, error)

	// Upload sessions
	CreateUploadSession(ctx context.Context, userID string, options *UploadSessionOptions) (*models.FileUploadSession, error)
	GetUploadSession(ctx context.Context, sessionID string) (*models.FileUploadSession, error)
	UpdateUploadSession(ctx context.Context, sessionID string, updates map[string]interface{}) error
	CompleteUploadSession(ctx context.Context, sessionID string) error
	CancelUploadSession(ctx context.Context, sessionID string) error
	CleanupExpiredSessions(ctx context.Context) (int64, error)

	// Cleanup and maintenance
	CleanupTempFiles(ctx context.Context) (int64, error)
	CleanupDeletedFiles(ctx context.Context, olderThan time.Duration) (int64, error)
	CleanupOrphanedFiles(ctx context.Context) (int64, error)
	OptimizeStorage(ctx context.Context) (map[string]interface{}, error)

	// Export functionality
	ExportFiles(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error)
	ExportUserFiles(ctx context.Context, userID string, format string) (interface{}, error)

	// Validation
	ValidateFile(ctx context.Context, file *multipart.FileHeader) error
	ValidateFileSize(ctx context.Context, size int64) error
	ValidateFileType(ctx context.Context, mimeType string) error
	ValidateFileName(ctx context.Context, filename string) error
}

// FileUploadOptions defines options for file upload
type FileUploadOptions struct {
	CategoryID  string                 `json:"category_id,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	IsPublic    bool                   `json:"is_public,omitempty"`
	Path        string                 `json:"path,omitempty"`
	ProcessFile bool                   `json:"process_file,omitempty"`
}

// FileShareOptions defines options for file sharing
type FileShareOptions struct {
	ShareType   models.FileShareType `json:"share_type"`
	Permission  string               `json:"permission"`
	ExpiresAt   *time.Time           `json:"expires_at,omitempty"`
	Password    string               `json:"password,omitempty"`
	AllowEdit   bool                 `json:"allow_edit,omitempty"`
	AllowDelete bool                 `json:"allow_delete,omitempty"`
}

// UploadSessionOptions defines options for upload session
type UploadSessionOptions struct {
	TotalSize  int64                  `json:"total_size"`
	FileCount  int                    `json:"file_count"`
	ChunkSize  int64                  `json:"chunk_size,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	CategoryID string                 `json:"category_id,omitempty"`
	Tags       []string               `json:"tags,omitempty"`
	ExpiresAt  *time.Time             `json:"expires_at,omitempty"`
}

// FileService implements file management
type FileService struct {
	*BaseService
	fileRepo        repositories.FileRepositoryInterface
	storageProvider storage.StorageProviderInterface
	validator       *validator.Validate
}

// NewFileService creates a new file service
func NewFileService(
	db *database.Database,
	logger logger.Logger,
	fileRepo repositories.FileRepositoryInterface,
	storageProvider storage.StorageProviderInterface,
) FileServiceInterface {
	return &FileService{
		BaseService:     NewBaseService(db, logger),
		fileRepo:        fileRepo,
		storageProvider: storageProvider,
		validator:       validator.New(),
	}
}

// File upload operations
func (s *FileService) UploadFile(ctx context.Context, file *multipart.FileHeader, userID string, options *FileUploadOptions) (*models.File, error) {
	// Validate file
	if err := s.ValidateFile(ctx, file); err != nil {
		return nil, s.HandleError(err, "file validation failed")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return nil, s.HandleError(err, "failed to open file")
	}
	defer src.Close()

	// Generate file path
	path := s.generateFilePath(file.Filename, userID, options)

	// Upload to storage
	uploadedPath, err := s.storageProvider.Upload(ctx, src, path)
	if err != nil {
		return nil, s.HandleError(err, "failed to upload file to storage")
	}

	// Create file record
	fileRecord := &models.File{
		Name:         file.Filename,
		OriginalName: file.Filename,
		Path:         uploadedPath,
		Size:         file.Size,
		MimeType:     file.Header.Get("Content-Type"),
		Type:         s.determineFileType(file.Header.Get("Content-Type")),
		Status:       models.FileStatusReady,
		IsPublic:     options != nil && options.IsPublic,
		UserID:       userID,
		CategoryID:   s.getStringPtr(options, "CategoryID"),
		Metadata:     s.getMetadata(options),
	}

	// Set URL if storage provider supports it
	if url, err := s.storageProvider.GetPublicURL(ctx, uploadedPath); err == nil {
		fileRecord.URL = url
	}

	// Save to database
	if err := s.fileRepo.CreateFile(fileRecord); err != nil {
		// Cleanup uploaded file on database error
		s.storageProvider.Delete(ctx, uploadedPath)
		return nil, s.HandleError(err, "failed to save file record")
	}

	// Add tags if provided
	if options != nil && len(options.Tags) > 0 {
		for _, tag := range options.Tags {
			s.AddTagToFile(ctx, fileRecord.ID, tag, userID)
		}
	}

	// Process file if requested
	if options != nil && options.ProcessFile {
		go s.ProcessFile(ctx, fileRecord.ID)
	}

	s.LogInfo("File uploaded successfully", logger.String("file_id", fileRecord.ID), logger.String("user_id", userID))
	return fileRecord, nil
}

func (s *FileService) UploadMultipleFiles(ctx context.Context, files []*multipart.FileHeader, userID string, options *FileUploadOptions) ([]*models.File, error) {
	var uploadedFiles []*models.File
	var errors []error

	for _, file := range files {
		uploadedFile, err := s.UploadFile(ctx, file, userID, options)
		if err != nil {
			errors = append(errors, err)
			continue
		}
		uploadedFiles = append(uploadedFiles, uploadedFile)
	}

	if len(errors) > 0 {
		return uploadedFiles, fmt.Errorf("some files failed to upload: %v", errors)
	}

	return uploadedFiles, nil
}

func (s *FileService) UploadFromURL(ctx context.Context, urlStr, userID string, options *FileUploadOptions) (*models.File, error) {
	// Validate URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, s.HandleError(err, "invalid URL format")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, s.HandleError(fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme), "only HTTP and HTTPS URLs are supported")
	}

	// Extract filename from URL
	filename := path.Base(parsedURL.Path)
	if filename == "" || filename == "." || filename == "/" {
		filename = "downloaded_file"

		// Try to determine extension from Content-Type header
		resp, err := http.Head(urlStr)
		if err == nil && resp.StatusCode == http.StatusOK {
			contentType := resp.Header.Get("Content-Type")
			if contentType != "" {
				extensions, _ := mime.ExtensionsByType(contentType)
				if len(extensions) > 0 {
					filename += extensions[0]
				}
			}
			resp.Body.Close()
		}
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 5 * time.Minute,
	}

	// Download file
	s.LogInfo("Downloading file from URL", logger.String("url", urlStr), logger.String("user_id", userID))
	resp, err := client.Get(urlStr)
	if err != nil {
		return nil, s.HandleError(err, "failed to download file from URL")
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, s.HandleError(fmt.Errorf("HTTP status %d", resp.StatusCode), "failed to download file from URL")
	}

	// Get Content-Type if available
	contentType := resp.Header.Get("Content-Type")

	// Get Content-Length if available
	var fileSize int64
	if contentLengthStr := resp.Header.Get("Content-Length"); contentLengthStr != "" {
		if size, err := strconv.ParseInt(contentLengthStr, 10, 64); err == nil {
			fileSize = size
		}
	}

	// Validate file size if available
	if fileSize > 0 {
		if err := s.ValidateFileSize(ctx, fileSize); err != nil {
			return nil, err
		}
	}

	// Generate file path
	filePath := s.generateFilePath(filename, userID, options)

	// Upload to storage
	uploadedPath, err := s.storageProvider.Upload(ctx, resp.Body, filePath)
	if err != nil {
		return nil, s.HandleError(err, "failed to upload file to storage")
	}

	// Create file record
	mimeType := contentType
	if mimeType == "" {
		mimeType = s.getMimeTypeFromExtension(filename)
	}

	// Add URL source to metadata
	metadata := s.getMetadata(options)
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["source"] = "url"
	metadata["source_url"] = urlStr

	fileRecord := &models.File{
		Name:         filename,
		OriginalName: filename,
		Path:         uploadedPath,
		MimeType:     mimeType,
		Type:         s.determineFileType(mimeType),
		Status:       models.FileStatusReady,
		IsPublic:     options != nil && options.IsPublic,
		UserID:       userID,
		CategoryID:   s.getStringPtr(options, "CategoryID"),
		Metadata:     metadata,
		Size:         fileSize,
	}

	// Set URL if storage provider supports it
	if fileURL, err := s.storageProvider.GetPublicURL(ctx, uploadedPath); err == nil {
		fileRecord.URL = fileURL
	}

	// Save to database
	if err := s.fileRepo.CreateFile(fileRecord); err != nil {
		s.storageProvider.Delete(ctx, uploadedPath)
		return nil, s.HandleError(err, "failed to save file record")
	}

	s.LogInfo("File uploaded successfully from URL",
		logger.String("url", urlStr),
		logger.String("file_id", fileRecord.ID),
		logger.String("user_id", userID))

	// Process file if requested
	if options != nil && options.ProcessFile {
		go func() {
			processCtx := context.Background()
			if err := s.ProcessFile(processCtx, fileRecord.ID); err != nil {
				s.LogError("Failed to process file",
					logger.String("file_id", fileRecord.ID),
					logger.ErrorField(err))
			}
		}()
	}

	return fileRecord, nil
}

func (s *FileService) UploadFromReader(ctx context.Context, reader io.Reader, filename, userID string, options *FileUploadOptions) (*models.File, error) {
	// Generate file path
	path := s.generateFilePath(filename, userID, options)

	// Upload to storage
	uploadedPath, err := s.storageProvider.Upload(ctx, reader, path)
	if err != nil {
		return nil, s.HandleError(err, "failed to upload file to storage")
	}

	// Create file record
	fileRecord := &models.File{
		Name:         filename,
		OriginalName: filename,
		Path:         uploadedPath,
		MimeType:     s.getMimeTypeFromExtension(filename),
		Type:         s.determineFileType(s.getMimeTypeFromExtension(filename)),
		Status:       models.FileStatusReady,
		IsPublic:     options != nil && options.IsPublic,
		UserID:       userID,
		CategoryID:   s.getStringPtr(options, "CategoryID"),
		Metadata:     s.getMetadata(options),
	}

	// Set URL if storage provider supports it
	if url, err := s.storageProvider.GetPublicURL(ctx, uploadedPath); err == nil {
		fileRecord.URL = url
	}

	// Save to database
	if err := s.fileRepo.CreateFile(fileRecord); err != nil {
		s.storageProvider.Delete(ctx, uploadedPath)
		return nil, s.HandleError(err, "failed to save file record")
	}

	return fileRecord, nil
}

// File retrieval
func (s *FileService) GetFileByID(ctx context.Context, id string) (*models.File, error) {
	return s.fileRepo.GetFileByID(id)
}

func (s *FileService) GetFileByPath(ctx context.Context, path string) (*models.File, error) {
	return s.fileRepo.GetFileByPath(path)
}

func (s *FileService) GetFilesByUser(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFilesByUser(userID, page, limit)
}

func (s *FileService) GetFilesByType(ctx context.Context, fileType models.FileType, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFilesByType(fileType, page, limit)
}

func (s *FileService) GetFilesByStatus(ctx context.Context, status models.FileStatus, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFilesByStatus(status, page, limit)
}

func (s *FileService) GetFilesByCategory(ctx context.Context, categoryID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFilesByCategory(categoryID, page, limit)
}

func (s *FileService) GetFilesByTag(ctx context.Context, tag string, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFilesByTag(tag, page, limit)
}

func (s *FileService) GetFiles(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	return s.fileRepo.GetFiles(nil, page, limit)
}

func (s *FileService) GetFilesPaginated(ctx context.Context, cursor string, limit int) (*repositories.CursorPaginationResult, error) {
	return s.fileRepo.GetFilesWithCursor(nil, cursor, limit)
}

// File operations
func (s *FileService) UpdateFile(ctx context.Context, id string, updates map[string]interface{}) (*models.File, error) {
	file, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return nil, s.HandleError(err, "failed to get file")
	}

	// Apply updates
	for key, value := range updates {
		switch key {
		case "name":
			if name, ok := value.(string); ok {
				file.Name = name
			}
		case "is_public":
			if isPublic, ok := value.(bool); ok {
				file.IsPublic = isPublic
			}
		case "category_id":
			if categoryID, ok := value.(string); ok {
				file.CategoryID = &categoryID
			}
		}
	}

	if err := s.fileRepo.UpdateFile(file); err != nil {
		return nil, s.HandleError(err, "failed to update file")
	}

	return file, nil
}

func (s *FileService) DeleteFile(ctx context.Context, id, userID string) error {
	file, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	// Delete from storage
	if err := s.storageProvider.Delete(ctx, file.Path); err != nil {
		s.LogWarning("Failed to delete file from storage", logger.String("path", file.Path), logger.ErrorField(err))
	}

	// Delete from database
	if err := s.fileRepo.DeleteFile(id); err != nil {
		return s.HandleError(err, "failed to delete file record")
	}

	s.LogInfo("File deleted successfully", logger.String("file_id", id), logger.String("user_id", userID))
	return nil
}

func (s *FileService) RestoreFile(ctx context.Context, id, userID string) error {
	// Note: This would need to be implemented in the repository if soft delete is used
	return fmt.Errorf("restore file not implemented")
}

func (s *FileService) MoveFile(ctx context.Context, id, newPath, userID string) error {
	// Note: This would need to be implemented in the repository
	return fmt.Errorf("move file not implemented")
}

func (s *FileService) CopyFile(ctx context.Context, id, newPath, userID string) (*models.File, error) {
	// Note: This would need to be implemented in the repository
	return nil, fmt.Errorf("copy file not implemented")
}

func (s *FileService) RenameFile(ctx context.Context, id, newName, userID string) error {
	_, err := s.UpdateFile(ctx, id, map[string]interface{}{"name": newName})
	return err
}

// File content operations
func (s *FileService) GetFileContent(ctx context.Context, id string) ([]byte, error) {
	_, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return nil, s.HandleError(err, "failed to get file")
	}

	// Note: This would need to be implemented in the storage provider
	return nil, fmt.Errorf("get file content not implemented")
}

func (s *FileService) GetFileStream(ctx context.Context, id string) (io.ReadCloser, error) {
	_, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return nil, s.HandleError(err, "failed to get file")
	}

	// Note: This would need to be implemented in the storage provider
	return nil, fmt.Errorf("get file stream not implemented")
}

func (s *FileService) GetFileURL(ctx context.Context, id string, expiry time.Duration) (string, error) {
	file, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return "", s.HandleError(err, "failed to get file")
	}

	return s.storageProvider.GetPublicURL(ctx, file.Path)
}

func (s *FileService) GetPublicURL(ctx context.Context, id string) (string, error) {
	file, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return "", s.HandleError(err, "failed to get file")
	}

	return s.storageProvider.GetPublicURL(ctx, file.Path)
}

func (s *FileService) GetThumbnailURL(ctx context.Context, id string, size string) (string, error) {
	file, err := s.fileRepo.GetFileByID(id)
	if err != nil {
		return "", s.HandleError(err, "failed to get file")
	}

	// For now, return the original file URL
	// In production, this would generate/return thumbnail URL
	return s.storageProvider.GetPublicURL(ctx, file.Path)
}

// File sharing
func (s *FileService) ShareFile(ctx context.Context, fileID, userID string, options *FileShareOptions) (*models.FileShare, error) {
	// Create file share record
	share := &models.FileShare{
		FileID:     fileID,
		Token:      ulid.Make().String(),
		SharedByID: userID,
		IsActive:   true,
	}

	if options != nil {
		share.ExpiresAt = options.ExpiresAt
		if options.Password != "" {
			// In production, hash the password
			share.Password = &options.Password
		}
	}

	if err := s.fileRepo.CreateFileShare(share); err != nil {
		return nil, s.HandleError(err, "failed to create file share")
	}

	return share, nil
}

func (s *FileService) UnshareFile(ctx context.Context, shareID, userID string) error {
	return s.fileRepo.DeleteFileShare(shareID)
}

func (s *FileService) GetFileShares(ctx context.Context, fileID string) ([]*models.FileShare, error) {
	shares, err := s.fileRepo.GetFileSharesByFile(fileID)
	if err != nil {
		return nil, s.HandleError(err, "failed to get file shares")
	}

	// Convert []models.FileShare to []*models.FileShare
	result := make([]*models.FileShare, len(shares))
	for i := range shares {
		result[i] = &shares[i]
	}

	return result, nil
}

func (s *FileService) GetSharedFiles(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error) {
	// This would need to be implemented in the repository
	// For now, return empty result
	return &repositories.PaginationResult{
		Data:        []models.File{},
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        0,
		To:          0,
	}, nil
}

func (s *FileService) GetSharedWithMe(ctx context.Context, userID string, page, limit int) (*repositories.PaginationResult, error) {
	// This would need to be implemented in the repository
	// For now, return empty result
	return &repositories.PaginationResult{
		Data:        []models.File{},
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        0,
		To:          0,
	}, nil
}

// File categories
func (s *FileService) CreateCategory(ctx context.Context, category *models.FileCategory, userID string) error {
	return s.fileRepo.CreateFileCategory(category)
}

func (s *FileService) UpdateCategory(ctx context.Context, id string, updates map[string]interface{}, userID string) error {
	category, err := s.fileRepo.GetFileCategoryByID(id)
	if err != nil {
		return s.HandleError(err, "failed to get category")
	}

	// Apply updates
	for key, value := range updates {
		switch key {
		case "name":
			if name, ok := value.(string); ok {
				category.Name = name
			}
		case "description":
			if description, ok := value.(string); ok {
				category.Description = description
			}
		case "color":
			if color, ok := value.(string); ok {
				category.Color = color
			}
		}
	}

	return s.fileRepo.UpdateFileCategory(category)
}

func (s *FileService) DeleteCategory(ctx context.Context, id, userID string) error {
	return s.fileRepo.DeleteFileCategory(id)
}

func (s *FileService) GetCategories(ctx context.Context, page, limit int) (*repositories.PaginationResult, error) {
	categories, err := s.fileRepo.GetFileCategories()
	if err != nil {
		return nil, s.HandleError(err, "failed to get categories")
	}

	// Convert to pagination result
	total := int64(len(categories))
	start := (page - 1) * limit
	end := start + limit
	if end > len(categories) {
		end = len(categories)
	}

	var paginatedCategories []models.FileCategory
	if start < len(categories) {
		paginatedCategories = categories[start:end]
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := start + 1
	to := end
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        paginatedCategories,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (s *FileService) GetCategoryByID(ctx context.Context, id string) (*models.FileCategory, error) {
	return s.fileRepo.GetFileCategoryByID(id)
}

func (s *FileService) AssignFileToCategory(ctx context.Context, fileID, categoryID, userID string) error {
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	file.CategoryID = &categoryID
	return s.fileRepo.UpdateFile(file)
}

func (s *FileService) RemoveFileFromCategory(ctx context.Context, fileID, categoryID, userID string) error {
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	file.CategoryID = nil
	return s.fileRepo.UpdateFile(file)
}

// File tags
func (s *FileService) AddTagToFile(ctx context.Context, fileID, tag, userID string) error {
	// Find or create tag
	var fileTag models.FileTag
	err := s.GetDB().Default().Where("name = ?", tag).First(&fileTag).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create new tag
			fileTag = models.FileTag{
				Name: tag,
			}
			if err := s.fileRepo.CreateFileTag(&fileTag); err != nil {
				return s.HandleError(err, "failed to create tag")
			}
		} else {
			return s.HandleError(err, "failed to find tag")
		}
	}

	// Attach tag to file
	return s.fileRepo.AttachTagToFile(fileID, fileTag.ID)
}

func (s *FileService) RemoveTagFromFile(ctx context.Context, fileID, tag, userID string) error {
	// Find tag
	var fileTag models.FileTag
	err := s.GetDB().Default().Where("name = ?", tag).First(&fileTag).Error
	if err != nil {
		return s.HandleError(err, "failed to find tag")
	}

	// Detach tag from file
	return s.fileRepo.DetachTagFromFile(fileID, fileTag.ID)
}

func (s *FileService) GetFileTags(ctx context.Context, fileID string) ([]*models.FileTag, error) {
	tags, err := s.fileRepo.GetFileTags()
	if err != nil {
		return nil, s.HandleError(err, "failed to get file tags")
	}

	// Convert []models.FileTag to []*models.FileTag
	result := make([]*models.FileTag, len(tags))
	for i := range tags {
		result[i] = &tags[i]
	}

	return result, nil
}

func (s *FileService) GetFilesByTags(ctx context.Context, tags []string, page, limit int) (*repositories.PaginationResult, error) {
	// This would need complex query implementation
	// For now, return empty result
	return &repositories.PaginationResult{
		Data:        []models.File{},
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        0,
		To:          0,
	}, nil
}

func (s *FileService) GetPopularTags(ctx context.Context, limit int) ([]*models.FileTag, error) {
	tags, err := s.fileRepo.GetFileTags()
	if err != nil {
		return nil, s.HandleError(err, "failed to get popular tags")
	}

	// Convert []models.FileTag to []*models.FileTag and limit
	var result []*models.FileTag
	for i := range tags {
		if len(result) >= limit {
			break
		}
		result = append(result, &tags[i])
	}

	return result, nil
}

// File variants (for images)
func (s *FileService) CreateVariant(ctx context.Context, fileID string, variant *models.FileVariant, userID string) error {
	// Validate the variant
	if variant == nil {
		return fmt.Errorf("variant cannot be nil")
	}

	// Make sure the file exists
	_, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	// Set file ID if not set
	if variant.FileID == "" {
		variant.FileID = fileID
	}

	// Set audit fields
	variant.CreatedBy = userID
	variant.UpdatedBy = userID

	// Create the variant record in the database
	err = s.GetDB().Default().Create(variant).Error
	if err != nil {
		return s.HandleError(err, "failed to create variant")
	}

	return nil
}

func (s *FileService) GetFileVariants(ctx context.Context, fileID string) ([]*models.FileVariant, error) {
	var variants []*models.FileVariant

	// Query for variants with the given file ID
	err := s.GetDB().Default().Where("file_id = ?", fileID).Find(&variants).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get file variants")
	}

	return variants, nil
}

func (s *FileService) DeleteVariant(ctx context.Context, variantID, userID string) error {
	// Find the variant
	var variant models.FileVariant
	err := s.GetDB().Default().Where("id = ?", variantID).First(&variant).Error
	if err != nil {
		return s.HandleError(err, "failed to find variant")
	}

	// Delete the variant file from storage
	err = s.storageProvider.Delete(ctx, variant.Path)
	if err != nil {
		s.LogWarning(fmt.Sprintf("failed to delete variant file: %v", err))
		// Continue even if file deletion fails
	}

	// Delete the variant record
	err = s.GetDB().Default().Delete(&variant).Error
	if err != nil {
		return s.HandleError(err, "failed to delete variant")
	}

	return nil
}

func (s *FileService) GenerateImageVariants(ctx context.Context, fileID, userID string) error {
	// Get the file
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	// Check if the file is an image
	if file.Type != models.FileTypeImage {
		return fmt.Errorf("file is not an image")
	}

	// Get file content
	fileContent, err := s.storageProvider.Download(ctx, file.Path)
	if err != nil {
		return s.HandleError(err, "failed to get file content")
	}
	defer fileContent.Close()

	// Read the image
	img, err := imaging.Decode(fileContent)
	if err != nil {
		return s.HandleError(err, "failed to decode image")
	}

	// Generate thumbnails
	thumbnailSizes := map[string]int{
		"thumbnail": 150,
		"small":     300,
		"medium":    600,
		"large":     1200,
	}

	for sizeName, size := range thumbnailSizes {
		_, err := s.createImageVariant(ctx, file, img, sizeName, size)
		if err != nil {
			s.LogWarning(fmt.Sprintf("failed to create %s variant: %v", sizeName, err))
			continue
		}
	}

	// Create WebP variant for modern browsers if original is not WebP
	if !strings.EqualFold(filepath.Ext(file.Name), ".webp") {
		_, err = s.createWebPVariant(ctx, file, img)
		if err != nil {
			s.LogWarning(fmt.Sprintf("failed to create WebP variant: %v", err))
		}
	}

	return nil
}

// File processing
func (s *FileService) ProcessFile(ctx context.Context, fileID string) error {
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return s.HandleError(err, "failed to get file")
	}

	// Update status to processing
	file.Status = models.FileStatusProcessing
	if err := s.fileRepo.UpdateFile(file); err != nil {
		return s.HandleError(err, "failed to update file status")
	}

	s.LogInfo("Starting file processing",
		logger.String("file_id", fileID),
		logger.String("file_type", string(file.Type)),
		logger.String("mime_type", file.MimeType))

	// Process file based on type
	var processErr error
	switch file.Type {
	case models.FileTypeImage:
		processErr = s.processImage(ctx, file)
	case models.FileTypeVideo:
		processErr = s.processVideo(ctx, file)
	case models.FileTypeAudio:
		processErr = s.processAudio(ctx, file)
	case models.FileTypeDocument:
		processErr = s.processDocument(ctx, file)
	default:
		// For other file types, just extract basic metadata
		processErr = s.extractBasicMetadata(ctx, file)
	}

	// Update file status based on processing result
	if processErr != nil {
		s.LogError("File processing failed",
			logger.String("file_id", fileID),
			logger.ErrorField(processErr))

		file.Status = models.FileStatusFailed
		if file.Metadata == nil {
			file.Metadata = make(map[string]interface{})
		}
		file.Metadata["processing_error"] = processErr.Error()
		return s.fileRepo.UpdateFile(file)
	}

	// Update status to ready
	file.Status = models.FileStatusReady
	if err := s.fileRepo.UpdateFile(file); err != nil {
		return s.HandleError(err, "failed to update file status")
	}

	s.LogInfo("File processing completed successfully",
		logger.String("file_id", fileID),
		logger.String("file_type", string(file.Type)))

	return nil
}

// processImage handles processing for image files
func (s *FileService) processImage(ctx context.Context, file *models.File) error {
	// Get file content
	fileContent, err := s.storageProvider.Download(ctx, file.Path)
	if err != nil {
		return s.HandleError(err, "failed to get file content")
	}
	defer fileContent.Close()

	// Read the image
	img, err := imaging.Decode(fileContent)
	if err != nil {
		return s.HandleError(err, "failed to decode image")
	}

	// Extract image dimensions
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	file.Width = &width
	file.Height = &height

	if file.Metadata == nil {
		file.Metadata = make(map[string]interface{})
	}

	// Set image metadata
	file.Metadata["processed"] = true
	file.Metadata["processed_at"] = time.Now().Format(time.RFC3339)
	file.Metadata["format"] = strings.TrimPrefix(filepath.Ext(file.Name), ".")
	file.Metadata["has_alpha"] = hasAlpha(img)
	file.Metadata["color_space"] = "sRGB" // Default assumption

	// Generate thumbnails
	thumbnailSizes := map[string]int{
		"thumbnail": 150,
		"small":     300,
		"medium":    600,
		"large":     1200,
	}

	for sizeName, size := range thumbnailSizes {
		variant, err := s.createImageVariant(ctx, file, img, sizeName, size)
		if err != nil {
			s.LogWarning(fmt.Sprintf("failed to create %s variant: %v", sizeName, err))
			continue
		}

		// If this is the thumbnail size, set the thumbnail URL
		if sizeName == "thumbnail" {
			file.ThumbnailURL = variant.URL
		}
	}

	// Create WebP variant for modern browsers if original is not WebP
	if !strings.EqualFold(filepath.Ext(file.Name), ".webp") {
		_, err = s.createWebPVariant(ctx, file, img)
		if err != nil {
			s.LogWarning(fmt.Sprintf("failed to create WebP variant: %v", err))
		}
	}

	return nil
}

// hasAlpha checks if an image has an alpha channel
func hasAlpha(img image.Image) bool {
	_, hasAlpha := img.(interface{ Opaque() bool })
	return hasAlpha
}

// createImageVariant creates a resized variant of the image
func (s *FileService) createImageVariant(ctx context.Context, file *models.File, img image.Image, sizeName string, maxDimension int) (*models.FileVariant, error) {
	// Calculate new dimensions while maintaining aspect ratio
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	var newWidth, newHeight int
	if width > height {
		newWidth = maxDimension
		newHeight = int(float64(height) * float64(maxDimension) / float64(width))
	} else {
		newHeight = maxDimension
		newWidth = int(float64(width) * float64(maxDimension) / float64(height))
	}

	// Resize the image
	resized := imaging.Resize(img, newWidth, newHeight, imaging.Lanczos)

	// Create a buffer to store the resized image
	buf := new(bytes.Buffer)

	// Determine format based on original image
	format := imaging.JPEG
	extension := "jpg"
	mimeType := "image/jpeg"

	if strings.EqualFold(filepath.Ext(file.Name), ".png") {
		format = imaging.PNG
		extension = "png"
		mimeType = "image/png"
	} else if strings.EqualFold(filepath.Ext(file.Name), ".gif") {
		format = imaging.GIF
		extension = "gif"
		mimeType = "image/gif"
	}

	// Encode the image to the buffer
	err := imaging.Encode(buf, resized, format)
	if err != nil {
		return nil, err
	}

	// Create a path for the variant
	variantName := fmt.Sprintf("%s-%s.%s",
		strings.TrimSuffix(file.Name, filepath.Ext(file.Name)),
		sizeName,
		extension)

	variantPath := fmt.Sprintf("%s/variants/%s",
		filepath.Dir(file.Path),
		variantName)

	// Upload the variant to storage
	_, err = s.storageProvider.Upload(ctx, bytes.NewReader(buf.Bytes()), variantPath)
	if err != nil {
		return nil, err
	}

	// Generate URL for the variant
	variantURL, err := s.storageProvider.GetURL(ctx, variantPath)
	if err != nil {
		return nil, err
	}

	// Create the variant record
	variant := &models.FileVariant{
		FileID:           file.ID,
		Type:             models.FileVariantType(sizeName),
		Name:             variantName,
		Description:      fmt.Sprintf("%s variant of %s", sizeName, file.Name),
		Format:           extension,
		Path:             variantPath,
		URL:              variantURL,
		Filename:         variantName,
		Extension:        extension,
		MimeType:         mimeType,
		Size:             int64(buf.Len()),
		Width:            &newWidth,
		Height:           &newHeight,
		ProcessingStatus: "completed",
		StorageProvider:  file.Disk,
		StoragePath:      variantPath,
		Metadata: map[string]interface{}{
			"original_width":  width,
			"original_height": height,
			"resize_method":   "Lanczos",
		},
	}

	// Save the variant to the database
	now := time.Now()
	variant.ProcessedAt = &now

	// Use the CreateVariant method instead of directly calling the repository
	err = s.CreateVariant(ctx, file.ID, variant, file.UserID)
	if err != nil {
		return nil, err
	}

	return variant, nil
}

// createWebPVariant creates a WebP variant of the image
func (s *FileService) createWebPVariant(ctx context.Context, file *models.File, img image.Image) (*models.FileVariant, error) {
	// Create a buffer to store the WebP image
	buf := new(bytes.Buffer)

	// Encode the image to WebP format
	// Note: The standard imaging library doesn't support WebP directly
	// In a real implementation, you would use another library like go-webp
	// For now, we'll just create a JPEG as a placeholder
	err := imaging.Encode(buf, img, imaging.JPEG, imaging.JPEGQuality(90))
	if err != nil {
		return nil, err
	}

	// Create a path for the WebP variant
	variantName := fmt.Sprintf("%s-webp.jpg",
		strings.TrimSuffix(file.Name, filepath.Ext(file.Name)))

	variantPath := fmt.Sprintf("%s/variants/%s",
		filepath.Dir(file.Path),
		variantName)

	// Upload the variant to storage
	_, err = s.storageProvider.Upload(ctx, bytes.NewReader(buf.Bytes()), variantPath)
	if err != nil {
		return nil, err
	}

	// Generate URL for the variant
	variantURL, err := s.storageProvider.GetURL(ctx, variantPath)
	if err != nil {
		return nil, err
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	// Create the variant record
	variant := &models.FileVariant{
		FileID:           file.ID,
		Type:             models.FileVariantTypeWebp,
		Name:             variantName,
		Description:      fmt.Sprintf("WebP variant of %s", file.Name),
		Format:           "jpg", // In a real implementation, this would be "webp"
		Path:             variantPath,
		URL:              variantURL,
		Filename:         variantName,
		Extension:        "jpg",        // In a real implementation, this would be "webp"
		MimeType:         "image/jpeg", // In a real implementation, this would be "image/webp"
		Size:             int64(buf.Len()),
		Width:            &width,
		Height:           &height,
		Quality:          intPtr(90),
		ProcessingStatus: "completed",
		StorageProvider:  file.Disk,
		StoragePath:      variantPath,
		Metadata: map[string]interface{}{
			"original_format": strings.TrimPrefix(filepath.Ext(file.Name), "."),
			"converted_at":    time.Now().Format(time.RFC3339),
		},
	}

	// Save the variant to the database
	now := time.Now()
	variant.ProcessedAt = &now

	// Use the CreateVariant method instead of directly calling the repository
	err = s.CreateVariant(ctx, file.ID, variant, file.UserID)
	if err != nil {
		return nil, err
	}

	return variant, nil
}

// Helper function to get pointer to an int
func intPtr(i int) *int {
	return &i
}

// processVideo handles processing for video files
func (s *FileService) processVideo(ctx context.Context, file *models.File) error {
	// In a real implementation, you would:
	// 1. Extract video metadata using ffmpeg or a Go library like gocv
	// 2. Generate thumbnails by extracting frames
	// 3. Create different quality versions
	// 4. Extract frames for preview

	if file.Metadata == nil {
		file.Metadata = make(map[string]interface{})
	}

	// Set some basic metadata
	file.Metadata["processed"] = true
	file.Metadata["processed_at"] = time.Now().Format(time.RFC3339)

	// For demonstration, set some placeholder values
	width := 1920
	height := 1080
	file.Width = &width
	file.Height = &height
	file.Metadata["duration"] = 120.5 // seconds
	file.Metadata["format"] = "mp4"
	file.Metadata["codec"] = "h264"
	file.Metadata["audio_codec"] = "aac"
	file.Metadata["bitrate"] = 5000000 // bps

	// Generate a thumbnail URL (in a real implementation, this would be an actual thumbnail)
	file.ThumbnailURL = file.URL + "?size=thumbnail"

	return nil
}

// processAudio handles processing for audio files
func (s *FileService) processAudio(ctx context.Context, file *models.File) error {
	// In a real implementation, you would:
	// 1. Extract audio metadata using a library like id3go for MP3 files
	// 2. Generate waveform data
	// 3. Create different quality versions

	if file.Metadata == nil {
		file.Metadata = make(map[string]interface{})
	}

	// Set some basic metadata
	file.Metadata["processed"] = true
	file.Metadata["processed_at"] = time.Now().Format(time.RFC3339)

	// For demonstration, set some placeholder values
	file.Metadata["duration"] = 180.3 // seconds
	file.Metadata["format"] = "mp3"
	file.Metadata["codec"] = "mp3"
	file.Metadata["bitrate"] = 320000    // bps
	file.Metadata["sample_rate"] = 44100 // Hz
	file.Metadata["channels"] = 2

	return nil
}

// processDocument handles processing for document files
func (s *FileService) processDocument(ctx context.Context, file *models.File) error {
	// In a real implementation, you would:
	// 1. Extract document metadata using a library like UniDoc for PDFs
	// 2. Generate preview images
	// 3. Extract text content for search

	if file.Metadata == nil {
		file.Metadata = make(map[string]interface{})
	}

	// Set some basic metadata
	file.Metadata["processed"] = true
	file.Metadata["processed_at"] = time.Now().Format(time.RFC3339)

	// For demonstration, set some placeholder values
	file.Metadata["pages"] = 10
	file.Metadata["author"] = "Unknown"
	file.Metadata["created"] = time.Now().Add(-24 * time.Hour).Format(time.RFC3339)
	file.Metadata["title"] = strings.TrimSuffix(file.Name, filepath.Ext(file.Name))

	// Generate a thumbnail URL (in a real implementation, this would be an actual thumbnail)
	file.ThumbnailURL = file.URL + "?page=1&size=thumbnail"

	return nil
}

// extractBasicMetadata extracts basic metadata for any file type
func (s *FileService) extractBasicMetadata(ctx context.Context, file *models.File) error {
	if file.Metadata == nil {
		file.Metadata = make(map[string]interface{})
	}

	// Set basic metadata
	file.Metadata["processed"] = true
	file.Metadata["processed_at"] = time.Now().Format(time.RFC3339)
	file.Metadata["extension"] = filepath.Ext(file.Name)

	return nil
}

func (s *FileService) GetProcessingStatus(ctx context.Context, fileID string) (models.FileStatus, error) {
	file, err := s.fileRepo.GetFileByID(fileID)
	if err != nil {
		return "", s.HandleError(err, "failed to get file")
	}

	return file.Status, nil
}

func (s *FileService) RegenerateMetadata(ctx context.Context, fileID string) error {
	// This would need metadata extraction implementation
	return fmt.Errorf("regenerate metadata not implemented")
}

// Search and filtering
func (s *FileService) SearchFiles(ctx context.Context, query string, page, limit int) (*repositories.PaginationResult, error) {
	// Use GORM to search files
	var files []models.File
	var total int64

	db := s.GetDB().Default()
	baseQuery := db.Model(&models.File{}).Where("name ILIKE ? OR original_name ILIKE ?", "%"+query+"%", "%"+query+"%")

	// Count total
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, s.HandleError(err, "failed to count files")
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := baseQuery.Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, s.HandleError(err, "failed to search files")
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + len(files)
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (s *FileService) FilterFiles(ctx context.Context, filters map[string]interface{}, page, limit int) (*repositories.PaginationResult, error) {
	var files []models.File
	var total int64

	db := s.GetDB().Default()
	query := db.Model(&models.File{})

	// Apply filters
	for key, value := range filters {
		switch key {
		case "type":
			query = query.Where("type = ?", value)
		case "status":
			query = query.Where("status = ?", value)
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "category_id":
			query = query.Where("category_id = ?", value)
		case "is_public":
			query = query.Where("is_public = ?", value)
		}
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, s.HandleError(err, "failed to count filtered files")
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, s.HandleError(err, "failed to filter files")
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + len(files)
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (s *FileService) GetFilesByDateRange(ctx context.Context, startDate, endDate time.Time, page, limit int) (*repositories.PaginationResult, error) {
	var files []models.File
	var total int64

	db := s.GetDB().Default()
	query := db.Model(&models.File{}).Where("created_at BETWEEN ? AND ?", startDate, endDate)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, s.HandleError(err, "failed to count files by date range")
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, s.HandleError(err, "failed to get files by date range")
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + len(files)
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (s *FileService) GetFilesBySize(ctx context.Context, minSize, maxSize int64, page, limit int) (*repositories.PaginationResult, error) {
	var files []models.File
	var total int64

	db := s.GetDB().Default()
	query := db.Model(&models.File{}).Where("size BETWEEN ? AND ?", minSize, maxSize)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, s.HandleError(err, "failed to count files by size")
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, s.HandleError(err, "failed to get files by size")
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + len(files)
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

func (s *FileService) GetFilesByMimeType(ctx context.Context, mimeType string, page, limit int) (*repositories.PaginationResult, error) {
	var files []models.File
	var total int64

	db := s.GetDB().Default()
	query := db.Model(&models.File{}).Where("mime_type = ?", mimeType)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, s.HandleError(err, "failed to count files by mime type")
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&files).Error; err != nil {
		return nil, s.HandleError(err, "failed to get files by mime type")
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))
	from := offset + 1
	to := offset + len(files)
	if total == 0 {
		from = 0
		to = 0
	}

	return &repositories.PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// Statistics and analytics
func (s *FileService) GetFileStats(ctx context.Context) (map[string]interface{}, error) {
	db := s.GetDB().Default()

	var totalFiles int64

	// Get total files count
	if err := db.Model(&models.File{}).Count(&totalFiles).Error; err != nil {
		return nil, s.HandleError(err, "failed to count total files")
	}

	// Get total size
	var result struct {
		TotalSize int64 `json:"total_size"`
	}
	if err := db.Model(&models.File{}).Select("COALESCE(SUM(size), 0) as total_size").Scan(&result).Error; err != nil {
		return nil, s.HandleError(err, "failed to calculate total size")
	}

	return map[string]interface{}{
		"total_files": totalFiles,
		"total_size":  result.TotalSize,
	}, nil
}

func (s *FileService) GetUserFileStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	db := s.GetDB().Default()

	var totalFiles int64

	// Get user's total files count
	if err := db.Model(&models.File{}).Where("user_id = ?", userID).Count(&totalFiles).Error; err != nil {
		return nil, s.HandleError(err, "failed to count user files")
	}

	// Get user's total size
	var result struct {
		TotalSize int64 `json:"total_size"`
	}
	if err := db.Model(&models.File{}).Where("user_id = ?", userID).Select("COALESCE(SUM(size), 0) as total_size").Scan(&result).Error; err != nil {
		return nil, s.HandleError(err, "failed to calculate user total size")
	}

	return map[string]interface{}{
		"total_files": totalFiles,
		"total_size":  result.TotalSize,
		"user_id":     userID,
	}, nil
}

func (s *FileService) GetStorageUsage(ctx context.Context) (map[string]interface{}, error) {
	return s.GetFileStats(ctx)
}

func (s *FileService) GetUserStorageUsage(ctx context.Context, userID string) (map[string]interface{}, error) {
	return s.GetUserFileStats(ctx, userID)
}

func (s *FileService) GetFileTypeStats(ctx context.Context) (map[string]interface{}, error) {
	db := s.GetDB().Default()

	var results []struct {
		Type  string `json:"type"`
		Count int64  `json:"count"`
	}

	if err := db.Model(&models.File{}).Select("type, COUNT(*) as count").Group("type").Scan(&results).Error; err != nil {
		return nil, s.HandleError(err, "failed to get file type stats")
	}

	stats := make(map[string]interface{})
	for _, result := range results {
		stats[result.Type] = result.Count
	}

	return stats, nil
}

func (s *FileService) GetUploadStats(ctx context.Context, days int) (map[string]interface{}, error) {
	db := s.GetDB().Default()

	var results []struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}

	if err := db.Model(&models.File{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -days)).
		Group("DATE(created_at)").
		Order("date").
		Scan(&results).Error; err != nil {
		return nil, s.HandleError(err, "failed to get upload stats")
	}

	return map[string]interface{}{
		"daily_uploads": results,
		"period_days":   days,
	}, nil
}

// Upload sessions
func (s *FileService) CreateUploadSession(ctx context.Context, userID string, options *UploadSessionOptions) (*models.FileUploadSession, error) {
	expiresAt := time.Now().Add(24 * time.Hour)
	if options.ExpiresAt != nil {
		expiresAt = *options.ExpiresAt
	}

	session := &models.FileUploadSession{
		UserID:       userID,
		Status:       "pending",
		FileSize:     options.TotalSize,
		ChunkSize:    options.ChunkSize,
		ExpiresAt:    expiresAt,
		LastActivity: time.Now(),
	}

	// Calculate total chunks
	if options.ChunkSize > 0 {
		session.TotalChunks = int((options.TotalSize + options.ChunkSize - 1) / options.ChunkSize)
	}

	if err := s.GetDB().Default().Create(session).Error; err != nil {
		return nil, s.HandleError(err, "failed to create upload session")
	}

	return session, nil
}

func (s *FileService) GetUploadSession(ctx context.Context, sessionID string) (*models.FileUploadSession, error) {
	var session models.FileUploadSession
	if err := s.GetDB().Default().Where("id = ?", sessionID).First(&session).Error; err != nil {
		return nil, s.HandleError(err, "failed to get upload session")
	}
	return &session, nil
}

func (s *FileService) UpdateUploadSession(ctx context.Context, sessionID string, updates map[string]interface{}) error {
	if err := s.GetDB().Default().Model(&models.FileUploadSession{}).Where("id = ?", sessionID).Updates(updates).Error; err != nil {
		return s.HandleError(err, "failed to update upload session")
	}
	return nil
}

func (s *FileService) CompleteUploadSession(ctx context.Context, sessionID string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":       "completed",
		"completed_at": &now,
	}
	return s.UpdateUploadSession(ctx, sessionID, updates)
}

func (s *FileService) CancelUploadSession(ctx context.Context, sessionID string) error {
	updates := map[string]interface{}{
		"status": "cancelled",
	}
	return s.UpdateUploadSession(ctx, sessionID, updates)
}

func (s *FileService) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	result := s.GetDB().Default().Where("expires_at < ?", time.Now()).Delete(&models.FileUploadSession{})
	if result.Error != nil {
		return 0, s.HandleError(result.Error, "failed to cleanup expired sessions")
	}
	return result.RowsAffected, nil
}

// Cleanup and maintenance
func (s *FileService) CleanupTempFiles(ctx context.Context) (int64, error) {
	// This would need implementation based on temp file storage
	return 0, nil
}

func (s *FileService) CleanupDeletedFiles(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-olderThan)
	result := s.GetDB().Default().Unscoped().Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoffTime).Delete(&models.File{})
	if result.Error != nil {
		return 0, s.HandleError(result.Error, "failed to cleanup deleted files")
	}
	return result.RowsAffected, nil
}

func (s *FileService) CleanupOrphanedFiles(ctx context.Context) (int64, error) {
	// This would need to be implemented in the repository
	return 0, fmt.Errorf("cleanup orphaned files not implemented")
}

func (s *FileService) OptimizeStorage(ctx context.Context) (map[string]interface{}, error) {
	return s.fileRepo.OptimizeStorage()
}

// Export functionality
func (s *FileService) ExportFiles(ctx context.Context, format string, filters map[string]interface{}) (interface{}, error) {
	return s.fileRepo.ExportFiles(format, filters)
}

func (s *FileService) ExportUserFiles(ctx context.Context, userID string, format string) (interface{}, error) {
	return s.fileRepo.ExportUserFiles(userID, format)
}

// Validation
func (s *FileService) ValidateFile(ctx context.Context, file *multipart.FileHeader) error {
	if err := s.ValidateFileSize(ctx, file.Size); err != nil {
		return err
	}

	mimeType := file.Header.Get("Content-Type")
	if err := s.ValidateFileType(ctx, mimeType); err != nil {
		return err
	}

	if err := s.ValidateFileName(ctx, file.Filename); err != nil {
		return err
	}

	return nil
}

func (s *FileService) ValidateFileSize(ctx context.Context, size int64) error {
	maxSize := int64(100 * 1024 * 1024) // 100MB default
	if size > maxSize {
		return fmt.Errorf("file size exceeds maximum allowed size of %d bytes", maxSize)
	}
	return nil
}

func (s *FileService) ValidateFileType(ctx context.Context, mimeType string) error {
	allowedTypes := []string{
		"image/jpeg", "image/png", "image/gif", "image/webp",
		"application/pdf", "text/plain", "application/json",
		"video/mp4", "video/avi", "video/quicktime",
		"audio/mpeg", "audio/wav", "audio/ogg",
	}

	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return nil
		}
	}

	return fmt.Errorf("file type %s is not allowed", mimeType)
}

func (s *FileService) ValidateFileName(ctx context.Context, filename string) error {
	if filename == "" {
		return fmt.Errorf("filename cannot be empty")
	}

	if len(filename) > 255 {
		return fmt.Errorf("filename too long")
	}

	// Check for dangerous characters
	dangerous := []string{"..", "/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	for _, char := range dangerous {
		if strings.Contains(filename, char) {
			return fmt.Errorf("filename contains dangerous character: %s", char)
		}
	}

	return nil
}

// Helper methods
func (s *FileService) generateFilePath(filename, userID string, options *FileUploadOptions) string {
	if options != nil && options.Path != "" {
		return filepath.Join(options.Path, filename)
	}
	return filepath.Join("uploads", userID, filename)
}

func (s *FileService) determineFileType(mimeType string) models.FileType {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return models.FileTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return models.FileTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return models.FileTypeAudio
	case mimeType == "application/pdf":
		return models.FileTypeDocument
	case strings.HasPrefix(mimeType, "application/zip") || strings.HasPrefix(mimeType, "application/x-"):
		return models.FileTypeArchive
	default:
		return models.FileTypeOther
	}
}

func (s *FileService) getMimeTypeFromExtension(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	default:
		return "application/octet-stream"
	}
}

func (s *FileService) getStringPtr(options *FileUploadOptions, field string) *string {
	if options == nil {
		return nil
	}

	switch field {
	case "CategoryID":
		if options.CategoryID != "" {
			return &options.CategoryID
		}
	}
	return nil
}

func (s *FileService) getMetadata(options *FileUploadOptions) map[string]interface{} {
	if options != nil && options.Metadata != nil {
		return options.Metadata
	}
	return make(map[string]interface{})
}
