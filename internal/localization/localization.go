package localization

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// Translator handles translation operations
type Translator interface {
	// Trans translates a key with optional parameters
	Trans(key string, params ...map[string]interface{}) string
	// TransChoice handles pluralization
	TransChoice(key string, count int, params ...map[string]interface{}) string
	// SetLocale sets the current locale
	SetLocale(locale string)
	// GetLocale gets the current locale
	GetLocale() string
	// HasTranslation checks if a translation exists
	HasTranslation(key string) bool
	// GetAvailableLocales returns all available locales
	GetAvailableLocales() []string
	// LoadTranslations loads translations from files
	LoadTranslations(path string) error
	// AddTranslation adds a single translation
	AddTranslation(locale, key, value string)
	// SetFallbackLocale sets the fallback locale
	SetFallbackLocale(locale string)
	// GetFallbackLocale gets the fallback locale
	GetFallbackLocale() string
}

// LocalizationManager implements the Translator interface
type LocalizationManager struct {
	mu             sync.RWMutex
	currentLocale  string
	fallbackLocale string
	translations   map[string]map[string]interface{} // locale -> key -> value
	logger         logger.Logger
}

// NewLocalizationManager creates a new localization manager
func NewLocalizationManager(logger logger.Logger) *LocalizationManager {
	return &LocalizationManager{
		currentLocale:  "en",
		fallbackLocale: "en",
		translations:   make(map[string]map[string]interface{}),
		logger:         logger,
	}
}

// SetLocale sets the current locale
func (lm *LocalizationManager) SetLocale(locale string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.currentLocale = locale
}

// GetLocale gets the current locale
func (lm *LocalizationManager) GetLocale() string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.currentLocale
}

// SetFallbackLocale sets the fallback locale
func (lm *LocalizationManager) SetFallbackLocale(locale string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.fallbackLocale = locale
}

// GetFallbackLocale gets the fallback locale
func (lm *LocalizationManager) GetFallbackLocale() string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.fallbackLocale
}

// Trans translates a key with optional parameters
func (lm *LocalizationManager) Trans(key string, params ...map[string]interface{}) string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	// Try current locale first
	if translation := lm.getTranslation(lm.currentLocale, key); translation != "" {
		return lm.interpolate(translation, params...)
	}

	// Try fallback locale
	if lm.fallbackLocale != lm.currentLocale {
		if translation := lm.getTranslation(lm.fallbackLocale, key); translation != "" {
			return lm.interpolate(translation, params...)
		}
	}

	// Return key if no translation found
	return key
}

// TransChoice handles pluralization
func (lm *LocalizationManager) TransChoice(key string, count int, params ...map[string]interface{}) string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	// Try current locale first
	if translation := lm.getTranslation(lm.currentLocale, key); translation != "" {
		return lm.pluralize(translation, count, params...)
	}

	// Try fallback locale
	if lm.fallbackLocale != lm.currentLocale {
		if translation := lm.getTranslation(lm.fallbackLocale, key); translation != "" {
			return lm.pluralize(translation, count, params...)
		}
	}

	// Return key if no translation found
	return key
}

// HasTranslation checks if a translation exists
func (lm *LocalizationManager) HasTranslation(key string) bool {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	// Check current locale
	if lm.getTranslation(lm.currentLocale, key) != "" {
		return true
	}

	// Check fallback locale
	if lm.fallbackLocale != lm.currentLocale {
		return lm.getTranslation(lm.fallbackLocale, key) != ""
	}

	return false
}

// GetAvailableLocales returns all available locales
func (lm *LocalizationManager) GetAvailableLocales() []string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	locales := make([]string, 0, len(lm.translations))
	for locale := range lm.translations {
		locales = append(locales, locale)
	}
	return locales
}

// LoadTranslations loads translations from files
func (lm *LocalizationManager) LoadTranslations(path string) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	return filepath.WalkDir(path, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		// Only process JSON files
		if !strings.HasSuffix(filePath, ".json") {
			return nil
		}

		// Extract locale from filename
		filename := d.Name()
		locale := strings.TrimSuffix(filename, ".json")

		// Load translations from file
		data, err := os.ReadFile(filePath)
		if err != nil {
			lm.logger.Error("Failed to read translation file",
				logger.String("file", filePath),
				logger.ErrorField(err))
			return err
		}

		var translations map[string]interface{}
		if err := json.Unmarshal(data, &translations); err != nil {
			lm.logger.Error("Failed to parse translation file",
				logger.String("file", filePath),
				logger.ErrorField(err))
			return err
		}

		// Initialize locale if not exists
		if lm.translations[locale] == nil {
			lm.translations[locale] = make(map[string]interface{})
		}

		// Merge translations
		lm.mergeTranslations(lm.translations[locale], translations, "")

		lm.logger.Info("Loaded translations",
			logger.String("locale", locale),
			logger.String("file", filePath))

		return nil
	})
}

// AddTranslation adds a single translation
func (lm *LocalizationManager) AddTranslation(locale, key, value string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.translations[locale] == nil {
		lm.translations[locale] = make(map[string]interface{})
	}

	lm.translations[locale][key] = value
}

// getTranslation gets a translation for a specific locale and key
func (lm *LocalizationManager) getTranslation(locale, key string) string {
	if lm.translations[locale] == nil {
		return ""
	}

	// Handle nested keys (e.g., "auth.failed")
	keys := strings.Split(key, ".")
	current := lm.translations[locale]

	for _, k := range keys {
		if current == nil {
			return ""
		}

		if next, ok := current[k]; ok {
			switch v := next.(type) {
			case string:
				return v
			case map[string]interface{}:
				current = v
			default:
				return fmt.Sprintf("%v", v)
			}
		} else {
			return ""
		}
	}

	return ""
}

// interpolate replaces placeholders in translation with parameters
func (lm *LocalizationManager) interpolate(translation string, params ...map[string]interface{}) string {
	if len(params) == 0 {
		return translation
	}

	result := translation
	for _, paramMap := range params {
		for key, value := range paramMap {
			placeholder := fmt.Sprintf(":%s", key)
			result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
		}
	}

	return result
}

// pluralize handles pluralization rules
func (lm *LocalizationManager) pluralize(translation string, count int, params ...map[string]interface{}) string {
	// Simple pluralization: "item|items"
	parts := strings.Split(translation, "|")

	var selected string
	if count == 1 && len(parts) > 0 {
		selected = parts[0] // singular
	} else if len(parts) > 1 {
		selected = parts[1] // plural
	} else {
		selected = translation
	}

	// Add count to parameters
	allParams := map[string]interface{}{"count": count}
	for _, paramMap := range params {
		for k, v := range paramMap {
			allParams[k] = v
		}
	}

	return lm.interpolate(selected, allParams)
}

// mergeTranslations merges nested translation maps
func (lm *LocalizationManager) mergeTranslations(target map[string]interface{}, source map[string]interface{}, prefix string) {
	for key, value := range source {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		switch v := value.(type) {
		case map[string]interface{}:
			if target[key] == nil {
				target[key] = make(map[string]interface{})
			}
			if nested, ok := target[key].(map[string]interface{}); ok {
				lm.mergeTranslations(nested, v, fullKey)
			}
		default:
			target[key] = value
		}
	}
}

// Global translator instance
var globalTranslator *LocalizationManager

// SetGlobalTranslator sets the global translator
func SetGlobalTranslator(translator *LocalizationManager) {
	globalTranslator = translator
}

// GetGlobalTranslator gets the global translator
func GetGlobalTranslator() *LocalizationManager {
	return globalTranslator
}

// Global helper functions

// Trans translates a key globally
func Trans(key string, params ...map[string]interface{}) string {
	if globalTranslator != nil {
		return globalTranslator.Trans(key, params...)
	}
	return key
}

// TransChoice handles pluralization globally
func TransChoice(key string, count int, params ...map[string]interface{}) string {
	if globalTranslator != nil {
		return globalTranslator.TransChoice(key, count, params...)
	}
	return key
}

// SetLocale sets the current locale globally
func SetLocale(locale string) {
	if globalTranslator != nil {
		globalTranslator.SetLocale(locale)
	}
}

// GetLocale gets the current locale globally
func GetLocale() string {
	if globalTranslator != nil {
		return globalTranslator.GetLocale()
	}
	return "en"
}

// HasTranslation checks if a translation exists globally
func HasTranslation(key string) bool {
	if globalTranslator != nil {
		return globalTranslator.HasTranslation(key)
	}
	return false
}

// GetAvailableLocales returns all available locales globally
func GetAvailableLocales() []string {
	if globalTranslator != nil {
		return globalTranslator.GetAvailableLocales()
	}
	return []string{"en"}
}
