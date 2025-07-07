package storage

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// FakeStorage implements Storage interface for testing purposes
type FakeStorage struct {
	*Adapter
	files       map[string][]byte
	directories map[string]bool
	metadata    map[string]FileMetadata
	mutex       sync.RWMutex
	shouldFail  map[string]bool // For simulating failures
}

// FileMetadata represents metadata for a fake file
type FileMetadata struct {
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	MimeType     string    `json:"mime_type"`
	Visibility   string    `json:"visibility"`
}

// NewFakeStorage creates a new fake storage instance
func NewFakeStorage() *FakeStorage {
	return &FakeStorage{
		Adapter:     NewAdapter(DiskConfig{Driver: "fake"}),
		files:       make(map[string][]byte),
		directories: make(map[string]bool),
		metadata:    make(map[string]FileMetadata),
		shouldFail:  make(map[string]bool),
	}
}

// Put stores content at the given path
func (fs *FakeStorage) Put(path string, contents []byte) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("put", path) {
		return &StorageError{Op: "put", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.files[path] = make([]byte, len(contents))
	copy(fs.files[path], contents)

	fs.metadata[path] = FileMetadata{
		Size:         int64(len(contents)),
		LastModified: time.Now(),
		MimeType:     GetMimeType(path),
		Visibility:   "private",
	}

	// Create parent directories
	fs.createParentDirectories(path)

	// Dispatch event
	fs.DispatchEvent(EventFileCreated, path, map[string]interface{}{
		"size": len(contents),
	})

	return nil
}

// PutFile stores a file from a reader
func (fs *FakeStorage) PutFile(path string, file io.Reader) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("put_file", path) {
		return &StorageError{Op: "put_file", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	contents, err := io.ReadAll(file)
	if err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	return fs.Put(path, contents)
}

// PutFileAs stores a file with a custom name
func (fs *FakeStorage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := JoinPaths(path, name)
	return fs.PutFile(fullPath, file)
}

// Get retrieves content from the given path
func (fs *FakeStorage) Get(path string) ([]byte, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("get", path) {
		return nil, &StorageError{Op: "get", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	contents, exists := fs.files[path]
	if !exists {
		return nil, &StorageError{Op: "get", Path: path, Err: ErrNotFound}
	}

	// Return a copy to prevent modification
	result := make([]byte, len(contents))
	copy(result, contents)

	return result, nil
}

// GetStream retrieves a stream from the given path
func (fs *FakeStorage) GetStream(path string) (io.ReadCloser, error) {
	contents, err := fs.Get(path)
	if err != nil {
		return nil, err
	}

	return io.NopCloser(strings.NewReader(string(contents))), nil
}

// Exists checks if a file exists
func (fs *FakeStorage) Exists(path string) (bool, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("exists", path) {
		return false, &StorageError{Op: "exists", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	_, exists := fs.files[path]
	return exists, nil
}

// Missing checks if a file is missing
func (fs *FakeStorage) Missing(path string) (bool, error) {
	exists, err := fs.Exists(path)
	return !exists, err
}

// Delete removes a file
func (fs *FakeStorage) Delete(path string) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("delete", path) {
		return &StorageError{Op: "delete", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	if _, exists := fs.files[path]; !exists {
		return &StorageError{Op: "delete", Path: path, Err: ErrNotFound}
	}

	delete(fs.files, path)
	delete(fs.metadata, path)

	// Dispatch event
	fs.DispatchEvent(EventFileDeleted, path, nil)

	return nil
}

// DeleteDirectory removes a directory and all its contents
func (fs *FakeStorage) DeleteDirectory(path string) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("delete_directory", path) {
		return &StorageError{Op: "delete_directory", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	// Remove all files in the directory
	prefix := path + "/"
	if path == "" {
		prefix = ""
	}

	for filePath := range fs.files {
		if strings.HasPrefix(filePath, prefix) || filePath == path {
			delete(fs.files, filePath)
			delete(fs.metadata, filePath)
		}
	}

	// Remove directory entries
	for dirPath := range fs.directories {
		if strings.HasPrefix(dirPath, prefix) || dirPath == path {
			delete(fs.directories, dirPath)
		}
	}

	// Dispatch event
	fs.DispatchEvent(EventDirDeleted, path, nil)

	return nil
}

// Copy copies a file from source to destination
func (fs *FakeStorage) Copy(from, to string) error {
	from = NormalizePath(from)
	to = NormalizePath(to)

	if fs.shouldFailOperation("copy", from) {
		return &StorageError{Op: "copy", Path: from, Err: fmt.Errorf("simulated failure")}
	}

	contents, err := fs.Get(from)
	if err != nil {
		return err
	}

	if err := fs.Put(to, contents); err != nil {
		return err
	}

	// Copy metadata
	fs.mutex.Lock()
	if meta, exists := fs.metadata[from]; exists {
		newMeta := meta
		newMeta.LastModified = time.Now()
		fs.metadata[to] = newMeta
	}
	fs.mutex.Unlock()

	// Dispatch event
	fs.DispatchEvent(EventFileCopied, to, map[string]interface{}{
		"source": from,
		"size":   len(contents),
	})

	return nil
}

// Move moves a file from source to destination
func (fs *FakeStorage) Move(from, to string) error {
	from = NormalizePath(from)
	to = NormalizePath(to)

	if fs.shouldFailOperation("move", from) {
		return &StorageError{Op: "move", Path: from, Err: fmt.Errorf("simulated failure")}
	}

	if err := fs.Copy(from, to); err != nil {
		return err
	}

	if err := fs.Delete(from); err != nil {
		return err
	}

	// Dispatch event
	fs.DispatchEvent(EventFileMoved, to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Files returns all files in a directory
func (fs *FakeStorage) Files(directory string) ([]string, error) {
	directory = NormalizePath(directory)

	if fs.shouldFailOperation("files", directory) {
		return nil, &StorageError{Op: "files", Path: directory, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	var files []string
	prefix := directory + "/"
	if directory == "" {
		prefix = ""
	}

	for filePath := range fs.files {
		if strings.HasPrefix(filePath, prefix) || (directory == "" && !strings.Contains(filePath, "/")) {
			relativePath := strings.TrimPrefix(filePath, prefix)
			if !strings.Contains(relativePath, "/") && relativePath != "" {
				files = append(files, filePath)
			}
		}
	}

	return files, nil
}

// AllFiles returns all files in a directory recursively
func (fs *FakeStorage) AllFiles(directory string) ([]string, error) {
	directory = NormalizePath(directory)

	if fs.shouldFailOperation("all_files", directory) {
		return nil, &StorageError{Op: "all_files", Path: directory, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	var files []string
	prefix := directory + "/"
	if directory == "" {
		prefix = ""
	}

	for filePath := range fs.files {
		if strings.HasPrefix(filePath, prefix) || directory == "" {
			files = append(files, filePath)
		}
	}

	return files, nil
}

// Directories returns all directories in a directory
func (fs *FakeStorage) Directories(directory string) ([]string, error) {
	directory = NormalizePath(directory)

	if fs.shouldFailOperation("directories", directory) {
		return nil, &StorageError{Op: "directories", Path: directory, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	var directories []string
	prefix := directory + "/"
	if directory == "" {
		prefix = ""
	}

	// Get directories from file paths
	dirSet := make(map[string]bool)
	for filePath := range fs.files {
		if strings.HasPrefix(filePath, prefix) || directory == "" {
			relativePath := strings.TrimPrefix(filePath, prefix)
			if slashIndex := strings.Index(relativePath, "/"); slashIndex > 0 {
				dirName := relativePath[:slashIndex]
				if directory == "" {
					dirSet[dirName] = true
				} else {
					dirSet[JoinPaths(directory, dirName)] = true
				}
			}
		}
	}

	// Add explicitly created directories
	for dirPath := range fs.directories {
		if strings.HasPrefix(dirPath, prefix) || directory == "" {
			relativePath := strings.TrimPrefix(dirPath, prefix)
			if !strings.Contains(relativePath, "/") && relativePath != "" {
				dirSet[dirPath] = true
			}
		}
	}

	for dir := range dirSet {
		directories = append(directories, dir)
	}

	return directories, nil
}

// AllDirectories returns all directories in a directory recursively
func (fs *FakeStorage) AllDirectories(directory string) ([]string, error) {
	directory = NormalizePath(directory)

	if fs.shouldFailOperation("all_directories", directory) {
		return nil, &StorageError{Op: "all_directories", Path: directory, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	var directories []string
	prefix := directory + "/"
	if directory == "" {
		prefix = ""
	}

	// Get all unique directory paths from files
	dirSet := make(map[string]bool)
	for filePath := range fs.files {
		if strings.HasPrefix(filePath, prefix) || directory == "" {
			dir := filePath
			for {
				dir = strings.TrimSuffix(dir, "/"+filepath.Base(dir))
				if dir == "" || dir == directory {
					break
				}
				dirSet[dir] = true
			}
		}
	}

	// Add explicitly created directories
	for dirPath := range fs.directories {
		if strings.HasPrefix(dirPath, prefix) || directory == "" {
			dirSet[dirPath] = true
		}
	}

	for dir := range dirSet {
		directories = append(directories, dir)
	}

	return directories, nil
}

// MakeDirectory creates a directory
func (fs *FakeStorage) MakeDirectory(path string) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("make_directory", path) {
		return &StorageError{Op: "make_directory", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.directories[path] = true

	// Create parent directories
	fs.createParentDirectories(path)

	// Dispatch event
	fs.DispatchEvent(EventDirCreated, path, nil)

	return nil
}

// Size returns the size of a file
func (fs *FakeStorage) Size(path string) (int64, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("size", path) {
		return 0, &StorageError{Op: "size", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	if meta, exists := fs.metadata[path]; exists {
		return meta.Size, nil
	}

	return 0, &StorageError{Op: "size", Path: path, Err: ErrNotFound}
}

// LastModified returns the last modification time of a file
func (fs *FakeStorage) LastModified(path string) (time.Time, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("last_modified", path) {
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	if meta, exists := fs.metadata[path]; exists {
		return meta.LastModified, nil
	}

	return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: ErrNotFound}
}

// MimeType returns the MIME type of a file
func (fs *FakeStorage) MimeType(path string) (string, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("mime_type", path) {
		return "", &StorageError{Op: "mime_type", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	if meta, exists := fs.metadata[path]; exists {
		return meta.MimeType, nil
	}

	return "", &StorageError{Op: "mime_type", Path: path, Err: ErrNotFound}
}

// URL returns the URL for a file
func (fs *FakeStorage) URL(path string) (string, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("url", path) {
		return "", &StorageError{Op: "url", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	exists, err := fs.Exists(path)
	if err != nil {
		return "", err
	}

	if !exists {
		return "", &StorageError{Op: "url", Path: path, Err: ErrNotFound}
	}

	return fmt.Sprintf("http://fake-storage.test/%s", path), nil
}

// TemporaryURL returns a temporary URL for a file
func (fs *FakeStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("temporary_url", path) {
		return "", &StorageError{Op: "temporary_url", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	baseURL, err := fs.URL(path)
	if err != nil {
		return "", err
	}

	expires := time.Now().Add(expiration).Unix()
	return fmt.Sprintf("%s?expires=%d&signature=fake-signature", baseURL, expires), nil
}

// Path returns the full path for a file
func (fs *FakeStorage) Path(path string) string {
	return NormalizePath(path)
}

// SetVisibility sets the visibility of a file
func (fs *FakeStorage) SetVisibility(path string, visibility string) error {
	path = NormalizePath(path)

	if fs.shouldFailOperation("set_visibility", path) {
		return &StorageError{Op: "set_visibility", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	if meta, exists := fs.metadata[path]; exists {
		meta.Visibility = visibility
		fs.metadata[path] = meta
		return nil
	}

	return &StorageError{Op: "set_visibility", Path: path, Err: ErrNotFound}
}

// GetVisibility returns the visibility of a file
func (fs *FakeStorage) GetVisibility(path string) (string, error) {
	path = NormalizePath(path)

	if fs.shouldFailOperation("get_visibility", path) {
		return "", &StorageError{Op: "get_visibility", Path: path, Err: fmt.Errorf("simulated failure")}
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	if meta, exists := fs.metadata[path]; exists {
		return meta.Visibility, nil
	}

	return "", &StorageError{Op: "get_visibility", Path: path, Err: ErrNotFound}
}

// Testing helper methods

// Reset clears all files and directories
func (fs *FakeStorage) Reset() {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.files = make(map[string][]byte)
	fs.directories = make(map[string]bool)
	fs.metadata = make(map[string]FileMetadata)
	fs.shouldFail = make(map[string]bool)
}

// GetAllFiles returns all stored files (for testing)
func (fs *FakeStorage) GetAllFiles() map[string][]byte {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	result := make(map[string][]byte)
	for path, content := range fs.files {
		result[path] = make([]byte, len(content))
		copy(result[path], content)
	}

	return result
}

// GetAllDirectories returns all stored directories (for testing)
func (fs *FakeStorage) GetAllDirectories() []string {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	var directories []string
	for dir := range fs.directories {
		directories = append(directories, dir)
	}

	return directories
}

// SimulateFailure makes the next operation of the given type fail
func (fs *FakeStorage) SimulateFailure(operation string, path ...string) {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	key := operation
	if len(path) > 0 {
		key = operation + ":" + path[0]
	}

	fs.shouldFail[key] = true
}

// ClearFailures clears all simulated failures
func (fs *FakeStorage) ClearFailures() {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.shouldFail = make(map[string]bool)
}

// Private helper methods

// createParentDirectories creates parent directories for a path
func (fs *FakeStorage) createParentDirectories(path string) {
	parts := strings.Split(path, "/")
	if len(parts) <= 1 {
		return
	}

	currentPath := ""
	for i := 0; i < len(parts)-1; i++ {
		if i == 0 {
			currentPath = parts[i]
		} else {
			currentPath = currentPath + "/" + parts[i]
		}

		if currentPath != "" {
			fs.directories[currentPath] = true
		}
	}
}

// shouldFailOperation checks if an operation should fail
func (fs *FakeStorage) shouldFailOperation(operation, path string) bool {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	// Check for specific path failure
	key := operation + ":" + path
	if fs.shouldFail[key] {
		delete(fs.shouldFail, key) // Remove after use
		return true
	}

	// Check for general operation failure
	if fs.shouldFail[operation] {
		delete(fs.shouldFail, operation) // Remove after use
		return true
	}

	return false
}

// FakeStorageAssertions provides assertion methods for testing
type FakeStorageAssertions struct {
	storage *FakeStorage
}

// NewFakeStorageAssertions creates a new assertions helper
func NewFakeStorageAssertions(storage *FakeStorage) *FakeStorageAssertions {
	return &FakeStorageAssertions{storage: storage}
}

// AssertFileExists asserts that a file exists
func (a *FakeStorageAssertions) AssertFileExists(path string) error {
	exists, err := a.storage.Exists(path)
	if err != nil {
		return fmt.Errorf("failed to check if file exists: %w", err)
	}

	if !exists {
		return fmt.Errorf("expected file %s to exist, but it doesn't", path)
	}

	return nil
}

// AssertFileNotExists asserts that a file does not exist
func (a *FakeStorageAssertions) AssertFileNotExists(path string) error {
	exists, err := a.storage.Exists(path)
	if err != nil {
		return fmt.Errorf("failed to check if file exists: %w", err)
	}

	if exists {
		return fmt.Errorf("expected file %s to not exist, but it does", path)
	}

	return nil
}

// AssertFileContent asserts that a file has specific content
func (a *FakeStorageAssertions) AssertFileContent(path string, expectedContent string) error {
	content, err := a.storage.Get(path)
	if err != nil {
		return fmt.Errorf("failed to get file content: %w", err)
	}

	if string(content) != expectedContent {
		return fmt.Errorf("expected file %s to contain %q, but got %q", path, expectedContent, string(content))
	}

	return nil
}

// AssertFileSize asserts that a file has a specific size
func (a *FakeStorageAssertions) AssertFileSize(path string, expectedSize int64) error {
	size, err := a.storage.Size(path)
	if err != nil {
		return fmt.Errorf("failed to get file size: %w", err)
	}

	if size != expectedSize {
		return fmt.Errorf("expected file %s to have size %d, but got %d", path, expectedSize, size)
	}

	return nil
}

// AssertDirectoryExists asserts that a directory exists
func (a *FakeStorageAssertions) AssertDirectoryExists(path string) error {
	directories := a.storage.GetAllDirectories()

	for _, dir := range directories {
		if dir == path {
			return nil
		}
	}

	return fmt.Errorf("expected directory %s to exist, but it doesn't", path)
}

// AssertFileCount asserts the total number of files
func (a *FakeStorageAssertions) AssertFileCount(expectedCount int) error {
	files := a.storage.GetAllFiles()
	actualCount := len(files)

	if actualCount != expectedCount {
		return fmt.Errorf("expected %d files, but got %d", expectedCount, actualCount)
	}

	return nil
}
