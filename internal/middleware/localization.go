package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/localization"
)

// LocalizationConfig represents configuration for localization middleware
type LocalizationConfig struct {
	// DefaultLocale is the default locale to use
	DefaultLocale string
	// SupportedLocales contains all supported locales
	SupportedLocales []string
	// HeaderName is the header name to check for locale (e.g., "Accept-Language")
	HeaderName string
	// QueryParam is the query parameter name to check for locale
	QueryParam string
	// URLPrefix enables locale detection from URL (e.g., "/en/users")
	URLPrefix bool
	// SessionKey is the session key to store locale preference
	SessionKey string
	// CookieName is the cookie name to store locale preference
	CookieName string
	// FallbackChain enables fallback to similar locales (e.g., en-US -> en)
	FallbackChain bool
}

// DefaultLocalizationConfig returns default localization configuration
func DefaultLocalizationConfig() LocalizationConfig {
	return LocalizationConfig{
		DefaultLocale:    "en",
		SupportedLocales: []string{"en", "es", "fr", "de", "it", "pt", "ru", "zh", "ja", "ko"},
		HeaderName:       "Accept-Language",
		QueryParam:       "lang",
		URLPrefix:        false,
		SessionKey:       "locale",
		CookieName:       "locale",
		FallbackChain:    true,
	}
}

// LocalizationMiddleware creates middleware that handles localization
func LocalizationMiddleware(localizer *localization.LocalizationManager, config ...LocalizationConfig) gin.HandlerFunc {
	cfg := DefaultLocalizationConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		locale := detectLocale(c, cfg)

		// Validate and normalize locale
		locale = normalizeLocale(locale, cfg)

		// Set locale in context
		c.Set("locale", locale)
		c.Set("language", getLanguageFromLocale(locale))
		c.Set("region", getRegionFromLocale(locale))

		// Set locale in localizer
		if localizer != nil {
			localizer.SetLocale(locale)
			c.Set("localizer", localizer)
		}

		// Store locale preference in session/cookie
		storeLocalePreference(c, locale, cfg)

		// Set response headers
		c.Header("Content-Language", locale)

		c.Next()
	})
}

// LocalizationWithConfig creates localization middleware with custom configuration
func LocalizationWithConfig(localizer *localization.LocalizationManager, config LocalizationConfig) gin.HandlerFunc {
	return LocalizationMiddleware(localizer, config)
}

// Localization creates localization middleware with default configuration
func Localization(localizer *localization.LocalizationManager) gin.HandlerFunc {
	return LocalizationMiddleware(localizer)
}

// detectLocale detects the user's preferred locale
func detectLocale(c *gin.Context, config LocalizationConfig) string {
	var locale string

	// 1. Check URL prefix first (highest priority)
	if config.URLPrefix {
		path := c.Request.URL.Path
		if len(path) > 1 {
			parts := strings.Split(path[1:], "/")
			if len(parts) > 0 && isValidLocale(parts[0], config.SupportedLocales) {
				locale = parts[0]
				// Remove locale from path for further processing
				newPath := "/" + strings.Join(parts[1:], "/")
				c.Request.URL.Path = newPath
			}
		}
	}

	// 2. Check query parameter
	if locale == "" && config.QueryParam != "" {
		if queryLocale := c.Query(config.QueryParam); queryLocale != "" {
			locale = queryLocale
		}
	}

	// 3. Check session
	if locale == "" && config.SessionKey != "" {
		if sess, exists := c.Get("session"); exists {
			if session, ok := sess.(interface{ GetString(string) string }); ok {
				if sessionLocale := session.GetString(config.SessionKey); sessionLocale != "" {
					locale = sessionLocale
				}
			}
		}
	}

	// 4. Check cookie
	if locale == "" && config.CookieName != "" {
		if cookieLocale, err := c.Cookie(config.CookieName); err == nil && cookieLocale != "" {
			locale = cookieLocale
		}
	}

	// 5. Check Accept-Language header
	if locale == "" && config.HeaderName != "" {
		if headerValue := c.GetHeader(config.HeaderName); headerValue != "" {
			locale = parseAcceptLanguageHeader(headerValue, config.SupportedLocales)
		}
	}

	// 6. Use default locale if none found
	if locale == "" {
		locale = config.DefaultLocale
	}

	return locale
}

// parseAcceptLanguageHeader parses Accept-Language header
func parseAcceptLanguageHeader(header string, supportedLocales []string) string {
	// Parse Accept-Language header (e.g., "en-US,en;q=0.9,es;q=0.8")
	languages := strings.Split(header, ",")

	for _, lang := range languages {
		// Remove quality factor (q=0.9)
		lang = strings.TrimSpace(lang)
		if idx := strings.Index(lang, ";"); idx != -1 {
			lang = lang[:idx]
		}

		// Check if exact match
		if isValidLocale(lang, supportedLocales) {
			return lang
		}

		// Check if language part matches (e.g., en-US -> en)
		if idx := strings.Index(lang, "-"); idx != -1 {
			langPart := lang[:idx]
			if isValidLocale(langPart, supportedLocales) {
				return langPart
			}
		}
	}

	return ""
}

// isValidLocale checks if locale is in supported locales list
func isValidLocale(locale string, supportedLocales []string) bool {
	for _, supported := range supportedLocales {
		if strings.EqualFold(locale, supported) {
			return true
		}
	}
	return false
}

// normalizeLocale normalizes and validates locale
func normalizeLocale(locale string, config LocalizationConfig) string {
	// Convert to lowercase
	locale = strings.ToLower(locale)

	// Check if locale is supported
	if isValidLocale(locale, config.SupportedLocales) {
		return locale
	}

	// Try fallback chain if enabled
	if config.FallbackChain {
		// Try language part (e.g., en-US -> en)
		if idx := strings.Index(locale, "-"); idx != -1 {
			langPart := locale[:idx]
			if isValidLocale(langPart, config.SupportedLocales) {
				return langPart
			}
		}
	}

	// Return default locale if not supported
	return config.DefaultLocale
}

// getLanguageFromLocale extracts language from locale
func getLanguageFromLocale(locale string) string {
	if idx := strings.Index(locale, "-"); idx != -1 {
		return locale[:idx]
	}
	return locale
}

// getRegionFromLocale extracts region from locale
func getRegionFromLocale(locale string) string {
	if idx := strings.Index(locale, "-"); idx != -1 {
		return locale[idx+1:]
	}
	return ""
}

// storeLocalePreference stores locale preference in session/cookie
func storeLocalePreference(c *gin.Context, locale string, config LocalizationConfig) {
	// Store in session
	if config.SessionKey != "" {
		if sess, exists := c.Get("session"); exists {
			if session, ok := sess.(interface{ Put(string, interface{}) }); ok {
				session.Put(config.SessionKey, locale)
			}
		}
	}

	// Store in cookie
	if config.CookieName != "" {
		c.SetCookie(config.CookieName, locale, 365*24*3600, "/", "", false, false)
	}
}

// GetLocale returns the current locale from context
func GetLocale(c *gin.Context) string {
	if locale, exists := c.Get("locale"); exists {
		if l, ok := locale.(string); ok {
			return l
		}
	}
	return "en"
}

// GetLanguage returns the current language from context
func GetLanguage(c *gin.Context) string {
	if language, exists := c.Get("language"); exists {
		if l, ok := language.(string); ok {
			return l
		}
	}
	return "en"
}

// GetRegion returns the current region from context
func GetRegion(c *gin.Context) string {
	if region, exists := c.Get("region"); exists {
		if r, ok := region.(string); ok {
			return r
		}
	}
	return ""
}

// GetLocalizer returns the localizer from context
func GetLocalizer(c *gin.Context) *localization.LocalizationManager {
	if localizer, exists := c.Get("localizer"); exists {
		if l, ok := localizer.(*localization.LocalizationManager); ok {
			return l
		}
	}
	return nil
}

// Trans translates a message using the current locale
func Trans(c *gin.Context, key string, params ...map[string]interface{}) string {
	if localizer := GetLocalizer(c); localizer != nil {
		var p map[string]interface{}
		if len(params) > 0 {
			p = params[0]
		}
		return localizer.Trans(key, p)
	}
	return key
}

// TransChoice translates a message with pluralization
func TransChoice(c *gin.Context, key string, count int, params ...map[string]interface{}) string {
	if localizer := GetLocalizer(c); localizer != nil {
		var p map[string]interface{}
		if len(params) > 0 {
			p = params[0]
		}
		return localizer.TransChoice(key, count, p)
	}
	return key
}

// RequireLocale creates middleware that requires a specific locale
func RequireLocale(requiredLocale string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		currentLocale := GetLocale(c)
		if currentLocale != requiredLocale {
			c.Redirect(302, "/"+requiredLocale+c.Request.URL.Path)
			c.Abort()
			return
		}
		c.Next()
	})
}

// LocaleRouter provides locale-aware routing
type LocaleRouter struct {
	routes map[string]map[string]gin.HandlerFunc // locale -> path -> handler
}

// NewLocaleRouter creates a new locale-aware router
func NewLocaleRouter() *LocaleRouter {
	return &LocaleRouter{
		routes: make(map[string]map[string]gin.HandlerFunc),
	}
}

// AddRoute adds a route for a specific locale
func (r *LocaleRouter) AddRoute(locale, path string, handler gin.HandlerFunc) {
	if r.routes[locale] == nil {
		r.routes[locale] = make(map[string]gin.HandlerFunc)
	}
	r.routes[locale][path] = handler
}

// GetHandler returns the handler for a specific locale and path
func (r *LocaleRouter) GetHandler(locale, path string) (gin.HandlerFunc, bool) {
	if localeRoutes, exists := r.routes[locale]; exists {
		if handler, exists := localeRoutes[path]; exists {
			return handler, true
		}
	}
	return nil, false
}

// Middleware creates middleware that routes to locale-specific handlers
func (r *LocaleRouter) Middleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		locale := GetLocale(c)
		path := c.Request.URL.Path

		if handler, exists := r.GetHandler(locale, path); exists {
			handler(c)
			return
		}

		c.Next()
	})
}

// LocalizedURL generates a URL for a specific locale
func LocalizedURL(c *gin.Context, locale, path string) string {
	if locale == "" {
		locale = GetLocale(c)
	}

	// Build URL with locale prefix
	return "/" + locale + path
}

// SwitchLocaleURL generates a URL to switch to a different locale
func SwitchLocaleURL(c *gin.Context, newLocale string) string {
	currentPath := c.Request.URL.Path
	currentLocale := GetLocale(c)

	// Remove current locale from path if present
	if strings.HasPrefix(currentPath, "/"+currentLocale) {
		currentPath = strings.TrimPrefix(currentPath, "/"+currentLocale)
		if currentPath == "" {
			currentPath = "/"
		}
	}

	// Add new locale to path
	return "/" + newLocale + currentPath
}

// LocaleMiddlewareBuilder provides a fluent interface for building localization middleware
type LocaleMiddlewareBuilder struct {
	config LocalizationConfig
}

// NewLocaleMiddlewareBuilder creates a new localization middleware builder
func NewLocaleMiddlewareBuilder() *LocaleMiddlewareBuilder {
	return &LocaleMiddlewareBuilder{
		config: DefaultLocalizationConfig(),
	}
}

// DefaultLocale sets the default locale
func (b *LocaleMiddlewareBuilder) DefaultLocale(locale string) *LocaleMiddlewareBuilder {
	b.config.DefaultLocale = locale
	return b
}

// SupportedLocales sets the supported locales
func (b *LocaleMiddlewareBuilder) SupportedLocales(locales []string) *LocaleMiddlewareBuilder {
	b.config.SupportedLocales = locales
	return b
}

// HeaderName sets the header name for locale detection
func (b *LocaleMiddlewareBuilder) HeaderName(name string) *LocaleMiddlewareBuilder {
	b.config.HeaderName = name
	return b
}

// QueryParam sets the query parameter name for locale detection
func (b *LocaleMiddlewareBuilder) QueryParam(param string) *LocaleMiddlewareBuilder {
	b.config.QueryParam = param
	return b
}

// URLPrefix enables/disables URL prefix locale detection
func (b *LocaleMiddlewareBuilder) URLPrefix(enabled bool) *LocaleMiddlewareBuilder {
	b.config.URLPrefix = enabled
	return b
}

// SessionKey sets the session key for locale storage
func (b *LocaleMiddlewareBuilder) SessionKey(key string) *LocaleMiddlewareBuilder {
	b.config.SessionKey = key
	return b
}

// CookieName sets the cookie name for locale storage
func (b *LocaleMiddlewareBuilder) CookieName(name string) *LocaleMiddlewareBuilder {
	b.config.CookieName = name
	return b
}

// FallbackChain enables/disables fallback chain
func (b *LocaleMiddlewareBuilder) FallbackChain(enabled bool) *LocaleMiddlewareBuilder {
	b.config.FallbackChain = enabled
	return b
}

// Build creates the middleware with the configured settings
func (b *LocaleMiddlewareBuilder) Build(localizer *localization.LocalizationManager) gin.HandlerFunc {
	return LocalizationMiddleware(localizer, b.config)
}
