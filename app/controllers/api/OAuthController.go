package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthController handles OAuth2 operations
type OAuthController struct {
	oauthService oauth.OAuthServiceInterface
	userService  services.UserServiceInterface
}

// NewOAuthController creates a new OAuth controller
func NewOAuthController(
	oauthService oauth.OAuthServiceInterface,
	userService services.UserServiceInterface,
) *OAuthController {
	return &OAuthController{
		oauthService: oauthService,
		userService:  userService,
	}
}

// AuthorizeRequest represents an OAuth2 authorization request
type AuthorizeRequest struct {
	ResponseType string `json:"response_type" binding:"required" example:"code"`
	ClientID     string `json:"client_id" binding:"required" example:"client_id"`
	RedirectURI  string `json:"redirect_uri" binding:"required" example:"https://example.com/callback"`
	Scope        string `json:"scope" example:"read write"`
	State        string `json:"state" example:"random_state"`
	// PKCE support
	CodeChallenge       string `json:"code_challenge" example:"dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"`
	CodeChallengeMethod string `json:"code_challenge_method" example:"S256"`
}

// TokenRequest represents an OAuth2 token request
type TokenRequest struct {
	GrantType    string `json:"grant_type" binding:"required" example:"authorization_code"`
	ClientID     string `json:"client_id" binding:"required" example:"client_id"`
	ClientSecret string `json:"client_secret" binding:"required" example:"client_secret"`
	Code         string `json:"code" example:"auth_code"`
	RedirectURI  string `json:"redirect_uri" example:"https://example.com/callback"`
	Username     string `json:"username" example:"user@example.com"`
	Password     string `json:"password" example:"password"`
	RefreshToken string `json:"refresh_token" example:"refresh_token"`
	Scope        string `json:"scope" example:"read write"`
	// PKCE support
	CodeVerifier string `json:"code_verifier" example:"dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"`
}

// RevokeRequest represents an OAuth2 token revocation request
type RevokeRequest struct {
	Token         string `json:"token" binding:"required" example:"access_token"`
	TokenTypeHint string `json:"token_type_hint" example:"access_token"`
}

// ClientRequest represents an OAuth2 client creation request
type ClientRequest struct {
	Name        string `json:"name" binding:"required" example:"My Application"`
	RedirectURI string `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes      string `json:"scopes" example:"read write"`
	IsPersonal  bool   `json:"is_personal" example:"false"`
	IsPassword  bool   `json:"is_password" example:"false"`
}

// IncrementalAuthRequest represents an incremental authorization request
type IncrementalAuthRequest struct {
	ClientID        string   `json:"client_id" binding:"required" example:"client_id"`
	RequestedScopes []string `json:"requested_scopes" binding:"required" example:"read,write"`
	IncludeGranted  bool     `json:"include_granted" example:"true"`
}

// Authorize handles OAuth2 authorization requests
// @Summary OAuth2 Authorization
// @Description Handle OAuth2 authorization requests
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AuthorizeRequest true "Authorization request"
// @Success 200 {object} map[string]interface{} "Authorization successful"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/authorize [post]
func (c *OAuthController) Authorize(ctx *gin.Context) {
	var req AuthorizeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Parse scopes
	var scopes []string
	if req.Scope != "" {
		scopes = strings.Fields(req.Scope)
	}

	// Create authorization code with PKCE support
	var authCode *models.OAuthAuthCode
	var err error

	if req.CodeChallenge != "" {
		// Use PKCE if code challenge is provided
		authCode, err = c.oauthService.CreateAuthorizationCodeWithPKCE(
			userModel.ID,
			req.ClientID,
			scopes,
			req.CodeChallenge,
			req.CodeChallengeMethod,
			nil, // Use default expiration
		)
	} else {
		// Traditional authorization code flow
		authCode, err = c.oauthService.CreateAuthorizationCode(
			userModel.ID,
			req.ClientID,
			scopes,
			nil, // Use default expiration
		)
	}

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate authorization code", err.Error())
		return
	}

	// Build redirect URL
	redirectURL := req.RedirectURI + "?code=" + authCode.ID
	if req.State != "" {
		redirectURL += "&state=" + req.State
	}

	helpers.SuccessResponse(ctx, gin.H{
		"redirect_url": redirectURL,
		"code":         authCode.ID,
	})
}

// Token handles OAuth2 token requests
// @Summary OAuth2 Token
// @Description Handle OAuth2 token exchange
// @Tags OAuth2
// @Accept json
// @Produce json
// @Param request body TokenRequest true "Token request"
// @Success 200 {object} map[string]interface{} "Token response"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/token [post]
func (c *OAuthController) Token(ctx *gin.Context) {
	var req TokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	var response map[string]interface{}
	var err error

	switch req.GrantType {
	case "authorization_code":
		response, err = c.handleAuthorizationCodeGrant(req)
	case "password":
		response, err = c.handlePasswordGrant(req)
	case "client_credentials":
		response, err = c.handleClientCredentialsGrant(req)
	case "refresh_token":
		response, err = c.handleRefreshTokenGrant(req)
	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Unsupported grant type", "")
		return
	}

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token request failed", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
}

// RefreshToken handles OAuth2 token refresh
// @Summary OAuth2 Refresh Token
// @Description Refresh an OAuth2 access token
// @Tags OAuth2
// @Accept json
// @Produce json
// @Param request body TokenRequest true "Refresh token request"
// @Success 200 {object} map[string]interface{} "Token refreshed"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/refresh [post]
func (c *OAuthController) RefreshToken(ctx *gin.Context) {
	var req TokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	if req.RefreshToken == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Refresh token is required", "")
		return
	}

	accessToken, refreshToken, err := c.oauthService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token refresh failed", err.Error())
		return
	}

	// Generate JWT for the new access token
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate JWT", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"access_token":  jwtToken,
		"refresh_token": refreshToken.ID,
		"token_type":    "Bearer",
		"expires_in":    int64(24 * 60 * 60), // 24 hours in seconds
	})
}

// RevokeToken handles OAuth2 token revocation
// @Summary OAuth2 Revoke Token
// @Description Revoke an OAuth2 access token
// @Tags OAuth2
// @Accept json
// @Produce json
// @Param request body RevokeRequest true "Revoke token request"
// @Success 200 {object} map[string]interface{} "Token revoked"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/revoke [post]
func (c *OAuthController) RevokeToken(ctx *gin.Context) {
	var req RevokeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	err := c.oauthService.RevokeToken(req.Token)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token revocation failed", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Token revoked successfully",
	})
}

// GetUser returns the authenticated user information
// @Summary Get OAuth2 User
// @Description Get authenticated user information via OAuth2
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User "User information"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/user [get]
func (c *OAuthController) GetUser(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	helpers.SuccessResponse(ctx, userModel)
}

// CreateClient creates a new OAuth2 client
// @Summary Create OAuth2 Client
// @Description Create a new OAuth2 client
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ClientRequest true "Client creation request"
// @Success 201 {object} models.OAuthClient "Client created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/clients [post]
func (c *OAuthController) CreateClient(ctx *gin.Context) {
	var req ClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	client, err := c.oauthService.CreateClient(
		req.Name,
		req.RedirectURI,
		&userModel.ID,
		req.IsPersonal,
		req.IsPassword,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create client", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, client)
}

// GetClients returns user's OAuth2 clients
// @Summary Get OAuth2 Clients
// @Description Get user's OAuth2 clients
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} map[string]interface{} "Clients retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/clients [get]
func (c *OAuthController) GetClients(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	clients, err := c.oauthService.GetClients(&userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get clients", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"clients": clients,
		"total":   len(clients),
	})
}

// UpdateClient updates an OAuth2 client
// @Summary Update OAuth2 Client
// @Description Update an OAuth2 client
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Client ID"
// @Param request body ClientRequest true "Client update request"
// @Success 200 {object} models.OAuthClient "Client updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/clients/{id} [put]
func (c *OAuthController) UpdateClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	var req ClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	client, err := c.oauthService.UpdateClient(
		clientID,
		req.Name,
		req.RedirectURI,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update client", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, client)
}

// DeleteClient deletes an OAuth2 client
// @Summary Delete OAuth2 Client
// @Description Delete an OAuth2 client
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Client ID"
// @Success 200 {object} map[string]interface{} "Client deleted"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/clients/{id} [delete]
func (c *OAuthController) DeleteClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	err := c.oauthService.DeleteClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete client", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Client deleted successfully",
	})
}

// GetTokens returns user's OAuth2 access tokens
// @Summary Get OAuth2 Tokens
// @Description Get user's OAuth2 access tokens
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} map[string]interface{} "Tokens retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/tokens [get]
func (c *OAuthController) GetTokens(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	tokens, err := c.oauthService.GetUserTokens(userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get tokens", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"tokens": tokens,
		"total":  len(tokens),
	})
}

// Discovery returns the OpenID Connect discovery document
// @Summary OAuth2 Discovery
// @Description Get OAuth2/OpenID Connect discovery configuration
// @Tags OAuth2
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Discovery configuration"
// @Router /.well-known/openid_configuration [get]
func (c *OAuthController) Discovery(ctx *gin.Context) {
	// Get the base URL from the request
	scheme := "http"
	if ctx.Request.TLS != nil {
		scheme = "https"
	}
	baseURL := scheme + "://" + ctx.Request.Host

	// OAuth2/OpenID Connect discovery configuration
	config := map[string]interface{}{
		"issuer":                        baseURL,
		"authorization_endpoint":        baseURL + "/oauth/authorize",
		"token_endpoint":                baseURL + "/api/v1/oauth/token",
		"userinfo_endpoint":             baseURL + "/api/v1/oauth/user",
		"revocation_endpoint":           baseURL + "/api/v1/oauth/revoke",
		"jwks_uri":                      baseURL + "/.well-known/jwks.json",
		"introspection_endpoint":        baseURL + "/api/v1/oauth/introspect",
		"device_authorization_endpoint": baseURL + "/api/v1/oauth/device",
		"registration_endpoint":         baseURL + "/api/v1/oauth/clients",

		// Supported response types
		"response_types_supported": []string{
			"code",
			"token",
			"id_token",
			"code token",
			"code id_token",
			"token id_token",
			"code token id_token",
		},

		// Supported grant types
		"grant_types_supported": []string{
			"authorization_code",
			"implicit",
			"password",
			"client_credentials",
			"refresh_token",
			"urn:ietf:params:oauth:grant-type:device_code",
		},

		// Supported scopes
		"scopes_supported": []string{
			"openid",
			"profile",
			"email",
			"read",
			"write",
			"admin",
		},

		// Supported authentication methods
		"token_endpoint_auth_methods_supported": []string{
			"client_secret_basic",
			"client_secret_post",
			"private_key_jwt",
			"client_secret_jwt",
		},

		// PKCE support
		"code_challenge_methods_supported": []string{
			"plain",
			"S256",
		},

		// Subject types
		"subject_types_supported": []string{
			"public",
			"pairwise",
		},

		// ID Token signing algorithms
		"id_token_signing_alg_values_supported": []string{
			"RS256",
			"HS256",
		},

		// Claims supported
		"claims_supported": []string{
			"iss",
			"sub",
			"aud",
			"exp",
			"iat",
			"auth_time",
			"nonce",
			"email",
			"email_verified",
			"name",
			"given_name",
			"family_name",
			"picture",
			"locale",
		},

		// Additional features
		"request_parameter_supported":           true,
		"request_uri_parameter_supported":       false,
		"require_request_uri_registration":      false,
		"claims_parameter_supported":            true,
		"frontchannel_logout_supported":         true,
		"frontchannel_logout_session_supported": true,
		"backchannel_logout_supported":          true,
		"backchannel_logout_session_supported":  true,
	}

	helpers.SuccessResponse(ctx, config)
}

// GetJWKS returns the JSON Web Key Set for token verification
// @Summary Get JWKS
// @Description Get JSON Web Key Set for token verification
// @Tags OAuth2
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "JWKS"
// @Router /.well-known/jwks.json [get]
func (c *OAuthController) GetJWKS(ctx *gin.Context) {
	jwks, err := c.oauthService.GetJWKS()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get JWKS", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, jwks)
}

// GetScopes returns available OAuth2 scopes with detailed information
// @Summary Get Available Scopes
// @Description Returns all available OAuth2 scopes with detailed information
// @Tags OAuth2
// @Produce json
// @Success 200 {object} map[string]interface{} "Scopes response"
// @Router /api/v1/oauth/scopes [get]
func (c *OAuthController) GetScopes(ctx *gin.Context) {
	categories := c.oauthService.GetScopeCategories()
	defaultScopes := c.oauthService.GetDefaultScopes()

	// Group scopes by category
	scopesByCategory := make(map[string][]*oauth.ScopeDefinition)
	for _, category := range categories {
		scopes := make([]*oauth.ScopeDefinition, 0)

		// Get all scopes for this category
		allScopes := c.oauthService.GetAvailableScopes()
		for _, scopeName := range allScopes {
			if scopeDef, err := c.oauthService.GetScopeDefinitions([]string{scopeName}); err == nil && len(scopeDef) > 0 {
				if scopeDef[0].Category == category.Name {
					scopes = append(scopes, scopeDef[0])
				}
			}
		}

		scopesByCategory[category.Name] = scopes
	}

	helpers.SuccessResponse(ctx, gin.H{
		"categories":         categories,
		"default_scopes":     defaultScopes,
		"scopes_by_category": scopesByCategory,
	})
}

// RequestIncrementalAuth handles incremental authorization requests
// @Summary Request Incremental Authorization
// @Description Request additional OAuth2 scopes for an existing authorization
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body IncrementalAuthRequest true "Incremental authorization request"
// @Success 200 {object} map[string]interface{} "Incremental authorization response"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/incremental [post]
func (c *OAuthController) RequestIncrementalAuth(ctx *gin.Context) {
	var req IncrementalAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Check incremental authorization
	response, err := c.oauthService.RequestIncrementalAuthorization(&oauth.IncrementalAuthorizationRequest{
		UserID:          userModel.ID,
		ClientID:        req.ClientID,
		RequestedScopes: req.RequestedScopes,
		IncludeGranted:  req.IncludeGranted,
	})

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to process incremental authorization", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
}

// GrantIncrementalScopes grants additional scopes after user consent
// @Summary Grant Incremental Scopes
// @Description Grant additional OAuth2 scopes to an existing authorization
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param client_id formData string true "Client ID"
// @Param scopes formData string true "Space-separated list of scopes"
// @Success 200 {object} map[string]interface{} "Scopes granted successfully"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/grant-scopes [post]
func (c *OAuthController) GrantIncrementalScopes(ctx *gin.Context) {
	clientID := ctx.PostForm("client_id")
	scopesStr := ctx.PostForm("scopes")

	if clientID == "" || scopesStr == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing required parameters", "client_id and scopes are required")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	scopes := strings.Fields(scopesStr)

	// Grant incremental scopes
	token, err := c.oauthService.GrantIncrementalScopes(userModel.ID, clientID, scopes)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to grant scopes", err.Error())
		return
	}

	// Generate JWT for the new token
	jwt, err := c.oauthService.GenerateJWT(token)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate JWT", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"access_token": jwt,
		"token_type":   "Bearer",
		"expires_in":   3600,
		"scope":        strings.Join(token.GetScopes(), " "),
		"granted_at":   token.CreatedAt,
	})
}

// CheckScopeUpgrade checks if a request requires scope upgrade
// @Summary Check Scope Upgrade
// @Description Check if a token request requires additional user consent for scope upgrade
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param client_id query string true "Client ID"
// @Param scope query string true "Requested scopes"
// @Success 200 {object} map[string]interface{} "Scope upgrade check result"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/check-upgrade [get]
func (c *OAuthController) CheckScopeUpgrade(ctx *gin.Context) {
	clientID := ctx.Query("client_id")
	scopeStr := ctx.Query("scope")

	if clientID == "" || scopeStr == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing required parameters", "client_id and scope are required")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	requestedScopes := strings.Fields(scopeStr)

	// Check scope upgrade
	response, err := c.oauthService.CheckScopeUpgrade(userModel.ID, clientID, requestedScopes)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check scope upgrade", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
}

// Authorize handles OAuth2 authorization requests with PKCE support
// @Summary OAuth2 Authorization with PKCE
// @Description Handle OAuth2 authorization requests with PKCE support
// @Tags OAuth2
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param response_type query string true "Response type" Enums(code,token)
// @Param client_id query string true "Client ID"
// @Param redirect_uri query string true "Redirect URI"
// @Param scope query string false "Requested scopes"
// @Param state query string false "State parameter"
// @Param code_challenge query string false "PKCE code challenge"
// @Param code_challenge_method query string false "PKCE code challenge method" Enums(plain,S256)
// @Success 302 {string} string "Redirect to authorization page"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /oauth/authorize [get]
func (c *OAuthController) AuthorizeGET(ctx *gin.Context) {
	// Extract query parameters
	responseType := ctx.Query("response_type")
	clientID := ctx.Query("client_id")
	redirectURI := ctx.Query("redirect_uri")
	scope := ctx.Query("scope")
	state := ctx.Query("state")
	codeChallenge := ctx.Query("code_challenge")
	codeChallengeMethod := ctx.Query("code_challenge_method")
	incremental := ctx.Query("incremental") == "true"

	// Validate required parameters
	if responseType == "" || clientID == "" || redirectURI == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing required parameters", "response_type, client_id, and redirect_uri are required")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		// Redirect to login page with return URL
		loginURL := "/auth/login?redirect_to=" + ctx.Request.URL.String()
		ctx.Redirect(http.StatusFound, loginURL)
		return
	}

	userModel := user.(*models.User)

	// Validate client
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		// Redirect back to client with error
		errorURL := redirectURI + "?error=invalid_client"
		if state != "" {
			errorURL += "&state=" + state
		}
		ctx.Redirect(http.StatusFound, errorURL)
		return
	}

	// Parse scopes for display
	scopeList := strings.Fields(scope)

	// Check if this is an incremental authorization request
	var authResponse *oauth.IncrementalAuthorizationResponse
	if incremental && len(scopeList) > 0 {
		authResponse, err = c.oauthService.CheckScopeUpgrade(userModel.ID, clientID, scopeList)
		if err != nil {
			// Redirect back to client with error
			errorURL := redirectURI + "?error=server_error"
			if state != "" {
				errorURL += "&state=" + state
			}
			ctx.Redirect(http.StatusFound, errorURL)
			return
		}

		// If no new scopes are required, auto-approve
		if !authResponse.RequiresConsent {
			// Grant the scopes and redirect back
			_, err := c.oauthService.GrantIncrementalScopes(userModel.ID, clientID, authResponse.NewScopes)
			if err != nil {
				errorURL := redirectURI + "?error=server_error"
				if state != "" {
					errorURL += "&state=" + state
				}
				ctx.Redirect(http.StatusFound, errorURL)
				return
			}

			// Create authorization code for the incremental scopes
			var authCode *models.OAuthAuthCode
			if codeChallenge != "" {
				authCode, err = c.oauthService.CreateAuthorizationCodeWithPKCE(
					userModel.ID, clientID, scopeList, codeChallenge, codeChallengeMethod, nil)
			} else {
				authCode, err = c.oauthService.CreateAuthorizationCode(
					userModel.ID, clientID, scopeList, nil)
			}

			if err != nil {
				errorURL := redirectURI + "?error=server_error"
				if state != "" {
					errorURL += "&state=" + state
				}
				ctx.Redirect(http.StatusFound, errorURL)
				return
			}

			successURL := redirectURI + "?code=" + authCode.ID
			if state != "" {
				successURL += "&state=" + state
			}
			ctx.Redirect(http.StatusFound, successURL)
			return
		}

		// Only show consent for new scopes
		scopeList = authResponse.NewScopes
	}

	// Get detailed scope definitions
	scopeDefinitions, err := c.oauthService.GetScopeDefinitions(scopeList)
	if err != nil {
		// If some scopes are invalid, create basic definitions
		scopeDefinitions = make([]*oauth.ScopeDefinition, 0, len(scopeList))
		for _, scopeName := range scopeList {
			scopeDefinitions = append(scopeDefinitions, &oauth.ScopeDefinition{
				Name:        scopeName,
				DisplayName: scopeName,
				Description: "Access to " + scopeName,
				Category:    "general",
				Icon:        "key",
			})
		}
	}

	// Get scope categories for better organization
	categories := c.oauthService.GetScopeCategories()

	// Group scopes by category
	scopesByCategory := make(map[string][]*oauth.ScopeDefinition)
	for _, category := range categories {
		scopesByCategory[category.Name] = make([]*oauth.ScopeDefinition, 0)
	}

	for _, scopeDef := range scopeDefinitions {
		if _, exists := scopesByCategory[scopeDef.Category]; !exists {
			scopesByCategory[scopeDef.Category] = make([]*oauth.ScopeDefinition, 0)
		}
		scopesByCategory[scopeDef.Category] = append(scopesByCategory[scopeDef.Category], scopeDef)
	}

	// Show consent screen
	ctx.HTML(http.StatusOK, "oauth/consent.html", gin.H{
		"client":                client,
		"user":                  userModel,
		"scopes":                scopeList,
		"scope_definitions":     scopeDefinitions,
		"scope_categories":      categories,
		"scopes_by_category":    scopesByCategory,
		"response_type":         responseType,
		"client_id":             clientID,
		"redirect_uri":          redirectURI,
		"scope":                 scope,
		"state":                 state,
		"code_challenge":        codeChallenge,
		"code_challenge_method": codeChallengeMethod,
		"incremental":           incremental,
		"is_incremental":        incremental,
		"granted_scopes": func() []string {
			if authResponse != nil {
				return authResponse.GrantedScopes
			} else {
				return []string{}
			}
		}(),
	})
}

// AuthorizePOST handles OAuth2 authorization consent form submission
// @Summary OAuth2 Authorization Consent
// @Description Handle OAuth2 authorization consent form submission
// @Tags OAuth2
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Security BearerAuth
// @Param response_type formData string true "Response type" Enums(code,token)
// @Param client_id formData string true "Client ID"
// @Param redirect_uri formData string true "Redirect URI"
// @Param scope formData string false "Requested scopes"
// @Param state formData string false "State parameter"
// @Param code_challenge formData string false "PKCE code challenge"
// @Param code_challenge_method formData string false "PKCE code challenge method" Enums(plain,S256)
// @Param action formData string true "User action" Enums(authorize,deny)
// @Success 302 {string} string "Redirect to client with authorization code"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /oauth/authorize [post]
func (c *OAuthController) AuthorizePOST(ctx *gin.Context) {
	// Get form values
	responseType := ctx.PostForm("response_type")
	clientID := ctx.PostForm("client_id")
	redirectURI := ctx.PostForm("redirect_uri")
	scope := ctx.PostForm("scope")
	state := ctx.PostForm("state")
	codeChallenge := ctx.PostForm("code_challenge")
	codeChallengeMethod := ctx.PostForm("code_challenge_method")
	action := ctx.PostForm("action")

	// Validate required parameters
	if responseType == "" || clientID == "" || redirectURI == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Missing required parameters", "response_type, client_id, and redirect_uri are required")
		return
	}

	// Check if user denied authorization
	if action == "deny" {
		// Redirect back to client with error
		errorURL := redirectURI + "?error=access_denied"
		if state != "" {
			errorURL += "&state=" + state
		}
		ctx.Redirect(http.StatusFound, errorURL)
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Validate client
	_, err := c.oauthService.GetClient(clientID)
	if err != nil {
		// Redirect back to client with error
		errorURL := redirectURI + "?error=invalid_client"
		if state != "" {
			errorURL += "&state=" + state
		}
		ctx.Redirect(http.StatusFound, errorURL)
		return
	}

	// Parse scopes
	var scopes []string
	if scope != "" {
		scopes = strings.Fields(scope)
	}

	// Create authorization code with PKCE support
	var authCode *models.OAuthAuthCode

	if codeChallenge != "" {
		// Use PKCE if code challenge is provided
		authCode, err = c.oauthService.CreateAuthorizationCodeWithPKCE(
			userModel.ID,
			clientID,
			scopes,
			codeChallenge,
			codeChallengeMethod,
			nil, // Use default expiration
		)
	} else {
		// Traditional authorization code flow
		authCode, err = c.oauthService.CreateAuthorizationCode(
			userModel.ID,
			clientID,
			scopes,
			nil, // Use default expiration
		)
	}

	if err != nil {
		// Redirect back to client with error
		errorURL := redirectURI + "?error=server_error"
		if state != "" {
			errorURL += "&state=" + state
		}
		ctx.Redirect(http.StatusFound, errorURL)
		return
	}

	// Build successful redirect URL
	successURL := redirectURI + "?code=" + authCode.ID
	if state != "" {
		successURL += "&state=" + state
	}

	ctx.Redirect(http.StatusFound, successURL)
}

// Introspect handles OAuth2 token introspection
// @Summary OAuth2 Token Introspection
// @Description Introspect an OAuth2 token
// @Tags OAuth2
// @Accept json
// @Produce json
// @Param token formData string true "Token to introspect"
// @Param token_type_hint formData string false "Token type hint"
// @Success 200 {object} map[string]interface{} "Token introspection result"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Router /api/v1/oauth/introspect [post]
func (c *OAuthController) Introspect(ctx *gin.Context) {
	token := ctx.PostForm("token")
	if token == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token is required", "")
		return
	}

	introspection, err := c.oauthService.IntrospectToken(token)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token introspection failed", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, introspection)
}

// Helper methods for different grant types

func (c *OAuthController) handleAuthorizationCodeGrant(req TokenRequest) (map[string]interface{}, error) {
	var accessToken *models.OAuthAccessToken
	var refreshToken *models.OAuthRefreshToken
	var err error

	if req.CodeVerifier != "" {
		// Use PKCE flow if code verifier is provided
		accessToken, refreshToken, err = c.oauthService.ExchangeAuthorizationCodeWithPKCE(
			req.Code,
			req.ClientID,
			req.CodeVerifier,
		)
	} else {
		// Traditional flow with client secret
		accessToken, refreshToken, err = c.oauthService.ExchangeAuthorizationCode(
			req.Code,
			req.ClientID,
			req.ClientSecret,
		)
	}

	if err != nil {
		return nil, err
	}

	// Generate JWT for the access token
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"access_token":  jwtToken,
		"refresh_token": refreshToken.ID,
		"token_type":    "Bearer",
		"expires_in":    int64(24 * 60 * 60), // 24 hours in seconds
	}, nil
}

func (c *OAuthController) handlePasswordGrant(req TokenRequest) (map[string]interface{}, error) {
	// Validate client credentials
	client, err := c.oauthService.ValidateClient(req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, err
	}

	// Authenticate user using Login method
	loginReq := &services.LoginRequest{
		Email:    req.Username,
		Password: req.Password,
	}
	user, err := c.userService.Login(loginReq)
	if err != nil {
		return nil, err
	}

	// Parse scopes
	var scopes []string
	if req.Scope != "" {
		scopes = strings.Fields(req.Scope)
	}

	// Create access token
	accessToken, err := c.oauthService.CreateAccessToken(&user.ID, client.ID, "Password Grant Token", scopes, nil)
	if err != nil {
		return nil, err
	}

	// Create refresh token
	refreshToken, err := c.oauthService.CreateRefreshToken(accessToken.ID, nil)
	if err != nil {
		return nil, err
	}

	// Generate JWT
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"access_token":  jwtToken,
		"refresh_token": refreshToken.ID,
		"token_type":    "Bearer",
		"expires_in":    int64(24 * 60 * 60), // 24 hours in seconds
	}, nil
}

func (c *OAuthController) handleClientCredentialsGrant(req TokenRequest) (map[string]interface{}, error) {
	// Validate client credentials
	client, err := c.oauthService.ValidateClient(req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, err
	}

	// Parse scopes
	var scopes []string
	if req.Scope != "" {
		scopes = strings.Fields(req.Scope)
	}

	// Create access token (no user ID for client credentials)
	accessToken, err := c.oauthService.CreateAccessToken(nil, client.ID, "Client Credentials Token", scopes, nil)
	if err != nil {
		return nil, err
	}

	// Generate JWT
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"access_token": jwtToken,
		"token_type":   "Bearer",
		"expires_in":   int64(24 * 60 * 60), // 24 hours in seconds
	}, nil
}

func (c *OAuthController) handleRefreshTokenGrant(req TokenRequest) (map[string]interface{}, error) {
	accessToken, refreshToken, err := c.oauthService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	// Generate JWT for the new access token
	jwtToken, err := c.oauthService.GenerateJWT(accessToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"access_token":  jwtToken,
		"refresh_token": refreshToken.ID,
		"token_type":    "Bearer",
		"expires_in":    int64(24 * 60 * 60), // 24 hours in seconds
	}, nil
}

// GetOpenIDConfiguration returns the OpenID Connect discovery document
// @Summary Get OpenID Connect Discovery Document
// @Description Get the OpenID Connect discovery document
// @Tags OpenID Connect
// @Produce json
// @Success 200 {object} oauth.OpenIDConfiguration
// @Router /.well-known/openid_configuration [get]
func (c *OAuthController) GetOpenIDConfiguration(ctx *gin.Context) {
	baseURL := "https://" + ctx.Request.Host
	if ctx.Request.TLS == nil {
		baseURL = "http://" + ctx.Request.Host
	}

	oidcService := oauth.NewOpenIDConnectService(c.oauthService.(*oauth.OAuthService), baseURL)
	config := oidcService.GetDiscoveryDocument(baseURL)

	helpers.SuccessResponse(ctx, config)
}

// GetUserInfo returns user information for the UserInfo endpoint
// @Summary Get User Info
// @Description Get user information using an access token
// @Tags OpenID Connect
// @Security BearerAuth
// @Produce json
// @Success 200 {object} oauth.UserInfoResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /oauth/userinfo [get]
func (c *OAuthController) GetUserInfo(ctx *gin.Context) {
	// Get access token from Authorization header
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Missing or invalid authorization header", "")
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// Validate the JWT token
	token, err := c.oauthService.ValidateJWT(tokenString)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid access token", err.Error())
		return
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid token claims", "")
		return
	}

	// Get token ID from JWT
	tokenID, ok := claims["jti"].(string)
	if !ok {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid token ID", "")
		return
	}

	// Get access token from database
	accessToken, err := c.oauthService.GetAccessToken(tokenID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Access token not found", err.Error())
		return
	}

	// Check if token is revoked or expired
	if accessToken.Revoked || !accessToken.IsValid() {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Access token is revoked or expired", "")
		return
	}

	// Check if token has required scopes
	scopes := accessToken.GetScopes()
	hasOpenIDScope := false
	for _, scope := range scopes {
		if scope == "openid" {
			hasOpenIDScope = true
			break
		}
	}
	if !hasOpenIDScope {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Token does not have required 'openid' scope", "")
		return
	}

	// Get requested claims from query parameters
	requestedClaims := []string{}
	if claimsParam := ctx.Query("claims"); claimsParam != "" {
		requestedClaims = strings.Split(claimsParam, ",")
	}

	// Create OpenID Connect service and get user info
	baseURL := "https://" + ctx.Request.Host
	if ctx.Request.TLS == nil {
		baseURL = "http://" + ctx.Request.Host
	}

	oidcService := oauth.NewOpenIDConnectService(c.oauthService.(*oauth.OAuthService), baseURL)
	userInfo, err := oidcService.GetUserInfo(accessToken, requestedClaims)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user info", err.Error())
		return
	}

	// Merge custom claims into the response
	response := make(map[string]interface{})

	// Marshal and unmarshal to convert struct to map
	userInfoBytes, _ := json.Marshal(userInfo)
	json.Unmarshal(userInfoBytes, &response)

	// Add custom claims
	for key, value := range userInfo.CustomClaims {
		response[key] = value
	}

	helpers.SuccessResponse(ctx, response)
}
