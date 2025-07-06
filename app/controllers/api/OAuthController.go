package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthController handles OAuth2 requests similar to Laravel Passport
type OAuthController struct {
	oauthService oauth.OAuthServiceInterface
}

// NewOAuthController creates a new OAuth controller instance
func NewOAuthController(oauthService oauth.OAuthServiceInterface) *OAuthController {
	return &OAuthController{
		oauthService: oauthService,
	}
}

// CreateClientRequest represents the request to create an OAuth client
type CreateClientRequest struct {
	Name        string `json:"name" binding:"required"`
	RedirectURI string `json:"redirect_uri"`
}

// UpdateClientRequest represents the request to update an OAuth client
type UpdateClientRequest struct {
	Name        string `json:"name" binding:"required"`
	RedirectURI string `json:"redirect_uri"`
}

// CreatePersonalAccessTokenRequest represents the request to create a personal access token
type CreatePersonalAccessTokenRequest struct {
	Name      string   `json:"name" binding:"required"`
	Scopes    []string `json:"scopes"`
	ExpiresAt *string  `json:"expires_at"`
}

// AuthorizeRequest represents the authorization request
type AuthorizeRequest struct {
	ResponseType string `form:"response_type" binding:"required"`
	ClientID     string `form:"client_id" binding:"required"`
	RedirectURI  string `form:"redirect_uri"`
	Scope        string `form:"scope"`
	State        string `form:"state"`
}

// TokenRequest represents the token request
type TokenRequest struct {
	GrantType    string `json:"grant_type" binding:"required"`
	ClientID     string `json:"client_id" binding:"required"`
	ClientSecret string `json:"client_secret"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirect_uri"`
	RefreshToken string `json:"refresh_token"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Scope        string `json:"scope"`
}

// IntrospectRequest represents the token introspection request
type IntrospectRequest struct {
	Token         string `json:"token" binding:"required"`
	TokenTypeHint string `json:"token_type_hint"`
}

// RevokeRequest represents the token revocation request
type RevokeRequest struct {
	Token         string `json:"token" binding:"required"`
	TokenTypeHint string `json:"token_type_hint"`
}

// GetClients retrieves OAuth clients for the authenticated user
// @Summary Get OAuth clients
// @Description Get all OAuth clients for the authenticated user
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.OAuthClient
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 500 {object} helpers.ErrorResponse
// @Router /oauth/clients [get]
func (c *OAuthController) GetClients(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	clients, err := c.oauthService.GetClients(&userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to retrieve clients")
		return
	}

	helpers.Success(ctx, gin.H{"data": clients})
}

// CreateClient creates a new OAuth client
// @Summary Create OAuth client
// @Description Create a new OAuth client for the authenticated user
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateClientRequest true "Client creation request"
// @Success 201 {object} models.OAuthClient
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /oauth/clients [post]
func (c *OAuthController) CreateClient(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req CreateClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	client, err := c.oauthService.CreateClient(req.Name, req.RedirectURI, &userID, false, false)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to create client")
		return
	}

	helpers.Created(ctx, gin.H{"data": client})
}

// GetClient retrieves a specific OAuth client
// @Summary Get OAuth client
// @Description Get a specific OAuth client by ID
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Client ID"
// @Success 200 {object} models.OAuthClient
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /oauth/clients/{id} [get]
func (c *OAuthController) GetClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.BadRequest(ctx, "Client ID is required")
		return
	}

	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.NotFound(ctx, "Client not found")
		return
	}

	helpers.Success(ctx, gin.H{"data": client})
}

// UpdateClient updates an OAuth client
// @Summary Update OAuth client
// @Description Update an existing OAuth client
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Client ID"
// @Param request body UpdateClientRequest true "Client update request"
// @Success 200 {object} models.OAuthClient
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /oauth/clients/{id} [put]
func (c *OAuthController) UpdateClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.BadRequest(ctx, "Client ID is required")
		return
	}

	var req UpdateClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	client, err := c.oauthService.UpdateClient(clientID, req.Name, req.RedirectURI)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.NotFound(ctx, "Client not found")
			return
		}
		helpers.InternalServerError(ctx, "Failed to update client")
		return
	}

	helpers.Success(ctx, gin.H{"data": client})
}

// DeleteClient deletes an OAuth client
// @Summary Delete OAuth client
// @Description Delete an OAuth client
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Client ID"
// @Success 204
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /oauth/clients/{id} [delete]
func (c *OAuthController) DeleteClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.BadRequest(ctx, "Client ID is required")
		return
	}

	if err := c.oauthService.DeleteClient(clientID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.NotFound(ctx, "Client not found")
			return
		}
		helpers.InternalServerError(ctx, "Failed to delete client")
		return
	}

	ctx.Status(http.StatusNoContent)
}

// GetPersonalAccessTokens retrieves personal access tokens for the authenticated user
// @Summary Get personal access tokens
// @Description Get all personal access tokens for the authenticated user
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.OAuthAccessToken
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 500 {object} helpers.ErrorResponse
// @Router /oauth/personal-access-tokens [get]
func (c *OAuthController) GetPersonalAccessTokens(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	tokens, err := c.oauthService.GetUserTokens(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to retrieve tokens")
		return
	}

	// Filter for personal access tokens only
	var personalTokens []models.OAuthAccessToken
	for _, token := range tokens {
		if token.Client != nil && token.Client.PersonalAccessClient {
			personalTokens = append(personalTokens, token)
		}
	}

	helpers.Success(ctx, gin.H{"data": personalTokens})
}

// CreatePersonalAccessToken creates a new personal access token
// @Summary Create personal access token
// @Description Create a new personal access token for the authenticated user
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePersonalAccessTokenRequest true "Personal access token creation request"
// @Success 201 {object} object{access_token=string,token=models.OAuthAccessToken}
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /oauth/personal-access-tokens [post]
func (c *OAuthController) CreatePersonalAccessToken(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req CreatePersonalAccessTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	// Parse expiration time if provided
	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt); err == nil {
			expiresAt = &parsed
		} else {
			helpers.BadRequest(ctx, "Invalid expiration date format. Use RFC3339 format.")
			return
		}
	}

	// Set default scopes if none provided
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []string{models.ScopeRead}
	}

	token, accessToken, err := c.oauthService.CreatePersonalAccessToken(userID, req.Name, scopes, expiresAt)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to create personal access token")
		return
	}

	helpers.Created(ctx, gin.H{
		"access_token": accessToken,
		"token":        token,
	})
}

// RevokePersonalAccessToken revokes a personal access token
// @Summary Revoke personal access token
// @Description Revoke a personal access token
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Token ID"
// @Success 204
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /oauth/personal-access-tokens/{id} [delete]
func (c *OAuthController) RevokePersonalAccessToken(ctx *gin.Context) {
	tokenID := ctx.Param("id")
	if tokenID == "" {
		helpers.BadRequest(ctx, "Token ID is required")
		return
	}

	if err := c.oauthService.RevokeAccessToken(tokenID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.NotFound(ctx, "Token not found")
			return
		}
		helpers.InternalServerError(ctx, "Failed to revoke token")
		return
	}

	ctx.Status(http.StatusNoContent)
}

// Authorize handles OAuth authorization requests
// @Summary OAuth authorization endpoint
// @Description Handle OAuth2 authorization requests
// @Tags OAuth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param response_type query string true "Response type (code)"
// @Param client_id query string true "Client ID"
// @Param redirect_uri query string false "Redirect URI"
// @Param scope query string false "Requested scopes"
// @Param state query string false "State parameter"
// @Success 302
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Router /oauth/authorize [get]
func (c *OAuthController) Authorize(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req AuthorizeRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid authorization request")
		return
	}

	// Validate response type
	if req.ResponseType != "code" {
		helpers.BadRequest(ctx, "Unsupported response type")
		return
	}

	// Validate client
	client, err := c.oauthService.GetClient(req.ClientID)
	if err != nil {
		helpers.BadRequest(ctx, "Invalid client")
		return
	}

	// Parse scopes
	var scopes []string
	if req.Scope != "" {
		scopes = strings.Fields(req.Scope)
	} else {
		scopes = []string{models.ScopeRead}
	}

	// Create authorization code
	authCode, err := c.oauthService.CreateAuthorizationCode(userID, client.ID, scopes, nil)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to create authorization code")
		return
	}

	// Build redirect URL
	redirectURI := req.RedirectURI
	if redirectURI == "" && client.RedirectURI != nil {
		redirectURI = *client.RedirectURI
	}

	if redirectURI == "" {
		helpers.BadRequest(ctx, "Redirect URI is required")
		return
	}

	// Add query parameters
	separator := "?"
	if strings.Contains(redirectURI, "?") {
		separator = "&"
	}

	redirectURL := redirectURI + separator + "code=" + authCode.ID
	if req.State != "" {
		redirectURL += "&state=" + req.State
	}

	ctx.Redirect(http.StatusFound, redirectURL)
}

// Token handles OAuth token requests
// @Summary OAuth token endpoint
// @Description Handle OAuth2 token requests
// @Tags OAuth
// @Accept json
// @Produce json
// @Param request body TokenRequest true "Token request"
// @Success 200 {object} object{access_token=string,token_type=string,expires_in=int,refresh_token=string,scope=string}
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Router /oauth/token [post]
func (c *OAuthController) Token(ctx *gin.Context) {
	var req TokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid token request")
		return
	}

	switch req.GrantType {
	case models.GrantTypeAuthorizationCode:
		c.handleAuthorizationCodeGrant(ctx, &req)
	case models.GrantTypeRefreshToken:
		c.handleRefreshTokenGrant(ctx, &req)
	case models.GrantTypeClientCredentials:
		c.handleClientCredentialsGrant(ctx, &req)
	case models.GrantTypePassword:
		c.handlePasswordGrant(ctx, &req)
	default:
		helpers.BadRequest(ctx, "Unsupported grant type")
	}
}

// handleAuthorizationCodeGrant handles authorization code grant
func (c *OAuthController) handleAuthorizationCodeGrant(ctx *gin.Context, req *TokenRequest) {
	if req.Code == "" {
		helpers.BadRequest(ctx, "Authorization code is required")
		return
	}

	accessToken, refreshToken, err := c.oauthService.ExchangeAuthorizationCode(req.Code, req.ClientID, req.ClientSecret)
	if err != nil {
		helpers.BadRequest(ctx, "Invalid authorization code or client credentials")
		return
	}

	// Generate JWT
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to generate access token")
		return
	}

	var expiresIn int64
	if accessToken.ExpiresAt != nil {
		expiresIn = int64(time.Until(*accessToken.ExpiresAt).Seconds())
	}

	response := gin.H{
		"access_token":  jwtToken,
		"token_type":    "Bearer",
		"expires_in":    int(expiresIn),
		"refresh_token": refreshToken.ID,
	}

	if accessToken.Scopes != nil {
		response["scope"] = *accessToken.Scopes
	}

	helpers.Success(ctx, response)
}

// handleRefreshTokenGrant handles refresh token grant
func (c *OAuthController) handleRefreshTokenGrant(ctx *gin.Context, req *TokenRequest) {
	if req.RefreshToken == "" {
		helpers.BadRequest(ctx, "Refresh token is required")
		return
	}

	accessToken, refreshToken, err := c.oauthService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		helpers.BadRequest(ctx, "Invalid refresh token")
		return
	}

	// Generate JWT
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to generate access token")
		return
	}

	var expiresIn int64
	if accessToken.ExpiresAt != nil {
		expiresIn = int64(time.Until(*accessToken.ExpiresAt).Seconds())
	}

	response := gin.H{
		"access_token":  jwtToken,
		"token_type":    "Bearer",
		"expires_in":    int(expiresIn),
		"refresh_token": refreshToken.ID,
	}

	if accessToken.Scopes != nil {
		response["scope"] = *accessToken.Scopes
	}

	helpers.Success(ctx, response)
}

// handleClientCredentialsGrant handles client credentials grant
func (c *OAuthController) handleClientCredentialsGrant(ctx *gin.Context, req *TokenRequest) {
	// Validate client
	client, err := c.oauthService.ValidateClient(req.ClientID, req.ClientSecret)
	if err != nil {
		helpers.BadRequest(ctx, "Invalid client credentials")
		return
	}

	// Parse scopes
	var scopes []string
	if req.Scope != "" {
		scopes = strings.Fields(req.Scope)
	} else {
		scopes = []string{models.ScopeRead}
	}

	// Create access token (no user for client credentials)
	accessToken, err := c.oauthService.CreateAccessToken(nil, client.ID, "Client Credentials Token", scopes, nil)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to create access token")
		return
	}

	// Generate JWT
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to generate access token")
		return
	}

	var expiresIn int64
	if accessToken.ExpiresAt != nil {
		expiresIn = int64(time.Until(*accessToken.ExpiresAt).Seconds())
	}

	response := gin.H{
		"access_token": jwtToken,
		"token_type":   "Bearer",
		"expires_in":   int(expiresIn),
	}

	if accessToken.Scopes != nil {
		response["scope"] = *accessToken.Scopes
	}

	helpers.Success(ctx, response)
}

// handlePasswordGrant handles password grant (not recommended for production)
func (c *OAuthController) handlePasswordGrant(ctx *gin.Context, req *TokenRequest) {
	helpers.BadRequest(ctx, "Password grant is not supported")
}

// Introspect handles token introspection requests
// @Summary Token introspection endpoint
// @Description Introspect an OAuth2 token
// @Tags OAuth
// @Accept json
// @Produce json
// @Param request body IntrospectRequest true "Introspection request"
// @Success 200 {object} oauth.TokenIntrospectionResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Router /oauth/introspect [post]
func (c *OAuthController) Introspect(ctx *gin.Context) {
	var req IntrospectRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid introspection request")
		return
	}

	response, err := c.oauthService.IntrospectToken(req.Token)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to introspect token")
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// Revoke handles token revocation requests
// @Summary Token revocation endpoint
// @Description Revoke an OAuth2 token
// @Tags OAuth
// @Accept json
// @Produce json
// @Param request body RevokeRequest true "Revocation request"
// @Success 200 {object} object{message=string}
// @Failure 400 {object} helpers.ErrorResponse
// @Router /oauth/revoke [post]
func (c *OAuthController) Revoke(ctx *gin.Context) {
	var req RevokeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid revocation request")
		return
	}

	if err := c.oauthService.RevokeToken(req.Token); err != nil {
		helpers.BadRequest(ctx, "Invalid token")
		return
	}

	helpers.Success(ctx, gin.H{"message": "Token revoked successfully"})
}

// GetScopes returns available OAuth scopes
// @Summary Get OAuth scopes
// @Description Get all available OAuth scopes
// @Tags OAuth
// @Accept json
// @Produce json
// @Success 200 {array} string
// @Router /oauth/scopes [get]
func (c *OAuthController) GetScopes(ctx *gin.Context) {
	scopes := c.oauthService.GetAvailableScopes()
	helpers.Success(ctx, gin.H{"data": scopes})
}
