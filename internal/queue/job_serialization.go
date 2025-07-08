package queue

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sync"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

// JobSerializer interface for job serialization
type JobSerializer interface {
	Serialize(job Job) ([]byte, error)
	Deserialize(data []byte, jobType reflect.Type) (Job, error)
	GetContentType() string
	GetVersion() string
}

// SerializationConfig represents serialization configuration
type SerializationConfig struct {
	Format      string `json:"format"`       // "json", "msgpack", "gob", "protobuf"
	Compression bool   `json:"compression"`  // Enable compression
	Version     string `json:"version"`      // Serialization version
	TypeMapping bool   `json:"type_mapping"` // Enable type mapping
}

// Serialization formats
const (
	FormatJSON     = "json"
	FormatMsgPack  = "msgpack"
	FormatGob      = "gob"
	FormatProtobuf = "protobuf"
)

// SerializableJob represents a serializable job with metadata
type SerializableJob struct {
	Type       string                 `json:"type" msgpack:"type"`
	Version    string                 `json:"version" msgpack:"version"`
	ID         string                 `json:"id" msgpack:"id"`
	Name       string                 `json:"name" msgpack:"name"`
	Queue      string                 `json:"queue" msgpack:"queue"`
	Payload    map[string]interface{} `json:"payload" msgpack:"payload"`
	Attempts   int                    `json:"attempts" msgpack:"attempts"`
	MaxRetries int                    `json:"max_retries" msgpack:"max_retries"`
	Delay      int64                  `json:"delay" msgpack:"delay"` // Duration in nanoseconds
	CreatedAt  time.Time              `json:"created_at" msgpack:"created_at"`
	Metadata   map[string]interface{} `json:"metadata" msgpack:"metadata"`
	Compressed bool                   `json:"compressed" msgpack:"compressed"`
}

// JSONJobSerializer implements JSON serialization
type JSONJobSerializer struct {
	config      SerializationConfig
	typeMapping map[string]reflect.Type
	mutex       sync.RWMutex
}

// NewJSONJobSerializer creates a new JSON job serializer
func NewJSONJobSerializer(config SerializationConfig) *JSONJobSerializer {
	if config.Format == "" {
		config.Format = FormatJSON
	}
	if config.Version == "" {
		config.Version = "1.0"
	}

	return &JSONJobSerializer{
		config:      config,
		typeMapping: make(map[string]reflect.Type),
	}
}

// RegisterType registers a job type for serialization
func (s *JSONJobSerializer) RegisterType(name string, jobType reflect.Type) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.typeMapping[name] = jobType
}

// Serialize serializes a job to JSON
func (s *JSONJobSerializer) Serialize(job Job) ([]byte, error) {
	// Convert payload to map[string]interface{}
	var payload map[string]interface{}
	if p := job.GetPayload(); p != nil {
		if m, ok := p.(map[string]interface{}); ok {
			payload = m
		} else {
			// Convert to map via JSON marshaling/unmarshaling
			data, _ := json.Marshal(p)
			json.Unmarshal(data, &payload)
		}
	}
	if payload == nil {
		payload = make(map[string]interface{})
	}

	// Create serializable job
	serializableJob := SerializableJob{
		Type:       reflect.TypeOf(job).String(),
		Version:    s.config.Version,
		ID:         job.GetID(),
		Name:       job.GetName(),
		Queue:      job.GetQueue(),
		Payload:    payload,
		Attempts:   job.GetAttempts(),
		MaxRetries: job.GetMaxRetries(),
		Delay:      int64(job.GetDelay()),
		CreatedAt:  job.GetCreatedAt(),
		Metadata:   make(map[string]interface{}),
		Compressed: s.config.Compression,
	}

	// Add custom metadata if job implements MetadataProvider
	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	// Serialize to JSON
	data, err := json.Marshal(serializableJob)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize job to JSON: %w", err)
	}

	// Compress if enabled
	if s.config.Compression {
		data, err = s.compress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to compress serialized job: %w", err)
		}
	}

	return data, nil
}

// Deserialize deserializes a job from JSON
func (s *JSONJobSerializer) Deserialize(data []byte, jobType reflect.Type) (Job, error) {
	// Decompress if needed
	if s.config.Compression {
		decompressed, err := s.decompress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress job data: %w", err)
		}
		data = decompressed
	}

	// Deserialize from JSON
	var serializableJob SerializableJob
	if err := json.Unmarshal(data, &serializableJob); err != nil {
		return nil, fmt.Errorf("failed to deserialize job from JSON: %w", err)
	}

	// Create job instance
	job := &BaseJob{
		ID:         serializableJob.ID,
		Name:       serializableJob.Name,
		Queue:      serializableJob.Queue,
		Payload:    serializableJob.Payload,
		Attempts:   serializableJob.Attempts,
		MaxRetries: serializableJob.MaxRetries,
		Delay:      time.Duration(serializableJob.Delay),
		CreatedAt:  serializableJob.CreatedAt,
	}

	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	return job, nil
}

// GetContentType returns the content type
func (s *JSONJobSerializer) GetContentType() string {
	return "application/json"
}

// GetVersion returns the serialization version
func (s *JSONJobSerializer) GetVersion() string {
	return s.config.Version
}

// compress compresses data using gzip
func (s *JSONJobSerializer) compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)

	if _, err := writer.Write(data); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// decompress decompresses data using gzip
func (s *JSONJobSerializer) decompress(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// MsgPackJobSerializer implements MessagePack serialization
type MsgPackJobSerializer struct {
	config      SerializationConfig
	typeMapping map[string]reflect.Type
	mutex       sync.RWMutex
}

// NewMsgPackJobSerializer creates a new MessagePack job serializer
func NewMsgPackJobSerializer(config SerializationConfig) *MsgPackJobSerializer {
	if config.Format == "" {
		config.Format = FormatMsgPack
	}
	if config.Version == "" {
		config.Version = "1.0"
	}

	return &MsgPackJobSerializer{
		config:      config,
		typeMapping: make(map[string]reflect.Type),
	}
}

// RegisterType registers a job type for serialization
func (s *MsgPackJobSerializer) RegisterType(name string, jobType reflect.Type) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.typeMapping[name] = jobType
}

// Serialize serializes a job to MessagePack
func (s *MsgPackJobSerializer) Serialize(job Job) ([]byte, error) {
	// Convert payload to map[string]interface{}
	var payload map[string]interface{}
	if p := job.GetPayload(); p != nil {
		if m, ok := p.(map[string]interface{}); ok {
			payload = m
		} else {
			// Convert to map via JSON marshaling/unmarshaling
			data, _ := json.Marshal(p)
			json.Unmarshal(data, &payload)
		}
	}
	if payload == nil {
		payload = make(map[string]interface{})
	}

	// Create serializable job
	serializableJob := SerializableJob{
		Type:       reflect.TypeOf(job).String(),
		Version:    s.config.Version,
		ID:         job.GetID(),
		Name:       job.GetName(),
		Queue:      job.GetQueue(),
		Payload:    payload,
		Attempts:   job.GetAttempts(),
		MaxRetries: job.GetMaxRetries(),
		Delay:      int64(job.GetDelay()),
		CreatedAt:  job.GetCreatedAt(),
		Metadata:   make(map[string]interface{}),
		Compressed: s.config.Compression,
	}

	// Add custom metadata if job implements MetadataProvider
	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	// Serialize to MessagePack
	data, err := msgpack.Marshal(serializableJob)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize job to MessagePack: %w", err)
	}

	// Compress if enabled
	if s.config.Compression {
		data, err = s.compress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to compress serialized job: %w", err)
		}
	}

	return data, nil
}

// Deserialize deserializes a job from MessagePack
func (s *MsgPackJobSerializer) Deserialize(data []byte, jobType reflect.Type) (Job, error) {
	// Decompress if needed
	if s.config.Compression {
		decompressed, err := s.decompress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress job data: %w", err)
		}
		data = decompressed
	}

	// Deserialize from MessagePack
	var serializableJob SerializableJob
	if err := msgpack.Unmarshal(data, &serializableJob); err != nil {
		return nil, fmt.Errorf("failed to deserialize job from MessagePack: %w", err)
	}

	// Create job instance
	job := &BaseJob{
		ID:         serializableJob.ID,
		Name:       serializableJob.Name,
		Queue:      serializableJob.Queue,
		Payload:    serializableJob.Payload,
		Attempts:   serializableJob.Attempts,
		MaxRetries: serializableJob.MaxRetries,
		Delay:      time.Duration(serializableJob.Delay),
		CreatedAt:  serializableJob.CreatedAt,
	}

	// Set metadata if job implements MetadataProvider
	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	return job, nil
}

// GetContentType returns the content type
func (s *MsgPackJobSerializer) GetContentType() string {
	return "application/msgpack"
}

// GetVersion returns the serialization version
func (s *MsgPackJobSerializer) GetVersion() string {
	return s.config.Version
}

// compress compresses data using gzip
func (s *MsgPackJobSerializer) compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)

	if _, err := writer.Write(data); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// decompress decompresses data using gzip
func (s *MsgPackJobSerializer) decompress(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// GobJobSerializer implements Gob serialization
type GobJobSerializer struct {
	config      SerializationConfig
	typeMapping map[string]reflect.Type
	mutex       sync.RWMutex
}

// NewGobJobSerializer creates a new Gob job serializer
func NewGobJobSerializer(config SerializationConfig) *GobJobSerializer {
	if config.Format == "" {
		config.Format = FormatGob
	}
	if config.Version == "" {
		config.Version = "1.0"
	}

	return &GobJobSerializer{
		config:      config,
		typeMapping: make(map[string]reflect.Type),
	}
}

// RegisterType registers a job type for serialization
func (s *GobJobSerializer) RegisterType(name string, jobType reflect.Type) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.typeMapping[name] = jobType

	// Register with gob
	gob.Register(reflect.Zero(jobType).Interface())
}

// Serialize serializes a job to Gob
func (s *GobJobSerializer) Serialize(job Job) ([]byte, error) {
	// Convert payload to map[string]interface{}
	var payload map[string]interface{}
	if p := job.GetPayload(); p != nil {
		if m, ok := p.(map[string]interface{}); ok {
			payload = m
		} else {
			// Convert to map via JSON marshaling/unmarshaling
			data, _ := json.Marshal(p)
			json.Unmarshal(data, &payload)
		}
	}
	if payload == nil {
		payload = make(map[string]interface{})
	}

	// Create serializable job
	serializableJob := SerializableJob{
		Type:       reflect.TypeOf(job).String(),
		Version:    s.config.Version,
		ID:         job.GetID(),
		Name:       job.GetName(),
		Queue:      job.GetQueue(),
		Payload:    payload,
		Attempts:   job.GetAttempts(),
		MaxRetries: job.GetMaxRetries(),
		Delay:      int64(job.GetDelay()),
		CreatedAt:  job.GetCreatedAt(),
		Metadata:   make(map[string]interface{}),
		Compressed: s.config.Compression,
	}

	// Add custom metadata if job implements MetadataProvider
	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	// Serialize to Gob
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(serializableJob); err != nil {
		return nil, fmt.Errorf("failed to serialize job to Gob: %w", err)
	}

	data := buf.Bytes()

	// Compress if enabled
	if s.config.Compression {
		compressed, err := s.compress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to compress serialized job: %w", err)
		}
		data = compressed
	}

	return data, nil
}

// Deserialize deserializes a job from Gob
func (s *GobJobSerializer) Deserialize(data []byte, jobType reflect.Type) (Job, error) {
	// Decompress if needed
	if s.config.Compression {
		decompressed, err := s.decompress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress job data: %w", err)
		}
		data = decompressed
	}

	// Deserialize from Gob
	var serializableJob SerializableJob
	decoder := gob.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&serializableJob); err != nil {
		return nil, fmt.Errorf("failed to deserialize job from Gob: %w", err)
	}

	// Create job instance
	job := &BaseJob{
		ID:         serializableJob.ID,
		Name:       serializableJob.Name,
		Queue:      serializableJob.Queue,
		Payload:    serializableJob.Payload,
		Attempts:   serializableJob.Attempts,
		MaxRetries: serializableJob.MaxRetries,
		Delay:      time.Duration(serializableJob.Delay),
		CreatedAt:  serializableJob.CreatedAt,
	}

	// Set metadata if job implements MetadataProvider
	// Set metadata
	for k, v := range serializableJob.Metadata {
		job.SetMetadata(k, v)
	}

	return job, nil
}

// GetContentType returns the content type
func (s *GobJobSerializer) GetContentType() string {
	return "application/gob"
}

// GetVersion returns the serialization version
func (s *GobJobSerializer) GetVersion() string {
	return s.config.Version
}

// compress compresses data using gzip
func (s *GobJobSerializer) compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)

	if _, err := writer.Write(data); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// decompress decompresses data using gzip
func (s *GobJobSerializer) decompress(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// MetadataProvider interface for jobs with custom metadata
type MetadataProvider interface {
	GetMetadata() map[string]interface{}
	SetMetadata(metadata map[string]interface{})
}

// CustomSerializable interface for jobs with custom serialization
type CustomSerializable interface {
	SerializeCustom() ([]byte, error)
	DeserializeCustom(data []byte) error
}

// SerializationManager manages job serialization
type SerializationManager struct {
	serializers       map[string]JobSerializer
	defaultSerializer string
	mutex             sync.RWMutex
}

// NewSerializationManager creates a new serialization manager
func NewSerializationManager() *SerializationManager {
	return &SerializationManager{
		serializers:       make(map[string]JobSerializer),
		defaultSerializer: FormatJSON,
	}
}

// RegisterSerializer registers a job serializer
func (m *SerializationManager) RegisterSerializer(format string, serializer JobSerializer) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.serializers[format] = serializer
}

// SetDefaultSerializer sets the default serializer
func (m *SerializationManager) SetDefaultSerializer(format string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.defaultSerializer = format
}

// GetSerializer gets a serializer by format
func (m *SerializationManager) GetSerializer(format string) (JobSerializer, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if format == "" {
		format = m.defaultSerializer
	}

	serializer, exists := m.serializers[format]
	if !exists {
		return nil, fmt.Errorf("serializer not found for format: %s", format)
	}

	return serializer, nil
}

// Serialize serializes a job using the specified format
func (m *SerializationManager) Serialize(job Job, format string) ([]byte, error) {
	serializer, err := m.GetSerializer(format)
	if err != nil {
		return nil, err
	}

	return serializer.Serialize(job)
}

// Deserialize deserializes a job using the specified format
func (m *SerializationManager) Deserialize(data []byte, format string, jobType reflect.Type) (Job, error) {
	serializer, err := m.GetSerializer(format)
	if err != nil {
		return nil, err
	}

	return serializer.Deserialize(data, jobType)
}

// SerializableQueue wraps a queue with serialization
type SerializableQueue struct {
	Queue
	serializationManager *SerializationManager
	format               string
}

// NewSerializableQueue creates a new serializable queue
func NewSerializableQueue(queue Queue, serializationManager *SerializationManager, format string) *SerializableQueue {
	return &SerializableQueue{
		Queue:                queue,
		serializationManager: serializationManager,
		format:               format,
	}
}

// Push pushes a serialized job to the queue
func (q *SerializableQueue) Push(ctx context.Context, job Job) error {
	// Serialize the job
	data, err := q.serializationManager.Serialize(job, q.format)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %w", err)
	}

	// Create a serialized job wrapper
	serializedJob := &SerializedJob{
		ID:             job.GetID(),
		Name:           job.GetName(),
		Queue:          job.GetQueue(),
		SerializedData: data,
		Format:         q.format,
		CreatedAt:      job.GetCreatedAt(),
	}

	// Push serialized job to underlying queue
	return q.Queue.Push(ctx, serializedJob)
}

// Pop pops and deserializes a job from the queue
func (q *SerializableQueue) Pop(ctx context.Context, queueName string) (Job, error) {
	// Pop job from underlying queue
	job, err := q.Queue.Pop(ctx, queueName)
	if err != nil {
		return nil, err
	}

	if job == nil {
		return nil, nil
	}

	// Check if job is serialized
	if serializedJob, ok := job.(*SerializedJob); ok {
		// Deserialize the job
		deserializedJob, err := q.serializationManager.Deserialize(
			serializedJob.SerializedData,
			serializedJob.Format,
			reflect.TypeOf(&BaseJob{}),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize job: %w", err)
		}
		return deserializedJob, nil
	}

	// Return job as-is if not serialized
	return job, nil
}

// SerializedJob represents a serialized job
type SerializedJob struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Queue          string    `json:"queue"`
	SerializedData []byte    `json:"serialized_data"`
	Format         string    `json:"format"`
	CreatedAt      time.Time `json:"created_at"`
}

// GetID returns the job ID
func (s *SerializedJob) GetID() string {
	return s.ID
}

// GetName returns the job name
func (s *SerializedJob) GetName() string {
	return s.Name
}

// GetQueue returns the queue name
func (s *SerializedJob) GetQueue() string {
	return s.Queue
}

// GetPayload returns the serialized payload as interface{}
func (s *SerializedJob) GetPayload() interface{} {
	return map[string]interface{}{
		"serialized_data": s.SerializedData,
		"format":          s.Format,
	}
}

// GetAttempts returns 0 for serialized jobs
func (s *SerializedJob) GetAttempts() int {
	return 0
}

// GetMaxAttempts returns 0 for serialized jobs
func (s *SerializedJob) GetMaxRetries() int {
	return 0
}

// GetDelay returns 0 for serialized jobs
func (s *SerializedJob) GetDelay() time.Duration {
	return 0
}

// GetCreatedAt returns the creation time
func (s *SerializedJob) GetCreatedAt() time.Time {
	return s.CreatedAt
}

// Handle implements Job interface - no-op for serialized jobs
func (s *SerializedJob) Handle(ctx context.Context) error {
	return nil
}

// Failed implements Job interface - no-op for serialized jobs
func (s *SerializedJob) Failed(ctx context.Context, err error) error {
	// No-op for serialized jobs
	return nil
}

// GetTimeout returns 0 for serialized jobs
func (s *SerializedJob) GetTimeout() time.Duration {
	return 0
}

// GetUpdatedAt returns the creation time (no separate updated time for serialized jobs)
func (s *SerializedJob) GetUpdatedAt() time.Time {
	return s.CreatedAt
}

// IncrementAttempts is a no-op for serialized jobs
func (s *SerializedJob) IncrementAttempts() {
	// No-op for serialized jobs
}

// GetRetryDelay returns 0 for serialized jobs
func (s *SerializedJob) GetRetryDelay() time.Duration {
	return 0
}

// ShouldRetry returns false for serialized jobs
func (s *SerializedJob) ShouldRetry(attempt int, err error) bool {
	return false
}

// GetStatus returns empty string for serialized jobs
func (s *SerializedJob) GetStatus() string {
	return ""
}

// SetStatus is a no-op for serialized jobs
func (s *SerializedJob) SetStatus(status string) {
	// No-op for serialized jobs
}

// GetPriority returns 0 for serialized jobs
func (s *SerializedJob) GetPriority() int {
	return 0
}

// GetTags returns empty slice for serialized jobs
func (s *SerializedJob) GetTags() []string {
	return []string{}
}

// GetMetadata returns empty map for serialized jobs
func (s *SerializedJob) GetMetadata() map[string]interface{} {
	return make(map[string]interface{})
}

// SetMetadata is a no-op for serialized jobs
func (s *SerializedJob) SetMetadata(key string, value interface{}) {
	// No-op for serialized jobs
}

// Add missing methods for the unified Job interface
func (s *SerializedJob) CanRetry() bool {
	return false // Serialized jobs should not retry
}

func (s *SerializedJob) GetNextRetryAt() time.Time {
	return time.Time{} // No retry for serialized jobs
}

func (s *SerializedJob) GetJobStatus() JobStatus {
	return JobStatus("serialized")
}

func (s *SerializedJob) SetJobStatus(status JobStatus) {
	// No-op for serialized jobs
}

// JobSerializationBuilder provides a fluent interface for building serialized jobs
type JobSerializationBuilder struct {
	job                  Job
	serializationManager *SerializationManager
	format               string
	compression          bool
}

// NewJobSerializationBuilder creates a new job serialization builder
func NewJobSerializationBuilder(job Job, serializationManager *SerializationManager) *JobSerializationBuilder {
	return &JobSerializationBuilder{
		job:                  job,
		serializationManager: serializationManager,
		format:               FormatJSON,
	}
}

// WithFormat sets the serialization format
func (b *JobSerializationBuilder) WithFormat(format string) *JobSerializationBuilder {
	b.format = format
	return b
}

// WithCompression enables compression
func (b *JobSerializationBuilder) WithCompression(compression bool) *JobSerializationBuilder {
	b.compression = compression
	return b
}

// Build builds the serialized job
func (b *JobSerializationBuilder) Build() (*SerializedJob, error) {
	// Serialize the job
	data, err := b.serializationManager.Serialize(b.job, b.format)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize job: %w", err)
	}

	// Create serialized job
	serializedJob := &SerializedJob{
		ID:             b.job.GetID(),
		Name:           b.job.GetName(),
		Queue:          b.job.GetQueue(),
		SerializedData: data,
		Format:         b.format,
		CreatedAt:      b.job.GetCreatedAt(),
	}

	return serializedJob, nil
}

// SerializationError represents a serialization error
type SerializationError struct {
	Operation string
	Format    string
	Err       error
}

// NewSerializationError creates a new serialization error
func NewSerializationError(operation, format string, err error) *SerializationError {
	return &SerializationError{
		Operation: operation,
		Format:    format,
		Err:       err,
	}
}

// Error implements the error interface
func (e *SerializationError) Error() string {
	return fmt.Sprintf("serialization error during %s with format %s: %v", e.Operation, e.Format, e.Err)
}

// Unwrap returns the underlying error
func (e *SerializationError) Unwrap() error {
	return e.Err
}

// JobTypeRegistry manages job type registration for serialization
type JobTypeRegistry struct {
	types map[string]reflect.Type
	mutex sync.RWMutex
}

// NewJobTypeRegistry creates a new job type registry
func NewJobTypeRegistry() *JobTypeRegistry {
	return &JobTypeRegistry{
		types: make(map[string]reflect.Type),
	}
}

// RegisterType registers a job type
func (r *JobTypeRegistry) RegisterType(name string, jobType reflect.Type) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.types[name] = jobType
}

// GetType gets a job type by name
func (r *JobTypeRegistry) GetType(name string) (reflect.Type, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	jobType, exists := r.types[name]
	if !exists {
		return nil, fmt.Errorf("job type not found: %s", name)
	}

	return jobType, nil
}

// ListTypes lists all registered job types
func (r *JobTypeRegistry) ListTypes() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	types := make([]string, 0, len(r.types))
	for name := range r.types {
		types = append(types, name)
	}

	return types
}

// VersionedSerializer supports versioned serialization
type VersionedSerializer struct {
	serializers map[string]JobSerializer
	mutex       sync.RWMutex
}

// NewVersionedSerializer creates a new versioned serializer
func NewVersionedSerializer() *VersionedSerializer {
	return &VersionedSerializer{
		serializers: make(map[string]JobSerializer),
	}
}

// RegisterVersion registers a serializer for a specific version
func (v *VersionedSerializer) RegisterVersion(version string, serializer JobSerializer) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.serializers[version] = serializer
}

// Serialize serializes using the latest version
func (v *VersionedSerializer) Serialize(job Job) ([]byte, error) {
	v.mutex.RLock()
	defer v.mutex.RUnlock()

	// Use the latest version (for simplicity, just use the first one)
	for _, serializer := range v.serializers {
		return serializer.Serialize(job)
	}

	return nil, fmt.Errorf("no serializer available")
}

// DeserializeVersion deserializes using a specific version
func (v *VersionedSerializer) DeserializeVersion(data []byte, version string, jobType reflect.Type) (Job, error) {
	v.mutex.RLock()
	defer v.mutex.RUnlock()

	serializer, exists := v.serializers[version]
	if !exists {
		return nil, fmt.Errorf("serializer not found for version: %s", version)
	}

	return serializer.Deserialize(data, jobType)
}
