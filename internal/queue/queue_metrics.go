package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DataDog/datadog-go/v5/statsd"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Note: MetricsCollector interface is defined in job_middleware.go
// This file contains specific metrics implementations

// QueueMetrics represents queue metrics
type QueueMetrics struct {
	// Job counters
	JobsQueued    int64 `json:"jobs_queued"`
	JobsProcessed int64 `json:"jobs_processed"`
	JobsFailed    int64 `json:"jobs_failed"`
	JobsRetried   int64 `json:"jobs_retried"`

	// Queue state
	QueueSize     int64 `json:"queue_size"`
	ActiveWorkers int64 `json:"active_workers"`
	FailedJobs    int64 `json:"failed_jobs"`

	// Performance metrics
	AverageJobDuration  time.Duration `json:"average_job_duration"`
	AverageWaitTime     time.Duration `json:"average_wait_time"`
	ThroughputPerSecond float64       `json:"throughput_per_second"`

	// Error rates
	ErrorRate   float64 `json:"error_rate"`
	SuccessRate float64 `json:"success_rate"`

	// Timestamps
	LastUpdated time.Time `json:"last_updated"`

	// Histograms
	JobDurationHistogram map[string]int64 `json:"job_duration_histogram"`
	WaitTimeHistogram    map[string]int64 `json:"wait_time_histogram"`

	// Custom metrics
	// Map of category -> key -> count
	// Example: "job.custom_event" -> "payment_processed" -> 42
	CustomCounters map[string]map[string]int64 `json:"custom_counters,omitempty"`
}

// PrometheusMetricsCollector implements MetricsCollector for Prometheus
type PrometheusMetricsCollector struct {
	// Job counters
	jobsQueued    *prometheus.CounterVec
	jobsProcessed *prometheus.CounterVec
	jobsFailed    *prometheus.CounterVec
	jobsRetried   *prometheus.CounterVec

	// Duration histograms
	jobDuration *prometheus.HistogramVec
	waitTime    *prometheus.HistogramVec

	// Gauges
	queueSize     *prometheus.GaugeVec
	activeWorkers *prometheus.GaugeVec
	failedJobs    *prometheus.GaugeVec

	// Throughput
	throughput *prometheus.GaugeVec

	// Errors
	errors *prometheus.CounterVec

	// Custom metrics
	customMetrics *prometheus.GaugeVec
}

// NewPrometheusMetricsCollector creates a new Prometheus metrics collector
func NewPrometheusMetricsCollector() *PrometheusMetricsCollector {
	return &PrometheusMetricsCollector{
		jobsQueued: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_jobs_queued_total",
				Help: "Total number of jobs queued",
			},
			[]string{"queue", "job_type"},
		),
		jobsProcessed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_jobs_processed_total",
				Help: "Total number of jobs processed",
			},
			[]string{"queue", "job_type"},
		),
		jobsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_jobs_failed_total",
				Help: "Total number of jobs failed",
			},
			[]string{"queue", "job_type"},
		),
		jobsRetried: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_jobs_retried_total",
				Help: "Total number of jobs retried",
			},
			[]string{"queue", "job_type"},
		),
		jobDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "queue_job_duration_seconds",
				Help:    "Job processing duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"queue", "job_type"},
		),
		waitTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "queue_job_wait_time_seconds",
				Help:    "Job wait time in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"queue", "job_type"},
		),
		queueSize: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_size",
				Help: "Current queue size",
			},
			[]string{"queue"},
		),
		activeWorkers: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_active_workers",
				Help: "Number of active workers",
			},
			[]string{"queue"},
		),
		failedJobs: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_failed_jobs",
				Help: "Number of failed jobs",
			},
			[]string{"queue"},
		),
		throughput: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_throughput_jobs_per_second",
				Help: "Queue throughput in jobs per second",
			},
			[]string{"queue"},
		),
		errors: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_errors_total",
				Help: "Total number of queue errors",
			},
			[]string{"queue", "error_type"},
		),
		customMetrics: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_custom_metric",
				Help: "Custom queue metrics",
			},
			[]string{"metric_name", "queue", "job_type"},
		),
	}
}

func (p *PrometheusMetricsCollector) IncrementJobsQueued(queueName, jobType string) {
	p.jobsQueued.WithLabelValues(queueName, jobType).Inc()
}

func (p *PrometheusMetricsCollector) IncrementJobsProcessed(queueName, jobType string) {
	p.jobsProcessed.WithLabelValues(queueName, jobType).Inc()
}

func (p *PrometheusMetricsCollector) IncrementJobsFailed(queueName, jobType string) {
	p.jobsFailed.WithLabelValues(queueName, jobType).Inc()
}

func (p *PrometheusMetricsCollector) IncrementJobsRetried(queueName, jobType string) {
	p.jobsRetried.WithLabelValues(queueName, jobType).Inc()
}

func (p *PrometheusMetricsCollector) RecordJobDuration(queueName, jobType string, duration time.Duration) {
	p.jobDuration.WithLabelValues(queueName, jobType).Observe(duration.Seconds())
}

func (p *PrometheusMetricsCollector) RecordJobWaitTime(queueName, jobType string, duration time.Duration) {
	p.waitTime.WithLabelValues(queueName, jobType).Observe(duration.Seconds())
}

func (p *PrometheusMetricsCollector) RecordQueueProcessingTime(queueName string, duration time.Duration) {
	// This could be implemented as a separate histogram if needed
}

func (p *PrometheusMetricsCollector) SetQueueSize(queueName string, size int64) {
	p.queueSize.WithLabelValues(queueName).Set(float64(size))
}

func (p *PrometheusMetricsCollector) SetActiveWorkers(queueName string, count int64) {
	p.activeWorkers.WithLabelValues(queueName).Set(float64(count))
}

func (p *PrometheusMetricsCollector) SetFailedJobs(queueName string, count int64) {
	p.failedJobs.WithLabelValues(queueName).Set(float64(count))
}

func (p *PrometheusMetricsCollector) RecordThroughput(queueName string, jobsPerSecond float64) {
	p.throughput.WithLabelValues(queueName).Set(jobsPerSecond)
}

func (p *PrometheusMetricsCollector) IncrementErrors(queueName, errorType string) {
	p.errors.WithLabelValues(queueName, errorType).Inc()
}

func (p *PrometheusMetricsCollector) RecordCustomMetric(name string, value float64, labels map[string]string) {
	queue := labels["queue"]
	jobType := labels["job_type"]
	p.customMetrics.WithLabelValues(name, queue, jobType).Set(value)
}

// StatsDMetricsCollector implements MetricsCollector for StatsD
type StatsDMetricsCollector struct {
	client *statsd.Client
	prefix string
}

// NewStatsDMetricsCollector creates a new StatsD metrics collector
func NewStatsDMetricsCollector(address, prefix string) (*StatsDMetricsCollector, error) {
	client, err := statsd.New(address)
	if err != nil {
		return nil, fmt.Errorf("failed to create StatsD client: %w", err)
	}

	return &StatsDMetricsCollector{
		client: client,
		prefix: prefix,
	}, nil
}

func (s *StatsDMetricsCollector) IncrementJobsQueued(queueName, jobType string) {
	s.client.Incr(s.metricName("jobs.queued"), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) IncrementJobsProcessed(queueName, jobType string) {
	s.client.Incr(s.metricName("jobs.processed"), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) IncrementJobsFailed(queueName, jobType string) {
	s.client.Incr(s.metricName("jobs.failed"), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) IncrementJobsRetried(queueName, jobType string) {
	s.client.Incr(s.metricName("jobs.retried"), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) RecordJobDuration(queueName, jobType string, duration time.Duration) {
	s.client.Histogram(s.metricName("job.duration"), duration.Seconds(), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) RecordJobWaitTime(queueName, jobType string, duration time.Duration) {
	s.client.Histogram(s.metricName("job.wait_time"), duration.Seconds(), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("job_type:%s", jobType),
	}, 1)
}

func (s *StatsDMetricsCollector) RecordQueueProcessingTime(queueName string, duration time.Duration) {
	s.client.Histogram(s.metricName("queue.processing_time"), duration.Seconds(), []string{
		fmt.Sprintf("queue:%s", queueName),
	}, 1)
}

func (s *StatsDMetricsCollector) SetQueueSize(queueName string, size int64) {
	s.client.Gauge(s.metricName("queue.size"), float64(size), []string{
		fmt.Sprintf("queue:%s", queueName),
	}, 1)
}

func (s *StatsDMetricsCollector) SetActiveWorkers(queueName string, count int64) {
	s.client.Gauge(s.metricName("queue.active_workers"), float64(count), []string{
		fmt.Sprintf("queue:%s", queueName),
	}, 1)
}

func (s *StatsDMetricsCollector) SetFailedJobs(queueName string, count int64) {
	s.client.Gauge(s.metricName("queue.failed_jobs"), float64(count), []string{
		fmt.Sprintf("queue:%s", queueName),
	}, 1)
}

func (s *StatsDMetricsCollector) RecordThroughput(queueName string, jobsPerSecond float64) {
	s.client.Gauge(s.metricName("queue.throughput"), jobsPerSecond, []string{
		fmt.Sprintf("queue:%s", queueName),
	}, 1)
}

func (s *StatsDMetricsCollector) IncrementErrors(queueName, errorType string) {
	s.client.Incr(s.metricName("errors"), []string{
		fmt.Sprintf("queue:%s", queueName),
		fmt.Sprintf("error_type:%s", errorType),
	}, 1)
}

func (s *StatsDMetricsCollector) RecordCustomMetric(name string, value float64, labels map[string]string) {
	var tags []string
	for k, v := range labels {
		tags = append(tags, fmt.Sprintf("%s:%s", k, v))
	}
	s.client.Gauge(s.metricName(name), value, tags, 1)
}

func (s *StatsDMetricsCollector) metricName(name string) string {
	if s.prefix != "" {
		return fmt.Sprintf("%s.%s", s.prefix, name)
	}
	return name
}

func (s *StatsDMetricsCollector) Close() error {
	return s.client.Close()
}

// MultiMetricsCollector combines multiple metrics collectors
type MultiMetricsCollector struct {
	collectors []MetricsCollector
}

// NewMultiMetricsCollector creates a new multi-metrics collector
func NewMultiMetricsCollector(collectors ...MetricsCollector) *MultiMetricsCollector {
	return &MultiMetricsCollector{
		collectors: collectors,
	}
}

func (m *MultiMetricsCollector) IncrementJobsQueued(queueName, jobType string) {
	for _, collector := range m.collectors {
		collector.IncrementJobsQueued(queueName, jobType)
	}
}

func (m *MultiMetricsCollector) IncrementJobsProcessed(queueName, jobType string) {
	for _, collector := range m.collectors {
		collector.IncrementJobsProcessed(queueName, jobType)
	}
}

func (m *MultiMetricsCollector) IncrementJobsFailed(queueName, jobType string) {
	for _, collector := range m.collectors {
		collector.IncrementJobsFailed(queueName, jobType)
	}
}

func (m *MultiMetricsCollector) IncrementJobsRetried(queueName, jobType string) {
	for _, collector := range m.collectors {
		collector.IncrementJobsRetried(queueName, jobType)
	}
}

func (m *MultiMetricsCollector) RecordJobDuration(queueName, jobType string, duration time.Duration) {
	for _, collector := range m.collectors {
		collector.RecordJobDuration(queueName, jobType, duration)
	}
}

func (m *MultiMetricsCollector) RecordJobWaitTime(queueName, jobType string, duration time.Duration) {
	for _, collector := range m.collectors {
		collector.RecordJobWaitTime(queueName, jobType, duration)
	}
}

func (m *MultiMetricsCollector) RecordQueueProcessingTime(queueName string, duration time.Duration) {
	for _, collector := range m.collectors {
		collector.RecordQueueProcessingTime(queueName, duration)
	}
}

func (m *MultiMetricsCollector) SetQueueSize(queueName string, size int64) {
	for _, collector := range m.collectors {
		collector.SetQueueSize(queueName, size)
	}
}

func (m *MultiMetricsCollector) SetActiveWorkers(queueName string, count int64) {
	for _, collector := range m.collectors {
		collector.SetActiveWorkers(queueName, count)
	}
}

func (m *MultiMetricsCollector) SetFailedJobs(queueName string, count int64) {
	for _, collector := range m.collectors {
		collector.SetFailedJobs(queueName, count)
	}
}

func (m *MultiMetricsCollector) RecordThroughput(queueName string, jobsPerSecond float64) {
	for _, collector := range m.collectors {
		collector.RecordThroughput(queueName, jobsPerSecond)
	}
}

func (m *MultiMetricsCollector) IncrementErrors(queueName, errorType string) {
	for _, collector := range m.collectors {
		collector.IncrementErrors(queueName, errorType)
	}
}

func (m *MultiMetricsCollector) RecordCustomMetric(name string, value float64, labels map[string]string) {
	for _, collector := range m.collectors {
		collector.RecordCustomMetric(name, value, labels)
	}
}

// InMemoryMetricsCollector stores metrics in memory for testing/development
type InMemoryMetricsCollector struct {
	metrics map[string]*QueueMetrics
	mutex   sync.RWMutex
}

// NewInMemoryMetricsCollector creates a new in-memory metrics collector
func NewInMemoryMetricsCollector() *InMemoryMetricsCollector {
	return &InMemoryMetricsCollector{
		metrics: make(map[string]*QueueMetrics),
	}
}

func (i *InMemoryMetricsCollector) getOrCreateMetrics(queueName string) *QueueMetrics {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	if metrics, exists := i.metrics[queueName]; exists {
		return metrics
	}

	metrics := &QueueMetrics{
		JobDurationHistogram: make(map[string]int64),
		WaitTimeHistogram:    make(map[string]int64),
		LastUpdated:          time.Now(),
	}

	i.metrics[queueName] = metrics
	return metrics
}

func (i *InMemoryMetricsCollector) IncrementJobsQueued(queueName, jobType string) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.JobsQueued++
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) IncrementJobsProcessed(queueName, jobType string) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.JobsProcessed++
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) IncrementJobsFailed(queueName, jobType string) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.JobsFailed++
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) IncrementJobsRetried(queueName, jobType string) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.JobsRetried++
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) RecordJobDuration(queueName, jobType string, duration time.Duration) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()

	// Update average duration (simplified calculation)
	if metrics.AverageJobDuration == 0 {
		metrics.AverageJobDuration = duration
	} else {
		metrics.AverageJobDuration = (metrics.AverageJobDuration + duration) / 2
	}

	// Update histogram
	bucket := i.getDurationBucket(duration)
	metrics.JobDurationHistogram[bucket]++
	metrics.LastUpdated = time.Now()

	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) RecordJobWaitTime(queueName, jobType string, duration time.Duration) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()

	// Update average wait time
	if metrics.AverageWaitTime == 0 {
		metrics.AverageWaitTime = duration
	} else {
		metrics.AverageWaitTime = (metrics.AverageWaitTime + duration) / 2
	}

	// Update histogram
	bucket := i.getDurationBucket(duration)
	metrics.WaitTimeHistogram[bucket]++
	metrics.LastUpdated = time.Now()

	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) RecordQueueProcessingTime(queueName string, duration time.Duration) {
	// Implementation depends on specific requirements
}

func (i *InMemoryMetricsCollector) SetQueueSize(queueName string, size int64) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.QueueSize = size
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) SetActiveWorkers(queueName string, count int64) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.ActiveWorkers = count
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) SetFailedJobs(queueName string, count int64) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.FailedJobs = count
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) RecordThroughput(queueName string, jobsPerSecond float64) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()
	metrics.ThroughputPerSecond = jobsPerSecond
	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) IncrementErrors(queueName, errorType string) {
	metrics := i.getOrCreateMetrics(queueName)
	i.mutex.Lock()

	// Update error rate (simplified calculation)
	totalJobs := metrics.JobsProcessed + metrics.JobsFailed
	if totalJobs > 0 {
		metrics.ErrorRate = float64(metrics.JobsFailed) / float64(totalJobs)
		metrics.SuccessRate = 1.0 - metrics.ErrorRate
	}

	metrics.LastUpdated = time.Now()
	i.mutex.Unlock()
}

func (i *InMemoryMetricsCollector) RecordCustomMetric(name string, value float64, labels map[string]string) {
	// Custom metrics could be stored in a separate map if needed
}

// IncrementCounter increments a counter metric
func (i *InMemoryMetricsCollector) IncrementCounter(name string, tags map[string]string) {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// First, handle the standard metrics
	if len(tags) > 0 {
		if queueName, exists := tags["queue"]; exists {
			jobType := tags["job_type"]

			// Get or create metrics for this queue
			metrics := i.getOrCreateMetrics(queueName)

			// Handle standard metrics
			switch name {
			case "job.started":
				metrics.JobsQueued++
				return
			case "job.completed":
				metrics.JobsProcessed++
				return
			case "job.failed":
				metrics.JobsFailed++
				return
			}

			// For custom counters, store them in a dedicated map
			if metrics.CustomCounters == nil {
				metrics.CustomCounters = make(map[string]map[string]int64)
			}

			// Create category map if it doesn't exist
			category := name
			if _, exists := metrics.CustomCounters[category]; !exists {
				metrics.CustomCounters[category] = make(map[string]int64)
			}

			// Create a key from the tags
			var key string
			if jobType != "" {
				key = jobType
			} else {
				// Create a key from all tags
				keys := make([]string, 0, len(tags))
				for k := range tags {
					if k != "queue" { // Skip queue as it's already used for metrics lookup
						keys = append(keys, k)
					}
				}
				sort.Strings(keys) // Sort for consistent key generation

				var keyParts []string
				for _, k := range keys {
					keyParts = append(keyParts, fmt.Sprintf("%s=%s", k, tags[k]))
				}
				key = strings.Join(keyParts, ",")

				if key == "" {
					key = "default" // Fallback if no tags
				}
			}

			// Increment the counter
			metrics.CustomCounters[category][key]++

			// Update last updated timestamp
			metrics.LastUpdated = time.Now()
		}
	}
}

// RecordDuration records a duration metric
func (i *InMemoryMetricsCollector) RecordDuration(name string, duration time.Duration, tags map[string]string) {
	// For simplicity, we'll just record the duration for the appropriate metric
	if len(tags) > 0 {
		if queueName, exists := tags["queue"]; exists {
			jobType := tags["job_type"]
			switch name {
			case "job.duration":
				i.RecordJobDuration(queueName, jobType, duration)
			case "job_events.duration":
				i.RecordJobDuration(queueName, jobType, duration)
			case "job_events.timeout_duration":
				i.RecordJobDuration(queueName, jobType, duration)
			case "batch_events.duration":
				i.RecordJobDuration(queueName, jobType, duration)
			}
		}
	}
}

// RecordGauge records a gauge metric
func (i *InMemoryMetricsCollector) RecordGauge(name string, value float64, tags map[string]string) {
	// For simplicity, we'll just record the gauge for the appropriate metric
	if len(tags) > 0 {
		if queueName, exists := tags["queue"]; exists {
			switch name {
			case "job_events.retry_attempts":
				// Could store retry attempts in a separate field if needed
				_ = queueName // Use the variable to avoid unused warning
			case "batch_events.total_jobs":
				// Could store batch metrics in a separate field if needed
				_ = queueName
			case "batch_events.processed_jobs":
				// Could store batch metrics in a separate field if needed
				_ = queueName
			case "batch_events.failed_jobs":
				// Could store batch metrics in a separate field if needed
				_ = queueName
			}
		}
	}
}

func (i *InMemoryMetricsCollector) GetMetrics(queueName string) *QueueMetrics {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	if metrics, exists := i.metrics[queueName]; exists {
		// Return a copy to avoid race conditions
		metricsCopy := *metrics
		return &metricsCopy
	}

	return nil
}

func (i *InMemoryMetricsCollector) GetAllMetrics() map[string]*QueueMetrics {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	result := make(map[string]*QueueMetrics)
	for queueName, metrics := range i.metrics {
		metricsCopy := *metrics
		result[queueName] = &metricsCopy
	}

	return result
}

func (i *InMemoryMetricsCollector) getDurationBucket(duration time.Duration) string {
	// Simple bucketing strategy
	if duration < 100*time.Millisecond {
		return "0-100ms"
	} else if duration < 500*time.Millisecond {
		return "100-500ms"
	} else if duration < time.Second {
		return "500ms-1s"
	} else if duration < 5*time.Second {
		return "1-5s"
	} else if duration < 10*time.Second {
		return "5-10s"
	} else {
		return "10s+"
	}
}

// MetricsAggregator aggregates metrics from multiple sources
type MetricsAggregator struct {
	collectors map[string]MetricsCollector
	mutex      sync.RWMutex
}

// NewMetricsAggregator creates a new metrics aggregator
func NewMetricsAggregator() *MetricsAggregator {
	return &MetricsAggregator{
		collectors: make(map[string]MetricsCollector),
	}
}

// RegisterCollector registers a metrics collector
func (a *MetricsAggregator) RegisterCollector(name string, collector MetricsCollector) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.collectors[name] = collector
}

// GetCollector gets a metrics collector by name
func (a *MetricsAggregator) GetCollector(name string) MetricsCollector {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	return a.collectors[name]
}

// GetAllCollectors returns all registered collectors
func (a *MetricsAggregator) GetAllCollectors() map[string]MetricsCollector {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	result := make(map[string]MetricsCollector)
	for name, collector := range a.collectors {
		result[name] = collector
	}

	return result
}

// MetricsExporter exports metrics to various formats
type MetricsExporter struct {
	collector MetricsCollector
}

// NewMetricsExporter creates a new metrics exporter
func NewMetricsExporter(collector MetricsCollector) *MetricsExporter {
	return &MetricsExporter{
		collector: collector,
	}
}

// ExportJSON exports metrics in JSON format
func (e *MetricsExporter) ExportJSON(queueName string) ([]byte, error) {
	if inMemoryCollector, ok := e.collector.(*InMemoryMetricsCollector); ok {
		metrics := inMemoryCollector.GetMetrics(queueName)
		if metrics == nil {
			return nil, fmt.Errorf("no metrics found for queue: %s", queueName)
		}

		return json.Marshal(metrics)
	}

	return nil, fmt.Errorf("JSON export not supported for this collector type")
}

// ExportCSV exports metrics in CSV format
func (e *MetricsExporter) ExportCSV(queueName string) (string, error) {
	if inMemoryCollector, ok := e.collector.(*InMemoryMetricsCollector); ok {
		metrics := inMemoryCollector.GetMetrics(queueName)
		if metrics == nil {
			return "", fmt.Errorf("no metrics found for queue: %s", queueName)
		}

		csv := "metric,value\n"
		csv += fmt.Sprintf("jobs_queued,%d\n", metrics.JobsQueued)
		csv += fmt.Sprintf("jobs_processed,%d\n", metrics.JobsProcessed)
		csv += fmt.Sprintf("jobs_failed,%d\n", metrics.JobsFailed)
		csv += fmt.Sprintf("jobs_retried,%d\n", metrics.JobsRetried)
		csv += fmt.Sprintf("queue_size,%d\n", metrics.QueueSize)
		csv += fmt.Sprintf("active_workers,%d\n", metrics.ActiveWorkers)
		csv += fmt.Sprintf("failed_jobs,%d\n", metrics.FailedJobs)
		csv += fmt.Sprintf("average_job_duration,%d\n", metrics.AverageJobDuration.Milliseconds())
		csv += fmt.Sprintf("average_wait_time,%d\n", metrics.AverageWaitTime.Milliseconds())
		csv += fmt.Sprintf("throughput_per_second,%f\n", metrics.ThroughputPerSecond)
		csv += fmt.Sprintf("error_rate,%f\n", metrics.ErrorRate)
		csv += fmt.Sprintf("success_rate,%f\n", metrics.SuccessRate)

		return csv, nil
	}

	return "", fmt.Errorf("CSV export not supported for this collector type")
}

// MetricsMonitor monitors metrics and triggers alerts
type MetricsMonitor struct {
	collector  MetricsCollector
	thresholds map[string]MetricThreshold
	alerts     chan MetricAlert
	ctx        context.Context
	cancel     context.CancelFunc
}

// MetricThreshold defines thresholds for metric alerts
type MetricThreshold struct {
	MetricName string        `json:"metric_name"`
	Operator   string        `json:"operator"` // "gt", "lt", "eq"
	Value      float64       `json:"value"`
	Duration   time.Duration `json:"duration"`
}

// MetricAlert represents a metric alert
type MetricAlert struct {
	QueueName    string                 `json:"queue_name"`
	MetricName   string                 `json:"metric_name"`
	CurrentValue float64                `json:"current_value"`
	Threshold    float64                `json:"threshold"`
	Timestamp    time.Time              `json:"timestamp"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// NewMetricsMonitor creates a new metrics monitor
func NewMetricsMonitor(collector MetricsCollector) *MetricsMonitor {
	ctx, cancel := context.WithCancel(context.Background())

	return &MetricsMonitor{
		collector:  collector,
		thresholds: make(map[string]MetricThreshold),
		alerts:     make(chan MetricAlert, 100),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// SetThreshold sets a metric threshold
func (m *MetricsMonitor) SetThreshold(name string, threshold MetricThreshold) {
	m.thresholds[name] = threshold
}

// GetAlerts returns the alerts channel
func (m *MetricsMonitor) GetAlerts() <-chan MetricAlert {
	return m.alerts
}

// Start starts the metrics monitor
func (m *MetricsMonitor) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.checkThresholds()
		}
	}
}

// Stop stops the metrics monitor
func (m *MetricsMonitor) Stop() {
	m.cancel()
	close(m.alerts)
}

func (m *MetricsMonitor) checkThresholds() {
	// Implementation would check actual metrics against thresholds
	// For now, this is a placeholder
}

// MetricsReporter generates periodic reports
type MetricsReporter struct {
	collector MetricsCollector
	interval  time.Duration
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewMetricsReporter creates a new metrics reporter
func NewMetricsReporter(collector MetricsCollector, interval time.Duration) *MetricsReporter {
	ctx, cancel := context.WithCancel(context.Background())

	return &MetricsReporter{
		collector: collector,
		interval:  interval,
		ctx:       ctx,
		cancel:    cancel,
	}
}

// Start starts the metrics reporter
func (r *MetricsReporter) Start() {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			r.generateReport()
		}
	}
}

// Stop stops the metrics reporter
func (r *MetricsReporter) Stop() {
	r.cancel()
}

func (r *MetricsReporter) generateReport() {
	// Implementation would generate and send reports
	// For now, this is a placeholder
}
