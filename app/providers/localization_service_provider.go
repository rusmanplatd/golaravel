package providers

import (
	"path/filepath"

	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/localization"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// LocalizationServiceProvider handles localization registration
type LocalizationServiceProvider struct{}

// NewLocalizationServiceProvider creates a new LocalizationServiceProvider instance
func NewLocalizationServiceProvider() *LocalizationServiceProvider {
	return &LocalizationServiceProvider{}
}

// Register registers localization-related services
func (p *LocalizationServiceProvider) Register(app *framework.Application) error {
	// Register localization manager
	app.GetContainer().Singleton("localization.manager", func() interface{} {
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		return localization.NewLocalizationManager(log)
	})

	return nil
}

// Boot initializes localization services
func (p *LocalizationServiceProvider) Boot(app *framework.Application) error {
	// Get localization manager
	manager := app.GetContainer().MustMake("localization.manager").(*localization.LocalizationManager)

	// Set global translator
	localization.SetGlobalTranslator(manager)

	// Load translations from resources/lang directory
	langPath := filepath.Join("resources", "lang")
	if err := manager.LoadTranslations(langPath); err != nil {
		// Log error but don't fail the application
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		log.Error("Failed to load translations", logger.ErrorField(err))
	}

	// Set default locale from config or environment
	// For now, default to English
	manager.SetLocale("en")
	manager.SetFallbackLocale("en")

	return nil
}
