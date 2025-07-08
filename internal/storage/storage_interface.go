package storage

import (
	"context"
	"io"
	"time"
)

// StorageProviderInterface defines the interface for storage providers
type StorageProviderInterface interface {
	// File operations
	Upload(ctx context.Context, reader io.Reader, path string) (string, error)
	Download(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
	Exists(ctx context.Context, path string) (bool, error)
	Move(ctx context.Context, oldPath, newPath string) error
	Copy(ctx context.Context, srcPath, dstPath string) error

	// URL operations
	GetURL(ctx context.Context, path string) (string, error)
	GetSignedURL(ctx context.Context, path string, expiry time.Duration) (string, error)
	GetPublicURL(ctx context.Context, path string) (string, error)

	// Metadata operations
	GetMetadata(ctx context.Context, path string) (map[string]interface{}, error)
	SetMetadata(ctx context.Context, path string, metadata map[string]interface{}) error

	// Directory operations
	ListFiles(ctx context.Context, prefix string) ([]string, error)
	CreateDirectory(ctx context.Context, path string) error
	DeleteDirectory(ctx context.Context, path string) error

	// Storage information
	GetSize(ctx context.Context, path string) (int64, error)
	GetUsage(ctx context.Context) (int64, error)

	// Provider information
	GetProviderName() string
	GetProviderType() string
	IsPublic() bool
}
