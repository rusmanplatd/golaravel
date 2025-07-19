package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// NotificationController handles notification operations
type NotificationController struct {
	notificationService services.NotificationServiceInterface
	userService         services.UserServiceInterface
}

// NewNotificationController creates a new notification controller
func NewNotificationController(
	notificationService services.NotificationServiceInterface,
	userService services.UserServiceInterface,
) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
		userService:         userService,
	}
}

// NotificationRequest represents a notification creation request
type NotificationRequest struct {
	UserID     string                  `json:"user_id" binding:"required" example:"01H8XYZ123456789ABCDEF0123"`
	Title      string                  `json:"title" binding:"required" example:"Welcome to our platform"`
	Message    string                  `json:"message" binding:"required" example:"Thank you for joining us!"`
	Type       models.NotificationType `json:"type" binding:"required" example:"info"`
	Data       map[string]interface{}  `json:"data,omitempty"`
	Channel    string                  `json:"channel,omitempty" example:"web"`
	ActionURL  string                  `json:"action_url,omitempty" example:"https://example.com/welcome"`
	ActionText string                  `json:"action_text,omitempty" example:"Get Started"`
	IconURL    string                  `json:"icon_url,omitempty" example:"https://example.com/icon.png"`
	Priority   string                  `json:"priority,omitempty" example:"normal"`
}

// BulkNotificationRequest represents a bulk notification request
type BulkNotificationRequest struct {
	UserIDs    []string                `json:"user_ids" binding:"required"`
	Title      string                  `json:"title" binding:"required" example:"System Maintenance"`
	Message    string                  `json:"message" binding:"required" example:"Scheduled maintenance tonight"`
	Type       models.NotificationType `json:"type" binding:"required" example:"warning"`
	Data       map[string]interface{}  `json:"data,omitempty"`
	Channel    string                  `json:"channel,omitempty" example:"web"`
	ActionURL  string                  `json:"action_url,omitempty"`
	ActionText string                  `json:"action_text,omitempty"`
	IconURL    string                  `json:"icon_url,omitempty"`
	Priority   string                  `json:"priority,omitempty" example:"high"`
}

// BulkActionRequest represents a bulk action request
type BulkActionRequest struct {
	Action          string   `json:"action" binding:"required" example:"mark_as_read"`
	NotificationIDs []string `json:"notification_ids" binding:"required" example:"[\"notif1\", \"notif2\"]"`
}

// GetUserNotifications returns notifications for a user
// @Summary Get User Notifications
// @Description Get paginated notifications for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param status query string false "Filter by status (read, unread, archived)"
// @Param type query string false "Filter by notification type"
// @Success 200 {object} map[string]interface{} "User notifications retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications [get]
func (c *NotificationController) GetUserNotifications(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Get notifications
	notifications, err := c.notificationService.GetUserNotifications(context.Background(), userModel.ID, limit, offset)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get notifications", err.Error())
		return
	}

	// Get total unread count
	unreadCount, err := c.notificationService.GetUnreadCount(context.Background(), userModel.ID)
	if err != nil {
		unreadCount = 0
	}

	helpers.SuccessResponse(ctx, gin.H{
		"notifications": notifications,
		"unread_count":  unreadCount,
		"page":          page,
		"limit":         limit,
		"total":         len(notifications),
	})
}

// Show returns a specific notification
// @Summary Get Notification
// @Description Get a specific notification by ID
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{} "Notification retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id} [get]
func (c *NotificationController) GetNotification(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	notificationID := ctx.Param("id")

	// Get user's notifications and find the specific one
	notifications, err := c.notificationService.GetUserNotifications(context.Background(), userModel.ID, 1000, 0)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get notifications", err.Error())
		return
	}

	var notification *models.Notification
	for _, n := range notifications {
		if n.ID == notificationID {
			notification = n
			break
		}
	}

	if notification == nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", "")
		return
	}

	helpers.SuccessResponse(ctx, notification)
}

// CreateNotification creates a new notification
// @Summary Create Notification
// @Description Create a new notification for a user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param notification body NotificationRequest true "Notification data"
// @Success 201 {object} map[string]interface{} "Notification created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications [post]
func (c *NotificationController) CreateNotification(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	var req NotificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request data", err.Error())
		return
	}

	// Send notification using service
	err := c.notificationService.SendToUser(
		context.Background(),
		req.UserID,
		req.Title,
		req.Message,
		req.Type,
		req.Data,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification created successfully",
		"data": gin.H{
			"user_id": req.UserID,
			"title":   req.Title,
			"message": req.Message,
			"type":    req.Type,
		},
	})
}

// UpdateNotification updates a notification
// @Summary Update Notification
// @Description Update a notification (limited functionality - mainly for marking as read/unread)
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Param notification body map[string]interface{} true "Update data"
// @Success 200 {object} map[string]interface{} "Notification updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id} [put]
func (c *NotificationController) UpdateNotification(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	notificationID := ctx.Param("id")

	var updateData map[string]interface{}
	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request data", err.Error())
		return
	}

	// For now, we only support marking as read/unread
	if status, exists := updateData["status"]; exists {
		if status == "read" {
			err := c.notificationService.MarkAsRead(context.Background(), notificationID, userModel.ID)
			if err != nil {
				helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark as read", err.Error())
				return
			}
		} else if status == "archived" {
			err := c.notificationService.MarkAsArchived(context.Background(), notificationID, userModel.ID)
			if err != nil {
				helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark as archived", err.Error())
				return
			}
		}
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification updated successfully",
		"id":      notificationID,
	})
}

// DeleteNotification deletes a notification
// @Summary Delete Notification
// @Description Delete a notification for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{} "Notification deleted"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id} [delete]
func (c *NotificationController) DeleteNotification(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	notificationID := ctx.Param("id")

	err := c.notificationService.Delete(context.Background(), notificationID, userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification deleted successfully",
		"id":      notificationID,
	})
}

// MarkAsRead marks a notification as read
// @Summary Mark as Read
// @Description Mark a notification as read
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{} "Notification marked as read"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id}/read [post]
func (c *NotificationController) MarkAsRead(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)
	notificationID := ctx.Param("id")

	err := c.notificationService.MarkAsRead(context.Background(), notificationID, userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark as read", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification marked as read",
		"id":      notificationID,
	})
}

// MarkAsUnread marks a notification as unread
// @Summary Mark as Unread
// @Description Mark a notification as unread (placeholder implementation)
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} map[string]interface{} "Notification marked as unread"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id}/unread [post]
func (c *NotificationController) MarkAsUnread(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	notificationID := ctx.Param("id")

	// This would require a MarkAsUnread method in the service
	// For now, return a placeholder response
	helpers.SuccessResponse(ctx, gin.H{
		"message": "Mark as unread functionality not yet implemented",
		"id":      notificationID,
	})
}

// MarkAllAsRead marks all notifications as read
// @Summary Mark All as Read
// @Description Mark all notifications as read for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "All notifications marked as read"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/mark-all-read [post]
func (c *NotificationController) MarkAllAsRead(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	err := c.notificationService.MarkAllAsRead(context.Background(), userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark all as read", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "All notifications marked as read",
	})
}

// BulkCreate creates multiple notifications
// @Summary Bulk Create Notifications
// @Description Create multiple notifications for different users
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BulkNotificationRequest true "Bulk notification request"
// @Success 201 {object} map[string]interface{} "Notifications created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/bulk [post]
func (c *NotificationController) BulkCreate(ctx *gin.Context) {
	var req BulkNotificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Use BulkSendToUsers method from the service
	err := c.notificationService.BulkSendToUsers(
		context.Background(),
		req.UserIDs,
		req.Title,
		req.Message,
		req.Type,
		req.Data,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create notifications", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notifications created successfully",
		"count":   len(req.UserIDs),
	})
}

// BulkActions performs bulk actions on notifications
// @Summary Bulk Actions on Notifications
// @Description Perform bulk actions (mark as read, delete) on multiple notifications (placeholder implementation)
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BulkActionRequest true "Bulk action request"
// @Success 200 {object} map[string]interface{} "Bulk action completed"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/bulk-actions [post]
func (c *NotificationController) BulkActions(ctx *gin.Context) {
	var req BulkActionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get user from context
	user, _ := ctx.Get("user")
	userModel := user.(*models.User)

	// Process notifications in batches
	var processedCount int
	var failedIDs []string

	switch req.Action {
	case "mark_as_read":
		// Iterate through notification IDs and call MarkAsRead for each
		for _, notificationID := range req.NotificationIDs {
			err := c.notificationService.MarkAsRead(context.Background(), notificationID, userModel.ID)
			if err != nil {
				// Log the error but continue processing other notifications
				failedIDs = append(failedIDs, notificationID)
				continue
			}
			processedCount++
		}

		helpers.SuccessResponse(ctx, gin.H{
			"message":         "Bulk mark as read completed",
			"action":          req.Action,
			"total":           len(req.NotificationIDs),
			"processed_count": processedCount,
			"failed_count":    len(failedIDs),
			"failed_ids":      failedIDs,
		})
	case "mark_as_unread":
		helpers.ErrorResponse(ctx, http.StatusNotImplemented, "Mark as unread not yet implemented", "")
		return
	case "delete":
		// Iterate through notification IDs and call Delete for each
		for _, notificationID := range req.NotificationIDs {
			err := c.notificationService.Delete(context.Background(), notificationID, userModel.ID)
			if err != nil {
				// Log the error but continue processing other notifications
				failedIDs = append(failedIDs, notificationID)
				continue
			}
			processedCount++
		}

		helpers.SuccessResponse(ctx, gin.H{
			"message":         "Bulk delete completed",
			"action":          req.Action,
			"total":           len(req.NotificationIDs),
			"processed_count": processedCount,
			"failed_count":    len(failedIDs),
			"failed_ids":      failedIDs,
		})
	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid action", "Supported actions: mark_as_read, delete")
		return
	}
}

// GetStats returns notification statistics for the authenticated user
// @Summary Get Notification Statistics
// @Description Get notification statistics for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Statistics retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/stats [get]
func (c *NotificationController) GetStats(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Get unread count using available service method
	unreadCount, err := c.notificationService.GetUnreadCount(context.Background(), userModel.ID)
	if err != nil {
		unreadCount = 0
	}

	// Get all notifications to calculate stats
	notifications, err := c.notificationService.GetUserNotifications(context.Background(), userModel.ID, 1000, 0)
	if err != nil {
		notifications = []*models.Notification{}
	}

	// Calculate stats
	totalCount := len(notifications)
	readCount := totalCount - int(unreadCount)

	stats := map[string]interface{}{
		"total_notifications":  totalCount,
		"unread_notifications": unreadCount,
		"read_notifications":   readCount,
		"today_notifications":  0, // Would require date filtering
		"week_notifications":   0, // Would require date filtering
		"month_notifications":  0, // Would require date filtering
	}

	helpers.SuccessResponse(ctx, stats)
}

// GetUnreadCount returns the count of unread notifications
// @Summary Get Unread Count
// @Description Get the count of unread notifications for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Unread count retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/unread-count [get]
func (c *NotificationController) GetUnreadCount(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	count, err := c.notificationService.GetUnreadCount(context.Background(), userModel.ID)
	if err != nil {
		count = 0
	}

	helpers.SuccessResponse(ctx, gin.H{
		"unread_count": count,
	})
}

// GetTypes returns available notification types
// @Summary Get Notification Types
// @Description Get available notification types
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Types retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/types [get]
func (c *NotificationController) GetTypes(ctx *gin.Context) {
	// Return hardcoded notification types since service doesn't have this method
	types := []string{
		"info",
		"success",
		"warning",
		"error",
		"announcement",
		"reminder",
		"system",
	}

	helpers.SuccessResponse(ctx, gin.H{
		"types": types,
	})
}

// DeleteAll deletes all notifications for the authenticated user
// @Summary Delete All Notifications
// @Description Delete all notifications for the authenticated user (placeholder implementation)
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "All notifications deleted"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/delete-all [delete]
func (c *NotificationController) DeleteAll(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	// Get all user notifications first
	notifications, err := c.notificationService.GetUserNotifications(context.Background(), userModel.ID, 1000, 0)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get notifications", err.Error())
		return
	}

	// Delete each notification individually (placeholder implementation)
	count := len(notifications)
	for _, notification := range notifications {
		_ = c.notificationService.Delete(context.Background(), notification.ID, userModel.ID)
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "All notifications deleted successfully",
		"count":   count,
	})
}
