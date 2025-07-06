package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Storage implements Storage interface for S3-compatible storage (AWS S3, Cloudflare R2, MinIO)
type S3Storage struct {
	*Adapter
	client   *s3.Client
	bucket   string
	region   string
	endpoint string
	baseURL  string
	provider string // "s3", "r2", "minio"
}

// S3Config holds S3-specific configuration
type S3Config struct {
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	Endpoint        string `json:"endpoint,omitempty"`         // For R2 and MinIO
	BaseURL         string `json:"base_url,omitempty"`         // For custom domain
	ForcePathStyle  bool   `json:"force_path_style,omitempty"` // For MinIO
	UseSSL          bool   `json:"use_ssl,omitempty"`          // For MinIO
	Provider        string `json:"provider,omitempty"`         // "s3", "r2", "minio"
}

// NewS3Storage creates a new S3-compatible storage instance
func NewS3Storage(diskConfig DiskConfig) (*S3Storage, error) {
	// Extract configuration
	s3Config, err := extractS3Config(diskConfig)
	if err != nil {
		return nil, fmt.Errorf("invalid S3 configuration: %w", err)
	}

	// Validate required fields
	if s3Config.Bucket == "" {
		return nil, fmt.Errorf("S3 bucket is required")
	}

	// Set defaults
	if s3Config.Region == "" {
		s3Config.Region = "us-east-1"
	}
	if s3Config.Provider == "" {
		s3Config.Provider = "s3"
	}

	// Create AWS config
	var cfg aws.Config
	var configErr error

	if s3Config.AccessKeyID != "" && s3Config.SecretAccessKey != "" {
		// Use provided credentials
		cfg, configErr = config.LoadDefaultConfig(context.TODO(),
			config.WithRegion(s3Config.Region),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				s3Config.AccessKeyID,
				s3Config.SecretAccessKey,
				"",
			)),
		)
	} else {
		// Use default credential chain
		cfg, configErr = config.LoadDefaultConfig(context.TODO(),
			config.WithRegion(s3Config.Region),
		)
	}

	if configErr != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", configErr)
	}

	// Create S3 client with custom endpoint if provided
	var client *s3.Client
	if s3Config.Endpoint != "" {
		client = s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(s3Config.Endpoint)
			o.UsePathStyle = s3Config.ForcePathStyle
		})
	} else {
		client = s3.NewFromConfig(cfg)
	}

	// Determine base URL for public access
	baseURL := s3Config.BaseURL
	if baseURL == "" {
		baseURL = generateBaseURL(s3Config)
	}

	return &S3Storage{
		Adapter:  NewAdapter(diskConfig),
		client:   client,
		bucket:   s3Config.Bucket,
		region:   s3Config.Region,
		endpoint: s3Config.Endpoint,
		baseURL:  baseURL,
		provider: s3Config.Provider,
	}, nil
}

// extractS3Config extracts S3 configuration from DiskConfig
func extractS3Config(diskConfig DiskConfig) (*S3Config, error) {
	s3Config := &S3Config{}

	// Extract from options map
	if bucket, ok := diskConfig.Options["bucket"].(string); ok {
		s3Config.Bucket = bucket
	}
	if region, ok := diskConfig.Options["region"].(string); ok {
		s3Config.Region = region
	}
	if accessKey, ok := diskConfig.Options["access_key_id"].(string); ok {
		s3Config.AccessKeyID = accessKey
	}
	if secretKey, ok := diskConfig.Options["secret_access_key"].(string); ok {
		s3Config.SecretAccessKey = secretKey
	}
	if endpoint, ok := diskConfig.Options["endpoint"].(string); ok {
		s3Config.Endpoint = endpoint
	}
	if baseURL, ok := diskConfig.Options["base_url"].(string); ok {
		s3Config.BaseURL = baseURL
	}
	if forcePathStyle, ok := diskConfig.Options["force_path_style"].(bool); ok {
		s3Config.ForcePathStyle = forcePathStyle
	}
	if useSSL, ok := diskConfig.Options["use_ssl"].(bool); ok {
		s3Config.UseSSL = useSSL
	}
	if provider, ok := diskConfig.Options["provider"].(string); ok {
		s3Config.Provider = provider
	}

	return s3Config, nil
}

// generateBaseURL generates a base URL for public access
func generateBaseURL(config *S3Config) string {
	switch config.Provider {
	case "r2":
		if config.Endpoint != "" {
			return fmt.Sprintf("https://%s", config.Endpoint)
		}
		return fmt.Sprintf("https://%s.r2.cloudflarestorage.com", config.Bucket)
	case "minio":
		if config.Endpoint != "" {
			protocol := "https"
			if !config.UseSSL {
				protocol = "http"
			}
			return fmt.Sprintf("%s://%s", protocol, config.Endpoint)
		}
		return ""
	default: // s3
		return fmt.Sprintf("https://%s.s3.%s.amazonaws.com", config.Bucket, config.Region)
	}
}

// Put stores content at the given path
func (s *S3Storage) Put(path string, contents []byte) error {
	key := s.normalizeKey(path)
	contentType := s.detectContentType(path, contents)

	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(contents),
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	s.DispatchEvent("file.uploaded", path, map[string]interface{}{
		"size":         len(contents),
		"content_type": contentType,
	})

	return nil
}

// PutFile stores a file from a reader
func (s *S3Storage) PutFile(path string, file io.Reader) error {
	key := s.normalizeKey(path)
	contentType := s.detectContentTypeFromPath(path)

	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	s.DispatchEvent("file.uploaded", path, map[string]interface{}{
		"content_type": contentType,
	})

	return nil
}

// PutFileAs stores a file with a custom name
func (s *S3Storage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := filepath.Join(path, name)
	key := s.normalizeKey(fullPath)
	contentType := s.detectContentTypeFromPath(name)

	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return &StorageError{Op: "put_file_as", Path: fullPath, Err: err}
	}

	s.DispatchEvent("file.uploaded", fullPath, map[string]interface{}{
		"content_type": contentType,
	})

	return nil
}

// Get retrieves content from the given path
func (s *S3Storage) Get(path string) ([]byte, error) {
	key := s.normalizeKey(path)

	result, err := s.client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return nil, &StorageError{Op: "get", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}
	defer result.Body.Close()

	data, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}

	s.DispatchEvent("file.downloaded", path, map[string]interface{}{
		"size": len(data),
	})

	return data, nil
}

// GetStream retrieves a stream from the given path
func (s *S3Storage) GetStream(path string) (io.ReadCloser, error) {
	key := s.normalizeKey(path)

	result, err := s.client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return nil, &StorageError{Op: "get_stream", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get_stream", Path: path, Err: err}
	}

	s.DispatchEvent("file.streamed", path, nil)

	return result.Body, nil
}

// Exists checks if a file exists
func (s *S3Storage) Exists(path string) (bool, error) {
	key := s.normalizeKey(path)

	_, err := s.client.HeadObject(context.TODO(), &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		if s.isNotFoundError(err) {
			return false, nil
		}
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	return true, nil
}

// Missing checks if a file is missing
func (s *S3Storage) Missing(path string) (bool, error) {
	exists, err := s.Exists(path)
	return !exists, err
}

// Delete removes a file
func (s *S3Storage) Delete(path string) error {
	key := s.normalizeKey(path)

	_, err := s.client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	s.DispatchEvent("file.deleted", path, nil)

	return nil
}

// DeleteDirectory removes a directory and all its contents
func (s *S3Storage) DeleteDirectory(path string) error {
	prefix := s.normalizeKey(path)
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	// List all objects with the prefix
	objects, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return &StorageError{Op: "delete_directory", Path: path, Err: err}
	}

	// Delete all objects
	if len(objects.Contents) > 0 {
		objectsToDelete := make([]types.ObjectIdentifier, len(objects.Contents))
		for i, obj := range objects.Contents {
			objectsToDelete[i] = types.ObjectIdentifier{
				Key: obj.Key,
			}
		}

		_, err = s.client.DeleteObjects(context.TODO(), &s3.DeleteObjectsInput{
			Bucket: aws.String(s.bucket),
			Delete: &types.Delete{
				Objects: objectsToDelete,
			},
		})

		if err != nil {
			return &StorageError{Op: "delete_directory", Path: path, Err: err}
		}
	}

	s.DispatchEvent("directory.deleted", path, map[string]interface{}{
		"files_count": len(objects.Contents),
	})

	return nil
}

// Copy copies a file from source to destination
func (s *S3Storage) Copy(from, to string) error {
	fromKey := s.normalizeKey(from)
	toKey := s.normalizeKey(to)

	_, err := s.client.CopyObject(context.TODO(), &s3.CopyObjectInput{
		Bucket:     aws.String(s.bucket),
		CopySource: aws.String(fmt.Sprintf("%s/%s", s.bucket, fromKey)),
		Key:        aws.String(toKey),
	})

	if err != nil {
		return &StorageError{Op: "copy", Path: fmt.Sprintf("%s -> %s", from, to), Err: err}
	}

	s.DispatchEvent("file.copied", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Move moves a file from source to destination
func (s *S3Storage) Move(from, to string) error {
	// Copy the file first
	if err := s.Copy(from, to); err != nil {
		return err
	}

	// Delete the original file
	if err := s.Delete(from); err != nil {
		return err
	}

	s.DispatchEvent("file.moved", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Files returns all files in a directory
func (s *S3Storage) Files(directory string) ([]string, error) {
	prefix := s.normalizeKey(directory)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	result, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket:    aws.String(s.bucket),
		Prefix:    aws.String(prefix),
		Delimiter: aws.String("/"),
	})
	if err != nil {
		return nil, &StorageError{Op: "files", Path: directory, Err: err}
	}

	var files []string
	for _, obj := range result.Contents {
		if *obj.Key != prefix { // Skip the directory itself
			files = append(files, strings.TrimPrefix(*obj.Key, prefix))
		}
	}

	return files, nil
}

// AllFiles returns all files in a directory recursively
func (s *S3Storage) AllFiles(directory string) ([]string, error) {
	prefix := s.normalizeKey(directory)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	result, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, &StorageError{Op: "all_files", Path: directory, Err: err}
	}

	var files []string
	for _, obj := range result.Contents {
		if *obj.Key != prefix { // Skip the directory itself
			files = append(files, strings.TrimPrefix(*obj.Key, prefix))
		}
	}

	return files, nil
}

// Directories returns all directories in a directory
func (s *S3Storage) Directories(directory string) ([]string, error) {
	prefix := s.normalizeKey(directory)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	result, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket:    aws.String(s.bucket),
		Prefix:    aws.String(prefix),
		Delimiter: aws.String("/"),
	})
	if err != nil {
		return nil, &StorageError{Op: "directories", Path: directory, Err: err}
	}

	var directories []string
	for _, commonPrefix := range result.CommonPrefixes {
		dir := strings.TrimPrefix(*commonPrefix.Prefix, prefix)
		dir = strings.TrimSuffix(dir, "/")
		if dir != "" {
			directories = append(directories, dir)
		}
	}

	return directories, nil
}

// AllDirectories returns all directories in a directory recursively
func (s *S3Storage) AllDirectories(directory string) ([]string, error) {
	prefix := s.normalizeKey(directory)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	result, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, &StorageError{Op: "all_directories", Path: directory, Err: err}
	}

	directorySet := make(map[string]bool)
	for _, obj := range result.Contents {
		key := strings.TrimPrefix(*obj.Key, prefix)
		if strings.Contains(key, "/") {
			dir := filepath.Dir(key)
			// Handle nested directories
			parts := strings.Split(dir, "/")
			currentPath := ""
			for _, part := range parts {
				if currentPath == "" {
					currentPath = part
				} else {
					currentPath = filepath.Join(currentPath, part)
				}
				directorySet[currentPath] = true
			}
		}
	}

	var directories []string
	for dir := range directorySet {
		directories = append(directories, dir)
	}

	return directories, nil
}

// MakeDirectory creates a directory (S3 doesn't have real directories, so this creates a placeholder)
func (s *S3Storage) MakeDirectory(path string) error {
	key := s.normalizeKey(path)
	if !strings.HasSuffix(key, "/") {
		key += "/"
	}

	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader([]byte{}),
	})

	if err != nil {
		return &StorageError{Op: "make_directory", Path: path, Err: err}
	}

	s.DispatchEvent("directory.created", path, nil)

	return nil
}

// Size returns the size of a file
func (s *S3Storage) Size(path string) (int64, error) {
	key := s.normalizeKey(path)

	result, err := s.client.HeadObject(context.TODO(), &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return 0, &StorageError{Op: "size", Path: path, Err: fmt.Errorf("file not found")}
		}
		return 0, &StorageError{Op: "size", Path: path, Err: err}
	}

	return *result.ContentLength, nil
}

// LastModified returns the last modification time of a file
func (s *S3Storage) LastModified(path string) (time.Time, error) {
	key := s.normalizeKey(path)

	result, err := s.client.HeadObject(context.TODO(), &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: fmt.Errorf("file not found")}
		}
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: err}
	}

	return *result.LastModified, nil
}

// MimeType returns the MIME type of a file
func (s *S3Storage) MimeType(path string) (string, error) {
	key := s.normalizeKey(path)

	result, err := s.client.HeadObject(context.TODO(), &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return "", &StorageError{Op: "mime_type", Path: path, Err: fmt.Errorf("file not found")}
		}
		return "", &StorageError{Op: "mime_type", Path: path, Err: err}
	}

	if result.ContentType != nil {
		return *result.ContentType, nil
	}

	// Fallback to detecting from file extension
	return s.detectContentTypeFromPath(path), nil
}

// URL returns the URL for a file
func (s *S3Storage) URL(path string) (string, error) {
	key := s.normalizeKey(path)

	if s.baseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.baseURL, "/"), key), nil
	}

	// Fallback to provider-specific URL generation
	switch s.provider {
	case "r2":
		return fmt.Sprintf("https://%s.r2.cloudflarestorage.com/%s", s.bucket, key), nil
	case "minio":
		if s.endpoint != "" {
			protocol := "https"
			if strings.Contains(s.endpoint, "localhost") || strings.Contains(s.endpoint, "127.0.0.1") {
				protocol = "http"
			}
			return fmt.Sprintf("%s://%s/%s/%s", protocol, s.endpoint, s.bucket, key), nil
		}
		return "", fmt.Errorf("MinIO endpoint not configured")
	default: // s3
		return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucket, s.region, key), nil
	}
}

// TemporaryURL returns a temporary URL for a file
func (s *S3Storage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	key := s.normalizeKey(path)

	presignClient := s3.NewPresignClient(s.client)
	request, err := presignClient.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expiration
	})
	if err != nil {
		return "", &StorageError{Op: "temporary_url", Path: path, Err: err}
	}

	return request.URL, nil
}

// Path returns the full path for a file
func (s *S3Storage) Path(path string) string {
	return fmt.Sprintf("%s://%s/%s", s.provider, s.bucket, s.normalizeKey(path))
}

// SetVisibility sets the visibility of a file
func (s *S3Storage) SetVisibility(path string, visibility string) error {
	key := s.normalizeKey(path)

	var acl types.ObjectCannedACL
	switch visibility {
	case "public":
		acl = types.ObjectCannedACLPublicRead
	case "private":
		acl = types.ObjectCannedACLPrivate
	default:
		return &StorageError{Op: "set_visibility", Path: path, Err: fmt.Errorf("invalid visibility: %s", visibility)}
	}

	_, err := s.client.PutObjectAcl(context.TODO(), &s3.PutObjectAclInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		ACL:    acl,
	})

	if err != nil {
		return &StorageError{Op: "set_visibility", Path: path, Err: err}
	}

	s.DispatchEvent("file.visibility_changed", path, map[string]interface{}{
		"visibility": visibility,
	})

	return nil
}

// GetVisibility returns the visibility of a file
func (s *S3Storage) GetVisibility(path string) (string, error) {
	key := s.normalizeKey(path)

	result, err := s.client.GetObjectAcl(context.TODO(), &s3.GetObjectAclInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if s.isNotFoundError(err) {
			return "", &StorageError{Op: "get_visibility", Path: path, Err: fmt.Errorf("file not found")}
		}
		return "", &StorageError{Op: "get_visibility", Path: path, Err: err}
	}

	// Check if object is publicly readable
	for _, grant := range result.Grants {
		if grant.Grantee != nil && grant.Grantee.URI != nil {
			if *grant.Grantee.URI == "http://acs.amazonaws.com/groups/global/AllUsers" {
				if grant.Permission == types.PermissionRead {
					return "public", nil
				}
			}
		}
	}

	return "private", nil
}

// Helper methods

// normalizeKey normalizes the S3 key by removing leading slashes
func (s *S3Storage) normalizeKey(path string) string {
	return strings.TrimPrefix(path, "/")
}

// isNotFoundError checks if an error is a "not found" error
func (s *S3Storage) isNotFoundError(err error) bool {
	var notFound *types.NotFound
	var noSuchKey *types.NoSuchKey
	return errors.As(err, &notFound) || errors.As(err, &noSuchKey)
}

// detectContentType detects content type from file content and path
func (s *S3Storage) detectContentType(path string, content []byte) string {
	// First try to detect from content
	if len(content) > 0 {
		if contentType := http.DetectContentType(content); contentType != "application/octet-stream" {
			return contentType
		}
	}

	// Fallback to path-based detection
	return s.detectContentTypeFromPath(path)
}

// detectContentTypeFromPath detects content type from file path
func (s *S3Storage) detectContentTypeFromPath(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	contentTypes := map[string]string{
		".html": "text/html",
		".htm":  "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".xml":  "application/xml",
		".txt":  "text/plain",
		".md":   "text/markdown",
		".pdf":  "application/pdf",
		".zip":  "application/zip",
		".tar":  "application/x-tar",
		".gz":   "application/gzip",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".svg":  "image/svg+xml",
		".webp": "image/webp",
		".ico":  "image/x-icon",
		".mp4":  "video/mp4",
		".webm": "video/webm",
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".ogg":  "audio/ogg",
	}

	if contentType, exists := contentTypes[ext]; exists {
		return contentType
	}

	return "application/octet-stream"
}
