package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/rusman-plat-d/golaravel/app/models"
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
		c.Set("scopes", accessToken.GetScopes())
		c.Set("access_token", accessToken)
		if accessToken.User != nil {
			c.Set("user", accessToken.User)
		}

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
		c.Set("scopes", accessToken.GetScopes())
		c.Set("access_token", accessToken)
		if accessToken.User != nil {
			c.Set("user", accessToken.User)
		}

		c.Next()
	})
}

// RequireScope creates middleware that requires specific OAuth2 scopes
func RequireScope(requiredScopes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get scopes from context (set by AuthMiddleware)
		scopesInterface, exists := c.Get("scopes")
		if !exists {
			helpers.Forbidden(c, "No scopes available")
			c.Abort()
			return
		}

		scopes, ok := scopesInterface.([]string)
		if !ok {
			helpers.Forbidden(c, "Invalid scopes format")
			c.Abort()
			return
		}

		// Check if token has required scopes
		if !hasRequiredScopes(scopes, requiredScopes) {
			helpers.Forbidden(c, "Insufficient scope")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireAnyScope creates middleware that requires any of the specified scopes
func RequireAnyScope(requiredScopes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get scopes from context (set by AuthMiddleware)
		scopesInterface, exists := c.Get("scopes")
		if !exists {
			helpers.Forbidden(c, "No scopes available")
			c.Abort()
			return
		}

		scopes, ok := scopesInterface.([]string)
		if !ok {
			helpers.Forbidden(c, "Invalid scopes format")
			c.Abort()
			return
		}

		// Check if token has any of the required scopes
		if !hasAnyScope(scopes, requiredScopes) {
			helpers.Forbidden(c, "Insufficient scope")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireAllScopes creates middleware that requires all specified scopes
func RequireAllScopes(requiredScopes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get scopes from context (set by AuthMiddleware)
		scopesInterface, exists := c.Get("scopes")
		if !exists {
			helpers.Forbidden(c, "No scopes available")
			c.Abort()
			return
		}

		scopes, ok := scopesInterface.([]string)
		if !ok {
			helpers.Forbidden(c, "Invalid scopes format")
			c.Abort()
			return
		}

		// Check if token has all required scopes
		if !hasAllScopes(scopes, requiredScopes) {
			helpers.Forbidden(c, "Insufficient scope")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequirePersonalAccessToken creates middleware that requires a personal access token
func RequirePersonalAccessToken() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get access token from context
		accessTokenInterface, exists := c.Get("access_token")
		if !exists {
			helpers.Unauthorized(c, "No access token available")
			c.Abort()
			return
		}

		accessToken, ok := accessTokenInterface.(*models.OAuthAccessToken)
		if !ok {
			helpers.Unauthorized(c, "Invalid access token format")
			c.Abort()
			return
		}

		// Check if client is a personal access client
		if accessToken.Client == nil || !accessToken.Client.PersonalAccessClient {
			helpers.Forbidden(c, "Personal access token required")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireClientCredentials creates middleware that requires client credentials grant
func RequireClientCredentials() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get access token from context
		accessTokenInterface, exists := c.Get("access_token")
		if !exists {
			helpers.Unauthorized(c, "No access token available")
			c.Abort()
			return
		}

		accessToken, ok := accessTokenInterface.(*models.OAuthAccessToken)
		if !ok {
			helpers.Unauthorized(c, "Invalid access token format")
			c.Abort()
			return
		}

		// Check if this is a client credentials token (no user)
		if accessToken.UserID != nil {
			helpers.Forbidden(c, "Client credentials token required")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireUserToken creates middleware that requires a user token (not client credentials)
func RequireUserToken() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get access token from context
		accessTokenInterface, exists := c.Get("access_token")
		if !exists {
			helpers.Unauthorized(c, "No access token available")
			c.Abort()
			return
		}

		accessToken, ok := accessTokenInterface.(*models.OAuthAccessToken)
		if !ok {
			helpers.Unauthorized(c, "Invalid access token format")
			c.Abort()
			return
		}

		// Check if this token has a user (not client credentials)
		if accessToken.UserID == nil {
			helpers.Forbidden(c, "User token required")
			c.Abort()
			return
		}

		c.Next()
	})
}

// ScopeMiddleware creates a flexible scope middleware
func ScopeMiddleware(scopeCheck func([]string) bool, errorMessage string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get scopes from context
		scopesInterface, exists := c.Get("scopes")
		if !exists {
			helpers.Forbidden(c, "No scopes available")
			c.Abort()
			return
		}

		scopes, ok := scopesInterface.([]string)
		if !ok {
			helpers.Forbidden(c, "Invalid scopes format")
			c.Abort()
			return
		}

		// Check scopes using custom function
		if !scopeCheck(scopes) {
			helpers.Forbidden(c, errorMessage)
			c.Abort()
			return
		}

		c.Next()
	})
}

// PassportMiddleware creates Laravel Passport-like middleware with scope validation
func PassportMiddleware(oauthService oauth.OAuthServiceInterface, requiredScopes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// First apply authentication
		AuthMiddleware(oauthService)(c)
		if c.IsAborted() {
			return
		}

		// Then check scopes if required
		if len(requiredScopes) > 0 {
			RequireScope(requiredScopes...)(c)
		}
	})
}

// Helper functions for scope checking

// hasRequiredScopes checks if the token has all required scopes
func hasRequiredScopes(tokenScopes, requiredScopes []string) bool {
	return hasAllScopes(tokenScopes, requiredScopes)
}

// hasAnyScope checks if the token has any of the required scopes
func hasAnyScope(tokenScopes, requiredScopes []string) bool {
	// Check for wildcard scope
	for _, scope := range tokenScopes {
		if scope == models.ScopeAll {
			return true
		}
	}

	// Check for any matching scope
	for _, required := range requiredScopes {
		for _, tokenScope := range tokenScopes {
			if tokenScope == required {
				return true
			}
		}
	}

	return false
}

// hasAllScopes checks if the token has all required scopes
func hasAllScopes(tokenScopes, requiredScopes []string) bool {
	// Check for wildcard scope
	for _, scope := range tokenScopes {
		if scope == models.ScopeAll {
			return true
		}
	}

	// Check that all required scopes are present
	for _, required := range requiredScopes {
		found := false
		for _, tokenScope := range tokenScopes {
			if tokenScope == required {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// GetAuthenticatedUser returns the authenticated user ID from context
func GetAuthenticatedUser(c *gin.Context) (string, bool) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	// Handle both string and *string types
	switch userID := userIDInterface.(type) {
	case string:
		return userID, true
	case *string:
		if userID != nil {
			return *userID, true
		}
		return "", false
	default:
		return "", false
	}
}

// GetAuthenticatedClient returns the authenticated client ID from context
func GetAuthenticatedClient(c *gin.Context) (string, bool) {
	clientIDInterface, exists := c.Get("client_id")
	if !exists {
		return "", false
	}

	clientID, ok := clientIDInterface.(string)
	return clientID, ok
}

// GetTokenScopes returns the token scopes from context
func GetTokenScopes(c *gin.Context) ([]string, bool) {
	scopesInterface, exists := c.Get("scopes")
	if !exists {
		return nil, false
	}

	scopes, ok := scopesInterface.([]string)
	return scopes, ok
}

// GetAccessToken returns the access token from context
func GetAccessToken(c *gin.Context) (*models.OAuthAccessToken, bool) {
	accessTokenInterface, exists := c.Get("access_token")
	if !exists {
		return nil, false
	}

	accessToken, ok := accessTokenInterface.(*models.OAuthAccessToken)
	return accessToken, ok
}

// HasScope checks if the current request has a specific scope
func HasScope(c *gin.Context, scope string) bool {
	scopes, exists := GetTokenScopes(c)
	if !exists {
		return false
	}

	return hasAnyScope(scopes, []string{scope})
}

// HasAnyScope checks if the current request has any of the specified scopes
func HasAnyScope(c *gin.Context, scopes ...string) bool {
	tokenScopes, exists := GetTokenScopes(c)
	if !exists {
		return false
	}

	return hasAnyScope(tokenScopes, scopes)
}

// HasAllScopes checks if the current request has all specified scopes
func HasAllScopes(c *gin.Context, scopes ...string) bool {
	tokenScopes, exists := GetTokenScopes(c)
	if !exists {
		return false
	}

	return hasAllScopes(tokenScopes, scopes)
}

// IsPersonalAccessToken checks if the current token is a personal access token
func IsPersonalAccessToken(c *gin.Context) bool {
	accessToken, exists := GetAccessToken(c)
	if !exists {
		return false
	}

	return accessToken.Client != nil && accessToken.Client.PersonalAccessClient
}

// IsClientCredentialsToken checks if the current token is from client credentials grant
func IsClientCredentialsToken(c *gin.Context) bool {
	accessToken, exists := GetAccessToken(c)
	if !exists {
		return false
	}

	return accessToken.UserID == nil
}

// IsUserToken checks if the current token belongs to a user
func IsUserToken(c *gin.Context) bool {
	accessToken, exists := GetAccessToken(c)
	if !exists {
		return false
	}

	return accessToken.UserID != nil
}

// EnhancedAuthMiddleware creates authentication middleware with additional checks
func EnhancedAuthMiddleware(oauthService oauth.OAuthServiceInterface, requireEmailVerification, requireActiveUser bool) gin.HandlerFunc {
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

		// Additional user status checks
		if accessToken.User != nil {
			if requireActiveUser && !accessToken.User.IsActive {
				helpers.Forbidden(c, "User account is deactivated")
				c.Abort()
				return
			}

			if requireEmailVerification && !accessToken.User.IsEmailVerified() {
				helpers.Forbidden(c, "Email verification required")
				c.Abort()
				return
			}
		}

		// Set user information in context
		c.Set("user_id", accessToken.UserID)
		c.Set("client_id", accessToken.ClientID)
		c.Set("token_id", accessToken.ID)
		c.Set("scopes", accessToken.GetScopes())
		c.Set("access_token", accessToken)
		if accessToken.User != nil {
			c.Set("user", accessToken.User)
		}

		c.Next()
	})
}
