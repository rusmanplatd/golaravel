package facades

import (
	"crypto/rand"
	"encoding/base64"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
)

// CSRFFacade provides CSRF functionality
type CSRFFacade struct{}

// CSRF is the global CSRF facade instance
var CSRF = &CSRFFacade{}

// Token returns the CSRF token for the current request
func (f *CSRFFacade) Token(c *gin.Context) string {
	return middleware.GetCSRFToken(c)
}

// Field returns an HTML input field with the CSRF token
func (f *CSRFFacade) Field(c *gin.Context) string {
	token := f.Token(c)
	return `<input type="hidden" name="_token" value="` + token + `">`
}

// Meta returns a meta tag with the CSRF token (for AJAX requests)
func (f *CSRFFacade) Meta(c *gin.Context) string {
	token := f.Token(c)
	return `<meta name="csrf-token" content="` + token + `">`
}

// Generate generates a new CSRF token
func (f *CSRFFacade) Generate() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback token generation
		return "csrf_" + base64.URLEncoding.EncodeToString([]byte("fallback"))
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

// Verify verifies a CSRF token against the session token
func (f *CSRFFacade) Verify(c *gin.Context, token string) bool {
	return middleware.VerifyCSRFToken(c, token)
}

// Regenerate regenerates the CSRF token in the session
func (f *CSRFFacade) Regenerate(c *gin.Context) string {
	return middleware.RegenerateCSRFToken(c)
}

// GetFromSession gets the CSRF token from session
func (f *CSRFFacade) GetFromSession(c *gin.Context) string {
	// Try gin-contrib/sessions first
	if sess := sessions.Default(c); sess != nil {
		if token := sess.Get("_token"); token != nil {
			if tokenStr, ok := token.(string); ok {
				return tokenStr
			}
		}
	}
	return ""
}

// SetInSession sets the CSRF token in session
func (f *CSRFFacade) SetInSession(c *gin.Context, token string) {
	// Try gin-contrib/sessions first
	if sess := sessions.Default(c); sess != nil {
		sess.Set("_token", token)
		sess.Save()
	}
}

// Helper functions for easy access

// CSRFToken returns the CSRF token for the current request
func CSRFToken(c *gin.Context) string {
	return CSRF.Token(c)
}

// CSRFField returns an HTML input field with the CSRF token
func CSRFField(c *gin.Context) string {
	return CSRF.Field(c)
}

// CSRFMeta returns a meta tag with the CSRF token
func CSRFMeta(c *gin.Context) string {
	return CSRF.Meta(c)
}

// CSRFGenerate generates a new CSRF token
func CSRFGenerate() string {
	return CSRF.Generate()
}

// CSRFVerify verifies a CSRF token
func CSRFVerify(c *gin.Context, token string) bool {
	return CSRF.Verify(c, token)
}

// CSRFRegenerate regenerates the CSRF token
func CSRFRegenerate(c *gin.Context) string {
	return CSRF.Regenerate(c)
}
