package services

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/storage"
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

func (s *FileService) UploadFromURL(ctx context.Context, url, userID string, options *FileUploadOptions) (*models.File, error) {
	// TODO: Implement URL download and upload
	return nil, fmt.Errorf("upload from URL not yet implemented")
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
	// This would need to be implemented in the repository
	return fmt.Errorf("create variant not implemented")
}

func (s *FileService) GetFileVariants(ctx context.Context, fileID string) ([]*models.FileVariant, error) {
	// This would need to be implemented in the repository
	return []*models.FileVariant{}, nil
}

func (s *FileService) DeleteVariant(ctx context.Context, variantID, userID string) error {
	// This would need to be implemented in the repository
	return fmt.Errorf("delete variant not implemented")
}

func (s *FileService) GenerateImageVariants(ctx context.Context, fileID, userID string) error {
	// This would need image processing implementation
	return fmt.Errorf("generate image variants not implemented")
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

	// TODO: Implement actual file processing logic
	// For now, just mark as ready
	file.Status = models.FileStatusReady
	return s.fileRepo.UpdateFile(file)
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
