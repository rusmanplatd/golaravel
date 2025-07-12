package providers

import (
	"os"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// LiveKitServiceProvider handles LiveKit WebRTC services
type LiveKitServiceProvider struct{}

// NewLiveKitServiceProvider creates a new LiveKitServiceProvider instance
func NewLiveKitServiceProvider() *LiveKitServiceProvider {
	return &LiveKitServiceProvider{}
}

// Register registers LiveKit services in the container
func (p *LiveKitServiceProvider) Register(app *framework.Application) error {
	app.GetLogger().Info("LiveKitServiceProvider: Registering LiveKit services")

	// Register LiveKit manager
	app.Singleton("livekit", func() interface{} {
		// Get configuration from environment variables
		apiKey := os.Getenv("LIVEKIT_API_KEY")
		apiSecret := os.Getenv("LIVEKIT_API_SECRET")
		livekitURL := os.Getenv("LIVEKIT_URL")

		// If any of the required configs are missing, log a warning
		if apiKey == "" || apiSecret == "" || livekitURL == "" {
			app.GetLogger().Warn("LiveKitServiceProvider: Missing LiveKit configuration",
				logger.String("LIVEKIT_API_KEY", apiKey),
				logger.String("LIVEKIT_API_SECRET", "***"),
				logger.String("LIVEKIT_URL", livekitURL))
		}

		// Create a logger for LiveKit
		internalLogger, err := logger.NewLogger(&logger.Config{
			Level:       logger.InfoLevel,
			Environment: app.Environment(),
			Channels:    make(map[string]logger.ChannelConfig),
		})
		if err != nil {
			app.GetLogger().Error("LiveKitServiceProvider: Failed to create logger: " + err.Error())
			panic(err) // In production, handle this properly
		}

		// Create and return LiveKit manager
		return broadcasting.NewLiveKitManager(apiKey, apiSecret, livekitURL, internalLogger)
	})

	app.GetLogger().Info("LiveKitServiceProvider: LiveKit services registered successfully")
	return nil
}

// Boot boots the LiveKit services
func (p *LiveKitServiceProvider) Boot(app *framework.Application) error {
	app.GetLogger().Info("LiveKitServiceProvider: Booting LiveKit services")

	// Nothing to do here for now, but we can add initialization logic if needed

	app.GetLogger().Info("LiveKitServiceProvider: LiveKit services booted successfully")
	return nil
}
