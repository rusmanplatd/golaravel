package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// NotificationController handles notification-related HTTP requests
type NotificationController struct {
	notificationService services.NotificationServiceInterface
}

// NewNotificationController creates a new notification controller
func NewNotificationController(notificationService services.NotificationServiceInterface) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

// GetNotifications retrieves notifications for the authenticated user
// GET /api/notifications
func (c *NotificationController) GetNotifications(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Parse pagination parameters
	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	// Get notifications
	notifications, err := c.notificationService.GetUserNotifications(ctx, userID, limit, offset)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to retrieve notifications")
		return
	}

	// Get unread count
	unreadCount, err := c.notificationService.GetUnreadCount(ctx, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to get unread count")
		return
	}

	response.Success(ctx, gin.H{
		"notifications": notifications,
		"unread_count":  unreadCount,
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  len(notifications),
		},
	})
}

// GetNotificationsByChannel retrieves notifications for a specific channel
// GET /api/notifications/channel/:channel
func (c *NotificationController) GetNotificationsByChannel(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	channel := ctx.Param("channel")
	if channel == "" {
		response.Error(ctx, http.StatusBadRequest, "Channel parameter is required")
		return
	}

	// Parse pagination parameters
	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	// Get notifications by channel
	notifications, err := c.notificationService.GetNotificationsByChannel(ctx, userID, channel, limit, offset)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to retrieve notifications")
		return
	}

	response.Success(ctx, gin.H{
		"notifications": notifications,
		"channel":       channel,
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  len(notifications),
		},
	})
}

// GetUnreadCount retrieves the unread notification count
// GET /api/notifications/unread-count
func (c *NotificationController) GetUnreadCount(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	count, err := c.notificationService.GetUnreadCount(ctx, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to get unread count")
		return
	}

	response.Success(ctx, gin.H{
		"unread_count": count,
	})
}

// MarkAsRead marks a notification as read
// PUT /api/notifications/:id/read
func (c *NotificationController) MarkAsRead(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	notificationID := ctx.Param("id")
	if notificationID == "" {
		response.Error(ctx, http.StatusBadRequest, "Notification ID is required")
		return
	}

	err := c.notificationService.MarkAsRead(ctx, notificationID, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to mark notification as read")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Notification marked as read",
	})
}

// MarkAsArchived marks a notification as archived
// PUT /api/notifications/:id/archive
func (c *NotificationController) MarkAsArchived(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	notificationID := ctx.Param("id")
	if notificationID == "" {
		response.Error(ctx, http.StatusBadRequest, "Notification ID is required")
		return
	}

	err := c.notificationService.MarkAsArchived(ctx, notificationID, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to mark notification as archived")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Notification archived",
	})
}

// MarkAllAsRead marks all notifications as read
// PUT /api/notifications/mark-all-read
func (c *NotificationController) MarkAllAsRead(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err := c.notificationService.MarkAllAsRead(ctx, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to mark all notifications as read")
		return
	}

	response.Success(ctx, gin.H{
		"message": "All notifications marked as read",
	})
}

// Delete deletes a notification
// DELETE /api/notifications/:id
func (c *NotificationController) Delete(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	notificationID := ctx.Param("id")
	if notificationID == "" {
		response.Error(ctx, http.StatusBadRequest, "Notification ID is required")
		return
	}

	err := c.notificationService.Delete(ctx, notificationID, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to delete notification")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Notification deleted",
	})
}

// SendNotification sends a notification to a user (admin only)
// POST /api/notifications/send
func (c *NotificationController) SendNotification(ctx *gin.Context) {
	var request struct {
		UserID     string                  `json:"user_id" binding:"required"`
		Title      string                  `json:"title" binding:"required"`
		Message    string                  `json:"message" binding:"required"`
		Type       models.NotificationType `json:"type"`
		Data       map[string]interface{}  `json:"data,omitempty"`
		Channel    string                  `json:"channel,omitempty"`
		ActionURL  string                  `json:"action_url,omitempty"`
		ActionText string                  `json:"action_text,omitempty"`
		IconURL    string                  `json:"icon_url,omitempty"`
		Priority   int                     `json:"priority,omitempty"`
		ExpiresAt  *time.Time              `json:"expires_at,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Set default type if not provided
	if request.Type == "" {
		request.Type = models.NotificationTypeInfo
	}

	notification := &models.Notification{
		UserID:     request.UserID,
		Title:      request.Title,
		Message:    request.Message,
		Type:       request.Type,
		Status:     models.NotificationStatusUnread,
		Data:       request.Data,
		Channel:    request.Channel,
		ActionURL:  request.ActionURL,
		ActionText: request.ActionText,
		IconURL:    request.IconURL,
		Priority:   request.Priority,
		ExpiresAt:  request.ExpiresAt,
	}

	err := c.notificationService.Send(ctx, notification)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send notification")
		return
	}

	response.Success(ctx, gin.H{
		"message":      "Notification sent successfully",
		"notification": notification,
	})
}

// SendBulkNotification sends notifications to multiple users (admin only)
// POST /api/notifications/send-bulk
func (c *NotificationController) SendBulkNotification(ctx *gin.Context) {
	var request struct {
		UserIDs    []string                `json:"user_ids" binding:"required"`
		Title      string                  `json:"title" binding:"required"`
		Message    string                  `json:"message" binding:"required"`
		Type       models.NotificationType `json:"type"`
		Data       map[string]interface{}  `json:"data,omitempty"`
		Channel    string                  `json:"channel,omitempty"`
		ActionURL  string                  `json:"action_url,omitempty"`
		ActionText string                  `json:"action_text,omitempty"`
		IconURL    string                  `json:"icon_url,omitempty"`
		Priority   int                     `json:"priority,omitempty"`
		ExpiresAt  *time.Time              `json:"expires_at,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Set default type if not provided
	if request.Type == "" {
		request.Type = models.NotificationTypeInfo
	}

	err := c.notificationService.SendToUsers(ctx, request.UserIDs, request.Title, request.Message, request.Type, request.Data)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send bulk notifications")
		return
	}

	response.Success(ctx, gin.H{
		"message":    "Bulk notifications sent successfully",
		"user_count": len(request.UserIDs),
	})
}

// SendFromTemplate sends a notification using a template
// POST /api/notifications/send-template
func (c *NotificationController) SendFromTemplate(ctx *gin.Context) {
	var request struct {
		TemplateName string                 `json:"template_name" binding:"required"`
		UserID       string                 `json:"user_id" binding:"required"`
		Variables    map[string]interface{} `json:"variables,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	err := c.notificationService.SendFromTemplate(ctx, request.TemplateName, request.UserID, request.Variables)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send notification from template")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Notification sent from template successfully",
	})
}

// GetUserPreferences retrieves user notification preferences
// GET /api/notifications/preferences
func (c *NotificationController) GetUserPreferences(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	preferences, err := c.notificationService.GetUserPreferences(ctx, userID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to retrieve preferences")
		return
	}

	response.Success(ctx, gin.H{
		"preferences": preferences,
	})
}

// UpdateUserPreference updates user notification preference
// PUT /api/notifications/preferences/:id
func (c *NotificationController) UpdateUserPreference(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	preferenceID := ctx.Param("id")
	if preferenceID == "" {
		response.Error(ctx, http.StatusBadRequest, "Preference ID is required")
		return
	}

	var request struct {
		Channel         string     `json:"channel"`
		EmailEnabled    bool       `json:"email_enabled"`
		PushEnabled     bool       `json:"push_enabled"`
		BrowserEnabled  bool       `json:"browser_enabled"`
		SlackEnabled    bool       `json:"slack_enabled"`
		QuietHoursStart *time.Time `json:"quiet_hours_start,omitempty"`
		QuietHoursEnd   *time.Time `json:"quiet_hours_end,omitempty"`
		Timezone        string     `json:"timezone"`
		DigestEnabled   bool       `json:"digest_enabled"`
		DigestFrequency string     `json:"digest_frequency"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	preference := &models.NotificationPreference{
		BaseModel:       models.BaseModel{ID: preferenceID},
		UserID:          userID,
		Channel:         request.Channel,
		EmailEnabled:    request.EmailEnabled,
		PushEnabled:     request.PushEnabled,
		BrowserEnabled:  request.BrowserEnabled,
		SlackEnabled:    request.SlackEnabled,
		QuietHoursStart: request.QuietHoursStart,
		QuietHoursEnd:   request.QuietHoursEnd,
		Timezone:        request.Timezone,
		DigestEnabled:   request.DigestEnabled,
		DigestFrequency: request.DigestFrequency,
	}

	err := c.notificationService.UpdateUserPreference(ctx, preference)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update preference")
		return
	}

	response.Success(ctx, gin.H{
		"message":    "Preference updated successfully",
		"preference": preference,
	})
}

// GetDeliveryStatus retrieves delivery status for a notification
// GET /api/notifications/:id/delivery-status
func (c *NotificationController) GetDeliveryStatus(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		response.Error(ctx, http.StatusUnauthorized, "User not authenticated")
		return
	}

	notificationID := ctx.Param("id")
	if notificationID == "" {
		response.Error(ctx, http.StatusBadRequest, "Notification ID is required")
		return
	}

	deliveries, err := c.notificationService.GetDeliveryStatus(ctx, notificationID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to get delivery status")
		return
	}

	response.Success(ctx, gin.H{
		"deliveries": deliveries,
	})
}

// BroadcastToChannel broadcasts a message to a specific channel (admin only)
// POST /api/notifications/broadcast
func (c *NotificationController) BroadcastToChannel(ctx *gin.Context) {
	var request struct {
		Channel string                 `json:"channel" binding:"required"`
		Data    map[string]interface{} `json:"data" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	err := c.notificationService.BroadcastToChannel(ctx, request.Channel, request.Data)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to broadcast to channel")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Message broadcasted successfully",
	})
}
