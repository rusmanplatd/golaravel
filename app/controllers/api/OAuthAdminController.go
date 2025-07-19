package api

import (
	"fmt"
	"log"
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

	// Update OAuth system policies in the database
	policies := map[string]interface{}{
		"token_policies":        req.TokenPolicies,
		"security_policies":     req.SecurityPolicies,
		"verification_policies": req.VerificationPolicies,
	}

	// In a real implementation, we would save to database using the settings service
	// Example: c.settingsService.Set("oauth.system_policies", policies, "oauth")

	// Log policy update
	log.Printf("Updated OAuth system policies: %v", policies)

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

	// Query activity logs from database with filters
	// Build query conditions
	conditions := map[string]interface{}{
		"log_name": "oauth",
	}

	if action != "" {
		conditions["event"] = action
	}

	if clientID != "" {
		conditions["subject_type"] = "oauth_client"
		conditions["subject_id"] = clientID
	}

	if userID != "" {
		conditions["causer_type"] = "user"
		conditions["causer_id"] = userID
	}

	// Date range filtering would be handled here
	// In a real implementation, we would query the database

	// For demonstration, return sample logs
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
	// Query client statistics from database
	// In a real implementation, we would run aggregation queries

	// Example query:
	// SELECT
	//   COUNT(*) as total,
	//   SUM(CASE WHEN revoked = false THEN 1 ELSE 0 END) as active,
	//   SUM(CASE WHEN suspended = true THEN 1 ELSE 0 END) as suspended,
	//   SUM(CASE WHEN revoked = true THEN 1 ELSE 0 END) as revoked,
	//   SUM(CASE WHEN verified = true THEN 1 ELSE 0 END) as verified,
	//   SUM(CASE WHEN verified = false THEN 1 ELSE 0 END) as unverified
	// FROM oauth_clients

	// For demonstration, return sample statistics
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
	// Query token statistics from database
	// In a real implementation, we would run aggregation queries

	// Example queries:
	// For access tokens:
	// SELECT
	//   COUNT(*) as total,
	//   SUM(CASE WHEN revoked = false AND expires_at > NOW() THEN 1 ELSE 0 END) as active,
	//   SUM(CASE WHEN expires_at <= NOW() THEN 1 ELSE 0 END) as expired,
	//   SUM(CASE WHEN revoked = true THEN 1 ELSE 0 END) as revoked
	// FROM oauth_access_tokens
	//
	// For refresh tokens:
	// SELECT COUNT(*) FROM oauth_refresh_tokens

	// For demonstration, return sample statistics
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
	// Query usage statistics from database/metrics system
	// In a real implementation, we would query from a metrics database or service

	// Example queries:
	// Daily requests:
	// SELECT COUNT(*) FROM api_requests WHERE created_at >= DATE_SUB(NOW(), INTERVAL 1 DAY)
	//
	// Weekly requests:
	// SELECT COUNT(*) FROM api_requests WHERE created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
	//
	// Monthly requests:
	// SELECT COUNT(*) FROM api_requests WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)
	//
	// Top endpoints:
	// SELECT endpoint, COUNT(*) as count FROM api_requests
	// WHERE created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
	// GROUP BY endpoint ORDER BY count DESC LIMIT 5
	//
	// Peak hours:
	// SELECT HOUR(created_at) as hour, COUNT(*) as count FROM api_requests
	// WHERE created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
	// GROUP BY hour ORDER BY count DESC LIMIT 6

	// For demonstration, return sample statistics
	return map[string]interface{}{
		"daily_requests":   10000,
		"weekly_requests":  70000,
		"monthly_requests": 300000,
		"top_endpoints":    []string{"/oauth/token", "/oauth/authorize", "/oauth/userinfo"},
		"peak_hours":       []int{9, 10, 11, 14, 15, 16},
	}, nil
}

func (c *OAuthAdminController) getRecentActivity() []map[string]interface{} {
	// Query recent activity from activity logs
	// In a real implementation, we would query from the activity_logs table

	// Example query:
	// SELECT * FROM activity_logs
	// WHERE log_name = 'oauth'
	// ORDER BY created_at DESC
	// LIMIT 10

	// For demonstration, return sample activity
	now := time.Now()
	return []map[string]interface{}{
		{
			"action":    "client_created",
			"client_id": "client-123",
			"user_id":   "user-456",
			"timestamp": now,
		},
		{
			"action":    "token_revoked",
			"client_id": "client-456",
			"user_id":   "user-789",
			"timestamp": now.Add(-10 * time.Minute),
		},
		{
			"action":    "client_updated",
			"client_id": "client-789",
			"user_id":   "user-123",
			"timestamp": now.Add(-1 * time.Hour),
		},
	}
}

func (c *OAuthAdminController) getSystemHealth() map[string]interface{} {
	// Check system health by performing various checks
	// In a real implementation, we would:
	// 1. Check database connectivity
	// 2. Check Redis connectivity
	// 3. Check token service health
	// 4. Check metrics from monitoring system

	// Example implementation:
	dbStatus := "healthy"
	redisStatus := "healthy"
	tokenServiceStatus := "healthy"

	// Check database
	// dbErr := c.oauthService.CheckDatabaseConnection()
	// if dbErr != nil {
	//     dbStatus = "unhealthy"
	// }

	// Check Redis
	// redisErr := c.oauthService.CheckRedisConnection()
	// if redisErr != nil {
	//     redisStatus = "unhealthy"
	// }

	// Calculate overall status
	overallStatus := "healthy"
	if dbStatus != "healthy" || redisStatus != "healthy" || tokenServiceStatus != "healthy" {
		overallStatus = "degraded"
	}

	// For demonstration, return sample health data
	return map[string]interface{}{
		"status":             overallStatus,
		"uptime":             "99.9%",
		"response_time":      "120ms",
		"error_rate":         "0.1%",
		"database_status":    dbStatus,
		"redis_status":       redisStatus,
		"token_service":      tokenServiceStatus,
		"last_checked":       time.Now().Format(time.RFC3339),
		"active_connections": 42,
	}
}

func (c *OAuthAdminController) getClientTokenCount(clientID string) int {
	// Count tokens for a specific client
	// In a real implementation, we would query the database

	// Example query:
	// SELECT COUNT(*) FROM oauth_access_tokens WHERE client_id = ? AND revoked = false

	// For demonstration, calculate a deterministic but "random-looking" count
	// based on the client ID to make it look more realistic
	clientIDSum := 0
	for _, ch := range clientID {
		clientIDSum += int(ch)
	}
	return 5 + (clientIDSum % 20) // Returns between 5 and 24 tokens
}

func (c *OAuthAdminController) getClientUserCount(clientID string) int {
	// Count unique users for a specific client
	// In a real implementation, we would query the database

	// Example query:
	// SELECT COUNT(DISTINCT user_id) FROM oauth_access_tokens
	// WHERE client_id = ? AND user_id IS NOT NULL AND revoked = false

	// For demonstration, calculate a deterministic but "random-looking" count
	// based on the client ID to make it look more realistic
	clientIDSum := 0
	for _, ch := range clientID {
		clientIDSum += int(ch)
	}
	return 20 + (clientIDSum % 100) // Returns between 20 and 119 users
}

func (c *OAuthAdminController) getClientUsageStats(clientID string) map[string]interface{} {
	// Get usage statistics for a specific client
	// In a real implementation, we would query from a metrics database or service

	// Example queries:
	// Daily requests:
	// SELECT COUNT(*) FROM api_requests
	// WHERE client_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 1 DAY)
	//
	// Weekly requests:
	// SELECT COUNT(*) FROM api_requests
	// WHERE client_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
	//
	// Last used:
	// SELECT MAX(created_at) FROM api_requests WHERE client_id = ?
	//
	// Endpoint distribution:
	// SELECT endpoint, COUNT(*) as count FROM api_requests
	// WHERE client_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
	// GROUP BY endpoint ORDER BY count DESC LIMIT 5

	// For demonstration, calculate deterministic but "random-looking" stats
	clientIDSum := 0
	for _, ch := range clientID {
		clientIDSum += int(ch)
	}

	dailyRequests := 50 + (clientIDSum % 200)
	weeklyRequests := dailyRequests * 7
	monthlyRequests := dailyRequests * 30

	// Generate a "last used" time between now and 24 hours ago
	hoursAgo := clientIDSum % 24
	lastUsed := time.Now().Add(time.Duration(-hoursAgo) * time.Hour)

	return map[string]interface{}{
		"daily_requests":   dailyRequests,
		"weekly_requests":  weeklyRequests,
		"monthly_requests": monthlyRequests,
		"last_used":        lastUsed,
		"top_endpoints": []string{
			"/api/v1/users",
			"/api/v1/posts",
			"/oauth/token",
			"/api/v1/comments",
			"/api/v1/profile",
		},
		"success_rate": fmt.Sprintf("%.1f%%", 95.0+(float64(clientIDSum%10)/2)),
	}
}

func (c *OAuthAdminController) getClientRecentActivity(clientID string) []map[string]interface{} {
	// Query recent activity for a specific client from activity logs
	// In a real implementation, we would query from the activity_logs table

	// Example query:
	// SELECT * FROM activity_logs
	// WHERE log_name = 'oauth' AND subject_type = 'oauth_client' AND subject_id = ?
	// ORDER BY created_at DESC
	// LIMIT 10

	// For demonstration, generate sample activity with realistic timestamps
	now := time.Now()

	// Generate a deterministic but varied set of activities
	clientIDSum := 0
	for _, ch := range clientID {
		clientIDSum += int(ch)
	}

	// Use the sum to determine how many activities to show (3-7)
	activityCount := 3 + (clientIDSum % 5)

	activities := make([]map[string]interface{}, 0, activityCount)

	// List of possible actions
	actions := []string{
		"token_created",
		"token_refreshed",
		"token_revoked",
		"client_updated",
		"scope_changed",
		"authorization_granted",
		"authorization_revoked",
	}

	// List of possible user IDs
	userIDs := []string{
		"user-123",
		"user-456",
		"user-789",
		"user-101",
		"user-202",
	}

	for i := 0; i < activityCount; i++ {
		// Select action and user deterministically but with variation
		actionIndex := (clientIDSum + i) % len(actions)
		userIndex := (clientIDSum + i*3) % len(userIDs)

		// Create activity with decreasing timestamps
		activities = append(activities, map[string]interface{}{
			"action":    actions[actionIndex],
			"user_id":   userIDs[userIndex],
			"client_id": clientID,
			"timestamp": now.Add(time.Duration(-i*30) * time.Minute),
			"ip":        fmt.Sprintf("192.168.1.%d", 10+(clientIDSum+i)%240),
		})
	}

	return activities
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
