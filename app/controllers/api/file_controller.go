package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/facades"
	storageLib "github.com/rusman-plat-d/golaravel/internal/storage"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// FileController handles file upload and management operations
type FileController struct{}

// NewFileController creates a new FileController instance
func NewFileController() *FileController {
	return &FileController{}
}

// UploadResponse represents the response for file upload
type UploadResponse struct {
	Success bool                      `json:"success"`
	Message string                    `json:"message"`
	Files   []storageLib.UploadedFile `json:"files,omitempty"`
	Errors  []string                  `json:"errors,omitempty"`
}

// FileInfoResponse represents file information response
type FileInfoResponse struct {
	Path         string    `json:"path"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	MimeType     string    `json:"mime_type"`
	LastModified time.Time `json:"last_modified"`
	URL          string    `json:"url,omitempty"`
}

// DirectoryResponse represents directory listing response
type DirectoryResponse struct {
	Path        string             `json:"path"`
	Files       []FileInfoResponse `json:"files"`
	Directories []string           `json:"directories"`
}

// Upload handles file upload to specified disk
func (c *FileController) Upload(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.DefaultQuery("path", "uploads")

	// Get multipart form
	form, err := ctx.MultipartForm()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to parse multipart form", err)
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "No files provided", nil)
		return
	}

	var uploadedFiles []storageLib.UploadedFile
	var errors []string

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	for _, fileHeader := range files {
		// Generate unique filename
		ext := filepath.Ext(fileHeader.Filename)
		filename := fmt.Sprintf("%s%s", ulid.Make().String(), ext)

		// Open uploaded file
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to open file %s: %v", fileHeader.Filename, err))
			continue
		}

		// Store file
		fullPath := filepath.Join(path, filename)
		if err := storage.PutFile(fullPath, file); err != nil {
			errors = append(errors, fmt.Sprintf("Failed to store file %s: %v", fileHeader.Filename, err))
			file.Close()
			continue
		}
		file.Close()

		// Create uploaded file info
		uploadedFile := storageLib.UploadedFile{
			Filename:     filename,
			OriginalName: fileHeader.Filename,
			Size:         fileHeader.Size,
			MimeType:     fileHeader.Header.Get("Content-Type"),
			TempPath:     fullPath,
			Extension:    strings.TrimPrefix(ext, "."),
		}

		uploadedFiles = append(uploadedFiles, uploadedFile)
	}

	response := UploadResponse{
		Success: len(uploadedFiles) > 0,
		Message: fmt.Sprintf("Uploaded %d files successfully", len(uploadedFiles)),
		Files:   uploadedFiles,
		Errors:  errors,
	}

	if len(errors) > 0 && len(uploadedFiles) == 0 {
		response.Success = false
		response.Message = "Failed to upload any files"
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// Download handles file download from specified disk
func (c *FileController) Download(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.Query("path")

	if path == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", nil)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Check if file exists
	exists, err := storage.Exists(path)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err)
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", nil)
		return
	}

	// Get file stream
	stream, err := storage.GetStream(path)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get file stream", err)
		return
	}
	defer stream.Close()

	// Get file info
	size, _ := storage.Size(path)
	mimeType, _ := storage.MimeType(path)

	filename := filepath.Base(path)

	// Set headers
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Header("Content-Type", mimeType)
	ctx.Header("Content-Length", strconv.FormatInt(size, 10))

	// Stream file to response
	ctx.DataFromReader(http.StatusOK, size, mimeType, stream, nil)
}

// GetFileInfo returns information about a file
func (c *FileController) GetFileInfo(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.Query("path")

	if path == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", nil)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Check if file exists
	exists, err := storage.Exists(path)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err)
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", nil)
		return
	}

	// Get file information
	size, _ := storage.Size(path)
	mimeType, _ := storage.MimeType(path)
	lastModified, _ := storage.LastModified(path)
	url, _ := storage.URL(path)

	fileInfo := FileInfoResponse{
		Path:         path,
		Name:         filepath.Base(path),
		Size:         size,
		MimeType:     mimeType,
		LastModified: lastModified,
		URL:          url,
	}

	helpers.SuccessResponse(ctx, fileInfo)
}

// ListFiles lists files in a directory
func (c *FileController) ListFiles(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.DefaultQuery("path", "")
	recursive := ctx.DefaultQuery("recursive", "false") == "true"

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	var files []string
	var directories []string
	var err error

	if recursive {
		files, err = storage.AllFiles(path)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list files", err)
			return
		}
		directories, err = storage.AllDirectories(path)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list directories", err)
			return
		}
	} else {
		files, err = storage.Files(path)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list files", err)
			return
		}
		directories, err = storage.Directories(path)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to list directories", err)
			return
		}
	}

	// Get file information for each file
	var fileInfos []FileInfoResponse
	for _, filePath := range files {
		size, _ := storage.Size(filePath)
		mimeType, _ := storage.MimeType(filePath)
		lastModified, _ := storage.LastModified(filePath)
		url, _ := storage.URL(filePath)

		fileInfo := FileInfoResponse{
			Path:         filePath,
			Name:         filepath.Base(filePath),
			Size:         size,
			MimeType:     mimeType,
			LastModified: lastModified,
			URL:          url,
		}
		fileInfos = append(fileInfos, fileInfo)
	}

	response := DirectoryResponse{
		Path:        path,
		Files:       fileInfos,
		Directories: directories,
	}

	helpers.SuccessResponse(ctx, response)
}

// DeleteFile deletes a file
func (c *FileController) DeleteFile(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.Query("path")

	if path == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "File path is required", nil)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Check if file exists
	exists, err := storage.Exists(path)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check file existence", err)
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "File not found", nil)
		return
	}

	// Delete file
	if err := storage.Delete(path); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete file", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "File deleted successfully",
		"path":    path,
	})
}

// CreateDirectory creates a new directory
func (c *FileController) CreateDirectory(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")
	path := ctx.Query("path")

	if path == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Directory path is required", nil)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Create directory
	if err := storage.MakeDirectory(path); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create directory", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Directory created successfully",
		"path":    path,
	})
}

// CopyFile copies a file
func (c *FileController) CopyFile(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")

	var request struct {
		From string `json:"from" binding:"required"`
		To   string `json:"to" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Check if source file exists
	exists, err := storage.Exists(request.From)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check source file existence", err)
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Source file not found", nil)
		return
	}

	// Copy file
	if err := storage.Copy(request.From, request.To); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to copy file", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "File copied successfully",
		"from":    request.From,
		"to":      request.To,
	})
}

// MoveFile moves a file
func (c *FileController) MoveFile(ctx *gin.Context) {
	disk := ctx.DefaultQuery("disk", "local")

	var request struct {
		From string `json:"from" binding:"required"`
		To   string `json:"to" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	storage := facades.Disk(disk)
	if storage == nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid storage disk", nil)
		return
	}

	// Check if source file exists
	exists, err := storage.Exists(request.From)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check source file existence", err)
		return
	}

	if !exists {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Source file not found", nil)
		return
	}

	// Move file
	if err := storage.Move(request.From, request.To); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to move file", err)
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "File moved successfully",
		"from":    request.From,
		"to":      request.To,
	})
}
