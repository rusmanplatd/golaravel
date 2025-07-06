package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// GCSStorage implements Google Cloud Storage
type GCSStorage struct {
	Adapter
	client     *storage.Client
	bucket     string
	bucketName string
	baseURL    string
}

// GCSConfig represents Google Cloud Storage configuration
type GCSConfig struct {
	ProjectID         string `json:"project_id"`
	Bucket            string `json:"bucket"`
	KeyFilePath       string `json:"key_file_path,omitempty"`
	CredentialsJSON   string `json:"credentials_json,omitempty"`
	BaseURL           string `json:"base_url,omitempty"`
	PathPrefix        string `json:"path_prefix,omitempty"`
	DefaultVisibility string `json:"default_visibility,omitempty"`
}

// NewGCSStorage creates a new Google Cloud Storage instance
func NewGCSStorage(config DiskConfig) (*GCSStorage, error) {
	gcsConfig, ok := config.Options["gcs"].(GCSConfig)
	if !ok {
		return nil, fmt.Errorf("invalid GCS configuration")
	}

	if gcsConfig.ProjectID == "" || gcsConfig.Bucket == "" {
		return nil, fmt.Errorf("GCS project ID and bucket are required")
	}

	ctx := context.Background()
	var client *storage.Client
	var err error

	// Create client with credentials
	if gcsConfig.KeyFilePath != "" {
		client, err = storage.NewClient(ctx, option.WithCredentialsFile(gcsConfig.KeyFilePath))
	} else if gcsConfig.CredentialsJSON != "" {
		client, err = storage.NewClient(ctx, option.WithCredentialsJSON([]byte(gcsConfig.CredentialsJSON)))
	} else {
		// Use default credentials (environment variables, service account, etc.)
		client, err = storage.NewClient(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %w", err)
	}

	baseURL := gcsConfig.BaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("https://storage.googleapis.com/%s", gcsConfig.Bucket)
	}

	return &GCSStorage{
		Adapter:    *NewAdapter(config),
		client:     client,
		bucket:     gcsConfig.Bucket,
		bucketName: gcsConfig.Bucket,
		baseURL:    baseURL,
	}, nil
}

// Put stores content in Google Cloud Storage
func (g *GCSStorage) Put(path string, contents []byte) error {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	w := obj.NewWriter(ctx)
	defer w.Close()

	if _, err := w.Write(contents); err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	g.DispatchEvent("file.stored", path, map[string]interface{}{
		"size": len(contents),
	})

	return nil
}

// PutFile stores a file in Google Cloud Storage
func (g *GCSStorage) PutFile(path string, file io.Reader) error {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	w := obj.NewWriter(ctx)
	defer w.Close()

	if _, err := io.Copy(w, file); err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	g.DispatchEvent("file.stored", path, map[string]interface{}{})

	return nil
}

// PutFileAs stores a file with a specific name in Google Cloud Storage
func (g *GCSStorage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := filepath.Join(path, name)
	return g.PutFile(fullPath, file)
}

// Get retrieves content from Google Cloud Storage
func (g *GCSStorage) Get(path string) ([]byte, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	r, err := obj.NewReader(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return nil, &StorageError{Op: "get", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}
	defer r.Close()

	return io.ReadAll(r)
}

// GetStream retrieves a stream from Google Cloud Storage
func (g *GCSStorage) GetStream(path string) (io.ReadCloser, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	r, err := obj.NewReader(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return nil, &StorageError{Op: "get_stream", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get_stream", Path: path, Err: err}
	}

	return r, nil
}

// Exists checks if a file exists in Google Cloud Storage
func (g *GCSStorage) Exists(path string) (bool, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	_, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return false, nil
		}
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	return true, nil
}

// Missing checks if a file is missing in Google Cloud Storage
func (g *GCSStorage) Missing(path string) (bool, error) {
	exists, err := g.Exists(path)
	return !exists, err
}

// Delete removes a file from Google Cloud Storage
func (g *GCSStorage) Delete(path string) error {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	err := obj.Delete(ctx)
	if err != nil && err != storage.ErrObjectNotExist {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	g.DispatchEvent("file.deleted", path, map[string]interface{}{})

	return nil
}

// DeleteDirectory removes a directory from Google Cloud Storage
func (g *GCSStorage) DeleteDirectory(path string) error {
	path = NormalizePath(path)
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}

	ctx := context.Background()
	bucket := g.client.Bucket(g.bucket)

	// List all objects with the prefix
	it := bucket.Objects(ctx, &storage.Query{
		Prefix: path,
	})

	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return &StorageError{Op: "delete_directory", Path: path, Err: err}
		}

		// Delete each object
		obj := bucket.Object(attrs.Name)
		if err := obj.Delete(ctx); err != nil && err != storage.ErrObjectNotExist {
			return &StorageError{Op: "delete_directory", Path: attrs.Name, Err: err}
		}
	}

	g.DispatchEvent("directory.deleted", path, map[string]interface{}{})

	return nil
}

// Copy copies a file within Google Cloud Storage
func (g *GCSStorage) Copy(from, to string) error {
	from = NormalizePath(from)
	to = NormalizePath(to)

	ctx := context.Background()
	src := g.client.Bucket(g.bucket).Object(from)
	dst := g.client.Bucket(g.bucket).Object(to)

	_, err := dst.CopierFrom(src).Run(ctx)
	if err != nil {
		return &StorageError{Op: "copy", Path: from, Err: err}
	}

	g.DispatchEvent("file.copied", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Move moves a file within Google Cloud Storage
func (g *GCSStorage) Move(from, to string) error {
	if err := g.Copy(from, to); err != nil {
		return err
	}

	if err := g.Delete(from); err != nil {
		return err
	}

	g.DispatchEvent("file.moved", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Files lists files in a directory
func (g *GCSStorage) Files(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()
	bucket := g.client.Bucket(g.bucket)

	it := bucket.Objects(ctx, &storage.Query{
		Prefix:    directory,
		Delimiter: "/",
	})

	var files []string
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, &StorageError{Op: "files", Path: directory, Err: err}
		}

		// Only include files directly in this directory (not subdirectories)
		if attrs.Name != directory && !strings.HasSuffix(attrs.Name, "/") {
			files = append(files, attrs.Name)
		}
	}

	return files, nil
}

// AllFiles lists all files recursively in a directory
func (g *GCSStorage) AllFiles(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()
	bucket := g.client.Bucket(g.bucket)

	it := bucket.Objects(ctx, &storage.Query{
		Prefix: directory,
	})

	var files []string
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, &StorageError{Op: "all_files", Path: directory, Err: err}
		}

		// Only include files (not directories)
		if !strings.HasSuffix(attrs.Name, "/") {
			files = append(files, attrs.Name)
		}
	}

	return files, nil
}

// Directories lists directories in a path
func (g *GCSStorage) Directories(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()
	bucket := g.client.Bucket(g.bucket)

	it := bucket.Objects(ctx, &storage.Query{
		Prefix:    directory,
		Delimiter: "/",
	})

	var directories []string
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, &StorageError{Op: "directories", Path: directory, Err: err}
		}

		// Check for directory prefixes
		if attrs.Prefix != "" {
			// Remove trailing slash and directory prefix
			dirName := strings.TrimSuffix(attrs.Prefix, "/")
			dirName = strings.TrimPrefix(dirName, directory)
			if dirName != "" {
				directories = append(directories, dirName)
			}
		}
	}

	return directories, nil
}

// AllDirectories lists all directories recursively in a path
func (g *GCSStorage) AllDirectories(directory string) ([]string, error) {
	// GCS doesn't have true directories, so we simulate this
	// by looking at object prefixes
	allFiles, err := g.AllFiles(directory)
	if err != nil {
		return nil, err
	}

	dirSet := make(map[string]bool)
	prefix := NormalizePath(directory)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	for _, file := range allFiles {
		relativePath := strings.TrimPrefix(file, prefix)
		parts := strings.Split(relativePath, "/")

		// Build directory paths
		currentPath := prefix
		for i := 0; i < len(parts)-1; i++ {
			currentPath = filepath.Join(currentPath, parts[i])
			dirSet[currentPath] = true
		}
	}

	var directories []string
	for dir := range dirSet {
		directories = append(directories, dir)
	}

	return directories, nil
}

// MakeDirectory creates a directory (no-op for Google Cloud Storage)
func (g *GCSStorage) MakeDirectory(path string) error {
	// GCS doesn't have directories, they're implicit
	return nil
}

// Size returns the size of a file
func (g *GCSStorage) Size(path string) (int64, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	attrs, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return 0, &StorageError{Op: "size", Path: path, Err: fmt.Errorf("file not found")}
		}
		return 0, &StorageError{Op: "size", Path: path, Err: err}
	}

	return attrs.Size, nil
}

// LastModified returns the last modified time of a file
func (g *GCSStorage) LastModified(path string) (time.Time, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	attrs, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: fmt.Errorf("file not found")}
		}
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: err}
	}

	return attrs.Updated, nil
}

// MimeType returns the MIME type of a file
func (g *GCSStorage) MimeType(path string) (string, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	attrs, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return "", &StorageError{Op: "mime_type", Path: path, Err: fmt.Errorf("file not found")}
		}
		return "", &StorageError{Op: "mime_type", Path: path, Err: err}
	}

	contentType := attrs.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return contentType, nil
}

// URL returns the public URL of a file
func (g *GCSStorage) URL(path string) (string, error) {
	path = NormalizePath(path)
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(g.baseURL, "/"), path), nil
}

// TemporaryURL returns a temporary URL with expiration
func (g *GCSStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	path = NormalizePath(path)

	obj := g.client.Bucket(g.bucket).Object(path)

	// Generate signed URL
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiration),
	}

	url, err := obj.SignedURL(opts)
	if err != nil {
		return "", &StorageError{Op: "temporary_url", Path: path, Err: err}
	}

	return url, nil
}

// Path returns the full path
func (g *GCSStorage) Path(path string) string {
	return NormalizePath(path)
}

// SetVisibility sets the visibility of a file
func (g *GCSStorage) SetVisibility(path string, visibility string) error {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	var acl []storage.ACLRule
	switch visibility {
	case "public":
		acl = []storage.ACLRule{
			{Entity: storage.AllUsers, Role: storage.RoleReader},
		}
	case "private":
		// Remove public access
		acl = []storage.ACLRule{}
	default:
		return &StorageError{Op: "set_visibility", Path: path, Err: fmt.Errorf("invalid visibility: %s", visibility)}
	}

	// Update ACL
	for _, rule := range acl {
		if err := obj.ACL().Set(ctx, rule.Entity, rule.Role); err != nil {
			return &StorageError{Op: "set_visibility", Path: path, Err: err}
		}
	}

	return nil
}

// GetVisibility gets the visibility of a file
func (g *GCSStorage) GetVisibility(path string) (string, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	obj := g.client.Bucket(g.bucket).Object(path)

	acls, err := obj.ACL().List(ctx)
	if err != nil {
		return "", &StorageError{Op: "get_visibility", Path: path, Err: err}
	}

	// Check if AllUsers has read access
	for _, acl := range acls {
		if acl.Entity == storage.AllUsers && acl.Role == storage.RoleReader {
			return "public", nil
		}
	}

	return "private", nil
}

// Close closes the GCS client
func (g *GCSStorage) Close() error {
	return g.client.Close()
}
