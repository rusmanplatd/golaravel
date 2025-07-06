package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// AuthMiddleware creates authentication middleware
func AuthMiddleware(oauthService oauth.OAuthServiceInterface) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			helpers.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		// Check if it's a Bearer token
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			helpers.Unauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		// Validate JWT token
		token, err := oauthService.ValidateJWT(tokenString)
		if err != nil {
			helpers.Unauthorized(c, "Invalid token")
			c.Abort()
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			helpers.Unauthorized(c, "Invalid token claims")
			c.Abort()
			return
		}

		// Get token ID from claims
		tokenID, ok := claims["jti"].(string)
		if !ok {
			helpers.Unauthorized(c, "Invalid token ID")
			c.Abort()
			return
		}

		// Verify token exists and is valid in database
		accessToken, err := oauthService.GetAccessToken(tokenID)
		if err != nil {
			helpers.Unauthorized(c, "Token not found")
			c.Abort()
			return
		}

		if !accessToken.IsValid() {
			helpers.Unauthorized(c, "Token is revoked or expired")
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", accessToken.UserID)
		c.Set("client_id", accessToken.ClientID)
		c.Set("token_id", accessToken.ID)
		c.Set("scopes", strings.Fields(accessToken.Scopes))
		c.Set("user", accessToken.User)

		c.Next()
	})
}

// OptionalAuthMiddleware creates optional authentication middleware
func OptionalAuthMiddleware(oauthService oauth.OAuthServiceInterface) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		// Check if it's a Bearer token
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.Next()
			return
		}

		tokenString := tokenParts[1]

		// Validate JWT token
		token, err := oauthService.ValidateJWT(tokenString)
		if err != nil {
			c.Next()
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.Next()
			return
		}

		// Get token ID from claims
		tokenID, ok := claims["jti"].(string)
		if !ok {
			c.Next()
			return
		}

		// Verify token exists and is valid in database
		accessToken, err := oauthService.GetAccessToken(tokenID)
		if err != nil {
			c.Next()
			return
		}

		if !accessToken.IsValid() {
			c.Next()
			return
		}

		// Set user information in context
		c.Set("user_id", accessToken.UserID)
		c.Set("client_id", accessToken.ClientID)
		c.Set("token_id", accessToken.ID)
		c.Set("scopes", strings.Fields(accessToken.Scopes))
		c.Set("user", accessToken.User)

		c.Next()
	})
}

// RequireScope creates middleware that requires specific OAuth2 scopes
func RequireScope(requiredScopes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get scopes from context (set by auth middleware)
		scopesInterface, exists := c.Get("scopes")
		if !exists {
			helpers.Forbidden(c, "No scopes found in token")
			c.Abort()
			return
		}

		scopes, ok := scopesInterface.([]string)
		if !ok {
			helpers.Forbidden(c, "Invalid scopes format")
			c.Abort()
			return
		}

		// Check if user has required scopes
		scopeMap := make(map[string]bool)
		for _, scope := range scopes {
			scopeMap[scope] = true
		}

		for _, requiredScope := range requiredScopes {
			if !scopeMap[requiredScope] {
				helpers.Forbidden(c, "Insufficient scope: "+requiredScope)
				c.Abort()
				return
			}
		}

		c.Next()
	})
}

// GetAuthenticatedUser returns the authenticated user from context
func GetAuthenticatedUser(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	userIDStr, ok := userID.(string)
	return userIDStr, ok
}

// GetAuthenticatedClient returns the authenticated client from context
func GetAuthenticatedClient(c *gin.Context) (string, bool) {
	clientID, exists := c.Get("client_id")
	if !exists {
		return "", false
	}

	clientIDStr, ok := clientID.(string)
	return clientIDStr, ok
}

// GetTokenScopes returns the token scopes from context
func GetTokenScopes(c *gin.Context) ([]string, bool) {
	scopes, exists := c.Get("scopes")
	if !exists {
		return nil, false
	}

	scopesSlice, ok := scopes.([]string)
	return scopesSlice, ok
}
