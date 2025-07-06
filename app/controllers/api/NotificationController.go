package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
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

// SendNotification sends a notification using the new notification system
// POST /api/notifications/send
func (c *NotificationController) SendNotification(ctx *gin.Context) {
	var request struct {
		RecipientID  string                 `json:"recipient_id" binding:"required"`
		Title        string                 `json:"title" binding:"required"`
		Message      string                 `json:"message" binding:"required"`
		Type         string                 `json:"type"`
		Data         map[string]interface{} `json:"data,omitempty"`
		Channels     []string               `json:"channels,omitempty"`
		Priority     int                    `json:"priority,omitempty"`
		SendNow      bool                   `json:"send_now,omitempty"`
		Email        string                 `json:"email,omitempty"`
		SlackChannel string                 `json:"slack_channel,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Set default type if not provided
	if request.Type == "" {
		request.Type = "info"
	}

	// Build recipient using the facade
	recipient := facades.Notification().NewRecipient(request.RecipientID)
	if request.Email != "" {
		recipient = recipient.WithEmail(request.Email)
	}
	if request.SlackChannel != "" {
		recipient = recipient.WithSlack(request.SlackChannel)
	}

	// Build notification
	notification := facades.Notification().NewNotification(request.Type).
		WithTitle(request.Title).
		WithMessage(request.Message).
		WithPriority(request.Priority)

	// Add data if provided
	if request.Data != nil {
		notification = notification.WithAllData(request.Data)
	}

	// Add channels if specified
	if len(request.Channels) > 0 {
		notification = notification.Via(request.Channels...)
	}

	// Send notification
	var err error
	if request.SendNow {
		if len(request.Channels) > 0 {
			err = facades.Notification().SendNowVia(ctx, notification.Build(), recipient.Build(), request.Channels)
		} else {
			err = facades.Notification().SendNow(ctx, notification.Build(), recipient.Build())
		}
	} else {
		if len(request.Channels) > 0 {
			err = facades.Notification().SendVia(ctx, notification.Build(), recipient.Build(), request.Channels)
		} else {
			err = facades.Notification().Send(ctx, notification.Build(), recipient.Build())
		}
	}

	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send notification")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Notification sent successfully",
	})
}

// SendBulkNotification sends notifications to multiple users using the new system
// POST /api/notifications/send-bulk
func (c *NotificationController) SendBulkNotification(ctx *gin.Context) {
	var request struct {
		Recipients []struct {
			ID           string `json:"id" binding:"required"`
			Email        string `json:"email,omitempty"`
			SlackChannel string `json:"slack_channel,omitempty"`
		} `json:"recipients" binding:"required"`
		Title    string                 `json:"title" binding:"required"`
		Message  string                 `json:"message" binding:"required"`
		Type     string                 `json:"type"`
		Data     map[string]interface{} `json:"data,omitempty"`
		Channels []string               `json:"channels,omitempty"`
		Priority int                    `json:"priority,omitempty"`
		SendNow  bool                   `json:"send_now,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Set default type if not provided
	if request.Type == "" {
		request.Type = "info"
	}

	// Build recipients
	var recipients []channels.Recipient
	for _, r := range request.Recipients {
		recipient := facades.Notification().NewRecipient(r.ID)
		if r.Email != "" {
			recipient = recipient.WithEmail(r.Email)
		}
		if r.SlackChannel != "" {
			recipient = recipient.WithSlack(r.SlackChannel)
		}
		recipients = append(recipients, recipient.Build())
	}

	// Build notification
	notification := facades.Notification().NewNotification(request.Type).
		WithTitle(request.Title).
		WithMessage(request.Message).
		WithPriority(request.Priority)

	// Add data if provided
	if request.Data != nil {
		notification = notification.WithAllData(request.Data)
	}

	// Add channels if specified
	if len(request.Channels) > 0 {
		notification = notification.Via(request.Channels...)
	}

	// Send bulk notification
	err := facades.Notification().Broadcast(ctx, notification.Build(), recipients)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send bulk notifications")
		return
	}

	response.Success(ctx, gin.H{
		"message":    "Bulk notifications sent successfully",
		"user_count": len(request.Recipients),
	})
}

// SendFromTemplate sends a notification using a template
// POST /api/notifications/send-template
func (c *NotificationController) SendFromTemplate(ctx *gin.Context) {
	var request struct {
		TemplateName string                 `json:"template_name" binding:"required"`
		RecipientID  string                 `json:"recipient_id" binding:"required"`
		Variables    map[string]interface{} `json:"variables,omitempty"`
		Email        string                 `json:"email,omitempty"`
		SlackChannel string                 `json:"slack_channel,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Build recipient
	recipient := facades.Notification().NewRecipient(request.RecipientID)
	if request.Email != "" {
		recipient = recipient.WithEmail(request.Email)
	}
	if request.SlackChannel != "" {
		recipient = recipient.WithSlack(request.SlackChannel)
	}

	// Send from template
	err := facades.Notification().SendFromTemplate(ctx, request.TemplateName, recipient.Build(), request.Variables)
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

// GetAvailableChannels returns all available notification channels
// GET /api/notifications/channels
func (c *NotificationController) GetAvailableChannels(ctx *gin.Context) {
	channels := facades.Notification().GetChannelNames()

	response.Success(ctx, gin.H{
		"channels": channels,
	})
}

// TestNotificationChannel tests a specific notification channel
// POST /api/notifications/test-channel
func (c *NotificationController) TestNotificationChannel(ctx *gin.Context) {
	var request struct {
		Channel      string `json:"channel" binding:"required"`
		RecipientID  string `json:"recipient_id" binding:"required"`
		Email        string `json:"email,omitempty"`
		SlackChannel string `json:"slack_channel,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	// Build recipient
	recipient := facades.Notification().NewRecipient(request.RecipientID)
	if request.Email != "" {
		recipient = recipient.WithEmail(request.Email)
	}
	if request.SlackChannel != "" {
		recipient = recipient.WithSlack(request.SlackChannel)
	}

	// Build test notification
	notification := facades.Notification().NewNotification("info").
		WithTitle("Test Notification").
		WithMessage("This is a test notification to verify channel functionality").
		WithData("test_time", time.Now().Format(time.RFC3339))

	// Send test notification
	err := facades.Notification().SendNowVia(ctx, notification.Build(), recipient.Build(), []string{request.Channel})
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to send test notification")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Test notification sent successfully",
		"channel": request.Channel,
	})
}
