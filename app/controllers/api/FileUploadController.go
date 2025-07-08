package api

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/storage"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// FileUploadController handles file upload operations
type FileUploadController struct {
	storageService storage.Storage
	userService    services.UserServiceInterface
}

// NewFileUploadController creates a new file upload controller
func NewFileUploadController(
	storageService storage.Storage,
	userService services.UserServiceInterface,
) *FileUploadController {
	return &FileUploadController{
		storageService: storageService,
		userService:    userService,
	}
}

// FileUploadRequest represents a file upload request
type FileUploadRequest struct {
	Path       string `form:"path" example:"uploads/documents"`
	Visibility string `form:"visibility" example:"private"`
}

// UploadSingle uploads a single file
// @Summary Upload Single File
// @Description Upload a single file to storage
// @Tags File Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "File to upload"
// @Param path formData string false "Upload path" default("uploads")
// @Param visibility formData string false "File visibility (public, private)" default("private")
// @Success 200 {object} map[string]interface{} "File uploaded successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/upload [post]
func (c *FileUploadController) UploadSingle(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get file from form
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No file provided", err.Error())
		return
	}
	defer file.Close()

	// Get form data
	path := ctx.DefaultPostForm("path", "uploads")
	visibility := ctx.DefaultPostForm("visibility", "private")

	// Validate file
	if err := c.validateFile(header); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File validation failed", err.Error())
		return
	}

	// Generate unique filename
	filename := c.generateUniqueFilename(header.Filename)
	fullPath := filepath.Join(path, filename)

	// Read file content
	fileContent, err := io.ReadAll(file)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to read file", err.Error())
		return
	}

	// Upload to storage
	err = c.storageService.Put(fullPath, fileContent)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to upload file", err.Error())
		return
	}

	// Get file URL
	fileURL, err := c.storageService.URL(fullPath)
	if err != nil {
		fileURL = "/storage/" + fullPath // fallback URL
	}

	// Set visibility if supported
	if visibility == "public" {
		_ = c.storageService.SetVisibility(fullPath, "public")
	}

	fileInfo := map[string]interface{}{
		"name":        filename,
		"path":        fullPath,
		"size":        header.Size,
		"mime_type":   header.Header.Get("Content-Type"),
		"url":         fileURL,
		"visibility":  visibility,
		"uploaded_at": time.Now(),
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "File uploaded successfully",
		"file":    fileInfo,
	})
}

// UploadMultiple uploads multiple files
// @Summary Upload Multiple Files
// @Description Upload multiple files to storage
// @Tags File Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param files formData file true "Files to upload" multiple
// @Param path formData string false "Upload path" default("uploads")
// @Param visibility formData string false "File visibility (public, private)" default("private")
// @Success 200 {object} map[string]interface{} "Files uploaded successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/upload-multiple [post]
func (c *FileUploadController) UploadMultiple(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Parse multipart form
	err := ctx.Request.ParseMultipartForm(32 << 20) // 32 MB
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to parse form", err.Error())
		return
	}

	files := ctx.Request.MultipartForm.File["files"]
	if len(files) == 0 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No files provided", "")
		return
	}

	// Get form data
	path := ctx.DefaultPostForm("path", "uploads")
	visibility := ctx.DefaultPostForm("visibility", "private")

	var uploadedFiles []map[string]interface{}
	var errors []string

	for _, fileHeader := range files {
		// Validate file
		if err := c.validateFile(fileHeader); err != nil {
			errors = append(errors, fmt.Sprintf("File %s: %s", fileHeader.Filename, err.Error()))
			continue
		}

		// Open file
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("File %s: %s", fileHeader.Filename, err.Error()))
			continue
		}

		// Read file content
		fileContent, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			errors = append(errors, fmt.Sprintf("File %s: %s", fileHeader.Filename, err.Error()))
			continue
		}

		// Generate unique filename
		filename := c.generateUniqueFilename(fileHeader.Filename)
		fullPath := filepath.Join(path, filename)

		// Upload to storage
		err = c.storageService.Put(fullPath, fileContent)
		if err != nil {
			errors = append(errors, fmt.Sprintf("File %s: %s", fileHeader.Filename, err.Error()))
			continue
		}

		// Get file URL
		fileURL, err := c.storageService.URL(fullPath)
		if err != nil {
			fileURL = "/storage/" + fullPath // fallback URL
		}

		// Set visibility if supported
		if visibility == "public" {
			_ = c.storageService.SetVisibility(fullPath, "public")
		}

		fileInfo := map[string]interface{}{
			"name":        filename,
			"path":        fullPath,
			"size":        fileHeader.Size,
			"mime_type":   fileHeader.Header.Get("Content-Type"),
			"url":         fileURL,
			"visibility":  visibility,
			"uploaded_at": time.Now(),
		}

		uploadedFiles = append(uploadedFiles, fileInfo)
	}

	response := gin.H{
		"message":        "Upload completed",
		"uploaded_files": uploadedFiles,
		"uploaded_count": len(uploadedFiles),
		"total_count":    len(files),
	}

	if len(errors) > 0 {
		response["errors"] = errors
		response["error_count"] = len(errors)
	}

	helpers.SuccessResponse(ctx, response)
}

// GetFileInfo returns information about a file
// @Summary Get File Information
// @Description Get information about a specific file
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {object} map[string]interface{} "File information retrieved"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/info [get]
func (c *FileUploadController) GetFileInfo(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	filePath := ctx.Query("path")
	if filePath == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", "")
		return
	}

	// Check if file exists
	exists, err := c.storageService.Exists(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err.Error())
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", "")
		return
	}

	// Get file information
	size, err := c.storageService.Size(filePath)
	if err != nil {
		size = 0
	}

	lastModified, err := c.storageService.LastModified(filePath)
	if err != nil {
		lastModified = time.Time{}
	}

	mimeType, err := c.storageService.MimeType(filePath)
	if err != nil {
		mimeType = "application/octet-stream"
	}

	visibility, err := c.storageService.GetVisibility(filePath)
	if err != nil {
		visibility = "private"
	}

	fileURL, err := c.storageService.URL(filePath)
	if err != nil {
		fileURL = "/storage/" + filePath
	}

	fileInfo := map[string]interface{}{
		"path":          filePath,
		"name":          filepath.Base(filePath),
		"size":          size,
		"mime_type":     mimeType,
		"last_modified": lastModified,
		"visibility":    visibility,
		"url":           fileURL,
		"exists":        true,
	}

	helpers.SuccessResponse(ctx, fileInfo)
}

// DownloadFile downloads a file
// @Summary Download File
// @Description Download a file from storage
// @Tags File Upload
// @Accept json
// @Produce application/octet-stream
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {file} binary "File content"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/download [get]
func (c *FileUploadController) DownloadFile(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	filePath := ctx.Query("path")
	if filePath == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", "")
		return
	}

	// Check if file exists
	exists, err := c.storageService.Exists(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err.Error())
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", "")
		return
	}

	// Get file content
	content, err := c.storageService.Get(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get file content", err.Error())
		return
	}

	// Get file info for headers
	mimeType, _ := c.storageService.MimeType(filePath)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	filename := filepath.Base(filePath)

	// Set response headers
	ctx.Header("Content-Type", mimeType)
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Header("Content-Length", strconv.Itoa(len(content)))

	// Send file content
	ctx.Data(http.StatusOK, mimeType, content)
}

// DeleteFile deletes a file
// @Summary Delete File
// @Description Delete a file from storage
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {object} map[string]interface{} "File deleted successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/delete [delete]
func (c *FileUploadController) DeleteFile(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	filePath := ctx.Query("path")
	if filePath == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", "")
		return
	}

	// Check if file exists
	exists, err := c.storageService.Exists(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err.Error())
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", "")
		return
	}

	// Delete file
	err = c.storageService.Delete(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete file", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "File deleted successfully",
		"path":    filePath,
	})
}

// ListFiles lists files in a directory
// @Summary List Files
// @Description List files in a directory
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string false "Directory path" default("uploads")
// @Param recursive query bool false "List files recursively" default(false)
// @Success 200 {object} map[string]interface{} "Files listed successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/list [get]
func (c *FileUploadController) ListFiles(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	directoryPath := ctx.DefaultQuery("path", "uploads")
	recursive := ctx.DefaultQuery("recursive", "false") == "true"

	var files []string
	var err error

	if recursive {
		files, err = c.storageService.AllFiles(directoryPath)
	} else {
		files, err = c.storageService.Files(directoryPath)
	}

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list files", err.Error())
		return
	}

	// Get detailed information for each file
	var fileInfos []map[string]interface{}
	for _, filePath := range files {
		size, _ := c.storageService.Size(filePath)
		lastModified, _ := c.storageService.LastModified(filePath)
		mimeType, _ := c.storageService.MimeType(filePath)
		fileURL, _ := c.storageService.URL(filePath)

		fileInfo := map[string]interface{}{
			"path":          filePath,
			"name":          filepath.Base(filePath),
			"size":          size,
			"mime_type":     mimeType,
			"last_modified": lastModified,
			"url":           fileURL,
		}

		fileInfos = append(fileInfos, fileInfo)
	}

	helpers.SuccessResponse(ctx, gin.H{
		"directory": directoryPath,
		"files":     fileInfos,
		"count":     len(fileInfos),
		"recursive": recursive,
	})
}

// GetStorageInfo returns storage information
// @Summary Get Storage Information
// @Description Get storage information and statistics
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Storage information retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /api/v1/files/storage/info [get]
func (c *FileUploadController) GetStorageInfo(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get storage information
	storageInfo := map[string]interface{}{
		"driver":    "local", // This would come from configuration
		"available": true,
		"writable":  true,
		"readable":  true,
		"timestamp": time.Now(),
	}

	// Try to get more detailed info if available
	allFiles, err := c.storageService.AllFiles("")
	if err == nil {
		storageInfo["total_files"] = len(allFiles)
	}

	helpers.SuccessResponse(ctx, storageInfo)
}

// Helper methods

// validateFile validates an uploaded file
func (c *FileUploadController) validateFile(header *multipart.FileHeader) error {
	// Check file size (max 10MB)
	maxSize := int64(10 * 1024 * 1024) // 10MB
	if header.Size > maxSize {
		return fmt.Errorf("file size exceeds maximum allowed size of %d bytes", maxSize)
	}

	// Check file extension
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".txt", ".csv", ".xlsx"}
	ext := strings.ToLower(filepath.Ext(header.Filename))

	allowed := false
	for _, allowedExt := range allowedExtensions {
		if ext == allowedExt {
			allowed = true
			break
		}
	}

	if !allowed {
		return fmt.Errorf("file extension %s is not allowed", ext)
	}

	return nil
}

// generateUniqueFilename generates a unique filename
func (c *FileUploadController) generateUniqueFilename(originalFilename string) string {
	ext := filepath.Ext(originalFilename)
	nameWithoutExt := strings.TrimSuffix(originalFilename, ext)

	// Add timestamp to make it unique
	timestamp := time.Now().Format("20060102_150405")

	return fmt.Sprintf("%s_%s%s", nameWithoutExt, timestamp, ext)
}
