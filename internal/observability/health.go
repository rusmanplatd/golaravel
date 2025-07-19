package observability

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"syscall"

	"github.com/gin-gonic/gin"
)

// HealthStatus represents the health status of a component
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnknown   HealthStatus = "unknown"
)

// HealthCheck represents a single health check
type HealthCheck struct {
	Name        string                 `json:"name"`
	Status      HealthStatus           `json:"status"`
	Message     string                 `json:"message,omitempty"`
	Duration    time.Duration          `json:"duration"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Error       error                  `json:"error,omitempty"`
	LastSuccess *time.Time             `json:"last_success,omitempty"`
	LastFailure *time.Time             `json:"last_failure,omitempty"`
}

// HealthChecker interface for implementing health checks
type HealthChecker interface {
	Name() string
	Check(ctx context.Context) HealthCheck
	Timeout() time.Duration
	Interval() time.Duration
	Critical() bool
}

// HealthAggregator aggregates multiple health checks
type HealthAggregator interface {
	AddChecker(checker HealthChecker)
	RemoveChecker(name string)
	CheckAll(ctx context.Context) HealthReport
	StartPeriodicChecks(ctx context.Context, interval time.Duration)
	StopPeriodicChecks()
	GetChecker(name string) HealthChecker
	ListCheckers() []string
}

// HealthReport represents the overall health report
type HealthReport struct {
	Status       HealthStatus           `json:"status"`
	Timestamp    time.Time              `json:"timestamp"`
	Duration     time.Duration          `json:"duration"`
	Checks       []HealthCheck          `json:"checks"`
	Summary      map[string]int         `json:"summary"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Version      string                 `json:"version,omitempty"`
	Environment  string                 `json:"environment,omitempty"`
	InstanceID   string                 `json:"instance_id,omitempty"`
	TotalChecks  int                    `json:"total_checks"`
	FailedChecks int                    `json:"failed_checks"`
}

// BasicHealthChecker implements a basic health checker
type BasicHealthChecker struct {
	name        string
	checkFunc   func(ctx context.Context) error
	timeout     time.Duration
	interval    time.Duration
	critical    bool
	metadata    map[string]interface{}
	lastSuccess *time.Time
	lastFailure *time.Time
	mu          sync.RWMutex
}

// NewBasicHealthChecker creates a new basic health checker
func NewBasicHealthChecker(name string, checkFunc func(ctx context.Context) error, options ...HealthCheckerOption) *BasicHealthChecker {
	checker := &BasicHealthChecker{
		name:      name,
		checkFunc: checkFunc,
		timeout:   30 * time.Second,
		interval:  60 * time.Second,
		critical:  true,
		metadata:  make(map[string]interface{}),
	}

	for _, option := range options {
		option(checker)
	}

	return checker
}

// HealthCheckerOption configures a health checker
type HealthCheckerOption func(*BasicHealthChecker)

// WithTimeout sets the timeout for health checks
func WithTimeout(timeout time.Duration) HealthCheckerOption {
	return func(c *BasicHealthChecker) {
		c.timeout = timeout
	}
}

// WithInterval sets the interval for periodic health checks
func WithInterval(interval time.Duration) HealthCheckerOption {
	return func(c *BasicHealthChecker) {
		c.interval = interval
	}
}

// WithCritical sets whether the health check is critical
func WithCritical(critical bool) HealthCheckerOption {
	return func(c *BasicHealthChecker) {
		c.critical = critical
	}
}

// WithMetadata adds metadata to the health checker
func WithMetadata(metadata map[string]interface{}) HealthCheckerOption {
	return func(c *BasicHealthChecker) {
		for k, v := range metadata {
			c.metadata[k] = v
		}
	}
}

// Name returns the name of the health checker
func (c *BasicHealthChecker) Name() string {
	return c.name
}

// Check performs the health check
func (c *BasicHealthChecker) Check(ctx context.Context) HealthCheck {
	start := time.Now()

	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	check := HealthCheck{
		Name:      c.name,
		Timestamp: start,
		Metadata:  c.metadata,
	}

	c.mu.RLock()
	check.LastSuccess = c.lastSuccess
	check.LastFailure = c.lastFailure
	c.mu.RUnlock()

	// Perform the actual check
	err := c.checkFunc(timeoutCtx)
	check.Duration = time.Since(start)

	if err != nil {
		check.Status = HealthStatusUnhealthy
		check.Error = err
		check.Message = err.Error()

		c.mu.Lock()
		now := time.Now()
		c.lastFailure = &now
		c.mu.Unlock()
	} else {
		check.Status = HealthStatusHealthy
		check.Message = "OK"

		c.mu.Lock()
		now := time.Now()
		c.lastSuccess = &now
		c.mu.Unlock()
	}

	return check
}

// Timeout returns the timeout duration
func (c *BasicHealthChecker) Timeout() time.Duration {
	return c.timeout
}

// Interval returns the check interval
func (c *BasicHealthChecker) Interval() time.Duration {
	return c.interval
}

// Critical returns whether this check is critical
func (c *BasicHealthChecker) Critical() bool {
	return c.critical
}

// DefaultHealthAggregator implements the HealthAggregator interface
type DefaultHealthAggregator struct {
	checkers    map[string]HealthChecker
	mu          sync.RWMutex
	stopChan    chan struct{}
	running     bool
	version     string
	environment string
	instanceID  string
	metadata    map[string]interface{}
}

// NewDefaultHealthAggregator creates a new default health aggregator
func NewDefaultHealthAggregator(options ...HealthAggregatorOption) *DefaultHealthAggregator {
	aggregator := &DefaultHealthAggregator{
		checkers: make(map[string]HealthChecker),
		metadata: make(map[string]interface{}),
	}

	for _, option := range options {
		option(aggregator)
	}

	return aggregator
}

// HealthAggregatorOption configures a health aggregator
type HealthAggregatorOption func(*DefaultHealthAggregator)

// WithVersion sets the version for health reports
func WithVersion(version string) HealthAggregatorOption {
	return func(a *DefaultHealthAggregator) {
		a.version = version
	}
}

// WithEnvironment sets the environment for health reports
func WithEnvironment(environment string) HealthAggregatorOption {
	return func(a *DefaultHealthAggregator) {
		a.environment = environment
	}
}

// WithInstanceID sets the instance ID for health reports
func WithInstanceID(instanceID string) HealthAggregatorOption {
	return func(a *DefaultHealthAggregator) {
		a.instanceID = instanceID
	}
}

// WithAggregatorMetadata adds metadata to health reports
func WithAggregatorMetadata(metadata map[string]interface{}) HealthAggregatorOption {
	return func(a *DefaultHealthAggregator) {
		for k, v := range metadata {
			a.metadata[k] = v
		}
	}
}

// AddChecker adds a health checker
func (a *DefaultHealthAggregator) AddChecker(checker HealthChecker) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.checkers[checker.Name()] = checker
}

// RemoveChecker removes a health checker
func (a *DefaultHealthAggregator) RemoveChecker(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.checkers, name)
}

// CheckAll performs all health checks
func (a *DefaultHealthAggregator) CheckAll(ctx context.Context) HealthReport {
	start := time.Now()

	a.mu.RLock()
	checkers := make([]HealthChecker, 0, len(a.checkers))
	for _, checker := range a.checkers {
		checkers = append(checkers, checker)
	}
	a.mu.RUnlock()

	// Run all checks concurrently
	checkResults := make(chan HealthCheck, len(checkers))
	var wg sync.WaitGroup

	for _, checker := range checkers {
		wg.Add(1)
		go func(c HealthChecker) {
			defer wg.Done()
			result := c.Check(ctx)
			checkResults <- result
		}(checker)
	}

	wg.Wait()
	close(checkResults)

	// Collect results
	var checks []HealthCheck
	summary := make(map[string]int)
	failedChecks := 0
	overallStatus := HealthStatusHealthy

	for result := range checkResults {
		checks = append(checks, result)
		summary[string(result.Status)]++

		if result.Status == HealthStatusUnhealthy {
			failedChecks++
			// Check if this is a critical failure
			if checker, exists := a.checkers[result.Name]; exists && checker.Critical() {
				overallStatus = HealthStatusUnhealthy
			} else if overallStatus == HealthStatusHealthy {
				overallStatus = HealthStatusDegraded
			}
		}
	}

	report := HealthReport{
		Status:       overallStatus,
		Timestamp:    start,
		Duration:     time.Since(start),
		Checks:       checks,
		Summary:      summary,
		Metadata:     a.metadata,
		Version:      a.version,
		Environment:  a.environment,
		InstanceID:   a.instanceID,
		TotalChecks:  len(checks),
		FailedChecks: failedChecks,
	}

	return report
}

// StartPeriodicChecks starts periodic health checks
func (a *DefaultHealthAggregator) StartPeriodicChecks(ctx context.Context, interval time.Duration) {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return
	}
	a.running = true
	a.stopChan = make(chan struct{})
	a.mu.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-a.stopChan:
				return
			case <-ticker.C:
				// Run health checks in background
				go func() {
					checkCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					a.CheckAll(checkCtx)
				}()
			}
		}
	}()
}

// StopPeriodicChecks stops periodic health checks
func (a *DefaultHealthAggregator) StopPeriodicChecks() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.running {
		return
	}

	a.running = false
	close(a.stopChan)
}

// GetChecker returns a health checker by name
func (a *DefaultHealthAggregator) GetChecker(name string) HealthChecker {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.checkers[name]
}

// ListCheckers returns a list of all checker names
func (a *DefaultHealthAggregator) ListCheckers() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	names := make([]string, 0, len(a.checkers))
	for name := range a.checkers {
		names = append(names, name)
	}
	return names
}

// Common health checkers

// DatabasePingChecker checks database connectivity
type DatabasePingChecker struct {
	*BasicHealthChecker
}

// NewDatabasePingChecker creates a database health checker
func NewDatabasePingChecker(name string, pingFunc func(ctx context.Context) error, options ...HealthCheckerOption) *DatabasePingChecker {
	return &DatabasePingChecker{
		BasicHealthChecker: NewBasicHealthChecker(name, pingFunc, options...),
	}
}

// RedisHealthChecker checks Redis connectivity
type RedisHealthChecker struct {
	*BasicHealthChecker
}

// NewRedisHealthChecker creates a Redis health checker
func NewRedisHealthChecker(name string, pingFunc func(ctx context.Context) error, options ...HealthCheckerOption) *RedisHealthChecker {
	return &RedisHealthChecker{
		BasicHealthChecker: NewBasicHealthChecker(name, pingFunc, options...),
	}
}

// HTTPHealthChecker checks HTTP endpoint health
type HTTPHealthChecker struct {
	*BasicHealthChecker
	url        string
	method     string
	headers    map[string]string
	statusCode int
}

// NewHTTPHealthChecker creates an HTTP health checker
func NewHTTPHealthChecker(name, url string, options ...HTTPHealthCheckerOption) *HTTPHealthChecker {
	checker := &HTTPHealthChecker{
		url:        url,
		method:     "GET",
		headers:    make(map[string]string),
		statusCode: 200,
	}

	for _, option := range options {
		option(checker)
	}

	checkFunc := func(ctx context.Context) error {
		client := &http.Client{}
		req, err := http.NewRequestWithContext(ctx, checker.method, checker.url, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		for k, v := range checker.headers {
			req.Header.Set(k, v)
		}

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("failed to make request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != checker.statusCode {
			return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		}

		return nil
	}

	checker.BasicHealthChecker = NewBasicHealthChecker(name, checkFunc)
	return checker
}

// HTTPHealthCheckerOption configures an HTTP health checker
type HTTPHealthCheckerOption func(*HTTPHealthChecker)

// WithHTTPMethod sets the HTTP method
func WithHTTPMethod(method string) HTTPHealthCheckerOption {
	return func(c *HTTPHealthChecker) {
		c.method = method
	}
}

// WithHTTPHeaders sets HTTP headers
func WithHTTPHeaders(headers map[string]string) HTTPHealthCheckerOption {
	return func(c *HTTPHealthChecker) {
		for k, v := range headers {
			c.headers[k] = v
		}
	}
}

// WithExpectedStatusCode sets the expected status code
func WithExpectedStatusCode(statusCode int) HTTPHealthCheckerOption {
	return func(c *HTTPHealthChecker) {
		c.statusCode = statusCode
	}
}

// DiskSpaceHealthChecker checks disk space
type DiskSpaceHealthChecker struct {
	*BasicHealthChecker
	path           string
	minFreeBytes   int64
	minFreePercent float64
}

// NewDiskSpaceHealthChecker creates a disk space health checker
func NewDiskSpaceHealthChecker(name, path string, minFreeBytes int64, minFreePercent float64, options ...HealthCheckerOption) *DiskSpaceHealthChecker {
	checker := &DiskSpaceHealthChecker{
		path:           path,
		minFreeBytes:   minFreeBytes,
		minFreePercent: minFreePercent,
	}

	checkFunc := func(ctx context.Context) error {
		// Laravel-style implementation using syscall.Statfs
		// Get filesystem statistics
		var stat syscall.Statfs_t
		if err := syscall.Statfs(checker.path, &stat); err != nil {
			return fmt.Errorf("failed to get disk statistics: %w", err)
		}

		// Calculate available space
		blockSize := int64(stat.Bsize)
		totalBlocks := int64(stat.Blocks)
		freeBlocks := int64(stat.Bfree)
		availableBlocks := int64(stat.Bavail) // Available to non-superuser

		totalBytes := totalBlocks * blockSize
		freeBytes := freeBlocks * blockSize
		availableBytes := availableBlocks * blockSize

		// Calculate percentage free
		freePercent := float64(availableBytes) / float64(totalBytes) * 100

		// Check if we meet the minimum requirements
		if availableBytes < checker.minFreeBytes {
			return fmt.Errorf("available disk space (%d bytes) is below minimum threshold (%d bytes)",
				availableBytes, checker.minFreeBytes)
		}

		if freePercent < checker.minFreePercent {
			return fmt.Errorf("available disk space percentage (%.2f%%) is below minimum threshold (%.2f%%)",
				freePercent, checker.minFreePercent)
		}

		// Add disk usage information to metadata
		checker.mu.Lock()
		if checker.metadata == nil {
			checker.metadata = make(map[string]interface{})
		}
		checker.metadata["total_bytes"] = totalBytes
		checker.metadata["free_bytes"] = freeBytes
		checker.metadata["available_bytes"] = availableBytes
		checker.metadata["free_percent"] = freePercent
		checker.metadata["filesystem_type"] = getFSType(stat.Type)
		checker.metadata["inodes_total"] = stat.Files
		checker.metadata["inodes_free"] = stat.Ffree
		checker.metadata["mount_path"] = checker.path
		checker.mu.Unlock()

		return nil
	}

	checker.BasicHealthChecker = NewBasicHealthChecker(name, checkFunc, options...)
	return checker
}

// getFSType returns a string representation of the filesystem type
func getFSType(fsType int64) string {
	// Map common filesystem types
	// These constants are platform-specific, so we're using common values
	// In a real implementation, you'd use the proper constants for your platform
	switch fsType {
	case 0xEF53: // EXT4_SUPER_MAGIC
		return "ext4"
	case 0x58465342: // XFS_SUPER_MAGIC
		return "xfs"
	case 0x01021994: // TMPFS_MAGIC
		return "tmpfs"
	case 0x65735546: // FUSE_SUPER_MAGIC
		return "fuse"
	case 0x9123683E: // BTRFS_SUPER_MAGIC
		return "btrfs"
	case 0x2FC12FC1: // ZFS_SUPER_MAGIC
		return "zfs"
	case 0x137F: // PROC_SUPER_MAGIC
		return "procfs"
	case 0x62656572: // SYSFS_MAGIC
		return "sysfs"
	default:
		return fmt.Sprintf("unknown(%x)", fsType)
	}
}

// MemoryHealthChecker checks memory usage
type MemoryHealthChecker struct {
	*BasicHealthChecker
	maxMemoryBytes   int64
	maxMemoryPercent float64
}

// NewMemoryHealthChecker creates a memory health checker
func NewMemoryHealthChecker(name string, maxMemoryBytes int64, maxMemoryPercent float64, options ...HealthCheckerOption) *MemoryHealthChecker {
	checker := &MemoryHealthChecker{
		maxMemoryBytes:   maxMemoryBytes,
		maxMemoryPercent: maxMemoryPercent,
	}

	checkFunc := func(ctx context.Context) error {
		// Laravel-style memory health check implementation
		// Get memory statistics for this process
		var memStats runtime.MemStats
		runtime.ReadMemStats(&memStats)

		// Get system memory information
		totalMemory, freeMemory, err := getSystemMemoryInfo()
		if err != nil {
			return fmt.Errorf("failed to get system memory info: %w", err)
		}

		// Calculate memory usage
		usedMemory := memStats.Alloc
		usedMemoryPercent := float64(usedMemory) / float64(totalMemory) * 100

		// Check if we exceed the maximum memory limits
		if checker.maxMemoryBytes > 0 && usedMemory > uint64(checker.maxMemoryBytes) {
			return fmt.Errorf("memory usage (%d bytes) exceeds maximum threshold (%d bytes)",
				usedMemory, checker.maxMemoryBytes)
		}

		if checker.maxMemoryPercent > 0 && usedMemoryPercent > checker.maxMemoryPercent {
			return fmt.Errorf("memory usage percentage (%.2f%%) exceeds maximum threshold (%.2f%%)",
				usedMemoryPercent, checker.maxMemoryPercent)
		}

		// Add memory usage information to metadata
		checker.mu.Lock()
		if checker.metadata == nil {
			checker.metadata = make(map[string]interface{})
		}
		checker.metadata["total_memory"] = totalMemory
		checker.metadata["free_memory"] = freeMemory
		checker.metadata["used_memory"] = usedMemory
		checker.metadata["used_memory_percent"] = usedMemoryPercent
		checker.metadata["heap_alloc"] = memStats.HeapAlloc
		checker.metadata["heap_sys"] = memStats.HeapSys
		checker.metadata["heap_idle"] = memStats.HeapIdle
		checker.metadata["heap_released"] = memStats.HeapReleased
		checker.metadata["heap_objects"] = memStats.HeapObjects
		checker.metadata["num_gc"] = memStats.NumGC
		checker.metadata["next_gc"] = memStats.NextGC

		// Add Laravel-style memory metrics
		checker.metadata["memory_limit"] = checker.maxMemoryBytes
		checker.metadata["memory_limit_percent"] = checker.maxMemoryPercent
		checker.metadata["memory_usage_trend"] = getMemoryUsageTrend(usedMemoryPercent)
		checker.metadata["gc_pause_total"] = memStats.PauseTotalNs
		checker.metadata["gc_pause_avg"] = getAverageGCPause(&memStats)
		checker.metadata["memory_pressure"] = getMemoryPressureLevel(usedMemoryPercent)
		checker.mu.Unlock()

		return nil
	}

	checker.BasicHealthChecker = NewBasicHealthChecker(name, checkFunc, options...)
	return checker
}

// getMemoryUsageTrend returns a trend indicator for memory usage
func getMemoryUsageTrend(usagePercent float64) string {
	// This would normally compare to historical data
	// For now, use thresholds
	if usagePercent > 90 {
		return "critical"
	} else if usagePercent > 75 {
		return "high"
	} else if usagePercent > 50 {
		return "moderate"
	} else {
		return "normal"
	}
}

// getAverageGCPause calculates the average GC pause time
func getAverageGCPause(memStats *runtime.MemStats) float64 {
	if memStats.NumGC == 0 {
		return 0
	}

	// Get the most recent GC pauses (up to 256)
	var totalPause uint64
	numPauses := memStats.NumGC
	if numPauses > 255 {
		numPauses = 255
	}

	for i := uint32(0); i < numPauses; i++ {
		totalPause += memStats.PauseNs[(memStats.NumGC+255-i)%256]
	}

	return float64(totalPause) / float64(numPauses) / 1000000 // Convert to ms
}

// getMemoryPressureLevel determines the memory pressure level
func getMemoryPressureLevel(usagePercent float64) string {
	if usagePercent > 95 {
		return "extreme"
	} else if usagePercent > 85 {
		return "high"
	} else if usagePercent > 70 {
		return "moderate"
	} else if usagePercent > 50 {
		return "normal"
	} else {
		return "low"
	}
}

// getSystemMemoryInfo gets system memory information
func getSystemMemoryInfo() (total uint64, free uint64, err error) {
	// This implementation is Linux-specific
	// For a cross-platform solution, consider using a library like gopsutil

	// Read /proc/meminfo
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}

	// Parse the file content
	memInfo := string(data)
	lines := strings.Split(memInfo, "\n")

	// Extract total and free memory
	var totalKB, freeKB uint64

	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				totalKB, _ = strconv.ParseUint(fields[1], 10, 64)
			}
		} else if strings.HasPrefix(line, "MemFree:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				freeKB, _ = strconv.ParseUint(fields[1], 10, 64)
			}
		}
	}

	// Convert from KB to bytes
	return totalKB * 1024, freeKB * 1024, nil
}

// HealthHandler provides HTTP handlers for health checks
type HealthHandler struct {
	aggregator HealthAggregator
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(aggregator HealthAggregator) *HealthHandler {
	return &HealthHandler{
		aggregator: aggregator,
	}
}

// HealthCheck handles GET /health
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	report := h.aggregator.CheckAll(ctx)

	statusCode := http.StatusOK
	if report.Status == HealthStatusUnhealthy {
		statusCode = http.StatusServiceUnavailable
	} else if report.Status == HealthStatusDegraded {
		statusCode = http.StatusPartialContent
	}

	c.JSON(statusCode, report)
}

// LivenessCheck handles GET /health/live
func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now(),
		"message":   "Application is running",
	})
}

// ReadinessCheck handles GET /health/ready
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	ctx := c.Request.Context()
	report := h.aggregator.CheckAll(ctx)

	// Only consider critical checks for readiness
	ready := true
	for _, check := range report.Checks {
		if checker := h.aggregator.GetChecker(check.Name); checker != nil && checker.Critical() {
			if check.Status == HealthStatusUnhealthy {
				ready = false
				break
			}
		}
	}

	statusCode := http.StatusOK
	if !ready {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, gin.H{
		"status":    map[bool]string{true: "ready", false: "not ready"}[ready],
		"timestamp": time.Now(),
		"checks":    report.Checks,
	})
}

// RegisterHealthRoutes registers health check routes
func (h *HealthHandler) RegisterHealthRoutes(router *gin.Engine) {
	health := router.Group("/health")
	{
		health.GET("", h.HealthCheck)
		health.GET("/live", h.LivenessCheck)
		health.GET("/ready", h.ReadinessCheck)
	}
}
