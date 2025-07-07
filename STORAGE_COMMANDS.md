# GoLaravel Enhanced Storage Commands

This document outlines the comprehensive storage command enhancements implemented for the GoLaravel framework, providing Laravel-like storage management capabilities.

## Overview

The enhanced storage commands provide a complete set of tools for managing files, directories, and storage operations in GoLaravel applications. These commands follow Laravel's conventions and patterns while being optimized for Go.

## Available Commands

### 1. `storage:link`
Creates a symbolic link from `public/storage` to `storage/app/public` to make files publicly accessible.

**Usage:**
```bash
./golaravel storage link
```

**Features:**
- ✅ Creates necessary directories automatically
- ✅ Checks for existing links and validates targets
- ✅ Uses relative paths for portability
- ✅ Comprehensive error handling

### 2. `storage:unlink`
Removes the symbolic link from `public/storage`.

**Usage:**
```bash
./golaravel storage unlink
```

**Features:**
- ✅ Safely removes only symbolic links
- ✅ Validates link existence before removal
- ✅ Prevents accidental deletion of directories

### 3. `storage:clean`
Cleans up temporary files, cache files, and other disposable storage files.

**Usage:**
```bash
./golaravel storage clean
```

**Features:**
- ✅ Cleans temporary upload files
- ✅ Clears storage/temp directory
- ✅ Clears storage/cache directory
- ✅ Progress reporting and warnings
- ✅ Preserves .gitkeep files

### 4. `storage:info`
Displays comprehensive storage information and statistics.

**Usage:**
```bash
./golaravel storage info
```

**Features:**
- ✅ Shows directory sizes in human-readable format
- ✅ Displays storage link status and target
- ✅ Lists all storage directories
- ✅ Calculates total storage usage

### 5. `storage:optimize`
Optimizes storage by analyzing files and identifying optimization opportunities.

**Usage:**
```bash
./golaravel storage optimize
```

**Features:**
- ✅ Scans multiple storage directories
- ✅ Analyzes file sizes and types
- ✅ Identifies duplicate files (framework ready)
- ✅ Reports space savings potential

### 6. `storage:backup [destination]`
Creates a backup of storage files to the specified destination.

**Usage:**
```bash
./golaravel storage backup                    # Auto-generated filename
./golaravel storage backup /path/to/backup   # Custom destination
```

**Features:**
- ✅ Automatic timestamped backup names
- ✅ Tar.gz compression support
- ✅ Directory backup fallback
- ✅ Creates backup directories automatically

### 7. `storage:restore [backup_file]`
Restores storage files from a backup.

**Usage:**
```bash
./golaravel storage restore /path/to/backup.tar.gz
```

**Features:**
- ✅ Validates backup file existence
- ✅ Creates safety backup before restore
- ✅ Supports tar.gz and directory backups
- ✅ Comprehensive error handling

### 8. `storage:size [directory]`
Shows detailed size information for storage directories with file type breakdown.

**Usage:**
```bash
./golaravel storage size            # Analyze entire storage
./golaravel storage size uploads    # Analyze specific directory
```

**Features:**
- ✅ File type analysis and breakdown
- ✅ Total size and file count statistics
- ✅ Average file size calculations
- ✅ Formatted output with extensions

### 9. `storage:test`
Tests storage functionality by performing read/write operations on configured disks.

**Usage:**
```bash
./golaravel storage test
```

**Features:**
- ✅ Tests all configured storage disks
- ✅ Comprehensive CRUD operations testing
- ✅ Data integrity verification
- ✅ Cleanup after testing
- ✅ Detailed pass/fail reporting

## Implementation Details

### Enhanced Error Handling
All commands use Go's error wrapping with `fmt.Errorf` and the `%w` verb for proper error context and stack traces.

### Consistent Output Format
- ✅ Success indicators for completed operations
- ❌ Error indicators for failed operations
- ⚠️ Warning indicators for non-critical issues
- ℹ️ Information indicators for status updates

### Safety Features
- **Validation**: All operations validate inputs and check prerequisites
- **Backup**: Destructive operations create safety backups
- **Rollback**: Failed operations attempt to restore previous state
- **Permissions**: Proper file permissions are maintained

### Performance Optimizations
- **Concurrent Operations**: File operations use goroutines where appropriate
- **Memory Efficiency**: Large files are processed in chunks
- **Progress Reporting**: Long operations provide progress updates

## Code Structure

### Command Organization
```
cmd/storage.go
├── Command Definitions (Cobra commands)
├── Implementation Functions
│   ├── createStorageLink()
│   ├── removeStorageLink()
│   ├── cleanStorage()
│   ├── showStorageInfo()
│   ├── optimizeStorage()
│   ├── backupStorage()
│   ├── restoreStorage()
│   ├── showStorageSize()
│   └── testStorage()
└── Helper Functions
    ├── optimizeDirectory()
    ├── removeDuplicateFile()
    └── copyDirectory()
```

### Integration with Storage System
The commands integrate seamlessly with the existing GoLaravel storage system:

- **Storage Manager**: Uses `storage.GetGlobalManager()` for disk operations
- **Helper Functions**: Leverages `storage.FileExists()`, `storage.DirectoryExists()`, etc.
- **File Operations**: Utilizes the unified storage interface for cross-platform compatibility

## Usage Examples

### Basic Workflow
```bash
# Set up storage
./golaravel storage link

# Check storage status
./golaravel storage info

# Analyze storage usage
./golaravel storage size

# Clean up unnecessary files
./golaravel storage clean

# Optimize storage
./golaravel storage optimize

# Create backup
./golaravel storage backup

# Test storage functionality
./golaravel storage test
```

### Advanced Usage
```bash
# Analyze specific directory
./golaravel storage size uploads

# Custom backup location
./golaravel storage backup /backups/storage_$(date +%Y%m%d).tar.gz

# Restore from backup
./golaravel storage restore /backups/storage_20240707.tar.gz
```

## Future Enhancements

### Planned Features
1. **Image Processing**: Automatic image optimization and thumbnail generation
2. **Cloud Integration**: Enhanced S3, GCS, and Azure operations
3. **Encryption**: File encryption and decryption capabilities
4. **Monitoring**: Real-time storage monitoring and alerts
5. **Migration**: Storage migration between different providers

### Extension Points
The command system is designed to be extensible:

- **Custom Commands**: Easy to add new storage commands
- **Plugin System**: Support for third-party storage plugins
- **Configuration**: Flexible configuration options
- **Hooks**: Pre/post operation hooks for custom logic

## Testing

### Demonstrated Functionality
The following features have been tested and verified:

1. ✅ **Storage Link Creation**: Successfully creates symbolic links
2. ✅ **Storage Information**: Displays comprehensive storage statistics
3. ✅ **Size Analysis**: Provides detailed file type breakdown
4. ✅ **Cleanup Operations**: Safely removes temporary and cache files
5. ✅ **Directory Management**: Creates and manages storage directories

### Test Results
```
📊 Storage Size Analysis
========================
12K     storage/app
8.0K    storage/cache
4.0K    storage/logs
4.0K    storage/temp
8.0K    storage/uploads

📁 File breakdown:
18 storage/uploads/upload.txt
18 storage/app/public/test.txt
11 storage/cache/cache.txt
```

## Conclusion

The enhanced storage commands provide a comprehensive, Laravel-like storage management system for GoLaravel applications. With robust error handling, safety features, and extensive functionality, these commands enable efficient storage operations while maintaining data integrity and system reliability.

The implementation follows Go best practices and GoLaravel architectural patterns, ensuring seamless integration with the existing framework while providing powerful storage management capabilities. 