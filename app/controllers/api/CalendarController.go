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

// CalendarController handles calendar-related API endpoints
type CalendarController struct {
	calendarService services.CalendarServiceInterface
}

// NewCalendarController creates a new calendar controller
func NewCalendarController(calendarService services.CalendarServiceInterface) *CalendarController {
	return &CalendarController{
		calendarService: calendarService,
	}
}

// Index returns a paginated list of calendars
func (c *CalendarController) Index(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(ctx.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	// Parse filter parameters
	params := make(map[string]interface{})
	params["user_id"] = userId // Only show calendars owned by the user

	if isDefault := ctx.Query("is_default"); isDefault != "" {
		params["is_default"] = isDefault == "true"
	}

	if isPublic := ctx.Query("is_public"); isPublic != "" {
		params["is_public"] = isPublic == "true"
	}

	if orderBy := ctx.Query("order_by"); orderBy != "" {
		params["order_by"] = orderBy
		if direction := ctx.Query("direction"); direction != "" {
			params["direction"] = direction
		}
	}

	// Get calendars
	calendars, total, err := c.calendarService.PaginateCalendars(page, perPage, params)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Build response
	response.Success(ctx, gin.H{
		"data":         calendars,
		"total":        total,
		"per_page":     perPage,
		"current_page": page,
		"last_page":    (int(total) + perPage - 1) / perPage,
		"from":         (page-1)*perPage + 1,
		"to":           minInt(page*perPage, int(total)),
	})
}

// Show returns a specific calendar
func (c *CalendarController) Show(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Get calendar
	calendar, err := c.calendarService.GetCalendarById(id)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Calendar not found")
		return
	}

	// Check if user is authorized to view the calendar
	if calendar.UserID != userId && !calendar.IsPublic {
		// Check if calendar is shared with user
		shares, err := c.calendarService.GetCalendarShares(id, userId)
		if err != nil || len(shares) == 0 {
			response.Error(ctx, http.StatusForbidden, "You are not authorized to view this calendar")
			return
		}
	}

	// Return calendar
	response.Success(ctx, calendar)
}

// Store creates a new calendar
func (c *CalendarController) Store(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse request body
	var calendar models.Calendar
	if err := ctx.ShouldBindJSON(&calendar); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Create calendar
	err := c.calendarService.CreateCalendar(&calendar, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return calendar
	response.Success(ctx, calendar)
}

// Update updates an existing calendar
func (c *CalendarController) Update(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Parse request body
	var calendar models.Calendar
	if err := ctx.ShouldBindJSON(&calendar); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Set calendar ID
	calendar.ID = id

	// Update calendar
	err := c.calendarService.UpdateCalendar(&calendar, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return calendar
	response.Success(ctx, calendar)
}

// Destroy deletes a calendar
func (c *CalendarController) Destroy(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Delete calendar
	err := c.calendarService.DeleteCalendar(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Calendar deleted successfully"})
}

// GetEvents returns the events of a calendar
func (c *CalendarController) GetEvents(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Parse filter parameters
	params := make(map[string]interface{})

	if startAfter := ctx.Query("start_after"); startAfter != "" {
		startTime, err := time.Parse(time.RFC3339, startAfter)
		if err == nil {
			params["start_after"] = startTime
		}
	}

	if endBefore := ctx.Query("end_before"); endBefore != "" {
		endTime, err := time.Parse(time.RFC3339, endBefore)
		if err == nil {
			params["end_before"] = endTime
		}
	}

	if orderBy := ctx.Query("order_by"); orderBy != "" {
		params["order_by"] = orderBy
		if direction := ctx.Query("direction"); direction != "" {
			params["direction"] = direction
		}
	}

	if limit := ctx.Query("limit"); limit != "" {
		limitInt, err := strconv.Atoi(limit)
		if err == nil && limitInt > 0 {
			params["limit"] = limitInt
		}
	}

	// Get events
	events, err := c.calendarService.GetCalendarEvents(id, params, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return events
	response.Success(ctx, events)
}

// ShareCalendar shares a calendar with another user
func (c *CalendarController) ShareCalendar(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Parse request body
	var req struct {
		UserID     string `json:"user_id" binding:"required"`
		Permission string `json:"permission" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Share calendar
	err := c.calendarService.ShareCalendar(id, userId, req.UserID, req.Permission)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Calendar shared successfully"})
}

// RemoveShare removes a calendar share
func (c *CalendarController) RemoveShare(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID and target user ID from URL
	id := ctx.Param("id")
	targetUserId := ctx.Param("user_id")
	if id == "" || targetUserId == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID and user ID are required")
		return
	}

	// Remove share
	err := c.calendarService.RemoveCalendarShare(id, userId, targetUserId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Calendar share removed successfully"})
}

// UpdateShare updates a calendar share permission
func (c *CalendarController) UpdateShare(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID and target user ID from URL
	id := ctx.Param("id")
	targetUserId := ctx.Param("user_id")
	if id == "" || targetUserId == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID and user ID are required")
		return
	}

	// Parse request body
	var req struct {
		Permission string `json:"permission" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Update share permission
	err := c.calendarService.UpdateCalendarSharePermission(id, userId, targetUserId, req.Permission)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Calendar share permission updated successfully"})
}

// GetShares returns the users a calendar is shared with
func (c *CalendarController) GetShares(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get calendar ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Calendar ID is required")
		return
	}

	// Get shares
	shares, err := c.calendarService.GetCalendarShares(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return shares
	response.Success(ctx, shares)
}

// GetUserCalendars returns calendars owned by the current user
func (c *CalendarController) GetUserCalendars(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get user calendars
	calendars, err := c.calendarService.GetUserCalendars(userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return calendars
	response.Success(ctx, calendars)
}

// GetSharedCalendars returns calendars shared with the current user
func (c *CalendarController) GetSharedCalendars(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get shared calendars
	calendars, err := c.calendarService.GetSharedCalendars(userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return calendars
	response.Success(ctx, calendars)
}

// Helper function to return the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
