package observability

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"sync"
	"time"
)

// Profiler provides performance profiling capabilities
type Profiler interface {
	StartCPUProfile(w io.Writer) error
	StopCPUProfile()
	WriteMemProfile(w io.Writer) error
	WriteHeapProfile(w io.Writer) error
	WriteGoroutineProfile(w io.Writer) error
	WriteBlockProfile(w io.Writer) error
	WriteMutexProfile(w io.Writer) error
	WriteThreadCreateProfile(w io.Writer) error
	StartTrace(w io.Writer) error
	StopTrace()
	GetMemStats() runtime.MemStats
	GetGCStats() GCStats
	EnableProfiling(addr string) error
	DisableProfiling() error
}

// APMCollector collects Application Performance Monitoring data
type APMCollector interface {
	RecordTransaction(name string, duration time.Duration, metadata map[string]interface{})
	RecordError(err error, context map[string]interface{})
	RecordCustomMetric(name string, value float64, tags map[string]string)
	GetTransactionStats() TransactionStats
	GetErrorStats() ErrorStats
	GetCustomMetrics() map[string]MetricSummary
	Reset()
}

// TransactionStats represents transaction performance statistics
type TransactionStats struct {
	TotalTransactions int64                         `json:"total_transactions"`
	TotalDuration     time.Duration                 `json:"total_duration"`
	AverageDuration   time.Duration                 `json:"average_duration"`
	MinDuration       time.Duration                 `json:"min_duration"`
	MaxDuration       time.Duration                 `json:"max_duration"`
	P50Duration       time.Duration                 `json:"p50_duration"`
	P95Duration       time.Duration                 `json:"p95_duration"`
	P99Duration       time.Duration                 `json:"p99_duration"`
	ByName            map[string]TransactionSummary `json:"by_name"`
}

// TransactionSummary represents summary statistics for a specific transaction
type TransactionSummary struct {
	Name     string                 `json:"name"`
	Count    int64                  `json:"count"`
	Duration time.Duration          `json:"total_duration"`
	Average  time.Duration          `json:"average_duration"`
	Min      time.Duration          `json:"min_duration"`
	Max      time.Duration          `json:"max_duration"`
	LastSeen time.Time              `json:"last_seen"`
	Metadata map[string]interface{} `json:"metadata"`
}

// ErrorStats represents error statistics
type ErrorStats struct {
	TotalErrors int64                   `json:"total_errors"`
	ByType      map[string]ErrorSummary `json:"by_type"`
	ByMessage   map[string]ErrorSummary `json:"by_message"`
	Recent      []ErrorEntry            `json:"recent"`
}

// ErrorSummary represents summary statistics for errors
type ErrorSummary struct {
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Count     int64     `json:"count"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

// ErrorEntry represents a single error entry
type ErrorEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Error     string                 `json:"error"`
	Type      string                 `json:"type"`
	Context   map[string]interface{} `json:"context"`
}

// MetricSummary represents summary statistics for custom metrics
type MetricSummary struct {
	Name      string            `json:"name"`
	Count     int64             `json:"count"`
	Sum       float64           `json:"sum"`
	Average   float64           `json:"average"`
	Min       float64           `json:"min"`
	Max       float64           `json:"max"`
	LastValue float64           `json:"last_value"`
	LastSeen  time.Time         `json:"last_seen"`
	Tags      map[string]string `json:"tags"`
}

// DefaultProfiler implements the Profiler interface
type DefaultProfiler struct {
	cpuFile   *os.File
	traceFile *os.File
	server    *http.Server
	mu        sync.RWMutex
	enabled   bool
}

// NewDefaultProfiler creates a new default profiler
func NewDefaultProfiler() *DefaultProfiler {
	return &DefaultProfiler{}
}

// StartCPUProfile starts CPU profiling
func (p *DefaultProfiler) StartCPUProfile(w io.Writer) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return pprof.StartCPUProfile(w)
}

// StopCPUProfile stops CPU profiling
func (p *DefaultProfiler) StopCPUProfile() {
	p.mu.Lock()
	defer p.mu.Unlock()

	pprof.StopCPUProfile()
}

// WriteMemProfile writes memory profile
func (p *DefaultProfiler) WriteMemProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	runtime.GC()
	return pprof.WriteHeapProfile(w)
}

// WriteHeapProfile writes heap profile
func (p *DefaultProfiler) WriteHeapProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	runtime.GC()
	return pprof.Lookup("heap").WriteTo(w, 0)
}

// WriteGoroutineProfile writes goroutine profile
func (p *DefaultProfiler) WriteGoroutineProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return pprof.Lookup("goroutine").WriteTo(w, 0)
}

// WriteBlockProfile writes block profile
func (p *DefaultProfiler) WriteBlockProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return pprof.Lookup("block").WriteTo(w, 0)
}

// WriteMutexProfile writes mutex profile
func (p *DefaultProfiler) WriteMutexProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return pprof.Lookup("mutex").WriteTo(w, 0)
}

// WriteThreadCreateProfile writes thread creation profile
func (p *DefaultProfiler) WriteThreadCreateProfile(w io.Writer) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return pprof.Lookup("threadcreate").WriteTo(w, 0)
}

// StartTrace starts execution tracing
func (p *DefaultProfiler) StartTrace(w io.Writer) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return trace.Start(w)
}

// StopTrace stops execution tracing
func (p *DefaultProfiler) StopTrace() {
	p.mu.Lock()
	defer p.mu.Unlock()

	trace.Stop()
}

// GetMemStats returns memory statistics
func (p *DefaultProfiler) GetMemStats() runtime.MemStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m
}

// GCStats represents garbage collection statistics
type GCStats struct {
	NumGC      uint32
	PauseTotal time.Duration
	LastGC     time.Time
	PauseNs    []uint64
	PauseEnd   []time.Time
}

// GetGCStats returns garbage collection statistics
func (p *DefaultProfiler) GetGCStats() GCStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	stats := GCStats{
		NumGC:      m.NumGC,
		PauseTotal: time.Duration(m.PauseTotalNs),
		LastGC:     time.Unix(0, int64(m.LastGC)),
	}

	// Copy recent pause times
	if len(m.PauseNs) > 0 {
		stats.PauseNs = make([]uint64, len(m.PauseNs))
		copy(stats.PauseNs, m.PauseNs[:])
	}

	return stats
}

// EnableProfiling enables HTTP profiling endpoints
func (p *DefaultProfiler) EnableProfiling(addr string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.enabled {
		return fmt.Errorf("profiling already enabled")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	mux.HandleFunc("/debug/pprof/cmdline", func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	mux.HandleFunc("/debug/pprof/profile", func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	mux.HandleFunc("/debug/pprof/symbol", func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	mux.HandleFunc("/debug/pprof/trace", func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	})

	p.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Log error
		}
	}()

	p.enabled = true
	return nil
}

// DisableProfiling disables HTTP profiling endpoints
func (p *DefaultProfiler) DisableProfiling() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.enabled {
		return nil
	}

	if p.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := p.server.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown profiling server: %w", err)
		}
	}

	p.enabled = false
	return nil
}

// DefaultAPMCollector implements the APMCollector interface
type DefaultAPMCollector struct {
	transactions map[string][]TransactionEntry
	errors       []ErrorEntry
	metrics      map[string][]APMMetricEntry
	mu           sync.RWMutex
	maxEntries   int
}

// TransactionEntry represents a single transaction entry
type TransactionEntry struct {
	Name      string                 `json:"name"`
	Duration  time.Duration          `json:"duration"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// APMMetricEntry represents a single metric entry for APM
type APMMetricEntry struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
	Tags      map[string]string `json:"tags"`
}

// NewDefaultAPMCollector creates a new default APM collector
func NewDefaultAPMCollector(maxEntries int) *DefaultAPMCollector {
	if maxEntries <= 0 {
		maxEntries = 10000
	}

	return &DefaultAPMCollector{
		transactions: make(map[string][]TransactionEntry),
		errors:       make([]ErrorEntry, 0),
		metrics:      make(map[string][]APMMetricEntry),
		maxEntries:   maxEntries,
	}
}

// RecordTransaction records a transaction
func (apm *DefaultAPMCollector) RecordTransaction(name string, duration time.Duration, metadata map[string]interface{}) {
	apm.mu.Lock()
	defer apm.mu.Unlock()

	entry := TransactionEntry{
		Name:      name,
		Duration:  duration,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	apm.transactions[name] = append(apm.transactions[name], entry)

	// Limit entries per transaction
	if len(apm.transactions[name]) > apm.maxEntries/10 {
		apm.transactions[name] = apm.transactions[name][1:]
	}
}

// RecordError records an error
func (apm *DefaultAPMCollector) RecordError(err error, context map[string]interface{}) {
	apm.mu.Lock()
	defer apm.mu.Unlock()

	entry := ErrorEntry{
		Timestamp: time.Now(),
		Error:     err.Error(),
		Type:      fmt.Sprintf("%T", err),
		Context:   context,
	}

	apm.errors = append(apm.errors, entry)

	// Limit total errors
	if len(apm.errors) > apm.maxEntries {
		apm.errors = apm.errors[1:]
	}
}

// RecordCustomMetric records a custom metric
func (apm *DefaultAPMCollector) RecordCustomMetric(name string, value float64, tags map[string]string) {
	apm.mu.Lock()
	defer apm.mu.Unlock()

	entry := APMMetricEntry{
		Name:      name,
		Value:     value,
		Timestamp: time.Now(),
		Tags:      tags,
	}

	apm.metrics[name] = append(apm.metrics[name], entry)

	// Limit entries per metric
	if len(apm.metrics[name]) > apm.maxEntries/10 {
		apm.metrics[name] = apm.metrics[name][1:]
	}
}

// GetTransactionStats returns transaction statistics
func (apm *DefaultAPMCollector) GetTransactionStats() TransactionStats {
	apm.mu.RLock()
	defer apm.mu.RUnlock()

	stats := TransactionStats{
		ByName: make(map[string]TransactionSummary),
	}

	var allDurations []time.Duration

	for name, entries := range apm.transactions {
		if len(entries) == 0 {
			continue
		}

		summary := TransactionSummary{
			Name:     name,
			Count:    int64(len(entries)),
			Min:      entries[0].Duration,
			Max:      entries[0].Duration,
			LastSeen: entries[0].Timestamp,
		}

		var totalDuration time.Duration
		for _, entry := range entries {
			totalDuration += entry.Duration
			allDurations = append(allDurations, entry.Duration)

			if entry.Duration < summary.Min {
				summary.Min = entry.Duration
			}
			if entry.Duration > summary.Max {
				summary.Max = entry.Duration
			}
			if entry.Timestamp.After(summary.LastSeen) {
				summary.LastSeen = entry.Timestamp
				summary.Metadata = entry.Metadata
			}
		}

		summary.Duration = totalDuration
		summary.Average = time.Duration(int64(totalDuration) / summary.Count)

		stats.ByName[name] = summary
		stats.TotalTransactions += summary.Count
		stats.TotalDuration += totalDuration
	}

	if stats.TotalTransactions > 0 {
		stats.AverageDuration = time.Duration(int64(stats.TotalDuration) / stats.TotalTransactions)

		// Calculate percentiles
		if len(allDurations) > 0 {
			// Sort durations for percentile calculation
			for i := 0; i < len(allDurations)-1; i++ {
				for j := 0; j < len(allDurations)-i-1; j++ {
					if allDurations[j] > allDurations[j+1] {
						allDurations[j], allDurations[j+1] = allDurations[j+1], allDurations[j]
					}
				}
			}

			stats.MinDuration = allDurations[0]
			stats.MaxDuration = allDurations[len(allDurations)-1]
			stats.P50Duration = allDurations[len(allDurations)*50/100]
			stats.P95Duration = allDurations[len(allDurations)*95/100]
			stats.P99Duration = allDurations[len(allDurations)*99/100]
		}
	}

	return stats
}

// GetErrorStats returns error statistics
func (apm *DefaultAPMCollector) GetErrorStats() ErrorStats {
	apm.mu.RLock()
	defer apm.mu.RUnlock()

	stats := ErrorStats{
		TotalErrors: int64(len(apm.errors)),
		ByType:      make(map[string]ErrorSummary),
		ByMessage:   make(map[string]ErrorSummary),
		Recent:      make([]ErrorEntry, 0),
	}

	// Get recent errors (last 100)
	start := 0
	if len(apm.errors) > 100 {
		start = len(apm.errors) - 100
	}
	stats.Recent = apm.errors[start:]

	// Group by type and message
	for _, entry := range apm.errors {
		// By type
		if summary, exists := stats.ByType[entry.Type]; exists {
			summary.Count++
			summary.LastSeen = entry.Timestamp
			stats.ByType[entry.Type] = summary
		} else {
			stats.ByType[entry.Type] = ErrorSummary{
				Type:      entry.Type,
				Message:   entry.Error,
				Count:     1,
				FirstSeen: entry.Timestamp,
				LastSeen:  entry.Timestamp,
			}
		}

		// By message
		if summary, exists := stats.ByMessage[entry.Error]; exists {
			summary.Count++
			summary.LastSeen = entry.Timestamp
			stats.ByMessage[entry.Error] = summary
		} else {
			stats.ByMessage[entry.Error] = ErrorSummary{
				Type:      entry.Type,
				Message:   entry.Error,
				Count:     1,
				FirstSeen: entry.Timestamp,
				LastSeen:  entry.Timestamp,
			}
		}
	}

	return stats
}

// GetCustomMetrics returns custom metrics
func (apm *DefaultAPMCollector) GetCustomMetrics() map[string]MetricSummary {
	apm.mu.RLock()
	defer apm.mu.RUnlock()

	metrics := make(map[string]MetricSummary)

	for name, entries := range apm.metrics {
		if len(entries) == 0 {
			continue
		}

		summary := MetricSummary{
			Name:      name,
			Count:     int64(len(entries)),
			Min:       entries[0].Value,
			Max:       entries[0].Value,
			LastSeen:  entries[0].Timestamp,
			LastValue: entries[len(entries)-1].Value,
			Tags:      entries[len(entries)-1].Tags,
		}

		var sum float64
		for _, entry := range entries {
			sum += entry.Value

			if entry.Value < summary.Min {
				summary.Min = entry.Value
			}
			if entry.Value > summary.Max {
				summary.Max = entry.Value
			}
			if entry.Timestamp.After(summary.LastSeen) {
				summary.LastSeen = entry.Timestamp
				summary.LastValue = entry.Value
				summary.Tags = entry.Tags
			}
		}

		summary.Sum = sum
		summary.Average = sum / float64(summary.Count)

		metrics[name] = summary
	}

	return metrics
}

// Reset resets all collected data
func (apm *DefaultAPMCollector) Reset() {
	apm.mu.Lock()
	defer apm.mu.Unlock()

	apm.transactions = make(map[string][]TransactionEntry)
	apm.errors = make([]ErrorEntry, 0)
	apm.metrics = make(map[string][]APMMetricEntry)
}

// PerformanceMonitor combines profiling and APM
type PerformanceMonitor struct {
	profiler     Profiler
	apmCollector APMCollector
	config       PerformanceConfig
	mu           sync.RWMutex
	running      bool
	stopChan     chan struct{}
}

// PerformanceConfig configures the performance monitor
type PerformanceConfig struct {
	EnableCPUProfiling    bool
	EnableMemoryProfiling bool
	EnableBlockProfiling  bool
	EnableMutexProfiling  bool
	ProfileDuration       time.Duration
	ProfileInterval       time.Duration
	ProfilingEndpoint     string
	MaxAPMEntries         int
	GCStatsInterval       time.Duration
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor(config PerformanceConfig) *PerformanceMonitor {
	if config.ProfileDuration == 0 {
		config.ProfileDuration = 30 * time.Second
	}
	if config.ProfileInterval == 0 {
		config.ProfileInterval = 5 * time.Minute
	}
	if config.ProfilingEndpoint == "" {
		config.ProfilingEndpoint = ":6060"
	}
	if config.MaxAPMEntries == 0 {
		config.MaxAPMEntries = 10000
	}
	if config.GCStatsInterval == 0 {
		config.GCStatsInterval = 30 * time.Second
	}

	return &PerformanceMonitor{
		profiler:     NewDefaultProfiler(),
		apmCollector: NewDefaultAPMCollector(config.MaxAPMEntries),
		config:       config,
	}
}

// Start starts the performance monitor
func (pm *PerformanceMonitor) Start(ctx context.Context) error {
	pm.mu.Lock()
	if pm.running {
		pm.mu.Unlock()
		return nil
	}
	pm.running = true
	pm.stopChan = make(chan struct{})
	pm.mu.Unlock()

	// Enable profiling endpoint
	if err := pm.profiler.EnableProfiling(pm.config.ProfilingEndpoint); err != nil {
		return fmt.Errorf("failed to enable profiling: %w", err)
	}

	// Enable runtime profiling
	if pm.config.EnableBlockProfiling {
		runtime.SetBlockProfileRate(1)
	}
	if pm.config.EnableMutexProfiling {
		runtime.SetMutexProfileFraction(1)
	}

	// Start monitoring goroutines
	go pm.monitoringLoop(ctx)

	return nil
}

// Stop stops the performance monitor
func (pm *PerformanceMonitor) Stop() error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if !pm.running {
		return nil
	}

	pm.running = false
	close(pm.stopChan)

	// Disable profiling
	if err := pm.profiler.DisableProfiling(); err != nil {
		return fmt.Errorf("failed to disable profiling: %w", err)
	}

	return nil
}

// GetProfiler returns the profiler
func (pm *PerformanceMonitor) GetProfiler() Profiler {
	return pm.profiler
}

// GetAPMCollector returns the APM collector
func (pm *PerformanceMonitor) GetAPMCollector() APMCollector {
	return pm.apmCollector
}

// monitoringLoop runs the monitoring loop
func (pm *PerformanceMonitor) monitoringLoop(ctx context.Context) {
	gcTicker := time.NewTicker(pm.config.GCStatsInterval)
	defer gcTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pm.stopChan:
			return
		case <-gcTicker.C:
			pm.collectSystemMetrics()
		}
	}
}

// collectSystemMetrics collects system performance metrics
func (pm *PerformanceMonitor) collectSystemMetrics() {
	// Memory stats
	memStats := pm.profiler.GetMemStats()
	pm.apmCollector.RecordCustomMetric("memory.alloc", float64(memStats.Alloc), map[string]string{"type": "heap"})
	pm.apmCollector.RecordCustomMetric("memory.total_alloc", float64(memStats.TotalAlloc), map[string]string{"type": "heap"})
	pm.apmCollector.RecordCustomMetric("memory.sys", float64(memStats.Sys), map[string]string{"type": "system"})
	pm.apmCollector.RecordCustomMetric("memory.mallocs", float64(memStats.Mallocs), map[string]string{"type": "count"})
	pm.apmCollector.RecordCustomMetric("memory.frees", float64(memStats.Frees), map[string]string{"type": "count"})

	// GC stats
	gcStats := pm.profiler.GetGCStats()
	pm.apmCollector.RecordCustomMetric("gc.num_gc", float64(gcStats.NumGC), map[string]string{"type": "count"})
	if gcStats.PauseTotal > 0 {
		pm.apmCollector.RecordCustomMetric("gc.pause_total", float64(gcStats.PauseTotal), map[string]string{"type": "duration"})
	}

	// Goroutine count
	pm.apmCollector.RecordCustomMetric("goroutines.count", float64(runtime.NumGoroutine()), map[string]string{"type": "count"})

	// CPU count
	pm.apmCollector.RecordCustomMetric("cpu.count", float64(runtime.NumCPU()), map[string]string{"type": "count"})
}

// TransactionTimer helps time transactions
type TransactionTimer struct {
	name     string
	start    time.Time
	metadata map[string]interface{}
	apm      APMCollector
}

// NewTransactionTimer creates a new transaction timer
func NewTransactionTimer(name string, apm APMCollector) *TransactionTimer {
	return &TransactionTimer{
		name:     name,
		start:    time.Now(),
		metadata: make(map[string]interface{}),
		apm:      apm,
	}
}

// AddMetadata adds metadata to the transaction
func (tt *TransactionTimer) AddMetadata(key string, value interface{}) {
	tt.metadata[key] = value
}

// Finish finishes the transaction and records it
func (tt *TransactionTimer) Finish() {
	duration := time.Since(tt.start)
	tt.apm.RecordTransaction(tt.name, duration, tt.metadata)
}

// FinishWithError finishes the transaction with an error
func (tt *TransactionTimer) FinishWithError(err error) {
	duration := time.Since(tt.start)
	tt.metadata["error"] = err.Error()
	tt.apm.RecordTransaction(tt.name, duration, tt.metadata)
	tt.apm.RecordError(err, map[string]interface{}{
		"transaction": tt.name,
		"duration":    duration,
	})
}
