package facades

import (
	"github.com/rusman-plat-d/golaravel/internal/facades"
	"github.com/rusman-plat-d/golaravel/internal/localization"
)

// LangFacade provides static access to localization services
type LangFacade struct {
	*facades.FacadeRoot
}

// NewLangFacade creates a new Lang facade
func NewLangFacade() *LangFacade {
	return &LangFacade{
		FacadeRoot: facades.NewFacadeRoot("localization.manager"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *LangFacade) GetFacadeAccessor() string {
	return "localization.manager"
}

// Global Lang facade instance
var Lang = NewLangFacade()

// Trans translates a key with optional parameters
func Trans(key string, params ...map[string]interface{}) string {
	instance, err := Lang.GetInstance()
	if err != nil {
		return key
	}

	translator := instance.(localization.Translator)
	return translator.Trans(key, params...)
}

// TransChoice handles pluralization
func TransChoice(key string, count int, params ...map[string]interface{}) string {
	instance, err := Lang.GetInstance()
	if err != nil {
		return key
	}

	translator := instance.(localization.Translator)
	return translator.TransChoice(key, count, params...)
}

// SetLocale sets the current locale
func SetLocale(locale string) {
	instance, err := Lang.GetInstance()
	if err != nil {
		return
	}

	translator := instance.(localization.Translator)
	translator.SetLocale(locale)
}

// GetLocale gets the current locale
func GetLocale() string {
	instance, err := Lang.GetInstance()
	if err != nil {
		return "en"
	}

	translator := instance.(localization.Translator)
	return translator.GetLocale()
}

// HasTranslation checks if a translation exists
func HasTranslation(key string) bool {
	instance, err := Lang.GetInstance()
	if err != nil {
		return false
	}

	translator := instance.(localization.Translator)
	return translator.HasTranslation(key)
}

// GetAvailableLocales returns all available locales
func GetAvailableLocales() []string {
	instance, err := Lang.GetInstance()
	if err != nil {
		return []string{"en"}
	}

	translator := instance.(localization.Translator)
	return translator.GetAvailableLocales()
}

// LoadTranslations loads translations from files
func LoadTranslations(path string) error {
	instance, err := Lang.GetInstance()
	if err != nil {
		return err
	}

	translator := instance.(localization.Translator)
	return translator.LoadTranslations(path)
}

// AddTranslation adds a single translation
func AddTranslation(locale, key, value string) {
	instance, err := Lang.GetInstance()
	if err != nil {
		return
	}

	translator := instance.(localization.Translator)
	translator.AddTranslation(locale, key, value)
}

// SetFallbackLocale sets the fallback locale
func SetFallbackLocale(locale string) {
	instance, err := Lang.GetInstance()
	if err != nil {
		return
	}

	translator := instance.(localization.Translator)
	translator.SetFallbackLocale(locale)
}

// GetFallbackLocale gets the fallback locale
func GetFallbackLocale() string {
	instance, err := Lang.GetInstance()
	if err != nil {
		return "en"
	}

	translator := instance.(localization.Translator)
	return translator.GetFallbackLocale()
}
