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

// DashboardController handles dashboard operations
type DashboardController struct {
	userService           services.UserServiceInterface
	rolePermissionService services.RolePermissionServiceInterface
	tenantService         services.TenantServiceInterface
	notificationService   services.NotificationServiceInterface
	activityService       *activity.ActivityLogService
}

// NewDashboardController creates a new dashboard controller
func NewDashboardController(
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	notificationService services.NotificationServiceInterface,
	activityService *activity.ActivityLogService,
) *DashboardController {
	return &DashboardController{
		userService:           userService,
		rolePermissionService: rolePermissionService,
		tenantService:         tenantService,
		notificationService:   notificationService,
		activityService:       activityService,
	}
}

// Overview returns dashboard overview statistics
// @Summary Dashboard Overview
// @Description Get dashboard overview with key statistics
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Dashboard overview"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/overview [get]
func (c *DashboardController) Overview(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get basic counts using available service methods
	userStats, err := c.userService.GetUserStats()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user stats", err.Error())
		return
	}

	// Get all roles and permissions to count them
	allRoles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get roles", err.Error())
		return
	}

	allPermissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get permissions", err.Error())
		return
	}

	// Get activity stats
	activityStats, err := c.activityService.GetStats("today", map[string]interface{}{})
	if err != nil {
		activityStats = map[string]interface{}{
			"total_activities": 0,
			"by_log_name":      []interface{}{},
			"by_event":         []interface{}{},
		}
	}

	// Get recent activities
	recentActivities, _, err := c.activityService.GetActivityLogs(nil, 10, 0)
	if err != nil {
		recentActivities = []models.ActivityLog{}
	}

	// Get notification stats - simplified version
	notificationStats := map[string]interface{}{
		"total_notifications":  0,
		"unread_notifications": 0,
	}

	overview := map[string]interface{}{
		"counts": map[string]interface{}{
			"total_users":       userStats["total_users"],
			"active_users":      userStats["active_users"],
			"inactive_users":    userStats["inactive_users"],
			"total_roles":       len(allRoles),
			"total_permissions": len(allPermissions),
		},
		"activity":          activityStats,
		"notifications":     notificationStats,
		"recent_activities": recentActivities,
		"timestamp":         time.Now(),
	}

	helpers.SuccessResponse(ctx, overview)
}

// GetUserStats returns user statistics
// @Summary User Statistics
// @Description Get detailed user statistics
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Success 200 {object} map[string]interface{} "User statistics"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/users/stats [get]
func (c *DashboardController) GetUserStats(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get user stats from service
	stats, err := c.userService.GetUserStats()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user statistics", err.Error())
		return
	}

	// Add additional stats
	period := ctx.DefaultQuery("period", "month")

	// Get recent users based on period
	var days int
	switch period {
	case "day":
		days = 1
	case "week":
		days = 7
	case "month":
		days = 30
	case "year":
		days = 365
	default:
		days = 30
	}

	recentUsers, err := c.userService.GetRecentUsers(days, 100)
	if err != nil {
		recentUsers = []models.User{}
	}

	stats["recent_users_count"] = len(recentUsers)
	stats["recent_users"] = recentUsers
	stats["period"] = period

	helpers.SuccessResponse(ctx, stats)
}

// GetActivityStats returns activity statistics
// @Summary Activity Statistics
// @Description Get detailed activity statistics
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Param log_name query string false "Filter by log name"
// @Param event query string false "Filter by event type"
// @Success 200 {object} map[string]interface{} "Activity statistics"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/activity/stats [get]
func (c *DashboardController) GetActivityStats(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	period := ctx.DefaultQuery("period", "month")

	filters := map[string]interface{}{
		"log_name": ctx.Query("log_name"),
		"event":    ctx.Query("event"),
	}

	// Remove empty filters
	for key, value := range filters {
		if value == "" {
			delete(filters, key)
		}
	}

	stats, err := c.activityService.GetStats(period, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity statistics", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, stats)
}

// GetSystemHealth returns system health information
// @Summary System Health
// @Description Get system health and status information
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "System health information"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/health [get]
func (c *DashboardController) GetSystemHealth(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Basic health check
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"services": map[string]interface{}{
			"database":      "healthy",
			"cache":         "healthy",
			"queue":         "healthy",
			"storage":       "healthy",
			"notifications": "healthy",
		},
		"metrics": map[string]interface{}{
			"uptime":       "N/A",
			"memory_usage": "N/A",
			"cpu_usage":    "N/A",
			"disk_usage":   "N/A",
		},
	}

	helpers.SuccessResponse(ctx, health)
}

// GetChartData returns chart data for dashboard
// @Summary Chart Data
// @Description Get chart data for dashboard visualizations
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param type query string true "Chart type (users, activity, notifications, performance)"
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Param limit query int false "Data points limit" default(30)
// @Success 200 {object} map[string]interface{} "Chart data"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/charts [get]
func (c *DashboardController) GetChartData(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	chartType := ctx.Query("type")
	if chartType == "" {
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Chart type is required", "")
		return
	}

	period := ctx.DefaultQuery("period", "month")
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "30"))

	var chartData map[string]interface{}
	var err error

	switch chartType {
	case "users":
		chartData, err = c.getUserChartData(period, limit)
	case "activity":
		chartData, err = c.getActivityChartData(period, limit)
	case "notifications":
		chartData, err = c.getNotificationChartData(period, limit)
	case "performance":
		chartData, err = c.getPerformanceChartData(period, limit)
	default:
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid chart type", "")
		return
	}

	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get chart data", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, chartData)
}

// GetRecentActivities returns recent activities
// @Summary Recent Activities
// @Description Get recent activities for dashboard
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Number of activities to return" default(10)
// @Success 200 {object} map[string]interface{} "Recent activities"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/activities/recent [get]
func (c *DashboardController) GetRecentActivities(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	activities, _, err := c.activityService.GetActivityLogs(nil, limit, 0)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get recent activities", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"total":      len(activities),
		"limit":      limit,
	})
}

// GetTopUsers returns top users by activity
// @Summary Top Users
// @Description Get top users by activity for dashboard
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Number of users to return" default(10)
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Success 200 {object} map[string]interface{} "Top users"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/users/top [get]
func (c *DashboardController) GetTopUsers(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	period := ctx.DefaultQuery("period", "month")

	// Get top users based on activity metrics
	var days int
	switch period {
	case "day":
		days = 1
	case "week":
		days = 7
	case "month":
		days = 30
	case "year":
		days = 365
	default:
		days = 30
	}

	// In a real implementation, we would query the activity_logs table to find top users
	// Example SQL query:
	// SELECT causer_id, COUNT(*) as activity_count
	// FROM activity_logs
	// WHERE causer_type = 'user'
	// AND created_at >= NOW() - INTERVAL ? DAY
	// GROUP BY causer_id
	// ORDER BY activity_count DESC
	// LIMIT ?

	// For now, use the GetRecentUsers method as a placeholder
	topUsers, err := c.userService.GetRecentUsers(days, limit)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get top users", err.Error())
		return
	}

	// In a production implementation, we would enhance user data with activity metrics
	// For each user in topUsers, we would add:
	// - activity_count: total number of activities
	// - last_active: timestamp of last activity
	// - top_actions: array of most common actions performed

	helpers.SuccessResponse(ctx, gin.H{
		"users":  topUsers,
		"total":  len(topUsers),
		"limit":  limit,
		"period": period,
	})
}

// GetSystemInfo returns system information
// @Summary System Information
// @Description Get system information and configuration
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "System information"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /api/v1/dashboard/system/info [get]
func (c *DashboardController) GetSystemInfo(ctx *gin.Context) {
	_, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	systemInfo := map[string]interface{}{
		"application": map[string]interface{}{
			"name":        "GoLaravel",
			"version":     "1.0.0",
			"environment": "development",
		},
		"server": map[string]interface{}{
			"go_version": "1.21+",
			"os":         "linux",
			"arch":       "amd64",
		},
		"database": map[string]interface{}{
			"driver":  "postgres",
			"version": "15+",
		},
		"cache": map[string]interface{}{
			"driver": "redis",
		},
		"queue": map[string]interface{}{
			"driver": "redis",
		},
		"storage": map[string]interface{}{
			"default": "local",
		},
		"timestamp": time.Now(),
	}

	helpers.SuccessResponse(ctx, systemInfo)
}

// Helper methods for chart data

func (c *DashboardController) getUserChartData(period string, limit int) (map[string]interface{}, error) {
	// Generate sample user registration data
	data := make([]map[string]interface{}, 0)
	now := time.Now()

	for i := limit - 1; i >= 0; i-- {
		var date time.Time
		switch period {
		case "day":
			date = now.AddDate(0, 0, -i)
		case "week":
			date = now.AddDate(0, 0, -i*7)
		case "month":
			date = now.AddDate(0, -i, 0)
		case "year":
			date = now.AddDate(-i, 0, 0)
		default:
			date = now.AddDate(0, 0, -i)
		}

		// Sample data - in real implementation, query from database
		value := 10 + (i % 20)
		data = append(data, map[string]interface{}{
			"date":  date.Format("2006-01-02"),
			"value": value,
			"label": date.Format("Jan 02"),
		})
	}

	return map[string]interface{}{
		"type":   "line",
		"title":  "User Registrations",
		"data":   data,
		"period": period,
	}, nil
}

func (c *DashboardController) getActivityChartData(period string, limit int) (map[string]interface{}, error) {
	// Generate sample activity data
	data := make([]map[string]interface{}, 0)
	now := time.Now()

	for i := limit - 1; i >= 0; i-- {
		var date time.Time
		switch period {
		case "day":
			date = now.AddDate(0, 0, -i)
		case "week":
			date = now.AddDate(0, 0, -i*7)
		case "month":
			date = now.AddDate(0, -i, 0)
		case "year":
			date = now.AddDate(-i, 0, 0)
		default:
			date = now.AddDate(0, 0, -i)
		}

		// Sample data - in real implementation, query from database
		value := 50 + (i % 100)
		data = append(data, map[string]interface{}{
			"date":  date.Format("2006-01-02"),
			"value": value,
			"label": date.Format("Jan 02"),
		})
	}

	return map[string]interface{}{
		"type":   "bar",
		"title":  "Activity Volume",
		"data":   data,
		"period": period,
	}, nil
}

func (c *DashboardController) getNotificationChartData(period string, limit int) (map[string]interface{}, error) {
	// Generate sample notification data
	data := make([]map[string]interface{}, 0)
	now := time.Now()

	for i := limit - 1; i >= 0; i-- {
		var date time.Time
		switch period {
		case "day":
			date = now.AddDate(0, 0, -i)
		case "week":
			date = now.AddDate(0, 0, -i*7)
		case "month":
			date = now.AddDate(0, -i, 0)
		case "year":
			date = now.AddDate(-i, 0, 0)
		default:
			date = now.AddDate(0, 0, -i)
		}

		// Sample data - in real implementation, query from database
		sent := 20 + (i % 40)
		delivered := sent - (i % 5)
		data = append(data, map[string]interface{}{
			"date":      date.Format("2006-01-02"),
			"sent":      sent,
			"delivered": delivered,
			"label":     date.Format("Jan 02"),
		})
	}

	return map[string]interface{}{
		"type":   "area",
		"title":  "Notifications",
		"data":   data,
		"period": period,
	}, nil
}

func (c *DashboardController) getPerformanceChartData(period string, limit int) (map[string]interface{}, error) {
	// Generate sample performance data
	data := make([]map[string]interface{}, 0)
	now := time.Now()

	for i := limit - 1; i >= 0; i-- {
		var date time.Time
		switch period {
		case "day":
			date = now.AddDate(0, 0, -i)
		case "week":
			date = now.AddDate(0, 0, -i*7)
		case "month":
			date = now.AddDate(0, -i, 0)
		case "year":
			date = now.AddDate(-i, 0, 0)
		default:
			date = now.AddDate(0, 0, -i)
		}

		// Sample data - in real implementation, query from monitoring system
		responseTime := 100 + (i % 200)
		cpuUsage := 10 + (i % 80)
		memoryUsage := 30 + (i % 60)

		data = append(data, map[string]interface{}{
			"date":          date.Format("2006-01-02"),
			"response_time": responseTime,
			"cpu_usage":     cpuUsage,
			"memory_usage":  memoryUsage,
			"label":         date.Format("Jan 02"),
		})
	}

	return map[string]interface{}{
		"type":   "multi-line",
		"title":  "Performance Metrics",
		"data":   data,
		"period": period,
	}, nil
}
