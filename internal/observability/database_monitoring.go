package observability

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// DatabaseMonitor provides comprehensive database monitoring
type DatabaseMonitor struct {
	config              DatabaseMonitorConfig
	queryCollector      QueryCollector
	connectionTracker   ConnectionTracker
	performanceAnalyzer PerformanceAnalyzer
	healthChecker       DatabaseHealthChecker
	metricsCollector    MetricsCollector
	mutex               sync.RWMutex
	stats               DatabaseStats
}

// DatabaseMonitorConfig configures database monitoring
type DatabaseMonitorConfig struct {
	Enabled                   bool          `json:"enabled"`
	CollectQueryMetrics       bool          `json:"collect_query_metrics"`
	CollectConnectionMetrics  bool          `json:"collect_connection_metrics"`
	CollectPerformanceMetrics bool          `json:"collect_performance_metrics"`
	SlowQueryThreshold        time.Duration `json:"slow_query_threshold"`
	MaxQueries                int           `json:"max_queries"`
	RetentionPeriod           time.Duration `json:"retention_period"`
	SampleRate                float64       `json:"sample_rate"`
	EnableExplainPlan         bool          `json:"enable_explain_plan"`
	TrackTransactions         bool          `json:"track_transactions"`
	MonitorLocks              bool          `json:"monitor_locks"`
	AlertOnSlowQueries        bool          `json:"alert_on_slow_queries"`
	AlertOnConnectionIssues   bool          `json:"alert_on_connection_issues"`
}

// QueryCollector collects and analyzes database queries
type QueryCollector interface {
	CollectQuery(query QueryMetric) error
	GetQueries(filter QueryFilter) ([]QueryMetric, error)
	GetSlowQueries(threshold time.Duration, limit int) ([]QueryMetric, error)
	GetQueryStats() QueryStats
	GetTopQueries(limit int) ([]QuerySummary, error)
}

// ConnectionTracker tracks database connection metrics
type ConnectionTracker interface {
	TrackConnection(event ConnectionEvent) error
	GetConnectionStats() ConnectionStats
	GetConnectionHistory(duration time.Duration) ([]ConnectionEvent, error)
	CheckConnectionHealth() (ConnectionHealth, error)
}

// PerformanceAnalyzer analyzes database performance
type PerformanceAnalyzer interface {
	AnalyzeQuery(query QueryMetric) (QueryAnalysis, error)
	GetPerformanceTrends(duration time.Duration) (PerformanceTrends, error)
	IdentifyBottlenecks() ([]PerformanceBottleneck, error)
	GetRecommendations() ([]PerformanceRecommendation, error)
}

// DatabaseHealthChecker checks database health
type DatabaseHealthChecker interface {
	CheckHealth(ctx context.Context) (DatabaseHealth, error)
	CheckTableHealth(ctx context.Context, table string) (TableHealth, error)
	CheckIndexHealth(ctx context.Context) ([]IndexHealth, error)
	CheckReplicationHealth(ctx context.Context) (ReplicationHealth, error)
}

// Database monitoring types
type QueryMetric struct {
	ID              string                 `json:"id"`
	Query           string                 `json:"query"`
	NormalizedQuery string                 `json:"normalized_query"`
	QueryHash       string                 `json:"query_hash"`
	Database        string                 `json:"database"`
	Table           string                 `json:"table"`
	Operation       string                 `json:"operation"`
	Duration        time.Duration          `json:"duration"`
	RowsAffected    int64                  `json:"rows_affected"`
	RowsExamined    int64                  `json:"rows_examined"`
	BytesSent       int64                  `json:"bytes_sent"`
	Timestamp       time.Time              `json:"timestamp"`
	UserID          string                 `json:"user_id,omitempty"`
	SessionID       string                 `json:"session_id,omitempty"`
	ConnectionID    string                 `json:"connection_id"`
	Error           string                 `json:"error,omitempty"`
	ErrorCode       string                 `json:"error_code,omitempty"`
	ExplainPlan     string                 `json:"explain_plan,omitempty"`
	Parameters      map[string]interface{} `json:"parameters,omitempty"`
	Context         QueryContext           `json:"context"`
	Performance     QueryPerformance       `json:"performance"`
}

type QueryContext struct {
	RequestID string            `json:"request_id"`
	TraceID   string            `json:"trace_id"`
	SpanID    string            `json:"span_id"`
	UserAgent string            `json:"user_agent"`
	IPAddress string            `json:"ip_address"`
	Endpoint  string            `json:"endpoint"`
	Method    string            `json:"method"`
	Tags      map[string]string `json:"tags,omitempty"`
}

type QueryPerformance struct {
	CPUTime      time.Duration `json:"cpu_time"`
	IOTime       time.Duration `json:"io_time"`
	LockTime     time.Duration `json:"lock_time"`
	NetworkTime  time.Duration `json:"network_time"`
	ParseTime    time.Duration `json:"parse_time"`
	PlanTime     time.Duration `json:"plan_time"`
	ExecuteTime  time.Duration `json:"execute_time"`
	BufferHits   int64         `json:"buffer_hits"`
	BufferMisses int64         `json:"buffer_misses"`
	DiskReads    int64         `json:"disk_reads"`
	DiskWrites   int64         `json:"disk_writes"`
	TempFiles    int64         `json:"temp_files"`
	TempBytes    int64         `json:"temp_bytes"`
}

type ConnectionEvent struct {
	ID           string                 `json:"id"`
	Type         ConnectionEventType    `json:"type"`
	ConnectionID string                 `json:"connection_id"`
	Database     string                 `json:"database"`
	User         string                 `json:"user"`
	Host         string                 `json:"host"`
	Timestamp    time.Time              `json:"timestamp"`
	Duration     time.Duration          `json:"duration,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Details      map[string]interface{} `json:"details,omitempty"`
}

type ConnectionEventType string

const (
	ConnectionOpened  ConnectionEventType = "opened"
	ConnectionClosed  ConnectionEventType = "closed"
	ConnectionTimeout ConnectionEventType = "timeout"
	ConnectionError   ConnectionEventType = "error"
	ConnectionIdle    ConnectionEventType = "idle"
	ConnectionActive  ConnectionEventType = "active"
)

type QueryFilter struct {
	Database     string        `json:"database,omitempty"`
	Table        string        `json:"table,omitempty"`
	Operation    string        `json:"operation,omitempty"`
	MinDuration  time.Duration `json:"min_duration,omitempty"`
	MaxDuration  time.Duration `json:"max_duration,omitempty"`
	TimeRange    TimeRange     `json:"time_range"`
	HasError     *bool         `json:"has_error,omitempty"`
	UserID       string        `json:"user_id,omitempty"`
	ConnectionID string        `json:"connection_id,omitempty"`
	Limit        int           `json:"limit"`
	Offset       int           `json:"offset"`
}

type QueryStats struct {
	TotalQueries        int64            `json:"total_queries"`
	SlowQueries         int64            `json:"slow_queries"`
	ErrorQueries        int64            `json:"error_queries"`
	AverageDuration     time.Duration    `json:"average_duration"`
	MedianDuration      time.Duration    `json:"median_duration"`
	P95Duration         time.Duration    `json:"p95_duration"`
	P99Duration         time.Duration    `json:"p99_duration"`
	QueriesByOperation  map[string]int64 `json:"queries_by_operation"`
	QueriesByTable      map[string]int64 `json:"queries_by_table"`
	QueriesByDatabase   map[string]int64 `json:"queries_by_database"`
	ErrorsByType        map[string]int64 `json:"errors_by_type"`
	ThroughputPerSecond float64          `json:"throughput_per_second"`
	LastUpdated         time.Time        `json:"last_updated"`
}

type QuerySummary struct {
	QueryHash       string        `json:"query_hash"`
	NormalizedQuery string        `json:"normalized_query"`
	Count           int64         `json:"count"`
	TotalDuration   time.Duration `json:"total_duration"`
	AverageDuration time.Duration `json:"average_duration"`
	MinDuration     time.Duration `json:"min_duration"`
	MaxDuration     time.Duration `json:"max_duration"`
	ErrorCount      int64         `json:"error_count"`
	LastSeen        time.Time     `json:"last_seen"`
	Tables          []string      `json:"tables"`
	Operations      []string      `json:"operations"`
}

type ConnectionStats struct {
	TotalConnections    int64            `json:"total_connections"`
	ActiveConnections   int64            `json:"active_connections"`
	IdleConnections     int64            `json:"idle_connections"`
	MaxConnections      int64            `json:"max_connections"`
	ConnectionsOpened   int64            `json:"connections_opened"`
	ConnectionsClosed   int64            `json:"connections_closed"`
	ConnectionErrors    int64            `json:"connection_errors"`
	ConnectionTimeouts  int64            `json:"connection_timeouts"`
	AverageLifetime     time.Duration    `json:"average_lifetime"`
	ConnectionsByDB     map[string]int64 `json:"connections_by_db"`
	ConnectionsByUser   map[string]int64 `json:"connections_by_user"`
	PeakConnections     int64            `json:"peak_connections"`
	PeakConnectionsTime time.Time        `json:"peak_connections_time"`
	LastUpdated         time.Time        `json:"last_updated"`
}

type ConnectionHealth struct {
	Status              HealthStatus      `json:"status"`
	ActiveConnections   int               `json:"active_connections"`
	MaxConnections      int               `json:"max_connections"`
	UsagePercentage     float64           `json:"usage_percentage"`
	AverageResponseTime time.Duration     `json:"average_response_time"`
	ErrorRate           float64           `json:"error_rate"`
	Issues              []ConnectionIssue `json:"issues"`
	Recommendations     []string          `json:"recommendations"`
	LastChecked         time.Time         `json:"last_checked"`
}

type ConnectionIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Count       int64     `json:"count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

// HealthStatus is defined in health.go

type QueryAnalysis struct {
	QueryHash        string                `json:"query_hash"`
	PerformanceScore float64               `json:"performance_score"`
	Issues           []QueryIssue          `json:"issues"`
	Recommendations  []QueryRecommendation `json:"recommendations"`
	IndexUsage       []IndexUsage          `json:"index_usage"`
	TableScans       []TableScan           `json:"table_scans"`
	JoinAnalysis     []JoinAnalysis        `json:"join_analysis"`
	Complexity       QueryComplexity       `json:"complexity"`
	EstimatedCost    float64               `json:"estimated_cost"`
}

type QueryIssue struct {
	Type        string `json:"type"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	Line        int    `json:"line,omitempty"`
	Column      int    `json:"column,omitempty"`
}

type QueryRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type IndexUsage struct {
	IndexName   string  `json:"index_name"`
	TableName   string  `json:"table_name"`
	Used        bool    `json:"used"`
	Cardinality int64   `json:"cardinality"`
	Selectivity float64 `json:"selectivity"`
	Cost        float64 `json:"cost"`
}

type TableScan struct {
	TableName    string  `json:"table_name"`
	RowsScanned  int64   `json:"rows_scanned"`
	RowsReturned int64   `json:"rows_returned"`
	Efficiency   float64 `json:"efficiency"`
	Cost         float64 `json:"cost"`
}

type JoinAnalysis struct {
	JoinType      string  `json:"join_type"`
	LeftTable     string  `json:"left_table"`
	RightTable    string  `json:"right_table"`
	JoinCondition string  `json:"join_condition"`
	Cardinality   int64   `json:"cardinality"`
	Cost          float64 `json:"cost"`
	Efficient     bool    `json:"efficient"`
}

type QueryComplexity struct {
	Score         float64  `json:"score"`
	Level         string   `json:"level"`
	Factors       []string `json:"factors"`
	TableCount    int      `json:"table_count"`
	JoinCount     int      `json:"join_count"`
	SubqueryCount int      `json:"subquery_count"`
	FunctionCount int      `json:"function_count"`
}

type PerformanceTrends struct {
	Period          string                  `json:"period"`
	QueryCountTrend []TrendPoint            `json:"query_count_trend"`
	DurationTrend   []TrendPoint            `json:"duration_trend"`
	ErrorRateTrend  []TrendPoint            `json:"error_rate_trend"`
	ThroughputTrend []TrendPoint            `json:"throughput_trend"`
	ConnectionTrend []TrendPoint            `json:"connection_trend"`
	SlowQueryTrend  []TrendPoint            `json:"slow_query_trend"`
	TopQueriesTrend map[string][]TrendPoint `json:"top_queries_trend"`
	DatabaseTrends  map[string][]TrendPoint `json:"database_trends"`
}

type TrendPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

type PerformanceBottleneck struct {
	Type         string        `json:"type"`
	Description  string        `json:"description"`
	Impact       string        `json:"impact"`
	Severity     string        `json:"severity"`
	Resource     string        `json:"resource"`
	Metric       string        `json:"metric"`
	Threshold    float64       `json:"threshold"`
	CurrentValue float64       `json:"current_value"`
	Duration     time.Duration `json:"duration"`
	FirstSeen    time.Time     `json:"first_seen"`
	LastSeen     time.Time     `json:"last_seen"`
	Frequency    int64         `json:"frequency"`
}

type PerformanceRecommendation struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Priority    string    `json:"priority"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Impact      string    `json:"impact"`
	Effort      string    `json:"effort"`
	Category    string    `json:"category"`
	Confidence  float64   `json:"confidence"`
	Savings     string    `json:"savings"`
	Steps       []string  `json:"steps"`
	References  []string  `json:"references"`
	CreatedAt   time.Time `json:"created_at"`
}

type DatabaseHealth struct {
	Status          HealthStatus      `json:"status"`
	Uptime          time.Duration     `json:"uptime"`
	Version         string            `json:"version"`
	Size            int64             `json:"size"`
	TableCount      int               `json:"table_count"`
	IndexCount      int               `json:"index_count"`
	ConnectionsUsed int               `json:"connections_used"`
	ConnectionsMax  int               `json:"connections_max"`
	CacheHitRatio   float64           `json:"cache_hit_ratio"`
	DiskUsage       DiskUsage         `json:"disk_usage"`
	ReplicationLag  time.Duration     `json:"replication_lag"`
	Issues          []DatabaseIssue   `json:"issues"`
	Warnings        []DatabaseWarning `json:"warnings"`
	LastChecked     time.Time         `json:"last_checked"`
}

type TableHealth struct {
	Name               string       `json:"name"`
	Status             HealthStatus `json:"status"`
	RowCount           int64        `json:"row_count"`
	Size               int64        `json:"size"`
	IndexSize          int64        `json:"index_size"`
	FragmentationLevel float64      `json:"fragmentation_level"`
	LastAnalyzed       time.Time    `json:"last_analyzed"`
	LastVacuumed       time.Time    `json:"last_vacuumed"`
	Issues             []TableIssue `json:"issues"`
	Recommendations    []string     `json:"recommendations"`
}

type IndexHealth struct {
	Name            string       `json:"name"`
	TableName       string       `json:"table_name"`
	Status          HealthStatus `json:"status"`
	Size            int64        `json:"size"`
	Cardinality     int64        `json:"cardinality"`
	Selectivity     float64      `json:"selectivity"`
	UsageCount      int64        `json:"usage_count"`
	LastUsed        time.Time    `json:"last_used"`
	Fragmentation   float64      `json:"fragmentation"`
	Efficiency      float64      `json:"efficiency"`
	Issues          []IndexIssue `json:"issues"`
	Recommendations []string     `json:"recommendations"`
}

type ReplicationHealth struct {
	Status          HealthStatus       `json:"status"`
	Replicas        []ReplicaHealth    `json:"replicas"`
	AverageLag      time.Duration      `json:"average_lag"`
	MaxLag          time.Duration      `json:"max_lag"`
	ReplicationRate float64            `json:"replication_rate"`
	Issues          []ReplicationIssue `json:"issues"`
	LastChecked     time.Time          `json:"last_checked"`
}

type ReplicaHealth struct {
	Name        string        `json:"name"`
	Status      HealthStatus  `json:"status"`
	Lag         time.Duration `json:"lag"`
	BytesBehind int64         `json:"bytes_behind"`
	LastContact time.Time     `json:"last_contact"`
	ErrorCount  int64         `json:"error_count"`
	LastError   string        `json:"last_error,omitempty"`
}

type DiskUsage struct {
	Total      int64   `json:"total"`
	Used       int64   `json:"used"`
	Available  int64   `json:"available"`
	Percentage float64 `json:"percentage"`
}

type DatabaseIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Impact      string    `json:"impact"`
	Resource    string    `json:"resource"`
	Count       int64     `json:"count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

type DatabaseWarning struct {
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	Threshold    float64   `json:"threshold"`
	CurrentValue float64   `json:"current_value"`
	Timestamp    time.Time `json:"timestamp"`
}

type TableIssue struct {
	Type        string  `json:"type"`
	Severity    string  `json:"severity"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Metric      string  `json:"metric"`
	Value       float64 `json:"value"`
	Threshold   float64 `json:"threshold"`
}

type IndexIssue struct {
	Type        string  `json:"type"`
	Severity    string  `json:"severity"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Metric      string  `json:"metric"`
	Value       float64 `json:"value"`
	Threshold   float64 `json:"threshold"`
}

type ReplicationIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Impact      string    `json:"impact"`
	Replica     string    `json:"replica"`
	Value       float64   `json:"value"`
	Threshold   float64   `json:"threshold"`
	Timestamp   time.Time `json:"timestamp"`
}

type DatabaseStats struct {
	QueriesExecuted    int64         `json:"queries_executed"`
	SlowQueries        int64         `json:"slow_queries"`
	QueryErrors        int64         `json:"query_errors"`
	ConnectionsOpened  int64         `json:"connections_opened"`
	ConnectionErrors   int64         `json:"connection_errors"`
	AverageQueryTime   time.Duration `json:"average_query_time"`
	TotalQueryTime     time.Duration `json:"total_query_time"`
	LastQueryTime      time.Time     `json:"last_query_time"`
	LastConnectionTime time.Time     `json:"last_connection_time"`
}

// NewDatabaseMonitor creates a new database monitor
func NewDatabaseMonitor(config DatabaseMonitorConfig, metricsCollector MetricsCollector) (*DatabaseMonitor, error) {
	monitor := &DatabaseMonitor{
		config:           config,
		metricsCollector: metricsCollector,
		stats:            DatabaseStats{},
	}

	if config.Enabled {
		// Initialize query collector
		queryCollector, err := NewInMemoryQueryCollector(config.MaxQueries, config.RetentionPeriod)
		if err != nil {
			return nil, fmt.Errorf("failed to create query collector: %w", err)
		}
		monitor.queryCollector = queryCollector

		// Initialize connection tracker
		connectionTracker := NewInMemoryConnectionTracker(config.RetentionPeriod)
		monitor.connectionTracker = connectionTracker

		// Initialize performance analyzer
		performanceAnalyzer := NewBasicPerformanceAnalyzer(config.SlowQueryThreshold)
		monitor.performanceAnalyzer = performanceAnalyzer

		// Initialize health checker
		healthChecker := NewBasicDatabaseHealthChecker()
		monitor.healthChecker = healthChecker
	}

	return monitor, nil
}

// GORM plugin for automatic query monitoring
type GORMMonitorPlugin struct {
	monitor *DatabaseMonitor
}

// NewGORMMonitorPlugin creates a new GORM monitor plugin
func NewGORMMonitorPlugin(monitor *DatabaseMonitor) *GORMMonitorPlugin {
	return &GORMMonitorPlugin{
		monitor: monitor,
	}
}

func (p *GORMMonitorPlugin) Name() string {
	return "database_monitor"
}

func (p *GORMMonitorPlugin) Initialize(db *gorm.DB) error {
	// Register callbacks for monitoring
	db.Callback().Query().Before("gorm:query").Register("monitor:query_start", p.beforeQuery)
	db.Callback().Query().After("gorm:query").Register("monitor:query_end", p.afterQuery)

	db.Callback().Create().Before("gorm:create").Register("monitor:create_start", p.beforeQuery)
	db.Callback().Create().After("gorm:create").Register("monitor:create_end", p.afterQuery)

	db.Callback().Update().Before("gorm:update").Register("monitor:update_start", p.beforeQuery)
	db.Callback().Update().After("gorm:update").Register("monitor:update_end", p.afterQuery)

	db.Callback().Delete().Before("gorm:delete").Register("monitor:delete_start", p.beforeQuery)
	db.Callback().Delete().After("gorm:delete").Register("monitor:delete_end", p.afterQuery)

	return nil
}

func (p *GORMMonitorPlugin) beforeQuery(db *gorm.DB) {
	if !p.monitor.config.Enabled || !p.monitor.config.CollectQueryMetrics {
		return
	}

	db.Set("monitor:start_time", time.Now())
}

func (p *GORMMonitorPlugin) afterQuery(db *gorm.DB) {
	if !p.monitor.config.Enabled || !p.monitor.config.CollectQueryMetrics {
		return
	}

	startTime, exists := db.Get("monitor:start_time")
	if !exists {
		return
	}

	start, ok := startTime.(time.Time)
	if !ok {
		return
	}

	duration := time.Since(start)

	// Sample queries based on configuration
	if p.monitor.config.SampleRate < 1.0 {
		// Simple sampling logic
		if time.Now().UnixNano()%100 >= int64(p.monitor.config.SampleRate*100) {
			return
		}
	}

	// Create query metric
	metric := p.buildQueryMetric(db, start, duration)

	// Collect the metric
	go func() {
		if err := p.monitor.queryCollector.CollectQuery(metric); err != nil {
			// Log error but don't fail the request
		}

		// Update stats
		p.monitor.updateQueryStats(metric)

		// Send metrics to collector
		if p.monitor.metricsCollector != nil {
			p.monitor.sendQueryMetrics(metric)
		}
	}()
}

func (p *GORMMonitorPlugin) buildQueryMetric(db *gorm.DB, start time.Time, duration time.Duration) QueryMetric {
	metric := QueryMetric{
		ID:           fmt.Sprintf("query_%d", time.Now().UnixNano()),
		Query:        db.Statement.SQL.String(),
		Database:     db.Statement.Table,
		Duration:     duration,
		RowsAffected: db.RowsAffected,
		Timestamp:    start,
		ConnectionID: p.getConnectionID(db),
		Context:      p.extractQueryContext(db),
		Performance:  p.extractPerformanceMetrics(db),
	}

	// Normalize query
	metric.NormalizedQuery = p.normalizeQuery(metric.Query)
	metric.QueryHash = p.hashQuery(metric.NormalizedQuery)

	// Extract operation type
	metric.Operation = p.extractOperation(metric.Query)

	// Extract table name
	if db.Statement.Table != "" {
		metric.Table = db.Statement.Table
	}

	// Check for errors
	if db.Error != nil {
		metric.Error = db.Error.Error()
		metric.ErrorCode = p.extractErrorCode(db.Error)
	}

	// Extract parameters if available
	if len(db.Statement.Vars) > 0 {
		metric.Parameters = make(map[string]interface{})
		for i, val := range db.Statement.Vars {
			metric.Parameters[fmt.Sprintf("param_%d", i)] = val
		}
	}

	return metric
}

func (p *GORMMonitorPlugin) getConnectionID(db *gorm.DB) string {
	// Try to get connection ID from context or generate one
	if connID, exists := db.Get("connection_id"); exists {
		if id, ok := connID.(string); ok {
			return id
		}
	}
	return fmt.Sprintf("conn_%d", time.Now().UnixNano())
}

func (p *GORMMonitorPlugin) extractQueryContext(db *gorm.DB) QueryContext {
	context := QueryContext{
		Tags: make(map[string]string),
	}

	// Extract context from GORM context
	if db.Statement.Context != nil {
		if requestID := db.Statement.Context.Value("request_id"); requestID != nil {
			if id, ok := requestID.(string); ok {
				context.RequestID = id
			}
		}

		if traceID := db.Statement.Context.Value("trace_id"); traceID != nil {
			if id, ok := traceID.(string); ok {
				context.TraceID = id
			}
		}

		if spanID := db.Statement.Context.Value("span_id"); spanID != nil {
			if id, ok := spanID.(string); ok {
				context.SpanID = id
			}
		}

		if userAgent := db.Statement.Context.Value("user_agent"); userAgent != nil {
			if ua, ok := userAgent.(string); ok {
				context.UserAgent = ua
			}
		}

		if ipAddress := db.Statement.Context.Value("ip_address"); ipAddress != nil {
			if ip, ok := ipAddress.(string); ok {
				context.IPAddress = ip
			}
		}

		if endpoint := db.Statement.Context.Value("endpoint"); endpoint != nil {
			if ep, ok := endpoint.(string); ok {
				context.Endpoint = ep
			}
		}

		if method := db.Statement.Context.Value("method"); method != nil {
			if m, ok := method.(string); ok {
				context.Method = m
			}
		}
	}

	return context
}

func (p *GORMMonitorPlugin) extractPerformanceMetrics(db *gorm.DB) QueryPerformance {
	// Basic performance metrics - in a real implementation,
	// this would integrate with database-specific monitoring
	return QueryPerformance{
		ExecuteTime: time.Duration(0), // Would be extracted from database stats
	}
}

func (p *GORMMonitorPlugin) normalizeQuery(query string) string {
	// Simple query normalization - replace parameter placeholders
	normalized := strings.ReplaceAll(query, "?", "$PARAM")

	// Remove extra whitespace
	normalized = strings.Join(strings.Fields(normalized), " ")

	return strings.ToUpper(normalized)
}

func (p *GORMMonitorPlugin) hashQuery(query string) string {
	// Simple hash of normalized query
	return fmt.Sprintf("%x", []byte(query))[:16]
}

func (p *GORMMonitorPlugin) extractOperation(query string) string {
	query = strings.TrimSpace(strings.ToUpper(query))

	if strings.HasPrefix(query, "SELECT") {
		return "SELECT"
	} else if strings.HasPrefix(query, "INSERT") {
		return "INSERT"
	} else if strings.HasPrefix(query, "UPDATE") {
		return "UPDATE"
	} else if strings.HasPrefix(query, "DELETE") {
		return "DELETE"
	} else if strings.HasPrefix(query, "CREATE") {
		return "CREATE"
	} else if strings.HasPrefix(query, "DROP") {
		return "DROP"
	} else if strings.HasPrefix(query, "ALTER") {
		return "ALTER"
	}

	return "OTHER"
}

func (p *GORMMonitorPlugin) extractErrorCode(err error) string {
	// Extract database-specific error codes
	errStr := err.Error()

	// PostgreSQL error codes
	if strings.Contains(errStr, "duplicate key") {
		return "23505"
	}
	if strings.Contains(errStr, "foreign key") {
		return "23503"
	}
	if strings.Contains(errStr, "not null") {
		return "23502"
	}

	// Generic error classification
	if strings.Contains(errStr, "timeout") {
		return "TIMEOUT"
	}
	if strings.Contains(errStr, "connection") {
		return "CONNECTION"
	}
	if strings.Contains(errStr, "syntax") {
		return "SYNTAX"
	}

	return "UNKNOWN"
}

// Connection monitoring methods
func (dm *DatabaseMonitor) TrackConnection(db *sql.DB) {
	if !dm.config.Enabled || !dm.config.CollectConnectionMetrics {
		return
	}

	go dm.connectionMonitorLoop(db)
}

func (dm *DatabaseMonitor) connectionMonitorLoop(db *sql.DB) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stats := db.Stats()

		event := ConnectionEvent{
			ID:        fmt.Sprintf("conn_stats_%d", time.Now().UnixNano()),
			Type:      ConnectionActive,
			Timestamp: time.Now(),
			Details: map[string]interface{}{
				"open_connections":     stats.OpenConnections,
				"in_use":               stats.InUse,
				"idle":                 stats.Idle,
				"wait_count":           stats.WaitCount,
				"wait_duration":        stats.WaitDuration,
				"max_idle_closed":      stats.MaxIdleClosed,
				"max_idle_time_closed": stats.MaxIdleTimeClosed,
				"max_lifetime_closed":  stats.MaxLifetimeClosed,
			},
		}

		dm.connectionTracker.TrackConnection(event)
		dm.updateConnectionStats(stats)

		if dm.metricsCollector != nil {
			dm.sendConnectionMetrics(stats)
		}
	}
}

func (dm *DatabaseMonitor) updateQueryStats(metric QueryMetric) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	dm.stats.QueriesExecuted++
	dm.stats.TotalQueryTime += metric.Duration
	dm.stats.AverageQueryTime = dm.stats.TotalQueryTime / time.Duration(dm.stats.QueriesExecuted)
	dm.stats.LastQueryTime = metric.Timestamp

	if metric.Duration > dm.config.SlowQueryThreshold {
		dm.stats.SlowQueries++
	}

	if metric.Error != "" {
		dm.stats.QueryErrors++
	}
}

func (dm *DatabaseMonitor) updateConnectionStats(stats sql.DBStats) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	dm.stats.LastConnectionTime = time.Now()
}

func (dm *DatabaseMonitor) sendQueryMetrics(metric QueryMetric) {
	labels := map[string]string{
		"database":  metric.Database,
		"table":     metric.Table,
		"operation": metric.Operation,
	}

	if metric.Error != "" {
		labels["error"] = "true"
		labels["error_code"] = metric.ErrorCode
	} else {
		labels["error"] = "false"
	}

	dm.metricsCollector.IncrementCounter("database_queries_total", 1, labels)
	dm.metricsCollector.RecordTimer("database_query_duration", metric.Duration, labels)

	if metric.RowsAffected > 0 {
		dm.metricsCollector.RecordHistogram("database_rows_affected", float64(metric.RowsAffected), labels)
	}
}

func (dm *DatabaseMonitor) sendConnectionMetrics(stats sql.DBStats) {
	labels := map[string]string{
		"database": "default", // This should come from configuration
	}

	dm.metricsCollector.SetGauge("database_connections_open", float64(stats.OpenConnections), labels)
	dm.metricsCollector.SetGauge("database_connections_in_use", float64(stats.InUse), labels)
	dm.metricsCollector.SetGauge("database_connections_idle", float64(stats.Idle), labels)
	dm.metricsCollector.SetGauge("database_wait_count", float64(stats.WaitCount), labels)
	dm.metricsCollector.RecordTimer("database_wait_duration", stats.WaitDuration, labels)
}

// Public methods
func (dm *DatabaseMonitor) GetStats() DatabaseStats {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()
	return dm.stats
}

func (dm *DatabaseMonitor) GetQueryStats() (QueryStats, error) {
	if dm.queryCollector == nil {
		return QueryStats{}, fmt.Errorf("query collector not initialized")
	}
	return dm.queryCollector.GetQueryStats(), nil
}

func (dm *DatabaseMonitor) GetConnectionStats() (ConnectionStats, error) {
	if dm.connectionTracker == nil {
		return ConnectionStats{}, fmt.Errorf("connection tracker not initialized")
	}
	return dm.connectionTracker.GetConnectionStats(), nil
}

func (dm *DatabaseMonitor) GetSlowQueries(limit int) ([]QueryMetric, error) {
	if dm.queryCollector == nil {
		return nil, fmt.Errorf("query collector not initialized")
	}
	return dm.queryCollector.GetSlowQueries(dm.config.SlowQueryThreshold, limit)
}

func (dm *DatabaseMonitor) CheckHealth(ctx context.Context) (DatabaseHealth, error) {
	if dm.healthChecker == nil {
		return DatabaseHealth{}, fmt.Errorf("health checker not initialized")
	}
	return dm.healthChecker.CheckHealth(ctx)
}

func (dm *DatabaseMonitor) GetPerformanceTrends(duration time.Duration) (PerformanceTrends, error) {
	if dm.performanceAnalyzer == nil {
		return PerformanceTrends{}, fmt.Errorf("performance analyzer not initialized")
	}
	return dm.performanceAnalyzer.GetPerformanceTrends(duration)
}

func (dm *DatabaseMonitor) GetRecommendations() ([]PerformanceRecommendation, error) {
	if dm.performanceAnalyzer == nil {
		return nil, fmt.Errorf("performance analyzer not initialized")
	}
	return dm.performanceAnalyzer.GetRecommendations()
}

// Close shuts down the database monitor
func (dm *DatabaseMonitor) Close() error {
	// Cleanup resources
	return nil
}
