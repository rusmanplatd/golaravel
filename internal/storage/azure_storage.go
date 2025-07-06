package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/Azure/azure-storage-blob-go/azblob"
)

// AzureStorage implements Azure Blob Storage
type AzureStorage struct {
	Adapter
	containerURL azblob.ContainerURL
	container    string
	accountName  string
	accountKey   string
	baseURL      string
}

// AzureConfig represents Azure Blob Storage configuration
type AzureConfig struct {
	AccountName string `json:"account_name"`
	AccountKey  string `json:"account_key"`
	Container   string `json:"container"`
	BaseURL     string `json:"base_url,omitempty"`
}

// NewAzureStorage creates a new Azure Blob Storage instance
func NewAzureStorage(config DiskConfig) (*AzureStorage, error) {
	azureConfig, ok := config.Options["azure"].(AzureConfig)
	if !ok {
		return nil, fmt.Errorf("invalid Azure configuration")
	}

	if azureConfig.AccountName == "" || azureConfig.AccountKey == "" {
		return nil, fmt.Errorf("Azure account name and key are required")
	}

	if azureConfig.Container == "" {
		azureConfig.Container = "default"
	}

	// Create credential
	credential, err := azblob.NewSharedKeyCredential(azureConfig.AccountName, azureConfig.AccountKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure credential: %w", err)
	}

	// Create pipeline
	pipeline := azblob.NewPipeline(credential, azblob.PipelineOptions{})

	// Create service URL
	serviceURL, err := url.Parse(fmt.Sprintf("https://%s.blob.core.windows.net", azureConfig.AccountName))
	if err != nil {
		return nil, fmt.Errorf("failed to parse service URL: %w", err)
	}

	// Create container URL
	containerURL := azblob.NewContainerURL(*serviceURL, pipeline)

	baseURL := azureConfig.BaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("https://%s.blob.core.windows.net/%s", azureConfig.AccountName, azureConfig.Container)
	}

	return &AzureStorage{
		Adapter:      *NewAdapter(config),
		containerURL: containerURL,
		container:    azureConfig.Container,
		accountName:  azureConfig.AccountName,
		accountKey:   azureConfig.AccountKey,
		baseURL:      baseURL,
	}, nil
}

// Put stores content in Azure Blob Storage
func (a *AzureStorage) Put(path string, contents []byte) error {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	_, err := azblob.UploadBufferToBlockBlob(ctx, contents, blobURL, azblob.UploadToBlockBlobOptions{
		BlockSize:   4 * 1024 * 1024, // 4MB
		Parallelism: 16,
	})

	if err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	a.DispatchEvent("file.stored", path, map[string]interface{}{
		"size": len(contents),
	})

	return nil
}

// PutFile stores a file in Azure Blob Storage
func (a *AzureStorage) PutFile(path string, file io.Reader) error {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	_, err := azblob.UploadStreamToBlockBlob(ctx, file, blobURL, azblob.UploadStreamToBlockBlobOptions{
		BufferSize: 4 * 1024 * 1024, // 4MB
		MaxBuffers: 3,
	})

	if err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	a.DispatchEvent("file.stored", path, map[string]interface{}{})

	return nil
}

// PutFileAs stores a file with a specific name in Azure Blob Storage
func (a *AzureStorage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := filepath.Join(path, name)
	return a.PutFile(fullPath, file)
}

// Get retrieves content from Azure Blob Storage
func (a *AzureStorage) Get(path string) ([]byte, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	response, err := blobURL.Download(ctx, 0, azblob.CountToEnd, azblob.BlobAccessConditions{}, false, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return nil, &StorageError{Op: "get", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}

	defer response.Body(azblob.RetryReaderOptions{}).Close()
	return io.ReadAll(response.Body(azblob.RetryReaderOptions{}))
}

// GetStream retrieves a stream from Azure Blob Storage
func (a *AzureStorage) GetStream(path string) (io.ReadCloser, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	response, err := blobURL.Download(ctx, 0, azblob.CountToEnd, azblob.BlobAccessConditions{}, false, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return nil, &StorageError{Op: "get_stream", Path: path, Err: fmt.Errorf("file not found")}
		}
		return nil, &StorageError{Op: "get_stream", Path: path, Err: err}
	}

	return response.Body(azblob.RetryReaderOptions{}), nil
}

// Exists checks if a file exists in Azure Blob Storage
func (a *AzureStorage) Exists(path string) (bool, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	_, err := blobURL.GetProperties(ctx, azblob.BlobAccessConditions{}, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return false, nil
		}
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	return true, nil
}

// Missing checks if a file is missing in Azure Blob Storage
func (a *AzureStorage) Missing(path string) (bool, error) {
	exists, err := a.Exists(path)
	return !exists, err
}

// Delete removes a file from Azure Blob Storage
func (a *AzureStorage) Delete(path string) error {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	_, err := blobURL.Delete(ctx, azblob.DeleteSnapshotsOptionInclude, azblob.BlobAccessConditions{})
	if err != nil && !IsNotFound(err) {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	a.DispatchEvent("file.deleted", path, map[string]interface{}{})

	return nil
}

// DeleteDirectory removes a directory from Azure Blob Storage
func (a *AzureStorage) DeleteDirectory(path string) error {
	path = NormalizePath(path)
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}

	ctx := context.Background()

	// List all blobs with the prefix
	listBlob, err := a.containerURL.ListBlobsFlatSegment(ctx, azblob.Marker{}, azblob.ListBlobsSegmentOptions{
		Prefix: path,
	})
	if err != nil {
		return &StorageError{Op: "delete_directory", Path: path, Err: err}
	}

	// Delete each blob
	for _, blobInfo := range listBlob.Segment.BlobItems {
		blobURL := a.containerURL.NewBlockBlobURL(blobInfo.Name)
		_, err := blobURL.Delete(ctx, azblob.DeleteSnapshotsOptionInclude, azblob.BlobAccessConditions{})
		if err != nil && !IsNotFound(err) {
			return &StorageError{Op: "delete_directory", Path: blobInfo.Name, Err: err}
		}
	}

	a.DispatchEvent("directory.deleted", path, map[string]interface{}{})

	return nil
}

// Copy copies a file within Azure Blob Storage
func (a *AzureStorage) Copy(from, to string) error {
	from = NormalizePath(from)
	to = NormalizePath(to)

	ctx := context.Background()
	sourceBlobURL := a.containerURL.NewBlockBlobURL(from)
	destBlobURL := a.containerURL.NewBlockBlobURL(to)

	sourceURL := sourceBlobURL.URL()
	_, err := destBlobURL.StartCopyFromURL(ctx, sourceURL, azblob.Metadata{}, azblob.ModifiedAccessConditions{}, azblob.BlobAccessConditions{}, azblob.DefaultAccessTier, azblob.BlobTagsMap{})
	if err != nil {
		return &StorageError{Op: "copy", Path: from, Err: err}
	}

	a.DispatchEvent("file.copied", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Move moves a file within Azure Blob Storage
func (a *AzureStorage) Move(from, to string) error {
	if err := a.Copy(from, to); err != nil {
		return err
	}

	if err := a.Delete(from); err != nil {
		return err
	}

	a.DispatchEvent("file.moved", to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Files lists files in a directory
func (a *AzureStorage) Files(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()

	listBlob, err := a.containerURL.ListBlobsFlatSegment(ctx, azblob.Marker{}, azblob.ListBlobsSegmentOptions{
		Prefix: directory,
	})
	if err != nil {
		return nil, &StorageError{Op: "files", Path: directory, Err: err}
	}

	var files []string
	for _, blobInfo := range listBlob.Segment.BlobItems {
		// Only include files directly in this directory (not subdirectories)
		relativePath := strings.TrimPrefix(blobInfo.Name, directory)
		if !strings.Contains(relativePath, "/") && relativePath != "" {
			files = append(files, blobInfo.Name)
		}
	}

	return files, nil
}

// AllFiles lists all files recursively in a directory
func (a *AzureStorage) AllFiles(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()

	listBlob, err := a.containerURL.ListBlobsFlatSegment(ctx, azblob.Marker{}, azblob.ListBlobsSegmentOptions{
		Prefix: directory,
	})
	if err != nil {
		return nil, &StorageError{Op: "all_files", Path: directory, Err: err}
	}

	var files []string
	for _, blobInfo := range listBlob.Segment.BlobItems {
		files = append(files, blobInfo.Name)
	}

	return files, nil
}

// Directories lists directories in a path
func (a *AzureStorage) Directories(directory string) ([]string, error) {
	directory = NormalizePath(directory)
	if directory != "" && !strings.HasSuffix(directory, "/") {
		directory += "/"
	}

	ctx := context.Background()

	listBlob, err := a.containerURL.ListBlobsHierarchySegment(ctx, azblob.Marker{}, "/", azblob.ListBlobsSegmentOptions{
		Prefix: directory,
	})
	if err != nil {
		return nil, &StorageError{Op: "directories", Path: directory, Err: err}
	}

	var directories []string
	for _, prefix := range listBlob.Segment.BlobPrefixes {
		// Remove trailing slash and directory prefix
		dirName := strings.TrimSuffix(prefix.Name, "/")
		dirName = strings.TrimPrefix(dirName, directory)
		if dirName != "" {
			directories = append(directories, dirName)
		}
	}

	return directories, nil
}

// AllDirectories lists all directories recursively in a path
func (a *AzureStorage) AllDirectories(directory string) ([]string, error) {
	// Azure Blob Storage doesn't have true directories, so we simulate this
	// by looking at blob prefixes
	allFiles, err := a.AllFiles(directory)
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

// MakeDirectory creates a directory (no-op for Azure Blob Storage)
func (a *AzureStorage) MakeDirectory(path string) error {
	// Azure Blob Storage doesn't have directories, they're implicit
	return nil
}

// Size returns the size of a file
func (a *AzureStorage) Size(path string) (int64, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	props, err := blobURL.GetProperties(ctx, azblob.BlobAccessConditions{}, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return 0, &StorageError{Op: "size", Path: path, Err: fmt.Errorf("file not found")}
		}
		return 0, &StorageError{Op: "size", Path: path, Err: err}
	}

	return props.ContentLength(), nil
}

// LastModified returns the last modified time of a file
func (a *AzureStorage) LastModified(path string) (time.Time, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	props, err := blobURL.GetProperties(ctx, azblob.BlobAccessConditions{}, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: fmt.Errorf("file not found")}
		}
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: err}
	}

	return props.LastModified(), nil
}

// MimeType returns the MIME type of a file
func (a *AzureStorage) MimeType(path string) (string, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	props, err := blobURL.GetProperties(ctx, azblob.BlobAccessConditions{}, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return "", &StorageError{Op: "mime_type", Path: path, Err: fmt.Errorf("file not found")}
		}
		return "", &StorageError{Op: "mime_type", Path: path, Err: err}
	}

	contentType := props.ContentType()
	if contentType == "" {
		// Guess from extension
		contentType = "application/octet-stream"
	}

	return contentType, nil
}

// URL returns the public URL of a file
func (a *AzureStorage) URL(path string) (string, error) {
	path = NormalizePath(path)
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(a.baseURL, "/"), path), nil
}

// TemporaryURL returns a temporary URL with expiration
func (a *AzureStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	path = NormalizePath(path)

	blobURL := a.containerURL.NewBlockBlobURL(path)

	// Create SAS token
	credential, err := azblob.NewSharedKeyCredential(a.accountName, a.accountKey)
	if err != nil {
		return "", &StorageError{Op: "temporary_url", Path: path, Err: fmt.Errorf("failed to create credential: %w", err)}
	}

	sasQueryParams, err := azblob.BlobSASSignatureValues{
		Protocol:      azblob.SASProtocolHTTPS,
		ExpiryTime:    time.Now().Add(expiration),
		Permissions:   azblob.BlobSASPermissions{Read: true}.String(),
		ContainerName: a.container,
		BlobName:      path,
	}.NewSASQueryParameters(credential)
	if err != nil {
		return "", &StorageError{Op: "temporary_url", Path: path, Err: err}
	}

	// Combine URL with SAS token
	blobURLStr := blobURL.URL()
	urlWithSAS := fmt.Sprintf("%s?%s", blobURLStr.String(), sasQueryParams.Encode())
	return urlWithSAS, nil
}

// Path returns the full path
func (a *AzureStorage) Path(path string) string {
	return NormalizePath(path)
}

// SetVisibility sets the visibility of a file
func (a *AzureStorage) SetVisibility(path string, visibility string) error {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	var accessTier azblob.AccessTierType
	switch visibility {
	case "public":
		accessTier = azblob.AccessTierHot
	case "private":
		accessTier = azblob.AccessTierCool
	default:
		accessTier = azblob.AccessTierHot
	}

	_, err := blobURL.SetTier(ctx, accessTier, azblob.LeaseAccessConditions{}, azblob.RehydratePriorityStandard)
	if err != nil {
		return &StorageError{Op: "set_visibility", Path: path, Err: err}
	}

	return nil
}

// GetVisibility gets the visibility of a file
func (a *AzureStorage) GetVisibility(path string) (string, error) {
	path = NormalizePath(path)

	ctx := context.Background()
	blobURL := a.containerURL.NewBlockBlobURL(path)

	props, err := blobURL.GetProperties(ctx, azblob.BlobAccessConditions{}, azblob.ClientProvidedKeyOptions{})
	if err != nil {
		if IsNotFound(err) {
			return "", &StorageError{Op: "get_visibility", Path: path, Err: fmt.Errorf("file not found")}
		}
		return "", &StorageError{Op: "get_visibility", Path: path, Err: err}
	}

	// Map access tier to visibility - AccessTier() returns a string now
	accessTier := props.AccessTier()
	switch accessTier {
	case string(azblob.AccessTierHot):
		return "public", nil
	case string(azblob.AccessTierCool), string(azblob.AccessTierArchive):
		return "private", nil
	default:
		return "public", nil
	}
}
