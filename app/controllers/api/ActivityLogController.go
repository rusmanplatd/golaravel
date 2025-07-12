package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ActivityLogController handles activity log operations
type ActivityLogController struct {
	activityService *activity.ActivityLogService
	userService     services.UserServiceInterface
}

// NewActivityLogController creates a new activity log controller
func NewActivityLogController(
	activityService *activity.ActivityLogService,
	userService services.UserServiceInterface,
) *ActivityLogController {
	return &ActivityLogController{
		activityService: activityService,
		userService:     userService,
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
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Create filter from query parameters
	filter := &models.ActivityLogFilter{}

	if logName := ctx.Query("log_name"); logName != "" {
		filter.LogName = &logName
	}
	if event := ctx.Query("event"); event != "" {
		filter.Event = &event
	}
	if subjectType := ctx.Query("subject_type"); subjectType != "" {
		filter.SubjectType = &subjectType
	}
	if subjectID := ctx.Query("subject_id"); subjectID != "" {
		filter.SubjectID = &subjectID
	}
	if causerID := ctx.Query("causer_id"); causerID != "" {
		filter.CauserID = &causerID
	}
	if batchID := ctx.Query("batch_id"); batchID != "" {
		filter.BatchID = &batchID
	}

	// Parse date filters
	if dateFrom := ctx.Query("date_from"); dateFrom != "" {
		if parsedDate, err := time.Parse("2006-01-02", dateFrom); err == nil {
			filter.DateFrom = &parsedDate
		}
	}
	if dateTo := ctx.Query("date_to"); dateTo != "" {
		if parsedDate, err := time.Parse("2006-01-02", dateTo); err == nil {
			filter.DateTo = &parsedDate
		}
	}

	activities, total, err := c.activityService.GetActivityLogs(filter, limit, offset)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity logs", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"filters":    filter,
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

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get single activity log by creating a filter
	filter := &models.ActivityLogFilter{}
	activities, _, err := c.activityService.GetActivityLogs(filter, 1, 0)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity log", err.Error())
		return
	}

	// Find the specific activity by ID
	var activity *models.ActivityLog
	for _, a := range activities {
		if a.ID == activityID {
			activity = &a
			break
		}
	}

	if activity == nil {
		helpers.ErrorResponse(ctx, http.StatusNotFound, "Activity log not found", "")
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

	// Create subject if provided
	var subject interface{}
	if req.SubjectType != "" && req.SubjectID != "" {
		subject = map[string]interface{}{
			"type": req.SubjectType,
			"id":   req.SubjectID,
		}
	}

	// Use the service to log custom activity
	err := c.activityService.LogCustomActivity(
		req.Description,
		req.Event,
		subject,
		userModel,
		req.Properties,
	)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create activity log", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message": "Activity log created successfully",
	})
}

// GetUserActivities returns activities for a specific user
// @Summary Get User Activities
// @Description Get paginated activities for a specific user
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "User ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Success 200 {object} map[string]interface{} "User activities retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/user/{user_id} [get]
func (c *ActivityLogController) GetUserActivities(ctx *gin.Context) {
	userID := ctx.Param("user_id")
	if userID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "User ID is required", "")
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Create filter for user activities
	filter := &models.ActivityLogFilter{
		CauserID: &userID,
	}

	if logName := ctx.Query("log_name"); logName != "" {
		filter.LogName = &logName
	}
	if event := ctx.Query("event"); event != "" {
		filter.Event = &event
	}

	activities, total, err := c.activityService.GetActivityLogs(filter, limit, offset)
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
	})
}

// GetModelActivities returns activities for a specific model
// @Summary Get Model Activities
// @Description Get paginated activities for a specific model
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param model_type path string true "Model Type"
// @Param model_id path string true "Model ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Success 200 {object} map[string]interface{} "Model activities retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/model/{model_type}/{model_id} [get]
func (c *ActivityLogController) GetModelActivities(ctx *gin.Context) {
	modelType := ctx.Param("model_type")
	modelID := ctx.Param("model_id")
	if modelType == "" || modelID == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Model type and ID are required", "")
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Create filter for model activities
	filter := &models.ActivityLogFilter{
		SubjectType: &modelType,
		SubjectID:   &modelID,
	}

	if logName := ctx.Query("log_name"); logName != "" {
		filter.LogName = &logName
	}
	if event := ctx.Query("event"); event != "" {
		filter.Event = &event
	}

	activities, total, err := c.activityService.GetActivityLogs(filter, limit, offset)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get model activities", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"model_type": modelType,
		"model_id":   modelID,
	})
}

// GetStats returns activity statistics
// @Summary Get Activity Statistics
// @Description Get activity statistics with optional filters
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "Period (today, week, month, year)"
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Success 200 {object} map[string]interface{} "Activity statistics retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/stats [get]
func (c *ActivityLogController) GetStats(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	period := ctx.Query("period")
	filters := make(map[string]interface{})

	if logName := ctx.Query("log_name"); logName != "" {
		filters["log_name"] = logName
	}
	if event := ctx.Query("event"); event != "" {
		filters["event"] = event
	}

	stats, err := c.activityService.GetStats(period, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get statistics", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, stats)
}

// GetLogNames returns all available log names
// @Summary Get Log Names
// @Description Get all unique log names
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Log names retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/log-names [get]
func (c *ActivityLogController) GetLogNames(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	logNames, err := c.activityService.GetLogNames()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get log names", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"log_names": logNames,
	})
}

// GetEvents returns all available events
// @Summary Get Events
// @Description Get all unique events
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Events retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/events [get]
func (c *ActivityLogController) GetEvents(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	events, err := c.activityService.GetEvents()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get events", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"events": events,
	})
}

// GetSubjectTypes returns all available subject types
// @Summary Get Subject Types
// @Description Get all unique subject types
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Subject types retrieved"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/subject-types [get]
func (c *ActivityLogController) GetSubjectTypes(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	subjectTypes, err := c.activityService.GetSubjectTypes()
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
// @Description Export activity logs in specified format
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param format query string true "Export format (json, csv)"
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Success 200 {object} map[string]interface{} "Activity logs exported"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/export [get]
func (c *ActivityLogController) Export(ctx *gin.Context) {
	format := ctx.Query("format")
	if format == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Format is required", "")
		return
	}

	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	filters := make(map[string]interface{})
	if logName := ctx.Query("log_name"); logName != "" {
		filters["log_name"] = logName
	}
	if event := ctx.Query("event"); event != "" {
		filters["event"] = event
	}

	exportData, err := c.activityService.Export(format, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to export activity logs", err.Error())
		return
	}

	// Set appropriate headers based on format
	switch format {
	case "json":
		ctx.Header("Content-Type", "application/json")
		ctx.Header("Content-Disposition", "attachment; filename=activity_logs.json")
	case "csv":
		ctx.Header("Content-Type", "text/csv")
		ctx.Header("Content-Disposition", "attachment; filename=activity_logs.csv")
	}

	ctx.Data(http.StatusOK, ctx.GetHeader("Content-Type"), exportData)
}

// CleanOld removes old activity logs
// @Summary Clean Old Activity Logs
// @Description Remove activity logs older than specified days
// @Tags Activity Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param days query int true "Days to keep (older logs will be deleted)"
// @Param log_name query string false "Filter by log name"
// @Success 200 {object} map[string]interface{} "Old activity logs cleaned"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 403 {object} map[string]interface{} "Forbidden"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/activity-logs/clean-old [delete]
func (c *ActivityLogController) CleanOld(ctx *gin.Context) {
	daysStr := ctx.Query("days")
	if daysStr == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Days parameter is required", "")
		return
	}

	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid days parameter", "")
		return
	}

	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Check if user has admin permissions
	userModel := user.(*models.User)
	if !userModel.HasRole("admin") {
		helpers.ErrorResponse(ctx, http.StatusForbidden, "Forbidden: Requires admin role", "")
		return
	}

	logName := ctx.Query("log_name")

	count, err := c.activityService.CleanOld(days, logName)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to clean old activity logs", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"message":       "Old activity logs cleaned successfully",
		"deleted_count": count,
		"days_kept":     days,
		"log_name":      logName,
	})
}
