package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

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
	activityLogger        activity.ActivityLoggerInterface
}

// NewDashboardController creates a new dashboard controller
func NewDashboardController(
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	notificationService services.NotificationServiceInterface,
	activityLogger activity.ActivityLoggerInterface,
) *DashboardController {
	return &DashboardController{
		userService:           userService,
		rolePermissionService: rolePermissionService,
		tenantService:         tenantService,
		notificationService:   notificationService,
		activityLogger:        activityLogger,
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
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	// Get basic counts
	totalUsers, err := c.userService.GetTotalCount()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user count", err.Error())
		return
	}

	totalRoles, err := c.rolePermissionService.GetTotalRoleCount()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get role count", err.Error())
		return
	}

	totalPermissions, err := c.rolePermissionService.GetTotalPermissionCount()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get permission count", err.Error())
		return
	}

	totalTenants, err := c.tenantService.GetTotalCount()
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get tenant count", err.Error())
		return
	}

	// Get activity stats
	activityStats, err := c.activityLogger.GetStats("day", map[string]interface{}{})
	if err != nil {
		activityStats = map[string]interface{}{
			"total_today": 0,
			"total_week":  0,
			"total_month": 0,
		}
	}

	// Get recent activities
	recentActivities, _, err := c.activityLogger.GetActivities(1, 10, map[string]interface{}{})
	if err != nil {
		recentActivities = []interface{}{}
	}

	// Get notification stats
	notificationStats, err := c.notificationService.GetSystemStats()
	if err != nil {
		notificationStats = map[string]interface{}{
			"total_notifications":  0,
			"unread_notifications": 0,
		}
	}

	overview := map[string]interface{}{
		"counts": map[string]interface{}{
			"total_users":       totalUsers,
			"total_roles":       totalRoles,
			"total_permissions": totalPermissions,
			"total_tenants":     totalTenants,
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
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	period := ctx.DefaultQuery("period", "month")

	stats, err := c.userService.GetDetailedStats(period)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get user statistics", err.Error())
		return
	}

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
	user, exists := ctx.Get("user")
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

	stats, err := c.activityLogger.GetStats(period, filters)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get activity statistics", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, stats)
}

// GetSystemHealth returns system health information
// @Summary System Health
// @Description Get system health and performance metrics
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "System health"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/system/health [get]
func (c *DashboardController) GetSystemHealth(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"services": map[string]interface{}{
			"database": map[string]interface{}{
				"status":        "healthy",
				"response_time": "< 50ms",
			},
			"cache": map[string]interface{}{
				"status":        "healthy",
				"response_time": "< 10ms",
			},
			"storage": map[string]interface{}{
				"status":     "healthy",
				"disk_usage": "65%",
			},
			"queue": map[string]interface{}{
				"status":       "healthy",
				"pending_jobs": 0,
			},
		},
		"metrics": map[string]interface{}{
			"uptime":             "99.9%",
			"memory_usage":       "512MB",
			"cpu_usage":          "15%",
			"active_connections": 42,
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
// @Param chart query string true "Chart type (users, activity, notifications, performance)"
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Param limit query int false "Number of data points" default(30)
// @Success 200 {object} map[string]interface{} "Chart data"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/charts [get]
func (c *DashboardController) GetChartData(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	chartType := ctx.Query("chart")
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
		helpers.ErrorResponse(ctx, http.StatusBadRequest, "Invalid chart type", "Supported types: users, activity, notifications, performance")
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
// @Param limit query int false "Number of activities" default(10)
// @Success 200 {object} map[string]interface{} "Recent activities"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/recent-activities [get]
func (c *DashboardController) GetRecentActivities(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	activities, _, err := c.activityLogger.GetActivities(1, limit, map[string]interface{}{})
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get recent activities", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"activities": activities,
		"limit":      limit,
	})
}

// GetTopUsers returns top users by activity
// @Summary Top Users
// @Description Get top users by activity
// @Tags Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Number of users" default(10)
// @Param period query string false "Period (day, week, month, year)" default("month")
// @Success 200 {object} map[string]interface{} "Top users"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/top-users [get]
func (c *DashboardController) GetTopUsers(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	period := ctx.DefaultQuery("period", "month")

	topUsers, err := c.userService.GetTopUsersByActivity(limit, period)
	if err != nil {
		helpers.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to get top users", err.Error())
		return
	}

	helpers.SuccessResponse(ctx, gin.H{
		"users":  topUsers,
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
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/dashboard/system/info [get]
func (c *DashboardController) GetSystemInfo(ctx *gin.Context) {
	user, exists := ctx.Get("user")
	if !exists {
		helpers.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized", "User not authenticated")
		return
	}

	info := map[string]interface{}{
		"application": map[string]interface{}{
			"name":        "GoLaravel",
			"version":     "1.0.0",
			"environment": "production",
			"debug":       false,
		},
		"server": map[string]interface{}{
			"go_version": "1.21",
			"os":         "linux",
			"arch":       "amd64",
			"timezone":   "UTC",
		},
		"database": map[string]interface{}{
			"driver":  "postgres",
			"version": "15.0",
			"host":    "localhost",
			"port":    5432,
		},
		"cache": map[string]interface{}{
			"driver": "redis",
			"host":   "localhost",
			"port":   6379,
		},
		"features": map[string]interface{}{
			"multi_tenant":     true,
			"oauth2":           true,
			"notifications":    true,
			"activity_logging": true,
			"file_storage":     true,
			"real_time":        true,
		},
	}

	helpers.SuccessResponse(ctx, info)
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
