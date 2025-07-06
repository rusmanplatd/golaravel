package storage

import (
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalStorage implements Storage interface for local filesystem
type LocalStorage struct {
	*Adapter
	root string
	url  string
}

// NewLocalStorage creates a new local storage instance
func NewLocalStorage(config DiskConfig) (*LocalStorage, error) {
	root := config.Root
	if root == "" {
		root = "storage/app"
	}

	// Ensure root directory exists
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &LocalStorage{
		Adapter: NewAdapter(config),
		root:    root,
		url:     config.URL,
	}, nil
}

// Put stores content at the given path
func (ls *LocalStorage) Put(path string, contents []byte) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	// Write file
	if err := os.WriteFile(fullPath, contents, 0644); err != nil {
		return &StorageError{Op: "put", Path: path, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventFileCreated, path, map[string]interface{}{
		"size": len(contents),
	})

	return nil
}

// PutFile stores a file from a reader
func (ls *LocalStorage) PutFile(path string, file io.Reader) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	// Create file
	dst, err := os.Create(fullPath)
	if err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}
	defer dst.Close()

	// Copy content
	size, err := io.Copy(dst, file)
	if err != nil {
		return &StorageError{Op: "put_file", Path: path, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventFileCreated, path, map[string]interface{}{
		"size": size,
	})

	return nil
}

// PutFileAs stores a file with a custom name
func (ls *LocalStorage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := filepath.Join(path, name)
	return ls.PutFile(fullPath, file)
}

// Get retrieves content from the given path
func (ls *LocalStorage) Get(path string) ([]byte, error) {
	if err := ValidatePath(path); err != nil {
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	content, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &StorageError{Op: "get", Path: path, Err: ErrNotFound}
		}
		return nil, &StorageError{Op: "get", Path: path, Err: err}
	}

	return content, nil
}

// GetStream retrieves a stream from the given path
func (ls *LocalStorage) GetStream(path string) (io.ReadCloser, error) {
	if err := ValidatePath(path); err != nil {
		return nil, &StorageError{Op: "get_stream", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	file, err := os.Open(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &StorageError{Op: "get_stream", Path: path, Err: ErrNotFound}
		}
		return nil, &StorageError{Op: "get_stream", Path: path, Err: err}
	}

	return file, nil
}

// Exists checks if a file exists
func (ls *LocalStorage) Exists(path string) (bool, error) {
	if err := ValidatePath(path); err != nil {
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	return true, nil
}

// Missing checks if a file is missing
func (ls *LocalStorage) Missing(path string) (bool, error) {
	exists, err := ls.Exists(path)
	return !exists, err
}

// Delete removes a file
func (ls *LocalStorage) Delete(path string) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	if err := os.Remove(fullPath); err != nil {
		if os.IsNotExist(err) {
			return &StorageError{Op: "delete", Path: path, Err: ErrNotFound}
		}
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventFileDeleted, path, nil)

	return nil
}

// DeleteDirectory removes a directory and all its contents
func (ls *LocalStorage) DeleteDirectory(path string) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "delete_directory", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	if err := os.RemoveAll(fullPath); err != nil {
		return &StorageError{Op: "delete_directory", Path: path, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventDirDeleted, path, nil)

	return nil
}

// Copy copies a file from source to destination
func (ls *LocalStorage) Copy(from, to string) error {
	if err := ValidatePath(from); err != nil {
		return &StorageError{Op: "copy", Path: from, Err: err}
	}
	if err := ValidatePath(to); err != nil {
		return &StorageError{Op: "copy", Path: to, Err: err}
	}

	content, err := ls.Get(from)
	if err != nil {
		return err
	}

	if err := ls.Put(to, content); err != nil {
		return err
	}

	// Dispatch event
	ls.DispatchEvent(EventFileCopied, to, map[string]interface{}{
		"source": from,
		"size":   len(content),
	})

	return nil
}

// Move moves a file from source to destination
func (ls *LocalStorage) Move(from, to string) error {
	if err := ValidatePath(from); err != nil {
		return &StorageError{Op: "move", Path: from, Err: err}
	}
	if err := ValidatePath(to); err != nil {
		return &StorageError{Op: "move", Path: to, Err: err}
	}

	fromPath := ls.fullPath(from)
	toPath := ls.fullPath(to)

	// Ensure destination directory exists
	if err := os.MkdirAll(filepath.Dir(toPath), 0755); err != nil {
		return &StorageError{Op: "move", Path: to, Err: err}
	}

	if err := os.Rename(fromPath, toPath); err != nil {
		return &StorageError{Op: "move", Path: from, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventFileMoved, to, map[string]interface{}{
		"source": from,
	})

	return nil
}

// Files returns all files in a directory
func (ls *LocalStorage) Files(directory string) ([]string, error) {
	if err := ValidatePath(directory); err != nil {
		return nil, &StorageError{Op: "files", Path: directory, Err: err}
	}

	fullPath := ls.fullPath(directory)

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, &StorageError{Op: "files", Path: directory, Err: err}
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, filepath.Join(directory, entry.Name()))
		}
	}

	return files, nil
}

// AllFiles returns all files in a directory recursively
func (ls *LocalStorage) AllFiles(directory string) ([]string, error) {
	if err := ValidatePath(directory); err != nil {
		return nil, &StorageError{Op: "all_files", Path: directory, Err: err}
	}

	fullPath := ls.fullPath(directory)

	var files []string
	err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			// Convert back to relative path
			relPath, err := filepath.Rel(ls.root, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}

		return nil
	})

	if err != nil {
		return nil, &StorageError{Op: "all_files", Path: directory, Err: err}
	}

	return files, nil
}

// Directories returns all directories in a directory
func (ls *LocalStorage) Directories(directory string) ([]string, error) {
	if err := ValidatePath(directory); err != nil {
		return nil, &StorageError{Op: "directories", Path: directory, Err: err}
	}

	fullPath := ls.fullPath(directory)

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, &StorageError{Op: "directories", Path: directory, Err: err}
	}

	var directories []string
	for _, entry := range entries {
		if entry.IsDir() {
			directories = append(directories, filepath.Join(directory, entry.Name()))
		}
	}

	return directories, nil
}

// AllDirectories returns all directories in a directory recursively
func (ls *LocalStorage) AllDirectories(directory string) ([]string, error) {
	if err := ValidatePath(directory); err != nil {
		return nil, &StorageError{Op: "all_directories", Path: directory, Err: err}
	}

	fullPath := ls.fullPath(directory)

	var directories []string
	err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && path != fullPath {
			// Convert back to relative path
			relPath, err := filepath.Rel(ls.root, path)
			if err != nil {
				return err
			}
			directories = append(directories, relPath)
		}

		return nil
	})

	if err != nil {
		return nil, &StorageError{Op: "all_directories", Path: directory, Err: err}
	}

	return directories, nil
}

// MakeDirectory creates a directory
func (ls *LocalStorage) MakeDirectory(path string) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "make_directory", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return &StorageError{Op: "make_directory", Path: path, Err: err}
	}

	// Dispatch event
	ls.DispatchEvent(EventDirCreated, path, nil)

	return nil
}

// Size returns the size of a file
func (ls *LocalStorage) Size(path string) (int64, error) {
	if err := ValidatePath(path); err != nil {
		return 0, &StorageError{Op: "size", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, &StorageError{Op: "size", Path: path, Err: ErrNotFound}
		}
		return 0, &StorageError{Op: "size", Path: path, Err: err}
	}

	return info.Size(), nil
}

// LastModified returns the last modification time of a file
func (ls *LocalStorage) LastModified(path string) (time.Time, error) {
	if err := ValidatePath(path); err != nil {
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: ErrNotFound}
		}
		return time.Time{}, &StorageError{Op: "last_modified", Path: path, Err: err}
	}

	return info.ModTime(), nil
}

// MimeType returns the MIME type of a file
func (ls *LocalStorage) MimeType(path string) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", &StorageError{Op: "mime_type", Path: path, Err: err}
	}

	// Get MIME type from file extension
	ext := filepath.Ext(path)
	mimeType := mime.TypeByExtension(ext)

	if mimeType == "" {
		// Try to detect from file content
		fullPath := ls.fullPath(path)
		file, err := os.Open(fullPath)
		if err != nil {
			if os.IsNotExist(err) {
				return "", &StorageError{Op: "mime_type", Path: path, Err: ErrNotFound}
			}
			return "", &StorageError{Op: "mime_type", Path: path, Err: err}
		}
		defer file.Close()

		// Read first 512 bytes to detect content type
		buffer := make([]byte, 512)
		n, err := file.Read(buffer)
		if err != nil && err != io.EOF {
			return "", &StorageError{Op: "mime_type", Path: path, Err: err}
		}

		mimeType = mime.TypeByExtension(filepath.Ext(path))
		if mimeType == "" {
			// Use a simple detection based on content
			content := string(buffer[:n])
			if strings.Contains(content, "<?xml") {
				mimeType = "application/xml"
			} else if strings.Contains(content, "{") || strings.Contains(content, "[") {
				mimeType = "application/json"
			} else {
				mimeType = "application/octet-stream"
			}
		}
	}

	return mimeType, nil
}

// URL returns the URL for a file
func (ls *LocalStorage) URL(path string) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", &StorageError{Op: "url", Path: path, Err: err}
	}

	if ls.url == "" {
		return "", &StorageError{Op: "url", Path: path, Err: ErrNotSupported}
	}

	return ls.url + "/" + path, nil
}

// TemporaryURL returns a temporary URL for a file
func (ls *LocalStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	// Local storage doesn't support temporary URLs
	return "", &StorageError{Op: "temporary_url", Path: path, Err: ErrNotSupported}
}

// Path returns the full path for a file
func (ls *LocalStorage) Path(path string) string {
	return ls.fullPath(path)
}

// SetVisibility sets the visibility of a file
func (ls *LocalStorage) SetVisibility(path string, visibility string) error {
	if err := ValidatePath(path); err != nil {
		return &StorageError{Op: "set_visibility", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	var mode os.FileMode
	switch visibility {
	case VisibilityPublic:
		mode = 0644
	case VisibilityPrivate:
		mode = 0600
	default:
		return &StorageError{Op: "set_visibility", Path: path, Err: fmt.Errorf("invalid visibility: %s", visibility)}
	}

	if err := os.Chmod(fullPath, mode); err != nil {
		if os.IsNotExist(err) {
			return &StorageError{Op: "set_visibility", Path: path, Err: ErrNotFound}
		}
		return &StorageError{Op: "set_visibility", Path: path, Err: err}
	}

	return nil
}

// GetVisibility returns the visibility of a file
func (ls *LocalStorage) GetVisibility(path string) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", &StorageError{Op: "get_visibility", Path: path, Err: err}
	}

	fullPath := ls.fullPath(path)

	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", &StorageError{Op: "get_visibility", Path: path, Err: ErrNotFound}
		}
		return "", &StorageError{Op: "get_visibility", Path: path, Err: err}
	}

	mode := info.Mode()
	if mode&0044 != 0 { // Check if readable by others
		return VisibilityPublic, nil
	}

	return VisibilityPrivate, nil
}

// fullPath returns the full filesystem path
func (ls *LocalStorage) fullPath(path string) string {
	return filepath.Join(ls.root, path)
}
