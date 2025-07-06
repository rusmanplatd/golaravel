package storage

import (
	"fmt"
	"strings"
)

// MinIOStorage implements Storage interface for MinIO
type MinIOStorage struct {
	*S3Storage
}

// NewMinIOStorage creates a new MinIO storage instance
func NewMinIOStorage(diskConfig DiskConfig) (*MinIOStorage, error) {
	// Set MinIO-specific defaults
	if diskConfig.Options == nil {
		diskConfig.Options = make(map[string]interface{})
	}

	// Set provider to MinIO
	diskConfig.Options["provider"] = "minio"

	// Validate required fields
	endpoint, ok := diskConfig.Options["endpoint"].(string)
	if !ok || endpoint == "" {
		return nil, fmt.Errorf("MinIO endpoint is required")
	}

	// Set default region for MinIO
	if _, exists := diskConfig.Options["region"]; !exists {
		diskConfig.Options["region"] = "us-east-1"
	}

	// Force path style for MinIO
	diskConfig.Options["force_path_style"] = true

	// Set SSL default based on endpoint
	if _, exists := diskConfig.Options["use_ssl"]; !exists {
		useSSL := !strings.Contains(endpoint, "localhost") && !strings.Contains(endpoint, "127.0.0.1")
		diskConfig.Options["use_ssl"] = useSSL
	}

	// Create base S3 storage
	s3Storage, err := NewS3Storage(diskConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO storage: %w", err)
	}

	return &MinIOStorage{
		S3Storage: s3Storage,
	}, nil
}

// URL returns the URL for a file in MinIO
func (minio *MinIOStorage) URL(path string) (string, error) {
	key := minio.normalizeKey(path)

	// Use custom domain if provided
	if minio.baseURL != "" && !strings.Contains(minio.baseURL, minio.endpoint) {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(minio.baseURL, "/"), key), nil
	}

	// Use MinIO endpoint URL format
	if minio.endpoint != "" {
		protocol := "https"
		if strings.Contains(minio.endpoint, "localhost") || strings.Contains(minio.endpoint, "127.0.0.1") {
			protocol = "http"
		}
		return fmt.Sprintf("%s://%s/%s/%s", protocol, minio.endpoint, minio.bucket, key), nil
	}

	return "", fmt.Errorf("MinIO endpoint not configured")
}

// Path returns the full path for a file in MinIO
func (minio *MinIOStorage) Path(path string) string {
	return fmt.Sprintf("minio://%s/%s", minio.bucket, minio.normalizeKey(path))
}

// MinIOConfig holds MinIO-specific configuration
type MinIOConfig struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	Bucket          string `json:"bucket"`
	Region          string `json:"region,omitempty"`
	UseSSL          bool   `json:"use_ssl,omitempty"`
	CustomDomain    string `json:"custom_domain,omitempty"`
}

// NewMinIOStorageWithConfig creates a new MinIO storage with MinIOConfig
func NewMinIOStorageWithConfig(config MinIOConfig) (*MinIOStorage, error) {
	diskConfig := DiskConfig{
		Driver: "minio",
		Options: map[string]interface{}{
			"endpoint":          config.Endpoint,
			"access_key_id":     config.AccessKeyID,
			"secret_access_key": config.SecretAccessKey,
			"bucket":            config.Bucket,
			"region":            config.Region,
			"use_ssl":           config.UseSSL,
			"provider":          "minio",
			"force_path_style":  true,
		},
	}

	if config.CustomDomain != "" {
		protocol := "https"
		if !config.UseSSL {
			protocol = "http"
		}
		diskConfig.Options["base_url"] = fmt.Sprintf("%s://%s", protocol, config.CustomDomain)
	}

	if config.Region == "" {
		diskConfig.Options["region"] = "us-east-1"
	}

	return NewMinIOStorage(diskConfig)
}

// IsMinIOError checks if an error is MinIO-specific
func IsMinIOError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()
	minioErrors := []string{
		"ServerNotInitialized",
		"BucketNotEmpty",
		"AllAccessDisabled",
		"MalformedPolicy",
		"InvalidBucketName",
		"BucketAlreadyExists",
		"BucketAlreadyOwnedByYou",
	}

	for _, minioErr := range minioErrors {
		if strings.Contains(errStr, minioErr) {
			return true
		}
	}

	return false
}

// CreateBucket creates a new bucket in MinIO
func (minio *MinIOStorage) CreateBucket() error {
	// MinIO buckets are typically created through the MinIO admin interface
	// or using the MinIO client. This is a placeholder for bucket creation logic.
	// In practice, you would use the MinIO Go client for this operation.
	return fmt.Errorf("bucket creation should be done through MinIO admin interface")
}

// ListBuckets lists all buckets (MinIO-specific helper)
func (minio *MinIOStorage) ListBuckets() ([]string, error) {
	// This would require additional MinIO client setup
	// For now, return an error indicating this feature needs implementation
	return nil, fmt.Errorf("bucket listing requires MinIO client implementation")
}

// GetBucketPolicy gets the bucket policy (MinIO-specific helper)
func (minio *MinIOStorage) GetBucketPolicy() (string, error) {
	// This would require additional MinIO client setup
	return "", fmt.Errorf("bucket policy retrieval requires MinIO client implementation")
}

// SetBucketPolicy sets the bucket policy (MinIO-specific helper)
func (minio *MinIOStorage) SetBucketPolicy(policy string) error {
	// This would require additional MinIO client setup
	return fmt.Errorf("bucket policy setting requires MinIO client implementation")
}
