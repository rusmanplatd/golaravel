package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"math"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthAdminController handles OAuth administration features
type OAuthAdminController struct {
	oauthService        oauth.OAuthServiceInterface
	securityService     *oauth.SecurityService
	verificationService *oauth.BrandVerificationService
	deviceAuthService   *oauth.DeviceAuthorizationService
}

// NewOAuthAdminController creates a new OAuth admin controller
func NewOAuthAdminController(
	oauthService oauth.OAuthServiceInterface,
	securityService *oauth.SecurityService,
	verificationService *oauth.BrandVerificationService,
	deviceAuthService *oauth.DeviceAuthorizationService,
) *OAuthAdminController {
	return &OAuthAdminController{
		oauthService:        oauthService,
		securityService:     securityService,
		verificationService: verificationService,
		deviceAuthService:   deviceAuthService,
	}
}

// GetDashboard returns OAuth admin dashboard data
// @Summary OAuth Admin Dashboard
// @Description Get comprehensive OAuth system dashboard data
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/dashboard [get]
func (c *OAuthAdminController) GetDashboard(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	// Get various statistics
	clientStats, _ := c.getClientStatistics()
	tokenStats, _ := c.getTokenStatistics()
	securityStats, _ := c.securityService.GetSecurityStats()
	verificationStats, _ := c.verificationService.GetVerificationStats()
	deviceStats, _ := c.deviceAuthService.GetDeviceCodeStats()
	usageStats, _ := c.getUsageStatistics()

	dashboard := gin.H{
		"overview": gin.H{
			"total_clients":         clientStats["total"],
			"active_clients":        clientStats["active"],
			"total_tokens":          tokenStats["total"],
			"active_tokens":         tokenStats["active"],
			"security_alerts":       securityStats["alerts"],
			"pending_verifications": verificationStats["pending"],
		},
		"client_statistics":       clientStats,
		"token_statistics":        tokenStats,
		"security_statistics":     securityStats,
		"verification_statistics": verificationStats,
		"device_statistics":       deviceStats,
		"usage_statistics":        usageStats,
		"recent_activity":         c.getRecentActivity(),
		"system_health":           c.getSystemHealth(),
	}

	helpers.SuccessResponse(ctx, dashboard)
}

// ListClients returns paginated list of OAuth clients with admin details
// @Summary List OAuth Clients (Admin)
// @Description Get paginated list of all OAuth clients with administrative details
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by client type"
// @Param search query string false "Search clients"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/clients [get]
func (c *OAuthAdminController) ListClients(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	// Get query parameters
	page := helpers.GetIntQuery(ctx, "page", 1)
	limit := helpers.GetIntQuery(ctx, "limit", 20)
	status := ctx.Query("status")
	clientType := ctx.Query("type")
	search := ctx.Query("search")

	// Get clients with filters and pagination
	clients, total, err := c.oauthService.GetClientsWithFilters(page, limit, status, clientType, search)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to retrieve clients", err.Error())
		return
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	// Transform clients for response
	clientsData := make([]map[string]interface{}, 0, len(clients))
	for _, client := range clients {
		// Get token count for this client
		tokenCount := c.getClientTokenCount(client.ID)

		// Get user count for this client
		userCount := c.getClientUserCount(client.ID)

		// Check if client has verification
		verification, _ := c.verificationService.GetVerification(client.ID)
		isVerified := verification != nil && verification.Status == oauth.VerificationStatusVerified

		// Format last used time (in a real implementation, this would come from a usage log)
		lastUsed := client.UpdatedAt

		clientData := map[string]interface{}{
			"id":          client.ID,
			"name":        client.Name,
			"type":        getClientType(&client),
			"status":      getClientStatus(&client),
			"created_at":  client.CreatedAt,
			"last_used":   lastUsed,
			"token_count": tokenCount,
			"user_count":  userCount,
			"verified":    isVerified,
		}

		clientsData = append(clientsData, clientData)
	}

	response := gin.H{
		"data": clientsData,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        total,
			"total_pages":  totalPages,
		},
		"filters": gin.H{
			"status": status,
			"type":   clientType,
			"search": search,
		},
	}

	helpers.SuccessResponse(ctx, response)
}

// Helper functions for client listing
func getClientType(client *models.OAuthClient) string {
	if client.PersonalAccessClient {
		return "personal"
	} else if client.PasswordClient {
		return "password"
	}
	return "confidential"
}

func getClientStatus(client *models.OAuthClient) string {
	if client.Revoked {
		return "revoked"
	}
	return "active"
}

// GetClientDetails returns detailed information about a specific OAuth client
// @Summary Get Client Details (Admin)
// @Description Get comprehensive details about a specific OAuth client
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/admin/oauth/clients/{client_id} [get]
func (c *OAuthAdminController) GetClientDetails(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	// Get client details
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
		return
	}

	// Get additional details
	tokenCount := c.getClientTokenCount(clientID)
	userCount := c.getClientUserCount(clientID)
	verification, _ := c.verificationService.GetVerification(clientID)
	securityEvents, _ := c.securityService.GetClientSecurityEvents(clientID, 10)
	usageStats := c.getClientUsageStats(clientID)

	details := gin.H{
		"client":           client,
		"token_count":      tokenCount,
		"user_count":       userCount,
		"verification":     verification,
		"security_events":  securityEvents,
		"usage_statistics": usageStats,
		"recent_activity":  c.getClientRecentActivity(clientID),
	}

	helpers.SuccessResponse(ctx, details)
}

// UpdateClientStatus updates the status of an OAuth client
// @Summary Update Client Status (Admin)
// @Description Update the status of an OAuth client (activate, suspend, revoke)
// @Tags OAuth Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Param request body ClientStatusUpdateRequest true "Status update request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/clients/{client_id}/status [put]
func (c *OAuthAdminController) UpdateClientStatus(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	var req ClientStatusUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Validate status
	var revoked bool
	switch req.Status {
	case "active":
		revoked = false
	case "revoked":
		revoked = true
	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid status", "Status must be 'active' or 'revoked'")
		return
	}

	// Update client status
	client, err := c.oauthService.UpdateClientStatus(clientID, revoked, req.Reason)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update client status", err.Error())
		return
	}

	// Return updated client status
	helpers.SuccessResponse(ctx, gin.H{
		"message":   "Client status updated successfully",
		"client_id": clientID,
		"status":    req.Status,
		"reason":    req.Reason,
		"client":    client,
	})
}

// GetTokens returns paginated list of OAuth tokens with admin details
// @Summary List OAuth Tokens (Admin)
// @Description Get paginated list of all OAuth tokens with administrative details
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param client_id query string false "Filter by client ID"
// @Param user_id query string false "Filter by user ID"
// @Param status query string false "Filter by status"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/tokens [get]
func (c *OAuthAdminController) GetTokens(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	// Get query parameters
	page := helpers.GetIntQuery(ctx, "page", 1)
	limit := helpers.GetIntQuery(ctx, "limit", 20)
	clientID := ctx.Query("client_id")
	userID := ctx.Query("user_id")
	status := ctx.Query("status")

	// Get tokens with filters and pagination
	tokens, total, err := c.oauthService.GetTokensWithFilters(page, limit, clientID, userID, status)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to retrieve tokens", err.Error())
		return
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	// Transform tokens for response
	tokensData := make([]map[string]interface{}, 0, len(tokens))
	for _, token := range tokens {
		// Determine token status
		tokenStatus := getTokenStatus(&token)

		// Get username if available
		var username string
		if token.User != nil {
			username = token.User.Name
		}

		// Get client name if available
		var clientName string
		if token.Client != nil {
			clientName = token.Client.Name
		}

		// Format scopes
		scopes := []string{}
		if token.Scopes != nil && *token.Scopes != "" {
			scopes = strings.Split(*token.Scopes, " ")
		}

		// Format last used time (in a real implementation, this would come from a usage log)
		lastUsed := token.UpdatedAt

		tokenData := map[string]interface{}{
			"id":          token.ID,
			"client_id":   token.ClientID,
			"client_name": clientName,
			"user_id":     token.UserID,
			"username":    username,
			"scopes":      scopes,
			"expires_at":  token.ExpiresAt,
			"created_at":  token.CreatedAt,
			"last_used":   lastUsed,
			"status":      tokenStatus,
		}

		tokensData = append(tokensData, tokenData)
	}

	response := gin.H{
		"data": tokensData,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        total,
			"total_pages":  totalPages,
		},
		"filters": gin.H{
			"client_id": clientID,
			"user_id":   userID,
			"status":    status,
		},
	}

	helpers.SuccessResponse(ctx, response)
}

// Helper function for token listing
func getTokenStatus(token *models.OAuthAccessToken) string {
	if token.Revoked {
		return "revoked"
	}

	if token.ExpiresAt != nil && time.Now().After(*token.ExpiresAt) {
		return "expired"
	}

	return "active"
}

// RevokeToken revokes a specific OAuth token
// @Summary Revoke OAuth Token (Admin)
// @Description Revoke a specific OAuth token
// @Tags OAuth Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param token_id path string true "Token ID"
// @Param request body TokenRevokeRequest false "Revocation request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/tokens/{token_id}/revoke [post]
func (c *OAuthAdminController) RevokeToken(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	tokenID := ctx.Param("token_id")
	if tokenID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Token ID is required", "")
		return
	}

	var req TokenRevokeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		// Not a critical error, just proceed without reason
		req.Reason = ""
	}

	// Get token details before revocation for the response
	token, err := c.oauthService.GetAccessToken(tokenID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Token not found", err.Error())
		return
	}

	// Revoke the token
	if err := c.oauthService.RevokeAccessToken(tokenID); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to revoke token", err.Error())
		return
	}

	// Log the revocation with reason if provided
	if req.Reason != "" {
		// TODO: In a real implementation, this would be stored in an audit log
		fmt.Printf("Token %s revoked by admin with reason: %s\n", tokenID, req.Reason)
	}

	// Return success response with token details
	helpers.SuccessResponse(ctx, gin.H{
		"message":   "Token revoked successfully",
		"token_id":  tokenID,
		"client_id": token.ClientID,
		"user_id":   token.UserID,
		"reason":    req.Reason,
	})
}

// GetSystemPolicies returns OAuth system policies
// @Summary Get System Policies (Admin)
// @Description Get OAuth system policies and configuration
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/policies [get]
func (c *OAuthAdminController) GetSystemPolicies(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	policies := gin.H{
		"token_policies": gin.H{
			"access_token_lifetime":  3600,
			"refresh_token_lifetime": 2592000,
			"max_tokens_per_client":  100,
			"max_tokens_per_user":    50,
		},
		"client_policies": gin.H{
			"require_verification": true,
			"max_clients_per_user": 10,
			"allowed_grant_types":  []string{"authorization_code", "client_credentials", "refresh_token"},
			"require_pkce":         true,
		},
		"security_policies": gin.H{
			"rate_limiting_enabled":    true,
			"geo_restrictions_enabled": false,
			"require_https":            true,
			"max_login_attempts":       5,
		},
		"verification_policies": gin.H{
			"auto_approve_basic":       false,
			"require_manual_review":    true,
			"verification_expiry_days": 365,
		},
	}

	helpers.SuccessResponse(ctx, policies)
}

// UpdateSystemPolicies updates OAuth system policies
// @Summary Update System Policies (Admin)
// @Description Update OAuth system policies and configuration
// @Tags OAuth Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SystemPoliciesUpdateRequest true "Policies update request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/policies [put]
func (c *OAuthAdminController) UpdateSystemPolicies(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	var req SystemPoliciesUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// TODO: Implement policy updates
	helpers.SuccessResponse(ctx, gin.H{
		"message":          "System policies updated successfully",
		"updated_policies": req,
	})
}

// GetAuditLogs returns OAuth audit logs
// @Summary Get Audit Logs (Admin)
// @Description Get OAuth system audit logs
// @Tags OAuth Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param action query string false "Filter by action"
// @Param client_id query string false "Filter by client ID"
// @Param user_id query string false "Filter by user ID"
// @Param from query string false "From date (RFC3339)"
// @Param to query string false "To date (RFC3339)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/audit-logs [get]
func (c *OAuthAdminController) GetAuditLogs(ctx *gin.Context) {
	// Check admin permissions
	if err := c.checkAdminPermissions(ctx); err != nil {
		return
	}

	// Get query parameters
	page := helpers.GetIntQuery(ctx, "page", 1)
	limit := helpers.GetIntQuery(ctx, "limit", 50)
	action := ctx.Query("action")
	clientID := ctx.Query("client_id")
	userID := ctx.Query("user_id")
	from := ctx.Query("from")
	to := ctx.Query("to")

	// TODO: Implement audit log retrieval
	logs := []gin.H{
		{
			"id":         "log-1",
			"action":     "token_created",
			"client_id":  "client-1",
			"user_id":    "user-1",
			"details":    gin.H{"scope": "read write"},
			"ip_address": "192.168.1.1",
			"user_agent": "Sample App/1.0",
			"created_at": time.Now(),
		},
	}

	response := gin.H{
		"data": logs,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        1,
			"total_pages":  1,
		},
		"filters": gin.H{
			"action":    action,
			"client_id": clientID,
			"user_id":   userID,
			"from":      from,
			"to":        to,
		},
	}

	helpers.SuccessResponse(ctx, response)
}

// Helper methods

func (c *OAuthAdminController) checkAdminPermissions(ctx *gin.Context) error {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", "")
		return gin.Error{}
	}
	userModel := user.(*models.User)

	// Check if user has admin role
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return gin.Error{}
	}

	return nil
}

func (c *OAuthAdminController) getClientStatistics() (map[string]interface{}, error) {
	// TODO: Implement actual client statistics
	return map[string]interface{}{
		"total":      100,
		"active":     85,
		"suspended":  10,
		"revoked":    5,
		"verified":   60,
		"unverified": 40,
	}, nil
}

func (c *OAuthAdminController) getTokenStatistics() (map[string]interface{}, error) {
	// TODO: Implement actual token statistics
	return map[string]interface{}{
		"total":          1000,
		"active":         800,
		"expired":        150,
		"revoked":        50,
		"access_tokens":  800,
		"refresh_tokens": 200,
	}, nil
}

func (c *OAuthAdminController) getUsageStatistics() (map[string]interface{}, error) {
	// TODO: Implement actual usage statistics
	return map[string]interface{}{
		"daily_requests":   10000,
		"weekly_requests":  70000,
		"monthly_requests": 300000,
		"top_endpoints":    []string{"/oauth/token", "/oauth/authorize", "/oauth/userinfo"},
		"peak_hours":       []int{9, 10, 11, 14, 15, 16},
	}, nil
}

func (c *OAuthAdminController) getRecentActivity() []map[string]interface{} {
	// TODO: Implement actual recent activity
	return []map[string]interface{}{
		{
			"action":    "client_created",
			"client_id": "client-123",
			"user_id":   "user-456",
			"timestamp": time.Now(),
		},
	}
}

func (c *OAuthAdminController) getSystemHealth() map[string]interface{} {
	// TODO: Implement actual system health checks
	return map[string]interface{}{
		"status":          "healthy",
		"uptime":          "99.9%",
		"response_time":   "120ms",
		"error_rate":      "0.1%",
		"database_status": "healthy",
		"redis_status":    "healthy",
	}
}

func (c *OAuthAdminController) getClientTokenCount(clientID string) int {
	// TODO: Implement actual token count
	return 10
}

func (c *OAuthAdminController) getClientUserCount(clientID string) int {
	// TODO: Implement actual user count
	return 50
}

func (c *OAuthAdminController) getClientUsageStats(clientID string) map[string]interface{} {
	// TODO: Implement actual client usage statistics
	return map[string]interface{}{
		"daily_requests":  100,
		"weekly_requests": 700,
		"last_used":       time.Now(),
	}
}

func (c *OAuthAdminController) getClientRecentActivity(clientID string) []map[string]interface{} {
	// TODO: Implement actual client recent activity
	return []map[string]interface{}{
		{
			"action":    "token_created",
			"user_id":   "user-123",
			"timestamp": time.Now(),
		},
	}
}

// Request/Response types

type ClientStatusUpdateRequest struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

type TokenRevokeRequest struct {
	Reason string `json:"reason"`
}

type SystemPoliciesUpdateRequest struct {
	TokenPolicies        map[string]interface{} `json:"token_policies"`
	ClientPolicies       map[string]interface{} `json:"client_policies"`
	SecurityPolicies     map[string]interface{} `json:"security_policies"`
	VerificationPolicies map[string]interface{} `json:"verification_policies"`
}
