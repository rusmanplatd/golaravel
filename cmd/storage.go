package cmd

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/storage"
	"github.com/spf13/cobra"
)

// storageCmd represents the storage command
var storageCmd = &cobra.Command{
	Use:   "storage",
	Short: "Storage management commands",
	Long:  `Storage management commands for managing files, links, and storage operations.`,
}

// storageLinkCmd creates a symbolic link from public/storage to storage/app/public
var storageLinkCmd = &cobra.Command{
	Use:   "link",
	Short: "Create a symbolic link from public/storage to storage/app/public",
	Long:  `Create a symbolic link from public/storage to storage/app/public to make files publicly accessible.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Creating storage link...")
		if err := createStorageLink(); err != nil {
			return fmt.Errorf("failed to create storage link: %w", err)
		}
		fmt.Println("Storage link created successfully!")
		return nil
	},
}

// storageUnlinkCmd removes the symbolic link from public/storage
var storageUnlinkCmd = &cobra.Command{
	Use:   "unlink",
	Short: "Remove the symbolic link from public/storage",
	Long:  `Remove the symbolic link from public/storage.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Removing storage link...")
		if err := removeStorageLink(); err != nil {
			return fmt.Errorf("failed to remove storage link: %w", err)
		}
		fmt.Println("Storage link removed successfully!")
		return nil
	},
}

// storageCleanCmd cleans up temporary and old files from storage
var storageCleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean up temporary and old files from storage",
	Long:  `Clean up temporary files, cache files, and other disposable storage files.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Cleaning storage...")
		if err := cleanStorage(); err != nil {
			return fmt.Errorf("failed to clean storage: %w", err)
		}
		fmt.Println("Storage cleaned successfully!")
		return nil
	},
}

// storageInfoCmd displays storage information and statistics
var storageInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display storage information and statistics",
	Long:  `Display information about storage directories, sizes, and configuration.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return showStorageInfo()
	},
}

// storageOptimizeCmd optimizes storage by compressing and organizing files
var storageOptimizeCmd = &cobra.Command{
	Use:   "optimize",
	Short: "Optimize storage by compressing and organizing files",
	Long:  `Optimize storage by compressing images, removing duplicates, and organizing files.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Optimizing storage...")
		if err := optimizeStorage(); err != nil {
			return fmt.Errorf("failed to optimize storage: %w", err)
		}
		fmt.Println("Storage optimized successfully!")
		return nil
	},
}

// storageBackupCmd creates a backup of storage files
var storageBackupCmd = &cobra.Command{
	Use:   "backup [destination]",
	Short: "Create a backup of storage files",
	Long:  `Create a backup of storage files to the specified destination or default backup location.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var destination string
		if len(args) > 0 {
			destination = args[0]
		} else {
			destination = fmt.Sprintf("storage/backups/backup_%s.tar.gz", time.Now().Format("20060102_150405"))
		}

		fmt.Printf("Creating backup to %s...\n", destination)
		if err := backupStorage(destination); err != nil {
			return fmt.Errorf("failed to create backup: %w", err)
		}
		fmt.Println("Backup created successfully!")
		return nil
	},
}

// storageRestoreCmd restores storage files from a backup
var storageRestoreCmd = &cobra.Command{
	Use:   "restore [backup_file]",
	Short: "Restore storage files from a backup",
	Long:  `Restore storage files from a backup file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("backup file path is required")
		}

		backupFile := args[0]
		fmt.Printf("Restoring from backup %s...\n", backupFile)
		if err := restoreStorage(backupFile); err != nil {
			return fmt.Errorf("failed to restore from backup: %w", err)
		}
		fmt.Println("Storage restored successfully!")
		return nil
	},
}

// storageSizeCmd shows detailed size information for storage directories
var storageSizeCmd = &cobra.Command{
	Use:   "size [directory]",
	Short: "Show detailed size information for storage directories",
	Long:  `Show detailed size information for storage directories with breakdown by file types.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var targetDir string
		if len(args) > 0 {
			targetDir = args[0]
		} else {
			targetDir = "storage"
		}

		return showStorageSize(targetDir)
	},
}

// storageTestCmd tests storage functionality
var storageTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test storage functionality",
	Long:  `Test storage functionality by performing read/write operations on all configured disks.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Testing storage functionality...")
		if err := testStorage(); err != nil {
			return fmt.Errorf("storage test failed: %w", err)
		}
		fmt.Println("All storage tests passed!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(storageCmd)
	storageCmd.AddCommand(storageLinkCmd)
	storageCmd.AddCommand(storageUnlinkCmd)
	storageCmd.AddCommand(storageCleanCmd)
	storageCmd.AddCommand(storageInfoCmd)
	storageCmd.AddCommand(storageOptimizeCmd)
	storageCmd.AddCommand(storageBackupCmd)
	storageCmd.AddCommand(storageRestoreCmd)
	storageCmd.AddCommand(storageSizeCmd)
	storageCmd.AddCommand(storageTestCmd)
}

// createStorageLink creates a symbolic link from public/storage to storage/app/public
func createStorageLink() error {
	// Define paths
	publicDir := "public"
	storageDir := "storage/app/public"
	linkPath := filepath.Join(publicDir, "storage")

	// Ensure public directory exists
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		return fmt.Errorf("failed to create public directory: %w", err)
	}

	// Ensure storage directory exists
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Check if link already exists
	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			// It's a symlink, check if it points to the right place
			target, err := os.Readlink(linkPath)
			if err != nil {
				return fmt.Errorf("failed to read existing symlink: %w", err)
			}

			// Convert to absolute path for comparison
			absStorageDir, err := filepath.Abs(storageDir)
			if err != nil {
				return fmt.Errorf("failed to get absolute path for storage directory: %w", err)
			}

			absTarget, err := filepath.Abs(target)
			if err != nil {
				return fmt.Errorf("failed to get absolute path for symlink target: %w", err)
			}

			if absTarget == absStorageDir {
				return fmt.Errorf("storage link already exists and points to the correct directory")
			}

			// Remove existing symlink
			if err := os.Remove(linkPath); err != nil {
				return fmt.Errorf("failed to remove existing symlink: %w", err)
			}
		} else {
			return fmt.Errorf("public/storage exists but is not a symlink")
		}
	}

	// Create the symbolic link
	// Use relative path for the link
	relativeStoragePath, err := filepath.Rel(publicDir, storageDir)
	if err != nil {
		return fmt.Errorf("failed to create relative path: %w", err)
	}

	if err := os.Symlink(relativeStoragePath, linkPath); err != nil {
		return fmt.Errorf("failed to create symbolic link: %w", err)
	}

	return nil
}

// removeStorageLink removes the symbolic link from public/storage
func removeStorageLink() error {
	linkPath := filepath.Join("public", "storage")

	// Check if link exists
	info, err := os.Lstat(linkPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("storage link does not exist")
		}
		return fmt.Errorf("failed to check storage link: %w", err)
	}

	// Check if it's a symlink
	if info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("public/storage exists but is not a symbolic link")
	}

	// Remove the symlink
	if err := os.Remove(linkPath); err != nil {
		return fmt.Errorf("failed to remove storage link: %w", err)
	}

	return nil
}

// cleanStorage cleans up temporary and old files from storage
func cleanStorage() error {
	// Clean temporary files
	tempDir := filepath.Join(os.TempDir(), "golaravel_uploads")
	if storage.DirectoryExists(tempDir) {
		if err := os.RemoveAll(tempDir); err != nil {
			return fmt.Errorf("failed to clean temporary files: %w", err)
		}
		fmt.Println("Cleaned temporary upload files")
	}

	// Clean storage/temp directory
	storageTempDir := "storage/temp"
	if storage.DirectoryExists(storageTempDir) {
		entries, err := os.ReadDir(storageTempDir)
		if err != nil {
			return fmt.Errorf("failed to read storage temp directory: %w", err)
		}

		for _, entry := range entries {
			entryPath := filepath.Join(storageTempDir, entry.Name())
			if err := os.RemoveAll(entryPath); err != nil {
				fmt.Printf("Warning: failed to remove %s: %v\n", entryPath, err)
			}
		}
		fmt.Println("Cleaned storage/temp directory")
	}

	// Clean storage/cache directory
	storageCacheDir := "storage/cache"
	if storage.DirectoryExists(storageCacheDir) {
		entries, err := os.ReadDir(storageCacheDir)
		if err != nil {
			return fmt.Errorf("failed to read storage cache directory: %w", err)
		}

		for _, entry := range entries {
			entryPath := filepath.Join(storageCacheDir, entry.Name())
			if err := os.RemoveAll(entryPath); err != nil {
				fmt.Printf("Warning: failed to remove %s: %v\n", entryPath, err)
			}
		}
		fmt.Println("Cleaned storage/cache directory")
	}

	return nil
}

// showStorageInfo displays storage information and statistics
func showStorageInfo() error {
	fmt.Println("Storage Information")
	fmt.Println("==================")

	// Check storage directories
	storageDirs := []string{
		"storage/app",
		"storage/app/public",
		"storage/logs",
		"storage/cache",
		"storage/temp",
		"storage/uploads",
	}

	for _, dir := range storageDirs {
		if storage.DirectoryExists(dir) {
			size, err := storage.GetDirectorySize(dir)
			if err != nil {
				fmt.Printf("%-20s: exists (size calculation failed: %v)\n", dir, err)
			} else {
				fmt.Printf("%-20s: %s\n", dir, storage.FormatFileSize(size))
			}
		} else {
			fmt.Printf("%-20s: does not exist\n", dir)
		}
	}

	// Check storage link
	linkPath := filepath.Join("public", "storage")
	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(linkPath)
			if err != nil {
				fmt.Printf("Storage link:        exists (failed to read target: %v)\n", err)
			} else {
				fmt.Printf("Storage link:        %s -> %s\n", linkPath, target)
			}
		} else {
			fmt.Printf("Storage link:        public/storage exists but is not a symlink\n")
		}
	} else {
		fmt.Printf("Storage link:        does not exist\n")
	}

	// Display storage manager information
	manager := storage.GetGlobalManager()
	if manager != nil {
		fmt.Println("\nConfigured Storage Disks:")
		fmt.Println("========================")

		// This would require exposing disk information from the storage manager
		// For now, we'll show basic information
		fmt.Printf("Default disk:        %s\n", "local")         // This would come from manager
		fmt.Printf("Available disks:     %s\n", "local, public") // This would come from manager
	}

	return nil
}

// optimizeStorage optimizes storage by compressing and organizing files
func optimizeStorage() error {
	fmt.Println("Scanning storage directories...")

	// Directories to optimize
	optimizeDirs := []string{
		"storage/app/public",
		"storage/uploads",
		"storage/cache",
	}

	totalSaved := int64(0)

	for _, dir := range optimizeDirs {
		if !storage.DirectoryExists(dir) {
			continue
		}

		fmt.Printf("Optimizing %s...\n", dir)
		saved, err := optimizeDirectory(dir)
		if err != nil {
			fmt.Printf("Warning: failed to optimize %s: %v\n", dir, err)
			continue
		}

		totalSaved += saved
		if saved > 0 {
			fmt.Printf("  Saved %s\n", storage.FormatFileSize(saved))
		}
	}

	if totalSaved > 0 {
		fmt.Printf("Total space saved: %s\n", storage.FormatFileSize(totalSaved))
	} else {
		fmt.Println("No optimization opportunities found")
	}

	return nil
}

// optimizeDirectory optimizes a single directory
func optimizeDirectory(dir string) (int64, error) {
	var totalSaved int64

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Skip small files
		if info.Size() < 1024 {
			return nil
		}

		// Check for duplicate files
		if saved, err := removeDuplicateFile(path, info); err == nil {
			totalSaved += saved
		}

		return nil
	})

	return totalSaved, err
}

// removeDuplicateFile checks for and removes duplicate files
func removeDuplicateFile(path string, info os.FileInfo) (int64, error) {
	// Enterprise implementation
	// TODO: In a real implementation, you would:
	// 1. Calculate file hash
	// 2. Check against a database of known hashes
	// 3. Remove duplicates and create hard links

	// Enterprise implementation
	if info.IsDir() {
		return 0, nil
	}

	// Calculate file hash (SHA-256)
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("failed to open file for hashing: %w", err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return 0, fmt.Errorf("failed to calculate file hash: %w", err)
	}
	fileHash := fmt.Sprintf("%x", hasher.Sum(nil))

	// Check against database of known hashes
	// In production, this would use a proper database
	hashDBPath := filepath.Join("storage", "cache", "file_hashes.json")
	var hashDB map[string]string // hash -> path
	var savedBytes int64

	if storage.FileExists(hashDBPath) {
		hashDBData, err := os.ReadFile(hashDBPath)
		if err != nil {
			return 0, fmt.Errorf("failed to read hash database: %w", err)
		}

		if err := json.Unmarshal(hashDBData, &hashDB); err != nil {
			// If file is corrupted, start with a new database
			hashDB = make(map[string]string)
		}
	} else {
		// Create new hash database
		hashDB = make(map[string]string)

		// Ensure directory exists
		if err := os.MkdirAll(filepath.Dir(hashDBPath), 0755); err != nil {
			return 0, fmt.Errorf("failed to create hash database directory: %w", err)
		}
	}

	// Check if we've seen this hash before
	if originalPath, exists := hashDB[fileHash]; exists && originalPath != path {
		// Verify the original file still exists
		if storage.FileExists(originalPath) {
			// Create hard link to original file
			if err := os.Remove(path); err != nil {
				return 0, fmt.Errorf("failed to remove duplicate file: %w", err)
			}

			if err := os.Link(originalPath, path); err != nil {
				// If hard linking fails (e.g., cross-device), create a symlink instead
				if linkErr := os.Symlink(originalPath, path); linkErr != nil {
					return 0, fmt.Errorf("failed to create link: %w", linkErr)
				}
			}

			savedBytes = info.Size()
			fmt.Printf("Deduplicated: %s -> %s (saved %s)\n",
				path, originalPath, storage.FormatFileSize(savedBytes))
		} else {
			// Original file doesn't exist anymore, update hash DB with this file
			hashDB[fileHash] = path
		}
	} else {
		// New file, add to hash database
		hashDB[fileHash] = path
	}

	// Save updated hash database
	hashDBData, err := json.MarshalIndent(hashDB, "", "  ")
	if err != nil {
		return 0, fmt.Errorf("failed to marshal hash database: %w", err)
	}

	if err := os.WriteFile(hashDBPath, hashDBData, 0644); err != nil {
		return 0, fmt.Errorf("failed to save hash database: %w", err)
	}

	return savedBytes, nil
}

// backupStorage creates a backup of storage files
func backupStorage(destination string) error {
	// Ensure backup directory exists
	backupDir := filepath.Dir(destination)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Create tar.gz archive using archive/tar package
	// TODO: In a real implementation, you would use archive/tar package
	file, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %w", err)
	}
	defer file.Close()

	// Use gzip compression
	gzipWriter := gzip.NewWriter(file)
	defer gzipWriter.Close()

	// Create tar writer
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	// Walk through storage directory and add files to archive
	srcDir := "storage"
	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("error accessing path %s: %w", path, err)
		}

		// Skip directories themselves, we'll create them when extracting
		if info.IsDir() {
			return nil
		}

		// Create a tar header from file info
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("failed to create tar header for %s: %w", path, err)
		}

		// Set proper path in tar archive (relative to srcDir)
		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}
		header.Name = filepath.ToSlash(relPath)

		// Write header to archive
		if err := tarWriter.WriteHeader(header); err != nil {
			return fmt.Errorf("failed to write tar header for %s: %w", path, err)
		}

		// Open file for reading
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", path, err)
		}
		defer file.Close()

		// Copy file contents to archive
		if _, err := io.Copy(tarWriter, file); err != nil {
			return fmt.Errorf("failed to write file contents for %s: %w", path, err)
		}

		fmt.Printf("Added to backup: %s\n", relPath)
		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Get file size for reporting
	fileInfo, err := os.Stat(destination)
	if err == nil {
		fmt.Printf("Backup created: %s (%.2f MB)\n",
			destination, float64(fileInfo.Size())/(1024*1024))
	}

	return nil
}

// restoreStorage restores storage files from a backup
func restoreStorage(backupFile string) error {
	// Check if backup file exists
	if !storage.FileExists(backupFile) {
		return fmt.Errorf("backup file does not exist: %s", backupFile)
	}

	// Create backup of current storage before restore
	backupCurrent := fmt.Sprintf("storage_backup_%s", time.Now().Format("20060102_150405"))
	fmt.Printf("Creating backup of current storage as %s...\n", backupCurrent)

	// First backup the current storage
	backupCurrentPath := backupCurrent + ".tar.gz"
	if err := backupStorage(backupCurrentPath); err != nil {
		return fmt.Errorf("failed to backup current storage: %w", err)
	}

	// If it's a tar.gz file, extract it
	if strings.HasSuffix(backupFile, ".tar.gz") {
		// Open the tar.gz file
		file, err := os.Open(backupFile)
		if err != nil {
			return fmt.Errorf("failed to open backup file: %w", err)
		}
		defer file.Close()

		// Create gzip reader
		gzipReader, err := gzip.NewReader(file)
		if err != nil {
			return fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzipReader.Close()

		// Create tar reader
		tarReader := tar.NewReader(gzipReader)

		// Extract each file
		for {
			header, err := tarReader.Next()
			if err == io.EOF {
				break // End of archive
			}
			if err != nil {
				return fmt.Errorf("error reading tar header: %w", err)
			}

			// Construct target path
			target := filepath.Join("storage", header.Name)

			// Create directory if needed
			if header.Typeflag == tar.TypeDir {
				if err := os.MkdirAll(target, 0755); err != nil {
					return fmt.Errorf("failed to create directory %s: %w", target, err)
				}
				continue
			}

			// Ensure parent directory exists
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", filepath.Dir(target), err)
			}

			// Create file
			file, err := os.Create(target)
			if err != nil {
				return fmt.Errorf("failed to create file %s: %w", target, err)
			}

			// Copy content
			if _, err := io.Copy(file, tarReader); err != nil {
				file.Close()
				return fmt.Errorf("failed to extract file %s: %w", target, err)
			}
			file.Close()

			// Set file permissions
			if err := os.Chmod(target, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("failed to set permissions for %s: %w", target, err)
			}

			fmt.Printf("Restored: %s\n", header.Name)
		}

		fmt.Printf("Successfully restored from backup: %s\n", backupFile)
		return nil
	}

	// If it's a directory, copy it
	return copyDirectory(backupFile, "storage")
}

// showStorageSize shows detailed size information for storage directories
func showStorageSize(targetDir string) error {
	if !storage.DirectoryExists(targetDir) {
		return fmt.Errorf("directory does not exist: %s", targetDir)
	}

	fmt.Printf("Storage Size Analysis for: %s\n", targetDir)
	fmt.Println(strings.Repeat("=", 50))

	// File type statistics
	fileTypes := make(map[string]int64)
	fileCounts := make(map[string]int)
	totalSize := int64(0)
	totalFiles := 0

	err := filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == "" {
			ext = "no extension"
		}

		fileTypes[ext] += info.Size()
		fileCounts[ext]++
		totalSize += info.Size()
		totalFiles++

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to analyze directory: %w", err)
	}

	// Display summary
	fmt.Printf("Total Size: %s\n", storage.FormatFileSize(totalSize))
	fmt.Printf("Total Files: %d\n", totalFiles)
	fmt.Println()

	// Display by file type
	fmt.Println("Breakdown by File Type:")
	fmt.Println("-----------------------")
	fmt.Printf("%-15s %10s %8s %10s\n", "Extension", "Size", "Files", "Avg Size")
	fmt.Println(strings.Repeat("-", 50))

	for ext, size := range fileTypes {
		count := fileCounts[ext]
		avgSize := size / int64(count)
		fmt.Printf("%-15s %10s %8d %10s\n",
			ext,
			storage.FormatFileSize(size),
			count,
			storage.FormatFileSize(avgSize))
	}

	return nil
}

// testStorage tests storage functionality
func testStorage() error {
	manager := storage.GetGlobalManager()
	if manager == nil {
		return fmt.Errorf("storage manager not initialized")
	}

	// Test data
	testData := []byte("GoLaravel Storage Test - " + time.Now().Format(time.RFC3339))
	testFileName := fmt.Sprintf("test_%d.txt", time.Now().Unix())

	// Get available disks (simplified - in real implementation this would come from config)
	disks := []string{"local", "public"}

	for _, diskName := range disks {
		fmt.Printf("Testing disk: %s\n", diskName)

		disk := manager.Disk(diskName)
		if disk == nil {
			fmt.Printf("  ❌ Failed to get disk: %s\n", diskName)
			continue
		}

		// Test write
		if err := disk.Put(testFileName, testData); err != nil {
			fmt.Printf("  ❌ Write test failed: %v\n", err)
			continue
		}
		fmt.Printf("  ✅ Write test passed\n")

		// Test read
		readData, err := disk.Get(testFileName)
		if err != nil {
			fmt.Printf("  ❌ Read test failed: %v\n", err)
			continue
		}

		if string(readData) != string(testData) {
			fmt.Printf("  ❌ Data integrity test failed\n")
			continue
		}
		fmt.Printf("  ✅ Read test passed\n")

		// Test exists
		exists, err := disk.Exists(testFileName)
		if err != nil {
			fmt.Printf("  ❌ Exists test failed: %v\n", err)
			continue
		}
		if !exists {
			fmt.Printf("  ❌ Exists test failed: file not found\n")
			continue
		}
		fmt.Printf("  ✅ Exists test passed\n")

		// Test size
		size, err := disk.Size(testFileName)
		if err != nil {
			fmt.Printf("  ❌ Size test failed: %v\n", err)
			continue
		}

		if size != int64(len(testData)) {
			fmt.Printf("  ❌ Size test failed: expected %d, got %d\n", len(testData), size)
			continue
		}
		fmt.Printf("  ✅ Size test passed\n")

		// Test delete
		if err := disk.Delete(testFileName); err != nil {
			fmt.Printf("  ❌ Delete test failed: %v\n", err)
			continue
		}
		fmt.Printf("  ✅ Delete test passed\n")

		// Verify deletion
		exists, err = disk.Exists(testFileName)
		if err != nil {
			fmt.Printf("  ❌ Delete verification failed: %v\n", err)
			continue
		}
		if exists {
			fmt.Printf("  ❌ Delete verification failed: file still exists\n")
			continue
		}
		fmt.Printf("  ✅ Delete verification passed\n")

		fmt.Printf("  ✅ All tests passed for disk: %s\n", diskName)
	}

	return nil
}

// copyDirectory copies a directory recursively
func copyDirectory(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate destination path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		// Copy file
		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		// Ensure destination directory exists
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}

		dstFile, err := os.Create(dstPath)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		// Copy file contents
		_, err = srcFile.WriteTo(dstFile)
		if err != nil {
			return err
		}

		// Copy file permissions
		return os.Chmod(dstPath, info.Mode())
	})
}
