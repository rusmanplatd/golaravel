package providers

import (
	"os"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// RecordingServiceProvider handles recording services
type RecordingServiceProvider struct{}

// NewRecordingServiceProvider creates a new RecordingServiceProvider instance
func NewRecordingServiceProvider() *RecordingServiceProvider {
	return &RecordingServiceProvider{}
}

// Register registers recording services in the container
func (p *RecordingServiceProvider) Register(app *framework.Application) error {
	app.GetLogger().Info("RecordingServiceProvider: Registering recording services")

	// Register recording service
	app.Singleton("recording", func() interface{} {
		// Get LiveKit manager from container
		livekitMgr, err := app.Make("livekit")
		if err != nil {
			app.GetLogger().Error("RecordingServiceProvider: Failed to get LiveKit manager: " + err.Error())
			panic(err) // In production, handle this properly
		}

		// Get storage location from environment variables
		storageLocation := os.Getenv("RECORDING_STORAGE_LOCATION")
		if storageLocation == "" {
			storageLocation = "storage/recordings" // Default location
		}

		// Create a logger for recording service
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			app.GetLogger().Error("RecordingServiceProvider: Failed to create logger: " + err.Error())
			panic(err) // In production, handle this properly
		}

		// Create and return recording service
		return broadcasting.NewRecordingService(
			livekitMgr.(*broadcasting.LiveKitManager),
			internalLogger,
			storageLocation,
		)
	})

	app.GetLogger().Info("RecordingServiceProvider: Recording services registered successfully")
	return nil
}

// Boot boots the recording services
func (p *RecordingServiceProvider) Boot(app *framework.Application) error {
	app.GetLogger().Info("RecordingServiceProvider: Booting recording services")

	// Create storage directory if it doesn't exist
	storageLocation := os.Getenv("RECORDING_STORAGE_LOCATION")
	if storageLocation == "" {
		storageLocation = "storage/recordings" // Default location
	}

	if _, err := os.Stat(storageLocation); os.IsNotExist(err) {
		err := os.MkdirAll(storageLocation, 0755)
		if err != nil {
			app.GetLogger().Error("RecordingServiceProvider: Failed to create storage directory: " + err.Error())
			return err
		}
	}

	app.GetLogger().Info("RecordingServiceProvider: Recording services booted successfully")
	return nil
}
