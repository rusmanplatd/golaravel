package repositories

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// FileRepositoryInterface defines the interface for file repository
type FileRepositoryInterface interface {
	BaseRepositoryInterface

	// Core CRUD operations
	CreateFile(file *models.File) error
	GetFileByID(id string) (*models.File, error)
	GetFileByPath(path string) (*models.File, error)
	UpdateFile(file *models.File) error
	DeleteFile(id string) error
	SoftDeleteFile(id string, deletedBy string) error

	// Query operations
	GetFiles(filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	GetFilesWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error)
	GetFilesByUser(userID string, page, perPage int) (*PaginationResult, error)
	GetFilesByType(fileType models.FileType, page, perPage int) (*PaginationResult, error)
	GetFilesByCategory(categoryID string, page, perPage int) (*PaginationResult, error)
	GetFilesByTag(tagID string, page, perPage int) (*PaginationResult, error)
	GetFilesByStatus(status models.FileStatus, page, perPage int) (*PaginationResult, error)
	GetPublicFiles(page, perPage int) (*PaginationResult, error)
	GetExpiredFiles() ([]models.File, error)
	GetFilesByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error)

	// File relationships
	GetFileChildren(parentID string) ([]models.File, error)
	GetFileParent(childID string) (*models.File, error)
	GetFileVariants(fileID string) ([]models.File, error)

	// Statistics and analytics
	GetFileStats(filters map[string]interface{}) (map[string]interface{}, error)
	GetStorageStats() (map[string]interface{}, error)
	GetFileTypeStats() (map[string]int64, error)
	GetUserStorageUsage(userID string) (map[string]interface{}, error)

	// Search operations
	SearchFiles(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error)
	SearchFilesByMetadata(metadata map[string]interface{}, page, perPage int) (*PaginationResult, error)

	// Batch operations
	CreateFiles(files []models.File) error
	UpdateFileStatuses(fileIDs []string, status models.FileStatus) error
	DeleteFiles(fileIDs []string) error

	// Category operations
	CreateFileCategory(category *models.FileCategory) error
	GetFileCategories() ([]models.FileCategory, error)
	GetFileCategoryByID(id string) (*models.FileCategory, error)
	UpdateFileCategory(category *models.FileCategory) error
	DeleteFileCategory(id string) error

	// Tag operations
	CreateFileTag(tag *models.FileTag) error
	GetFileTags() ([]models.FileTag, error)
	GetFileTagByID(id string) (*models.FileTag, error)
	UpdateFileTag(tag *models.FileTag) error
	DeleteFileTag(id string) error
	AttachTagToFile(fileID, tagID string) error
	DetachTagFromFile(fileID, tagID string) error

	// Share operations
	CreateFileShare(share *models.FileShare) error
	GetFileShareByToken(token string) (*models.FileShare, error)
	GetFileSharesByFile(fileID string) ([]models.FileShare, error)
	UpdateFileShare(share *models.FileShare) error
	DeleteFileShare(id string) error
	IncrementShareDownload(token string) error

	// Upload session operations
	CreateUploadSession(session *models.FileUploadSession) error
	GetUploadSessionByID(id string) (*models.FileUploadSession, error)
	UpdateUploadSession(session *models.FileUploadSession) error
	DeleteUploadSession(id string) error
	GetExpiredUploadSessions() ([]models.FileUploadSession, error)
	CleanupExpiredUploadSessions() (int64, error)

	// Cleanup operations
	CleanupDeletedFiles(olderThan time.Time) (int64, error)
	CleanupExpiredFiles() (int64, error)
	CleanupUnusedFiles() (int64, error)
	OptimizeStorage() (map[string]interface{}, error)

	// Export operations
	ExportFiles(format string, filters map[string]interface{}) (interface{}, error)
	ExportUserFiles(userID string, format string) (interface{}, error)
}

// FileRepository implements the file repository interface
type FileRepository struct {
	*BaseRepository
}

// NewFileRepository creates a new file repository instance
func NewFileRepository(db *database.Database) FileRepositoryInterface {
	return &FileRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// CreateFile creates a new file
func (r *FileRepository) CreateFile(file *models.File) error {
	return r.Create(file)
}

// GetFileByID retrieves a file by ID
func (r *FileRepository) GetFileByID(id string) (*models.File, error) {
	var file models.File
	err := r.GetDB().Preload("User").Preload("Category").Preload("Tags").Where("id = ?", id).First(&file).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetFileByPath retrieves a file by path
func (r *FileRepository) GetFileByPath(path string) (*models.File, error) {
	var file models.File
	err := r.GetDB().Preload("User").Preload("Category").Preload("Tags").Where("path = ?", path).First(&file).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// UpdateFile updates an existing file
func (r *FileRepository) UpdateFile(file *models.File) error {
	return r.Update(file)
}

// DeleteFile deletes a file by ID
func (r *FileRepository) DeleteFile(id string) error {
	return r.Delete(id)
}

// SoftDeleteFile soft deletes a file by ID
func (r *FileRepository) SoftDeleteFile(id string, deletedBy string) error {
	return r.SoftDelete(id, deletedBy)
}

// GetFiles retrieves files with filters and pagination
func (r *FileRepository) GetFiles(filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{}).Preload("User").Preload("Category").Preload("Tags")

	// Apply filters
	query = r.applyFilters(query, filters)

	// Order by created_at descending
	query = query.Order("created_at DESC")

	var files []models.File

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Find(&files).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// GetFilesWithCursor retrieves files with cursor-based pagination
func (r *FileRepository) GetFilesWithCursor(filters map[string]interface{}, cursor string, limit int) (*CursorPaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{}).Preload("User").Preload("Category").Preload("Tags")

	// Apply filters
	query = r.applyFilters(query, filters)

	// Apply cursor
	if cursor != "" {
		query = query.Where("id > ?", cursor)
	}

	// Order and limit
	query = query.Order("id ASC").Limit(limit + 1)

	var files []models.File
	if err := query.Find(&files).Error; err != nil {
		return nil, err
	}

	hasMore := len(files) > limit
	if hasMore {
		files = files[:limit]
	}

	var nextCursor *string
	if hasMore && len(files) > 0 {
		nextCursor = &files[len(files)-1].ID
	}

	return &CursorPaginationResult{
		Data:       files,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetFilesByUser retrieves files for a specific user
func (r *FileRepository) GetFilesByUser(userID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"user_id": userID,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetFilesByType retrieves files by type
func (r *FileRepository) GetFilesByType(fileType models.FileType, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"type": fileType,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetFilesByCategory retrieves files by category
func (r *FileRepository) GetFilesByCategory(categoryID string, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"category_id": categoryID,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetFilesByTag retrieves files by tag
func (r *FileRepository) GetFilesByTag(tagID string, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{}).
		Preload("User").Preload("Category").Preload("Tags").
		Joins("JOIN file_file_tags ON files.id = file_file_tags.file_id").
		Where("file_file_tags.file_tag_id = ?", tagID).
		Order("created_at DESC")

	var files []models.File

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Find(&files).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// GetFilesByStatus retrieves files by status
func (r *FileRepository) GetFilesByStatus(status models.FileStatus, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"status": status,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetPublicFiles retrieves public files
func (r *FileRepository) GetPublicFiles(page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"is_public": true,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetExpiredFiles retrieves expired files
func (r *FileRepository) GetExpiredFiles() ([]models.File, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var files []models.File
	err := db.Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Find(&files).Error
	return files, err
}

// GetFilesByDateRange retrieves files within a date range
func (r *FileRepository) GetFilesByDateRange(from, to time.Time, page, perPage int) (*PaginationResult, error) {
	filters := map[string]interface{}{
		"date_from": from,
		"date_to":   to,
	}
	return r.GetFiles(filters, page, perPage)
}

// GetFileChildren retrieves child files
func (r *FileRepository) GetFileChildren(parentID string) ([]models.File, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var files []models.File
	err := db.Where("parent_id = ?", parentID).Find(&files).Error
	return files, err
}

// GetFileParent retrieves parent file
func (r *FileRepository) GetFileParent(childID string) (*models.File, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var child models.File
	err := db.Preload("Parent").Where("id = ?", childID).First(&child).Error
	if err != nil {
		return nil, err
	}
	return child.Parent, nil
}

// GetFileVariants retrieves file variants (thumbnails, different sizes, etc.)
func (r *FileRepository) GetFileVariants(fileID string) ([]models.File, error) {
	return r.GetFileChildren(fileID)
}

// GetFileStats retrieves file statistics
func (r *FileRepository) GetFileStats(filters map[string]interface{}) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{})
	query = r.applyFilters(query, filters)

	var stats struct {
		TotalFiles int64 `json:"total_files"`
		TotalSize  int64 `json:"total_size"`
		AvgSize    int64 `json:"avg_size"`
	}

	err := query.Select("COUNT(*) as total_files, SUM(size) as total_size, AVG(size) as avg_size").
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_files": stats.TotalFiles,
		"total_size":  stats.TotalSize,
		"avg_size":    stats.AvgSize,
	}, nil
}

// GetStorageStats retrieves storage statistics
func (r *FileRepository) GetStorageStats() (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Disk      string `json:"disk"`
		FileCount int64  `json:"file_count"`
		TotalSize int64  `json:"total_size"`
	}

	err := db.Model(&models.File{}).
		Select("disk, COUNT(*) as file_count, SUM(size) as total_size").
		Group("disk").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make(map[string]interface{})
	for _, result := range results {
		stats[result.Disk] = map[string]interface{}{
			"file_count": result.FileCount,
			"total_size": result.TotalSize,
		}
	}

	return stats, nil
}

// GetFileTypeStats retrieves file type statistics
func (r *FileRepository) GetFileTypeStats() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		Type  string `json:"type"`
		Count int64  `json:"count"`
	}

	err := db.Model(&models.File{}).
		Select("type, COUNT(*) as count").
		Group("type").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int64)
	for _, result := range results {
		stats[string(result.Type)] = result.Count
	}
	return stats, nil
}

// GetUserStorageUsage retrieves storage usage for a specific user
func (r *FileRepository) GetUserStorageUsage(userID string) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var stats struct {
		TotalFiles int64 `json:"total_files"`
		TotalSize  int64 `json:"total_size"`
	}

	err := db.Model(&models.File{}).
		Select("COUNT(*) as total_files, SUM(size) as total_size").
		Where("user_id = ?", userID).
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}

	// Get breakdown by file type
	var typeStats []struct {
		Type  string `json:"type"`
		Count int64  `json:"count"`
		Size  int64  `json:"size"`
	}

	err = db.Model(&models.File{}).
		Select("type, COUNT(*) as count, SUM(size) as size").
		Where("user_id = ?", userID).
		Group("type").
		Scan(&typeStats).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"user_id":     userID,
		"total_files": stats.TotalFiles,
		"total_size":  stats.TotalSize,
		"by_type":     typeStats,
	}, nil
}

// SearchFiles searches files by name, original name, or metadata
func (r *FileRepository) SearchFiles(query string, filters map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	dbQuery := db.Model(&models.File{}).Preload("User").Preload("Category").Preload("Tags")

	// Apply search query
	if query != "" {
		dbQuery = dbQuery.Where("name ILIKE ? OR original_name ILIKE ? OR metadata::text ILIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%")
	}

	// Apply filters
	dbQuery = r.applyFilters(dbQuery, filters)

	// Order by created_at descending
	dbQuery = dbQuery.Order("created_at DESC")

	var files []models.File

	// Get total count
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := dbQuery.Offset(offset).Limit(perPage).Find(&files).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// SearchFilesByMetadata searches files by metadata
func (r *FileRepository) SearchFilesByMetadata(metadata map[string]interface{}, page, perPage int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{}).Preload("User").Preload("Category").Preload("Tags")

	// Apply metadata filters
	for key, value := range metadata {
		query = query.Where("metadata->? = ?", key, value)
	}

	// Order by created_at descending
	query = query.Order("created_at DESC")

	var files []models.File

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Apply pagination
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Find(&files).Error; err != nil {
		return nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	from := offset + 1
	to := offset + perPage
	if int64(to) > total {
		to = int(total)
	}

	return &PaginationResult{
		Data:        files,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}, nil
}

// CreateFiles creates multiple files in a batch
func (r *FileRepository) CreateFiles(files []models.File) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.CreateInBatches(files, 100).Error
}

// UpdateFileStatuses updates the status of multiple files
func (r *FileRepository) UpdateFileStatuses(fileIDs []string, status models.FileStatus) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.File{}).Where("id IN ?", fileIDs).Update("status", status).Error
}

// DeleteFiles deletes multiple files
func (r *FileRepository) DeleteFiles(fileIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("id IN ?", fileIDs).Delete(&models.File{}).Error
}

// Category operations

// CreateFileCategory creates a new file category
func (r *FileRepository) CreateFileCategory(category *models.FileCategory) error {
	return r.Create(category)
}

// GetFileCategories retrieves all file categories
func (r *FileRepository) GetFileCategories() ([]models.FileCategory, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var categories []models.FileCategory
	err := db.Preload("Children").Where("parent_id IS NULL").Find(&categories).Error
	return categories, err
}

// GetFileCategoryByID retrieves a file category by ID
func (r *FileRepository) GetFileCategoryByID(id string) (*models.FileCategory, error) {
	var category models.FileCategory
	err := r.GetDB().Preload("Children").Preload("Parent").Where("id = ?", id).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// UpdateFileCategory updates an existing file category
func (r *FileRepository) UpdateFileCategory(category *models.FileCategory) error {
	return r.Update(category)
}

// DeleteFileCategory deletes a file category by ID
func (r *FileRepository) DeleteFileCategory(id string) error {
	return r.Delete(id)
}

// Tag operations

// CreateFileTag creates a new file tag
func (r *FileRepository) CreateFileTag(tag *models.FileTag) error {
	return r.Create(tag)
}

// GetFileTags retrieves all file tags
func (r *FileRepository) GetFileTags() ([]models.FileTag, error) {
	var tags []models.FileTag
	err := r.FindAll(&tags)
	return tags, err
}

// GetFileTagByID retrieves a file tag by ID
func (r *FileRepository) GetFileTagByID(id string) (*models.FileTag, error) {
	var tag models.FileTag
	err := r.FindByID(id, &tag)
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

// UpdateFileTag updates an existing file tag
func (r *FileRepository) UpdateFileTag(tag *models.FileTag) error {
	return r.Update(tag)
}

// DeleteFileTag deletes a file tag by ID
func (r *FileRepository) DeleteFileTag(id string) error {
	return r.Delete(id)
}

// AttachTagToFile attaches a tag to a file
func (r *FileRepository) AttachTagToFile(fileID, tagID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Exec("INSERT INTO file_file_tags (file_id, file_tag_id) VALUES (?, ?) ON CONFLICT DO NOTHING", fileID, tagID).Error
}

// DetachTagFromFile detaches a tag from a file
func (r *FileRepository) DetachTagFromFile(fileID, tagID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Exec("DELETE FROM file_file_tags WHERE file_id = ? AND file_tag_id = ?", fileID, tagID).Error
}

// Share operations

// CreateFileShare creates a new file share
func (r *FileRepository) CreateFileShare(share *models.FileShare) error {
	return r.Create(share)
}

// GetFileShareByToken retrieves a file share by token
func (r *FileRepository) GetFileShareByToken(token string) (*models.FileShare, error) {
	var share models.FileShare
	err := r.GetDB().Preload("File").Preload("SharedBy").Where("token = ?", token).First(&share).Error
	if err != nil {
		return nil, err
	}
	return &share, nil
}

// GetFileSharesByFile retrieves file shares for a specific file
func (r *FileRepository) GetFileSharesByFile(fileID string) ([]models.FileShare, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var shares []models.FileShare
	err := db.Preload("SharedBy").Where("file_id = ?", fileID).Find(&shares).Error
	return shares, err
}

// UpdateFileShare updates an existing file share
func (r *FileRepository) UpdateFileShare(share *models.FileShare) error {
	return r.Update(share)
}

// DeleteFileShare deletes a file share by ID
func (r *FileRepository) DeleteFileShare(id string) error {
	return r.Delete(id)
}

// IncrementShareDownload increments the download count for a file share
func (r *FileRepository) IncrementShareDownload(token string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.FileShare{}).Where("token = ?", token).UpdateColumn("download_count", gorm.Expr("download_count + 1")).Error
}

// Upload session operations

// CreateUploadSession creates a new upload session
func (r *FileRepository) CreateUploadSession(session *models.FileUploadSession) error {
	return r.Create(session)
}

// GetUploadSessionByID retrieves an upload session by ID
func (r *FileRepository) GetUploadSessionByID(id string) (*models.FileUploadSession, error) {
	var session models.FileUploadSession
	err := r.GetDB().Preload("User").Preload("File").Where("id = ?", id).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateUploadSession updates an existing upload session
func (r *FileRepository) UpdateUploadSession(session *models.FileUploadSession) error {
	return r.Update(session)
}

// DeleteUploadSession deletes an upload session by ID
func (r *FileRepository) DeleteUploadSession(id string) error {
	return r.Delete(id)
}

// GetExpiredUploadSessions retrieves expired upload sessions
func (r *FileRepository) GetExpiredUploadSessions() ([]models.FileUploadSession, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var sessions []models.FileUploadSession
	err := db.Where("expires_at < ?", time.Now()).Find(&sessions).Error
	return sessions, err
}

// CleanupExpiredUploadSessions removes expired upload sessions
func (r *FileRepository) CleanupExpiredUploadSessions() (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("expires_at < ?", time.Now()).Delete(&models.FileUploadSession{})
	return result.RowsAffected, result.Error
}

// Cleanup operations

// CleanupDeletedFiles removes soft-deleted files older than the specified time
func (r *FileRepository) CleanupDeletedFiles(olderThan time.Time) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Unscoped().Where("deleted_at IS NOT NULL AND deleted_at < ?", olderThan).Delete(&models.File{})
	return result.RowsAffected, result.Error
}

// CleanupExpiredFiles removes expired files
func (r *FileRepository) CleanupExpiredFiles() (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	result := db.Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Delete(&models.File{})
	return result.RowsAffected, result.Error
}

// CleanupUnusedFiles removes files that are not referenced anywhere
func (r *FileRepository) CleanupUnusedFiles() (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	// This is a placeholder - implement based on your specific use case
	// You might want to check if files are referenced in other tables
	result := db.Where("status = ? AND created_at < ?", models.FileStatusDeleted, time.Now().AddDate(0, 0, -30)).Delete(&models.File{})
	return result.RowsAffected, result.Error
}

// OptimizeStorage optimizes file storage by removing duplicates and unused files
func (r *FileRepository) OptimizeStorage() (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	stats := make(map[string]interface{})

	// Find duplicate files by hash
	var duplicates []models.File
	err := db.Select("hash, COUNT(*) as count").
		Group("hash").
		Having("COUNT(*) > 1").
		Find(&duplicates).Error
	if err != nil {
		return nil, err
	}

	// Count total files before optimization
	var totalFiles int64
	db.Model(&models.File{}).Count(&totalFiles)

	// Remove duplicates (keep the first one)
	var removedDuplicates int64
	for _, duplicate := range duplicates {
		var files []models.File
		db.Where("hash = ?", duplicate.Hash).Order("created_at ASC").Find(&files)

		// Keep the first file, remove the rest
		for i := 1; i < len(files); i++ {
			db.Delete(&files[i])
			removedDuplicates++
		}
	}

	// Remove expired files
	var expiredFiles int64
	db.Model(&models.File{}).Where("expires_at < ?", time.Now()).Count(&expiredFiles)
	db.Where("expires_at < ?", time.Now()).Delete(&models.File{})

	// Calculate storage saved
	var totalSize int64
	db.Model(&models.File{}).Select("SUM(size)").Scan(&totalSize)

	stats["total_files_before"] = totalFiles
	stats["duplicates_removed"] = removedDuplicates
	stats["expired_files_removed"] = expiredFiles
	stats["total_size_bytes"] = totalSize
	stats["optimized_at"] = time.Now()

	return stats, nil
}

// ExportFiles exports files data in the specified format
func (r *FileRepository) ExportFiles(format string, filters map[string]interface{}) (interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := db.Model(&models.File{}).Preload("User").Preload("Category").Preload("Tags")
	query = r.applyFilters(query, filters)

	var files []models.File
	err := query.Find(&files).Error
	if err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return files, nil
	case "csv":
		// Convert to CSV format
		var csvData []map[string]interface{}
		for _, file := range files {
			csvData = append(csvData, map[string]interface{}{
				"id":            file.ID,
				"name":          file.Name,
				"original_name": file.OriginalName,
				"size":          file.Size,
				"mime_type":     file.MimeType,
				"type":          file.Type,
				"status":        file.Status,
				"created_at":    file.CreatedAt,
				"user_id":       file.UserID,
			})
		}
		return csvData, nil
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

// ExportUserFiles exports files for a specific user in the specified format
func (r *FileRepository) ExportUserFiles(userID string, format string) (interface{}, error) {
	filters := map[string]interface{}{
		"user_id": userID,
	}
	return r.ExportFiles(format, filters)
}

// applyFilters applies filters to the query
func (r *FileRepository) applyFilters(query *gorm.DB, filters map[string]interface{}) *gorm.DB {
	for key, value := range filters {
		switch key {
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "type":
			query = query.Where("type = ?", value)
		case "status":
			query = query.Where("status = ?", value)
		case "category_id":
			query = query.Where("category_id = ?", value)
		case "disk":
			query = query.Where("disk = ?", value)
		case "is_public":
			query = query.Where("is_public = ?", value)
		case "mime_type":
			query = query.Where("mime_type = ?", value)
		case "extension":
			query = query.Where("extension = ?", value)
		case "min_size":
			query = query.Where("size >= ?", value)
		case "max_size":
			query = query.Where("size <= ?", value)
		case "date_from":
			query = query.Where("created_at >= ?", value)
		case "date_to":
			query = query.Where("created_at <= ?", value)
		}
	}
	return query
}
