package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// BrandVerificationController handles brand verification for OAuth clients
type BrandVerificationController struct {
	verificationService *oauth.BrandVerificationService
	oauthService        oauth.OAuthServiceInterface
}

// NewBrandVerificationController creates a new brand verification controller
func NewBrandVerificationController(
	verificationService *oauth.BrandVerificationService,
	oauthService oauth.OAuthServiceInterface,
) *BrandVerificationController {
	return &BrandVerificationController{
		verificationService: verificationService,
		oauthService:        oauthService,
	}
}

// SubmitVerification submits a new verification request
// @Summary Submit Brand Verification
// @Description Submit a brand verification request for an OAuth client
// @Tags Brand Verification
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Param request body oauth.VerificationRequest true "Verification request"
// @Success 201 {object} oauth.ClientVerification
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/oauth/clients/{client_id}/verification [post]
func (c *BrandVerificationController) SubmitVerification(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}
	userModel := user.(*models.User)

	// Verify client ownership
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
		return
	}

	if client.UserID == nil || *client.UserID != userModel.ID {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Not authorized to verify this client", "")
		return
	}

	// Parse request
	var req oauth.VerificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Validate domain matches client redirect URI
	if err := c.verificationService.ValidateDomain(clientID, req.Domain); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Domain validation failed", err.Error())
		return
	}

	// Submit verification
	verification, err := c.verificationService.SubmitVerification(clientID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "already pending") {
			helpers.ErrorResponse(ctx, http.StatusConflict, "Verification already pending", err.Error())
		} else {
			helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to submit verification", err.Error())
		}
		return
	}

	helpers.SuccessResponse(ctx, verification)
}

// GetVerificationStatus gets the verification status for a client
// @Summary Get Verification Status
// @Description Get the brand verification status for an OAuth client
// @Tags Brand Verification
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Success 200 {object} oauth.ClientVerification
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/oauth/clients/{client_id}/verification [get]
func (c *BrandVerificationController) GetVerificationStatus(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}
	userModel := user.(*models.User)

	// Verify client ownership
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
		return
	}

	if client.UserID == nil || *client.UserID != userModel.ID {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Not authorized to view this client's verification", "")
		return
	}

	// Get verification status
	verification, err := c.verificationService.GetVerification(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "No verification found", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, verification)
}

// VerifyDomain initiates domain verification
// @Summary Verify Domain
// @Description Initiate domain verification for a pending verification request
// @Tags Brand Verification
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/oauth/clients/{client_id}/verification/verify-domain [post]
func (c *BrandVerificationController) VerifyDomain(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}
	userModel := user.(*models.User)

	// Verify client ownership
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
		return
	}

	if client.UserID == nil || *client.UserID != userModel.ID {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Not authorized to verify this client", "")
		return
	}

	// Get verification record
	verification, err := c.verificationService.GetVerification(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "No verification found", err.Error())
		return
	}

	// Verify domain
	if err := c.verificationService.VerifyDomain(verification.ID); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Domain verification failed", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":            "Domain verification initiated successfully",
		"verification_token": verification.VerificationToken,
		"verification_methods": []map[string]interface{}{
			{
				"method":       "dns_txt",
				"description":  "Add a TXT record to your DNS",
				"record_name":  "_golaravel-verification." + verification.Domain,
				"record_value": "golaravel-verification=" + verification.VerificationToken,
			},
			{
				"method":       "html_file",
				"description":  "Upload a verification file to your website",
				"file_path":    "/.well-known/golaravel-verification.txt",
				"file_content": verification.VerificationToken,
			},
			{
				"method":      "meta_tag",
				"description": "Add a meta tag to your website's homepage",
				"tag":         `<meta name="golaravel-verification" content="` + verification.VerificationToken + `">`,
			},
		},
	})
}

// GetVerificationRequirements gets requirements for different verification levels
// @Summary Get Verification Requirements
// @Description Get the requirements for different brand verification levels
// @Tags Brand Verification
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/oauth/verification/requirements [get]
func (c *BrandVerificationController) GetVerificationRequirements(ctx *gin.Context) {
	requirements := map[string]interface{}{
		"basic": map[string]interface{}{
			"level":       "basic",
			"description": "Basic domain verification for simple applications",
			"requirements": []string{
				"Domain ownership verification",
				"Valid website URL",
				"Privacy policy URL",
				"Terms of service URL",
			},
			"max_scopes":      5,
			"allowed_scopes":  []string{"profile", "email", "read"},
			"validity_period": "1 year",
			"review_required": false,
		},
		"standard": map[string]interface{}{
			"level":       "standard",
			"description": "Standard business verification for commercial applications",
			"requirements": []string{
				"Domain ownership verification",
				"Business information",
				"Business license document",
				"Valid website URL",
				"Privacy policy URL",
				"Terms of service URL",
			},
			"max_scopes":      15,
			"allowed_scopes":  []string{"profile", "email", "read", "write", "admin"},
			"validity_period": "2 years",
			"review_required": true,
		},
		"enterprise": map[string]interface{}{
			"level":       "enterprise",
			"description": "Enterprise verification for large-scale applications",
			"requirements": []string{
				"Domain ownership verification",
				"Complete business information",
				"Business license document",
				"Tax documentation",
				"Incorporation certificate",
				"Valid website URL",
				"Privacy policy URL",
				"Terms of service URL",
			},
			"max_scopes":      50,
			"allowed_scopes":  "All scopes",
			"validity_period": "3 years",
			"review_required": true,
		},
	}

	helpers.SuccessResponse(ctx, requirements)
}

// CheckVerificationStatus checks if a client is verified (public endpoint)
// @Summary Check Verification Status
// @Description Check if an OAuth client is verified (public endpoint)
// @Tags Brand Verification
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/oauth/clients/{client_id}/verification/status [get]
func (c *BrandVerificationController) CheckVerificationStatus(ctx *gin.Context) {
	clientID := ctx.Param("client_id")
	if clientID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Client ID is required", "")
		return
	}

	// Check if client exists
	client, err := c.oauthService.GetClient(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Client not found", err.Error())
		return
	}

	// Check verification status
	verified, level, err := c.verificationService.IsClientVerified(clientID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to check verification status", err.Error())
		return
	}

	response := gin.H{
		"client_id":          clientID,
		"client_name":        client.Name,
		"verified":           verified,
		"verification_level": level,
	}

	if verified {
		// Get verification details for verified clients
		verification, err := c.verificationService.GetVerification(clientID)
		if err == nil {
			response["verified_at"] = verification.VerifiedAt
			response["expires_at"] = verification.ExpiresAt
			response["domain"] = verification.Domain
			response["business_name"] = verification.BusinessName
		}
	}

	helpers.SuccessResponse(ctx, response)
}

// Admin endpoints for reviewing verifications

// ListPendingVerifications lists all pending verifications for admin review
// @Summary List Pending Verifications (Admin)
// @Description List all pending brand verifications for admin review
// @Tags Brand Verification Admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param status query string false "Filter by status"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/verifications [get]
func (c *BrandVerificationController) ListPendingVerifications(ctx *gin.Context) {
	// Check admin permissions
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}
	userModel := user.(*models.User)

	// Check if user has admin role
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return
	}

	// Get query parameters
	page := helpers.GetIntQuery(ctx, "page", 1)
	limit := helpers.GetIntQuery(ctx, "limit", 20)
	status := ctx.Query("status")

	// Fetch verifications with pagination
	verifications, total, err := c.verificationService.GetPendingVerifications(page, limit, status)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch verifications", err.Error())
		return
	}

	// Calculate pagination metadata
	lastPage := (int(total) + limit - 1) / limit
	if lastPage < 1 {
		lastPage = 1
	}

	helpers.SuccessResponse(ctx, gin.H{
		"data": verifications,
		"meta": gin.H{
			"current_page": page,
			"last_page":    lastPage,
			"per_page":     limit,
			"total":        total,
		},
	})
}

// ReviewVerification allows admin to approve/reject a verification
// @Summary Review Verification (Admin)
// @Description Approve or reject a brand verification request
// @Tags Brand Verification Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param verification_id path string true "Verification ID"
// @Param request body ReviewRequest true "Review decision"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/verifications/{verification_id}/review [post]
func (c *BrandVerificationController) ReviewVerification(ctx *gin.Context) {
	verificationID := ctx.Param("verification_id")
	if verificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Verification ID is required", "")
		return
	}

	// Check admin permissions
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "")
		return
	}
	userModel := user.(*models.User)

	// Check if user has admin role
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return
	}

	// Parse request
	var req ReviewRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// Review verification
	if err := c.verificationService.ReviewVerification(verificationID, userModel.ID, req.Approved, req.Notes); err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to review verification", err.Error())
		return
	}

	action := "rejected"
	if req.Approved {
		action = "approved"
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":         "Verification " + action + " successfully",
		"verification_id": verificationID,
		"approved":        req.Approved,
		"notes":           req.Notes,
	})
}

// ReviewRequest represents a verification review request
type ReviewRequest struct {
	Approved bool   `json:"approved" binding:"required"`
	Notes    string `json:"notes" binding:"required"`
}
