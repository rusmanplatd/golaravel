package observability

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// MetricsCollector defines the interface for collecting metrics
type MetricsCollector interface {
	// Counter operations
	IncrementCounter(name string, value float64, labels map[string]string)

	// Gauge operations
	SetGauge(name string, value float64, labels map[string]string)

	// Histogram operations
	RecordHistogram(name string, value float64, labels map[string]string)

	// Timer operations
	RecordTimer(name string, duration time.Duration, labels map[string]string)

	// Custom metrics
	RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string)

	// Health and status
	GetStats() map[string]interface{}
	Close() error
}

// MetricType represents the type of metric
type MetricType int

const (
	MetricTypeCounter MetricType = iota
	MetricTypeGauge
	MetricTypeHistogram
	MetricTypeTimer
)

// MetricsConfig represents metrics configuration
type MetricsConfig struct {
	Enabled    bool              `json:"enabled" yaml:"enabled"`
	Collectors []string          `json:"collectors" yaml:"collectors"`
	Prefix     string            `json:"prefix" yaml:"prefix"`
	Prometheus PrometheusConfig  `json:"prometheus" yaml:"prometheus"`
	StatsD     StatsDConfig      `json:"statsd" yaml:"statsd"`
	InMemory   InMemoryConfig    `json:"in_memory" yaml:"in_memory"`
	Sampling   SamplingConfig    `json:"sampling" yaml:"sampling"`
	Batching   BatchingConfig    `json:"batching" yaml:"batching"`
	Labels     map[string]string `json:"labels" yaml:"labels"`
}

// PrometheusConfig represents Prometheus configuration
type PrometheusConfig struct {
	Enabled   bool   `json:"enabled" yaml:"enabled"`
	Namespace string `json:"namespace" yaml:"namespace"`
	Subsystem string `json:"subsystem" yaml:"subsystem"`
	Registry  string `json:"registry" yaml:"registry"`
}

// StatsDConfig represents StatsD configuration
type StatsDConfig struct {
	Enabled   bool          `json:"enabled" yaml:"enabled"`
	Address   string        `json:"address" yaml:"address"`
	Network   string        `json:"network" yaml:"network"`
	Prefix    string        `json:"prefix" yaml:"prefix"`
	Timeout   time.Duration `json:"timeout" yaml:"timeout"`
	BatchSize int           `json:"batch_size" yaml:"batch_size"`
}

// InMemoryConfig represents in-memory metrics configuration
type InMemoryConfig struct {
	Enabled       bool          `json:"enabled" yaml:"enabled"`
	MaxMetrics    int           `json:"max_metrics" yaml:"max_metrics"`
	RetentionTime time.Duration `json:"retention_time" yaml:"retention_time"`
}

// SamplingConfig represents sampling configuration
type SamplingConfig struct {
	Enabled bool    `json:"enabled" yaml:"enabled"`
	Rate    float64 `json:"rate" yaml:"rate"`
}

// BatchingConfig represents batching configuration
type BatchingConfig struct {
	Enabled bool          `json:"enabled" yaml:"enabled"`
	Size    int           `json:"size" yaml:"size"`
	Timeout time.Duration `json:"timeout" yaml:"timeout"`
	Workers int           `json:"workers" yaml:"workers"`
}

// PrometheusMetricsCollector implements MetricsCollector for Prometheus
type PrometheusMetricsCollector struct {
	config    PrometheusConfig
	namespace string
	subsystem string
	registry  *prometheus.Registry

	// Metric maps
	counters   map[string]*prometheus.CounterVec
	gauges     map[string]*prometheus.GaugeVec
	histograms map[string]*prometheus.HistogramVec

	mutex sync.RWMutex
}

// NewPrometheusMetricsCollector creates a new Prometheus metrics collector
func NewPrometheusMetricsCollector(config PrometheusConfig) *PrometheusMetricsCollector {
	registry := prometheus.NewRegistry()
	if config.Registry == "default" {
		registry = prometheus.DefaultRegisterer.(*prometheus.Registry)
	}

	return &PrometheusMetricsCollector{
		config:     config,
		namespace:  config.Namespace,
		subsystem:  config.Subsystem,
		registry:   registry,
		counters:   make(map[string]*prometheus.CounterVec),
		gauges:     make(map[string]*prometheus.GaugeVec),
		histograms: make(map[string]*prometheus.HistogramVec),
	}
}

// IncrementCounter increments a counter metric
func (p *PrometheusMetricsCollector) IncrementCounter(name string, value float64, labels map[string]string) {
	counter := p.getOrCreateCounter(name, labels)
	labelValues := p.extractLabelValues(labels)
	counter.WithLabelValues(labelValues...).Add(value)
}

// SetGauge sets a gauge metric
func (p *PrometheusMetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	gauge := p.getOrCreateGauge(name, labels)
	labelValues := p.extractLabelValues(labels)
	gauge.WithLabelValues(labelValues...).Set(value)
}

// RecordHistogram records a histogram metric
func (p *PrometheusMetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
	histogram := p.getOrCreateHistogram(name, labels)
	labelValues := p.extractLabelValues(labels)
	histogram.WithLabelValues(labelValues...).Observe(value)
}

// RecordTimer records a timer metric
func (p *PrometheusMetricsCollector) RecordTimer(name string, duration time.Duration, labels map[string]string) {
	p.RecordHistogram(name+"_duration_seconds", duration.Seconds(), labels)
}

// RecordCustomMetric records a custom metric
func (p *PrometheusMetricsCollector) RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string) {
	switch metricType {
	case MetricTypeCounter:
		p.IncrementCounter(name, value, labels)
	case MetricTypeGauge:
		p.SetGauge(name, value, labels)
	case MetricTypeHistogram:
		p.RecordHistogram(name, value, labels)
	case MetricTypeTimer:
		p.RecordTimer(name, time.Duration(value)*time.Second, labels)
	}
}

// getOrCreateCounter gets or creates a counter metric
func (p *PrometheusMetricsCollector) getOrCreateCounter(name string, labels map[string]string) *prometheus.CounterVec {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if counter, exists := p.counters[name]; exists {
		return counter
	}

	labelNames := p.extractLabelNames(labels)
	counter := promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: p.namespace,
			Subsystem: p.subsystem,
			Name:      name,
			Help:      fmt.Sprintf("Counter metric for %s", name),
		},
		labelNames,
	)

	p.counters[name] = counter
	return counter
}

// getOrCreateGauge gets or creates a gauge metric
func (p *PrometheusMetricsCollector) getOrCreateGauge(name string, labels map[string]string) *prometheus.GaugeVec {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if gauge, exists := p.gauges[name]; exists {
		return gauge
	}

	labelNames := p.extractLabelNames(labels)
	gauge := promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: p.namespace,
			Subsystem: p.subsystem,
			Name:      name,
			Help:      fmt.Sprintf("Gauge metric for %s", name),
		},
		labelNames,
	)

	p.gauges[name] = gauge
	return gauge
}

// getOrCreateHistogram gets or creates a histogram metric
func (p *PrometheusMetricsCollector) getOrCreateHistogram(name string, labels map[string]string) *prometheus.HistogramVec {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if histogram, exists := p.histograms[name]; exists {
		return histogram
	}

	labelNames := p.extractLabelNames(labels)
	histogram := promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: p.namespace,
			Subsystem: p.subsystem,
			Name:      name,
			Help:      fmt.Sprintf("Histogram metric for %s", name),
			Buckets:   prometheus.DefBuckets,
		},
		labelNames,
	)

	p.histograms[name] = histogram
	return histogram
}

// extractLabelNames extracts label names from labels map
func (p *PrometheusMetricsCollector) extractLabelNames(labels map[string]string) []string {
	names := make([]string, 0, len(labels))
	for name := range labels {
		names = append(names, name)
	}
	return names
}

// extractLabelValues extracts label values from labels map
func (p *PrometheusMetricsCollector) extractLabelValues(labels map[string]string) []string {
	values := make([]string, 0, len(labels))
	for _, value := range labels {
		values = append(values, value)
	}
	return values
}

// GetStats returns collector statistics
func (p *PrometheusMetricsCollector) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return map[string]interface{}{
		"type":       "prometheus",
		"namespace":  p.namespace,
		"subsystem":  p.subsystem,
		"counters":   len(p.counters),
		"gauges":     len(p.gauges),
		"histograms": len(p.histograms),
	}
}

// Close closes the collector
func (p *PrometheusMetricsCollector) Close() error {
	return nil
}

// StatsDMetricsCollector implements MetricsCollector for StatsD
type StatsDMetricsCollector struct {
	config     StatsDConfig
	conn       net.Conn
	prefix     string
	batchQueue chan string
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

// NewStatsDMetricsCollector creates a new StatsD metrics collector
func NewStatsDMetricsCollector(config StatsDConfig) (*StatsDMetricsCollector, error) {
	conn, err := net.DialTimeout(config.Network, config.Address, config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to StatsD: %w", err)
	}

	collector := &StatsDMetricsCollector{
		config:     config,
		conn:       conn,
		prefix:     config.Prefix,
		batchQueue: make(chan string, config.BatchSize*2),
		stopChan:   make(chan struct{}),
	}

	// Start batch processor
	collector.wg.Add(1)
	go collector.processBatch()

	return collector, nil
}

// IncrementCounter increments a counter metric
func (s *StatsDMetricsCollector) IncrementCounter(name string, value float64, labels map[string]string) {
	metric := s.buildMetric(name, value, "c", labels)
	s.send(metric)
}

// SetGauge sets a gauge metric
func (s *StatsDMetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	metric := s.buildMetric(name, value, "g", labels)
	s.send(metric)
}

// RecordHistogram records a histogram metric
func (s *StatsDMetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
	metric := s.buildMetric(name, value, "h", labels)
	s.send(metric)
}

// RecordTimer records a timer metric
func (s *StatsDMetricsCollector) RecordTimer(name string, duration time.Duration, labels map[string]string) {
	metric := s.buildMetric(name, float64(duration.Milliseconds()), "ms", labels)
	s.send(metric)
}

// RecordCustomMetric records a custom metric
func (s *StatsDMetricsCollector) RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string) {
	var statsdType string
	switch metricType {
	case MetricTypeCounter:
		statsdType = "c"
	case MetricTypeGauge:
		statsdType = "g"
	case MetricTypeHistogram:
		statsdType = "h"
	case MetricTypeTimer:
		statsdType = "ms"
	default:
		statsdType = "g"
	}

	metric := s.buildMetric(name, value, statsdType, labels)
	s.send(metric)
}

// buildMetric builds a StatsD metric string
func (s *StatsDMetricsCollector) buildMetric(name string, value float64, metricType string, labels map[string]string) string {
	fullName := name
	if s.prefix != "" {
		fullName = fmt.Sprintf("%s.%s", s.prefix, name)
	}

	metric := fmt.Sprintf("%s:%g|%s", fullName, value, metricType)

	// Add tags if supported
	if len(labels) > 0 {
		tags := make([]string, 0, len(labels))
		for key, value := range labels {
			tags = append(tags, fmt.Sprintf("%s:%s", key, value))
		}
		metric += fmt.Sprintf("|#%s", joinStrings(tags, ","))
	}

	return metric
}

// send sends a metric to the batch queue
func (s *StatsDMetricsCollector) send(metric string) {
	select {
	case s.batchQueue <- metric:
	default:
		// Queue is full, drop the metric
	}
}

// processBatch processes batched metrics
func (s *StatsDMetricsCollector) processBatch() {
	defer s.wg.Done()

	batch := make([]string, 0, s.config.BatchSize)
	ticker := time.NewTicker(s.config.Timeout)
	defer ticker.Stop()

	for {
		select {
		case metric := <-s.batchQueue:
			batch = append(batch, metric)
			if len(batch) >= s.config.BatchSize {
				s.flushBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				s.flushBatch(batch)
				batch = batch[:0]
			}
		case <-s.stopChan:
			if len(batch) > 0 {
				s.flushBatch(batch)
			}
			return
		}
	}
}

// flushBatch flushes a batch of metrics
func (s *StatsDMetricsCollector) flushBatch(batch []string) {
	data := joinStrings(batch, "\n")
	s.conn.Write([]byte(data))
}

// GetStats returns collector statistics
func (s *StatsDMetricsCollector) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"type":       "statsd",
		"address":    s.config.Address,
		"prefix":     s.prefix,
		"batch_size": s.config.BatchSize,
		"queue_size": len(s.batchQueue),
	}
}

// Close closes the collector
func (s *StatsDMetricsCollector) Close() error {
	close(s.stopChan)
	s.wg.Wait()
	return s.conn.Close()
}

// InMemoryMetricsCollector implements MetricsCollector for in-memory storage
type InMemoryMetricsCollector struct {
	config   InMemoryConfig
	metrics  map[string]*MetricEntry
	mutex    sync.RWMutex
	cleanup  *time.Ticker
	stopChan chan struct{}
}

// MetricEntry represents a metric entry
type MetricEntry struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Type      MetricType        `json:"type"`
	Labels    map[string]string `json:"labels"`
	Timestamp time.Time         `json:"timestamp"`
}

// NewInMemoryMetricsCollector creates a new in-memory metrics collector
func NewInMemoryMetricsCollector(config InMemoryConfig) *InMemoryMetricsCollector {
	collector := &InMemoryMetricsCollector{
		config:   config,
		metrics:  make(map[string]*MetricEntry),
		stopChan: make(chan struct{}),
	}

	// Start cleanup goroutine
	if config.RetentionTime > 0 {
		collector.cleanup = time.NewTicker(config.RetentionTime / 10)
		go collector.cleanupExpired()
	}

	return collector
}

// IncrementCounter increments a counter metric
func (m *InMemoryMetricsCollector) IncrementCounter(name string, value float64, labels map[string]string) {
	key := m.buildKey(name, labels)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	if entry, exists := m.metrics[key]; exists {
		entry.Value += value
		entry.Timestamp = time.Now()
	} else {
		m.metrics[key] = &MetricEntry{
			Name:      name,
			Value:     value,
			Type:      MetricTypeCounter,
			Labels:    labels,
			Timestamp: time.Now(),
		}
	}
}

// SetGauge sets a gauge metric
func (m *InMemoryMetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	key := m.buildKey(name, labels)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.metrics[key] = &MetricEntry{
		Name:      name,
		Value:     value,
		Type:      MetricTypeGauge,
		Labels:    labels,
		Timestamp: time.Now(),
	}
}

// RecordHistogram records a histogram metric
func (m *InMemoryMetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
	key := m.buildKey(name, labels)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.metrics[key] = &MetricEntry{
		Name:      name,
		Value:     value,
		Type:      MetricTypeHistogram,
		Labels:    labels,
		Timestamp: time.Now(),
	}
}

// RecordTimer records a timer metric
func (m *InMemoryMetricsCollector) RecordTimer(name string, duration time.Duration, labels map[string]string) {
	key := m.buildKey(name, labels)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.metrics[key] = &MetricEntry{
		Name:      name,
		Value:     duration.Seconds(),
		Type:      MetricTypeTimer,
		Labels:    labels,
		Timestamp: time.Now(),
	}
}

// RecordCustomMetric records a custom metric
func (m *InMemoryMetricsCollector) RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string) {
	key := m.buildKey(name, labels)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.metrics[key] = &MetricEntry{
		Name:      name,
		Value:     value,
		Type:      metricType,
		Labels:    labels,
		Timestamp: time.Now(),
	}
}

// buildKey builds a unique key for a metric
func (m *InMemoryMetricsCollector) buildKey(name string, labels map[string]string) string {
	key := name
	for k, v := range labels {
		key += fmt.Sprintf("_%s_%s", k, v)
	}
	return key
}

// cleanupExpired removes expired metrics
func (m *InMemoryMetricsCollector) cleanupExpired() {
	ticker := time.NewTicker(m.config.RetentionTime / 10)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.mutex.Lock()
			cutoff := time.Now().Add(-m.config.RetentionTime)
			for key, entry := range m.metrics {
				if entry.Timestamp.Before(cutoff) {
					delete(m.metrics, key)
				}
			}
			m.mutex.Unlock()
		case <-m.stopChan:
			return
		}
	}
}

// GetMetrics returns all metrics
func (m *InMemoryMetricsCollector) GetMetrics() map[string]*MetricEntry {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make(map[string]*MetricEntry)
	for key, entry := range m.metrics {
		result[key] = entry
	}
	return result
}

// GetStats returns collector statistics
func (m *InMemoryMetricsCollector) GetStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return map[string]interface{}{
		"type":           "in_memory",
		"metrics_count":  len(m.metrics),
		"max_metrics":    m.config.MaxMetrics,
		"retention_time": m.config.RetentionTime,
	}
}

// Close closes the collector
func (m *InMemoryMetricsCollector) Close() error {
	if m.cleanup != nil {
		m.cleanup.Stop()
	}
	close(m.stopChan)
	return nil
}

// MultiMetricsCollector combines multiple metrics collectors
type MultiMetricsCollector struct {
	collectors []MetricsCollector
	mutex      sync.RWMutex
}

// NewMultiMetricsCollector creates a new multi-metrics collector
func NewMultiMetricsCollector(collectors ...MetricsCollector) *MultiMetricsCollector {
	return &MultiMetricsCollector{
		collectors: collectors,
	}
}

// AddCollector adds a collector to the multi-collector
func (m *MultiMetricsCollector) AddCollector(collector MetricsCollector) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.collectors = append(m.collectors, collector)
}

// IncrementCounter increments a counter metric on all collectors
func (m *MultiMetricsCollector) IncrementCounter(name string, value float64, labels map[string]string) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.IncrementCounter(name, value, labels)
	}
}

// SetGauge sets a gauge metric on all collectors
func (m *MultiMetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.SetGauge(name, value, labels)
	}
}

// RecordHistogram records a histogram metric on all collectors
func (m *MultiMetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.RecordHistogram(name, value, labels)
	}
}

// RecordTimer records a timer metric on all collectors
func (m *MultiMetricsCollector) RecordTimer(name string, duration time.Duration, labels map[string]string) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.RecordTimer(name, duration, labels)
	}
}

// RecordCustomMetric records a custom metric on all collectors
func (m *MultiMetricsCollector) RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.RecordCustomMetric(name, value, metricType, labels)
	}
}

// GetStats returns statistics from all collectors
func (m *MultiMetricsCollector) GetStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := make(map[string]interface{})
	stats["type"] = "multi"
	stats["collectors"] = len(m.collectors)

	collectorStats := make([]map[string]interface{}, len(m.collectors))
	for i, collector := range m.collectors {
		collectorStats[i] = collector.GetStats()
	}
	stats["collector_stats"] = collectorStats

	return stats
}

// Close closes all collectors
func (m *MultiMetricsCollector) Close() error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, collector := range m.collectors {
		collector.Close()
	}
	return nil
}

// Helper function to join strings
func joinStrings(strs []string, separator string) string {
	if len(strs) == 0 {
		return ""
	}

	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += separator + strs[i]
	}
	return result
}

// MetricsManager manages metrics collection
type MetricsManager struct {
	config    MetricsConfig
	collector MetricsCollector
	mutex     sync.RWMutex
}

// NewMetricsManager creates a new metrics manager
func NewMetricsManager(config MetricsConfig) (*MetricsManager, error) {
	var collectors []MetricsCollector

	// Initialize collectors based on configuration
	for _, collectorType := range config.Collectors {
		switch collectorType {
		case "prometheus":
			if config.Prometheus.Enabled {
				collector := NewPrometheusMetricsCollector(config.Prometheus)
				collectors = append(collectors, collector)
			}
		case "statsd":
			if config.StatsD.Enabled {
				collector, err := NewStatsDMetricsCollector(config.StatsD)
				if err != nil {
					return nil, fmt.Errorf("failed to create StatsD collector: %w", err)
				}
				collectors = append(collectors, collector)
			}
		case "in_memory":
			if config.InMemory.Enabled {
				collector := NewInMemoryMetricsCollector(config.InMemory)
				collectors = append(collectors, collector)
			}
		}
	}

	var collector MetricsCollector
	if len(collectors) == 1 {
		collector = collectors[0]
	} else if len(collectors) > 1 {
		collector = NewMultiMetricsCollector(collectors...)
	} else {
		// No collectors enabled, use a no-op collector
		collector = &NoopMetricsCollector{}
	}

	return &MetricsManager{
		config:    config,
		collector: collector,
	}, nil
}

// GetCollector returns the metrics collector
func (m *MetricsManager) GetCollector() MetricsCollector {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return m.collector
}

// RecordHTTPRequest records HTTP request metrics
func (m *MetricsManager) RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
	labels := map[string]string{
		"method":      method,
		"path":        path,
		"status_code": fmt.Sprintf("%d", statusCode),
	}

	// Add global labels
	for k, v := range m.config.Labels {
		labels[k] = v
	}

	m.collector.IncrementCounter("http_requests_total", 1, labels)
	m.collector.RecordTimer("http_request_duration", duration, labels)
}

// RecordDatabaseQuery records database query metrics
func (m *MetricsManager) RecordDatabaseQuery(query string, duration time.Duration, success bool) {
	labels := map[string]string{
		"query":   query,
		"success": fmt.Sprintf("%t", success),
	}

	// Add global labels
	for k, v := range m.config.Labels {
		labels[k] = v
	}

	m.collector.IncrementCounter("database_queries_total", 1, labels)
	m.collector.RecordTimer("database_query_duration", duration, labels)
}

// RecordCacheOperation records cache operation metrics
func (m *MetricsManager) RecordCacheOperation(operation string, hit bool, duration time.Duration) {
	labels := map[string]string{
		"operation": operation,
		"hit":       fmt.Sprintf("%t", hit),
	}

	// Add global labels
	for k, v := range m.config.Labels {
		labels[k] = v
	}

	m.collector.IncrementCounter("cache_operations_total", 1, labels)
	m.collector.RecordTimer("cache_operation_duration", duration, labels)
}

// Close closes the metrics manager
func (m *MetricsManager) Close() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.collector.Close()
}

// NoopMetricsCollector is a no-op implementation of MetricsCollector
type NoopMetricsCollector struct{}

func (n *NoopMetricsCollector) IncrementCounter(name string, value float64, labels map[string]string) {
}
func (n *NoopMetricsCollector) SetGauge(name string, value float64, labels map[string]string) {}
func (n *NoopMetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
}
func (n *NoopMetricsCollector) RecordTimer(name string, duration time.Duration, labels map[string]string) {
}
func (n *NoopMetricsCollector) RecordCustomMetric(name string, value float64, metricType MetricType, labels map[string]string) {
}
func (n *NoopMetricsCollector) GetStats() map[string]interface{} {
	return map[string]interface{}{"type": "noop"}
}
func (n *NoopMetricsCollector) Close() error { return nil }
