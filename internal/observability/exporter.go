package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// LogRecord represents a log record in a span (alias for LogEntry)
type LogRecord = LogEntry

// BasicSpan represents a basic span implementation (alias for basicSpan)
type BasicSpan = basicSpan

// ExporterConfig configures span exporters
type ExporterConfig struct {
	Type     string            `json:"type" yaml:"type"`
	Endpoint string            `json:"endpoint" yaml:"endpoint"`
	Headers  map[string]string `json:"headers" yaml:"headers"`
	Timeout  time.Duration     `json:"timeout" yaml:"timeout"`
	FilePath string            `json:"file_path" yaml:"file_path"`
}

// SpanExporter exports spans to external systems
type SpanExporter interface {
	ExportSpans(ctx context.Context, spans []SpanData) error
	Shutdown(ctx context.Context) error
	GetStats() map[string]interface{}
}

// SpanData represents span data for export
type SpanData struct {
	TraceID       string                 `json:"trace_id"`
	SpanID        string                 `json:"span_id"`
	ParentSpanID  string                 `json:"parent_span_id,omitempty"`
	OperationName string                 `json:"operation_name"`
	StartTime     time.Time              `json:"start_time"`
	EndTime       time.Time              `json:"end_time"`
	Duration      time.Duration          `json:"duration"`
	Tags          map[string]interface{} `json:"tags"`
	Logs          []LogRecord            `json:"logs"`
	Status        SpanStatus             `json:"status"`
	Kind          SpanKind               `json:"kind"`
	Resource      map[string]interface{} `json:"resource"`
}

// SpanStatus represents the status of a span
type SpanStatus struct {
	Code    SpanStatusCode `json:"code"`
	Message string         `json:"message"`
}

// SpanStatusCode represents span status codes
type SpanStatusCode int

const (
	SpanStatusCodeUnset SpanStatusCode = iota
	SpanStatusCodeOk
	SpanStatusCodeError
)

// SpanKind represents the kind of span
type SpanKind int

const (
	SpanKindUnspecified SpanKind = iota
	SpanKindInternal
	SpanKindServer
	SpanKindClient
	SpanKindProducer
	SpanKindConsumer
)

// SpanProcessor processes spans before export
type SpanProcessor interface {
	OnStart(ctx context.Context, span Span)
	OnEnd(span Span)
	Shutdown(ctx context.Context) error
	ForceFlush(ctx context.Context) error
}

// BatchSpanProcessor batches spans before export
type BatchSpanProcessor struct {
	exporter SpanExporter
	config   BatchSpanProcessorConfig
	spans    []SpanData
	timer    *time.Timer
	stopCh   chan struct{}
	flushCh  chan chan error
	mutex    sync.Mutex
	dropped  int64
	exported int64
}

// BatchSpanProcessorConfig configures the batch span processor
type BatchSpanProcessorConfig struct {
	BatchTimeout time.Duration
	BatchSize    int
	MaxQueueSize int
}

// NewBatchSpanProcessor creates a new batch span processor
func NewBatchSpanProcessor(exporter SpanExporter, config BatchSpanProcessorConfig) *BatchSpanProcessor {
	if config.BatchTimeout == 0 {
		config.BatchTimeout = 5 * time.Second
	}
	if config.BatchSize == 0 {
		config.BatchSize = 100
	}
	if config.MaxQueueSize == 0 {
		config.MaxQueueSize = 1000
	}

	processor := &BatchSpanProcessor{
		exporter: exporter,
		config:   config,
		spans:    make([]SpanData, 0, config.BatchSize),
		stopCh:   make(chan struct{}),
		flushCh:  make(chan chan error),
	}

	go processor.run()
	return processor
}

// OnStart is called when a span starts
func (p *BatchSpanProcessor) OnStart(ctx context.Context, span Span) {
	// No-op for batch processor
}

// OnEnd is called when a span ends
func (p *BatchSpanProcessor) OnEnd(span Span) {
	basicSpan, ok := span.(*BasicSpan)
	if !ok {
		return
	}

	spanData := p.convertSpanToData(basicSpan)

	p.mutex.Lock()
	defer p.mutex.Unlock()

	if len(p.spans) >= p.config.MaxQueueSize {
		p.dropped++
		return
	}

	p.spans = append(p.spans, spanData)

	if len(p.spans) >= p.config.BatchSize {
		p.flushLocked()
	} else if p.timer == nil {
		p.timer = time.AfterFunc(p.config.BatchTimeout, func() {
			p.mutex.Lock()
			defer p.mutex.Unlock()
			p.flushLocked()
		})
	}
}

// Shutdown shuts down the processor
func (p *BatchSpanProcessor) Shutdown(ctx context.Context) error {
	close(p.stopCh)

	// Flush remaining spans
	p.mutex.Lock()
	if len(p.spans) > 0 {
		spans := make([]SpanData, len(p.spans))
		copy(spans, p.spans)
		p.spans = p.spans[:0]
		p.mutex.Unlock()

		if err := p.exporter.ExportSpans(ctx, spans); err != nil {
			return err
		}
	} else {
		p.mutex.Unlock()
	}

	return p.exporter.Shutdown(ctx)
}

// ForceFlush forces a flush of pending spans
func (p *BatchSpanProcessor) ForceFlush(ctx context.Context) error {
	errCh := make(chan error, 1)

	select {
	case p.flushCh <- errCh:
		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *BatchSpanProcessor) run() {
	for {
		select {
		case <-p.stopCh:
			return
		case errCh := <-p.flushCh:
			p.mutex.Lock()
			err := p.flushLocked()
			p.mutex.Unlock()
			errCh <- err
		}
	}
}

func (p *BatchSpanProcessor) flushLocked() error {
	if len(p.spans) == 0 {
		return nil
	}

	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}

	spans := make([]SpanData, len(p.spans))
	copy(spans, p.spans)
	p.spans = p.spans[:0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := p.exporter.ExportSpans(ctx, spans); err != nil {
		return err
	}

	p.exported += int64(len(spans))
	return nil
}

func (p *BatchSpanProcessor) convertSpanToData(span *BasicSpan) SpanData {
	span.mutex.RLock()
	defer span.mutex.RUnlock()

	// Copy tags
	tags := make(map[string]interface{})
	for k, v := range span.tags {
		tags[k] = v
	}

	// Copy logs
	logs := make([]LogEntry, len(span.logs))
	copy(logs, span.logs)

	duration := span.finishTime.Sub(span.startTime)

	return SpanData{
		TraceID:       span.context.TraceID(),
		SpanID:        span.context.SpanID(),
		ParentSpanID:  span.context.ParentSpanID(),
		OperationName: span.operationName,
		StartTime:     span.startTime,
		EndTime:       span.finishTime,
		Duration:      duration,
		Tags:          tags,
		Logs:          logs,
		Status:        span.status,
		Kind:          span.kind,
		Resource:      make(map[string]interface{}),
	}
}

// ConsoleExporter exports spans to console
type ConsoleExporter struct {
	writer io.Writer
	mutex  sync.Mutex
	count  int64
}

// NewConsoleExporter creates a new console exporter
func NewConsoleExporter(writer io.Writer) *ConsoleExporter {
	if writer == nil {
		writer = os.Stdout
	}

	return &ConsoleExporter{
		writer: writer,
	}
}

// ExportSpans exports spans to console
func (e *ConsoleExporter) ExportSpans(ctx context.Context, spans []SpanData) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	for _, span := range spans {
		data, err := json.MarshalIndent(span, "", "  ")
		if err != nil {
			return err
		}

		fmt.Fprintf(e.writer, "Span: %s\n", string(data))
		e.count++
	}

	return nil
}

// Shutdown shuts down the exporter
func (e *ConsoleExporter) Shutdown(ctx context.Context) error {
	return nil
}

// GetStats returns exporter statistics
func (e *ConsoleExporter) GetStats() map[string]interface{} {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	return map[string]interface{}{
		"type":     "console",
		"exported": e.count,
	}
}

// FileExporter exports spans to a file
type FileExporter struct {
	file   *os.File
	writer io.Writer
	mutex  sync.Mutex
	count  int64
}

// NewFileExporter creates a new file exporter
func NewFileExporter(filename string) (*FileExporter, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return &FileExporter{
		file:   file,
		writer: file,
	}, nil
}

// ExportSpans exports spans to file
func (e *FileExporter) ExportSpans(ctx context.Context, spans []SpanData) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	for _, span := range spans {
		data, err := json.Marshal(span)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintf(e.writer, "%s\n", string(data)); err != nil {
			return err
		}

		e.count++
	}

	return nil
}

// Shutdown shuts down the exporter
func (e *FileExporter) Shutdown(ctx context.Context) error {
	if e.file != nil {
		return e.file.Close()
	}
	return nil
}

// GetStats returns exporter statistics
func (e *FileExporter) GetStats() map[string]interface{} {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	return map[string]interface{}{
		"type":     "file",
		"exported": e.count,
	}
}

// HTTPExporter exports spans via HTTP
type HTTPExporter struct {
	client   *http.Client
	endpoint string
	headers  map[string]string
	mutex    sync.Mutex
	count    int64
	errors   int64
}

// NewHTTPExporter creates a new HTTP exporter
func NewHTTPExporter(endpoint string, headers map[string]string) *HTTPExporter {
	return &HTTPExporter{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		endpoint: endpoint,
		headers:  headers,
	}
}

// ExportSpans exports spans via HTTP
func (e *HTTPExporter) ExportSpans(ctx context.Context, spans []SpanData) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	data, err := json.Marshal(spans)
	if err != nil {
		e.errors++
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.endpoint, strings.NewReader(string(data)))
	if err != nil {
		e.errors++
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	for key, value := range e.headers {
		req.Header.Set(key, value)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		e.errors++
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		e.errors++
		return fmt.Errorf("HTTP export failed with status %d", resp.StatusCode)
	}

	e.count += int64(len(spans))
	return nil
}

// Shutdown shuts down the exporter
func (e *HTTPExporter) Shutdown(ctx context.Context) error {
	return nil
}

// GetStats returns exporter statistics
func (e *HTTPExporter) GetStats() map[string]interface{} {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	return map[string]interface{}{
		"type":     "http",
		"endpoint": e.endpoint,
		"exported": e.count,
		"errors":   e.errors,
	}
}

// MultiExporter exports to multiple exporters
type MultiExporter struct {
	exporters []SpanExporter
	mutex     sync.RWMutex
}

// NewMultiExporter creates a new multi-exporter
func NewMultiExporter(exporters ...SpanExporter) *MultiExporter {
	return &MultiExporter{
		exporters: exporters,
	}
}

// ExportSpans exports spans to all exporters
func (e *MultiExporter) ExportSpans(ctx context.Context, spans []SpanData) error {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	var lastErr error
	for _, exporter := range e.exporters {
		if err := exporter.ExportSpans(ctx, spans); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// Shutdown shuts down all exporters
func (e *MultiExporter) Shutdown(ctx context.Context) error {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	var lastErr error
	for _, exporter := range e.exporters {
		if err := exporter.Shutdown(ctx); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// GetStats returns statistics from all exporters
func (e *MultiExporter) GetStats() map[string]interface{} {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	stats := map[string]interface{}{
		"type":      "multi",
		"exporters": make([]map[string]interface{}, len(e.exporters)),
	}

	for i, exporter := range e.exporters {
		stats["exporters"].([]map[string]interface{})[i] = exporter.GetStats()
	}

	return stats
}

// NewSpanExporter creates a span exporter based on configuration
func NewSpanExporter(config ExporterConfig) (SpanExporter, error) {
	switch config.Type {
	case "console":
		return NewConsoleExporter(nil), nil
	case "file":
		filename := config.Endpoint
		if filename == "" {
			filename = "traces.log"
		}
		return NewFileExporter(filename)
	case "http":
		return NewHTTPExporter(config.Endpoint, config.Headers), nil
	case "noop":
		return &NoopExporter{}, nil
	default:
		return NewConsoleExporter(nil), nil
	}
}

// NoopExporter does nothing
type NoopExporter struct{}

// ExportSpans does nothing
func (e *NoopExporter) ExportSpans(ctx context.Context, spans []SpanData) error {
	return nil
}

// Shutdown does nothing
func (e *NoopExporter) Shutdown(ctx context.Context) error {
	return nil
}

// GetStats returns empty statistics
func (e *NoopExporter) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"type": "noop",
	}
}
