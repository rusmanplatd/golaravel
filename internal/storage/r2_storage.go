package storage

import (
	"fmt"
)

// R2Storage implements Storage interface for Cloudflare R2
type R2Storage struct {
	*S3Storage
}

// NewR2Storage creates a new Cloudflare R2 storage instance
func NewR2Storage(diskConfig DiskConfig) (*R2Storage, error) {
	// Set R2-specific defaults
	if diskConfig.Options == nil {
		diskConfig.Options = make(map[string]interface{})
	}

	// Set provider to R2
	diskConfig.Options["provider"] = "r2"

	// Set R2-specific endpoint if not provided
	if _, exists := diskConfig.Options["endpoint"]; !exists {
		accountID, ok := diskConfig.Options["account_id"].(string)
		if !ok {
			return nil, fmt.Errorf("Cloudflare R2 account_id is required")
		}
		diskConfig.Options["endpoint"] = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)
	}

	// Set default region for R2
	if _, exists := diskConfig.Options["region"]; !exists {
		diskConfig.Options["region"] = "auto"
	}

	// Force path style for R2
	diskConfig.Options["force_path_style"] = true

	// Create base S3 storage
	s3Storage, err := NewS3Storage(diskConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create R2 storage: %w", err)
	}

	return &R2Storage{
		S3Storage: s3Storage,
	}, nil
}

// URL returns the URL for a file in R2
func (r2 *R2Storage) URL(path string) (string, error) {
	key := r2.normalizeKey(path)

	// Use custom domain if provided
	if r2.baseURL != "" {
		return fmt.Sprintf("%s/%s", r2.baseURL, key), nil
	}

	// Use R2 public URL format
	return fmt.Sprintf("https://%s.r2.cloudflarestorage.com/%s", r2.bucket, key), nil
}

// Path returns the full path for a file in R2
func (r2 *R2Storage) Path(path string) string {
	return fmt.Sprintf("r2://%s/%s", r2.bucket, r2.normalizeKey(path))
}

// R2Config holds R2-specific configuration
type R2Config struct {
	AccountID       string `json:"account_id"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	Bucket          string `json:"bucket"`
	CustomDomain    string `json:"custom_domain,omitempty"`
	Region          string `json:"region,omitempty"`
}

// NewR2StorageWithConfig creates a new R2 storage with R2Config
func NewR2StorageWithConfig(config R2Config) (*R2Storage, error) {
	diskConfig := DiskConfig{
		Driver: "r2",
		Options: map[string]interface{}{
			"account_id":        config.AccountID,
			"access_key_id":     config.AccessKeyID,
			"secret_access_key": config.SecretAccessKey,
			"bucket":            config.Bucket,
			"region":            config.Region,
			"provider":          "r2",
			"force_path_style":  true,
		},
	}

	if config.CustomDomain != "" {
		diskConfig.Options["base_url"] = fmt.Sprintf("https://%s", config.CustomDomain)
	}

	if config.Region == "" {
		diskConfig.Options["region"] = "auto"
	}

	return NewR2Storage(diskConfig)
}
