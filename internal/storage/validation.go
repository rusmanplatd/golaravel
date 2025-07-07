package storage

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FileValidationRule represents a validation rule for files
type FileValidationRule interface {
	Validate(file *UploadedFile) error
	GetMessage() string
}

// FileSizeRule validates file size
type FileSizeRule struct {
	MaxSize int64
	MinSize int64
	message string
}

// NewFileSizeRule creates a new file size validation rule
func NewFileSizeRule(maxSize int64, minSize ...int64) *FileSizeRule {
	var min int64 = 0
	if len(minSize) > 0 {
		min = minSize[0]
	}

	return &FileSizeRule{
		MaxSize: maxSize,
		MinSize: min,
		message: fmt.Sprintf("File size must be between %s and %s",
			FormatFileSize(min), FormatFileSize(maxSize)),
	}
}

// Validate validates file size
func (r *FileSizeRule) Validate(file *UploadedFile) error {
	if file.Size < r.MinSize {
		return fmt.Errorf("file size %s is too small (minimum: %s)",
			FormatFileSize(file.Size), FormatFileSize(r.MinSize))
	}

	if file.Size > r.MaxSize {
		return fmt.Errorf("file size %s is too large (maximum: %s)",
			FormatFileSize(file.Size), FormatFileSize(r.MaxSize))
	}

	return nil
}

// GetMessage returns the validation message
func (r *FileSizeRule) GetMessage() string {
	return r.message
}

// FileTypeRule validates file MIME type
type FileTypeRule struct {
	AllowedTypes []string
	message      string
}

// NewFileTypeRule creates a new file type validation rule
func NewFileTypeRule(allowedTypes ...string) *FileTypeRule {
	return &FileTypeRule{
		AllowedTypes: allowedTypes,
		message:      fmt.Sprintf("File type must be one of: %s", strings.Join(allowedTypes, ", ")),
	}
}

// Validate validates file type
func (r *FileTypeRule) Validate(file *UploadedFile) error {
	for _, allowedType := range r.AllowedTypes {
		if strings.EqualFold(file.MimeType, allowedType) {
			return nil
		}
	}

	return fmt.Errorf("file type %s is not allowed", file.MimeType)
}

// GetMessage returns the validation message
func (r *FileTypeRule) GetMessage() string {
	return r.message
}

// FileExtensionRule validates file extension
type FileExtensionRule struct {
	AllowedExtensions []string
	message           string
}

// NewFileExtensionRule creates a new file extension validation rule
func NewFileExtensionRule(allowedExtensions ...string) *FileExtensionRule {
	return &FileExtensionRule{
		AllowedExtensions: allowedExtensions,
		message:           fmt.Sprintf("File extension must be one of: %s", strings.Join(allowedExtensions, ", ")),
	}
}

// Validate validates file extension
func (r *FileExtensionRule) Validate(file *UploadedFile) error {
	for _, allowedExt := range r.AllowedExtensions {
		if strings.EqualFold(file.Extension, allowedExt) {
			return nil
		}
	}

	return fmt.Errorf("file extension %s is not allowed", file.Extension)
}

// GetMessage returns the validation message
func (r *FileExtensionRule) GetMessage() string {
	return r.message
}

// ImageDimensionRule validates image dimensions
type ImageDimensionRule struct {
	MinWidth  int
	MinHeight int
	MaxWidth  int
	MaxHeight int
	message   string
}

// NewImageDimensionRule creates a new image dimension validation rule
func NewImageDimensionRule(minWidth, minHeight, maxWidth, maxHeight int) *ImageDimensionRule {
	return &ImageDimensionRule{
		MinWidth:  minWidth,
		MinHeight: minHeight,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
		message: fmt.Sprintf("Image dimensions must be between %dx%d and %dx%d",
			minWidth, minHeight, maxWidth, maxHeight),
	}
}

// Validate validates image dimensions
func (r *ImageDimensionRule) Validate(file *UploadedFile) error {
	if !IsImage(file.Filename) {
		return fmt.Errorf("file must be an image")
	}

	// Save file to temp if not already saved
	if file.TempPath == "" {
		if err := file.SaveToTemp(); err != nil {
			return fmt.Errorf("failed to save file for dimension validation: %w", err)
		}
	}

	// Open image file
	imageFile, err := os.Open(file.TempPath)
	if err != nil {
		return fmt.Errorf("failed to open image file: %w", err)
	}
	defer imageFile.Close()

	// Decode image to get dimensions
	config, _, err := image.DecodeConfig(imageFile)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	width := config.Width
	height := config.Height

	// Store dimensions in file for later use
	file.Dimensions = &ImageDimensions{
		Width:  width,
		Height: height,
	}

	// Validate dimensions
	if r.MinWidth > 0 && width < r.MinWidth {
		return fmt.Errorf("image width %d is too small (minimum: %d)", width, r.MinWidth)
	}

	if r.MinHeight > 0 && height < r.MinHeight {
		return fmt.Errorf("image height %d is too small (minimum: %d)", height, r.MinHeight)
	}

	if r.MaxWidth > 0 && width > r.MaxWidth {
		return fmt.Errorf("image width %d is too large (maximum: %d)", width, r.MaxWidth)
	}

	if r.MaxHeight > 0 && height > r.MaxHeight {
		return fmt.Errorf("image height %d is too large (maximum: %d)", height, r.MaxHeight)
	}

	return nil
}

// GetMessage returns the validation message
func (r *ImageDimensionRule) GetMessage() string {
	return r.message
}

// ImageAspectRatioRule validates image aspect ratio
type ImageAspectRatioRule struct {
	RequiredRatio float64
	Tolerance     float64
	message       string
}

// NewImageAspectRatioRule creates a new image aspect ratio validation rule
func NewImageAspectRatioRule(requiredRatio, tolerance float64) *ImageAspectRatioRule {
	return &ImageAspectRatioRule{
		RequiredRatio: requiredRatio,
		Tolerance:     tolerance,
		message:       fmt.Sprintf("Image aspect ratio must be approximately %.2f", requiredRatio),
	}
}

// Validate validates image aspect ratio
func (r *ImageAspectRatioRule) Validate(file *UploadedFile) error {
	if !IsImage(file.Filename) {
		return fmt.Errorf("file must be an image")
	}

	// Get dimensions (this will also validate that it's a valid image)
	dimensionRule := NewImageDimensionRule(0, 0, 0, 0)
	if err := dimensionRule.Validate(file); err != nil {
		return err
	}

	if file.Dimensions == nil {
		return fmt.Errorf("failed to get image dimensions")
	}

	actualRatio := float64(file.Dimensions.Width) / float64(file.Dimensions.Height)

	if actualRatio < r.RequiredRatio-r.Tolerance || actualRatio > r.RequiredRatio+r.Tolerance {
		return fmt.Errorf("image aspect ratio %.2f is not within tolerance of required ratio %.2f",
			actualRatio, r.RequiredRatio)
	}

	return nil
}

// GetMessage returns the validation message
func (r *ImageAspectRatioRule) GetMessage() string {
	return r.message
}

// FilenameRule validates filename format
type FilenameRule struct {
	Pattern *regexp.Regexp
	message string
}

// NewFilenameRule creates a new filename validation rule
func NewFilenameRule(pattern string) *FilenameRule {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		panic(fmt.Sprintf("invalid filename pattern: %s", pattern))
	}

	return &FilenameRule{
		Pattern: regex,
		message: fmt.Sprintf("Filename must match pattern: %s", pattern),
	}
}

// Validate validates filename
func (r *FilenameRule) Validate(file *UploadedFile) error {
	if !r.Pattern.MatchString(file.Filename) {
		return fmt.Errorf("filename %s does not match required pattern", file.Filename)
	}

	return nil
}

// GetMessage returns the validation message
func (r *FilenameRule) GetMessage() string {
	return r.message
}

// FileContentRule validates file content
type FileContentRule struct {
	Validator func(io.Reader) error
	message   string
}

// NewFileContentRule creates a new file content validation rule
func NewFileContentRule(validator func(io.Reader) error, message string) *FileContentRule {
	return &FileContentRule{
		Validator: validator,
		message:   message,
	}
}

// Validate validates file content
func (r *FileContentRule) Validate(file *UploadedFile) error {
	// Open the uploaded file
	fileReader, err := file.File.Open()
	if err != nil {
		return fmt.Errorf("failed to open file for content validation: %w", err)
	}
	defer fileReader.Close()

	return r.Validator(fileReader)
}

// GetMessage returns the validation message
func (r *FileContentRule) GetMessage() string {
	return r.message
}

// FileAgeRule validates file age (modification time)
type FileAgeRule struct {
	MaxAge  time.Duration
	message string
}

// NewFileAgeRule creates a new file age validation rule
func NewFileAgeRule(maxAge time.Duration) *FileAgeRule {
	return &FileAgeRule{
		MaxAge:  maxAge,
		message: fmt.Sprintf("File must not be older than %s", maxAge.String()),
	}
}

// Validate validates file age
func (r *FileAgeRule) Validate(file *UploadedFile) error {
	// This rule only applies to files that already exist on disk
	if file.TempPath == "" {
		return nil // Skip validation for new uploads
	}

	info, err := os.Stat(file.TempPath)
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	age := time.Since(info.ModTime())
	if age > r.MaxAge {
		return fmt.Errorf("file is too old (age: %s, maximum: %s)",
			age.String(), r.MaxAge.String())
	}

	return nil
}

// GetMessage returns the validation message
func (r *FileAgeRule) GetMessage() string {
	return r.message
}

// FileValidator combines multiple validation rules
type FileValidator struct {
	rules []FileValidationRule
}

// NewFileValidator creates a new file validator
func NewFileValidator(rules ...FileValidationRule) *FileValidator {
	return &FileValidator{
		rules: rules,
	}
}

// AddRule adds a validation rule
func (v *FileValidator) AddRule(rule FileValidationRule) {
	v.rules = append(v.rules, rule)
}

// Validate validates a file against all rules
func (v *FileValidator) Validate(file *UploadedFile) error {
	for _, rule := range v.rules {
		if err := rule.Validate(file); err != nil {
			return err
		}
	}
	return nil
}

// GetRules returns all validation rules
func (v *FileValidator) GetRules() []FileValidationRule {
	return v.rules
}

// Common validation presets

// ImageValidator returns a validator for image files
func ImageValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule("image/jpeg", "image/png", "image/gif", "image/webp"),
		NewFileExtensionRule("jpg", "jpeg", "png", "gif", "webp"),
		NewFileSizeRule(5*1024*1024, 1024),        // 5MB max, 1KB min
		NewImageDimensionRule(50, 50, 4000, 4000), // 50x50 to 4000x4000
	)
}

// DocumentValidator returns a validator for document files
func DocumentValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule(
			"application/pdf",
			"application/msword",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"text/plain",
			"text/csv",
		),
		NewFileExtensionRule("pdf", "doc", "docx", "xls", "xlsx", "txt", "csv"),
		NewFileSizeRule(10*1024*1024, 100), // 10MB max, 100 bytes min
	)
}

// VideoValidator returns a validator for video files
func VideoValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule("video/mp4", "video/avi", "video/mov", "video/wmv", "video/webm"),
		NewFileExtensionRule("mp4", "avi", "mov", "wmv", "webm"),
		NewFileSizeRule(100*1024*1024, 1024), // 100MB max, 1KB min
	)
}

// AudioValidator returns a validator for audio files
func AudioValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule("audio/mpeg", "audio/wav", "audio/ogg", "audio/mp3"),
		NewFileExtensionRule("mp3", "wav", "ogg", "m4a"),
		NewFileSizeRule(20*1024*1024, 1024), // 20MB max, 1KB min
	)
}

// StrictValidator returns a validator with strict security rules
func StrictValidator() *FileValidator {
	return NewFileValidator(
		NewFileSizeRule(2*1024*1024, 1),      // 2MB max, 1 byte min
		NewFilenameRule(`^[a-zA-Z0-9._-]+$`), // Only alphanumeric, dots, underscores, hyphens
		NewFileContentRule(func(reader io.Reader) error {
			// Check for executable signatures
			buf := make([]byte, 512)
			n, err := reader.Read(buf)
			if err != nil && err != io.EOF {
				return err
			}

			content := string(buf[:n])

			// Check for common executable signatures
			if strings.HasPrefix(content, "MZ") || // Windows PE
				strings.HasPrefix(content, "\x7fELF") || // Linux ELF
				strings.HasPrefix(content, "\xca\xfe\xba\xbe") || // Java class
				strings.HasPrefix(content, "#!/") { // Shell script
				return fmt.Errorf("executable files are not allowed")
			}

			return nil
		}, "File content validation failed"),
	)
}

// ProfileImageValidator returns a validator for profile images
func ProfileImageValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule("image/jpeg", "image/png"),
		NewFileExtensionRule("jpg", "jpeg", "png"),
		NewFileSizeRule(2*1024*1024, 1024),          // 2MB max, 1KB min
		NewImageDimensionRule(100, 100, 1000, 1000), // 100x100 to 1000x1000
		NewImageAspectRatioRule(1.0, 0.1),           // Square images with 10% tolerance
	)
}

// ThumbnailValidator returns a validator for thumbnail images
func ThumbnailValidator() *FileValidator {
	return NewFileValidator(
		NewFileTypeRule("image/jpeg", "image/png", "image/webp"),
		NewFileExtensionRule("jpg", "jpeg", "png", "webp"),
		NewFileSizeRule(500*1024, 1024),         // 500KB max, 1KB min
		NewImageDimensionRule(50, 50, 300, 300), // 50x50 to 300x300
	)
}

// Helper functions for creating common validation rules

// MaxFileSize creates a maximum file size rule
func MaxFileSize(size string) *FileSizeRule {
	bytes, err := ParseFileSize(size)
	if err != nil {
		panic(fmt.Sprintf("invalid file size: %s", size))
	}
	return NewFileSizeRule(bytes)
}

// MinFileSize creates a minimum file size rule
func MinFileSize(size string) *FileSizeRule {
	bytes, err := ParseFileSize(size)
	if err != nil {
		panic(fmt.Sprintf("invalid file size: %s", size))
	}
	return NewFileSizeRule(int64(^uint64(0)>>1), bytes) // Max int64 as max size
}

// FileSizeBetween creates a file size range rule
func FileSizeBetween(minSize, maxSize string) *FileSizeRule {
	minBytes, err := ParseFileSize(minSize)
	if err != nil {
		panic(fmt.Sprintf("invalid minimum file size: %s", minSize))
	}

	maxBytes, err := ParseFileSize(maxSize)
	if err != nil {
		panic(fmt.Sprintf("invalid maximum file size: %s", maxSize))
	}

	return NewFileSizeRule(maxBytes, minBytes)
}

// OnlyImages creates a rule that only allows image files
func OnlyImages() *FileTypeRule {
	return NewFileTypeRule("image/jpeg", "image/png", "image/gif", "image/webp", "image/svg+xml")
}

// OnlyDocuments creates a rule that only allows document files
func OnlyDocuments() *FileTypeRule {
	return NewFileTypeRule(
		"application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"text/plain",
		"text/csv",
	)
}

// ExactImageDimensions creates an exact image dimension rule
func ExactImageDimensions(width, height int) *ImageDimensionRule {
	return NewImageDimensionRule(width, height, width, height)
}

// MaxImageDimensions creates a maximum image dimension rule
func MaxImageDimensions(width, height int) *ImageDimensionRule {
	return NewImageDimensionRule(0, 0, width, height)
}

// MinImageDimensions creates a minimum image dimension rule
func MinImageDimensions(width, height int) *ImageDimensionRule {
	return NewImageDimensionRule(width, height, 0, 0)
}

// SquareImage creates a rule for square images
func SquareImage() *ImageAspectRatioRule {
	return NewImageAspectRatioRule(1.0, 0.05) // 1:1 ratio with 5% tolerance
}

// LandscapeImage creates a rule for landscape images
func LandscapeImage() *ImageAspectRatioRule {
	return NewImageAspectRatioRule(1.5, 0.2) // 3:2 ratio with tolerance
}

// PortraitImage creates a rule for portrait images
func PortraitImage() *ImageAspectRatioRule {
	return NewImageAspectRatioRule(0.67, 0.2) // 2:3 ratio with tolerance
}

// SafeFilename creates a rule for safe filenames
func SafeFilename() *FilenameRule {
	return NewFilenameRule(`^[a-zA-Z0-9._-]+$`)
}

// NoSpacesInFilename creates a rule that disallows spaces in filenames
func NoSpacesInFilename() *FilenameRule {
	return NewFilenameRule(`^[^\s]+$`)
}

// ValidateFile validates a file using a validator
func ValidateFile(file *UploadedFile, validator *FileValidator) error {
	return validator.Validate(file)
}

// ValidateFiles validates multiple files using a validator
func ValidateFiles(files []*UploadedFile, validator *FileValidator) []error {
	var errors []error

	for _, file := range files {
		if err := validator.Validate(file); err != nil {
			errors = append(errors, err)
		}
	}

	return errors
}

// ValidationResult represents the result of file validation
type ValidationResult struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// ValidateFileWithResult validates a file and returns a structured result
func ValidateFileWithResult(file *UploadedFile, validator *FileValidator) *ValidationResult {
	err := validator.Validate(file)
	if err != nil {
		return &ValidationResult{
			Valid:  false,
			Errors: []string{err.Error()},
		}
	}

	return &ValidationResult{
		Valid: true,
	}
}

// ValidateFilesWithResult validates multiple files and returns structured results
func ValidateFilesWithResult(files []*UploadedFile, validator *FileValidator) []*ValidationResult {
	var results []*ValidationResult

	for _, file := range files {
		result := ValidateFileWithResult(file, validator)
		results = append(results, result)
	}

	return results
}

// ParseImageDimensions parses image dimensions from a string like "800x600"
func ParseImageDimensions(dimensions string) (width, height int, err error) {
	parts := strings.Split(dimensions, "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid dimension format: %s", dimensions)
	}

	width, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid width: %s", parts[0])
	}

	height, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid height: %s", parts[1])
	}

	return width, height, nil
}
