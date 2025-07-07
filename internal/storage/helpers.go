package storage

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Helper functions for Laravel-like filesystem operations

// GenerateFilename generates a unique filename with optional prefix and suffix
func GenerateFilename(originalName, prefix, suffix string) string {
	ext := filepath.Ext(originalName)
	name := strings.TrimSuffix(originalName, ext)

	// Generate timestamp-based unique identifier
	timestamp := time.Now().Format("20060102_150405")

	// Create filename
	filename := fmt.Sprintf("%s%s_%s%s%s", prefix, name, timestamp, suffix, ext)

	return filename
}

// GenerateHashedFilename generates a hashed filename for security
func GenerateHashedFilename(originalName string, hashType string) string {
	ext := filepath.Ext(originalName)

	var hash string
	switch hashType {
	case "md5":
		h := md5.Sum([]byte(originalName + time.Now().String()))
		hash = hex.EncodeToString(h[:])
	case "sha1":
		h := sha1.Sum([]byte(originalName + time.Now().String()))
		hash = hex.EncodeToString(h[:])
	case "sha256":
		h := sha256.Sum256([]byte(originalName + time.Now().String()))
		hash = hex.EncodeToString(h[:])
	default:
		h := md5.Sum([]byte(originalName + time.Now().String()))
		hash = hex.EncodeToString(h[:])
	}

	return hash + ext
}

// GetMimeType returns the MIME type of a file based on its extension
func GetMimeType(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)

	if mimeType == "" {
		return "application/octet-stream"
	}

	return mimeType
}

// IsImage checks if a file is an image based on its MIME type
func IsImage(filename string) bool {
	mimeType := GetMimeType(filename)
	return strings.HasPrefix(mimeType, "image/")
}

// IsVideo checks if a file is a video based on its MIME type
func IsVideo(filename string) bool {
	mimeType := GetMimeType(filename)
	return strings.HasPrefix(mimeType, "video/")
}

// IsAudio checks if a file is an audio file based on its MIME type
func IsAudio(filename string) bool {
	mimeType := GetMimeType(filename)
	return strings.HasPrefix(mimeType, "audio/")
}

// IsDocument checks if a file is a document based on its MIME type
func IsDocument(filename string) bool {
	mimeType := GetMimeType(filename)
	documentTypes := []string{
		"application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"text/plain",
		"text/csv",
		"application/rtf",
	}

	for _, docType := range documentTypes {
		if mimeType == docType {
			return true
		}
	}

	return false
}

// GetFileExtension returns the file extension without the dot
func GetFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	return strings.TrimPrefix(ext, ".")
}

// GetBaseName returns the filename without the extension
func GetBaseName(filename string) string {
	return strings.TrimSuffix(filename, filepath.Ext(filename))
}

// FormatFileSize formats a file size in bytes to human-readable format
func FormatFileSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.2f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// ParseFileSize parses a human-readable file size string to bytes
func ParseFileSize(sizeStr string) (int64, error) {
	sizeStr = strings.TrimSpace(strings.ToUpper(sizeStr))

	// Regular expression to match size with unit
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*([KMGT]?B?)$`)
	matches := re.FindStringSubmatch(sizeStr)

	if len(matches) != 3 {
		return 0, fmt.Errorf("invalid size format: %s", sizeStr)
	}

	var size float64
	if _, err := fmt.Sscanf(matches[1], "%f", &size); err != nil {
		return 0, fmt.Errorf("invalid size number: %s", matches[1])
	}

	unit := matches[2]
	switch unit {
	case "TB", "T":
		size *= 1024 * 1024 * 1024 * 1024
	case "GB", "G":
		size *= 1024 * 1024 * 1024
	case "MB", "M":
		size *= 1024 * 1024
	case "KB", "K":
		size *= 1024
	case "B", "":
		// Already in bytes
	default:
		return 0, fmt.Errorf("unknown size unit: %s", unit)
	}

	return int64(size), nil
}

// EnsureDirectoryExists ensures a directory exists, creating it if necessary
func EnsureDirectoryExists(path string) error {
	return os.MkdirAll(path, 0755)
}

// CopyFile copies a file from source to destination
func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// MoveFile moves a file from source to destination
func MoveFile(src, dst string) error {
	// Try to rename first (fastest for same filesystem)
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	// If rename fails, copy and delete
	if err := CopyFile(src, dst); err != nil {
		return err
	}

	return os.Remove(src)
}

// FileExists checks if a file exists and is not a directory
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// DirectoryExists checks if a directory exists
func DirectoryExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// GetFileHash calculates the hash of a file
func GetFileHash(filepath string, hashType string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	switch hashType {
	case "md5":
		hash := md5.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	case "sha1":
		hash := sha1.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	case "sha256":
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	default:
		return "", fmt.Errorf("unsupported hash type: %s", hashType)
	}
}

// CreateSymbolicLink creates a symbolic link from source to destination
func CreateSymbolicLink(src, dst string) error {
	// Remove existing link if it exists
	if _, err := os.Lstat(dst); err == nil {
		if err := os.Remove(dst); err != nil {
			return fmt.Errorf("failed to remove existing link: %w", err)
		}
	}

	// Create the symbolic link
	return os.Symlink(src, dst)
}

// IsSymbolicLink checks if a path is a symbolic link
func IsSymbolicLink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// ResolveSymbolicLink resolves a symbolic link to its target
func ResolveSymbolicLink(path string) (string, error) {
	return os.Readlink(path)
}

// GetDirectorySize calculates the total size of a directory recursively
func GetDirectorySize(path string) (int64, error) {
	var size int64

	err := filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			size += info.Size()
		}

		return nil
	})

	return size, err
}

// CleanPath cleans a file path by removing redundant elements
func CleanPath(path string) string {
	// Convert to forward slashes for consistency
	path = strings.ReplaceAll(path, "\\", "/")

	// Clean the path
	path = filepath.Clean(path)

	// Convert back to forward slashes
	path = strings.ReplaceAll(path, "\\", "/")

	return path
}

// JoinPaths joins multiple path elements into a single path
func JoinPaths(paths ...string) string {
	if len(paths) == 0 {
		return ""
	}

	result := paths[0]
	for i := 1; i < len(paths); i++ {
		result = filepath.Join(result, paths[i])
	}

	// Convert to forward slashes for consistency
	return strings.ReplaceAll(result, "\\", "/")
}

// SanitizeFilename sanitizes a filename by removing or replacing invalid characters
func SanitizeFilename(filename string) string {
	// Remove or replace invalid characters
	invalid := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}

	for _, char := range invalid {
		filename = strings.ReplaceAll(filename, char, "_")
	}

	// Remove leading/trailing spaces and dots
	filename = strings.Trim(filename, " .")

	// Ensure filename is not empty
	if filename == "" {
		filename = "unnamed"
	}

	return filename
}

// GetUniqueFilename generates a unique filename by appending a number if the file exists
func GetUniqueFilename(basePath, filename string) string {
	fullPath := filepath.Join(basePath, filename)

	if !FileExists(fullPath) {
		return filename
	}

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	counter := 1
	for {
		newFilename := fmt.Sprintf("%s_%d%s", name, counter, ext)
		newPath := filepath.Join(basePath, newFilename)

		if !FileExists(newPath) {
			return newFilename
		}

		counter++
	}
}

// TruncateFilename truncates a filename to a maximum length while preserving the extension
func TruncateFilename(filename string, maxLength int) string {
	if len(filename) <= maxLength {
		return filename
	}

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	// Reserve space for extension
	maxNameLength := maxLength - len(ext)
	if maxNameLength <= 0 {
		return ext
	}

	if len(name) > maxNameLength {
		name = name[:maxNameLength]
	}

	return name + ext
}

// GetDetailedFileInfo returns comprehensive file information
func GetDetailedFileInfo(path string) (*DetailedFileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	return &DetailedFileInfo{
		Path:         path,
		Name:         info.Name(),
		Size:         info.Size(),
		LastModified: info.ModTime(),
		MimeType:     GetMimeType(path),
		IsDir:        info.IsDir(),
		Mode:         info.Mode(),
	}, nil
}

// GetDetailedFileInfoFromReader returns file information from a reader
func GetDetailedFileInfoFromReader(reader io.Reader, filename string) (*DetailedFileInfo, error) {
	// Read content to get size
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	return &DetailedFileInfo{
		Path:         filename,
		Name:         filepath.Base(filename),
		Size:         int64(len(content)),
		LastModified: time.Now(),
		MimeType:     GetMimeType(filename),
		IsDir:        false,
		Mode:         0644,
	}, nil
}

// DetailedFileInfo represents comprehensive file information
type DetailedFileInfo struct {
	Path         string      `json:"path"`
	Name         string      `json:"name"`
	Size         int64       `json:"size"`
	LastModified time.Time   `json:"last_modified"`
	MimeType     string      `json:"mime_type"`
	IsDir        bool        `json:"is_dir"`
	Mode         os.FileMode `json:"mode"`
}

// HumanSize returns human-readable file size
func (fi *DetailedFileInfo) HumanSize() string {
	return FormatFileSize(fi.Size)
}

// IsImage checks if the file is an image
func (fi *DetailedFileInfo) IsImage() bool {
	return IsImage(fi.Name)
}

// IsVideo checks if the file is a video
func (fi *DetailedFileInfo) IsVideo() bool {
	return IsVideo(fi.Name)
}

// IsAudio checks if the file is an audio file
func (fi *DetailedFileInfo) IsAudio() bool {
	return IsAudio(fi.Name)
}

// IsDocument checks if the file is a document
func (fi *DetailedFileInfo) IsDocument() bool {
	return IsDocument(fi.Name)
}

// Extension returns the file extension
func (fi *DetailedFileInfo) Extension() string {
	return GetFileExtension(fi.Name)
}

// BaseName returns the filename without extension
func (fi *DetailedFileInfo) BaseName() string {
	return GetBaseName(fi.Name)
}

// Age returns the age of the file
func (fi *DetailedFileInfo) Age() time.Duration {
	return time.Since(fi.LastModified)
}

// GetFilesWithPattern returns files matching a pattern
func GetFilesWithPattern(directory, pattern string) ([]string, error) {
	var files []string

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			matched, err := filepath.Match(pattern, info.Name())
			if err != nil {
				return err
			}

			if matched {
				files = append(files, path)
			}
		}

		return nil
	})

	return files, err
}

// GetFilesByExtension returns files with specific extensions
func GetFilesByExtension(directory string, extensions ...string) ([]string, error) {
	var files []string

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			ext := strings.ToLower(GetFileExtension(info.Name()))
			for _, allowedExt := range extensions {
				if ext == strings.ToLower(allowedExt) {
					files = append(files, path)
					break
				}
			}
		}

		return nil
	})

	return files, err
}

// GetFilesByMimeType returns files with specific MIME types
func GetFilesByMimeType(directory string, mimeTypes ...string) ([]string, error) {
	var files []string

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			mimeType := GetMimeType(info.Name())
			for _, allowedType := range mimeTypes {
				if strings.EqualFold(mimeType, allowedType) {
					files = append(files, path)
					break
				}
			}
		}

		return nil
	})

	return files, err
}

// GetImageFiles returns all image files in a directory
func GetImageFiles(directory string) ([]string, error) {
	return GetFilesByMimeType(directory, "image/jpeg", "image/png", "image/gif", "image/webp", "image/svg+xml")
}

// GetVideoFiles returns all video files in a directory
func GetVideoFiles(directory string) ([]string, error) {
	return GetFilesByMimeType(directory, "video/mp4", "video/avi", "video/mov", "video/wmv", "video/webm")
}

// GetAudioFiles returns all audio files in a directory
func GetAudioFiles(directory string) ([]string, error) {
	return GetFilesByMimeType(directory, "audio/mpeg", "audio/wav", "audio/ogg", "audio/mp3")
}

// GetDocumentFiles returns all document files in a directory
func GetDocumentFiles(directory string) ([]string, error) {
	return GetFilesByMimeType(directory,
		"application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"text/plain",
		"text/csv",
	)
}

// GetOldestFile returns the oldest file in a directory
func GetOldestFile(directory string) (string, error) {
	var oldestFile string
	var oldestTime time.Time

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			if oldestFile == "" || info.ModTime().Before(oldestTime) {
				oldestFile = path
				oldestTime = info.ModTime()
			}
		}

		return nil
	})

	return oldestFile, err
}

// GetNewestFile returns the newest file in a directory
func GetNewestFile(directory string) (string, error) {
	var newestFile string
	var newestTime time.Time

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			if newestFile == "" || info.ModTime().After(newestTime) {
				newestFile = path
				newestTime = info.ModTime()
			}
		}

		return nil
	})

	return newestFile, err
}

// GetLargestFile returns the largest file in a directory
func GetLargestFile(directory string) (string, error) {
	var largestFile string
	var largestSize int64

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			if largestFile == "" || info.Size() > largestSize {
				largestFile = path
				largestSize = info.Size()
			}
		}

		return nil
	})

	return largestFile, err
}

// GetSmallestFile returns the smallest file in a directory
func GetSmallestFile(directory string) (string, error) {
	var smallestFile string
	var smallestSize int64

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			if smallestFile == "" || info.Size() < smallestSize {
				smallestFile = path
				smallestSize = info.Size()
			}
		}

		return nil
	})

	return smallestFile, err
}

// DeleteOldFiles deletes files older than the specified duration
func DeleteOldFiles(directory string, maxAge time.Duration) error {
	cutoff := time.Now().Add(-maxAge)

	return filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && info.ModTime().Before(cutoff) {
			return os.Remove(path)
		}

		return nil
	})
}

// DeleteEmptyDirectories removes empty directories recursively
func DeleteEmptyDirectories(directory string) error {
	return filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && path != directory {
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				return os.Remove(path)
			}
		}

		return nil
	})
}

// CountFiles counts the number of files in a directory
func CountFiles(directory string) (int, error) {
	count := 0

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			count++
		}

		return nil
	})

	return count, err
}

// CountDirectories counts the number of directories in a directory
func CountDirectories(directory string) (int, error) {
	count := 0

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && path != directory {
			count++
		}

		return nil
	})

	return count, err
}

// GetFileTree returns a tree structure of files and directories
func GetFileTree(directory string) (*FileTreeNode, error) {
	info, err := os.Stat(directory)
	if err != nil {
		return nil, err
	}

	node := &FileTreeNode{
		Name:  info.Name(),
		Path:  directory,
		IsDir: info.IsDir(),
		Size:  info.Size(),
	}

	if info.IsDir() {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			childPath := filepath.Join(directory, entry.Name())
			childNode, err := GetFileTree(childPath)
			if err != nil {
				continue // Skip files that can't be read
			}
			node.Children = append(node.Children, childNode)
		}
	}

	return node, nil
}

// FileTreeNode represents a node in the file tree
type FileTreeNode struct {
	Name     string          `json:"name"`
	Path     string          `json:"path"`
	IsDir    bool            `json:"is_dir"`
	Size     int64           `json:"size"`
	Children []*FileTreeNode `json:"children,omitempty"`
}

// TotalSize returns the total size of the node and all its children
func (n *FileTreeNode) TotalSize() int64 {
	total := n.Size
	for _, child := range n.Children {
		total += child.TotalSize()
	}
	return total
}

// FileCount returns the total number of files in the node and all its children
func (n *FileTreeNode) FileCount() int {
	count := 0
	if !n.IsDir {
		count = 1
	}
	for _, child := range n.Children {
		count += child.FileCount()
	}
	return count
}

// DirectoryCount returns the total number of directories in the node and all its children
func (n *FileTreeNode) DirectoryCount() int {
	count := 0
	if n.IsDir {
		count = 1
	}
	for _, child := range n.Children {
		count += child.DirectoryCount()
	}
	return count
}
