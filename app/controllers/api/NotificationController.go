package api

import (
	"net/http"
	"strconv"
	"strings"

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
	Title       string                 `json:"title" binding:"required" example:"New Message"`
	Message     string                 `json:"message" binding:"required" example:"You have a new message"`
	Type        string                 `json:"type" binding:"required" example:"info"`
	UserID      string                 `json:"user_id" example:"user_id"`
	Data        map[string]interface{} `json:"data" example:"{}"`
	Channels    []string               `json:"channels" example:"[\"database\", \"mail\"]"`
	ScheduledAt *string                `json:"scheduled_at" example:"2024-01-01T00:00:00Z"`
}

// BulkNotificationRequest represents a bulk notification request
type BulkNotificationRequest struct {
	Title       string                 `json:"title" binding:"required" example:"Bulk Message"`
	Message     string                 `json:"message" binding:"required" example:"Bulk notification message"`
	Type        string                 `json:"type" binding:"required" example:"info"`
	UserIDs     []string               `json:"user_ids" binding:"required" example:"[\"user1\", \"user2\"]"`
	Data        map[string]interface{} `json:"data" example:"{}"`
	Channels    []string               `json:"channels" example:"[\"database\", \"mail\"]"`
	ScheduledAt *string                `json:"scheduled_at" example:"2024-01-01T00:00:00Z"`
}

// BulkActionRequest represents a bulk action request
type BulkActionRequest struct {
	Action          string   `json:"action" binding:"required" example:"mark_as_read"`
	NotificationIDs []string `json:"notification_ids" binding:"required" example:"[\"notif1\", \"notif2\"]"`
}

// Index returns paginated notifications for the authenticated user
// @Summary Get User Notifications
// @Description Get paginated notifications for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param type query string false "Filter by notification type"
// @Param read query bool false "Filter by read status"
// @Param search query string false "Search in title and message"
// @Success 200 {object} map[string]interface{} "Notifications retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications [get]
func (c *NotificationController) Index(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	notificationType := ctx.Query("type")
	search := ctx.Query("search")

	var isRead *bool
	if readStr := ctx.Query("read"); readStr != "" {
		if readStr == "true" {
			val := true
			isRead = &val
		} else if readStr == "false" {
			val := false
			isRead = &val
		}
	}

	notifications, total, err := c.notificationService.GetUserNotifications(
		userModel.ID,
		page,
		limit,
		notificationType,
		isRead,
		search,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get notifications", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"notifications": notifications,
		"total":         total,
		"page":          page,
		"limit":         limit,
		"unread_count":  c.getUnreadCount(userModel.ID),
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
// @Success 200 {object} models.Notification "Notification retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id} [get]
func (c *NotificationController) Show(ctx *gin.Context) {
	notificationID := ctx.Param("id")
	if notificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Notification ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	notification, err := c.notificationService.GetNotification(notificationID, userModel.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, notification)
}

// Store creates a new notification
// @Summary Create Notification
// @Description Create a new notification
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body NotificationRequest true "Notification creation request"
// @Success 201 {object} models.Notification "Notification created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications [post]
func (c *NotificationController) Store(ctx *gin.Context) {
	var req NotificationRequest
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

	// If no user ID specified, use the authenticated user
	targetUserID := req.UserID
	if targetUserID == "" {
		targetUserID = userModel.ID
	}

	notification, err := c.notificationService.CreateNotification(
		req.Title,
		req.Message,
		req.Type,
		targetUserID,
		userModel.ID,
		req.Data,
		req.Channels,
		req.ScheduledAt,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, notification)
}

// Update updates a notification
// @Summary Update Notification
// @Description Update a notification
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Param request body NotificationRequest true "Notification update request"
// @Success 200 {object} models.Notification "Notification updated"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Notification not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/{id} [put]
func (c *NotificationController) Update(ctx *gin.Context) {
	notificationID := ctx.Param("id")
	if notificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Notification ID is required", "")
		return
	}

	var req NotificationRequest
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

	notification, err := c.notificationService.UpdateNotification(
		notificationID,
		userModel.ID,
		req.Title,
		req.Message,
		req.Type,
		req.Data,
	)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, notification)
}

// Destroy deletes a notification
// @Summary Delete Notification
// @Description Delete a notification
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
func (c *NotificationController) Destroy(ctx *gin.Context) {
	notificationID := ctx.Param("id")
	if notificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Notification ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	err := c.notificationService.DeleteNotification(notificationID, userModel.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete notification", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification deleted successfully",
	})
}

// MarkAsRead marks a notification as read
// @Summary Mark Notification as Read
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
	notificationID := ctx.Param("id")
	if notificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Notification ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	err := c.notificationService.MarkAsRead(notificationID, userModel.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark notification as read", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification marked as read",
	})
}

// MarkAsUnread marks a notification as unread
// @Summary Mark Notification as Unread
// @Description Mark a notification as unread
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
	notificationID := ctx.Param("id")
	if notificationID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Notification ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	err := c.notificationService.MarkAsUnread(notificationID, userModel.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Notification not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark notification as unread", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Notification marked as unread",
	})
}

// MarkAllAsRead marks all notifications as read for the authenticated user
// @Summary Mark All Notifications as Read
// @Description Mark all notifications as read for the authenticated user
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "All notifications marked as read"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/notifications/read-all [post]
func (c *NotificationController) MarkAllAsRead(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	count, err := c.notificationService.MarkAllAsRead(userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark all notifications as read", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "All notifications marked as read",
		"count":   count,
	})
}

// BulkCreate creates multiple notifications
// @Summary Bulk Create Notifications
// @Description Create multiple notifications at once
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

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	notifications, err := c.notificationService.BulkCreateNotifications(
		req.Title,
		req.Message,
		req.Type,
		req.UserIDs,
		userModel.ID,
		req.Data,
		req.Channels,
		req.ScheduledAt,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create notifications", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":       "Notifications created successfully",
		"notifications": notifications,
		"count":         len(notifications),
	})
}

// BulkActions performs bulk actions on notifications
// @Summary Bulk Actions on Notifications
// @Description Perform bulk actions (mark as read, delete) on multiple notifications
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

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	userModel := user.(*models.User)

	var count int
	var err error

	switch req.Action {
	case "mark_as_read":
		count, err = c.notificationService.BulkMarkAsRead(req.NotificationIDs, userModel.ID)
	case "mark_as_unread":
		count, err = c.notificationService.BulkMarkAsUnread(req.NotificationIDs, userModel.ID)
	case "delete":
		count, err = c.notificationService.BulkDelete(req.NotificationIDs, userModel.ID)
	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid action", "Supported actions: mark_as_read, mark_as_unread, delete")
		return
	}

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to perform bulk action", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Bulk action completed successfully",
		"action":  req.Action,
		"count":   count,
	})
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

	stats, err := c.notificationService.GetUserStats(userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get statistics", err.Error())
		return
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

	count := c.getUnreadCount(userModel.ID)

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
	types := c.notificationService.GetAvailableTypes()

	helpers.SuccessResponse(ctx, gin.H{
		"types": types,
	})
}

// DeleteAll deletes all notifications for the authenticated user
// @Summary Delete All Notifications
// @Description Delete all notifications for the authenticated user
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

	count, err := c.notificationService.DeleteAllUserNotifications(userModel.ID)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete all notifications", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "All notifications deleted successfully",
		"count":   count,
	})
}

// Helper method to get unread count
func (c *NotificationController) getUnreadCount(userID string) int {
	count, err := c.notificationService.GetUnreadCount(userID)
	if err != nil {
		return 0
	}
	return count
}
