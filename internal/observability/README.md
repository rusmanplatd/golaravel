# GoLaravel Observability System

A comprehensive observability solution for the GoLaravel framework, providing metrics collection, distributed tracing, health monitoring, alerting, performance profiling, and a web dashboard.

## Features

### 📊 Metrics Collection
- **Multiple Backends**: Prometheus, StatsD, In-Memory
- **Metric Types**: Counters, Gauges, Histograms, Timers
- **Multi-Collector**: Broadcast to multiple backends simultaneously
- **Configurable Sampling**: Rate limiting and batching support

### 🔍 Distributed Tracing
- **OpenTelemetry Compatible**: Standard interfaces and data models
- **Context Propagation**: HTTP headers and binary formats
- **Span Relationships**: Parent-child and follows-from references
- **Sampling**: Probabilistic, rate-limiting, and rule-based sampling
- **Multiple Exporters**: Console, File, HTTP, and custom exporters

### 🏥 Health Monitoring
- **Built-in Checks**: Database, Redis, HTTP, Disk Space, Memory
- **Custom Checks**: Easy to implement custom health checkers
- **Concurrent Execution**: Parallel health check execution with timeouts
- **Status Levels**: Healthy, Unhealthy, Degraded, Unknown
- **HTTP Endpoints**: `/health`, `/health/live`, `/health/ready`

### 🚨 Alerting System
- **Rule-based Alerts**: Flexible condition matching
- **Multiple Channels**: Email, Slack, Webhook notifications
- **Alert Management**: Silencing, grouping, and deduplication
- **Notification Retry**: Automatic retry with exponential backoff

### 📈 Performance Profiling
- **pprof Integration**: CPU, memory, goroutine, block, mutex profiling
- **APM Monitoring**: Transaction tracking and error recording
- **System Metrics**: GC stats, memory usage, goroutine counts
- **Custom Metrics**: Application-specific performance metrics

### 📱 Web Dashboard
- **Real-time Monitoring**: Auto-refreshing metrics and traces
- **Responsive Design**: Mobile-friendly interface
- **System Information**: Service details and health status
- **Alert Display**: Active alerts and notification history

## Quick Start

### Basic Setup

```go
package main

import (
    "context"
    "log"
    "time"
    
    "github.com/rusman-plat-d/golaravel/internal/observability"
)

func main() {
    // Basic configuration
    config := observability.ObservabilityConfig{
        Enabled:     true,
        ServiceName: "my-service",
        Version:     "1.0.0",
        Environment: "development",
        
        MetricsConfig: observability.MetricsConfig{
            Enabled:  true,
            Type:     "prometheus",
            Prefix:   "myapp",
            Interval: 15 * time.Second,
        },
        
        TracingConfig: observability.TracingConfig{
            Enabled:      true,
            ServiceName:  "my-service",
            SamplingRate: 1.0,
        },
        
        HealthConfig: observability.HealthConfig{
            Enabled:  true,
            Interval: 30 * time.Second,
            Timeout:  5 * time.Second,
        },
    }
    
    // Create observability manager
    om, err := observability.NewObservabilityManager(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // Start observability
    ctx := context.Background()
    if err := om.Start(ctx); err != nil {
        log.Fatal(err)
    }
    defer om.Stop()
    
    // Your application code here...
}
```

### Gin Integration

```go
import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/observability"
)

func main() {
    // Setup observability
    om, err := observability.NewObservabilityManager(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // Create Gin router with observability middleware
    router := observability.SetupGinWithObservability(om)
    
    // Add your routes
    router.GET("/api/users", getUsersHandler)
    
    router.Run(":8080")
}
```

## Configuration

### Complete Configuration Example

```go
config := observability.ObservabilityConfig{
    Enabled:     true,
    ServiceName: "example-service",
    Version:     "1.0.0",
    Environment: "production",
    
    MetricsConfig: observability.MetricsConfig{
        Type:     "multi", // prometheus, statsd, memory, multi
        Enabled:  true,
        Prefix:   "myapp",
        Interval: 15 * time.Second,
        
        // Prometheus specific
        PrometheusConfig: observability.PrometheusConfig{
            Namespace: "myapp",
            Registry:  nil, // Use default registry
        },
        
        // StatsD specific
        StatsDConfig: observability.StatsDConfig{
            Address: "localhost:8125",
            Network: "udp",
        },
        
        // In-memory specific
        InMemoryConfig: observability.InMemoryConfig{
            MaxEntries:      10000,
            RetentionPeriod: 1 * time.Hour,
        },
    },
    
    TracingConfig: observability.TracingConfig{
        Enabled:      true,
        ServiceName:  "example-service",
        SamplingRate: 0.1, // 10% sampling
        
        Sampler: observability.SamplerConfig{
            Type:      "probabilistic",
            Rate:      0.1,
            MaxTraces: 1000,
        },
        
        Exporter: observability.ExporterConfig{
            Type:      "http",
            Endpoint:  "http://jaeger:14268/api/traces",
            BatchSize: 100,
            Timeout:   5 * time.Second,
        },
    },
    
    HealthConfig: observability.HealthConfig{
        Enabled:  true,
        Interval: 30 * time.Second,
        Timeout:  5 * time.Second,
    },
    
    DashboardConfig: observability.DashboardConfig{
        Title:       "My Service Dashboard",
        RefreshRate: 15 * time.Second,
        MaxMetrics:  200,
        MaxTraces:   100,
        Theme:       "dark",
    },
    
    AlertConfig: observability.AlertManagerConfig{
        EvaluationInterval: 15 * time.Second,
        RetentionPeriod:    48 * time.Hour,
        MaxAlerts:          1000,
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
        MaxAPMEntries:         10000,
        GCStatsInterval:       30 * time.Second,
    },
}
```

## Usage Examples

### Custom Metrics

```go
// Get metrics collector
metrics := om.GetMetricsCollector()

// Counter
metrics.IncrementCounter("requests_total", 1, map[string]string{
    "method": "GET",
    "status": "200",
})

// Gauge
metrics.SetGauge("active_connections", 42, map[string]string{
    "server": "web-1",
})

// Histogram
metrics.RecordHistogram("request_duration_seconds", 0.123, map[string]string{
    "endpoint": "/api/users",
})

// Timer
timer := metrics.StartTimer("database_query_duration", map[string]string{
    "table": "users",
})
// ... do database query
timer.Stop()
```

### Distributed Tracing

```go
// Get tracer
tracer := om.GetTracer()

// Start a span
span, ctx := tracer.StartSpan(context.Background(), "process_user")
span.SetTag("user_id", "12345")

// Child span
childSpan, _ := tracer.StartSpan(ctx, "database_query")
childSpan.SetTag("query", "SELECT * FROM users WHERE id = ?")
childSpan.SetTag("table", "users")

// Log structured data
childSpan.LogFields(
    observability.LogField{Key: "query.duration", Value: "50ms"},
    observability.LogField{Key: "query.rows", Value: 1},
)

childSpan.Finish()
span.Finish()
```

### Health Checks

```go
// Get health aggregator
health := om.GetHealthAggregator()

// Add custom health check
checker := observability.NewBasicHealthChecker(
    "my-service",
    func(ctx context.Context) error {
        // Check if service is healthy
        return checkServiceHealth()
    },
    observability.WithTimeout(3*time.Second),
    observability.WithInterval(30*time.Second),
    observability.WithCritical(true),
)

health.AddChecker(checker)

// HTTP health check
httpChecker := observability.NewHTTPHealthChecker(
    "external-api",
    "https://api.example.com/health",
    observability.WithExpectedStatusCode(200),
)
health.AddChecker(httpChecker)
```

### Alerting

```go
// Get alert manager
alerts := om.GetAlertManager()

// Add alert rule
rule := observability.AlertRule{
    Name:        "High Error Rate",
    Description: "Alert when error rate exceeds 5%",
    Enabled:     true,
    Level:       observability.AlertLevelCritical,
    Query:       "error_rate_high",
    Condition: observability.AlertCondition{
        Type:      "threshold",
        Operator:  "gt",
        Threshold: 5.0,
    },
    Duration: 2 * time.Minute,
    Interval: 30 * time.Second,
    Channels: []string{"slack", "email"},
}

alerts.AddRule(rule)

// Add notification channels
slackChannel := observability.NewSlackChannel(
    "slack",
    "https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK",
    "#alerts",
)
alerts.AddChannel(slackChannel)
```

### Performance Monitoring

```go
// Get performance monitor
pm := om.GetPerformanceMonitor()

// Start transaction
tx := pm.StartTransaction("user_registration", "web")
tx.SetUser("user123")
tx.SetCustom("plan", "premium")

// Record custom metric
apm := pm.GetAPMCollector()
apm.RecordCustomMetric("user_registrations", 1, map[string]interface{}{
    "plan": "premium",
    "source": "web",
})

// Record error
apm.RecordError(fmt.Errorf("validation failed"), map[string]interface{}{
    "user_id": "user123",
    "field": "email",
})

// End transaction
tx.End()
```

## HTTP Endpoints

When the observability system is running, the following endpoints are available:

### Health Endpoints
- `GET /health` - Overall health status
- `GET /health/live` - Liveness probe
- `GET /health/ready` - Readiness probe

### Metrics Endpoints
- `GET /metrics` - Prometheus metrics (if enabled)
- `GET /metrics/json` - JSON metrics

### Dashboard
- `GET /dashboard` - Web dashboard
- `GET /dashboard/api/metrics` - Metrics API
- `GET /dashboard/api/traces` - Traces API
- `GET /dashboard/api/health` - Health API
- `GET /dashboard/api/alerts` - Alerts API

### Profiling (if enabled)
- `GET /debug/pprof/` - pprof index
- `GET /debug/pprof/profile` - CPU profile
- `GET /debug/pprof/heap` - Memory profile
- `GET /debug/pprof/goroutine` - Goroutine profile

## Environment Variables

The observability system supports configuration via environment variables:

```bash
# General
OBSERVABILITY_ENABLED=true
OBSERVABILITY_SERVICE_NAME=my-service
OBSERVABILITY_VERSION=1.0.0
OBSERVABILITY_ENVIRONMENT=production

# Metrics
OBSERVABILITY_METRICS_ENABLED=true
OBSERVABILITY_METRICS_TYPE=prometheus
OBSERVABILITY_METRICS_PREFIX=myapp
OBSERVABILITY_METRICS_INTERVAL=15s

# Tracing
OBSERVABILITY_TRACING_ENABLED=true
OBSERVABILITY_TRACING_SAMPLING_RATE=0.1
OBSERVABILITY_TRACING_EXPORTER_ENDPOINT=http://jaeger:14268/api/traces

# Health
OBSERVABILITY_HEALTH_ENABLED=true
OBSERVABILITY_HEALTH_INTERVAL=30s
OBSERVABILITY_HEALTH_TIMEOUT=5s

# Dashboard
OBSERVABILITY_DASHBOARD_TITLE="My Service Dashboard"
OBSERVABILITY_DASHBOARD_REFRESH_RATE=15s
OBSERVABILITY_DASHBOARD_THEME=dark

# Performance
OBSERVABILITY_PERFORMANCE_CPU_PROFILING=true
OBSERVABILITY_PERFORMANCE_MEMORY_PROFILING=true
OBSERVABILITY_PERFORMANCE_PROFILING_ENDPOINT=:6060
```

## Best Practices

### Metrics
- Use consistent naming conventions for metrics
- Include relevant labels but avoid high cardinality
- Use appropriate metric types (counter, gauge, histogram)
- Set up metric retention policies

### Tracing
- Use meaningful operation names
- Add relevant tags and logs
- Be mindful of sampling rates in production
- Implement proper context propagation

### Health Checks
- Keep health checks lightweight and fast
- Use appropriate timeouts
- Implement both liveness and readiness checks
- Monitor external dependencies

### Alerting
- Define clear alert conditions
- Use appropriate alert levels
- Set up notification channels
- Implement alert silencing and grouping

### Performance
- Enable profiling in development
- Monitor key application metrics
- Use APM for transaction tracking
- Set up proper retention policies

## Troubleshooting

### Common Issues

1. **Metrics not appearing**
   - Check if metrics collector is enabled
   - Verify metric names and labels
   - Check for high cardinality issues

2. **Traces not being exported**
   - Verify tracing is enabled
   - Check sampling configuration
   - Ensure exporter endpoint is reachable

3. **Health checks failing**
   - Check health check timeouts
   - Verify external dependencies
   - Review health check logic

4. **Alerts not firing**
   - Verify alert rules and conditions
   - Check notification channels
   - Review alert manager configuration

### Debug Mode

Enable debug logging to troubleshoot issues:

```go
config.Debug = true
```

This will provide detailed logging of all observability operations.

## Contributing

To contribute to the observability system:

1. Follow Go best practices
2. Write comprehensive tests
3. Update documentation
4. Follow the existing code style
5. Add examples for new features

## License

This observability system is part of the GoLaravel framework and follows the same license terms. 