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

// RequireEmailVerification creates middleware that requires email verification
func RequireEmailVerification() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			helpers.Unauthorized(c, "User not found in context")
			c.Abort()
			return
		}

		user, ok := userInterface.(models.User)
		if !ok {
			helpers.Unauthorized(c, "Invalid user data")
			c.Abort()
			return
		}

		// Check if email is verified
		if !user.IsEmailVerified() {
			helpers.Forbidden(c, "Email verification required")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireActiveUser creates middleware that requires active user status
func RequireActiveUser() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			helpers.Unauthorized(c, "User not found in context")
			c.Abort()
			return
		}

		user, ok := userInterface.(models.User)
		if !ok {
			helpers.Unauthorized(c, "Invalid user data")
			c.Abort()
			return
		}

		// Check if user is active
		if !user.IsActive {
			helpers.Forbidden(c, "User account is deactivated")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireRole creates middleware that requires specific user roles
func RequireRole(requiredRoles ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			helpers.Unauthorized(c, "User not found in context")
			c.Abort()
			return
		}

		user, ok := userInterface.(models.User)
		if !ok {
			helpers.Unauthorized(c, "Invalid user data")
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range requiredRoles {
			if user.HasRole(requiredRole) {
				hasRole = true
				break
			}
		}

		if !hasRole {
			helpers.Forbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequirePermission creates middleware that requires specific permissions
func RequirePermission(requiredPermissions ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			helpers.Unauthorized(c, "User not found in context")
			c.Abort()
			return
		}

		user, ok := userInterface.(models.User)
		if !ok {
			helpers.Unauthorized(c, "Invalid user data")
			c.Abort()
			return
		}

		// Check if user has any of the required permissions
		hasPermission := false
		for _, requiredPermission := range requiredPermissions {
			if user.HasPermission(requiredPermission) {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			helpers.Forbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	})
}

// EnhancedAuthMiddleware creates enhanced authentication middleware with user status checks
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

		// Set user information in context
		c.Set("user_id", accessToken.UserID)
		c.Set("client_id", accessToken.ClientID)
		c.Set("token_id", accessToken.ID)
		c.Set("scopes", strings.Fields(accessToken.Scopes))
		c.Set("user", accessToken.User)

		c.Next()
	})
}

// GetAuthenticatedUserWithRoles returns the authenticated user with roles from context
func GetAuthenticatedUserWithRoles(c *gin.Context) (*models.User, bool) {
	userInterface, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	user, ok := userInterface.(models.User)
	if !ok {
		return nil, false
	}

	return &user, true
}
