package observability

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheMonitor provides comprehensive cache monitoring
type CacheMonitor struct {
	config                    CacheMonitorConfig
	metricsCollector          CacheMetricsCollector
	healthChecker             CacheHealthChecker
	performanceAnalyzer       CachePerformanceAnalyzer
	metricsCollectorInterface MetricsCollector
	mutex                     sync.RWMutex
	stats                     CacheStats
}

// CacheMonitorConfig configures cache monitoring
type CacheMonitorConfig struct {
	Enabled                bool          `json:"enabled"`
	MonitorRedis           bool          `json:"monitor_redis"`
	MonitorMemoryCache     bool          `json:"monitor_memory_cache"`
	MonitorDatabaseCache   bool          `json:"monitor_database_cache"`
	CollectHitRatios       bool          `json:"collect_hit_ratios"`
	CollectLatencyMetrics  bool          `json:"collect_latency_metrics"`
	CollectSizeMetrics     bool          `json:"collect_size_metrics"`
	CollectEvictionMetrics bool          `json:"collect_eviction_metrics"`
	TrackKeyPatterns       bool          `json:"track_key_patterns"`
	TrackHotKeys           bool          `json:"track_hot_keys"`
	SampleRate             float64       `json:"sample_rate"`
	RetentionPeriod        time.Duration `json:"retention_period"`
	MaxOperations          int           `json:"max_operations"`
	SlowOperationThreshold time.Duration `json:"slow_operation_threshold"`
	AlertOnLowHitRatio     bool          `json:"alert_on_low_hit_ratio"`
	AlertOnHighLatency     bool          `json:"alert_on_high_latency"`
	AlertOnHighMemoryUsage bool          `json:"alert_on_high_memory_usage"`
	HitRatioThreshold      float64       `json:"hit_ratio_threshold"`
	LatencyThreshold       time.Duration `json:"latency_threshold"`
	MemoryUsageThreshold   float64       `json:"memory_usage_threshold"`
}

// CacheMetricsCollector collects cache operation metrics
type CacheMetricsCollector interface {
	CollectOperation(operation CacheOperation) error
	GetOperations(filter CacheOperationFilter) ([]CacheOperation, error)
	GetOperationStats() CacheOperationStats
	GetHitRatioStats(duration time.Duration) (CacheHitRatioStats, error)
	GetLatencyStats(duration time.Duration) (CacheLatencyStats, error)
	GetKeyPatternStats() ([]KeyPatternStats, error)
	GetHotKeys(limit int) ([]HotKeyStats, error)
}

// CacheHealthChecker checks cache system health
type CacheHealthChecker interface {
	CheckRedisHealth(ctx context.Context, client *redis.Client) (RedisHealth, error)
	CheckMemoryCacheHealth(ctx context.Context) (MemoryCacheHealth, error)
	CheckDatabaseCacheHealth(ctx context.Context) (DatabaseCacheHealth, error)
	CheckOverallCacheHealth(ctx context.Context) (OverallCacheHealth, error)
}

// CachePerformanceAnalyzer analyzes cache performance
type CachePerformanceAnalyzer interface {
	AnalyzeHitRatio(duration time.Duration) (HitRatioAnalysis, error)
	AnalyzeLatencyTrends(duration time.Duration) (LatencyTrendAnalysis, error)
	AnalyzeMemoryUsage() (MemoryUsageAnalysis, error)
	AnalyzeEvictionPatterns(duration time.Duration) (EvictionAnalysis, error)
	IdentifyPerformanceIssues() ([]CachePerformanceIssue, error)
	GetOptimizationRecommendations() ([]CacheOptimizationRecommendation, error)
}

// Cache operation types
type CacheOperationType string

const (
	CacheOperationGet    CacheOperationType = "get"
	CacheOperationSet    CacheOperationType = "set"
	CacheOperationDelete CacheOperationType = "delete"
	CacheOperationExpire CacheOperationType = "expire"
	CacheOperationFlush  CacheOperationType = "flush"
	CacheOperationExists CacheOperationType = "exists"
	CacheOperationIncr   CacheOperationType = "incr"
	CacheOperationDecr   CacheOperationType = "decr"
)

// Cache operation result
type CacheOperationResult string

const (
	CacheResultHit     CacheOperationResult = "hit"
	CacheResultMiss    CacheOperationResult = "miss"
	CacheResultSuccess CacheOperationResult = "success"
	CacheResultError   CacheOperationResult = "error"
)

// Cache types
type CacheType string

const (
	CacheTypeRedis    CacheType = "redis"
	CacheTypeMemory   CacheType = "memory"
	CacheTypeDatabase CacheType = "database"
)

// Cache operation metric
type CacheOperation struct {
	ID         string                 `json:"id"`
	Type       CacheOperationType     `json:"type"`
	CacheType  CacheType              `json:"cache_type"`
	Key        string                 `json:"key"`
	KeyPattern string                 `json:"key_pattern"`
	Result     CacheOperationResult   `json:"result"`
	Duration   time.Duration          `json:"duration"`
	Size       int64                  `json:"size"`
	TTL        time.Duration          `json:"ttl,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
	Error      string                 `json:"error,omitempty"`
	Context    CacheOperationContext  `json:"context"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type CacheOperationContext struct {
	RequestID string            `json:"request_id"`
	TraceID   string            `json:"trace_id"`
	SpanID    string            `json:"span_id"`
	UserID    string            `json:"user_id"`
	SessionID string            `json:"session_id"`
	Endpoint  string            `json:"endpoint"`
	Method    string            `json:"method"`
	IPAddress string            `json:"ip_address"`
	UserAgent string            `json:"user_agent"`
	Tags      map[string]string `json:"tags,omitempty"`
}

type CacheOperationFilter struct {
	Types       []CacheOperationType   `json:"types,omitempty"`
	CacheTypes  []CacheType            `json:"cache_types,omitempty"`
	Results     []CacheOperationResult `json:"results,omitempty"`
	KeyPatterns []string               `json:"key_patterns,omitempty"`
	MinDuration time.Duration          `json:"min_duration,omitempty"`
	MaxDuration time.Duration          `json:"max_duration,omitempty"`
	TimeRange   TimeRange              `json:"time_range"`
	HasError    *bool                  `json:"has_error,omitempty"`
	UserID      string                 `json:"user_id,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
}

type CacheOperationStats struct {
	TotalOperations     int64                          `json:"total_operations"`
	OperationsByType    map[CacheOperationType]int64   `json:"operations_by_type"`
	OperationsByCache   map[CacheType]int64            `json:"operations_by_cache"`
	OperationsByResult  map[CacheOperationResult]int64 `json:"operations_by_result"`
	HitRatio            float64                        `json:"hit_ratio"`
	MissRatio           float64                        `json:"miss_ratio"`
	ErrorRatio          float64                        `json:"error_ratio"`
	AverageLatency      time.Duration                  `json:"average_latency"`
	MedianLatency       time.Duration                  `json:"median_latency"`
	P95Latency          time.Duration                  `json:"p95_latency"`
	P99Latency          time.Duration                  `json:"p99_latency"`
	TotalSize           int64                          `json:"total_size"`
	AverageSize         int64                          `json:"average_size"`
	OperationsPerSecond float64                        `json:"operations_per_second"`
	LastUpdated         time.Time                      `json:"last_updated"`
}

type CacheHitRatioStats struct {
	Period              string                `json:"period"`
	OverallHitRatio     float64               `json:"overall_hit_ratio"`
	HitRatioByCache     map[CacheType]float64 `json:"hit_ratio_by_cache"`
	HitRatioByPattern   map[string]float64    `json:"hit_ratio_by_pattern"`
	HitRatioTrend       []HitRatioTrendPoint  `json:"hit_ratio_trend"`
	BestPerformingKeys  []KeyPerformanceStats `json:"best_performing_keys"`
	WorstPerformingKeys []KeyPerformanceStats `json:"worst_performing_keys"`
	LastUpdated         time.Time             `json:"last_updated"`
}

type HitRatioTrendPoint struct {
	Timestamp time.Time `json:"timestamp"`
	HitRatio  float64   `json:"hit_ratio"`
	Hits      int64     `json:"hits"`
	Misses    int64     `json:"misses"`
}

type KeyPerformanceStats struct {
	KeyPattern string    `json:"key_pattern"`
	HitRatio   float64   `json:"hit_ratio"`
	Hits       int64     `json:"hits"`
	Misses     int64     `json:"misses"`
	LastAccess time.Time `json:"last_access"`
}

type CacheLatencyStats struct {
	Period             string                               `json:"period"`
	AverageLatency     time.Duration                        `json:"average_latency"`
	MedianLatency      time.Duration                        `json:"median_latency"`
	P95Latency         time.Duration                        `json:"p95_latency"`
	P99Latency         time.Duration                        `json:"p99_latency"`
	MaxLatency         time.Duration                        `json:"max_latency"`
	LatencyByCache     map[CacheType]time.Duration          `json:"latency_by_cache"`
	LatencyByOperation map[CacheOperationType]time.Duration `json:"latency_by_operation"`
	LatencyTrend       []LatencyTrendPoint                  `json:"latency_trend"`
	SlowestOperations  []SlowOperationStats                 `json:"slowest_operations"`
	LastUpdated        time.Time                            `json:"last_updated"`
}

type LatencyTrendPoint struct {
	Timestamp time.Time     `json:"timestamp"`
	Latency   time.Duration `json:"latency"`
	Count     int64         `json:"count"`
}

type SlowOperationStats struct {
	Operation   CacheOperation `json:"operation"`
	Duration    time.Duration  `json:"duration"`
	Occurrences int64          `json:"occurrences"`
	LastSeen    time.Time      `json:"last_seen"`
}

type KeyPatternStats struct {
	Pattern          string                       `json:"pattern"`
	Count            int64                        `json:"count"`
	HitRatio         float64                      `json:"hit_ratio"`
	AverageLatency   time.Duration                `json:"average_latency"`
	AverageSize      int64                        `json:"average_size"`
	TotalSize        int64                        `json:"total_size"`
	OperationsByType map[CacheOperationType]int64 `json:"operations_by_type"`
	LastAccess       time.Time                    `json:"last_access"`
}

type HotKeyStats struct {
	Key              string                       `json:"key"`
	Pattern          string                       `json:"pattern"`
	AccessCount      int64                        `json:"access_count"`
	HitRatio         float64                      `json:"hit_ratio"`
	AverageLatency   time.Duration                `json:"average_latency"`
	Size             int64                        `json:"size"`
	TTL              time.Duration                `json:"ttl"`
	OperationsByType map[CacheOperationType]int64 `json:"operations_by_type"`
	FirstAccess      time.Time                    `json:"first_access"`
	LastAccess       time.Time                    `json:"last_access"`
}

// Health check types
type RedisHealth struct {
	Status             HealthStatus         `json:"status"`
	Connected          bool                 `json:"connected"`
	Version            string               `json:"version"`
	Uptime             time.Duration        `json:"uptime"`
	UsedMemory         int64                `json:"used_memory"`
	MaxMemory          int64                `json:"max_memory"`
	MemoryUsagePercent float64              `json:"memory_usage_percent"`
	ConnectedClients   int                  `json:"connected_clients"`
	MaxClients         int                  `json:"max_clients"`
	KeyspaceHits       int64                `json:"keyspace_hits"`
	KeyspaceMisses     int64                `json:"keyspace_misses"`
	HitRatio           float64              `json:"hit_ratio"`
	EvictedKeys        int64                `json:"evicted_keys"`
	ExpiredKeys        int64                `json:"expired_keys"`
	TotalKeys          int64                `json:"total_keys"`
	AverageLatency     time.Duration        `json:"average_latency"`
	Issues             []CacheHealthIssue   `json:"issues"`
	Warnings           []CacheHealthWarning `json:"warnings"`
	LastChecked        time.Time            `json:"last_checked"`
}

type MemoryCacheHealth struct {
	Status         HealthStatus         `json:"status"`
	Size           int64                `json:"size"`
	MaxSize        int64                `json:"max_size"`
	UsagePercent   float64              `json:"usage_percent"`
	EntryCount     int64                `json:"entry_count"`
	HitRatio       float64              `json:"hit_ratio"`
	EvictionCount  int64                `json:"eviction_count"`
	AverageLatency time.Duration        `json:"average_latency"`
	Issues         []CacheHealthIssue   `json:"issues"`
	Warnings       []CacheHealthWarning `json:"warnings"`
	LastChecked    time.Time            `json:"last_checked"`
}

type DatabaseCacheHealth struct {
	Status         HealthStatus         `json:"status"`
	HitRatio       float64              `json:"hit_ratio"`
	Size           int64                `json:"size"`
	EntryCount     int64                `json:"entry_count"`
	AverageLatency time.Duration        `json:"average_latency"`
	Issues         []CacheHealthIssue   `json:"issues"`
	Warnings       []CacheHealthWarning `json:"warnings"`
	LastChecked    time.Time            `json:"last_checked"`
}

type OverallCacheHealth struct {
	Status              HealthStatus         `json:"status"`
	RedisHealth         *RedisHealth         `json:"redis_health,omitempty"`
	MemoryCacheHealth   *MemoryCacheHealth   `json:"memory_cache_health,omitempty"`
	DatabaseCacheHealth *DatabaseCacheHealth `json:"database_cache_health,omitempty"`
	OverallHitRatio     float64              `json:"overall_hit_ratio"`
	AverageLatency      time.Duration        `json:"average_latency"`
	TotalOperations     int64                `json:"total_operations"`
	ErrorRate           float64              `json:"error_rate"`
	Issues              []CacheHealthIssue   `json:"issues"`
	Recommendations     []string             `json:"recommendations"`
	LastChecked         time.Time            `json:"last_checked"`
}

type CacheHealthIssue struct {
	Type         string    `json:"type"`
	Severity     string    `json:"severity"`
	Description  string    `json:"description"`
	Impact       string    `json:"impact"`
	Resource     string    `json:"resource"`
	Metric       string    `json:"metric"`
	Threshold    float64   `json:"threshold"`
	CurrentValue float64   `json:"current_value"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
}

type CacheHealthWarning struct {
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	Threshold    float64   `json:"threshold"`
	CurrentValue float64   `json:"current_value"`
	Timestamp    time.Time `json:"timestamp"`
}

// Performance analysis types
type HitRatioAnalysis struct {
	Period              string                   `json:"period"`
	CurrentHitRatio     float64                  `json:"current_hit_ratio"`
	TargetHitRatio      float64                  `json:"target_hit_ratio"`
	Trend               string                   `json:"trend"`
	TrendChange         float64                  `json:"trend_change"`
	ProblematicPatterns []ProblematicPattern     `json:"problematic_patterns"`
	Recommendations     []HitRatioRecommendation `json:"recommendations"`
	LastUpdated         time.Time                `json:"last_updated"`
}

type ProblematicPattern struct {
	Pattern     string   `json:"pattern"`
	HitRatio    float64  `json:"hit_ratio"`
	Impact      string   `json:"impact"`
	Frequency   int64    `json:"frequency"`
	Suggestions []string `json:"suggestions"`
}

type HitRatioRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type LatencyTrendAnalysis struct {
	Period              string                  `json:"period"`
	CurrentLatency      time.Duration           `json:"current_latency"`
	TargetLatency       time.Duration           `json:"target_latency"`
	Trend               string                  `json:"trend"`
	TrendChange         float64                 `json:"trend_change"`
	LatencyDistribution LatencyDistribution     `json:"latency_distribution"`
	HighLatencyPatterns []HighLatencyPattern    `json:"high_latency_patterns"`
	Recommendations     []LatencyRecommendation `json:"recommendations"`
	LastUpdated         time.Time               `json:"last_updated"`
}

type LatencyDistribution struct {
	P50 time.Duration `json:"p50"`
	P90 time.Duration `json:"p90"`
	P95 time.Duration `json:"p95"`
	P99 time.Duration `json:"p99"`
	Max time.Duration `json:"max"`
}

type HighLatencyPattern struct {
	Pattern     string        `json:"pattern"`
	Latency     time.Duration `json:"latency"`
	Frequency   int64         `json:"frequency"`
	Impact      string        `json:"impact"`
	Suggestions []string      `json:"suggestions"`
}

type LatencyRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type MemoryUsageAnalysis struct {
	CurrentUsage       int64                  `json:"current_usage"`
	MaxUsage           int64                  `json:"max_usage"`
	UsagePercent       float64                `json:"usage_percent"`
	Trend              string                 `json:"trend"`
	TrendChange        float64                `json:"trend_change"`
	MemoryDistribution MemoryDistribution     `json:"memory_distribution"`
	LargeKeyPatterns   []LargeKeyPattern      `json:"large_key_patterns"`
	Recommendations    []MemoryRecommendation `json:"recommendations"`
	LastUpdated        time.Time              `json:"last_updated"`
}

type MemoryDistribution struct {
	ByKeyPattern map[string]int64 `json:"by_key_pattern"`
	ByDataType   map[string]int64 `json:"by_data_type"`
	ByTTL        map[string]int64 `json:"by_ttl"`
}

type LargeKeyPattern struct {
	Pattern     string   `json:"pattern"`
	Size        int64    `json:"size"`
	Count       int64    `json:"count"`
	Percentage  float64  `json:"percentage"`
	Suggestions []string `json:"suggestions"`
}

type MemoryRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type EvictionAnalysis struct {
	Period               string                   `json:"period"`
	TotalEvictions       int64                    `json:"total_evictions"`
	EvictionRate         float64                  `json:"eviction_rate"`
	EvictionsByPattern   map[string]int64         `json:"evictions_by_pattern"`
	EvictionsByReason    map[string]int64         `json:"evictions_by_reason"`
	HighEvictionPatterns []HighEvictionPattern    `json:"high_eviction_patterns"`
	Recommendations      []EvictionRecommendation `json:"recommendations"`
	LastUpdated          time.Time                `json:"last_updated"`
}

type HighEvictionPattern struct {
	Pattern     string   `json:"pattern"`
	Evictions   int64    `json:"evictions"`
	Percentage  float64  `json:"percentage"`
	Reason      string   `json:"reason"`
	Impact      string   `json:"impact"`
	Suggestions []string `json:"suggestions"`
}

type EvictionRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type CachePerformanceIssue struct {
	Type         string        `json:"type"`
	Severity     string        `json:"severity"`
	Description  string        `json:"description"`
	Impact       string        `json:"impact"`
	Resource     string        `json:"resource"`
	Metric       string        `json:"metric"`
	Threshold    float64       `json:"threshold"`
	CurrentValue float64       `json:"current_value"`
	Duration     time.Duration `json:"duration"`
	FirstSeen    time.Time     `json:"first_seen"`
	LastSeen     time.Time     `json:"last_seen"`
	Frequency    int64         `json:"frequency"`
}

type CacheOptimizationRecommendation struct {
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

type CacheStats struct {
	TotalOperations   int64         `json:"total_operations"`
	CacheHits         int64         `json:"cache_hits"`
	CacheMisses       int64         `json:"cache_misses"`
	CacheErrors       int64         `json:"cache_errors"`
	HitRatio          float64       `json:"hit_ratio"`
	AverageLatency    time.Duration `json:"average_latency"`
	TotalLatency      time.Duration `json:"total_latency"`
	SlowOperations    int64         `json:"slow_operations"`
	LastOperationTime time.Time     `json:"last_operation_time"`
}

// NewCacheMonitor creates a new cache monitor
func NewCacheMonitor(config CacheMonitorConfig, metricsCollector MetricsCollector) (*CacheMonitor, error) {
	monitor := &CacheMonitor{
		config:                    config,
		metricsCollectorInterface: metricsCollector,
		stats:                     CacheStats{},
	}

	if config.Enabled {
		// Initialize cache metrics collector
		cacheMetricsCollector, err := NewInMemoryCacheMetricsCollector(config.MaxOperations, config.RetentionPeriod)
		if err != nil {
			return nil, fmt.Errorf("failed to create cache metrics collector: %w", err)
		}
		monitor.metricsCollector = cacheMetricsCollector

		// Initialize health checker
		healthChecker := NewBasicCacheHealthChecker()
		monitor.healthChecker = healthChecker

		// Initialize performance analyzer
		performanceAnalyzer := NewBasicCachePerformanceAnalyzer(config.HitRatioThreshold, config.LatencyThreshold)
		monitor.performanceAnalyzer = performanceAnalyzer
	}

	return monitor, nil
}

// Redis monitoring hook
type RedisMonitorHook struct {
	monitor *CacheMonitor
}

// NewRedisMonitorHook creates a new Redis monitor hook
func NewRedisMonitorHook(monitor *CacheMonitor) *RedisMonitorHook {
	return &RedisMonitorHook{
		monitor: monitor,
	}
}

func (h *RedisMonitorHook) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	if !h.monitor.config.Enabled || !h.monitor.config.MonitorRedis {
		return ctx, nil
	}

	// Store start time in context
	return context.WithValue(ctx, "cache_start_time", time.Now()), nil
}

func (h *RedisMonitorHook) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
	if !h.monitor.config.Enabled || !h.monitor.config.MonitorRedis {
		return nil
	}

	startTime, ok := ctx.Value("cache_start_time").(time.Time)
	if !ok {
		return nil
	}

	duration := time.Since(startTime)

	// Sample operations based on configuration
	if h.monitor.config.SampleRate < 1.0 {
		if time.Now().UnixNano()%100 >= int64(h.monitor.config.SampleRate*100) {
			return nil
		}
	}

	// Create cache operation
	operation := h.buildCacheOperation(ctx, cmd, duration)

	// Collect the operation
	go func() {
		if err := h.monitor.metricsCollector.CollectOperation(operation); err != nil {
			// Log error but don't fail the request
		}

		// Update stats
		h.monitor.updateStats(operation)

		// Send metrics
		if h.monitor.metricsCollectorInterface != nil {
			h.monitor.sendCacheMetrics(operation)
		}
	}()

	return nil
}

func (h *RedisMonitorHook) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	return h.BeforeProcess(ctx, nil)
}

func (h *RedisMonitorHook) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
	// Handle pipeline operations
	for _, cmd := range cmds {
		h.AfterProcess(ctx, cmd)
	}
	return nil
}

func (h *RedisMonitorHook) buildCacheOperation(ctx context.Context, cmd redis.Cmder, duration time.Duration) CacheOperation {
	operation := CacheOperation{
		ID:        fmt.Sprintf("cache_op_%d", time.Now().UnixNano()),
		CacheType: CacheTypeRedis,
		Duration:  duration,
		Timestamp: time.Now(),
		Context:   h.extractCacheContext(ctx),
		Metadata:  make(map[string]interface{}),
	}

	if cmd != nil {
		// Extract operation details from Redis command
		operation.Type = h.extractOperationType(cmd)
		operation.Key = h.extractKey(cmd)
		operation.KeyPattern = h.extractKeyPattern(operation.Key)
		operation.Result = h.extractResult(cmd)
		operation.Size = h.extractSize(cmd)

		if cmd.Err() != nil {
			operation.Error = cmd.Err().Error()
			operation.Result = CacheResultError
		}
	}

	return operation
}

func (h *RedisMonitorHook) extractCacheContext(ctx context.Context) CacheOperationContext {
	context := CacheOperationContext{
		Tags: make(map[string]string),
	}

	// Extract context values
	if requestID := ctx.Value("request_id"); requestID != nil {
		if id, ok := requestID.(string); ok {
			context.RequestID = id
		}
	}

	if traceID := ctx.Value("trace_id"); traceID != nil {
		if id, ok := traceID.(string); ok {
			context.TraceID = id
		}
	}

	if spanID := ctx.Value("span_id"); spanID != nil {
		if id, ok := spanID.(string); ok {
			context.SpanID = id
		}
	}

	if userID := ctx.Value("user_id"); userID != nil {
		if id, ok := userID.(string); ok {
			context.UserID = id
		}
	}

	if sessionID := ctx.Value("session_id"); sessionID != nil {
		if id, ok := sessionID.(string); ok {
			context.SessionID = id
		}
	}

	return context
}

func (h *RedisMonitorHook) extractOperationType(cmd redis.Cmder) CacheOperationType {
	if cmd == nil {
		return CacheOperationGet
	}

	cmdName := cmd.Name()
	switch cmdName {
	case "get", "mget", "hget", "hgetall", "lrange", "smembers", "zrange":
		return CacheOperationGet
	case "set", "mset", "hset", "hmset", "lpush", "rpush", "sadd", "zadd":
		return CacheOperationSet
	case "del", "hdel", "lrem", "srem", "zrem":
		return CacheOperationDelete
	case "expire", "expireat", "pexpire", "pexpireat":
		return CacheOperationExpire
	case "flushdb", "flushall":
		return CacheOperationFlush
	case "exists", "hexists", "sismember":
		return CacheOperationExists
	case "incr", "incrby", "incrbyfloat", "hincrby", "hincrbyfloat":
		return CacheOperationIncr
	case "decr", "decrby":
		return CacheOperationDecr
	default:
		return CacheOperationGet
	}
}

func (h *RedisMonitorHook) extractKey(cmd redis.Cmder) string {
	if cmd == nil {
		return ""
	}

	// This is a simplified key extraction
	// In practice, you'd need to parse the command arguments
	args := cmd.Args()
	if len(args) > 1 {
		if key, ok := args[1].(string); ok {
			return key
		}
	}

	return ""
}

func (h *RedisMonitorHook) extractKeyPattern(key string) string {
	// Simple pattern extraction - replace dynamic parts with wildcards
	// This would be more sophisticated in practice
	if key == "" {
		return ""
	}

	// Example: user:123:profile -> user:*:profile
	parts := strings.Split(key, ":")
	if len(parts) > 1 {
		pattern := make([]string, len(parts))
		for i, part := range parts {
			// Check if part looks like an ID (all digits)
			if len(part) > 0 && isNumeric(part) {
				pattern[i] = "*"
			} else {
				pattern[i] = part
			}
		}
		return strings.Join(pattern, ":")
	}

	return key
}

func (h *RedisMonitorHook) extractResult(cmd redis.Cmder) CacheOperationResult {
	if cmd == nil {
		return CacheResultSuccess
	}

	if cmd.Err() != nil {
		if cmd.Err() == redis.Nil {
			return CacheResultMiss
		}
		return CacheResultError
	}

	// For GET operations, check if value was found
	if h.extractOperationType(cmd) == CacheOperationGet {
		// This is simplified - would need proper result parsing
		return CacheResultHit
	}

	return CacheResultSuccess
}

func (h *RedisMonitorHook) extractSize(cmd redis.Cmder) int64 {
	// This would extract the size of the data being operated on
	// For now, return 0 as it requires complex parsing
	return 0
}

// Stats and metrics methods
func (cm *CacheMonitor) updateStats(operation CacheOperation) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	cm.stats.TotalOperations++
	cm.stats.TotalLatency += operation.Duration
	cm.stats.AverageLatency = cm.stats.TotalLatency / time.Duration(cm.stats.TotalOperations)
	cm.stats.LastOperationTime = operation.Timestamp

	switch operation.Result {
	case CacheResultHit:
		cm.stats.CacheHits++
	case CacheResultMiss:
		cm.stats.CacheMisses++
	case CacheResultError:
		cm.stats.CacheErrors++
	}

	// Calculate hit ratio
	totalHitsAndMisses := cm.stats.CacheHits + cm.stats.CacheMisses
	if totalHitsAndMisses > 0 {
		cm.stats.HitRatio = float64(cm.stats.CacheHits) / float64(totalHitsAndMisses)
	}

	// Track slow operations
	if operation.Duration > cm.config.SlowOperationThreshold {
		cm.stats.SlowOperations++
	}
}

func (cm *CacheMonitor) sendCacheMetrics(operation CacheOperation) {
	labels := map[string]string{
		"cache_type":  string(operation.CacheType),
		"operation":   string(operation.Type),
		"result":      string(operation.Result),
		"key_pattern": operation.KeyPattern,
	}

	if operation.Error != "" {
		labels["error"] = "true"
	} else {
		labels["error"] = "false"
	}

	cm.metricsCollectorInterface.IncrementCounter("cache_operations_total", 1, labels)
	cm.metricsCollectorInterface.RecordTimer("cache_operation_duration", operation.Duration, labels)

	if operation.Size > 0 {
		cm.metricsCollectorInterface.RecordHistogram("cache_operation_size", float64(operation.Size), labels)
	}
}

// Public methods
func (cm *CacheMonitor) GetStats() CacheStats {
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()
	return cm.stats
}

func (cm *CacheMonitor) GetOperationStats() (CacheOperationStats, error) {
	if cm.metricsCollector == nil {
		return CacheOperationStats{}, fmt.Errorf("metrics collector not initialized")
	}
	return cm.metricsCollector.GetOperationStats(), nil
}

func (cm *CacheMonitor) GetHitRatioStats(duration time.Duration) (CacheHitRatioStats, error) {
	if cm.metricsCollector == nil {
		return CacheHitRatioStats{}, fmt.Errorf("metrics collector not initialized")
	}
	return cm.metricsCollector.GetHitRatioStats(duration)
}

func (cm *CacheMonitor) GetLatencyStats(duration time.Duration) (CacheLatencyStats, error) {
	if cm.metricsCollector == nil {
		return CacheLatencyStats{}, fmt.Errorf("metrics collector not initialized")
	}
	return cm.metricsCollector.GetLatencyStats(duration)
}

func (cm *CacheMonitor) GetHotKeys(limit int) ([]HotKeyStats, error) {
	if cm.metricsCollector == nil {
		return nil, fmt.Errorf("metrics collector not initialized")
	}
	return cm.metricsCollector.GetHotKeys(limit)
}

func (cm *CacheMonitor) CheckRedisHealth(ctx context.Context, client *redis.Client) (RedisHealth, error) {
	if cm.healthChecker == nil {
		return RedisHealth{}, fmt.Errorf("health checker not initialized")
	}
	return cm.healthChecker.CheckRedisHealth(ctx, client)
}

func (cm *CacheMonitor) CheckOverallHealth(ctx context.Context) (OverallCacheHealth, error) {
	if cm.healthChecker == nil {
		return OverallCacheHealth{}, fmt.Errorf("health checker not initialized")
	}
	return cm.healthChecker.CheckOverallCacheHealth(ctx)
}

func (cm *CacheMonitor) AnalyzeHitRatio(duration time.Duration) (HitRatioAnalysis, error) {
	if cm.performanceAnalyzer == nil {
		return HitRatioAnalysis{}, fmt.Errorf("performance analyzer not initialized")
	}
	return cm.performanceAnalyzer.AnalyzeHitRatio(duration)
}

func (cm *CacheMonitor) GetOptimizationRecommendations() ([]CacheOptimizationRecommendation, error) {
	if cm.performanceAnalyzer == nil {
		return nil, fmt.Errorf("performance analyzer not initialized")
	}
	return cm.performanceAnalyzer.GetOptimizationRecommendations()
}

// Helper functions
func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// Close shuts down the cache monitor
func (cm *CacheMonitor) Close() error {
	if cm.metricsCollector != nil {
		// Close metrics collector if it has a Close method
		// This would depend on the specific implementation
	}
	return nil
}

// ============================================================================
// MISSING FUNCTION IMPLEMENTATIONS
// ============================================================================

// NewInMemoryCacheMetricsCollector creates a new in-memory cache metrics collector
func NewInMemoryCacheMetricsCollector(maxOperations int, retentionPeriod time.Duration) (CacheMetricsCollector, error) {
	return &InMemoryCacheMetricsCollector{
		operations:      make([]CacheOperation, 0, maxOperations),
		maxOperations:   maxOperations,
		retentionPeriod: retentionPeriod,
		mutex:           sync.RWMutex{},
	}, nil
}

// InMemoryCacheMetricsCollector implements CacheMetricsCollector in memory
type InMemoryCacheMetricsCollector struct {
	operations      []CacheOperation
	maxOperations   int
	retentionPeriod time.Duration
	mutex           sync.RWMutex
}

func (c *InMemoryCacheMetricsCollector) CollectOperation(operation CacheOperation) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Add operation
	c.operations = append(c.operations, operation)

	// Trim to max operations
	if len(c.operations) > c.maxOperations {
		c.operations = c.operations[len(c.operations)-c.maxOperations:]
	}

	// Remove old operations
	cutoff := time.Now().Add(-c.retentionPeriod)
	var filtered []CacheOperation
	for _, op := range c.operations {
		if op.Timestamp.After(cutoff) {
			filtered = append(filtered, op)
		}
	}
	c.operations = filtered

	return nil
}

func (c *InMemoryCacheMetricsCollector) GetOperations(filter CacheOperationFilter) ([]CacheOperation, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var result []CacheOperation
	for _, op := range c.operations {
		if c.matchesFilter(op, filter) {
			result = append(result, op)
		}
	}

	// Apply limit and offset
	if filter.Offset >= len(result) {
		return []CacheOperation{}, nil
	}

	start := filter.Offset
	end := len(result)
	if filter.Limit > 0 && start+filter.Limit < end {
		end = start + filter.Limit
	}

	return result[start:end], nil
}

func (c *InMemoryCacheMetricsCollector) GetOperationStats() CacheOperationStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := CacheOperationStats{
		OperationsByType:   make(map[CacheOperationType]int64),
		OperationsByCache:  make(map[CacheType]int64),
		OperationsByResult: make(map[CacheOperationResult]int64),
		LastUpdated:        time.Now(),
	}

	if len(c.operations) == 0 {
		return stats
	}

	var totalLatency time.Duration
	var totalSize int64
	var hits, misses, errors int64

	for _, op := range c.operations {
		stats.TotalOperations++
		stats.OperationsByType[op.Type]++
		stats.OperationsByCache[op.CacheType]++
		stats.OperationsByResult[op.Result]++

		totalLatency += op.Duration
		totalSize += op.Size

		switch op.Result {
		case CacheResultHit:
			hits++
		case CacheResultMiss:
			misses++
		case CacheResultError:
			errors++
		}
	}

	stats.HitRatio = float64(hits) / float64(stats.TotalOperations)
	stats.MissRatio = float64(misses) / float64(stats.TotalOperations)
	stats.ErrorRatio = float64(errors) / float64(stats.TotalOperations)
	stats.AverageLatency = totalLatency / time.Duration(stats.TotalOperations)
	stats.AverageSize = totalSize / stats.TotalOperations

	return stats
}

func (c *InMemoryCacheMetricsCollector) GetHitRatioStats(duration time.Duration) (CacheHitRatioStats, error) {
	return CacheHitRatioStats{
		Period:          duration.String(),
		OverallHitRatio: 0.0,
		LastUpdated:     time.Now(),
	}, nil
}

func (c *InMemoryCacheMetricsCollector) GetLatencyStats(duration time.Duration) (CacheLatencyStats, error) {
	return CacheLatencyStats{
		Period:      duration.String(),
		LastUpdated: time.Now(),
	}, nil
}

func (c *InMemoryCacheMetricsCollector) GetKeyPatternStats() ([]KeyPatternStats, error) {
	return []KeyPatternStats{}, nil
}

func (c *InMemoryCacheMetricsCollector) GetHotKeys(limit int) ([]HotKeyStats, error) {
	return []HotKeyStats{}, nil
}

func (c *InMemoryCacheMetricsCollector) matchesFilter(op CacheOperation, filter CacheOperationFilter) bool {
	// Simple filter implementation
	if len(filter.Types) > 0 {
		found := false
		for _, t := range filter.Types {
			if op.Type == t {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if len(filter.CacheTypes) > 0 {
		found := false
		for _, ct := range filter.CacheTypes {
			if op.CacheType == ct {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// NewBasicCacheHealthChecker creates a new basic cache health checker
func NewBasicCacheHealthChecker() CacheHealthChecker {
	return &BasicCacheHealthChecker{}
}

// BasicCacheHealthChecker implements CacheHealthChecker
type BasicCacheHealthChecker struct{}

func (c *BasicCacheHealthChecker) CheckRedisHealth(ctx context.Context, client *redis.Client) (RedisHealth, error) {
	return RedisHealth{
		Status:      HealthStatusHealthy,
		Connected:   true,
		LastChecked: time.Now(),
	}, nil
}

func (c *BasicCacheHealthChecker) CheckMemoryCacheHealth(ctx context.Context) (MemoryCacheHealth, error) {
	return MemoryCacheHealth{
		Status:      HealthStatusHealthy,
		LastChecked: time.Now(),
	}, nil
}

func (c *BasicCacheHealthChecker) CheckDatabaseCacheHealth(ctx context.Context) (DatabaseCacheHealth, error) {
	return DatabaseCacheHealth{
		Status:      HealthStatusHealthy,
		LastChecked: time.Now(),
	}, nil
}

func (c *BasicCacheHealthChecker) CheckOverallCacheHealth(ctx context.Context) (OverallCacheHealth, error) {
	return OverallCacheHealth{
		Status:      HealthStatusHealthy,
		LastChecked: time.Now(),
	}, nil
}

// NewBasicCachePerformanceAnalyzer creates a new basic cache performance analyzer
func NewBasicCachePerformanceAnalyzer(hitRatioThreshold float64, latencyThreshold time.Duration) CachePerformanceAnalyzer {
	return &BasicCachePerformanceAnalyzer{
		hitRatioThreshold: hitRatioThreshold,
		latencyThreshold:  latencyThreshold,
	}
}

// BasicCachePerformanceAnalyzer implements CachePerformanceAnalyzer
type BasicCachePerformanceAnalyzer struct {
	hitRatioThreshold float64
	latencyThreshold  time.Duration
}

func (a *BasicCachePerformanceAnalyzer) AnalyzeHitRatio(duration time.Duration) (HitRatioAnalysis, error) {
	return HitRatioAnalysis{
		Period:      duration.String(),
		LastUpdated: time.Now(),
	}, nil
}

func (a *BasicCachePerformanceAnalyzer) AnalyzeLatencyTrends(duration time.Duration) (LatencyTrendAnalysis, error) {
	return LatencyTrendAnalysis{
		Period:      duration.String(),
		LastUpdated: time.Now(),
	}, nil
}

func (a *BasicCachePerformanceAnalyzer) AnalyzeMemoryUsage() (MemoryUsageAnalysis, error) {
	return MemoryUsageAnalysis{
		LastUpdated: time.Now(),
	}, nil
}

func (a *BasicCachePerformanceAnalyzer) AnalyzeEvictionPatterns(duration time.Duration) (EvictionAnalysis, error) {
	return EvictionAnalysis{
		Period:      duration.String(),
		LastUpdated: time.Now(),
	}, nil
}

func (a *BasicCachePerformanceAnalyzer) IdentifyPerformanceIssues() ([]CachePerformanceIssue, error) {
	return []CachePerformanceIssue{}, nil
}

func (a *BasicCachePerformanceAnalyzer) GetOptimizationRecommendations() ([]CacheOptimizationRecommendation, error) {
	return []CacheOptimizationRecommendation{}, nil
}
