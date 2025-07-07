package observability

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// QueueMonitor provides comprehensive queue system monitoring
type QueueMonitor struct {
	config           QueueMonitorConfig
	jobCollector     JobCollector
	workerTracker    WorkerTracker
	queueAnalyzer    QueueAnalyzer
	healthChecker    QueueHealthChecker
	metricsCollector MetricsCollector
	mutex            sync.RWMutex
	stats            QueueStats
}

// QueueMonitorConfig configures queue monitoring
type QueueMonitorConfig struct {
	Enabled                 bool          `json:"enabled"`
	CollectJobMetrics       bool          `json:"collect_job_metrics"`
	CollectWorkerMetrics    bool          `json:"collect_worker_metrics"`
	CollectQueueMetrics     bool          `json:"collect_queue_metrics"`
	TrackJobDuration        bool          `json:"track_job_duration"`
	TrackJobRetries         bool          `json:"track_job_retries"`
	TrackWorkerHealth       bool          `json:"track_worker_health"`
	TrackQueueDepth         bool          `json:"track_queue_depth"`
	SampleRate              float64       `json:"sample_rate"`
	RetentionPeriod         time.Duration `json:"retention_period"`
	MaxJobs                 int           `json:"max_jobs"`
	SlowJobThreshold        time.Duration `json:"slow_job_threshold"`
	StuckJobThreshold       time.Duration `json:"stuck_job_threshold"`
	HighQueueDepthThreshold int64         `json:"high_queue_depth_threshold"`
	AlertOnSlowJobs         bool          `json:"alert_on_slow_jobs"`
	AlertOnFailedJobs       bool          `json:"alert_on_failed_jobs"`
	AlertOnStuckJobs        bool          `json:"alert_on_stuck_jobs"`
	AlertOnWorkerIssues     bool          `json:"alert_on_worker_issues"`
	AlertOnQueueBacklog     bool          `json:"alert_on_queue_backlog"`
}

// JobCollector collects job execution metrics
type JobCollector interface {
	CollectJob(job JobMetric) error
	GetJobs(filter JobFilter) ([]JobMetric, error)
	GetJobStats() JobStats
	GetSlowJobs(threshold time.Duration, limit int) ([]JobMetric, error)
	GetFailedJobs(limit int) ([]JobMetric, error)
	GetJobsByQueue(queue string, limit int) ([]JobMetric, error)
	GetJobsByType(jobType string, limit int) ([]JobMetric, error)
}

// WorkerTracker tracks worker performance and health
type WorkerTracker interface {
	TrackWorker(worker WorkerMetric) error
	GetWorkers() ([]WorkerMetric, error)
	GetWorkerStats() WorkerStats
	GetActiveWorkers() ([]WorkerMetric, error)
	GetWorkerHealth(workerID string) (WorkerHealth, error)
	GetWorkersByQueue(queue string) ([]WorkerMetric, error)
}

// QueueAnalyzer analyzes queue performance
type QueueAnalyzer interface {
	AnalyzeQueueDepth(queue string, duration time.Duration) (QueueDepthAnalysis, error)
	AnalyzeJobThroughput(duration time.Duration) (JobThroughputAnalysis, error)
	AnalyzeWorkerUtilization(duration time.Duration) (WorkerUtilizationAnalysis, error)
	IdentifyBottlenecks() ([]QueueBottleneck, error)
	GetOptimizationRecommendations() ([]QueueOptimizationRecommendation, error)
}

// QueueHealthChecker checks queue system health
type QueueHealthChecker interface {
	CheckQueueHealth(ctx context.Context, queue string) (QueueHealth, error)
	CheckWorkerHealth(ctx context.Context, workerID string) (WorkerHealth, error)
	CheckOverallHealth(ctx context.Context) (OverallQueueHealth, error)
}

// Job status types
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusRetrying  JobStatus = "retrying"
	JobStatusCancelled JobStatus = "cancelled"
	JobStatusTimeout   JobStatus = "timeout"
	JobStatusStuck     JobStatus = "stuck"
)

// Job priority levels
type JobPriority string

const (
	JobPriorityLow      JobPriority = "low"
	JobPriorityNormal   JobPriority = "normal"
	JobPriorityHigh     JobPriority = "high"
	JobPriorityCritical JobPriority = "critical"
)

// Worker status types
type WorkerStatus string

const (
	WorkerStatusIdle      WorkerStatus = "idle"
	WorkerStatusBusy      WorkerStatus = "busy"
	WorkerStatusStopped   WorkerStatus = "stopped"
	WorkerStatusError     WorkerStatus = "error"
	WorkerStatusUnhealthy WorkerStatus = "unhealthy"
)

// Job metric
type JobMetric struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Queue       string                 `json:"queue"`
	Priority    JobPriority            `json:"priority"`
	Status      JobStatus              `json:"status"`
	WorkerID    string                 `json:"worker_id"`
	Payload     map[string]interface{} `json:"payload,omitempty"`
	PayloadSize int64                  `json:"payload_size"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration"`
	WaitTime    time.Duration          `json:"wait_time"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	Error       string                 `json:"error,omitempty"`
	ErrorCode   string                 `json:"error_code,omitempty"`
	StackTrace  string                 `json:"stack_trace,omitempty"`
	Context     JobContext             `json:"context"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Performance JobPerformance         `json:"performance"`
}

type JobContext struct {
	RequestID     string            `json:"request_id"`
	TraceID       string            `json:"trace_id"`
	SpanID        string            `json:"span_id"`
	UserID        string            `json:"user_id"`
	SessionID     string            `json:"session_id"`
	CorrelationID string            `json:"correlation_id"`
	Source        string            `json:"source"`
	Environment   string            `json:"environment"`
	Tags          map[string]string `json:"tags,omitempty"`
}

type JobPerformance struct {
	CPUTime       time.Duration `json:"cpu_time"`
	MemoryUsed    int64         `json:"memory_used"`
	MemoryPeak    int64         `json:"memory_peak"`
	DiskReads     int64         `json:"disk_reads"`
	DiskWrites    int64         `json:"disk_writes"`
	NetworkCalls  int64         `json:"network_calls"`
	DatabaseCalls int64         `json:"database_calls"`
	CacheCalls    int64         `json:"cache_calls"`
	ExternalCalls int64         `json:"external_calls"`
}

// Worker metric
type WorkerMetric struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Queue          string                 `json:"queue"`
	Status         WorkerStatus           `json:"status"`
	CurrentJob     *JobMetric             `json:"current_job,omitempty"`
	JobsProcessed  int64                  `json:"jobs_processed"`
	JobsCompleted  int64                  `json:"jobs_completed"`
	JobsFailed     int64                  `json:"jobs_failed"`
	StartedAt      time.Time              `json:"started_at"`
	LastActivity   time.Time              `json:"last_activity"`
	LastError      string                 `json:"last_error,omitempty"`
	ErrorCount     int64                  `json:"error_count"`
	Uptime         time.Duration          `json:"uptime"`
	CPUUsage       float64                `json:"cpu_usage"`
	MemoryUsage    int64                  `json:"memory_usage"`
	Concurrency    int                    `json:"concurrency"`
	MaxConcurrency int                    `json:"max_concurrency"`
	Performance    WorkerPerformance      `json:"performance"`
	Health         WorkerHealthMetrics    `json:"health"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type WorkerPerformance struct {
	AverageJobDuration time.Duration `json:"average_job_duration"`
	JobThroughput      float64       `json:"job_throughput"`
	SuccessRate        float64       `json:"success_rate"`
	ErrorRate          float64       `json:"error_rate"`
	UtilizationRate    float64       `json:"utilization_rate"`
	IdleTime           time.Duration `json:"idle_time"`
	BusyTime           time.Duration `json:"busy_time"`
}

type WorkerHealthMetrics struct {
	Status             HealthStatus  `json:"status"`
	LastHealthCheck    time.Time     `json:"last_health_check"`
	ResponseTime       time.Duration `json:"response_time"`
	MemoryUsagePercent float64       `json:"memory_usage_percent"`
	CPUUsagePercent    float64       `json:"cpu_usage_percent"`
	ErrorRatePercent   float64       `json:"error_rate_percent"`
	ConsecutiveErrors  int64         `json:"consecutive_errors"`
	Issues             []WorkerIssue `json:"issues"`
}

type WorkerIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
	Count       int64     `json:"count"`
}

// Filter types
type JobFilter struct {
	Types       []string      `json:"types,omitempty"`
	Queues      []string      `json:"queues,omitempty"`
	Statuses    []JobStatus   `json:"statuses,omitempty"`
	Priorities  []JobPriority `json:"priorities,omitempty"`
	WorkerIDs   []string      `json:"worker_ids,omitempty"`
	MinDuration time.Duration `json:"min_duration,omitempty"`
	MaxDuration time.Duration `json:"max_duration,omitempty"`
	TimeRange   TimeRange     `json:"time_range"`
	HasError    *bool         `json:"has_error,omitempty"`
	UserID      string        `json:"user_id,omitempty"`
	RequestID   string        `json:"request_id,omitempty"`
	Limit       int           `json:"limit"`
	Offset      int           `json:"offset"`
}

// Stats types
type JobStats struct {
	TotalJobs           int64                 `json:"total_jobs"`
	JobsByStatus        map[JobStatus]int64   `json:"jobs_by_status"`
	JobsByType          map[string]int64      `json:"jobs_by_type"`
	JobsByQueue         map[string]int64      `json:"jobs_by_queue"`
	JobsByPriority      map[JobPriority]int64 `json:"jobs_by_priority"`
	AverageDuration     time.Duration         `json:"average_duration"`
	MedianDuration      time.Duration         `json:"median_duration"`
	P95Duration         time.Duration         `json:"p95_duration"`
	P99Duration         time.Duration         `json:"p99_duration"`
	AverageWaitTime     time.Duration         `json:"average_wait_time"`
	SuccessRate         float64               `json:"success_rate"`
	FailureRate         float64               `json:"failure_rate"`
	RetryRate           float64               `json:"retry_rate"`
	ThroughputPerSecond float64               `json:"throughput_per_second"`
	ThroughputPerMinute float64               `json:"throughput_per_minute"`
	ThroughputPerHour   float64               `json:"throughput_per_hour"`
	LastUpdated         time.Time             `json:"last_updated"`
}

type WorkerStats struct {
	TotalWorkers       int64                  `json:"total_workers"`
	ActiveWorkers      int64                  `json:"active_workers"`
	IdleWorkers        int64                  `json:"idle_workers"`
	BusyWorkers        int64                  `json:"busy_workers"`
	UnhealthyWorkers   int64                  `json:"unhealthy_workers"`
	WorkersByQueue     map[string]int64       `json:"workers_by_queue"`
	WorkersByStatus    map[WorkerStatus]int64 `json:"workers_by_status"`
	AverageUtilization float64                `json:"average_utilization"`
	TotalJobsProcessed int64                  `json:"total_jobs_processed"`
	TotalJobsCompleted int64                  `json:"total_jobs_completed"`
	TotalJobsFailed    int64                  `json:"total_jobs_failed"`
	AverageUptime      time.Duration          `json:"average_uptime"`
	LastUpdated        time.Time              `json:"last_updated"`
}

// Health check types
type QueueHealth struct {
	Name            string         `json:"name"`
	Status          HealthStatus   `json:"status"`
	Depth           int64          `json:"depth"`
	MaxDepth        int64          `json:"max_depth"`
	DepthPercent    float64        `json:"depth_percent"`
	ProcessingRate  float64        `json:"processing_rate"`
	AverageWaitTime time.Duration  `json:"average_wait_time"`
	OldestJobAge    time.Duration  `json:"oldest_job_age"`
	StuckJobs       int64          `json:"stuck_jobs"`
	FailedJobs      int64          `json:"failed_jobs"`
	ActiveWorkers   int64          `json:"active_workers"`
	Issues          []QueueIssue   `json:"issues"`
	Warnings        []QueueWarning `json:"warnings"`
	Recommendations []string       `json:"recommendations"`
	LastChecked     time.Time      `json:"last_checked"`
}

type WorkerHealth struct {
	ID                string        `json:"id"`
	Status            HealthStatus  `json:"status"`
	Uptime            time.Duration `json:"uptime"`
	JobsProcessed     int64         `json:"jobs_processed"`
	SuccessRate       float64       `json:"success_rate"`
	ErrorRate         float64       `json:"error_rate"`
	AverageJobTime    time.Duration `json:"average_job_time"`
	CPUUsage          float64       `json:"cpu_usage"`
	MemoryUsage       int64         `json:"memory_usage"`
	LastActivity      time.Time     `json:"last_activity"`
	ConsecutiveErrors int64         `json:"consecutive_errors"`
	Issues            []WorkerIssue `json:"issues"`
	Recommendations   []string      `json:"recommendations"`
	LastChecked       time.Time     `json:"last_checked"`
}

type OverallQueueHealth struct {
	Status            HealthStatus       `json:"status"`
	TotalQueues       int64              `json:"total_queues"`
	HealthyQueues     int64              `json:"healthy_queues"`
	UnhealthyQueues   int64              `json:"unhealthy_queues"`
	TotalWorkers      int64              `json:"total_workers"`
	HealthyWorkers    int64              `json:"healthy_workers"`
	UnhealthyWorkers  int64              `json:"unhealthy_workers"`
	TotalJobs         int64              `json:"total_jobs"`
	PendingJobs       int64              `json:"pending_jobs"`
	RunningJobs       int64              `json:"running_jobs"`
	FailedJobs        int64              `json:"failed_jobs"`
	OverallThroughput float64            `json:"overall_throughput"`
	AverageWaitTime   time.Duration      `json:"average_wait_time"`
	Issues            []QueueSystemIssue `json:"issues"`
	Recommendations   []string           `json:"recommendations"`
	LastChecked       time.Time          `json:"last_checked"`
}

type QueueIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Impact      string    `json:"impact"`
	Count       int64     `json:"count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

type QueueWarning struct {
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	Threshold    float64   `json:"threshold"`
	CurrentValue float64   `json:"current_value"`
	Timestamp    time.Time `json:"timestamp"`
}

type QueueSystemIssue struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Impact      string    `json:"impact"`
	Resource    string    `json:"resource"`
	Count       int64     `json:"count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

// Analysis types
type QueueDepthAnalysis struct {
	Queue           string                `json:"queue"`
	Period          string                `json:"period"`
	CurrentDepth    int64                 `json:"current_depth"`
	MaxDepth        int64                 `json:"max_depth"`
	AverageDepth    float64               `json:"average_depth"`
	DepthTrend      string                `json:"depth_trend"`
	TrendChange     float64               `json:"trend_change"`
	DepthHistory    []QueueDepthPoint     `json:"depth_history"`
	PeakTimes       []PeakTime            `json:"peak_times"`
	Recommendations []DepthRecommendation `json:"recommendations"`
	LastUpdated     time.Time             `json:"last_updated"`
}

type QueueDepthPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Depth     int64     `json:"depth"`
	Workers   int64     `json:"workers"`
}

type PeakTime struct {
	Time  time.Time `json:"time"`
	Depth int64     `json:"depth"`
	Cause string    `json:"cause"`
}

type DepthRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type JobThroughputAnalysis struct {
	Period            string                     `json:"period"`
	CurrentThroughput float64                    `json:"current_throughput"`
	TargetThroughput  float64                    `json:"target_throughput"`
	ThroughputTrend   string                     `json:"throughput_trend"`
	TrendChange       float64                    `json:"trend_change"`
	ThroughputHistory []ThroughputPoint          `json:"throughput_history"`
	ThroughputByQueue map[string]float64         `json:"throughput_by_queue"`
	ThroughputByType  map[string]float64         `json:"throughput_by_type"`
	Bottlenecks       []ThroughputBottleneck     `json:"bottlenecks"`
	Recommendations   []ThroughputRecommendation `json:"recommendations"`
	LastUpdated       time.Time                  `json:"last_updated"`
}

type ThroughputPoint struct {
	Timestamp  time.Time `json:"timestamp"`
	Throughput float64   `json:"throughput"`
	Completed  int64     `json:"completed"`
	Failed     int64     `json:"failed"`
}

type ThroughputBottleneck struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Impact      string   `json:"impact"`
	Severity    string   `json:"severity"`
	Resource    string   `json:"resource"`
	Suggestions []string `json:"suggestions"`
}

type ThroughputRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type WorkerUtilizationAnalysis struct {
	Period               string                      `json:"period"`
	OverallUtilization   float64                     `json:"overall_utilization"`
	TargetUtilization    float64                     `json:"target_utilization"`
	UtilizationTrend     string                      `json:"utilization_trend"`
	TrendChange          float64                     `json:"trend_change"`
	UtilizationHistory   []UtilizationPoint          `json:"utilization_history"`
	UtilizationByQueue   map[string]float64          `json:"utilization_by_queue"`
	UtilizationByWorker  map[string]float64          `json:"utilization_by_worker"`
	UnderutilizedWorkers []UnderutilizedWorker       `json:"underutilized_workers"`
	OverutilizedWorkers  []OverutilizedWorker        `json:"overutilized_workers"`
	Recommendations      []UtilizationRecommendation `json:"recommendations"`
	LastUpdated          time.Time                   `json:"last_updated"`
}

type UtilizationPoint struct {
	Timestamp     time.Time `json:"timestamp"`
	Utilization   float64   `json:"utilization"`
	ActiveWorkers int64     `json:"active_workers"`
	IdleWorkers   int64     `json:"idle_workers"`
}

type UnderutilizedWorker struct {
	WorkerID    string        `json:"worker_id"`
	Utilization float64       `json:"utilization"`
	IdleTime    time.Duration `json:"idle_time"`
	Suggestions []string      `json:"suggestions"`
}

type OverutilizedWorker struct {
	WorkerID    string   `json:"worker_id"`
	Utilization float64  `json:"utilization"`
	CPUUsage    float64  `json:"cpu_usage"`
	MemoryUsage int64    `json:"memory_usage"`
	Suggestions []string `json:"suggestions"`
}

type UtilizationRecommendation struct {
	Type        string  `json:"type"`
	Priority    string  `json:"priority"`
	Description string  `json:"description"`
	Impact      string  `json:"impact"`
	Effort      string  `json:"effort"`
	Confidence  float64 `json:"confidence"`
}

type QueueBottleneck struct {
	Type         string        `json:"type"`
	Description  string        `json:"description"`
	Impact       string        `json:"impact"`
	Severity     string        `json:"severity"`
	Resource     string        `json:"resource"`
	Queue        string        `json:"queue"`
	Metric       string        `json:"metric"`
	Threshold    float64       `json:"threshold"`
	CurrentValue float64       `json:"current_value"`
	Duration     time.Duration `json:"duration"`
	FirstSeen    time.Time     `json:"first_seen"`
	LastSeen     time.Time     `json:"last_seen"`
	Frequency    int64         `json:"frequency"`
}

type QueueOptimizationRecommendation struct {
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

type QueueStats struct {
	TotalJobs          int64         `json:"total_jobs"`
	CompletedJobs      int64         `json:"completed_jobs"`
	FailedJobs         int64         `json:"failed_jobs"`
	PendingJobs        int64         `json:"pending_jobs"`
	RunningJobs        int64         `json:"running_jobs"`
	ActiveWorkers      int64         `json:"active_workers"`
	IdleWorkers        int64         `json:"idle_workers"`
	AverageJobTime     time.Duration `json:"average_job_time"`
	TotalJobTime       time.Duration `json:"total_job_time"`
	Throughput         float64       `json:"throughput"`
	SuccessRate        float64       `json:"success_rate"`
	LastJobTime        time.Time     `json:"last_job_time"`
	LastWorkerActivity time.Time     `json:"last_worker_activity"`
}

// NewQueueMonitor creates a new queue monitor
func NewQueueMonitor(config QueueMonitorConfig, metricsCollector MetricsCollector) (*QueueMonitor, error) {
	monitor := &QueueMonitor{
		config:           config,
		metricsCollector: metricsCollector,
		stats:            QueueStats{},
	}

	if config.Enabled {
		// Initialize job collector
		jobCollector, err := NewInMemoryJobCollector(config.MaxJobs, config.RetentionPeriod)
		if err != nil {
			return nil, fmt.Errorf("failed to create job collector: %w", err)
		}
		monitor.jobCollector = jobCollector

		// Initialize worker tracker
		workerTracker := NewInMemoryWorkerTracker(config.RetentionPeriod)
		monitor.workerTracker = workerTracker

		// Initialize queue analyzer
		queueAnalyzer := NewBasicQueueAnalyzer(config.SlowJobThreshold, config.HighQueueDepthThreshold)
		monitor.queueAnalyzer = queueAnalyzer

		// Initialize health checker
		healthChecker := NewBasicQueueHealthChecker(config.StuckJobThreshold)
		monitor.healthChecker = healthChecker
	}

	return monitor, nil
}

// Job tracking methods
func (qm *QueueMonitor) TrackJobStart(job JobMetric) error {
	if !qm.config.Enabled || !qm.config.CollectJobMetrics {
		return nil
	}

	// Sample jobs based on configuration
	if qm.config.SampleRate < 1.0 {
		if time.Now().UnixNano()%100 >= int64(qm.config.SampleRate*100) {
			return nil
		}
	}

	job.Status = JobStatusRunning
	now := time.Now()
	job.StartedAt = &now

	if job.CreatedAt.IsZero() {
		job.CreatedAt = now
	} else {
		job.WaitTime = now.Sub(job.CreatedAt)
	}

	return qm.jobCollector.CollectJob(job)
}

func (qm *QueueMonitor) TrackJobComplete(job JobMetric) error {
	if !qm.config.Enabled || !qm.config.CollectJobMetrics {
		return nil
	}

	job.Status = JobStatusCompleted
	now := time.Now()
	job.CompletedAt = &now

	if job.StartedAt != nil {
		job.Duration = now.Sub(*job.StartedAt)
	}

	if err := qm.jobCollector.CollectJob(job); err != nil {
		return err
	}

	// Update stats
	qm.updateJobStats(job)

	// Send metrics
	if qm.metricsCollector != nil {
		qm.sendJobMetrics(job)
	}

	return nil
}

func (qm *QueueMonitor) TrackJobFailed(job JobMetric, err error) error {
	if !qm.config.Enabled || !qm.config.CollectJobMetrics {
		return nil
	}

	job.Status = JobStatusFailed
	now := time.Now()
	job.CompletedAt = &now

	if job.StartedAt != nil {
		job.Duration = now.Sub(*job.StartedAt)
	}

	if err != nil {
		job.Error = err.Error()
		job.ErrorCode = qm.extractErrorCode(err)
	}

	if err := qm.jobCollector.CollectJob(job); err != nil {
		return err
	}

	// Update stats
	qm.updateJobStats(job)

	// Send metrics
	if qm.metricsCollector != nil {
		qm.sendJobMetrics(job)
	}

	return nil
}

func (qm *QueueMonitor) TrackJobRetry(job JobMetric) error {
	if !qm.config.Enabled || !qm.config.CollectJobMetrics {
		return nil
	}

	job.Status = JobStatusRetrying
	job.RetryCount++

	return qm.jobCollector.CollectJob(job)
}

// Worker tracking methods
func (qm *QueueMonitor) TrackWorkerStart(worker WorkerMetric) error {
	if !qm.config.Enabled || !qm.config.CollectWorkerMetrics {
		return nil
	}

	worker.Status = WorkerStatusIdle
	worker.StartedAt = time.Now()
	worker.LastActivity = time.Now()

	return qm.workerTracker.TrackWorker(worker)
}

func (qm *QueueMonitor) TrackWorkerActivity(worker WorkerMetric) error {
	if !qm.config.Enabled || !qm.config.CollectWorkerMetrics {
		return nil
	}

	worker.LastActivity = time.Now()
	worker.Uptime = time.Since(worker.StartedAt)

	if err := qm.workerTracker.TrackWorker(worker); err != nil {
		return err
	}

	// Update stats
	qm.updateWorkerStats(worker)

	// Send metrics
	if qm.metricsCollector != nil {
		qm.sendWorkerMetrics(worker)
	}

	return nil
}

func (qm *QueueMonitor) TrackWorkerStop(worker WorkerMetric) error {
	if !qm.config.Enabled || !qm.config.CollectWorkerMetrics {
		return nil
	}

	worker.Status = WorkerStatusStopped
	worker.LastActivity = time.Now()
	worker.Uptime = time.Since(worker.StartedAt)

	return qm.workerTracker.TrackWorker(worker)
}

func (qm *QueueMonitor) TrackWorkerError(worker WorkerMetric, err error) error {
	if !qm.config.Enabled || !qm.config.CollectWorkerMetrics {
		return nil
	}

	worker.Status = WorkerStatusError
	worker.LastActivity = time.Now()
	worker.ErrorCount++
	worker.Health.ConsecutiveErrors++

	if err != nil {
		worker.LastError = err.Error()
	}

	return qm.workerTracker.TrackWorker(worker)
}

// Stats update methods
func (qm *QueueMonitor) updateJobStats(job JobMetric) {
	qm.mutex.Lock()
	defer qm.mutex.Unlock()

	qm.stats.TotalJobs++
	qm.stats.TotalJobTime += job.Duration
	qm.stats.LastJobTime = time.Now()

	if qm.stats.TotalJobs > 0 {
		qm.stats.AverageJobTime = qm.stats.TotalJobTime / time.Duration(qm.stats.TotalJobs)
	}

	switch job.Status {
	case JobStatusCompleted:
		qm.stats.CompletedJobs++
	case JobStatusFailed:
		qm.stats.FailedJobs++
	case JobStatusPending:
		qm.stats.PendingJobs++
	case JobStatusRunning:
		qm.stats.RunningJobs++
	}

	// Calculate success rate
	totalFinished := qm.stats.CompletedJobs + qm.stats.FailedJobs
	if totalFinished > 0 {
		qm.stats.SuccessRate = float64(qm.stats.CompletedJobs) / float64(totalFinished)
	}

	// Calculate throughput (jobs per second over last minute)
	qm.stats.Throughput = qm.calculateThroughput()
}

func (qm *QueueMonitor) updateWorkerStats(worker WorkerMetric) {
	qm.mutex.Lock()
	defer qm.mutex.Unlock()

	qm.stats.LastWorkerActivity = time.Now()

	switch worker.Status {
	case WorkerStatusIdle:
		qm.stats.IdleWorkers++
	case WorkerStatusBusy:
		qm.stats.ActiveWorkers++
	}
}

func (qm *QueueMonitor) sendJobMetrics(job JobMetric) {
	labels := map[string]string{
		"job_type": job.Type,
		"queue":    job.Queue,
		"status":   string(job.Status),
		"priority": string(job.Priority),
	}

	if job.Error != "" {
		labels["error"] = "true"
		labels["error_code"] = job.ErrorCode
	} else {
		labels["error"] = "false"
	}

	qm.metricsCollector.IncrementCounter("queue_jobs_total", 1, labels)
	qm.metricsCollector.RecordTimer("queue_job_duration", job.Duration, labels)
	qm.metricsCollector.RecordTimer("queue_job_wait_time", job.WaitTime, labels)

	if job.RetryCount > 0 {
		qm.metricsCollector.RecordHistogram("queue_job_retries", float64(job.RetryCount), labels)
	}

	if job.PayloadSize > 0 {
		qm.metricsCollector.RecordHistogram("queue_job_payload_size", float64(job.PayloadSize), labels)
	}
}

func (qm *QueueMonitor) sendWorkerMetrics(worker WorkerMetric) {
	labels := map[string]string{
		"worker_id": worker.ID,
		"queue":     worker.Queue,
		"status":    string(worker.Status),
	}

	qm.metricsCollector.SetGauge("queue_worker_jobs_processed", float64(worker.JobsProcessed), labels)
	qm.metricsCollector.SetGauge("queue_worker_jobs_completed", float64(worker.JobsCompleted), labels)
	qm.metricsCollector.SetGauge("queue_worker_jobs_failed", float64(worker.JobsFailed), labels)
	qm.metricsCollector.SetGauge("queue_worker_uptime", float64(worker.Uptime.Seconds()), labels)
	qm.metricsCollector.SetGauge("queue_worker_cpu_usage", worker.CPUUsage, labels)
	qm.metricsCollector.SetGauge("queue_worker_memory_usage", float64(worker.MemoryUsage), labels)
	qm.metricsCollector.SetGauge("queue_worker_utilization", worker.Performance.UtilizationRate, labels)
}

func (qm *QueueMonitor) calculateThroughput() float64 {
	// This would calculate actual throughput based on recent job completions
	// For now, return a simple calculation
	return float64(qm.stats.CompletedJobs) / time.Since(time.Now().Add(-time.Minute)).Seconds()
}

func (qm *QueueMonitor) extractErrorCode(err error) string {
	// Extract error codes from different error types
	errStr := err.Error()

	// Common error patterns
	if strings.Contains(errStr, "timeout") {
		return "TIMEOUT"
	}
	if strings.Contains(errStr, "connection") {
		return "CONNECTION"
	}
	if strings.Contains(errStr, "memory") {
		return "MEMORY"
	}
	if strings.Contains(errStr, "permission") {
		return "PERMISSION"
	}
	if strings.Contains(errStr, "validation") {
		return "VALIDATION"
	}
	if strings.Contains(errStr, "not found") {
		return "NOT_FOUND"
	}

	return "UNKNOWN"
}

// Public methods
func (qm *QueueMonitor) GetStats() QueueStats {
	qm.mutex.RLock()
	defer qm.mutex.RUnlock()
	return qm.stats
}

func (qm *QueueMonitor) GetJobStats() (JobStats, error) {
	if qm.jobCollector == nil {
		return JobStats{}, fmt.Errorf("job collector not initialized")
	}
	return qm.jobCollector.GetJobStats(), nil
}

func (qm *QueueMonitor) GetWorkerStats() (WorkerStats, error) {
	if qm.workerTracker == nil {
		return WorkerStats{}, fmt.Errorf("worker tracker not initialized")
	}
	return qm.workerTracker.GetWorkerStats(), nil
}

func (qm *QueueMonitor) GetSlowJobs(limit int) ([]JobMetric, error) {
	if qm.jobCollector == nil {
		return nil, fmt.Errorf("job collector not initialized")
	}
	return qm.jobCollector.GetSlowJobs(qm.config.SlowJobThreshold, limit)
}

func (qm *QueueMonitor) GetFailedJobs(limit int) ([]JobMetric, error) {
	if qm.jobCollector == nil {
		return nil, fmt.Errorf("job collector not initialized")
	}
	return qm.jobCollector.GetFailedJobs(limit)
}

func (qm *QueueMonitor) GetActiveWorkers() ([]WorkerMetric, error) {
	if qm.workerTracker == nil {
		return nil, fmt.Errorf("worker tracker not initialized")
	}
	return qm.workerTracker.GetActiveWorkers()
}

func (qm *QueueMonitor) CheckQueueHealth(ctx context.Context, queue string) (QueueHealth, error) {
	if qm.healthChecker == nil {
		return QueueHealth{}, fmt.Errorf("health checker not initialized")
	}
	return qm.healthChecker.CheckQueueHealth(ctx, queue)
}

func (qm *QueueMonitor) CheckOverallHealth(ctx context.Context) (OverallQueueHealth, error) {
	if qm.healthChecker == nil {
		return OverallQueueHealth{}, fmt.Errorf("health checker not initialized")
	}
	return qm.healthChecker.CheckOverallHealth(ctx)
}

func (qm *QueueMonitor) AnalyzeQueueDepth(queue string, duration time.Duration) (QueueDepthAnalysis, error) {
	if qm.queueAnalyzer == nil {
		return QueueDepthAnalysis{}, fmt.Errorf("queue analyzer not initialized")
	}
	return qm.queueAnalyzer.AnalyzeQueueDepth(queue, duration)
}

func (qm *QueueMonitor) AnalyzeJobThroughput(duration time.Duration) (JobThroughputAnalysis, error) {
	if qm.queueAnalyzer == nil {
		return JobThroughputAnalysis{}, fmt.Errorf("queue analyzer not initialized")
	}
	return qm.queueAnalyzer.AnalyzeJobThroughput(duration)
}

func (qm *QueueMonitor) GetOptimizationRecommendations() ([]QueueOptimizationRecommendation, error) {
	if qm.queueAnalyzer == nil {
		return nil, fmt.Errorf("queue analyzer not initialized")
	}
	return qm.queueAnalyzer.GetOptimizationRecommendations()
}

// Close shuts down the queue monitor
func (qm *QueueMonitor) Close() error {
	// Cleanup resources
	return nil
}
