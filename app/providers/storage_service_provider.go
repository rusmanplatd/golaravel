package providers

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// StorageServiceProvider provides storage management services
type StorageServiceProvider struct{}

// NewStorageServiceProvider creates a new StorageServiceProvider instance
func NewStorageServiceProvider() *StorageServiceProvider {
	return &StorageServiceProvider{}
}

// Register registers storage services in the container
func (p *StorageServiceProvider) Register(app *framework.Application) error {
	// Register storage manager as singleton
	app.Singleton("storage.manager", func() interface{} {
		config := app.GetConfig()

		// Create storage configuration from app config
		storageConfig := &storage.Config{
			Default: config.Storage.Default,
			Disks: map[string]storage.DiskConfig{
				"local": {
					Driver: "local",
					Root:   "storage/app",
				},
				"public": {
					Driver: "local",
					Root:   "storage/app/public",
					URL:    "/storage",
				},
				"uploads": {
					Driver: "local",
					Root:   "storage/uploads",
					URL:    "/uploads",
				},
				"temp": {
					Driver: "local",
					Root:   "storage/temp",
				},
			},
		}

		// Add cloud storage configurations if available
		if config.Storage.S3.Bucket != "" {
			storageConfig.Disks["s3"] = storage.DiskConfig{
				Driver: "s3",
				Options: map[string]interface{}{
					"bucket":         config.Storage.S3.Bucket,
					"region":         config.Storage.S3.Region,
					"key":            config.Storage.S3.Key,
					"secret":         config.Storage.S3.Secret,
					"endpoint":       config.Storage.S3.Endpoint,
					"use_path_style": config.Storage.S3.UsePathStyle,
				},
			}
		}

		if config.Storage.GCS.Bucket != "" {
			storageConfig.Disks["gcs"] = storage.DiskConfig{
				Driver: "gcs",
				Options: map[string]interface{}{
					"gcs": storage.GCSConfig{
						ProjectID:       config.Storage.GCS.ProjectID,
						Bucket:          config.Storage.GCS.Bucket,
						KeyFilePath:     config.Storage.GCS.KeyFilePath,
						CredentialsJSON: config.Storage.GCS.CredentialsJSON,
						BaseURL:         config.Storage.GCS.BaseURL,
					},
				},
			}
		}

		if config.Storage.Azure.Container != "" {
			storageConfig.Disks["azure"] = storage.DiskConfig{
				Driver: "azure",
				Options: map[string]interface{}{
					"azure": storage.AzureConfig{
						AccountName: config.Storage.Azure.AccountName,
						AccountKey:  config.Storage.Azure.AccountKey,
						Container:   config.Storage.Azure.Container,
						BaseURL:     config.Storage.Azure.BaseURL,
					},
				},
			}
		}

		// Create storage manager
		manager, err := storage.NewStorageManager(storageConfig)
		if err != nil {
			app.GetLogger().Error("Failed to create storage manager: " + err.Error())
			// Return a manager with basic local storage
			manager, _ = storage.NewStorageManager(nil)
		}

		// Set global storage manager
		storage.SetGlobalManager(manager)

		return manager
	})

	// Register storage manager alias
	app.Bind("storage", func() interface{} {
		return app.MustMake("storage.manager")
	})

	return nil
}

// Boot boots the storage service provider
func (p *StorageServiceProvider) Boot(app *framework.Application) error {
	// Get storage manager from container
	manager := app.MustMake("storage.manager").(*storage.StorageManager)

	// Ensure storage directories exist
	if err := p.ensureStorageDirectories(); err != nil {
		app.GetLogger().Warn("Failed to create storage directories: " + err.Error())
	}

	// Register storage event listeners if needed
	if err := p.registerEventListeners(app, manager); err != nil {
		app.GetLogger().Warn("Failed to register storage event listeners: " + err.Error())
	}

	return nil
}

// ensureStorageDirectories creates necessary storage directories
func (p *StorageServiceProvider) ensureStorageDirectories() error {
	// This would typically use the storage manager to ensure directories exist
	// For now, we'll let the LocalStorage implementation handle this
	return nil
}

// registerEventListeners registers storage event listeners
func (p *StorageServiceProvider) registerEventListeners(app *framework.Application, manager *storage.StorageManager) error {
	// Example: Register activity logging for storage events
	// This would integrate with the activity log system

	// For now, we'll skip this as it would require the activity log system
	return nil
}
