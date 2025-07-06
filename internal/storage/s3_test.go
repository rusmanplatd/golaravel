package storage

import (
	"testing"
)

func TestS3StorageCreation(t *testing.T) {
	// Test basic S3 storage creation
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket": "test-bucket",
			"region": "us-east-1",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	if storage.bucket != "test-bucket" {
		t.Errorf("Expected bucket to be 'test-bucket', got '%s'", storage.bucket)
	}

	if storage.region != "us-east-1" {
		t.Errorf("Expected region to be 'us-east-1', got '%s'", storage.region)
	}

	if storage.provider != "s3" {
		t.Errorf("Expected provider to be 's3', got '%s'", storage.provider)
	}
}

func TestS3StorageWithCredentials(t *testing.T) {
	// Test S3 storage with credentials
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket":            "test-bucket",
			"region":            "us-west-2",
			"access_key_id":     "AKIAIOSFODNN7EXAMPLE",
			"secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			"provider":          "s3",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage with credentials: %v", err)
	}

	if storage.bucket != "test-bucket" {
		t.Errorf("Expected bucket to be 'test-bucket', got '%s'", storage.bucket)
	}

	if storage.region != "us-west-2" {
		t.Errorf("Expected region to be 'us-west-2', got '%s'", storage.region)
	}
}

func TestS3StorageURL(t *testing.T) {
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket": "test-bucket",
			"region": "us-east-1",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	url, err := storage.URL("test/file.txt")
	if err != nil {
		t.Fatalf("Failed to get URL: %v", err)
	}

	expected := "https://test-bucket.s3.us-east-1.amazonaws.com/test/file.txt"
	if url != expected {
		t.Errorf("Expected URL to be '%s', got '%s'", expected, url)
	}
}

func TestS3StorageWithCustomBaseURL(t *testing.T) {
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket":   "test-bucket",
			"region":   "us-east-1",
			"base_url": "https://cdn.example.com",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	url, err := storage.URL("test/file.txt")
	if err != nil {
		t.Fatalf("Failed to get URL: %v", err)
	}

	expected := "https://cdn.example.com/test/file.txt"
	if url != expected {
		t.Errorf("Expected URL to be '%s', got '%s'", expected, url)
	}
}

func TestR2StorageCreation(t *testing.T) {
	config := DiskConfig{
		Driver: "r2",
		Options: map[string]interface{}{
			"account_id":        "test-account",
			"bucket":            "test-bucket",
			"access_key_id":     "test-key",
			"secret_access_key": "test-secret",
		},
	}

	storage, err := NewR2Storage(config)
	if err != nil {
		t.Fatalf("Failed to create R2 storage: %v", err)
	}

	if storage.bucket != "test-bucket" {
		t.Errorf("Expected bucket to be 'test-bucket', got '%s'", storage.bucket)
	}

	if storage.provider != "r2" {
		t.Errorf("Expected provider to be 'r2', got '%s'", storage.provider)
	}
}

func TestR2StorageURL(t *testing.T) {
	config := DiskConfig{
		Driver: "r2",
		Options: map[string]interface{}{
			"account_id":        "test-account",
			"bucket":            "test-bucket",
			"access_key_id":     "test-key",
			"secret_access_key": "test-secret",
		},
	}

	storage, err := NewR2Storage(config)
	if err != nil {
		t.Fatalf("Failed to create R2 storage: %v", err)
	}

	url, err := storage.URL("test/file.txt")
	if err != nil {
		t.Fatalf("Failed to get URL: %v", err)
	}

	expected := "https://test-bucket.r2.cloudflarestorage.com/test/file.txt"
	if url != expected {
		t.Errorf("Expected URL to be '%s', got '%s'", expected, url)
	}
}

func TestMinIOStorageCreation(t *testing.T) {
	config := DiskConfig{
		Driver: "minio",
		Options: map[string]interface{}{
			"endpoint":          "localhost:9000",
			"bucket":            "test-bucket",
			"access_key_id":     "minioadmin",
			"secret_access_key": "minioadmin",
			"use_ssl":           false,
		},
	}

	storage, err := NewMinIOStorage(config)
	if err != nil {
		t.Fatalf("Failed to create MinIO storage: %v", err)
	}

	if storage.bucket != "test-bucket" {
		t.Errorf("Expected bucket to be 'test-bucket', got '%s'", storage.bucket)
	}

	if storage.provider != "minio" {
		t.Errorf("Expected provider to be 'minio', got '%s'", storage.provider)
	}

	if storage.endpoint != "localhost:9000" {
		t.Errorf("Expected endpoint to be 'localhost:9000', got '%s'", storage.endpoint)
	}
}

func TestMinIOStorageURL(t *testing.T) {
	config := DiskConfig{
		Driver: "minio",
		Options: map[string]interface{}{
			"endpoint":          "localhost:9000",
			"bucket":            "test-bucket",
			"access_key_id":     "minioadmin",
			"secret_access_key": "minioadmin",
			"use_ssl":           false,
		},
	}

	storage, err := NewMinIOStorage(config)
	if err != nil {
		t.Fatalf("Failed to create MinIO storage: %v", err)
	}

	url, err := storage.URL("test/file.txt")
	if err != nil {
		t.Fatalf("Failed to get URL: %v", err)
	}

	expected := "http://localhost:9000/test-bucket/test/file.txt"
	if url != expected {
		t.Errorf("Expected URL to be '%s', got '%s'", expected, url)
	}
}

func TestContentTypeDetection(t *testing.T) {
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket": "test-bucket",
			"region": "us-east-1",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	tests := []struct {
		path     string
		expected string
	}{
		{"test.jpg", "image/jpeg"},
		{"test.png", "image/png"},
		{"test.pdf", "application/pdf"},
		{"test.txt", "text/plain"},
		{"test.html", "text/html"},
		{"test.json", "application/json"},
		{"test.unknown", "application/octet-stream"},
	}

	for _, test := range tests {
		contentType := storage.detectContentTypeFromPath(test.path)
		if contentType != test.expected {
			t.Errorf("Expected content type for %s to be '%s', got '%s'", test.path, test.expected, contentType)
		}
	}
}

func TestNormalizeKey(t *testing.T) {
	config := DiskConfig{
		Driver: "s3",
		Options: map[string]interface{}{
			"bucket": "test-bucket",
			"region": "us-east-1",
		},
	}

	storage, err := NewS3Storage(config)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"/test/file.txt", "test/file.txt"},
		{"test/file.txt", "test/file.txt"},
		{"/", ""},
		{"", ""},
		{"//test//file.txt", "/test//file.txt"},
	}

	for _, test := range tests {
		result := storage.normalizeKey(test.input)
		if result != test.expected {
			t.Errorf("Expected normalized key for '%s' to be '%s', got '%s'", test.input, test.expected, result)
		}
	}
}

func TestStorageManagerWithMultipleDisks(t *testing.T) {
	config := &Config{
		Default: "s3",
		Disks: map[string]DiskConfig{
			"s3": {
				Driver: "s3",
				Options: map[string]interface{}{
					"bucket": "s3-bucket",
					"region": "us-east-1",
				},
			},
			"r2": {
				Driver: "r2",
				Options: map[string]interface{}{
					"account_id":        "test-account",
					"bucket":            "r2-bucket",
					"access_key_id":     "test-key",
					"secret_access_key": "test-secret",
				},
			},
			"minio": {
				Driver: "minio",
				Options: map[string]interface{}{
					"endpoint":          "localhost:9000",
					"bucket":            "minio-bucket",
					"access_key_id":     "minioadmin",
					"secret_access_key": "minioadmin",
					"use_ssl":           false,
				},
			},
		},
	}

	manager, err := NewStorageManager(config)
	if err != nil {
		t.Fatalf("Failed to create storage manager: %v", err)
	}

	// Test default disk
	defaultDisk := manager.Default()
	if s3Storage, ok := defaultDisk.(*S3Storage); ok {
		if s3Storage.bucket != "s3-bucket" {
			t.Errorf("Expected default disk bucket to be 's3-bucket', got '%s'", s3Storage.bucket)
		}
	} else {
		t.Error("Expected default disk to be S3Storage")
	}

	// Test specific disks
	r2Disk := manager.Disk("r2")
	if r2Storage, ok := r2Disk.(*R2Storage); ok {
		if r2Storage.bucket != "r2-bucket" {
			t.Errorf("Expected R2 disk bucket to be 'r2-bucket', got '%s'", r2Storage.bucket)
		}
	} else {
		t.Error("Expected R2 disk to be R2Storage")
	}

	minioDisk := manager.Disk("minio")
	if minioStorage, ok := minioDisk.(*MinIOStorage); ok {
		if minioStorage.bucket != "minio-bucket" {
			t.Errorf("Expected MinIO disk bucket to be 'minio-bucket', got '%s'", minioStorage.bucket)
		}
	} else {
		t.Error("Expected MinIO disk to be MinIOStorage")
	}

	// Test cloud disk
	cloudDisk := manager.Cloud()
	if cloudDisk == nil {
		t.Error("Expected cloud disk to be available")
	}
}
