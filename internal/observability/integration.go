package observability

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ObservabilityManager manages all observability components
type ObservabilityManager struct {
	metricsCollector   MetricsCollector
	tracer             Tracer
	healthAggregator   HealthAggregator
	dashboard          *Dashboard
	alertManager       AlertManager
	performanceMonitor *PerformanceMonitor
	config             ObservabilityConfig
}

// ObservabilityConfig configures the observability system
type ObservabilityConfig struct {
	// Metrics configuration
	MetricsConfig MetricsConfig

	// Tracing configuration
	TracingConfig TracingConfig

	// Health check configuration
	HealthConfig HealthConfig

	// Dashboard configuration
	DashboardConfig DashboardConfig

	// Alerting configuration
	AlertConfig AlertManagerConfig

	// Performance monitoring configuration
	PerformanceConfig PerformanceConfig

	// General configuration
	Enabled     bool
	ServiceName string
	Version     string
	Environment string
	InstanceID  string
}

// MetricsConfig configures metrics collection
type MetricsConfig struct {
	Type     string // "prometheus", "statsd", "inmemory", "multi"
	Address  string
	Prefix   string
	Interval time.Duration
	Enabled  bool
}

// TracingConfig configures distributed tracing
type TracingConfig struct {
	Enabled      bool
	ServiceName  string
	SamplingRate float64
	Endpoint     string
}

// HealthConfig configures health checks
type HealthConfig struct {
	Enabled  bool
	Interval time.Duration
	Timeout  time.Duration
}

// NewObservabilityManager creates a new observability manager
func NewObservabilityManager(config ObservabilityConfig) (*ObservabilityManager, error) {
	if !config.Enabled {
		return &ObservabilityManager{config: config}, nil
	}

	// Set defaults
	if config.ServiceName == "" {
		config.ServiceName = "golaravel-app"
	}
	if config.Version == "" {
		config.Version = "1.0.0"
	}
	if config.Environment == "" {
		config.Environment = "development"
	}
	if config.InstanceID == "" {
		config.InstanceID = generateInstanceID()
	}

	om := &ObservabilityManager{
		config: config,
	}

	// Initialize metrics collector
	if config.MetricsConfig.Enabled {
		metricsCollector, err := om.createMetricsCollector()
		if err != nil {
			return nil, fmt.Errorf("failed to create metrics collector: %w", err)
		}
		om.metricsCollector = metricsCollector
	}

	// Initialize tracer
	if config.TracingConfig.Enabled {
		tracer, err := om.createTracer()
		if err != nil {
			return nil, fmt.Errorf("failed to create tracer: %w", err)
		}
		om.tracer = tracer
	}

	// Initialize health aggregator
	if config.HealthConfig.Enabled {
		healthAggregator, err := om.createHealthAggregator()
		if err != nil {
			return nil, fmt.Errorf("failed to create health aggregator: %w", err)
		}
		om.healthAggregator = healthAggregator
	}

	// Initialize dashboard
	dashboard := NewDashboard(
		om.metricsCollector,
		om.tracer,
		om.healthAggregator,
		config.DashboardConfig,
	)
	om.dashboard = dashboard

	// Initialize alert manager
	alertManager := NewDefaultAlertManager(
		om.metricsCollector,
		om.healthAggregator,
		config.AlertConfig,
	)
	om.alertManager = alertManager

	// Initialize performance monitor
	performanceMonitor := NewPerformanceMonitor(config.PerformanceConfig)
	om.performanceMonitor = performanceMonitor

	return om, nil
}

// Start starts all observability components
func (om *ObservabilityManager) Start(ctx context.Context) error {
	if !om.config.Enabled {
		return nil
	}

	// Start health checks
	if om.healthAggregator != nil {
		om.healthAggregator.StartPeriodicChecks(ctx, om.config.HealthConfig.Interval)
	}

	// Start alert manager
	if om.alertManager != nil {
		if err := om.alertManager.Start(ctx); err != nil {
			return fmt.Errorf("failed to start alert manager: %w", err)
		}
	}

	// Start performance monitor
	if om.performanceMonitor != nil {
		if err := om.performanceMonitor.Start(ctx); err != nil {
			return fmt.Errorf("failed to start performance monitor: %w", err)
		}
	}

	return nil
}

// Stop stops all observability components
func (om *ObservabilityManager) Stop() error {
	if !om.config.Enabled {
		return nil
	}

	// Stop health checks
	if om.healthAggregator != nil {
		om.healthAggregator.StopPeriodicChecks()
	}

	// Stop alert manager
	if om.alertManager != nil {
		if err := om.alertManager.Stop(); err != nil {
			return fmt.Errorf("failed to stop alert manager: %w", err)
		}
	}

	// Stop performance monitor
	if om.performanceMonitor != nil {
		if err := om.performanceMonitor.Stop(); err != nil {
			return fmt.Errorf("failed to stop performance monitor: %w", err)
		}
	}

	return nil
}

// RegisterRoutes registers observability routes with Gin
func (om *ObservabilityManager) RegisterRoutes(router *gin.Engine) {
	if !om.config.Enabled {
		return
	}

	// Health check routes
	if om.healthAggregator != nil {
		healthHandler := NewHealthHandler(om.healthAggregator)
		healthHandler.RegisterHealthRoutes(router)
	}

	// Dashboard routes
	if om.dashboard != nil {
		om.dashboard.RegisterRoutes(router)
	}

	// Metrics endpoint (Prometheus format)
	if om.metricsCollector != nil {
		router.GET("/metrics", om.metricsHandler)
	}
}

// GetMetricsCollector returns the metrics collector
func (om *ObservabilityManager) GetMetricsCollector() MetricsCollector {
	return om.metricsCollector
}

// GetTracer returns the tracer
func (om *ObservabilityManager) GetTracer() Tracer {
	return om.tracer
}

// GetHealthAggregator returns the health aggregator
func (om *ObservabilityManager) GetHealthAggregator() HealthAggregator {
	return om.healthAggregator
}

// GetDashboard returns the dashboard
func (om *ObservabilityManager) GetDashboard() *Dashboard {
	return om.dashboard
}

// GetAlertManager returns the alert manager
func (om *ObservabilityManager) GetAlertManager() AlertManager {
	return om.alertManager
}

// GetPerformanceMonitor returns the performance monitor
func (om *ObservabilityManager) GetPerformanceMonitor() *PerformanceMonitor {
	return om.performanceMonitor
}

// CreateDefaultHealthChecks creates default health checks for common services
func (om *ObservabilityManager) CreateDefaultHealthChecks() error {
	if om.healthAggregator == nil {
		return fmt.Errorf("health aggregator not initialized")
	}

	// Database health check (example)
	dbChecker := NewDatabaseHealthChecker(
		"database",
		func(ctx context.Context) error {
			// This would be replaced with actual database ping
			return nil
		},
		WithTimeout(5*time.Second),
		WithInterval(30*time.Second),
		WithCritical(true),
	)
	om.healthAggregator.AddChecker(dbChecker)

	// Redis health check (example)
	redisChecker := NewRedisHealthChecker(
		"redis",
		func(ctx context.Context) error {
			// This would be replaced with actual Redis ping
			return nil
		},
		WithTimeout(3*time.Second),
		WithInterval(30*time.Second),
		WithCritical(false),
	)
	om.healthAggregator.AddChecker(redisChecker)

	// HTTP dependency health check (example)
	httpChecker := NewHTTPHealthChecker(
		"external-api",
		"https://api.example.com/health",
		WithHTTPMethod("GET"),
		WithExpectedStatusCode(200),
	)
	om.healthAggregator.AddChecker(httpChecker)

	// Memory health check
	memoryChecker := NewMemoryHealthChecker(
		"memory",
		1024*1024*1024, // 1GB
		80.0,           // 80%
		WithTimeout(1*time.Second),
		WithInterval(60*time.Second),
		WithCritical(false),
	)
	om.healthAggregator.AddChecker(memoryChecker)

	// Disk space health check
	diskChecker := NewDiskSpaceHealthChecker(
		"disk",
		"/",
		1024*1024*1024, // 1GB
		10.0,           // 10%
		WithTimeout(1*time.Second),
		WithInterval(60*time.Second),
		WithCritical(true),
	)
	om.healthAggregator.AddChecker(diskChecker)

	return nil
}

// CreateDefaultAlerts creates default alert rules
func (om *ObservabilityManager) CreateDefaultAlerts() error {
	if om.alertManager == nil {
		return fmt.Errorf("alert manager not initialized")
	}

	// High response time alert
	responseTimeRule := AlertRule{
		Name:        "High Response Time",
		Description: "Alert when response time is high",
		Enabled:     true,
		Level:       AlertLevelWarning,
		Query:       "response_time_high",
		Condition: AlertCondition{
			Type:      "threshold",
			Operator:  "gt",
			Threshold: 100.0, // 100ms
		},
		Duration: 5 * time.Minute,
		Interval: 30 * time.Second,
		Labels: map[string]string{
			"service": om.config.ServiceName,
			"type":    "performance",
		},
		Annotations: map[string]string{
			"summary":     "Response time is above threshold",
			"description": "The average response time has been above 100ms for more than 5 minutes",
		},
		Channels: []string{"default"},
	}
	if err := om.alertManager.AddRule(responseTimeRule); err != nil {
		return fmt.Errorf("failed to add response time rule: %w", err)
	}

	// Health check failure alert
	healthRule := AlertRule{
		Name:        "Health Check Failed",
		Description: "Alert when health checks fail",
		Enabled:     true,
		Level:       AlertLevelCritical,
		Query:       "health_check_failed",
		Condition: AlertCondition{
			Type:     "threshold",
			Operator: "eq",
			Value:    "unhealthy",
		},
		Duration: 1 * time.Minute,
		Interval: 30 * time.Second,
		Labels: map[string]string{
			"service": om.config.ServiceName,
			"type":    "health",
		},
		Annotations: map[string]string{
			"summary":     "Service health check failed",
			"description": "One or more critical health checks are failing",
		},
		Channels: []string{"default"},
	}
	if err := om.alertManager.AddRule(healthRule); err != nil {
		return fmt.Errorf("failed to add health rule: %w", err)
	}

	return nil
}

// AddNotificationChannels adds default notification channels
func (om *ObservabilityManager) AddNotificationChannels() error {
	if om.alertManager == nil {
		return fmt.Errorf("alert manager not initialized")
	}

	// Add a webhook channel (example)
	webhookChannel := NewWebhookChannel(
		"default",
		"http://localhost:8080/webhook/alerts",
		WithWebhookMethod("POST"),
		WithWebhookHeaders(map[string]string{
			"Content-Type": "application/json",
			"X-Source":     "golaravel-alerts",
		}),
	)
	if err := om.alertManager.AddChannel(webhookChannel); err != nil {
		return fmt.Errorf("failed to add webhook channel: %w", err)
	}

	return nil
}

// createMetricsCollector creates the appropriate metrics collector
func (om *ObservabilityManager) createMetricsCollector() (MetricsCollector, error) {
	config := om.config.MetricsConfig

	switch config.Type {
	case "prometheus":
		return NewPrometheusMetricsCollector(PrometheusConfig{
			Address: config.Address,
			Prefix:  config.Prefix,
		}), nil

	case "statsd":
		return NewStatsDMetricsCollector(StatsDConfig{
			Address: config.Address,
			Prefix:  config.Prefix,
		})

	case "inmemory":
		return NewInMemoryMetricsCollector(InMemoryConfig{
			RetentionPeriod: 24 * time.Hour,
			MaxMetrics:      10000,
		}), nil

	case "multi":
		// Create multiple collectors
		prometheus := NewPrometheusMetricsCollector(PrometheusConfig{
			Address: config.Address,
			Prefix:  config.Prefix,
		})

		inmemory := NewInMemoryMetricsCollector(InMemoryConfig{
			RetentionPeriod: 24 * time.Hour,
			MaxMetrics:      10000,
		})

		return NewMultiMetricsCollector([]MetricsCollector{prometheus, inmemory}), nil

	default:
		return NewInMemoryMetricsCollector(InMemoryConfig{
			RetentionPeriod: 24 * time.Hour,
			MaxMetrics:      10000,
		}), nil
	}
}

// createTracer creates the tracer
func (om *ObservabilityManager) createTracer() (Tracer, error) {
	config := om.config.TracingConfig

	sampler := NewProbabilisticSampler(config.SamplingRate)
	exporter := NewConsoleExporter() // Default to console, can be extended

	return NewBasicTracer(config.ServiceName, sampler, exporter), nil
}

// createHealthAggregator creates the health aggregator
func (om *ObservabilityManager) createHealthAggregator() (HealthAggregator, error) {
	return NewDefaultHealthAggregator(
		WithVersion(om.config.Version),
		WithEnvironment(om.config.Environment),
		WithInstanceID(om.config.InstanceID),
	), nil
}

// metricsHandler handles Prometheus metrics endpoint
func (om *ObservabilityManager) metricsHandler(c *gin.Context) {
	// This is a simplified implementation
	// In a real implementation, you would export metrics in Prometheus format
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.String(http.StatusOK, "# HELP http_requests_total Total HTTP requests\n# TYPE http_requests_total counter\nhttp_requests_total 42\n")
}

// generateInstanceID generates a unique instance ID
func generateInstanceID() string {
	// In a real implementation, this might use hostname + PID or similar
	return fmt.Sprintf("instance-%d", time.Now().Unix())
}

// Middleware functions for Gin integration

// MetricsMiddleware adds metrics collection to HTTP requests
func (om *ObservabilityManager) MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if om.metricsCollector == nil {
			c.Next()
			return
		}

		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		// Record metrics
		tags := map[string]string{
			"method": method,
			"path":   path,
			"status": fmt.Sprintf("%d", status),
		}

		om.metricsCollector.IncrementCounter("http_requests_total", tags)
		om.metricsCollector.RecordHistogram("http_request_duration_seconds", float64(duration.Seconds()), tags)

		if status >= 400 {
			om.metricsCollector.IncrementCounter("http_errors_total", tags)
		}
	}
}

// TracingMiddleware adds distributed tracing to HTTP requests
func (om *ObservabilityManager) TracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if om.tracer == nil {
			c.Next()
			return
		}

		// Extract trace context from headers
		spanContext := om.tracer.Extract(c.Request.Header)

		// Start new span
		operationName := fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path)
		span := om.tracer.StartSpan(operationName, WithParent(spanContext))
		defer span.Finish()

		// Add span to context
		ctx := context.WithValue(c.Request.Context(), "span", span)
		c.Request = c.Request.WithContext(ctx)

		// Add trace headers to response
		headers := make(http.Header)
		om.tracer.Inject(span.Context(), headers)
		for key, values := range headers {
			for _, value := range values {
				c.Header(key, value)
			}
		}

		// Add span tags
		span.SetTag("http.method", c.Request.Method)
		span.SetTag("http.url", c.Request.URL.String())
		span.SetTag("component", "http-server")

		c.Next()

		// Set final span attributes
		span.SetTag("http.status_code", c.Writer.Status())
		if c.Writer.Status() >= 400 {
			span.SetTag("error", true)
		}
	}
}

// PerformanceMiddleware adds performance monitoring to HTTP requests
func (om *ObservabilityManager) PerformanceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if om.performanceMonitor == nil {
			c.Next()
			return
		}

		apm := om.performanceMonitor.GetAPMCollector()
		operationName := fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path)

		timer := NewTransactionTimer(operationName, apm)
		timer.AddMetadata("method", c.Request.Method)
		timer.AddMetadata("path", c.Request.URL.Path)
		timer.AddMetadata("user_agent", c.Request.UserAgent())

		c.Next()

		timer.AddMetadata("status_code", c.Writer.Status())
		timer.AddMetadata("response_size", c.Writer.Size())

		if c.Writer.Status() >= 400 {
			timer.FinishWithError(fmt.Errorf("HTTP %d", c.Writer.Status()))
		} else {
			timer.Finish()
		}
	}
}

// WithParent creates a span option for parent context
func WithParent(parent SpanContext) SpanOption {
	return func(options *SpanOptions) {
		if parent != nil {
			options.References = append(options.References, SpanReference{
				Type:    "child_of",
				Context: parent,
			})
		}
	}
}

// Example usage and setup functions

// SetupObservability sets up observability with sensible defaults
func SetupObservability(serviceName, version, environment string) (*ObservabilityManager, error) {
	config := ObservabilityConfig{
		Enabled:     true,
		ServiceName: serviceName,
		Version:     version,
		Environment: environment,

		MetricsConfig: MetricsConfig{
			Type:     "inmemory",
			Enabled:  true,
			Interval: 30 * time.Second,
		},

		TracingConfig: TracingConfig{
			Enabled:      true,
			ServiceName:  serviceName,
			SamplingRate: 0.1, // 10% sampling
		},

		HealthConfig: HealthConfig{
			Enabled:  true,
			Interval: 30 * time.Second,
			Timeout:  5 * time.Second,
		},

		DashboardConfig: DashboardConfig{
			Title:       fmt.Sprintf("%s Observability Dashboard", serviceName),
			RefreshRate: 30 * time.Second,
			MaxMetrics:  100,
			MaxTraces:   50,
			Theme:       "light",
		},

		AlertConfig: AlertManagerConfig{
			EvaluationInterval: 30 * time.Second,
			RetentionPeriod:    24 * time.Hour,
			MaxAlerts:          1000,
		},

		PerformanceConfig: PerformanceConfig{
			EnableCPUProfiling:    true,
			EnableMemoryProfiling: true,
			EnableBlockProfiling:  false,
			EnableMutexProfiling:  false,
			ProfilingEndpoint:     ":6060",
			MaxAPMEntries:         10000,
			GCStatsInterval:       30 * time.Second,
		},
	}

	om, err := NewObservabilityManager(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create observability manager: %w", err)
	}

	// Set up default health checks
	if err := om.CreateDefaultHealthChecks(); err != nil {
		return nil, fmt.Errorf("failed to create default health checks: %w", err)
	}

	// Set up default alerts
	if err := om.CreateDefaultAlerts(); err != nil {
		return nil, fmt.Errorf("failed to create default alerts: %w", err)
	}

	// Set up notification channels
	if err := om.AddNotificationChannels(); err != nil {
		return nil, fmt.Errorf("failed to add notification channels: %w", err)
	}

	return om, nil
}

// SetupGinWithObservability sets up a Gin router with observability middleware
func SetupGinWithObservability(om *ObservabilityManager) *gin.Engine {
	router := gin.New()

	// Add observability middleware
	router.Use(om.MetricsMiddleware())
	router.Use(om.TracingMiddleware())
	router.Use(om.PerformanceMiddleware())

	// Add standard middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Register observability routes
	om.RegisterRoutes(router)

	return router
}
