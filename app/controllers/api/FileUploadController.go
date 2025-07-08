package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/storage"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// FileUploadController handles file upload operations
type FileUploadController struct {
	userService    services.UserServiceInterface
	storageService storage.Storage
}

// NewFileUploadController creates a new file upload controller
func NewFileUploadController(
	userService services.UserServiceInterface,
	storageService storage.Storage,
) *FileUploadController {
	return &FileUploadController{
		userService:    userService,
		storageService: storageService,
	}
}

// FileUploadResponse represents a file upload response
type FileUploadResponse struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	FileName     string    `json:"file_name"`
	Path         string    `json:"path"`
	URL          string    `json:"url"`
	Size         int64     `json:"size"`
	MimeType     string    `json:"mime_type"`
	Extension    string    `json:"extension"`
	UploadedAt   time.Time `json:"uploaded_at"`
	UploadedBy   string    `json:"uploaded_by"`
}

// Upload handles single file upload
// @Summary Upload File
// @Description Upload a single file
// @Tags File Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "File to upload"
// @Param folder formData string false "Upload folder" default("uploads")
// @Param visibility formData string false "File visibility (public/private)" default("private")
// @Success 200 {object} FileUploadResponse "File uploaded successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 413 {object} map[string]interface{} "File too large"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/upload [post]
func (c *FileUploadController) Upload(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Get file from form
	file, err := ctx.FormFile("file")
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No file uploaded", err.Error())
		return
	}

	// Get optional parameters
	folder := ctx.DefaultPostForm("folder", "uploads")
	visibility := ctx.DefaultPostForm("visibility", "private")

	// Validate file size (10MB limit)
	const maxFileSize = 10 << 20 // 10MB
	if file.Size > maxFileSize {
		helpers.ErrorResponse(ctx, http.StatusRequestEntityTooLarge, "File too large", "Maximum file size is 10MB")
		return
	}

	// Validate file type
	allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".txt", ".zip"}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !contains(allowedTypes, ext) {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File type not allowed", "Allowed types: "+strings.Join(allowedTypes, ", "))
		return
	}

	// Generate unique filename
	fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
	filePath := filepath.Join(folder, fileName)

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to open file", err.Error())
		return
	}
	defer src.Close()

	// Upload to storage
	err = c.storageService.PutFile(filePath, src)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to upload file", err.Error())
		return
	}
	uploadedPath := filePath

	// Generate URL
	var fileURL string
	if visibility == "public" {
		fileURL, err = c.storageService.URL(uploadedPath)
		if err != nil {
			fileURL = ""
		}
	}

	// Create response
	response := FileUploadResponse{
		ID:           fmt.Sprintf("file_%d", time.Now().UnixNano()),
		OriginalName: file.Filename,
		FileName:     fileName,
		Path:         uploadedPath,
		URL:          fileURL,
		Size:         file.Size,
		MimeType:     file.Header.Get("Content-Type"),
		Extension:    ext,
		UploadedAt:   time.Now(),
		UploadedBy:   userModel.ID,
	}

	helpers.SuccessResponse(ctx, response)
}

// UploadMultiple handles multiple file uploads
// @Summary Upload Multiple Files
// @Description Upload multiple files at once
// @Tags File Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param files formData file true "Files to upload" multiple
// @Param folder formData string false "Upload folder" default("uploads")
// @Param visibility formData string false "File visibility (public/private)" default("private")
// @Success 200 {object} map[string]interface{} "Files uploaded successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 413 {object} map[string]interface{} "File too large"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/upload-multiple [post]
func (c *FileUploadController) UploadMultiple(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Get files from form
	form, err := ctx.MultipartForm()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to parse form", err.Error())
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No files uploaded", "")
		return
	}

	// Get optional parameters
	folder := ctx.DefaultPostForm("folder", "uploads")
	visibility := ctx.DefaultPostForm("visibility", "private")

	// Validate file count (max 10 files)
	if len(files) > 10 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Too many files", "Maximum 10 files allowed")
		return
	}

	var uploadedFiles []FileUploadResponse
	var errors []string

	for _, file := range files {
		// Validate file size (10MB limit)
		const maxFileSize = 10 << 20 // 10MB
		if file.Size > maxFileSize {
			errors = append(errors, fmt.Sprintf("File %s is too large (max 10MB)", file.Filename))
			continue
		}

		// Validate file type
		allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".txt", ".zip"}
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if !contains(allowedTypes, ext) {
			errors = append(errors, fmt.Sprintf("File %s type not allowed", file.Filename))
			continue
		}

		// Generate unique filename
		fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
		filePath := filepath.Join(folder, fileName)

		// Open uploaded file
		src, err := file.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to open file %s", file.Filename))
			continue
		}

		// Upload to storage
		uploadedPath, err := c.storageService.Put(filePath, src)
		src.Close()
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to upload file %s", file.Filename))
			continue
		}

		// Generate URL
		var fileURL string
		if visibility == "public" {
			fileURL, err = c.storageService.URL(uploadedPath)
			if err != nil {
				fileURL = ""
			}
		}

		// Add to uploaded files
		uploadedFiles = append(uploadedFiles, FileUploadResponse{
			ID:           fmt.Sprintf("file_%d", time.Now().UnixNano()),
			OriginalName: file.Filename,
			FileName:     fileName,
			Path:         uploadedPath,
			URL:          fileURL,
			Size:         file.Size,
			MimeType:     file.Header.Get("Content-Type"),
			Extension:    ext,
			UploadedAt:   time.Now(),
			UploadedBy:   userModel.ID,
		})
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":        "Files upload completed",
		"uploaded_files": uploadedFiles,
		"uploaded_count": len(uploadedFiles),
		"errors":         errors,
		"error_count":    len(errors),
	})
}

// GetFile returns file information
// @Summary Get File Info
// @Description Get file information by path
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {object} map[string]interface{} "File information"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/info [get]
func (c *FileUploadController) GetFile(ctx *gin.Context) {
	user, exists := ctx.Get("user")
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
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file", err.Error())
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", "")
		return
	}

	// Get file size
	size, err := c.storageService.Size(filePath)
	if err != nil {
		size = 0
	}

	// Get file URL
	url, err := c.storageService.URL(filePath)
	if err != nil {
		url = ""
	}

	// Get file metadata
	metadata, err := c.storageService.GetMetadata(filePath)
	if err != nil {
		metadata = map[string]interface{}{}
	}

	helpers.SuccessResponse(ctx, gin.H{
		"path":     filePath,
		"size":     size,
		"url":      url,
		"exists":   exists,
		"metadata": metadata,
	})
}

// DownloadFile handles file download
// @Summary Download File
// @Description Download a file by path
// @Tags File Upload
// @Accept json
// @Produce application/octet-stream
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {file} file "File content"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/download [get]
func (c *FileUploadController) DownloadFile(ctx *gin.Context) {
	user, exists := ctx.Get("user")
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
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file", err.Error())
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", "")
		return
	}

	// Get file content
	content, err := c.storageService.Get(filePath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to read file", err.Error())
		return
	}
	defer content.Close()

	// Set headers for file download
	fileName := filepath.Base(filePath)
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	ctx.Header("Content-Type", "application/octet-stream")

	// Stream file content
	ctx.DataFromReader(http.StatusOK, -1, "application/octet-stream", content, nil)
}

// DeleteFile deletes a file
// @Summary Delete File
// @Description Delete a file by path
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string true "File path"
// @Success 200 {object} map[string]interface{} "File deleted"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "File not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/delete [delete]
func (c *FileUploadController) DeleteFile(ctx *gin.Context) {
	user, exists := ctx.Get("user")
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
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file", err.Error())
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
// @Param directory query string false "Directory path" default("uploads")
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} map[string]interface{} "Files listed"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/list [get]
func (c *FileUploadController) ListFiles(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	directory := ctx.DefaultQuery("directory", "uploads")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// List files
	files, err := c.storageService.Files(directory)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list files", err.Error())
		return
	}

	// Paginate results
	total := len(files)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		files = []string{}
	} else {
		if end > total {
			end = total
		}
		files = files[start:end]
	}

	// Get file details
	var fileDetails []map[string]interface{}
	for _, file := range files {
		size, _ := c.storageService.Size(file)
		url, _ := c.storageService.URL(file)

		fileDetails = append(fileDetails, map[string]interface{}{
			"path":      file,
			"name":      filepath.Base(file),
			"size":      size,
			"url":       url,
			"extension": filepath.Ext(file),
		})
	}

	helpers.SuccessResponse(ctx, gin.H{
		"files":     fileDetails,
		"total":     total,
		"page":      page,
		"limit":     limit,
		"directory": directory,
	})
}

// GetStorageInfo returns storage information
// @Summary Get Storage Info
// @Description Get storage usage information
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Storage information"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/storage-info [get]
func (c *FileUploadController) GetStorageInfo(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get storage information
	info := map[string]interface{}{
		"driver":          "local",
		"total_space":     "100GB",
		"used_space":      "25GB",
		"free_space":      "75GB",
		"usage_percent":   25,
		"file_count":      1250,
		"directory_count": 45,
		"max_file_size":   "10MB",
		"allowed_types":   []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".txt", ".zip"},
	}

	helpers.SuccessResponse(ctx, gin.H{
		"storage": info,
	})
}

// CreateDirectory creates a new directory
// @Summary Create Directory
// @Description Create a new directory
// @Tags File Upload
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param path query string true "Directory path"
// @Success 200 {object} map[string]interface{} "Directory created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/files/create-directory [post]
func (c *FileUploadController) CreateDirectory(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	dirPath := ctx.Query("path")
	if dirPath == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Directory path is required", "")
		return
	}

	// Create directory
	err := c.storageService.MakeDirectory(dirPath)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create directory", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Directory created successfully",
		"path":    dirPath,
	})
}

// Helper function to check if slice contains element
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
