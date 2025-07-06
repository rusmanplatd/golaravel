package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/session"
)

// SessionMiddleware creates session middleware
func SessionMiddleware(manager *session.Manager) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Start session
		sess, err := manager.StartSession(c.Request.Context(), c)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to start session"})
			c.Abort()
			return
		}

		// Store session in context
		c.Set("session", sess)

		// Process request
		c.Next()

		// Save session after request
		if err := sess.Save(c.Request.Context(), c); err != nil {
			// Log error but don't fail the request
			// In a real implementation, you would use proper logging
		}
	})
}

// GetSession retrieves session from context
func GetSession(c *gin.Context) (*session.Session, bool) {
	sess, exists := c.Get("session")
	if !exists {
		return nil, false
	}

	if session, ok := sess.(*session.Session); ok {
		return session, true
	}

	return nil, false
}

// MustGetSession retrieves session from context or panics
func MustGetSession(c *gin.Context) *session.Session {
	sess, exists := GetSession(c)
	if !exists {
		panic("session not found in context")
	}
	return sess
}
