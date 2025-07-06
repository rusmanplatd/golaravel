package middleware

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// SecureHeadersConfig represents configuration for SecureHeaders middleware
type SecureHeadersConfig struct {
	// ContentTypeOptions sets X-Content-Type-Options header
	ContentTypeOptions string
	// FrameOptions sets X-Frame-Options header
	FrameOptions string
	// XSSProtection sets X-XSS-Protection header
	XSSProtection string
	// ContentSecurityPolicy sets Content-Security-Policy header
	ContentSecurityPolicy string
	// ReferrerPolicy sets Referrer-Policy header
	ReferrerPolicy string
	// StrictTransportSecurity sets Strict-Transport-Security header
	StrictTransportSecurity string
	// PermissionsPolicy sets Permissions-Policy header
	PermissionsPolicy string
	// ExpectCT sets Expect-CT header
	ExpectCT string
	// CustomHeaders allows setting custom security headers
	CustomHeaders map[string]string
}

// DefaultSecureHeadersConfig returns default security headers configuration
func DefaultSecureHeadersConfig() SecureHeadersConfig {
	return SecureHeadersConfig{
		ContentTypeOptions:      "nosniff",
		FrameOptions:            "DENY",
		XSSProtection:           "1; mode=block",
		ContentSecurityPolicy:   "default-src 'self'",
		ReferrerPolicy:          "strict-origin-when-cross-origin",
		StrictTransportSecurity: "max-age=31536000; includeSubDomains",
		PermissionsPolicy:       "geolocation=(), microphone=(), camera=()",
		ExpectCT:                "max-age=86400, enforce",
		CustomHeaders:           make(map[string]string),
	}
}

// SecureHeadersMiddleware creates middleware that adds security headers
func SecureHeadersMiddleware(config ...SecureHeadersConfig) gin.HandlerFunc {
	cfg := DefaultSecureHeadersConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Set X-Content-Type-Options
		if cfg.ContentTypeOptions != "" {
			c.Header("X-Content-Type-Options", cfg.ContentTypeOptions)
		}

		// Set X-Frame-Options
		if cfg.FrameOptions != "" {
			c.Header("X-Frame-Options", cfg.FrameOptions)
		}

		// Set X-XSS-Protection
		if cfg.XSSProtection != "" {
			c.Header("X-XSS-Protection", cfg.XSSProtection)
		}

		// Set Content-Security-Policy
		if cfg.ContentSecurityPolicy != "" {
			c.Header("Content-Security-Policy", cfg.ContentSecurityPolicy)
		}

		// Set Referrer-Policy
		if cfg.ReferrerPolicy != "" {
			c.Header("Referrer-Policy", cfg.ReferrerPolicy)
		}

		// Set Strict-Transport-Security (only for HTTPS)
		if cfg.StrictTransportSecurity != "" && isHTTPS(c) {
			c.Header("Strict-Transport-Security", cfg.StrictTransportSecurity)
		}

		// Set Permissions-Policy
		if cfg.PermissionsPolicy != "" {
			c.Header("Permissions-Policy", cfg.PermissionsPolicy)
		}

		// Set Expect-CT (only for HTTPS)
		if cfg.ExpectCT != "" && isHTTPS(c) {
			c.Header("Expect-CT", cfg.ExpectCT)
		}

		// Set custom headers
		for key, value := range cfg.CustomHeaders {
			c.Header(key, value)
		}

		c.Next()
	})
}

// SecureHeadersWithConfig creates SecureHeaders middleware with custom configuration
func SecureHeadersWithConfig(config SecureHeadersConfig) gin.HandlerFunc {
	return SecureHeadersMiddleware(config)
}

// SecureHeaders creates SecureHeaders middleware with default configuration
func SecureHeaders() gin.HandlerFunc {
	return SecureHeadersMiddleware()
}

// BasicSecureHeaders creates middleware with basic security headers
func BasicSecureHeaders() gin.HandlerFunc {
	config := SecureHeadersConfig{
		ContentTypeOptions: "nosniff",
		FrameOptions:       "DENY",
		XSSProtection:      "1; mode=block",
		CustomHeaders:      make(map[string]string),
	}
	return SecureHeadersMiddleware(config)
}

// StrictSecureHeaders creates middleware with strict security headers
func StrictSecureHeaders() gin.HandlerFunc {
	config := SecureHeadersConfig{
		ContentTypeOptions:      "nosniff",
		FrameOptions:            "DENY",
		XSSProtection:           "1; mode=block",
		ContentSecurityPolicy:   "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'",
		ReferrerPolicy:          "no-referrer",
		StrictTransportSecurity: "max-age=63072000; includeSubDomains; preload",
		PermissionsPolicy:       "geolocation=(), microphone=(), camera=(), payment=(), usb=(), vr=(), accelerometer=(), gyroscope=(), magnetometer=(), clipboard-read=(), clipboard-write=(), screen-wake-lock=()",
		ExpectCT:                "max-age=86400, enforce",
		CustomHeaders:           make(map[string]string),
	}
	return SecureHeadersMiddleware(config)
}

// NoSniffMiddleware sets X-Content-Type-Options: nosniff
func NoSniffMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})
}

// FrameOptionsMiddleware sets X-Frame-Options header
func FrameOptionsMiddleware(option string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("X-Frame-Options", option)
		c.Next()
	})
}

// XSSProtectionMiddleware sets X-XSS-Protection header
func XSSProtectionMiddleware(protection string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("X-XSS-Protection", protection)
		c.Next()
	})
}

// ContentSecurityPolicyMiddleware sets Content-Security-Policy header
func ContentSecurityPolicyMiddleware(policy string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Content-Security-Policy", policy)
		c.Next()
	})
}

// ReferrerPolicyMiddleware sets Referrer-Policy header
func ReferrerPolicyMiddleware(policy string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Referrer-Policy", policy)
		c.Next()
	})
}

// StrictTransportSecurityMiddleware sets Strict-Transport-Security header
func StrictTransportSecurityMiddleware(maxAge int, includeSubDomains, preload bool) gin.HandlerFunc {
	value := "max-age=" + strconv.Itoa(maxAge)
	if includeSubDomains {
		value += "; includeSubDomains"
	}
	if preload {
		value += "; preload"
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		if isHTTPS(c) {
			c.Header("Strict-Transport-Security", value)
		}
		c.Next()
	})
}

// PermissionsPolicyMiddleware sets Permissions-Policy header
func PermissionsPolicyMiddleware(policy string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Permissions-Policy", policy)
		c.Next()
	})
}

// ExpectCTMiddleware sets Expect-CT header
func ExpectCTMiddleware(maxAge int, enforce bool, reportURI string) gin.HandlerFunc {
	value := "max-age=" + strconv.Itoa(maxAge)
	if enforce {
		value += ", enforce"
	}
	if reportURI != "" {
		value += ", report-uri=\"" + reportURI + "\""
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		if isHTTPS(c) {
			c.Header("Expect-CT", value)
		}
		c.Next()
	})
}

// CustomHeaderMiddleware sets a custom header
func CustomHeaderMiddleware(name, value string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header(name, value)
		c.Next()
	})
}

// RemoveHeaderMiddleware removes a header
func RemoveHeaderMiddleware(name string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header(name, "")
		c.Next()
	})
}

// isHTTPS checks if the request is HTTPS
func isHTTPS(c *gin.Context) bool {
	// Check if TLS is present
	if c.Request.TLS != nil {
		return true
	}

	// Check X-Forwarded-Proto header (set by proxy)
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		return strings.ToLower(proto) == "https"
	}

	// Check X-Forwarded-SSL header
	if ssl := c.GetHeader("X-Forwarded-SSL"); ssl != "" {
		return strings.ToLower(ssl) == "on"
	}

	// Check X-Url-Scheme header
	if scheme := c.GetHeader("X-Url-Scheme"); scheme != "" {
		return strings.ToLower(scheme) == "https"
	}

	return false
}

// SecurityHeadersBuilder provides a fluent interface for building security headers
type SecurityHeadersBuilder struct {
	config SecureHeadersConfig
}

// NewSecurityHeadersBuilder creates a new security headers builder
func NewSecurityHeadersBuilder() *SecurityHeadersBuilder {
	return &SecurityHeadersBuilder{
		config: SecureHeadersConfig{
			CustomHeaders: make(map[string]string),
		},
	}
}

// ContentTypeOptions sets X-Content-Type-Options header
func (b *SecurityHeadersBuilder) ContentTypeOptions(value string) *SecurityHeadersBuilder {
	b.config.ContentTypeOptions = value
	return b
}

// FrameOptions sets X-Frame-Options header
func (b *SecurityHeadersBuilder) FrameOptions(value string) *SecurityHeadersBuilder {
	b.config.FrameOptions = value
	return b
}

// XSSProtection sets X-XSS-Protection header
func (b *SecurityHeadersBuilder) XSSProtection(value string) *SecurityHeadersBuilder {
	b.config.XSSProtection = value
	return b
}

// ContentSecurityPolicy sets Content-Security-Policy header
func (b *SecurityHeadersBuilder) ContentSecurityPolicy(value string) *SecurityHeadersBuilder {
	b.config.ContentSecurityPolicy = value
	return b
}

// ReferrerPolicy sets Referrer-Policy header
func (b *SecurityHeadersBuilder) ReferrerPolicy(value string) *SecurityHeadersBuilder {
	b.config.ReferrerPolicy = value
	return b
}

// StrictTransportSecurity sets Strict-Transport-Security header
func (b *SecurityHeadersBuilder) StrictTransportSecurity(value string) *SecurityHeadersBuilder {
	b.config.StrictTransportSecurity = value
	return b
}

// PermissionsPolicy sets Permissions-Policy header
func (b *SecurityHeadersBuilder) PermissionsPolicy(value string) *SecurityHeadersBuilder {
	b.config.PermissionsPolicy = value
	return b
}

// ExpectCT sets Expect-CT header
func (b *SecurityHeadersBuilder) ExpectCT(value string) *SecurityHeadersBuilder {
	b.config.ExpectCT = value
	return b
}

// CustomHeader adds a custom header
func (b *SecurityHeadersBuilder) CustomHeader(name, value string) *SecurityHeadersBuilder {
	b.config.CustomHeaders[name] = value
	return b
}

// Build creates the middleware with the configured headers
func (b *SecurityHeadersBuilder) Build() gin.HandlerFunc {
	return SecureHeadersMiddleware(b.config)
}
