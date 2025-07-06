package storage

import (
	"fmt"
	"io"
	"time"
)

// SFTPStorage implements Storage interface for SFTP
type SFTPStorage struct {
	*Adapter
	host     string
	username string
	password string
	port     int
}

// NewSFTPStorage creates a new SFTP storage instance
func NewSFTPStorage(config DiskConfig) (*SFTPStorage, error) {
	host, ok := config.Options["host"].(string)
	if !ok {
		return nil, fmt.Errorf("SFTP host is required")
	}

	username, _ := config.Options["username"].(string)
	password, _ := config.Options["password"].(string)
	port, ok := config.Options["port"].(int)
	if !ok {
		port = 22
	}

	return &SFTPStorage{
		Adapter:  NewAdapter(config),
		host:     host,
		username: username,
		password: password,
		port:     port,
	}, nil
}

// Put stores content at the given path
func (sftp *SFTPStorage) Put(path string, contents []byte) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// PutFile stores a file from a reader
func (sftp *SFTPStorage) PutFile(path string, file io.Reader) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// PutFileAs stores a file with a custom name
func (sftp *SFTPStorage) PutFileAs(path string, file io.Reader, name string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// Get retrieves content from the given path
func (sftp *SFTPStorage) Get(path string) ([]byte, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// GetStream retrieves a stream from the given path
func (sftp *SFTPStorage) GetStream(path string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// Exists checks if a file exists
func (sftp *SFTPStorage) Exists(path string) (bool, error) {
	return false, fmt.Errorf("SFTP storage not yet implemented")
}

// Missing checks if a file is missing
func (sftp *SFTPStorage) Missing(path string) (bool, error) {
	exists, err := sftp.Exists(path)
	return !exists, err
}

// Delete removes a file
func (sftp *SFTPStorage) Delete(path string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// DeleteDirectory removes a directory and all its contents
func (sftp *SFTPStorage) DeleteDirectory(path string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// Copy copies a file from source to destination
func (sftp *SFTPStorage) Copy(from, to string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// Move moves a file from source to destination
func (sftp *SFTPStorage) Move(from, to string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// Files returns all files in a directory
func (sftp *SFTPStorage) Files(directory string) ([]string, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// AllFiles returns all files in a directory recursively
func (sftp *SFTPStorage) AllFiles(directory string) ([]string, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// Directories returns all directories in a directory
func (sftp *SFTPStorage) Directories(directory string) ([]string, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// AllDirectories returns all directories in a directory recursively
func (sftp *SFTPStorage) AllDirectories(directory string) ([]string, error) {
	return nil, fmt.Errorf("SFTP storage not yet implemented")
}

// MakeDirectory creates a directory
func (sftp *SFTPStorage) MakeDirectory(path string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// Size returns the size of a file
func (sftp *SFTPStorage) Size(path string) (int64, error) {
	return 0, fmt.Errorf("SFTP storage not yet implemented")
}

// LastModified returns the last modification time of a file
func (sftp *SFTPStorage) LastModified(path string) (time.Time, error) {
	return time.Time{}, fmt.Errorf("SFTP storage not yet implemented")
}

// MimeType returns the MIME type of a file
func (sftp *SFTPStorage) MimeType(path string) (string, error) {
	return "", fmt.Errorf("SFTP storage not yet implemented")
}

// URL returns the URL for a file
func (sftp *SFTPStorage) URL(path string) (string, error) {
	return "", fmt.Errorf("SFTP storage not yet implemented")
}

// TemporaryURL returns a temporary URL for a file
func (sftp *SFTPStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	return "", fmt.Errorf("SFTP storage not yet implemented")
}

// Path returns the full path for a file
func (sftp *SFTPStorage) Path(path string) string {
	return fmt.Sprintf("sftp://%s:%d/%s", sftp.host, sftp.port, path)
}

// SetVisibility sets the visibility of a file
func (sftp *SFTPStorage) SetVisibility(path string, visibility string) error {
	return fmt.Errorf("SFTP storage not yet implemented")
}

// GetVisibility returns the visibility of a file
func (sftp *SFTPStorage) GetVisibility(path string) (string, error) {
	return "", fmt.Errorf("SFTP storage not yet implemented")
}
