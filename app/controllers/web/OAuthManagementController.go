package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthManagementController handles OAuth app management for users
type OAuthManagementController struct {
	*controllers.BaseController
	oauthService oauth.OAuthServiceInterface
	userService  services.UserServiceInterface
}

// NewOAuthManagementController creates a new OAuth management controller
func NewOAuthManagementController(
	oauthService oauth.OAuthServiceInterface,
	userService services.UserServiceInterface,
) *OAuthManagementController {
	return &OAuthManagementController{
		BaseController: controllers.NewBaseController(),
		oauthService:   oauthService,
		userService:    userService,
	}
}

// AppAuthorization represents an authorized app with detailed information
type AppAuthorization struct {
	Client       *models.OAuthClient                 `json:"client"`
	Tokens       []models.OAuthAccessToken           `json:"tokens"`
	Scopes       []string                            `json:"scopes"`
	ScopeDetails []*oauth.ScopeDefinition            `json:"scope_details"`
	Categories   map[string][]*oauth.ScopeDefinition `json:"categories"`
	LastUsed     *time.Time                          `json:"last_used"`
	GrantedAt    time.Time                           `json:"granted_at"`
	IsActive     bool                                `json:"is_active"`
	TotalTokens  int                                 `json:"total_tokens"`
}

// Index shows the OAuth app management dashboard
func (c *OAuthManagementController) Index(ctx *gin.Context) {
	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		ctx.Redirect(http.StatusFound, "/auth/login?redirect_to=/account/apps")
		return
	}

	userModel := user.(*models.User)

	// Get all user's OAuth tokens grouped by client
	tokens, err := c.oauthService.GetUserTokens(userModel.ID)
	if err != nil {
		c.RenderTemplate(ctx, "error", gin.H{
			"error": "Failed to load OAuth authorizations",
		})
		return
	}

	// Group tokens by client and build authorization info
	clientTokens := make(map[string][]models.OAuthAccessToken)
	for _, token := range tokens {
		if !token.Revoked {
			clientTokens[token.ClientID] = append(clientTokens[token.ClientID], token)
		}
	}

	var authorizations []AppAuthorization
	for clientID, clientTokensList := range clientTokens {
		// Get client information
		client, err := c.oauthService.GetClient(clientID)
		if err != nil {
			continue // Skip if client not found
		}

		// Collect all scopes for this client
		scopeSet := make(map[string]bool)
		var lastUsed *time.Time
		var grantedAt time.Time
		var activeTokens []models.OAuthAccessToken

		for _, token := range clientTokensList {
			if token.IsValid() {
				activeTokens = append(activeTokens, token)
				tokenScopes := token.GetScopes()
				for _, scope := range tokenScopes {
					scopeSet[scope] = true
				}

				// Track last used and granted dates
				if lastUsed == nil || token.UpdatedAt.After(*lastUsed) {
					lastUsed = &token.UpdatedAt
				}
				if grantedAt.IsZero() || token.CreatedAt.Before(grantedAt) {
					grantedAt = token.CreatedAt
				}
			}
		}

		// Convert scope set to slice
		var scopes []string
		for scope := range scopeSet {
			scopes = append(scopes, scope)
		}

		// Get detailed scope information
		scopeDetails, err := c.oauthService.GetScopeDefinitions(scopes)
		if err != nil {
			scopeDetails = []*oauth.ScopeDefinition{}
		}

		// Group scopes by category
		categories := make(map[string][]*oauth.ScopeDefinition)
		for _, scopeDef := range scopeDetails {
			if categories[scopeDef.Category] == nil {
				categories[scopeDef.Category] = []*oauth.ScopeDefinition{}
			}
			categories[scopeDef.Category] = append(categories[scopeDef.Category], scopeDef)
		}

		authorization := AppAuthorization{
			Client:       client,
			Tokens:       activeTokens,
			Scopes:       scopes,
			ScopeDetails: scopeDetails,
			Categories:   categories,
			LastUsed:     lastUsed,
			GrantedAt:    grantedAt,
			IsActive:     len(activeTokens) > 0,
			TotalTokens:  len(clientTokensList),
		}

		authorizations = append(authorizations, authorization)
	}

	c.RenderTemplate(ctx, "oauth.tokens", gin.H{
		"user":           userModel,
		"authorizations": authorizations,
		"title":          "Manage App Permissions",
	})
}

// Show displays detailed information about a specific app authorization
func (c *OAuthManagementController) Show(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		ctx.Redirect(http.StatusFound, "/account/apps")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		ctx.Redirect(http.StatusFound, "/auth/login")
		return
	}

	userModel := user.(*models.User)

	// Get client information
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		c.RenderTemplate(ctx, "error", gin.H{
			"error": "App not found",
		})
		return
	}

	// Get user's tokens for this client
	tokens, err := c.oauthService.GetUserTokensForClient(userModel.ID, clientID)
	if err != nil {
		c.RenderTemplate(ctx, "error", gin.H{
			"error": "Failed to load app authorization details",
		})
		return
	}

	if len(tokens) == 0 {
		c.RenderTemplate(ctx, "error", gin.H{
			"error": "No authorization found for this app",
		})
		return
	}

	// Build detailed authorization info
	scopeSet := make(map[string]bool)
	var activeTokens []models.OAuthAccessToken
	var lastUsed *time.Time
	var grantedAt time.Time

	for _, token := range tokens {
		if token.IsValid() {
			activeTokens = append(activeTokens, token)
		}

		tokenScopes := token.GetScopes()
		for _, scope := range tokenScopes {
			scopeSet[scope] = true
		}

		if lastUsed == nil || token.UpdatedAt.After(*lastUsed) {
			lastUsed = &token.UpdatedAt
		}
		if grantedAt.IsZero() || token.CreatedAt.Before(grantedAt) {
			grantedAt = token.CreatedAt
		}
	}

	// Convert scope set to slice
	var scopes []string
	for scope := range scopeSet {
		scopes = append(scopes, scope)
	}

	// Get detailed scope information
	scopeDetails, err := c.oauthService.GetScopeDefinitions(scopes)
	if err != nil {
		scopeDetails = []*oauth.ScopeDefinition{}
	}

	// Group scopes by category
	categories := make(map[string][]*oauth.ScopeDefinition)
	allCategories := c.oauthService.GetScopeCategories()

	for _, category := range allCategories {
		categories[category.Name] = []*oauth.ScopeDefinition{}
	}

	for _, scopeDef := range scopeDetails {
		if categories[scopeDef.Category] == nil {
			categories[scopeDef.Category] = []*oauth.ScopeDefinition{}
		}
		categories[scopeDef.Category] = append(categories[scopeDef.Category], scopeDef)
	}

	authorization := AppAuthorization{
		Client:       client,
		Tokens:       activeTokens,
		Scopes:       scopes,
		ScopeDetails: scopeDetails,
		Categories:   categories,
		LastUsed:     lastUsed,
		GrantedAt:    grantedAt,
		IsActive:     len(activeTokens) > 0,
		TotalTokens:  len(tokens),
	}

	c.RenderTemplate(ctx, "oauth.app-detail", gin.H{
		"user":          userModel,
		"authorization": authorization,
		"title":         "App Permissions - " + client.Name,
		"categories":    allCategories,
	})
}

// Revoke revokes access for a specific app
func (c *OAuthManagementController) Revoke(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing client ID", "")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	userModel := user.(*models.User)

	// Get user's tokens for this client
	tokens, err := c.oauthService.GetUserTokensForClient(userModel.ID, clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get tokens", err.Error())
		return
	}

	// Revoke all tokens for this client
	var revokedCount int
	for _, token := range tokens {
		if !token.Revoked {
			if err := c.oauthService.RevokeAccessToken(token.ID); err == nil {
				revokedCount++
			}
		}
	}

	if ctx.GetHeader("Content-Type") == "application/json" || ctx.Query("format") == "json" {
		helpers.SuccessResponse(ctx, gin.H{
			"message":        "App access revoked successfully",
			"revoked_tokens": revokedCount,
		})
	} else {
		ctx.Redirect(http.StatusFound, "/account/apps?revoked="+clientID)
	}
}

// RevokeToken revokes a specific token
func (c *OAuthManagementController) RevokeToken(ctx *gin.Context) {
	tokenID := ctx.Param("token_id")
	if tokenID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing token ID", "")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	userModel := user.(*models.User)

	// Get token and verify ownership
	token, err := c.oauthService.GetAccessToken(tokenID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Token not found", "")
		return
	}

	if token.UserID == nil || *token.UserID != userModel.ID {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Not authorized to revoke this token", "")
		return
	}

	// Revoke the token
	if err := c.oauthService.RevokeAccessToken(tokenID); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to revoke token", err.Error())
		return
	}

	if ctx.GetHeader("Content-Type") == "application/json" || ctx.Query("format") == "json" {
		helpers.SuccessResponse(ctx, gin.H{
			"message": "Token revoked successfully",
		})
	} else {
		// Redirect back to app detail page
		ctx.Redirect(http.StatusFound, "/account/apps/"+token.ClientID+"?revoked_token="+tokenID)
	}
}

// UpdatePermissions allows users to modify granted permissions for an app
func (c *OAuthManagementController) UpdatePermissions(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing client ID", "")
		return
	}

	// Get form data
	var requestedScopes []string
	if scopesStr := ctx.PostForm("scopes"); scopesStr != "" {
		requestedScopes = strings.Fields(scopesStr)
	}

	action := ctx.PostForm("action") // "add" or "remove"

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	userModel := user.(*models.User)

	switch action {
	case "add":
		// Add new scopes (incremental authorization)
		_, err := c.oauthService.GrantIncrementalScopes(userModel.ID, clientID, requestedScopes)
		if err != nil {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to add permissions", err.Error())
			return
		}

	case "remove":
		// For removing scopes, we need to revoke current tokens and create new ones with reduced scope
		// This is a more complex operation that would require additional implementation
		helpers.ErrorResponse(ctx, http.StatusNotImplemented, "Scope removal not yet implemented", "")
		return

	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid action", "Action must be 'add' or 'remove'")
		return
	}

	if ctx.GetHeader("Content-Type") == "application/json" || ctx.Query("format") == "json" {
		helpers.SuccessResponse(ctx, gin.H{
			"message": "Permissions updated successfully",
		})
	} else {
		ctx.Redirect(http.StatusFound, "/account/apps/"+clientID+"?updated=true")
	}
}

// GetStats returns OAuth usage statistics for the user
func (c *OAuthManagementController) GetStats(ctx *gin.Context) {
	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	userModel := user.(*models.User)

	// Get all user's tokens
	tokens, err := c.oauthService.GetUserTokens(userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get stats", err.Error())
		return
	}

	// Calculate statistics
	stats := map[string]interface{}{
		"total_authorizations": 0,
		"active_tokens":        0,
		"revoked_tokens":       0,
		"apps_count":           0,
		"most_recent_grant":    nil,
		"scope_usage":          make(map[string]int),
	}

	clientSet := make(map[string]bool)
	var mostRecentGrant *time.Time

	for _, token := range tokens {
		clientSet[token.ClientID] = true

		if token.Revoked {
			stats["revoked_tokens"] = stats["revoked_tokens"].(int) + 1
		} else if token.IsValid() {
			stats["active_tokens"] = stats["active_tokens"].(int) + 1
		}

		// Track most recent grant
		if mostRecentGrant == nil || token.CreatedAt.After(*mostRecentGrant) {
			mostRecentGrant = &token.CreatedAt
		}

		// Count scope usage
		scopes := token.GetScopes()
		scopeUsage := stats["scope_usage"].(map[string]int)
		for _, scope := range scopes {
			scopeUsage[scope]++
		}
		stats["scope_usage"] = scopeUsage
	}

	stats["total_authorizations"] = len(tokens)
	stats["apps_count"] = len(clientSet)
	if mostRecentGrant != nil {
		stats["most_recent_grant"] = mostRecentGrant.Format(time.RFC3339)
	}

	helpers.SuccessResponse(ctx, stats)
}
