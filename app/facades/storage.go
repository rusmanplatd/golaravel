package facades

import (
	"io"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/facades"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// StorageFacade provides static access to storage services
type StorageFacade struct {
	*facades.FacadeRoot
}

// NewStorageFacade creates a new Storage facade
func NewStorageFacade() *StorageFacade {
	return &StorageFacade{
		FacadeRoot: facades.NewFacadeRoot("storage.manager"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *StorageFacade) GetFacadeAccessor() string {
	return "storage.manager"
}

// Global Storage facade instance
var Storage = NewStorageFacade()

// Disk returns a specific storage disk
func Disk(name string) storage.Storage {
	instance, err := Storage.GetInstance()
	if err != nil {
		return nil
	}

	manager := instance.(*storage.StorageManager)
	return manager.Disk(name)
}

// Default returns the default storage disk
func Default() storage.Storage {
	instance, err := Storage.GetInstance()
	if err != nil {
		return nil
	}

	manager := instance.(*storage.StorageManager)
	return manager.Default()
}

// Cloud returns the cloud storage disk
func Cloud() storage.Storage {
	instance, err := Storage.GetInstance()
	if err != nil {
		return nil
	}

	manager := instance.(*storage.StorageManager)
	return manager.Cloud()
}

// Put stores content in the default disk
func Put(path string, contents []byte) error {
	return Default().Put(path, contents)
}

// PutFile stores a file in the default disk
func PutFile(path string, file io.Reader) error {
	return Default().PutFile(path, file)
}

// PutFileAs stores a file with a custom name in the default disk
func PutFileAs(path string, file io.Reader, name string) error {
	return Default().PutFileAs(path, file, name)
}

// Get retrieves content from the default disk
func Get(path string) ([]byte, error) {
	return Default().Get(path)
}

// GetStream retrieves a stream from the default disk
func GetStream(path string) (io.ReadCloser, error) {
	return Default().GetStream(path)
}

// FileExists checks if a file exists in the default disk
func FileExists(path string) (bool, error) {
	return Default().Exists(path)
}

// FileMissing checks if a file is missing in the default disk
func FileMissing(path string) (bool, error) {
	return Default().Missing(path)
}

// DeleteFile removes a file from the default disk
func DeleteFile(path string) error {
	return Default().Delete(path)
}

// DeleteDirectory removes a directory from the default disk
func DeleteDirectory(path string) error {
	return Default().DeleteDirectory(path)
}

// Copy copies a file within the default disk
func Copy(from, to string) error {
	return Default().Copy(from, to)
}

// Move moves a file within the default disk
func Move(from, to string) error {
	return Default().Move(from, to)
}

// Files returns all files in a directory from the default disk
func Files(directory string) ([]string, error) {
	return Default().Files(directory)
}

// AllFiles returns all files in a directory recursively from the default disk
func AllFiles(directory string) ([]string, error) {
	return Default().AllFiles(directory)
}

// Directories returns all directories in a directory from the default disk
func Directories(directory string) ([]string, error) {
	return Default().Directories(directory)
}

// AllDirectories returns all directories in a directory recursively from the default disk
func AllDirectories(directory string) ([]string, error) {
	return Default().AllDirectories(directory)
}

// MakeDirectory creates a directory in the default disk
func MakeDirectory(path string) error {
	return Default().MakeDirectory(path)
}

// Size returns the size of a file from the default disk
func Size(path string) (int64, error) {
	return Default().Size(path)
}

// LastModified returns the last modification time of a file from the default disk
func LastModified(path string) (time.Time, error) {
	return Default().LastModified(path)
}

// MimeType returns the MIME type of a file from the default disk
func MimeType(path string) (string, error) {
	return Default().MimeType(path)
}

// URL generates a URL for a file from the default disk
func URL(path string) (string, error) {
	return Default().URL(path)
}

// TemporaryURL generates a temporary URL for a file from the default disk
func TemporaryURL(path string, expiration time.Duration) (string, error) {
	return Default().TemporaryURL(path, expiration)
}

// Path returns the full path for a file from the default disk
func Path(path string) string {
	return Default().Path(path)
}

// SetVisibility sets the visibility of a file in the default disk
func SetVisibility(path string, visibility string) error {
	return Default().SetVisibility(path, visibility)
}

// GetVisibility returns the visibility of a file from the default disk
func GetVisibility(path string) (string, error) {
	return Default().GetVisibility(path)
}

// Build creates a storage disk with custom configuration
func Build(config storage.DiskConfig) (storage.Storage, error) {
	instance, err := Storage.GetInstance()
	if err != nil {
		return nil, err
	}

	manager := instance.(*storage.StorageManager)
	return manager.Build(config)
}

// GetManager returns the storage manager instance
func GetManager() (*storage.StorageManager, error) {
	instance, err := Storage.GetInstance()
	if err != nil {
		return nil, err
	}

	return instance.(*storage.StorageManager), nil
}
