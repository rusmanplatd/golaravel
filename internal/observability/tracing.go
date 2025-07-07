package observability

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// Tracer defines the interface for distributed tracing
type Tracer interface {
	// StartSpan starts a new span
	StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (Span, context.Context)

	// Extract extracts span context from a carrier
	Extract(format interface{}, carrier interface{}) (SpanContext, error)

	// Inject injects span context into a carrier
	Inject(ctx SpanContext, format interface{}, carrier interface{}) error

	// Close closes the tracer
	Close() error
}

// Span represents a single operation within a trace
type Span interface {
	// Context returns the span context
	Context() SpanContext

	// SetTag sets a tag on the span
	SetTag(key string, value interface{}) Span

	// SetBaggageItem sets a baggage item
	SetBaggageItem(key, value string) Span

	// GetBaggageItem gets a baggage item
	GetBaggageItem(key string) string

	// LogFields logs structured data
	LogFields(fields ...LogField) Span

	// LogKV logs key-value pairs
	LogKV(alternatingKeyValues ...interface{}) Span

	// SetOperationName sets the operation name
	SetOperationName(operationName string) Span

	// Finish finishes the span
	Finish()

	// FinishWithOptions finishes the span with options
	FinishWithOptions(opts FinishOptions)
}

// SpanContext represents the context of a span
type SpanContext interface {
	// TraceID returns the trace ID
	TraceID() string

	// SpanID returns the span ID
	SpanID() string

	// ParentSpanID returns the parent span ID
	ParentSpanID() string

	// IsSampled returns whether the span is sampled
	IsSampled() bool

	// Baggage returns the baggage
	Baggage() map[string]string

	// Clone creates a copy of the span context
	Clone() SpanContext
}

// SpanOption configures span creation
type SpanOption interface {
	Apply(*SpanOptions)
}

// SpanOptions contains options for span creation
type SpanOptions struct {
	References   []SpanReference
	Tags         map[string]interface{}
	StartTime    time.Time
	IgnoreGlobal bool
}

// SpanReference represents a reference to another span
type SpanReference struct {
	Type              SpanReferenceType
	ReferencedContext SpanContext
}

// SpanReferenceType represents the type of span reference
type SpanReferenceType int

const (
	ChildOfRef SpanReferenceType = iota
	FollowsFromRef
)

// LogField represents a log field
type LogField struct {
	Key   string
	Value interface{}
}

// FinishOptions contains options for finishing a span
type FinishOptions struct {
	FinishTime time.Time
}

// SpanKind represents the kind of span
type SpanKind int

const (
	SpanKindInternal SpanKind = iota
	SpanKindServer
	SpanKindClient
	SpanKindProducer
	SpanKindConsumer
)

// SpanStatus represents the status of a span
type SpanStatus struct {
	Code    SpanStatusCode
	Message string
}

// SpanStatusCode represents the status code of a span
type SpanStatusCode int

const (
	SpanStatusCodeUnset SpanStatusCode = iota
	SpanStatusCodeOk
	SpanStatusCodeError
)

// TracingConfig represents tracing configuration
type TracingConfig struct {
	Enabled        bool              `json:"enabled" yaml:"enabled"`
	ServiceName    string            `json:"service_name" yaml:"service_name"`
	ServiceVersion string            `json:"service_version" yaml:"service_version"`
	Environment    string            `json:"environment" yaml:"environment"`
	Sampler        SamplerConfig     `json:"sampler" yaml:"sampler"`
	Exporter       ExporterConfig    `json:"exporter" yaml:"exporter"`
	Resource       map[string]string `json:"resource" yaml:"resource"`
	Propagation    PropagationConfig `json:"propagation" yaml:"propagation"`
}

// SamplerConfig represents sampler configuration
type SamplerConfig struct {
	Type      string  `json:"type" yaml:"type"`
	Rate      float64 `json:"rate" yaml:"rate"`
	MaxTraces int     `json:"max_traces" yaml:"max_traces"`
}

// ExporterConfig represents exporter configuration
type ExporterConfig struct {
	Type      string            `json:"type" yaml:"type"`
	Endpoint  string            `json:"endpoint" yaml:"endpoint"`
	Headers   map[string]string `json:"headers" yaml:"headers"`
	Timeout   time.Duration     `json:"timeout" yaml:"timeout"`
	BatchSize int               `json:"batch_size" yaml:"batch_size"`
}

// PropagationConfig represents propagation configuration
type PropagationConfig struct {
	Formats []string `json:"formats" yaml:"formats"`
}

// BasicTracer implements a basic tracer
type BasicTracer struct {
	config    TracingConfig
	sampler   Sampler
	exporter  SpanExporter
	processor SpanProcessor
	resource  map[string]string
	mutex     sync.RWMutex
}

// NewBasicTracer creates a new basic tracer
func NewBasicTracer(config TracingConfig) (*BasicTracer, error) {
	// Create sampler
	sampler, err := NewSampler(config.Sampler)
	if err != nil {
		return nil, fmt.Errorf("failed to create sampler: %w", err)
	}

	// Create exporter
	exporter, err := NewSpanExporter(config.Exporter)
	if err != nil {
		return nil, fmt.Errorf("failed to create exporter: %w", err)
	}

	// Create processor
	processor := NewBatchSpanProcessor(exporter, BatchSpanProcessorOptions{
		BatchSize:    config.Exporter.BatchSize,
		BatchTimeout: config.Exporter.Timeout,
	})

	// Set up resource attributes
	resource := make(map[string]string)
	resource["service.name"] = config.ServiceName
	resource["service.version"] = config.ServiceVersion
	resource["service.environment"] = config.Environment

	// Add custom resource attributes
	for k, v := range config.Resource {
		resource[k] = v
	}

	return &BasicTracer{
		config:    config,
		sampler:   sampler,
		exporter:  exporter,
		processor: processor,
		resource:  resource,
	}, nil
}

// StartSpan starts a new span
func (t *BasicTracer) StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (Span, context.Context) {
	options := &SpanOptions{
		Tags:      make(map[string]interface{}),
		StartTime: time.Now(),
	}

	for _, opt := range opts {
		opt.Apply(options)
	}

	// Generate span ID
	spanID := ulid.Make().String()

	// Get parent context
	var parentSpanCtx SpanContext
	var traceID string

	if len(options.References) > 0 {
		parentSpanCtx = options.References[0].ReferencedContext
		traceID = parentSpanCtx.TraceID()
	} else if spanCtx := SpanFromContext(ctx); spanCtx != nil {
		parentSpanCtx = spanCtx.Context()
		traceID = parentSpanCtx.TraceID()
	} else {
		traceID = ulid.Make().String()
	}

	// Create span context
	spanCtx := &basicSpanContext{
		traceID:      traceID,
		spanID:       spanID,
		parentSpanID: getParentSpanID(parentSpanCtx),
		sampled: t.sampler.ShouldSample(SamplingParameters{
			TraceID:       traceID,
			SpanID:        spanID,
			OperationName: operationName,
			Tags:          options.Tags,
		}),
		baggage: make(map[string]string),
	}

	// Copy baggage from parent
	if parentSpanCtx != nil {
		for k, v := range parentSpanCtx.Baggage() {
			spanCtx.baggage[k] = v
		}
	}

	// Create span
	span := &basicSpan{
		tracer:        t,
		context:       spanCtx,
		operationName: operationName,
		startTime:     options.StartTime,
		tags:          make(map[string]interface{}),
		logs:          make([]LogEntry, 0),
		finished:      false,
	}

	// Set initial tags
	for k, v := range options.Tags {
		span.tags[k] = v
	}

	// Set resource tags
	for k, v := range t.resource {
		span.tags[k] = v
	}

	// Create new context with span
	newCtx := ContextWithSpan(ctx, span)

	return span, newCtx
}

// Extract extracts span context from a carrier
func (t *BasicTracer) Extract(format interface{}, carrier interface{}) (SpanContext, error) {
	switch format {
	case HTTPHeadersFormat:
		if headers, ok := carrier.(http.Header); ok {
			return t.extractFromHTTPHeaders(headers)
		}
		return nil, fmt.Errorf("invalid carrier type for HTTP headers format")
	case BinaryFormat:
		if data, ok := carrier.([]byte); ok {
			return t.extractFromBinary(data)
		}
		return nil, fmt.Errorf("invalid carrier type for binary format")
	default:
		return nil, fmt.Errorf("unsupported format: %v", format)
	}
}

// Inject injects span context into a carrier
func (t *BasicTracer) Inject(ctx SpanContext, format interface{}, carrier interface{}) error {
	switch format {
	case HTTPHeadersFormat:
		if headers, ok := carrier.(http.Header); ok {
			return t.injectIntoHTTPHeaders(ctx, headers)
		}
		return fmt.Errorf("invalid carrier type for HTTP headers format")
	case BinaryFormat:
		if writer, ok := carrier.(BinaryWriter); ok {
			return t.injectIntoBinary(ctx, writer)
		}
		return fmt.Errorf("invalid carrier type for binary format")
	default:
		return fmt.Errorf("unsupported format: %v", format)
	}
}

// Close closes the tracer
func (t *BasicTracer) Close() error {
	if t.processor != nil {
		return t.processor.Shutdown(context.Background())
	}
	return nil
}

// extractFromHTTPHeaders extracts span context from HTTP headers
func (t *BasicTracer) extractFromHTTPHeaders(headers http.Header) (SpanContext, error) {
	traceID := headers.Get("X-Trace-Id")
	spanID := headers.Get("X-Span-Id")
	parentSpanID := headers.Get("X-Parent-Span-Id")
	sampled := headers.Get("X-Sampled") == "1"

	if traceID == "" || spanID == "" {
		return nil, fmt.Errorf("missing required headers")
	}

	baggage := make(map[string]string)
	for key, values := range headers {
		if len(key) > 10 && key[:10] == "X-Baggage-" {
			if len(values) > 0 {
				baggage[key[10:]] = values[0]
			}
		}
	}

	return &basicSpanContext{
		traceID:      traceID,
		spanID:       spanID,
		parentSpanID: parentSpanID,
		sampled:      sampled,
		baggage:      baggage,
	}, nil
}

// injectIntoHTTPHeaders injects span context into HTTP headers
func (t *BasicTracer) injectIntoHTTPHeaders(ctx SpanContext, headers http.Header) error {
	headers.Set("X-Trace-Id", ctx.TraceID())
	headers.Set("X-Span-Id", ctx.SpanID())
	if ctx.ParentSpanID() != "" {
		headers.Set("X-Parent-Span-Id", ctx.ParentSpanID())
	}
	if ctx.IsSampled() {
		headers.Set("X-Sampled", "1")
	} else {
		headers.Set("X-Sampled", "0")
	}

	for key, value := range ctx.Baggage() {
		headers.Set("X-Baggage-"+key, value)
	}

	return nil
}

// extractFromBinary extracts span context from binary data
func (t *BasicTracer) extractFromBinary(data []byte) (SpanContext, error) {
	if len(data) < 32 {
		return nil, fmt.Errorf("binary data too short")
	}

	traceID := hex.EncodeToString(data[0:16])
	spanID := hex.EncodeToString(data[16:32])

	sampled := false
	if len(data) > 32 {
		sampled = data[32] == 1
	}

	return &basicSpanContext{
		traceID:      traceID,
		spanID:       spanID,
		parentSpanID: "",
		sampled:      sampled,
		baggage:      make(map[string]string),
	}, nil
}

// injectIntoBinary injects span context into binary format
func (t *BasicTracer) injectIntoBinary(ctx SpanContext, writer BinaryWriter) error {
	traceIDBytes, err := hex.DecodeString(ctx.TraceID())
	if err != nil {
		return fmt.Errorf("invalid trace ID: %w", err)
	}

	spanIDBytes, err := hex.DecodeString(ctx.SpanID())
	if err != nil {
		return fmt.Errorf("invalid span ID: %w", err)
	}

	data := make([]byte, 33)
	copy(data[0:16], traceIDBytes)
	copy(data[16:32], spanIDBytes)

	if ctx.IsSampled() {
		data[32] = 1
	} else {
		data[32] = 0
	}

	return writer.Write(data)
}

// basicSpanContext implements SpanContext
type basicSpanContext struct {
	traceID      string
	spanID       string
	parentSpanID string
	sampled      bool
	baggage      map[string]string
	mutex        sync.RWMutex
}

func (c *basicSpanContext) TraceID() string      { return c.traceID }
func (c *basicSpanContext) SpanID() string       { return c.spanID }
func (c *basicSpanContext) ParentSpanID() string { return c.parentSpanID }
func (c *basicSpanContext) IsSampled() bool      { return c.sampled }

func (c *basicSpanContext) Baggage() map[string]string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	result := make(map[string]string)
	for k, v := range c.baggage {
		result[k] = v
	}
	return result
}

func (c *basicSpanContext) Clone() SpanContext {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	baggage := make(map[string]string)
	for k, v := range c.baggage {
		baggage[k] = v
	}

	return &basicSpanContext{
		traceID:      c.traceID,
		spanID:       c.spanID,
		parentSpanID: c.parentSpanID,
		sampled:      c.sampled,
		baggage:      baggage,
	}
}

// basicSpan implements Span
type basicSpan struct {
	tracer        *BasicTracer
	context       *basicSpanContext
	operationName string
	startTime     time.Time
	finishTime    time.Time
	tags          map[string]interface{}
	logs          []LogEntry
	status        SpanStatus
	kind          SpanKind
	finished      bool
	mutex         sync.RWMutex
}

// LogEntry represents a log entry in a span
type LogEntry struct {
	Timestamp time.Time
	Fields    []LogField
}

func (s *basicSpan) Context() SpanContext {
	return s.context
}

func (s *basicSpan) SetTag(key string, value interface{}) Span {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.tags[key] = value
	return s
}

func (s *basicSpan) SetBaggageItem(key, value string) Span {
	s.context.mutex.Lock()
	defer s.context.mutex.Unlock()

	s.context.baggage[key] = value
	return s
}

func (s *basicSpan) GetBaggageItem(key string) string {
	s.context.mutex.RLock()
	defer s.context.mutex.RUnlock()

	return s.context.baggage[key]
}

func (s *basicSpan) LogFields(fields ...LogField) Span {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.logs = append(s.logs, LogEntry{
		Timestamp: time.Now(),
		Fields:    fields,
	})
	return s
}

func (s *basicSpan) LogKV(alternatingKeyValues ...interface{}) Span {
	if len(alternatingKeyValues)%2 != 0 {
		return s
	}

	fields := make([]LogField, 0, len(alternatingKeyValues)/2)
	for i := 0; i < len(alternatingKeyValues); i += 2 {
		key, ok := alternatingKeyValues[i].(string)
		if !ok {
			continue
		}
		fields = append(fields, LogField{
			Key:   key,
			Value: alternatingKeyValues[i+1],
		})
	}

	return s.LogFields(fields...)
}

func (s *basicSpan) SetOperationName(operationName string) Span {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.operationName = operationName
	return s
}

func (s *basicSpan) Finish() {
	s.FinishWithOptions(FinishOptions{
		FinishTime: time.Now(),
	})
}

func (s *basicSpan) FinishWithOptions(opts FinishOptions) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.finished {
		return
	}

	s.finished = true
	s.finishTime = opts.FinishTime

	// Only process sampled spans
	if s.context.sampled {
		spanData := s.toSpanData()
		s.tracer.processor.OnEnd(spanData)
	}
}

// toSpanData converts the span to span data for export
func (s *basicSpan) toSpanData() SpanData {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Copy tags
	tags := make(map[string]interface{})
	for k, v := range s.tags {
		tags[k] = v
	}

	// Copy logs
	logs := make([]LogEntry, len(s.logs))
	copy(logs, s.logs)

	return SpanData{
		SpanContext:   s.context.Clone(),
		OperationName: s.operationName,
		StartTime:     s.startTime,
		FinishTime:    s.finishTime,
		Tags:          tags,
		Logs:          logs,
		Status:        s.status,
		Kind:          s.kind,
	}
}

// SpanData represents span data for export
type SpanData struct {
	SpanContext   SpanContext
	OperationName string
	StartTime     time.Time
	FinishTime    time.Time
	Tags          map[string]interface{}
	Logs          []LogEntry
	Status        SpanStatus
	Kind          SpanKind
}

// Propagation formats
var (
	HTTPHeadersFormat = "http_headers"
	BinaryFormat      = "binary"
)

// BinaryWriter interface for binary injection
type BinaryWriter interface {
	Write(data []byte) error
}

// Context helpers
type spanContextKey struct{}

// ContextWithSpan returns a new context with the span
func ContextWithSpan(ctx context.Context, span Span) context.Context {
	return context.WithValue(ctx, spanContextKey{}, span)
}

// SpanFromContext returns the span from the context
func SpanFromContext(ctx context.Context) Span {
	if span, ok := ctx.Value(spanContextKey{}).(Span); ok {
		return span
	}
	return nil
}

// Helper functions
func getParentSpanID(parentCtx SpanContext) string {
	if parentCtx != nil {
		return parentCtx.SpanID()
	}
	return ""
}

// Span option implementations
type childOfOption struct {
	spanContext SpanContext
}

func (c childOfOption) Apply(opts *SpanOptions) {
	opts.References = append(opts.References, SpanReference{
		Type:              ChildOfRef,
		ReferencedContext: c.spanContext,
	})
}

// ChildOf creates a child-of reference
func ChildOf(spanContext SpanContext) SpanOption {
	return childOfOption{spanContext: spanContext}
}

type followsFromOption struct {
	spanContext SpanContext
}

func (f followsFromOption) Apply(opts *SpanOptions) {
	opts.References = append(opts.References, SpanReference{
		Type:              FollowsFromRef,
		ReferencedContext: f.spanContext,
	})
}

// FollowsFrom creates a follows-from reference
func FollowsFrom(spanContext SpanContext) SpanOption {
	return followsFromOption{spanContext: spanContext}
}

type tagOption struct {
	key   string
	value interface{}
}

func (t tagOption) Apply(opts *SpanOptions) {
	opts.Tags[t.key] = t.value
}

// Tag sets a tag on the span
func Tag(key string, value interface{}) SpanOption {
	return tagOption{key: key, value: value}
}

type startTimeOption struct {
	startTime time.Time
}

func (s startTimeOption) Apply(opts *SpanOptions) {
	opts.StartTime = s.startTime
}

// StartTime sets the start time of the span
func StartTime(startTime time.Time) SpanOption {
	return startTimeOption{startTime: startTime}
}

// TracingManager manages distributed tracing
type TracingManager struct {
	config TracingConfig
	tracer Tracer
	mutex  sync.RWMutex
}

// NewTracingManager creates a new tracing manager
func NewTracingManager(config TracingConfig) (*TracingManager, error) {
	if !config.Enabled {
		return &TracingManager{
			config: config,
			tracer: &NoopTracer{},
		}, nil
	}

	tracer, err := NewBasicTracer(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create tracer: %w", err)
	}

	return &TracingManager{
		config: config,
		tracer: tracer,
	}, nil
}

// GetTracer returns the tracer
func (m *TracingManager) GetTracer() Tracer {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return m.tracer
}

// StartSpan starts a new span
func (m *TracingManager) StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (Span, context.Context) {
	return m.tracer.StartSpan(ctx, operationName, opts...)
}

// StartHTTPServerSpan starts a span for an HTTP server request
func (m *TracingManager) StartHTTPServerSpan(ctx context.Context, r *http.Request) (Span, context.Context) {
	// Try to extract parent context from headers
	spanCtx, _ := m.tracer.Extract(HTTPHeadersFormat, r.Header)

	var opts []SpanOption
	if spanCtx != nil {
		opts = append(opts, ChildOf(spanCtx))
	}

	opts = append(opts,
		Tag("http.method", r.Method),
		Tag("http.url", r.URL.String()),
		Tag("http.scheme", r.URL.Scheme),
		Tag("http.host", r.Host),
		Tag("http.user_agent", r.UserAgent()),
		Tag("span.kind", "server"),
	)

	operationName := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
	return m.tracer.StartSpan(ctx, operationName, opts...)
}

// StartHTTPClientSpan starts a span for an HTTP client request
func (m *TracingManager) StartHTTPClientSpan(ctx context.Context, req *http.Request) (Span, context.Context) {
	opts := []SpanOption{
		Tag("http.method", req.Method),
		Tag("http.url", req.URL.String()),
		Tag("http.scheme", req.URL.Scheme),
		Tag("http.host", req.Host),
		Tag("span.kind", "client"),
	}

	operationName := fmt.Sprintf("%s %s", req.Method, req.URL.Path)
	span, newCtx := m.tracer.StartSpan(ctx, operationName, opts...)

	// Inject span context into request headers
	m.tracer.Inject(span.Context(), HTTPHeadersFormat, req.Header)

	return span, newCtx
}

// StartDatabaseSpan starts a span for a database operation
func (m *TracingManager) StartDatabaseSpan(ctx context.Context, operation, table string) (Span, context.Context) {
	opts := []SpanOption{
		Tag("db.operation", operation),
		Tag("db.table", table),
		Tag("span.kind", "client"),
	}

	operationName := fmt.Sprintf("db.%s %s", operation, table)
	return m.tracer.StartSpan(ctx, operationName, opts...)
}

// StartCacheSpan starts a span for a cache operation
func (m *TracingManager) StartCacheSpan(ctx context.Context, operation, key string) (Span, context.Context) {
	opts := []SpanOption{
		Tag("cache.operation", operation),
		Tag("cache.key", key),
		Tag("span.kind", "client"),
	}

	operationName := fmt.Sprintf("cache.%s", operation)
	return m.tracer.StartSpan(ctx, operationName, opts...)
}

// Close closes the tracing manager
func (m *TracingManager) Close() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.tracer.Close()
}

// NoopTracer is a no-op implementation of Tracer
type NoopTracer struct{}

func (n *NoopTracer) StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (Span, context.Context) {
	return &NoopSpan{}, ctx
}

func (n *NoopTracer) Extract(format interface{}, carrier interface{}) (SpanContext, error) {
	return nil, nil
}

func (n *NoopTracer) Inject(ctx SpanContext, format interface{}, carrier interface{}) error {
	return nil
}

func (n *NoopTracer) Close() error {
	return nil
}

// NoopSpan is a no-op implementation of Span
type NoopSpan struct{}

func (n *NoopSpan) Context() SpanContext                           { return &NoopSpanContext{} }
func (n *NoopSpan) SetTag(key string, value interface{}) Span      { return n }
func (n *NoopSpan) SetBaggageItem(key, value string) Span          { return n }
func (n *NoopSpan) GetBaggageItem(key string) string               { return "" }
func (n *NoopSpan) LogFields(fields ...LogField) Span              { return n }
func (n *NoopSpan) LogKV(alternatingKeyValues ...interface{}) Span { return n }
func (n *NoopSpan) SetOperationName(operationName string) Span     { return n }
func (n *NoopSpan) Finish()                                        {}
func (n *NoopSpan) FinishWithOptions(opts FinishOptions)           {}

// NoopSpanContext is a no-op implementation of SpanContext
type NoopSpanContext struct{}

func (n *NoopSpanContext) TraceID() string            { return "" }
func (n *NoopSpanContext) SpanID() string             { return "" }
func (n *NoopSpanContext) ParentSpanID() string       { return "" }
func (n *NoopSpanContext) IsSampled() bool            { return false }
func (n *NoopSpanContext) Baggage() map[string]string { return make(map[string]string) }
func (n *NoopSpanContext) Clone() SpanContext         { return &NoopSpanContext{} }
