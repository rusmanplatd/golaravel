package observability

import (
	"context"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Dashboard provides a web interface for observability data
type Dashboard struct {
	metricsCollector MetricsCollector
	tracer           Tracer
	healthAggregator HealthAggregator
	config           DashboardConfig
	templates        *template.Template
	mu               sync.RWMutex
}

// DashboardConfig configures the dashboard
type DashboardConfig struct {
	Title       string
	RefreshRate time.Duration
	MaxMetrics  int
	MaxTraces   int
	MaxLogs     int
	Theme       string
	Timezone    string
}

// NewDashboard creates a new dashboard
func NewDashboard(
	metricsCollector MetricsCollector,
	tracer Tracer,
	healthAggregator HealthAggregator,
	config DashboardConfig,
) *Dashboard {
	if config.Title == "" {
		config.Title = "GoLaravel Observability Dashboard"
	}
	if config.RefreshRate == 0 {
		config.RefreshRate = 30 * time.Second
	}
	if config.MaxMetrics == 0 {
		config.MaxMetrics = 100
	}
	if config.MaxTraces == 0 {
		config.MaxTraces = 50
	}
	if config.MaxLogs == 0 {
		config.MaxLogs = 100
	}
	if config.Theme == "" {
		config.Theme = "light"
	}
	if config.Timezone == "" {
		config.Timezone = "UTC"
	}

	dashboard := &Dashboard{
		metricsCollector: metricsCollector,
		tracer:           tracer,
		healthAggregator: healthAggregator,
		config:           config,
	}

	dashboard.loadTemplates()
	return dashboard
}

// DashboardData represents the data for the dashboard
type DashboardData struct {
	Title       string          `json:"title"`
	Timestamp   time.Time       `json:"timestamp"`
	RefreshRate int             `json:"refresh_rate"`
	Health      HealthReport    `json:"health"`
	Metrics     []MetricData    `json:"metrics"`
	Traces      []TraceData     `json:"traces"`
	System      SystemInfo      `json:"system"`
	Config      DashboardConfig `json:"config"`
	Stats       DashboardStats  `json:"stats"`
	Alerts      []AlertData     `json:"alerts"`
}

// MetricData represents metric data for the dashboard
type MetricData struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Value       float64           `json:"value"`
	Unit        string            `json:"unit"`
	Timestamp   time.Time         `json:"timestamp"`
	Tags        map[string]string `json:"tags"`
	History     []MetricPoint     `json:"history"`
	Description string            `json:"description"`
	Threshold   *MetricThreshold  `json:"threshold,omitempty"`
}

// MetricPoint represents a single metric point
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// MetricThreshold represents metric thresholds for alerting
type MetricThreshold struct {
	Warning  float64 `json:"warning"`
	Critical float64 `json:"critical"`
}

// TraceData represents trace data for the dashboard
type TraceData struct {
	TraceID   string                 `json:"trace_id"`
	SpanID    string                 `json:"span_id"`
	ParentID  string                 `json:"parent_id,omitempty"`
	Operation string                 `json:"operation"`
	Service   string                 `json:"service"`
	StartTime time.Time              `json:"start_time"`
	Duration  time.Duration          `json:"duration"`
	Status    string                 `json:"status"`
	Tags      map[string]interface{} `json:"tags"`
	Logs      []TraceLog             `json:"logs"`
	Error     string                 `json:"error,omitempty"`
}

// TraceLog represents a log entry within a trace
type TraceLog struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
}

// SystemInfo represents system information
type SystemInfo struct {
	Version     string    `json:"version"`
	Environment string    `json:"environment"`
	Hostname    string    `json:"hostname"`
	StartTime   time.Time `json:"start_time"`
	Uptime      string    `json:"uptime"`
	GoVersion   string    `json:"go_version"`
	Platform    string    `json:"platform"`
	CPUCount    int       `json:"cpu_count"`
	MemoryMB    int64     `json:"memory_mb"`
}

// DashboardStats represents dashboard statistics
type DashboardStats struct {
	TotalMetrics      int `json:"total_metrics"`
	TotalTraces       int `json:"total_traces"`
	TotalSpans        int `json:"total_spans"`
	ActiveAlerts      int `json:"active_alerts"`
	HealthyServices   int `json:"healthy_services"`
	UnhealthyServices int `json:"unhealthy_services"`
}

// AlertData represents alert information
type AlertData struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Level      string                 `json:"level"`
	Message    string                 `json:"message"`
	Source     string                 `json:"source"`
	Timestamp  time.Time              `json:"timestamp"`
	Status     string                 `json:"status"`
	Metadata   map[string]interface{} `json:"metadata"`
	Resolved   bool                   `json:"resolved"`
	ResolvedAt *time.Time             `json:"resolved_at,omitempty"`
}

// loadTemplates loads HTML templates for the dashboard
func (d *Dashboard) loadTemplates() {
	d.templates = template.Must(template.New("dashboard").Parse(dashboardTemplate))
}

// RegisterRoutes registers dashboard routes
func (d *Dashboard) RegisterRoutes(router *gin.Engine) {
	dashboard := router.Group("/dashboard")
	{
		dashboard.GET("", d.Index)
		dashboard.GET("/api/data", d.GetData)
		dashboard.GET("/api/metrics", d.GetMetrics)
		dashboard.GET("/api/traces", d.GetTraces)
		dashboard.GET("/api/health", d.GetHealth)
		dashboard.GET("/api/alerts", d.GetAlerts)
		dashboard.GET("/metrics/:name", d.GetMetricDetail)
		dashboard.GET("/traces/:id", d.GetTraceDetail)
		dashboard.Static("/static", "./resources/dashboard/static")
	}
}

// Index serves the main dashboard page
func (d *Dashboard) Index(c *gin.Context) {
	data := d.getDashboardData(c.Request.Context())
	c.HTML(http.StatusOK, "dashboard", data)
}

// GetData returns dashboard data as JSON
func (d *Dashboard) GetData(c *gin.Context) {
	data := d.getDashboardData(c.Request.Context())
	c.JSON(http.StatusOK, data)
}

// GetMetrics returns metrics data
func (d *Dashboard) GetMetrics(c *gin.Context) {
	limit := d.getIntParam(c, "limit", d.config.MaxMetrics)
	offset := d.getIntParam(c, "offset", 0)
	filter := c.Query("filter")

	metrics := d.getMetricsData(limit, offset, filter)
	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
		"total":   len(metrics),
		"limit":   limit,
		"offset":  offset,
	})
}

// GetTraces returns traces data
func (d *Dashboard) GetTraces(c *gin.Context) {
	limit := d.getIntParam(c, "limit", d.config.MaxTraces)
	offset := d.getIntParam(c, "offset", 0)
	service := c.Query("service")
	operation := c.Query("operation")

	traces := d.getTracesData(limit, offset, service, operation)
	c.JSON(http.StatusOK, gin.H{
		"traces": traces,
		"total":  len(traces),
		"limit":  limit,
		"offset": offset,
	})
}

// GetHealth returns health check data
func (d *Dashboard) GetHealth(c *gin.Context) {
	ctx := c.Request.Context()
	health := d.healthAggregator.CheckAll(ctx)
	c.JSON(http.StatusOK, health)
}

// GetAlerts returns alerts data
func (d *Dashboard) GetAlerts(c *gin.Context) {
	alerts := d.getAlertsData()
	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"total":  len(alerts),
	})
}

// GetMetricDetail returns detailed metric information
func (d *Dashboard) GetMetricDetail(c *gin.Context) {
	name := c.Param("name")
	period := c.DefaultQuery("period", "1h")

	metric := d.getMetricDetail(name, period)
	if metric == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Metric not found"})
		return
	}

	c.JSON(http.StatusOK, metric)
}

// GetTraceDetail returns detailed trace information
func (d *Dashboard) GetTraceDetail(c *gin.Context) {
	traceID := c.Param("id")

	trace := d.getTraceDetail(traceID)
	if trace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Trace not found"})
		return
	}

	c.JSON(http.StatusOK, trace)
}

// getDashboardData collects all dashboard data
func (d *Dashboard) getDashboardData(ctx context.Context) DashboardData {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return DashboardData{
		Title:       d.config.Title,
		Timestamp:   time.Now(),
		RefreshRate: int(d.config.RefreshRate.Seconds()),
		Health:      d.healthAggregator.CheckAll(ctx),
		Metrics:     d.getMetricsData(d.config.MaxMetrics, 0, ""),
		Traces:      d.getTracesData(d.config.MaxTraces, 0, "", ""),
		System:      d.getSystemInfo(),
		Config:      d.config,
		Stats:       d.getDashboardStats(),
		Alerts:      d.getAlertsData(),
	}
}

// getMetricsData retrieves metrics data
func (d *Dashboard) getMetricsData(limit, offset int, filter string) []MetricData {
	// This is a simplified implementation
	// TODO: In a real implementation, you would query the metrics collector
	// for actual metric data based on the parameters

	var metrics []MetricData

	// Mock data for demonstration
	if d.metricsCollector != nil {
		// Add some sample metrics
		metrics = append(metrics, MetricData{
			Name:        "http_requests_total",
			Type:        "counter",
			Value:       1234,
			Unit:        "requests",
			Timestamp:   time.Now(),
			Tags:        map[string]string{"method": "GET", "status": "200"},
			Description: "Total HTTP requests",
		})

		metrics = append(metrics, MetricData{
			Name:        "response_time_ms",
			Type:        "histogram",
			Value:       45.6,
			Unit:        "milliseconds",
			Timestamp:   time.Now(),
			Tags:        map[string]string{"endpoint": "/api/users"},
			Description: "HTTP response time",
			Threshold:   &MetricThreshold{Warning: 100, Critical: 500},
		})
	}

	// Apply filter if provided
	if filter != "" {
		var filtered []MetricData
		for _, metric := range metrics {
			if strings.Contains(strings.ToLower(metric.Name), strings.ToLower(filter)) {
				filtered = append(filtered, metric)
			}
		}
		metrics = filtered
	}

	// Apply pagination
	if offset < len(metrics) {
		end := offset + limit
		if end > len(metrics) {
			end = len(metrics)
		}
		metrics = metrics[offset:end]
	} else {
		metrics = []MetricData{}
	}

	return metrics
}

// getTracesData retrieves traces data
func (d *Dashboard) getTracesData(limit, offset int, service, operation string) []TraceData {
	// This is a simplified implementation
	// TODO: In a real implementation, you would query the tracer
	// for actual trace data based on the parameters

	var traces []TraceData

	// Mock data for demonstration
	if d.tracer != nil {
		traces = append(traces, TraceData{
			TraceID:   "01234567890abcdef",
			SpanID:    "abcdef0123456789",
			Operation: "GET /api/users",
			Service:   "user-service",
			StartTime: time.Now().Add(-5 * time.Minute),
			Duration:  45 * time.Millisecond,
			Status:    "success",
			Tags:      map[string]interface{}{"http.method": "GET", "http.status_code": 200},
		})
	}

	// Apply filters
	if service != "" {
		var filtered []TraceData
		for _, trace := range traces {
			if trace.Service == service {
				filtered = append(filtered, trace)
			}
		}
		traces = filtered
	}

	if operation != "" {
		var filtered []TraceData
		for _, trace := range traces {
			if strings.Contains(trace.Operation, operation) {
				filtered = append(filtered, trace)
			}
		}
		traces = filtered
	}

	// Apply pagination
	if offset < len(traces) {
		end := offset + limit
		if end > len(traces) {
			end = len(traces)
		}
		traces = traces[offset:end]
	} else {
		traces = []TraceData{}
	}

	return traces
}

// getSystemInfo retrieves system information
func (d *Dashboard) getSystemInfo() SystemInfo {
	return SystemInfo{
		Version:     "1.0.0",
		Environment: "development",
		Hostname:    "localhost",
		StartTime:   time.Now().Add(-2 * time.Hour),
		Uptime:      "2h 15m",
		GoVersion:   "go1.21.0",
		Platform:    "linux/amd64",
		CPUCount:    8,
		MemoryMB:    16384,
	}
}

// getDashboardStats calculates dashboard statistics
func (d *Dashboard) getDashboardStats() DashboardStats {
	healthReport := d.healthAggregator.CheckAll(context.Background())

	healthyServices := 0
	unhealthyServices := 0

	for _, check := range healthReport.Checks {
		if check.Status == HealthStatusHealthy {
			healthyServices++
		} else {
			unhealthyServices++
		}
	}

	return DashboardStats{
		TotalMetrics:      len(d.getMetricsData(1000, 0, "")),
		TotalTraces:       len(d.getTracesData(1000, 0, "", "")),
		TotalSpans:        len(d.getTracesData(1000, 0, "", "")) * 3, // Estimate
		ActiveAlerts:      len(d.getAlertsData()),
		HealthyServices:   healthyServices,
		UnhealthyServices: unhealthyServices,
	}
}

// getAlertsData retrieves alerts data
func (d *Dashboard) getAlertsData() []AlertData {
	// This is a simplified implementation
	// TODO: In a real implementation, you would have an alerting system
	// that generates and manages alerts

	var alerts []AlertData

	// Mock alert data
	alerts = append(alerts, AlertData{
		ID:        "alert-001",
		Name:      "High Response Time",
		Level:     "warning",
		Message:   "Response time exceeded 100ms threshold",
		Source:    "http_metrics",
		Timestamp: time.Now().Add(-10 * time.Minute),
		Status:    "active",
		Metadata:  map[string]interface{}{"threshold": 100, "current": 145},
		Resolved:  false,
	})

	return alerts
}

// getMetricDetail retrieves detailed metric information
func (d *Dashboard) getMetricDetail(name, period string) *MetricData {
	// This is a simplified implementation
	// TODO: In a real implementation, you would query the metrics store
	// for detailed metric data including history

	metrics := d.getMetricsData(1000, 0, "")
	for _, metric := range metrics {
		if metric.Name == name {
			// Add mock history data
			metric.History = []MetricPoint{
				{Timestamp: time.Now().Add(-1 * time.Hour), Value: 100},
				{Timestamp: time.Now().Add(-45 * time.Minute), Value: 120},
				{Timestamp: time.Now().Add(-30 * time.Minute), Value: 110},
				{Timestamp: time.Now().Add(-15 * time.Minute), Value: 135},
				{Timestamp: time.Now(), Value: metric.Value},
			}
			return &metric
		}
	}

	return nil
}

// getTraceDetail retrieves detailed trace information
func (d *Dashboard) getTraceDetail(traceID string) *TraceData {
	// This is a simplified implementation
	// TODO: In a real implementation, you would query the trace store
	// for detailed trace data including all spans and logs

	traces := d.getTracesData(1000, 0, "", "")
	for _, trace := range traces {
		if trace.TraceID == traceID {
			// Add mock logs
			trace.Logs = []TraceLog{
				{
					Timestamp: trace.StartTime,
					Level:     "info",
					Message:   "Request started",
					Fields:    map[string]interface{}{"user_id": "123"},
				},
				{
					Timestamp: trace.StartTime.Add(trace.Duration),
					Level:     "info",
					Message:   "Request completed",
					Fields:    map[string]interface{}{"status": "success"},
				},
			}
			return &trace
		}
	}

	return nil
}

// getIntParam extracts integer parameter with default
func (d *Dashboard) getIntParam(c *gin.Context, name string, defaultValue int) int {
	if value := c.Query(name); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// Dashboard HTML template
const dashboardTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background-color: #f5f5f5;
            color: #333;
        }
        
        .header {
            background: #2c3e50;
            color: white;
            padding: 1rem 2rem;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        
        .header h1 {
            font-size: 1.5rem;
            font-weight: 600;
        }
        
        .header .subtitle {
            font-size: 0.9rem;
            opacity: 0.8;
            margin-top: 0.25rem;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 2rem;
        }
        
        .dashboard-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
        }
        
        .card {
            background: white;
            border-radius: 8px;
            padding: 1.5rem;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
            border: 1px solid #e0e0e0;
        }
        
        .card h3 {
            font-size: 1.1rem;
            margin-bottom: 1rem;
            color: #2c3e50;
            border-bottom: 2px solid #3498db;
            padding-bottom: 0.5rem;
        }
        
        .metric-value {
            font-size: 2rem;
            font-weight: bold;
            color: #27ae60;
            margin-bottom: 0.5rem;
        }
        
        .metric-label {
            font-size: 0.9rem;
            color: #7f8c8d;
        }
        
        .status-indicator {
            display: inline-block;
            width: 12px;
            height: 12px;
            border-radius: 50%;
            margin-right: 0.5rem;
        }
        
        .status-healthy { background-color: #27ae60; }
        .status-warning { background-color: #f39c12; }
        .status-critical { background-color: #e74c3c; }
        
        .health-check {
            display: flex;
            align-items: center;
            padding: 0.5rem 0;
            border-bottom: 1px solid #ecf0f1;
        }
        
        .health-check:last-child {
            border-bottom: none;
        }
        
        .health-check-name {
            flex: 1;
            font-weight: 500;
        }
        
        .health-check-duration {
            font-size: 0.8rem;
            color: #7f8c8d;
        }
        
        .refresh-indicator {
            position: fixed;
            top: 20px;
            right: 20px;
            background: #3498db;
            color: white;
            padding: 0.5rem 1rem;
            border-radius: 4px;
            font-size: 0.8rem;
            opacity: 0;
            transition: opacity 0.3s;
        }
        
        .refresh-indicator.active {
            opacity: 1;
        }
        
        .alert {
            padding: 0.75rem;
            margin-bottom: 0.5rem;
            border-radius: 4px;
            border-left: 4px solid;
        }
        
        .alert-warning {
            background-color: #fff3cd;
            border-color: #f39c12;
            color: #856404;
        }
        
        .alert-critical {
            background-color: #f8d7da;
            border-color: #e74c3c;
            color: #721c24;
        }
        
        .alert-title {
            font-weight: 600;
            margin-bottom: 0.25rem;
        }
        
        .alert-message {
            font-size: 0.9rem;
        }
        
        .no-data {
            text-align: center;
            color: #7f8c8d;
            font-style: italic;
            padding: 2rem;
        }
        
        @media (max-width: 768px) {
            .container {
                padding: 1rem;
            }
            
            .dashboard-grid {
                grid-template-columns: 1fr;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>{{.Title}}</h1>
        <div class="subtitle">Last updated: {{.Timestamp.Format "2006-01-02 15:04:05 UTC"}}</div>
    </div>
    
    <div class="refresh-indicator" id="refreshIndicator">
        Refreshing...
    </div>
    
    <div class="container">
        <div class="dashboard-grid">
            <!-- System Overview -->
            <div class="card">
                <h3>System Overview</h3>
                <div class="metric-value">{{.System.Uptime}}</div>
                <div class="metric-label">Uptime</div>
                <div style="margin-top: 1rem;">
                    <div><strong>Version:</strong> {{.System.Version}}</div>
                    <div><strong>Environment:</strong> {{.System.Environment}}</div>
                    <div><strong>Go Version:</strong> {{.System.GoVersion}}</div>
                </div>
            </div>
            
            <!-- Health Status -->
            <div class="card">
                <h3>Health Status</h3>
                <div class="metric-value">
                    <span class="status-indicator status-{{if eq .Health.Status "healthy"}}healthy{{else if eq .Health.Status "degraded"}}warning{{else}}critical{{end}}"></span>
                    {{.Health.Status}}
                </div>
                <div class="metric-label">Overall Status</div>
                <div style="margin-top: 1rem;">
                    {{range .Health.Checks}}
                    <div class="health-check">
                        <span class="status-indicator status-{{if eq .Status "healthy"}}healthy{{else if eq .Status "degraded"}}warning{{else}}critical{{end}}"></span>
                        <span class="health-check-name">{{.Name}}</span>
                        <span class="health-check-duration">{{.Duration}}</span>
                    </div>
                    {{end}}
                </div>
            </div>
            
            <!-- Statistics -->
            <div class="card">
                <h3>Statistics</h3>
                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
                    <div>
                        <div class="metric-value">{{.Stats.TotalMetrics}}</div>
                        <div class="metric-label">Metrics</div>
                    </div>
                    <div>
                        <div class="metric-value">{{.Stats.TotalTraces}}</div>
                        <div class="metric-label">Traces</div>
                    </div>
                    <div>
                        <div class="metric-value">{{.Stats.HealthyServices}}</div>
                        <div class="metric-label">Healthy Services</div>
                    </div>
                    <div>
                        <div class="metric-value">{{.Stats.ActiveAlerts}}</div>
                        <div class="metric-label">Active Alerts</div>
                    </div>
                </div>
            </div>
            
            <!-- Recent Metrics -->
            <div class="card">
                <h3>Recent Metrics</h3>
                {{if .Metrics}}
                    {{range .Metrics}}
                    <div style="margin-bottom: 1rem; padding-bottom: 1rem; border-bottom: 1px solid #ecf0f1;">
                        <div style="display: flex; justify-content: space-between; align-items: center;">
                            <strong>{{.Name}}</strong>
                            <span style="font-size: 1.2rem; color: #27ae60;">{{.Value}} {{.Unit}}</span>
                        </div>
                        <div style="font-size: 0.8rem; color: #7f8c8d; margin-top: 0.25rem;">
                            {{.Description}}
                        </div>
                    </div>
                    {{end}}
                {{else}}
                    <div class="no-data">No metrics available</div>
                {{end}}
            </div>
            
            <!-- Recent Traces -->
            <div class="card">
                <h3>Recent Traces</h3>
                {{if .Traces}}
                    {{range .Traces}}
                    <div style="margin-bottom: 1rem; padding-bottom: 1rem; border-bottom: 1px solid #ecf0f1;">
                        <div style="display: flex; justify-content: space-between; align-items: center;">
                            <strong>{{.Operation}}</strong>
                            <span style="font-size: 0.9rem; color: #7f8c8d;">{{.Duration}}</span>
                        </div>
                        <div style="font-size: 0.8rem; color: #7f8c8d; margin-top: 0.25rem;">
                            {{.Service}} • {{.TraceID}}
                        </div>
                    </div>
                    {{end}}
                {{else}}
                    <div class="no-data">No traces available</div>
                {{end}}
            </div>
            
            <!-- Active Alerts -->
            <div class="card">
                <h3>Active Alerts</h3>
                {{if .Alerts}}
                    {{range .Alerts}}
                    <div class="alert alert-{{.Level}}">
                        <div class="alert-title">{{.Name}}</div>
                        <div class="alert-message">{{.Message}}</div>
                        <div style="font-size: 0.8rem; margin-top: 0.5rem; opacity: 0.8;">
                            {{.Timestamp.Format "15:04:05"}} • {{.Source}}
                        </div>
                    </div>
                    {{end}}
                {{else}}
                    <div class="no-data">No active alerts</div>
                {{end}}
            </div>
        </div>
    </div>
    
    <script>
        // Auto-refresh functionality
        let refreshInterval;
        
        function startAutoRefresh() {
            const refreshRate = {{.RefreshRate}} * 1000; // Convert to milliseconds
            
            refreshInterval = setInterval(() => {
                const indicator = document.getElementById('refreshIndicator');
                indicator.classList.add('active');
                
                // Reload the page
                setTimeout(() => {
                    window.location.reload();
                }, 1000);
            }, refreshRate);
        }
        
        function stopAutoRefresh() {
            if (refreshInterval) {
                clearInterval(refreshInterval);
            }
        }
        
        // Start auto-refresh when page loads
        document.addEventListener('DOMContentLoaded', startAutoRefresh);
        
        // Stop auto-refresh when page is hidden
        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                stopAutoRefresh();
            } else {
                startAutoRefresh();
            }
        });
    </script>
</body>
</html>
`
