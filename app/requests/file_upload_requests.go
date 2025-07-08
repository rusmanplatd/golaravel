package requests

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// FileUploadRequest handles validation for file uploads
type FileUploadRequest struct {
	File        *multipart.FileHeader `form:"file" validate:"required"`
	Name        string                `form:"name,omitempty" validate:"max=255"`
	Description string                `form:"description,omitempty" validate:"max=1000"`
	CategoryID  string                `form:"category_id,omitempty" validate:"omitempty,min=26,max=26"`
	Tags        []string              `form:"tags,omitempty" validate:"dive,max=50"`
	IsPublic    bool                  `form:"is_public"`
	Disk        string                `form:"disk,omitempty" validate:"omitempty,oneof=local s3 gcs"`
	Directory   string                `form:"directory,omitempty" validate:"max=500"`
}

// Validate validates the request
func (r *FileUploadRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBind(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate file
	if r.File == nil {
		return fmt.Errorf("file is required")
	}

	// Check file size (10MB limit)
	if r.File.Size > 10*1024*1024 {
		return fmt.Errorf("file size cannot exceed 10MB")
	}

	// Check file extension
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".zip", ".rar"}
	ext := strings.ToLower(filepath.Ext(r.File.Filename))
	if !r.isAllowedExtension(ext, allowedExtensions) {
		return fmt.Errorf("file type not allowed: %s", ext)
	}

	// Set default name if not provided
	if r.Name == "" {
		r.Name = strings.TrimSuffix(r.File.Filename, filepath.Ext(r.File.Filename))
	}

	// Set default disk
	if r.Disk == "" {
		r.Disk = "local"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileUploadRequest) Rules() map[string]string {
	return map[string]string{
		"file":        "required|file|max:10240|mimes:jpg,jpeg,png,gif,pdf,doc,docx,xls,xlsx,txt,zip,rar",
		"name":        "max:255",
		"description": "max:1000",
		"category_id": "nullable|exists:file_categories,id",
		"tags.*":      "max:50",
		"is_public":   "boolean",
		"disk":        "in:local,s3,gcs",
		"directory":   "max:500",
	}
}

// Messages returns custom validation messages
func (r *FileUploadRequest) Messages() map[string]string {
	return map[string]string{
		"file.required":      "A file is required.",
		"file.file":          "The uploaded file is not valid.",
		"file.max":           "The file size cannot exceed 10MB.",
		"file.mimes":         "The file must be of type: jpg, jpeg, png, gif, pdf, doc, docx, xls, xlsx, txt, zip, rar.",
		"name.max":           "The name may not be greater than 255 characters.",
		"description.max":    "The description may not be greater than 1000 characters.",
		"category_id.exists": "The selected category is invalid.",
		"tags.*.max":         "Each tag may not be greater than 50 characters.",
		"is_public.boolean":  "The is public field must be true or false.",
		"disk.in":            "The disk must be one of: local, s3, gcs.",
		"directory.max":      "The directory may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileUploadRequest) Authorize(c *gin.Context) bool {
	// Users with 'upload-files' permission can upload files
	return true // This would check for permission in real implementation
}

// isAllowedExtension checks if the file extension is allowed
func (r *FileUploadRequest) isAllowedExtension(ext string, allowed []string) bool {
	for _, allowedExt := range allowed {
		if ext == allowedExt {
			return true
		}
	}
	return false
}

// MultipleFileUploadRequest handles validation for multiple file uploads
type MultipleFileUploadRequest struct {
	Files       []*multipart.FileHeader `form:"files" validate:"required,min=1,max=10"`
	CategoryID  string                  `form:"category_id,omitempty" validate:"omitempty,min=26,max=26"`
	Tags        []string                `form:"tags,omitempty" validate:"dive,max=50"`
	IsPublic    bool                    `form:"is_public"`
	Disk        string                  `form:"disk,omitempty" validate:"omitempty,oneof=local s3 gcs"`
	Directory   string                  `form:"directory,omitempty" validate:"max=500"`
	Description string                  `form:"description,omitempty" validate:"max=1000"`
}

// Validate validates the request
func (r *MultipleFileUploadRequest) Validate(c *gin.Context) error {
	form, err := c.MultipartForm()
	if err != nil {
		return fmt.Errorf("failed to parse multipart form: %v", err)
	}

	r.Files = form.File["files"]
	if len(r.Files) == 0 {
		return fmt.Errorf("at least one file is required")
	}

	if len(r.Files) > 10 {
		return fmt.Errorf("cannot upload more than 10 files at once")
	}

	// Validate each file
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".zip", ".rar"}
	totalSize := int64(0)

	for _, file := range r.Files {
		// Check individual file size (10MB limit)
		if file.Size > 10*1024*1024 {
			return fmt.Errorf("file %s exceeds 10MB limit", file.Filename)
		}

		totalSize += file.Size

		// Check file extension
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if !r.isAllowedExtension(ext, allowedExtensions) {
			return fmt.Errorf("file type not allowed for %s: %s", file.Filename, ext)
		}
	}

	// Check total size (50MB limit for multiple files)
	if totalSize > 50*1024*1024 {
		return fmt.Errorf("total file size cannot exceed 50MB")
	}

	// Set default disk
	if r.Disk == "" {
		r.Disk = "local"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *MultipleFileUploadRequest) Rules() map[string]string {
	return map[string]string{
		"files":       "required|array|min:1|max:10",
		"files.*":     "file|max:10240|mimes:jpg,jpeg,png,gif,pdf,doc,docx,xls,xlsx,txt,zip,rar",
		"category_id": "nullable|exists:file_categories,id",
		"tags.*":      "max:50",
		"is_public":   "boolean",
		"disk":        "in:local,s3,gcs",
		"directory":   "max:500",
		"description": "max:1000",
	}
}

// Messages returns custom validation messages
func (r *MultipleFileUploadRequest) Messages() map[string]string {
	return map[string]string{
		"files.required":     "At least one file is required.",
		"files.array":        "Files must be an array.",
		"files.min":          "At least one file is required.",
		"files.max":          "Cannot upload more than 10 files at once.",
		"files.*.file":       "Each uploaded file must be valid.",
		"files.*.max":        "Each file size cannot exceed 10MB.",
		"files.*.mimes":      "Each file must be of type: jpg, jpeg, png, gif, pdf, doc, docx, xls, xlsx, txt, zip, rar.",
		"category_id.exists": "The selected category is invalid.",
		"tags.*.max":         "Each tag may not be greater than 50 characters.",
		"is_public.boolean":  "The is public field must be true or false.",
		"disk.in":            "The disk must be one of: local, s3, gcs.",
		"directory.max":      "The directory may not be greater than 500 characters.",
		"description.max":    "The description may not be greater than 1000 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *MultipleFileUploadRequest) Authorize(c *gin.Context) bool {
	// Users with 'upload-files' permission can upload files
	return true // This would check for permission in real implementation
}

// isAllowedExtension checks if the file extension is allowed
func (r *MultipleFileUploadRequest) isAllowedExtension(ext string, allowed []string) bool {
	for _, allowedExt := range allowed {
		if ext == allowedExt {
			return true
		}
	}
	return false
}

// FileUpdateRequest handles validation for updating file metadata
type FileUpdateRequest struct {
	Name        string   `json:"name" validate:"required,min=1,max=255"`
	Description string   `json:"description,omitempty" validate:"max=1000"`
	CategoryID  string   `json:"category_id,omitempty" validate:"omitempty,min=26,max=26"`
	Tags        []string `json:"tags,omitempty" validate:"dive,max=50"`
	IsPublic    bool     `json:"is_public"`
}

// Validate validates the request
func (r *FileUpdateRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileUpdateRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:1|max:255",
		"description": "max:1000",
		"category_id": "nullable|exists:file_categories,id",
		"tags.*":      "max:50",
		"is_public":   "boolean",
	}
}

// Messages returns custom validation messages
func (r *FileUpdateRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":      "The name field is required.",
		"name.min":           "The name must be at least 1 character.",
		"name.max":           "The name may not be greater than 255 characters.",
		"description.max":    "The description may not be greater than 1000 characters.",
		"category_id.exists": "The selected category is invalid.",
		"tags.*.max":         "Each tag may not be greater than 50 characters.",
		"is_public.boolean":  "The is public field must be true or false.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileUpdateRequest) Authorize(c *gin.Context) bool {
	// Users can update their own files or users with 'update-files' permission
	return true // This would check ownership/permission in real implementation
}

// FileCategoryRequest handles validation for file categories
type FileCategoryRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description,omitempty" validate:"max=500"`
	ParentID    string `json:"parent_id,omitempty" validate:"omitempty,min=26,max=26"`
	Color       string `json:"color,omitempty" validate:"omitempty,hexcolor"`
	Icon        string `json:"icon,omitempty" validate:"max=50"`
	IsActive    bool   `json:"is_active"`
}

// Validate validates the request
func (r *FileCategoryRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileCategoryRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:1|max:100|unique:file_categories,name",
		"description": "max:500",
		"parent_id":   "nullable|exists:file_categories,id",
		"color":       "nullable|hex_color",
		"icon":        "max:50",
		"is_active":   "boolean",
	}
}

// Messages returns custom validation messages
func (r *FileCategoryRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":     "The name field is required.",
		"name.min":          "The name must be at least 1 character.",
		"name.max":          "The name may not be greater than 100 characters.",
		"name.unique":       "The name has already been taken.",
		"description.max":   "The description may not be greater than 500 characters.",
		"parent_id.exists":  "The selected parent category is invalid.",
		"color.hex_color":   "The color must be a valid hex color.",
		"icon.max":          "The icon may not be greater than 50 characters.",
		"is_active.boolean": "The is active field must be true or false.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileCategoryRequest) Authorize(c *gin.Context) bool {
	// Only users with 'manage-file-categories' permission can manage categories
	return true // This would check for permission in real implementation
}

// FileTagRequest handles validation for file tags
type FileTagRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=50"`
	Description string `json:"description,omitempty" validate:"max=255"`
	Color       string `json:"color,omitempty" validate:"omitempty,hexcolor"`
}

// Validate validates the request
func (r *FileTagRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileTagRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:1|max:50|unique:file_tags,name",
		"description": "max:255",
		"color":       "nullable|hex_color",
	}
}

// Messages returns custom validation messages
func (r *FileTagRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":   "The name field is required.",
		"name.min":        "The name must be at least 1 character.",
		"name.max":        "The name may not be greater than 50 characters.",
		"name.unique":     "The name has already been taken.",
		"description.max": "The description may not be greater than 255 characters.",
		"color.hex_color": "The color must be a valid hex color.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileTagRequest) Authorize(c *gin.Context) bool {
	// Only users with 'manage-file-tags' permission can manage tags
	return true // This would check for permission in real implementation
}

// FileShareRequest handles validation for sharing files
type FileShareRequest struct {
	FileID        string `json:"file_id" validate:"required,min=26,max=26"`
	ExpiresAt     string `json:"expires_at,omitempty" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	MaxDownloads  int    `json:"max_downloads,omitempty" validate:"omitempty,min=1,max=1000"`
	Password      string `json:"password,omitempty" validate:"max=255"`
	AllowPreview  bool   `json:"allow_preview"`
	AllowDownload bool   `json:"allow_download"`
}

// Validate validates the request
func (r *FileShareRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileShareRequest) Rules() map[string]string {
	return map[string]string{
		"file_id":        "required|exists:files,id",
		"expires_at":     "nullable|date|after:now",
		"max_downloads":  "nullable|min:1|max:1000",
		"password":       "max:255",
		"allow_preview":  "boolean",
		"allow_download": "boolean",
	}
}

// Messages returns custom validation messages
func (r *FileShareRequest) Messages() map[string]string {
	return map[string]string{
		"file_id.required":       "The file ID field is required.",
		"file_id.exists":         "The selected file is invalid.",
		"expires_at.date":        "The expires at must be a valid date.",
		"expires_at.after":       "The expires at must be a date after now.",
		"max_downloads.min":      "The max downloads must be at least 1.",
		"max_downloads.max":      "The max downloads may not be greater than 1000.",
		"password.max":           "The password may not be greater than 255 characters.",
		"allow_preview.boolean":  "The allow preview field must be true or false.",
		"allow_download.boolean": "The allow download field must be true or false.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileShareRequest) Authorize(c *gin.Context) bool {
	// Users can share their own files or users with 'share-files' permission
	return true // This would check ownership/permission in real implementation
}

// FileSearchRequest handles validation for file search
type FileSearchRequest struct {
	Query      string   `json:"query,omitempty" validate:"max=100"`
	Types      []string `json:"types,omitempty" validate:"dive,oneof=image video audio document archive other"`
	Categories []string `json:"categories,omitempty" validate:"dive,min=26,max=26"`
	Tags       []string `json:"tags,omitempty" validate:"dive,min=26,max=26"`
	MinSize    int64    `json:"min_size,omitempty" validate:"omitempty,min=0"`
	MaxSize    int64    `json:"max_size,omitempty" validate:"omitempty,min=0"`
	DateFrom   string   `json:"date_from,omitempty" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	DateTo     string   `json:"date_to,omitempty" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	IsPublic   *bool    `json:"is_public,omitempty"`
	SortBy     string   `json:"sort_by,omitempty" validate:"omitempty,oneof=name size created_at updated_at"`
	SortOrder  string   `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page       int      `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage    int      `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
}

// Validate validates the request
func (r *FileSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Set defaults
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PerPage == 0 {
		r.PerPage = 10
	}
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
	if r.SortOrder == "" {
		r.SortOrder = "desc"
	}

	// Validate size range
	if r.MinSize > 0 && r.MaxSize > 0 && r.MinSize > r.MaxSize {
		return fmt.Errorf("min_size cannot be greater than max_size")
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *FileSearchRequest) Rules() map[string]string {
	return map[string]string{
		"query":        "max:100",
		"types.*":      "in:image,video,audio,document,archive,other",
		"categories.*": "exists:file_categories,id",
		"tags.*":       "exists:file_tags,id",
		"min_size":     "min:0",
		"max_size":     "min:0|gte:min_size",
		"date_from":    "date",
		"date_to":      "date|after_or_equal:date_from",
		"is_public":    "boolean",
		"sort_by":      "in:name,size,created_at,updated_at",
		"sort_order":   "in:asc,desc",
		"page":         "min:1",
		"per_page":     "min:1|max:100",
	}
}

// Messages returns custom validation messages
func (r *FileSearchRequest) Messages() map[string]string {
	return map[string]string{
		"query.max":              "The query may not be greater than 100 characters.",
		"types.*.in":             "Each type must be one of: image, video, audio, document, archive, other.",
		"categories.*.exists":    "One or more selected categories are invalid.",
		"tags.*.exists":          "One or more selected tags are invalid.",
		"min_size.min":           "The min size must be at least 0.",
		"max_size.min":           "The max size must be at least 0.",
		"max_size.gte":           "The max size must be greater than or equal to min size.",
		"date_from.date":         "The date from must be a valid date.",
		"date_to.date":           "The date to must be a valid date.",
		"date_to.after_or_equal": "The date to must be after or equal to date from.",
		"is_public.boolean":      "The is public field must be true or false.",
		"sort_by.in":             "The sort by field must be one of: name, size, created_at, updated_at.",
		"sort_order.in":          "The sort order must be either asc or desc.",
		"page.min":               "The page must be at least 1.",
		"per_page.min":           "The per page must be at least 1.",
		"per_page.max":           "The per page may not be greater than 100.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *FileSearchRequest) Authorize(c *gin.Context) bool {
	return true
}
