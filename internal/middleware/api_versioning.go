package middleware

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// APIVersionConfig represents configuration for API versioning middleware
type APIVersionConfig struct {
	// DefaultVersion is the default API version to use
	DefaultVersion string
	// SupportedVersions contains all supported API versions
	SupportedVersions []string
	// HeaderName is the header name to check for version (e.g., "Accept", "API-Version")
	HeaderName string
	// QueryParam is the query parameter name to check for version
	QueryParam string
	// URLPrefix is the URL prefix pattern (e.g., "/api/v{version}")
	URLPrefix string
	// StrictMode determines if unsupported versions should return an error
	StrictMode bool
	// VersionPattern is the regex pattern for version validation
	VersionPattern string
}

// DefaultAPIVersionConfig returns default API versioning configuration
func DefaultAPIVersionConfig() APIVersionConfig {
	return APIVersionConfig{
		DefaultVersion:    "1",
		SupportedVersions: []string{"1", "2"},
		HeaderName:        "Accept",
		QueryParam:        "version",
		URLPrefix:         "/api/v",
		StrictMode:        false,
		VersionPattern:    `^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?$`,
	}
}

// APIVersionMiddleware creates middleware that handles API versioning
func APIVersionMiddleware(config ...APIVersionConfig) gin.HandlerFunc {
	cfg := DefaultAPIVersionConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// Compile version pattern
	versionRegex := regexp.MustCompile(cfg.VersionPattern)

	return gin.HandlerFunc(func(c *gin.Context) {
		version := extractVersion(c, cfg, versionRegex)

		// Validate version
		if cfg.StrictMode && !isVersionSupported(version, cfg.SupportedVersions) {
			helpers.Error(c, http.StatusBadRequest, fmt.Sprintf("API version '%s' is not supported. Supported versions: %s", version, strings.Join(cfg.SupportedVersions, ", ")))
			c.Abort()
			return
		}

		// Set version in context
		c.Set("api_version", version)
		c.Set("api_version_major", getMajorVersion(version))
		c.Set("api_version_minor", getMinorVersion(version))
		c.Set("api_version_patch", getPatchVersion(version))

		// Set response headers
		c.Header("API-Version", version)
		c.Header("Supported-Versions", strings.Join(cfg.SupportedVersions, ", "))

		c.Next()
	})
}

// APIVersionWithConfig creates API versioning middleware with custom configuration
func APIVersionWithConfig(config APIVersionConfig) gin.HandlerFunc {
	return APIVersionMiddleware(config)
}

// APIVersion creates API versioning middleware with default configuration
func APIVersion() gin.HandlerFunc {
	return APIVersionMiddleware()
}

// extractVersion extracts API version from request
func extractVersion(c *gin.Context, config APIVersionConfig, versionRegex *regexp.Regexp) string {
	var version string

	// 1. Check URL path first
	if config.URLPrefix != "" {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, config.URLPrefix) {
			// Extract version from URL like /api/v1/users
			urlVersion := strings.TrimPrefix(path, config.URLPrefix)
			if idx := strings.Index(urlVersion, "/"); idx != -1 {
				urlVersion = urlVersion[:idx]
			}
			if urlVersion != "" {
				version = urlVersion
			}
		}
	}

	// 2. Check query parameter
	if version == "" && config.QueryParam != "" {
		if queryVersion := c.Query(config.QueryParam); queryVersion != "" {
			version = queryVersion
		}
	}

	// 3. Check header
	if version == "" && config.HeaderName != "" {
		headerValue := c.GetHeader(config.HeaderName)
		if headerValue != "" {
			// Parse Accept header for version (e.g., "application/vnd.api+json;version=1")
			if config.HeaderName == "Accept" {
				version = parseAcceptHeaderVersion(headerValue)
			} else {
				// Direct version header (e.g., "API-Version: 1")
				version = headerValue
			}
		}
	}

	// 4. Use default version if none found
	if version == "" {
		version = config.DefaultVersion
	}

	// Normalize version (remove 'v' prefix if present)
	if strings.HasPrefix(version, "v") {
		version = version[1:]
	}

	return version
}

// parseAcceptHeaderVersion parses version from Accept header
func parseAcceptHeaderVersion(accept string) string {
	// Look for version parameter in Accept header
	// e.g., "application/vnd.api+json;version=1" or "application/json;version=2"
	parts := strings.Split(accept, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "version=") {
			return strings.TrimPrefix(part, "version=")
		}
	}
	return ""
}

// isVersionSupported checks if version is in supported versions list
func isVersionSupported(version string, supportedVersions []string) bool {
	for _, supported := range supportedVersions {
		if version == supported {
			return true
		}
	}
	return false
}

// getMajorVersion extracts major version number
func getMajorVersion(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) > 0 {
		if major, err := strconv.Atoi(parts[0]); err == nil {
			return major
		}
	}
	return 1
}

// getMinorVersion extracts minor version number
func getMinorVersion(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) > 1 {
		if minor, err := strconv.Atoi(parts[1]); err == nil {
			return minor
		}
	}
	return 0
}

// getPatchVersion extracts patch version number
func getPatchVersion(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) > 2 {
		if patch, err := strconv.Atoi(parts[2]); err == nil {
			return patch
		}
	}
	return 0
}

// GetAPIVersion returns the API version from context
func GetAPIVersion(c *gin.Context) string {
	if version, exists := c.Get("api_version"); exists {
		if v, ok := version.(string); ok {
			return v
		}
	}
	return "1"
}

// GetAPIVersionMajor returns the major API version from context
func GetAPIVersionMajor(c *gin.Context) int {
	if version, exists := c.Get("api_version_major"); exists {
		if v, ok := version.(int); ok {
			return v
		}
	}
	return 1
}

// GetAPIVersionMinor returns the minor API version from context
func GetAPIVersionMinor(c *gin.Context) int {
	if version, exists := c.Get("api_version_minor"); exists {
		if v, ok := version.(int); ok {
			return v
		}
	}
	return 0
}

// GetAPIVersionPatch returns the patch API version from context
func GetAPIVersionPatch(c *gin.Context) int {
	if version, exists := c.Get("api_version_patch"); exists {
		if v, ok := version.(int); ok {
			return v
		}
	}
	return 0
}

// RequireAPIVersion creates middleware that requires a specific API version
func RequireAPIVersion(requiredVersion string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		currentVersion := GetAPIVersion(c)
		if currentVersion != requiredVersion {
			helpers.Error(c, http.StatusBadRequest, fmt.Sprintf("API version '%s' is required, but '%s' was provided", requiredVersion, currentVersion))
			c.Abort()
			return
		}
		c.Next()
	})
}

// RequireAPIVersionMinimum creates middleware that requires a minimum API version
func RequireAPIVersionMinimum(minimumVersion string) gin.HandlerFunc {
	minMajor := getMajorVersion(minimumVersion)
	minMinor := getMinorVersion(minimumVersion)

	return gin.HandlerFunc(func(c *gin.Context) {
		currentMajor := GetAPIVersionMajor(c)
		currentMinor := GetAPIVersionMinor(c)

		if currentMajor < minMajor || (currentMajor == minMajor && currentMinor < minMinor) {
			helpers.Error(c, http.StatusBadRequest, fmt.Sprintf("API version '%s' or higher is required, but '%s' was provided", minimumVersion, GetAPIVersion(c)))
			c.Abort()
			return
		}
		c.Next()
	})
}

// DeprecatedAPIVersion creates middleware that marks an API version as deprecated
func DeprecatedAPIVersion(deprecatedVersion, sunsetDate string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		currentVersion := GetAPIVersion(c)
		if currentVersion == deprecatedVersion {
			c.Header("Deprecation", "true")
			c.Header("Sunset", sunsetDate)
			c.Header("Warning", fmt.Sprintf("299 - \"API version %s is deprecated and will be removed on %s\"", deprecatedVersion, sunsetDate))
		}
		c.Next()
	})
}

// APIVersionRouter provides version-aware routing
type APIVersionRouter struct {
	routes map[string]map[string]gin.HandlerFunc // version -> path -> handler
}

// NewAPIVersionRouter creates a new version-aware router
func NewAPIVersionRouter() *APIVersionRouter {
	return &APIVersionRouter{
		routes: make(map[string]map[string]gin.HandlerFunc),
	}
}

// AddRoute adds a route for a specific version
func (r *APIVersionRouter) AddRoute(version, path string, handler gin.HandlerFunc) {
	if r.routes[version] == nil {
		r.routes[version] = make(map[string]gin.HandlerFunc)
	}
	r.routes[version][path] = handler
}

// GetHandler returns the handler for a specific version and path
func (r *APIVersionRouter) GetHandler(version, path string) (gin.HandlerFunc, bool) {
	if versionRoutes, exists := r.routes[version]; exists {
		if handler, exists := versionRoutes[path]; exists {
			return handler, true
		}
	}
	return nil, false
}

// Middleware creates middleware that routes to version-specific handlers
func (r *APIVersionRouter) Middleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		version := GetAPIVersion(c)
		path := c.Request.URL.Path

		if handler, exists := r.GetHandler(version, path); exists {
			handler(c)
			return
		}

		c.Next()
	})
}

// ConditionalMiddleware creates middleware that applies different middleware based on API version
func ConditionalMiddleware(versionMiddleware map[string]gin.HandlerFunc) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		version := GetAPIVersion(c)

		if middleware, exists := versionMiddleware[version]; exists {
			middleware(c)
			return
		}

		c.Next()
	})
}

// VersionedResponse creates a response that varies based on API version
func VersionedResponse(c *gin.Context, responses map[string]interface{}) {
	version := GetAPIVersion(c)

	if response, exists := responses[version]; exists {
		c.JSON(http.StatusOK, response)
		return
	}

	// Fallback to default version
	if response, exists := responses["1"]; exists {
		c.JSON(http.StatusOK, response)
		return
	}

	// No response found
	helpers.Error(c, http.StatusInternalServerError, "No response available for this API version")
}
