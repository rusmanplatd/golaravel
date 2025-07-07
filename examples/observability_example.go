package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/observability"
)

func main() {
	// Initialize observability with custom configuration
	om, err := setupCustomObservability()
	if err != nil {
		log.Fatalf("Failed to setup observability: %v", err)
	}

	// Start observability components
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := om.Start(ctx); err != nil {
		log.Fatalf("Failed to start observability: %v", err)
	}
	defer om.Stop()

	// Setup Gin router with observability middleware
	router := observability.SetupGinWithObservability(om)

	// Add some example routes
	setupExampleRoutes(router, om)

	// Setup graceful shutdown
	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Println("Starting server on :8080")
		log.Println("Dashboard available at: http://localhost:8080/dashboard")
		log.Println("Health checks at: http://localhost:8080/health")
		log.Println("Metrics at: http://localhost:8080/metrics")
		log.Println("Profiling at: http://localhost:6060/debug/pprof/")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// setupCustomObservability demonstrates custom observability configuration
func setupCustomObservability() (*observability.ObservabilityManager, error) {
	config := observability.ObservabilityConfig{
		Enabled:     true,
		ServiceName: "example-service",
		Version:     "1.0.0",
		Environment: "development",

		MetricsConfig: observability.MetricsConfig{
			Type:     "multi", // Use multiple collectors
			Enabled:  true,
			Prefix:   "example_app",
			Interval: 15 * time.Second,
		},

		TracingConfig: observability.TracingConfig{
			Enabled:      true,
			ServiceName:  "example-service",
			SamplingRate: 1.0, // 100% sampling for demo
		},

		HealthConfig: observability.HealthConfig{
			Enabled:  true,
			Interval: 30 * time.Second,
			Timeout:  5 * time.Second,
		},

		DashboardConfig: observability.DashboardConfig{
			Title:       "Example Service Dashboard",
			RefreshRate: 15 * time.Second,
			MaxMetrics:  200,
			MaxTraces:   100,
			Theme:       "light",
		},

		AlertConfig: observability.AlertManagerConfig{
			EvaluationInterval: 15 * time.Second,
			RetentionPeriod:    48 * time.Hour,
			MaxAlerts:          2000,
			GroupWait:          5 * time.Second,
			GroupInterval:      2 * time.Minute,
			RepeatInterval:     6 * time.Hour,
		},

		PerformanceConfig: observability.PerformanceConfig{
			EnableCPUProfiling:    true,
			EnableMemoryProfiling: true,
			EnableBlockProfiling:  true,
			EnableMutexProfiling:  true,
			ProfilingEndpoint:     ":6060",
			MaxAPMEntries:         20000,
			GCStatsInterval:       15 * time.Second,
		},
	}

	om, err := observability.NewObservabilityManager(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create observability manager: %w", err)
	}

	// Setup custom health checks
	if err := setupCustomHealthChecks(om); err != nil {
		return nil, fmt.Errorf("failed to setup health checks: %w", err)
	}

	// Setup custom alerts
	if err := setupCustomAlerts(om); err != nil {
		return nil, fmt.Errorf("failed to setup alerts: %w", err)
	}

	// Setup notification channels
	if err := setupNotificationChannels(om); err != nil {
		return nil, fmt.Errorf("failed to setup notifications: %w", err)
	}

	return om, nil
}

// setupCustomHealthChecks demonstrates custom health check configuration
func setupCustomHealthChecks(om *observability.ObservabilityManager) error {
	healthAggregator := om.GetHealthAggregator()
	if healthAggregator == nil {
		return fmt.Errorf("health aggregator not available")
	}

	// Custom application health check
	appChecker := observability.NewBasicHealthChecker(
		"application",
		func(ctx context.Context) error {
			// Check if application is ready to serve requests
			// This could check database connections, external dependencies, etc.
			return nil
		},
		observability.WithTimeout(3*time.Second),
		observability.WithInterval(30*time.Second),
		observability.WithCritical(true),
		observability.WithMetadata(map[string]interface{}{
			"component": "core",
			"version":   "1.0.0",
		}),
	)
	healthAggregator.AddChecker(appChecker)

	// External API health check
	apiChecker := observability.NewHTTPHealthChecker(
		"external-api",
		"https://jsonplaceholder.typicode.com/posts/1",
		observability.WithHTTPMethod("GET"),
		observability.WithExpectedStatusCode(200),
		observability.WithHTTPHeaders(map[string]string{
			"User-Agent": "GoLaravel-HealthCheck/1.0",
		}),
	)
	healthAggregator.AddChecker(apiChecker)

	// Memory usage health check
	memoryChecker := observability.NewMemoryHealthChecker(
		"memory-usage",
		2*1024*1024*1024, // 2GB limit
		85.0,             // 85% threshold
		observability.WithTimeout(1*time.Second),
		observability.WithInterval(60*time.Second),
		observability.WithCritical(false),
	)
	healthAggregator.AddChecker(memoryChecker)

	return nil
}

// setupCustomAlerts demonstrates custom alert configuration
func setupCustomAlerts(om *observability.ObservabilityManager) error {
	alertManager := om.GetAlertManager()
	if alertManager == nil {
		return fmt.Errorf("alert manager not available")
	}

	// Custom error rate alert
	errorRateRule := observability.AlertRule{
		Name:        "High Error Rate",
		Description: "Alert when error rate exceeds threshold",
		Enabled:     true,
		Level:       observability.AlertLevelCritical,
		Query:       "error_rate_high",
		Condition: observability.AlertCondition{
			Type:      "threshold",
			Operator:  "gt",
			Threshold: 5.0, // 5% error rate
		},
		Duration: 2 * time.Minute,
		Interval: 30 * time.Second,
		Labels: map[string]string{
			"service":  "example-service",
			"type":     "error_rate",
			"severity": "critical",
		},
		Annotations: map[string]string{
			"summary":     "Error rate is above {{.Threshold}}%",
			"description": "The error rate has been above {{.Threshold}}% for more than 2 minutes",
			"runbook":     "https://wiki.example.com/runbooks/high-error-rate",
		},
		Channels: []string{"slack", "email"},
	}
	if err := alertManager.AddRule(errorRateRule); err != nil {
		return fmt.Errorf("failed to add error rate rule: %w", err)
	}

	// Memory usage alert
	memoryRule := observability.AlertRule{
		Name:        "High Memory Usage",
		Description: "Alert when memory usage is high",
		Enabled:     true,
		Level:       observability.AlertLevelWarning,
		Query:       "memory_usage_high",
		Condition: observability.AlertCondition{
			Type:      "threshold",
			Operator:  "gt",
			Threshold: 80.0, // 80% memory usage
		},
		Duration: 5 * time.Minute,
		Interval: 60 * time.Second,
		Labels: map[string]string{
			"service":  "example-service",
			"type":     "resource",
			"resource": "memory",
		},
		Annotations: map[string]string{
			"summary":     "Memory usage is above {{.Threshold}}%",
			"description": "Memory usage has been consistently high",
		},
		Channels: []string{"webhook"},
	}
	if err := alertManager.AddRule(memoryRule); err != nil {
		return fmt.Errorf("failed to add memory rule: %w", err)
	}

	return nil
}

// setupNotificationChannels demonstrates notification channel configuration
func setupNotificationChannels(om *observability.ObservabilityManager) error {
	alertManager := om.GetAlertManager()
	if alertManager == nil {
		return fmt.Errorf("alert manager not available")
	}

	// Slack notification channel
	slackChannel := observability.NewSlackChannel(
		"slack",
		"https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK", // Replace with actual webhook
		"#alerts",
	)
	if err := alertManager.AddChannel(slackChannel); err != nil {
		return fmt.Errorf("failed to add Slack channel: %w", err)
	}

	// Email notification channel
	emailChannel := observability.NewEmailChannel(
		"email",
		"smtp.example.com",
		587,
		"alerts@example.com",
		"password",
		"alerts@example.com",
		[]string{"admin@example.com", "oncall@example.com"},
	)
	if err := alertManager.AddChannel(emailChannel); err != nil {
		return fmt.Errorf("failed to add email channel: %w", err)
	}

	// Webhook notification channel
	webhookChannel := observability.NewWebhookChannel(
		"webhook",
		"http://localhost:8081/alerts",
		observability.WithWebhookMethod("POST"),
		observability.WithWebhookHeaders(map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer your-token-here",
		}),
	)
	if err := alertManager.AddChannel(webhookChannel); err != nil {
		return fmt.Errorf("failed to add webhook channel: %w", err)
	}

	return nil
}

// setupExampleRoutes demonstrates instrumented routes
func setupExampleRoutes(router *gin.Engine, om *observability.ObservabilityManager) {
	// Example API routes
	api := router.Group("/api/v1")
	{
		// Simple endpoint
		api.GET("/hello", func(c *gin.Context) {
			// Demonstrate custom metrics
			if metrics := om.GetMetricsCollector(); metrics != nil {
				metrics.IncrementCounter("hello_requests_total", 1, map[string]string{
					"version": "v1",
				})
			}

			// Demonstrate custom tracing
			if tracer := om.GetTracer(); tracer != nil {
				span, _ := tracer.StartSpan(c.Request.Context(), "hello_processing")
				span.SetTag("user", c.Query("user"))

				// Simulate some work
				time.Sleep(10 * time.Millisecond)

				span.LogKV("message", "Processing completed")
				span.Finish()
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "Hello from GoLaravel!",
				"time":    time.Now(),
			})
		})

		// Endpoint that demonstrates error handling
		api.GET("/error", func(c *gin.Context) {
			// Demonstrate error metrics and tracing
			if metrics := om.GetMetricsCollector(); metrics != nil {
				metrics.IncrementCounter("error_endpoint_calls", 1, map[string]string{
					"endpoint": "/error",
				})
			}

			// Demonstrate APM error recording
			if pm := om.GetPerformanceMonitor(); pm != nil {
				apm := pm.GetAPMCollector()
				apm.RecordError(fmt.Errorf("simulated error"), map[string]interface{}{
					"endpoint": "/error",
					"user_ip":  c.ClientIP(),
				})
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "This is a simulated error for testing",
			})
		})

		// Endpoint that demonstrates slow response
		api.GET("/slow", func(c *gin.Context) {
			// Simulate slow processing
			duration := 2 * time.Second
			time.Sleep(duration)

			// Record custom metrics
			if metrics := om.GetMetricsCollector(); metrics != nil {
				metrics.RecordHistogram("slow_endpoint_duration", duration.Seconds(), map[string]string{
					"endpoint": "/slow",
				})
			}

			c.JSON(http.StatusOK, gin.H{
				"message":  "This was a slow endpoint",
				"duration": duration.String(),
			})
		})

		// Endpoint that demonstrates database simulation
		api.GET("/users/:id", func(c *gin.Context) {
			userID := c.Param("id")

			// Demonstrate nested tracing
			if tracer := om.GetTracer(); tracer != nil {
				span, ctx := tracer.StartSpan(c.Request.Context(), "get_user")
				span.SetTag("user_id", userID)

				// Simulate database query
				dbSpan, _ := tracer.StartSpan(ctx, "database_query")
				dbSpan.SetTag("query", "SELECT * FROM users WHERE id = ?")
				dbSpan.SetTag("table", "users")
				time.Sleep(50 * time.Millisecond)
				dbSpan.Finish()

				// Simulate cache check
				cacheSpan, _ := tracer.StartSpan(ctx, "cache_lookup")
				cacheSpan.SetTag("key", fmt.Sprintf("user:%s", userID))
				time.Sleep(5 * time.Millisecond)
				cacheSpan.Finish()

				span.Finish()
			}

			// Record custom business metrics
			if metrics := om.GetMetricsCollector(); metrics != nil {
				metrics.IncrementCounter("user_lookups_total", 1, map[string]string{
					"user_id": userID,
				})
			}

			c.JSON(http.StatusOK, gin.H{
				"user_id": userID,
				"name":    fmt.Sprintf("User %s", userID),
				"email":   fmt.Sprintf("user%s@example.com", userID),
			})
		})
	}

	// Admin routes
	admin := router.Group("/admin")
	{
		// Trigger alert for testing
		admin.POST("/trigger-alert", func(c *gin.Context) {
			alertManager := om.GetAlertManager()
			if alertManager == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Alert manager not available"})
				return
			}

			// Create a test alert
			testRule := observability.AlertRule{
				Name:        "Test Alert",
				Description: "Manual test alert",
				Enabled:     true,
				Level:       observability.AlertLevelWarning,
				Query:       "test_alert",
				Condition: observability.AlertCondition{
					Type:     "threshold",
					Operator: "eq",
					Value:    "triggered",
				},
				Duration: 1 * time.Second,
				Interval: 1 * time.Second,
				Labels: map[string]string{
					"test": "true",
				},
				Annotations: map[string]string{
					"summary": "This is a test alert triggered manually",
				},
				Channels: []string{"webhook"},
			}

			if err := alertManager.AddRule(testRule); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "Test alert rule created",
				"rule_id": testRule.ID,
			})
		})

		// Reset metrics for testing
		admin.POST("/reset-metrics", func(c *gin.Context) {
			if pm := om.GetPerformanceMonitor(); pm != nil {
				apm := pm.GetAPMCollector()
				apm.Reset()
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "Metrics reset successfully",
			})
		})

		// Get performance stats
		admin.GET("/stats", func(c *gin.Context) {
			stats := make(map[string]interface{})

			if pm := om.GetPerformanceMonitor(); pm != nil {
				apm := pm.GetAPMCollector()
				stats["transactions"] = apm.GetTransactionStats()
				stats["errors"] = apm.GetErrorStats()
				stats["custom_metrics"] = apm.GetCustomMetrics()
			}

			c.JSON(http.StatusOK, stats)
		})
	}

	// Load testing endpoint
	router.GET("/load-test", func(c *gin.Context) {
		// Simulate variable load
		for i := 0; i < 10; i++ {
			go func(index int) {
				// Simulate concurrent requests
				if metrics := om.GetMetricsCollector(); metrics != nil {
					metrics.IncrementCounter("load_test_requests", 1, map[string]string{
						"worker": fmt.Sprintf("%d", index),
					})
				}

				// Simulate work
				time.Sleep(time.Duration(index*10) * time.Millisecond)
			}(i)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Load test initiated",
			"workers": 10,
		})
	})
}
