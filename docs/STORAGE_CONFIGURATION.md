# Storage Configuration Guide

This guide explains how to configure different storage drivers in the GoLaravel framework, with specific focus on S3-compatible storage services.

## Overview

The GoLaravel framework supports multiple storage drivers:
- **AWS S3** - Amazon Simple Storage Service
- **Cloudflare R2** - Cloudflare's S3-compatible object storage
- **MinIO** - Self-hosted S3-compatible object storage
- **Local** - Local filesystem storage
- **Azure Blob Storage** - Microsoft Azure storage
- **Google Cloud Storage** - Google Cloud Platform storage
- **FTP/SFTP** - File Transfer Protocol storage

## S3-Compatible Storage Configuration

### AWS S3 Configuration

#### Basic Configuration
```json
{
  "default": "s3",
  "disks": {
    "s3": {
      "driver": "s3",
      "options": {
        "bucket": "my-bucket",
        "region": "us-east-1",
        "access_key_id": "AKIAIOSFODNN7EXAMPLE",
        "secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
      }
    }
  }
}
```

#### Advanced S3 Configuration
```json
{
  "default": "s3",
  "disks": {
    "s3": {
      "driver": "s3",
      "visibility": "private",
      "url": "https://my-bucket.s3.amazonaws.com",
      "options": {
        "bucket": "my-bucket",
        "region": "us-west-2",
        "access_key_id": "AKIAIOSFODNN7EXAMPLE",
        "secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
        "provider": "s3",
        "base_url": "https://cdn.example.com"
      }
    }
  }
}
```

### Cloudflare R2 Configuration

#### Basic R2 Configuration
```json
{
  "default": "r2",
  "disks": {
    "r2": {
      "driver": "r2",
      "options": {
        "account_id": "your-account-id",
        "bucket": "my-r2-bucket",
        "access_key_id": "your-r2-access-key",
        "secret_access_key": "your-r2-secret-key"
      }
    }
  }
}
```

#### R2 with Custom Domain
```json
{
  "default": "r2",
  "disks": {
    "r2": {
      "driver": "r2",
      "url": "https://files.example.com",
      "options": {
        "account_id": "your-account-id",
        "bucket": "my-r2-bucket",
        "access_key_id": "your-r2-access-key",
        "secret_access_key": "your-r2-secret-key",
        "custom_domain": "files.example.com"
      }
    }
  }
}
```

### MinIO Configuration

#### Basic MinIO Configuration
```json
{
  "default": "minio",
  "disks": {
    "minio": {
      "driver": "minio",
      "options": {
        "endpoint": "localhost:9000",
        "bucket": "my-minio-bucket",
        "access_key_id": "minioadmin",
        "secret_access_key": "minioadmin",
        "use_ssl": false
      }
    }
  }
}
```

#### Production MinIO Configuration
```json
{
  "default": "minio",
  "disks": {
    "minio": {
      "driver": "minio",
      "options": {
        "endpoint": "minio.example.com:9000",
        "bucket": "production-bucket",
        "access_key_id": "your-access-key",
        "secret_access_key": "your-secret-key",
        "use_ssl": true,
        "region": "us-east-1",
        "custom_domain": "files.example.com"
      }
    }
  }
}
```

## Environment Variable Configuration

You can also configure storage using environment variables:

### AWS S3 Environment Variables
```bash
# AWS S3 Configuration
AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=my-bucket
AWS_URL=https://my-bucket.s3.amazonaws.com
```

### Cloudflare R2 Environment Variables
```bash
# Cloudflare R2 Configuration
R2_ACCOUNT_ID=your-account-id
R2_ACCESS_KEY_ID=your-r2-access-key
R2_SECRET_ACCESS_KEY=your-r2-secret-key
R2_BUCKET=my-r2-bucket
R2_URL=https://files.example.com
```

### MinIO Environment Variables
```bash
# MinIO Configuration
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY_ID=minioadmin
MINIO_SECRET_ACCESS_KEY=minioadmin
MINIO_BUCKET=my-minio-bucket
MINIO_USE_SSL=false
MINIO_REGION=us-east-1
```

## Go Code Examples

### Using S3 Storage
```go
package main

import (
    "github.com/rusman-plat-d/golaravel/internal/storage"
)

func main() {
    // Create S3 storage configuration
    config := storage.DiskConfig{
        Driver: "s3",
        Options: map[string]interface{}{
            "bucket":             "my-bucket",
            "region":             "us-east-1",
            "access_key_id":      "AKIAIOSFODNN7EXAMPLE",
            "secret_access_key":  "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
        },
    }

    // Create storage instance
    s3Storage, err := storage.NewS3Storage(config)
    if err != nil {
        panic(err)
    }

    // Upload a file
    err = s3Storage.Put("documents/example.txt", []byte("Hello, World!"))
    if err != nil {
        panic(err)
    }

    // Read a file
    content, err := s3Storage.Get("documents/example.txt")
    if err != nil {
        panic(err)
    }
    
    println(string(content))
}
```

### Using Cloudflare R2
```go
package main

import (
    "github.com/rusman-plat-d/golaravel/internal/storage"
)

func main() {
    // Create R2 storage using the helper function
    r2Storage, err := storage.NewR2StorageWithConfig(storage.R2Config{
        AccountID:       "your-account-id",
        AccessKeyID:     "your-r2-access-key",
        SecretAccessKey: "your-r2-secret-key",
        Bucket:          "my-r2-bucket",
        CustomDomain:    "files.example.com",
    })
    if err != nil {
        panic(err)
    }

    // Upload a file
    err = r2Storage.Put("images/photo.jpg", imageData)
    if err != nil {
        panic(err)
    }

    // Get public URL
    url, err := r2Storage.URL("images/photo.jpg")
    if err != nil {
        panic(err)
    }
    
    println("File URL:", url)
}
```

### Using MinIO
```go
package main

import (
    "github.com/rusman-plat-d/golaravel/internal/storage"
)

func main() {
    // Create MinIO storage using the helper function
    minioStorage, err := storage.NewMinIOStorageWithConfig(storage.MinIOConfig{
        Endpoint:        "localhost:9000",
        AccessKeyID:     "minioadmin",
        SecretAccessKey: "minioadmin",
        Bucket:          "my-minio-bucket",
        UseSSL:          false,
    })
    if err != nil {
        panic(err)
    }

    // Upload a file
    err = minioStorage.Put("uploads/document.pdf", documentData)
    if err != nil {
        panic(err)
    }

    // Check if file exists
    exists, err := minioStorage.Exists("uploads/document.pdf")
    if err != nil {
        panic(err)
    }
    
    if exists {
        println("File exists!")
    }
}
```

## Storage Manager Usage

### Multiple Storage Disks
```go
package main

import (
    "github.com/rusman-plat-d/golaravel/internal/storage"
)

func main() {
    // Create storage manager with multiple disks
    config := &storage.Config{
        Default: "s3",
        Disks: map[string]storage.DiskConfig{
            "s3": {
                Driver: "s3",
                Options: map[string]interface{}{
                    "bucket":             "my-s3-bucket",
                    "region":             "us-east-1",
                    "access_key_id":      "AKIAIOSFODNN7EXAMPLE",
                    "secret_access_key":  "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
                },
            },
            "r2": {
                Driver: "r2",
                Options: map[string]interface{}{
                    "account_id":         "your-account-id",
                    "bucket":             "my-r2-bucket",
                    "access_key_id":      "your-r2-access-key",
                    "secret_access_key":  "your-r2-secret-key",
                },
            },
            "minio": {
                Driver: "minio",
                Options: map[string]interface{}{
                    "endpoint":           "localhost:9000",
                    "bucket":             "my-minio-bucket",
                    "access_key_id":      "minioadmin",
                    "secret_access_key":  "minioadmin",
                    "use_ssl":            false,
                },
            },
        },
    }

    manager, err := storage.NewStorageManager(config)
    if err != nil {
        panic(err)
    }

    // Use default disk (S3)
    err = manager.Default().Put("file.txt", []byte("content"))
    if err != nil {
        panic(err)
    }

    // Use specific disk (R2)
    err = manager.Disk("r2").Put("backup.txt", []byte("backup content"))
    if err != nil {
        panic(err)
    }

    // Use any cloud disk
    err = manager.Cloud().Put("cloud-file.txt", []byte("cloud content"))
    if err != nil {
        panic(err)
    }
}
```

## Best Practices

### Security
1. **Never commit credentials to version control**
2. **Use environment variables or secure credential management**
3. **Implement proper IAM policies for S3/R2 access**
4. **Use HTTPS for all production endpoints**
5. **Regularly rotate access keys**

### Performance
1. **Use appropriate regions close to your users**
2. **Implement caching for frequently accessed files**
3. **Use CDN for public assets**
4. **Consider multipart uploads for large files**

### Error Handling
```go
// Proper error handling example
func handleStorageOperation(storage storage.Storage, path string, content []byte) error {
    if err := storage.Put(path, content); err != nil {
        if storage.IsNotFound(err) {
            // Handle not found error
            return fmt.Errorf("file not found: %w", err)
        }
        if storage.IsPermissionDenied(err) {
            // Handle permission error
            return fmt.Errorf("permission denied: %w", err)
        }
        // Handle other errors
        return fmt.Errorf("storage operation failed: %w", err)
    }
    return nil
}
```

### Configuration Validation
```go
// Validate storage configuration
func validateStorageConfig(config storage.DiskConfig) error {
    switch config.Driver {
    case "s3":
        if bucket, ok := config.Options["bucket"].(string); !ok || bucket == "" {
            return fmt.Errorf("S3 bucket is required")
        }
    case "r2":
        if accountID, ok := config.Options["account_id"].(string); !ok || accountID == "" {
            return fmt.Errorf("R2 account_id is required")
        }
    case "minio":
        if endpoint, ok := config.Options["endpoint"].(string); !ok || endpoint == "" {
            return fmt.Errorf("MinIO endpoint is required")
        }
    }
    return nil
}
```

## Troubleshooting

### Common Issues

#### S3 Access Denied
```
Error: AccessDenied: Access Denied
```
**Solution**: Check IAM permissions and ensure the access key has the required permissions.

#### R2 Invalid Account ID
```
Error: Cloudflare R2 account_id is required
```
**Solution**: Ensure the account_id is correctly set in the configuration.

#### MinIO Connection Refused
```
Error: connection refused
```
**Solution**: Verify the MinIO endpoint is correct and the service is running.

### Debug Mode
Enable debug logging to troubleshoot storage issues:
```go
// Enable debug logging
storage.SetDebugMode(true)
```

## Migration Guide

### From Laravel to GoLaravel
If you're migrating from Laravel's filesystem configuration:

#### Laravel Config
```php
// config/filesystems.php
'disks' => [
    's3' => [
        'driver' => 's3',
        'key' => env('AWS_ACCESS_KEY_ID'),
        'secret' => env('AWS_SECRET_ACCESS_KEY'),
        'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
        'bucket' => env('AWS_BUCKET'),
    ],
],
```

#### GoLaravel Equivalent
```json
{
  "disks": {
    "s3": {
      "driver": "s3",
      "options": {
        "access_key_id": "AWS_ACCESS_KEY_ID",
        "secret_access_key": "AWS_SECRET_ACCESS_KEY",
        "region": "us-east-1",
        "bucket": "AWS_BUCKET"
      }
    }
  }
}
```

## Support and Resources

- [AWS S3 Documentation](https://docs.aws.amazon.com/s3/)
- [Cloudflare R2 Documentation](https://developers.cloudflare.com/r2/)
- [MinIO Documentation](https://docs.min.io/)
- [GoLaravel Storage Package](https://github.com/rusman-plat-d/golaravel/tree/main/internal/storage)

For additional help, please refer to the main GoLaravel documentation or create an issue on the GitHub repository. 