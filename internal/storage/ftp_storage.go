package storage

import (
	"fmt"
	"io"
	"time"
)

// FTPStorage implements Storage interface for FTP
type FTPStorage struct {
	*Adapter
	host     string
	username string
	password string
	port     int
}

// NewFTPStorage creates a new FTP storage instance
func NewFTPStorage(config DiskConfig) (*FTPStorage, error) {
	host, ok := config.Options["host"].(string)
	if !ok {
		return nil, fmt.Errorf("FTP host is required")
	}

	username, _ := config.Options["username"].(string)
	password, _ := config.Options["password"].(string)
	port, ok := config.Options["port"].(int)
	if !ok {
		port = 21
	}

	return &FTPStorage{
		Adapter:  NewAdapter(config),
		host:     host,
		username: username,
		password: password,
		port:     port,
	}, nil
}

// Put stores content at the given path
func (ftp *FTPStorage) Put(path string, contents []byte) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// PutFile stores a file from a reader
func (ftp *FTPStorage) PutFile(path string, file io.Reader) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// PutFileAs stores a file with a custom name
func (ftp *FTPStorage) PutFileAs(path string, file io.Reader, name string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// Get retrieves content from the given path
func (ftp *FTPStorage) Get(path string) ([]byte, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// GetStream retrieves a stream from the given path
func (ftp *FTPStorage) GetStream(path string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// Exists checks if a file exists
func (ftp *FTPStorage) Exists(path string) (bool, error) {
	return false, fmt.Errorf("FTP storage not yet implemented")
}

// Missing checks if a file is missing
func (ftp *FTPStorage) Missing(path string) (bool, error) {
	exists, err := ftp.Exists(path)
	return !exists, err
}

// Delete removes a file
func (ftp *FTPStorage) Delete(path string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// DeleteDirectory removes a directory and all its contents
func (ftp *FTPStorage) DeleteDirectory(path string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// Copy copies a file from source to destination
func (ftp *FTPStorage) Copy(from, to string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// Move moves a file from source to destination
func (ftp *FTPStorage) Move(from, to string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// Files returns all files in a directory
func (ftp *FTPStorage) Files(directory string) ([]string, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// AllFiles returns all files in a directory recursively
func (ftp *FTPStorage) AllFiles(directory string) ([]string, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// Directories returns all directories in a directory
func (ftp *FTPStorage) Directories(directory string) ([]string, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// AllDirectories returns all directories in a directory recursively
func (ftp *FTPStorage) AllDirectories(directory string) ([]string, error) {
	return nil, fmt.Errorf("FTP storage not yet implemented")
}

// MakeDirectory creates a directory
func (ftp *FTPStorage) MakeDirectory(path string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// Size returns the size of a file
func (ftp *FTPStorage) Size(path string) (int64, error) {
	return 0, fmt.Errorf("FTP storage not yet implemented")
}

// LastModified returns the last modification time of a file
func (ftp *FTPStorage) LastModified(path string) (time.Time, error) {
	return time.Time{}, fmt.Errorf("FTP storage not yet implemented")
}

// MimeType returns the MIME type of a file
func (ftp *FTPStorage) MimeType(path string) (string, error) {
	return "", fmt.Errorf("FTP storage not yet implemented")
}

// URL returns the URL for a file
func (ftp *FTPStorage) URL(path string) (string, error) {
	return "", fmt.Errorf("FTP storage not yet implemented")
}

// TemporaryURL returns a temporary URL for a file
func (ftp *FTPStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	return "", fmt.Errorf("FTP storage not yet implemented")
}

// Path returns the full path for a file
func (ftp *FTPStorage) Path(path string) string {
	return fmt.Sprintf("ftp://%s:%d/%s", ftp.host, ftp.port, path)
}

// SetVisibility sets the visibility of a file
func (ftp *FTPStorage) SetVisibility(path string, visibility string) error {
	return fmt.Errorf("FTP storage not yet implemented")
}

// GetVisibility returns the visibility of a file
func (ftp *FTPStorage) GetVisibility(path string) (string, error) {
	return "", fmt.Errorf("FTP storage not yet implemented")
}
