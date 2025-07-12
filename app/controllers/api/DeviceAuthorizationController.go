package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// DeviceAuthorizationController handles device authorization flow endpoints
type DeviceAuthorizationController struct {
	deviceAuthService *oauth.DeviceAuthorizationService
	oauthService      oauth.OAuthServiceInterface
}

// NewDeviceAuthorizationController creates a new device authorization controller
func NewDeviceAuthorizationController(
	deviceAuthService *oauth.DeviceAuthorizationService,
	oauthService oauth.OAuthServiceInterface,
) *DeviceAuthorizationController {
	return &DeviceAuthorizationController{
		deviceAuthService: deviceAuthService,
		oauthService:      oauthService,
	}
}

// InitiateDeviceAuthorization initiates the device authorization flow
// @Summary Initiate Device Authorization
// @Description Start the device authorization flow for devices with limited input capabilities
// @Tags Device Authorization
// @Accept json
// @Produce json
// @Param request body oauth.DeviceAuthorizationRequest true "Device authorization request"
// @Success 200 {object} oauth.DeviceAuthorizationResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/oauth/device/authorize [post]
func (c *DeviceAuthorizationController) InitiateDeviceAuthorization(ctx *gin.Context) {
	var req oauth.DeviceAuthorizationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	response, err := c.deviceAuthService.InitiateDeviceAuthorization(&req)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to initiate device authorization", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
}

// PollDeviceToken polls for device authorization completion
// @Summary Poll Device Token
// @Description Poll for device authorization completion and token issuance
// @Tags Device Authorization
// @Accept json
// @Produce json
// @Param request body oauth.DeviceTokenRequest true "Device token request"
// @Success 200 {object} oauth.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 428 {object} ErrorResponse "Authorization pending or slow down"
// @Router /api/v1/oauth/device/token [post]
func (c *DeviceAuthorizationController) PollDeviceToken(ctx *gin.Context) {
	var req oauth.DeviceTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	response, err := c.deviceAuthService.PollDeviceToken(&req)
	if err != nil {
		// Check if it's a device authorization error
		if deviceErr, ok := err.(*oauth.DeviceAuthorizationError); ok {
			if deviceErr.IsAuthorizationPending() || deviceErr.IsSlowDown() {
				// Return 428 Precondition Required for pending authorization
				ctx.JSON(http.StatusPreconditionRequired, gin.H{
					"error":             deviceErr.Error,
					"error_description": deviceErr.ErrorDescription,
					"interval":          deviceErr.Interval,
				})
				return
			}
		}
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to get device token", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, response)
}

// GetDeviceAuthorizationInfo gets device authorization info for user verification
// @Summary Get Device Authorization Info
// @Description Get device authorization information for user verification
// @Tags Device Authorization
// @Produce json
// @Security BearerAuth
// @Param user_code query string true "User code from device"
// @Success 200 {object} oauth.DeviceCodeRecord
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/oauth/device/info [get]
func (c *DeviceAuthorizationController) GetDeviceAuthorizationInfo(ctx *gin.Context) {
	userCode := ctx.Query("user_code")
	if userCode == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "User code is required", "")
		return
	}

	// Check if user is authenticated
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", "")
		return
	}

	info, err := c.deviceAuthService.GetDeviceAuthorizationInfo(userCode)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid or expired user code", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, info)
}

// AuthorizeDevice authorizes or denies device access
// @Summary Authorize Device
// @Description Authorize or deny device access using user code
// @Tags Device Authorization
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body DeviceAuthorizationDecision true "Authorization decision"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/oauth/device/authorize [put]
func (c *DeviceAuthorizationController) AuthorizeDevice(ctx *gin.Context) {
	// Get authenticated user
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", "")
		return
	}
	userModel := user.(*models.User)

	var req DeviceAuthorizationDecision
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	err := c.deviceAuthService.AuthorizeDevice(req.UserCode, userModel.ID, req.Approved)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Failed to authorize device", err.Error())
		return
	}

	message := "Device access denied"
	if req.Approved {
		message = "Device access authorized successfully"
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":   message,
		"user_code": req.UserCode,
		"approved":  req.Approved,
	})
}

// GetDeviceCodeStats returns device code statistics (admin only)
// @Summary Get Device Code Statistics
// @Description Get statistics about device authorization codes (admin only)
// @Tags Device Authorization Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/device/stats [get]
func (c *DeviceAuthorizationController) GetDeviceCodeStats(ctx *gin.Context) {
	// Check admin permissions
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", "")
		return
	}
	userModel := user.(*models.User)

	// Check if user has admin role
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return
	}

	stats, err := c.deviceAuthService.GetDeviceCodeStats()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get device code statistics", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, stats)
}

// CleanupExpiredDeviceCodes removes expired device codes (admin only)
// @Summary Cleanup Expired Device Codes
// @Description Remove expired device authorization codes (admin only)
// @Tags Device Authorization Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/v1/admin/oauth/device/cleanup [post]
func (c *DeviceAuthorizationController) CleanupExpiredDeviceCodes(ctx *gin.Context) {
	// Check admin permissions
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Authentication required", "")
		return
	}
	userModel := user.(*models.User)

	// Check if user has admin role
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return
	}

	err := c.deviceAuthService.CleanupExpiredDeviceCodes()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to cleanup expired device codes", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Expired device codes cleaned up successfully",
	})
}

// DeviceAuthorizationDecision represents a user's decision on device authorization
type DeviceAuthorizationDecision struct {
	UserCode string `json:"user_code" binding:"required"`
	Approved bool   `json:"approved"`
}
