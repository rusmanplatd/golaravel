package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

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

// Authorize handles OAuth2 authorization requests
// @Summary OAuth2 Authorization
// @Description Handle OAuth2 authorization code flow
// @Tags OAuth2
// @Accept json
// @Produce json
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

	// Generate authorization code
	authCode, err := c.oauthService.GenerateAuthorizationCode(
		req.ClientID,
		userModel.ID,
		req.RedirectURI,
		req.Scope,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate authorization code", err.Error())
		return
	}

	// Build redirect URL
	redirectURL := req.RedirectURI + "?code=" + authCode
	if req.State != "" {
		redirectURL += "&state=" + req.State
	}

	helpers.SuccessResponse(ctx, gin.H{
		"redirect_url": redirectURL,
		"code":         authCode,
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

	response, err := c.oauthService.RefreshToken(req.RefreshToken)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token refresh failed", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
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
		req.Scopes,
		userModel.ID,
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

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	clients, total, err := c.oauthService.GetUserClients(userModel.ID, page, limit)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get clients", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"clients": clients,
		"total":   total,
		"page":    page,
		"limit":   limit,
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
// @Failure 404 {object} map[string]interface{} "Client not found"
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

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	client, err := c.oauthService.UpdateClient(clientID, userModel.ID, req.Name, req.RedirectURI, req.Scopes)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
			return
		}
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
// @Failure 404 {object} map[string]interface{} "Client not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/oauth/clients/{id} [delete]
func (c *OAuthController) DeleteClient(ctx *gin.Context) {
	clientID := ctx.Param("id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	err := c.oauthService.DeleteClient(clientID, userModel.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete client", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Client deleted successfully",
	})
}

// GetTokens returns user's OAuth2 tokens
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

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	tokens, total, err := c.oauthService.GetUserTokens(userModel.ID, page, limit)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get tokens", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"tokens": tokens,
		"total":  total,
		"page":   page,
		"limit":  limit,
	})
}

// Helper methods for different grant types

func (c *OAuthController) handleAuthorizationCodeGrant(req TokenRequest) (map[string]interface{}, error) {
	return c.oauthService.ExchangeAuthorizationCode(
		req.Code,
		req.ClientID,
		req.ClientSecret,
		req.RedirectURI,
	)
}

func (c *OAuthController) handlePasswordGrant(req TokenRequest) (map[string]interface{}, error) {
	return c.oauthService.PasswordGrant(
		req.Username,
		req.Password,
		req.ClientID,
		req.ClientSecret,
		req.Scope,
	)
}

func (c *OAuthController) handleClientCredentialsGrant(req TokenRequest) (map[string]interface{}, error) {
	return c.oauthService.ClientCredentialsGrant(
		req.ClientID,
		req.ClientSecret,
		req.Scope,
	)
}

func (c *OAuthController) handleRefreshTokenGrant(req TokenRequest) (map[string]interface{}, error) {
	return c.oauthService.RefreshToken(req.RefreshToken)
}
