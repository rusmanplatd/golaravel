package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ActivityLogController handles activity log operations
type ActivityLogController struct {
	activityLogger activity.ActivityLoggerInterface
	userService    services.UserServiceInterface
}

// NewActivityLogController creates a new activity log controller
func NewActivityLogController(
	activityLogger activity.ActivityLoggerInterface,
	userService services.UserServiceInterface,
) *ActivityLogController {
	return &ActivityLogController{
		activityLogger: activityLogger,
		userService:    userService,
	}
}

// ActivityLogRequest represents an activity log creation request
type ActivityLogRequest struct {
	LogName     string                 `json:"log_name" binding:"required" example:"user_actions"`
	Description string                 `json:"description" binding:"required" example:"User logged in"`
	SubjectType string                 `json:"subject_type" example:"User"`
	SubjectID   string                 `json:"subject_id" example:"user_id"`
	Properties  map[string]interface{} `json:"properties" example:"{}"`
	Event       string                 `json:"event" example:"login"`
	BatchID     string                 `json:"batch_id" example:"batch_id"`
}

// Index returns paginated activity logs
// @Summary Get Activity Logs
// @Description Get paginated activity logs with filtering options
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Param subject_type query string false "Filter by subject type"
// @Param subject_id query string false "Filter by subject ID"
// @Param causer_id query string false "Filter by causer ID"
// @Param search query string false "Search in description"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Activity logs retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs [get]
func (c *ActivityLogController) Index(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	filters := map[string]interface{}{
		"log_name":     ctx.Query("log_name"),
		"event":        ctx.Query("event"),
		"subject_type": ctx.Query("subject_type"),
		"subject_id":   ctx.Query("subject_id"),
		"causer_id":    ctx.Query("causer_id"),
		"search":       ctx.Query("search"),
		"date_from":    ctx.Query("date_from"),
		"date_to":      ctx.Query("date_to"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	activities, total, err := c.activityLogger.GetActivities(page, limit, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity logs", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"filters":    filters,
	})
}

// Show returns a specific activity log
// @Summary Get Activity Log
// @Description Get a specific activity log by ID
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Activity Log ID"
// @Success 200 {object} models.ActivityLog "Activity log retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Activity log not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/{id} [get]
func (c *ActivityLogController) Show(ctx *gin.Context) {
	activityID := ctx.Param("id")
	if activityID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Activity ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	activity, err := c.activityLogger.GetActivity(activityID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			helpers.ErrorResponse(ctx, http.StatusNotFound, "Activity log not found", err.Error())
			return
		}
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity log", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, activity)
}

// Store creates a new activity log
// @Summary Create Activity Log
// @Description Create a new activity log entry
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ActivityLogRequest true "Activity log creation request"
// @Success 201 {object} models.ActivityLog "Activity log created"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs [post]
func (c *ActivityLogController) Store(ctx *gin.Context) {
	var req ActivityLogRequest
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

	builder := c.activityLogger.Log(req.Description).
		InLog(req.LogName).
		WithProperties(req.Properties).
		CausedBy(userModel)

	if req.SubjectType != "" && req.SubjectID != "" {
		// Create a minimal subject for logging
		subject := map[string]interface{}{
			"type": req.SubjectType,
			"id":   req.SubjectID,
		}
		builder = builder.PerformOn(subject)
	}

	if req.Event != "" {
		builder = builder.Event(req.Event)
	}

	if req.BatchID != "" {
		builder = builder.BatchID(req.BatchID)
	}

	activity, err := builder.Save()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create activity log", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, activity)
}

// GetUserActivities returns activities for a specific user
// @Summary Get User Activities
// @Description Get activities for a specific user
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "User ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "User activities retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/user/{user_id} [get]
func (c *ActivityLogController) GetUserActivities(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "User ID is required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	filters := map[string]interface{}{
		"causer_id": userID,
		"log_name":  ctx.Query("log_name"),
		"event":     ctx.Query("event"),
		"date_from": ctx.Query("date_from"),
		"date_to":   ctx.Query("date_to"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	activities, total, err := c.activityLogger.GetActivities(page, limit, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user activities", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"user_id":    userID,
		"filters":    filters,
	})
}

// GetModelActivities returns activities for a specific model
// @Summary Get Model Activities
// @Description Get activities for a specific model/subject
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param subject_type path string true "Subject Type"
// @Param subject_id path string true "Subject ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Model activities retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/model/{subject_type}/{subject_id} [get]
func (c *ActivityLogController) GetModelActivities(ctx *gin.Context) {
	subjectType := ctx.Param("subject_type")
	subjectID := ctx.Param("subject_id")

	if subjectType == "" || subjectID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Subject type and ID are required", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	filters := map[string]interface{}{
		"subject_type": subjectType,
		"subject_id":   subjectID,
		"log_name":     ctx.Query("log_name"),
		"event":        ctx.Query("event"),
		"date_from":    ctx.Query("date_from"),
		"date_to":      ctx.Query("date_to"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	activities, total, err := c.activityLogger.GetActivities(page, limit, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get model activities", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities":   activities,
		"total":        total,
		"page":         page,
		"limit":        limit,
		"subject_type": subjectType,
		"subject_id":   subjectID,
		"filters":      filters,
	})
}

// GetStats returns activity statistics
// @Summary Get Activity Statistics
// @Description Get activity statistics and analytics
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Statistics retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/stats [get]
func (c *ActivityLogController) GetStats(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	period := ctx.DefaultQuery("period", "month")

	filters := map[string]interface{}{
		"log_name":  ctx.Query("log_name"),
		"event":     ctx.Query("event"),
		"date_from": ctx.Query("date_from"),
		"date_to":   ctx.Query("date_to"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	stats, err := c.activityLogger.GetStats(period, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get statistics", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, stats)
}

// GetLogNames returns available log names
// @Summary Get Log Names
// @Description Get available log names
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Log names retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/log-names [get]
func (c *ActivityLogController) GetLogNames(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	logNames, err := c.activityLogger.GetLogNames()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get log names", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"log_names": logNames,
	})
}

// GetEvents returns available event types
// @Summary Get Event Types
// @Description Get available event types
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Event types retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/events [get]
func (c *ActivityLogController) GetEvents(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	events, err := c.activityLogger.GetEvents()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get events", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"events": events,
	})
}

// GetSubjectTypes returns available subject types
// @Summary Get Subject Types
// @Description Get available subject types
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Subject types retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/subject-types [get]
func (c *ActivityLogController) GetSubjectTypes(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	subjectTypes, err := c.activityLogger.GetSubjectTypes()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get subject types", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"subject_types": subjectTypes,
	})
}

// Export exports activity logs
// @Summary Export Activity Logs
// @Description Export activity logs to CSV or JSON
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param format query string false "Export format (csv, json)" default("csv")
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Param subject_type query string false "Filter by subject type"
// @Param subject_id query string false "Filter by subject ID"
// @Param causer_id query string false "Filter by causer ID"
// @Param date_from query string false "Filter from date (YYYY-MM-DD)"
// @Param date_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Export completed"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/export [get]
func (c *ActivityLogController) Export(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	format := ctx.DefaultQuery("format", "csv")

	filters := map[string]interface{}{
		"log_name":     ctx.Query("log_name"),
		"event":        ctx.Query("event"),
		"subject_type": ctx.Query("subject_type"),
		"subject_id":   ctx.Query("subject_id"),
		"causer_id":    ctx.Query("causer_id"),
		"date_from":    ctx.Query("date_from"),
		"date_to":      ctx.Query("date_to"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	exportData, err := c.activityLogger.Export(format, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to export activity logs", err.Error())
		return
	}

	// Set appropriate headers for download
	filename := "activity_logs_" + time.Now().Format("2006-01-02_15-04-05")
	if format == "csv" {
		ctx.Header("Content-Type", "text/csv")
		ctx.Header("Content-Disposition", "attachment; filename="+filename+".csv")
		filename += ".csv"
	} else {
		ctx.Header("Content-Type", "application/json")
		ctx.Header("Content-Disposition", "attachment; filename="+filename+".json")
		filename += ".json"
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":  "Export completed successfully",
		"filename": filename,
		"data":     exportData,
		"format":   format,
	})
}

// CleanOld removes old activity logs
// @Summary Clean Old Activity Logs
// @Description Remove activity logs older than specified days
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param days query int false "Days to keep (default: 90)" default(90)
// @Param log_name query string false "Filter by log name"
// @Success 200 {object} map[string]interface{} "Cleanup completed"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/clean [delete]
func (c *ActivityLogController) CleanOld(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "90"))
	logName := ctx.Query("log_name")

	count, err := c.activityLogger.CleanOld(days, logName)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to clean old activity logs", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Old activity logs cleaned successfully",
		"count":   count,
		"days":    days,
	})
}
