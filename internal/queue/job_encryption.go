package queue

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// JobEncryption interface for job encryption
type JobEncryption interface {
	Encrypt(data []byte) ([]byte, error)
	Decrypt(data []byte) ([]byte, error)
	EncryptJob(job Job) (EncryptedJob, error)
	DecryptJob(encryptedJob EncryptedJob) (Job, error)
}

// EncryptedJob represents an encrypted job
type EncryptedJob struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Queue         string            `json:"queue"`
	EncryptedData string            `json:"encrypted_data"`
	Algorithm     string            `json:"algorithm"`
	KeyID         string            `json:"key_id"`
	Nonce         string            `json:"nonce"`
	CreatedAt     time.Time         `json:"created_at"`
	Metadata      map[string]string `json:"metadata"`
}

// GetID returns the job ID
func (e EncryptedJob) GetID() string {
	return e.ID
}

// GetName returns the job name
func (e EncryptedJob) GetName() string {
	return e.Name
}

// GetQueue returns the queue name
func (e EncryptedJob) GetQueue() string {
	return e.Queue
}

// GetPayload returns the encrypted payload
func (e EncryptedJob) GetPayload() interface{} {
	return map[string]interface{}{
		"encrypted_data": e.EncryptedData,
		"algorithm":      e.Algorithm,
		"key_id":         e.KeyID,
		"nonce":          e.Nonce,
	}
}

// GetAttempts returns 0 for encrypted jobs
func (e EncryptedJob) GetAttempts() int {
	return 0
}

// GetMaxRetries returns 0 for encrypted jobs
func (e EncryptedJob) GetMaxRetries() int {
	return 0
}

// GetDelay returns 0 for encrypted jobs
func (e EncryptedJob) GetDelay() time.Duration {
	return 0
}

// GetTimeout returns 0 for encrypted jobs
func (e EncryptedJob) GetTimeout() time.Duration {
	return 0
}

// GetCreatedAt returns the creation time
func (e EncryptedJob) GetCreatedAt() time.Time {
	return e.CreatedAt
}

// GetUpdatedAt returns the creation time for encrypted jobs
func (e EncryptedJob) GetUpdatedAt() time.Time {
	return e.CreatedAt
}

// GetRetryDelay returns 0 for encrypted jobs
func (e EncryptedJob) GetRetryDelay() time.Duration {
	return 0
}

// IncrementAttempts does nothing for encrypted jobs
func (e EncryptedJob) IncrementAttempts() {
	// No-op for encrypted jobs
}

// ShouldRetry returns false for encrypted jobs
func (e EncryptedJob) ShouldRetry(attempt int, err error) bool {
	return false
}

// GetStatus returns "encrypted" for encrypted jobs
func (e EncryptedJob) GetStatus() string {
	return "encrypted"
}

// SetStatus does nothing for encrypted jobs
func (e EncryptedJob) SetStatus(status string) {
	// No-op for encrypted jobs
}

// GetPriority returns 0 for encrypted jobs
func (e EncryptedJob) GetPriority() int {
	return 0
}

// GetTags returns empty slice for encrypted jobs
func (e EncryptedJob) GetTags() []string {
	return []string{}
}

// GetMetadata returns metadata for encrypted jobs
func (e EncryptedJob) GetMetadata() map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range e.Metadata {
		result[k] = v
	}
	return result
}

// SetMetadata sets metadata for encrypted jobs
func (e EncryptedJob) SetMetadata(key string, value interface{}) {
	if e.Metadata == nil {
		e.Metadata = make(map[string]string)
	}
	e.Metadata[key] = fmt.Sprintf("%v", value)
}

// Handle returns error for encrypted jobs (should be decrypted first)
func (e EncryptedJob) Handle(ctx context.Context) error {
	return fmt.Errorf("encrypted job must be decrypted before handling")
}

// Failed returns error for encrypted jobs (should be decrypted first)
func (e EncryptedJob) Failed(ctx context.Context, err error) error {
	return fmt.Errorf("encrypted job must be decrypted before handling failure")
}

// Add missing methods for the unified Job interface
func (e EncryptedJob) CanRetry() bool {
	return false // Encrypted jobs should not retry
}

func (e EncryptedJob) GetNextRetryAt() time.Time {
	return time.Time{} // No retry for encrypted jobs
}

func (e EncryptedJob) GetJobStatus() JobStatus {
	return JobStatus("encrypted")
}

func (e EncryptedJob) SetJobStatus(status JobStatus) {
	// No-op for encrypted jobs
}

// JobEncryptionConfig represents encryption configuration
type JobEncryptionConfig struct {
	Algorithm     string              `json:"algorithm"`
	KeyID         string              `json:"key_id"`
	KeyDerivation KeyDerivationConfig `json:"key_derivation"`
	Compression   bool                `json:"compression"`
}

// KeyDerivationConfig represents key derivation configuration
type KeyDerivationConfig struct {
	Method     string `json:"method"` // "argon2", "pbkdf2", "scrypt"
	Iterations int    `json:"iterations"`
	Memory     int    `json:"memory"`  // For Argon2
	Threads    int    `json:"threads"` // For Argon2
	SaltSize   int    `json:"salt_size"`
}

// Encryption algorithms
const (
	AlgorithmAES256GCM        = "aes256gcm"
	AlgorithmChaCha20Poly1305 = "chacha20poly1305"
)

// Key derivation methods
const (
	KeyDerivationArgon2 = "argon2"
	KeyDerivationPBKDF2 = "pbkdf2"
	KeyDerivationScrypt = "scrypt"
)

// AESJobEncryption implements AES-256-GCM encryption
type AESJobEncryption struct {
	key    []byte
	config JobEncryptionConfig
}

// NewAESJobEncryption creates a new AES job encryption
func NewAESJobEncryption(password string, config JobEncryptionConfig) (*AESJobEncryption, error) {
	if config.Algorithm == "" {
		config.Algorithm = AlgorithmAES256GCM
	}

	if config.KeyDerivation.Method == "" {
		config.KeyDerivation = KeyDerivationConfig{
			Method:     KeyDerivationArgon2,
			Iterations: 3,
			Memory:     64 * 1024, // 64MB
			Threads:    4,
			SaltSize:   32,
		}
	}

	// Generate salt
	salt := make([]byte, config.KeyDerivation.SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key
	key, err := deriveKey(password, salt, config.KeyDerivation, 32) // 32 bytes for AES-256
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	return &AESJobEncryption{
		key:    key,
		config: config,
	}, nil
}

// Encrypt encrypts data using AES-256-GCM
func (e *AESJobEncryption) Encrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// Decrypt decrypts data using AES-256-GCM
func (e *AESJobEncryption) Decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

// EncryptJob encrypts a job
func (e *AESJobEncryption) EncryptJob(job Job) (EncryptedJob, error) {
	// Serialize job data
	jobData := map[string]interface{}{
		"id":           job.GetID(),
		"name":         job.GetName(),
		"queue":        job.GetQueue(),
		"payload":      job.GetPayload(),
		"attempts":     job.GetAttempts(),
		"max_attempts": job.GetMaxRetries(),
		"delay":        job.GetDelay(),
		"created_at":   job.GetCreatedAt(),
	}

	data, err := json.Marshal(jobData)
	if err != nil {
		return EncryptedJob{}, fmt.Errorf("failed to serialize job: %w", err)
	}

	// Encrypt the data
	encryptedData, err := e.Encrypt(data)
	if err != nil {
		return EncryptedJob{}, fmt.Errorf("failed to encrypt job: %w", err)
	}

	// Create encrypted job
	encryptedJob := EncryptedJob{
		ID:            job.GetID(),
		Name:          job.GetName(),
		Queue:         job.GetQueue(),
		EncryptedData: base64.StdEncoding.EncodeToString(encryptedData),
		Algorithm:     e.config.Algorithm,
		KeyID:         e.config.KeyID,
		CreatedAt:     job.GetCreatedAt(),
		Metadata:      make(map[string]string),
	}

	return encryptedJob, nil
}

// DecryptJob decrypts an encrypted job
func (e *AESJobEncryption) DecryptJob(encryptedJob EncryptedJob) (Job, error) {
	// Decode encrypted data
	encryptedData, err := base64.StdEncoding.DecodeString(encryptedJob.EncryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode encrypted data: %w", err)
	}

	// Decrypt the data
	data, err := e.Decrypt(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt job: %w", err)
	}

	// Deserialize job data
	var jobData map[string]interface{}
	if err := json.Unmarshal(data, &jobData); err != nil {
		return nil, fmt.Errorf("failed to deserialize job: %w", err)
	}

	// Create job from decrypted data
	job := &BaseJob{
		ID:         jobData["id"].(string),
		Name:       jobData["name"].(string),
		Queue:      jobData["queue"].(string),
		Payload:    jobData["payload"].(map[string]interface{}),
		Attempts:   int(jobData["attempts"].(float64)),
		MaxRetries: int(jobData["max_attempts"].(float64)),
		CreatedAt:  time.Now(), // Parse from jobData["created_at"]
	}

	// Parse delay if present
	if delay, ok := jobData["delay"].(float64); ok {
		job.Delay = time.Duration(delay)
	}

	return job, nil
}

// ChaCha20Poly1305JobEncryption implements ChaCha20-Poly1305 encryption
type ChaCha20Poly1305JobEncryption struct {
	key    []byte
	config JobEncryptionConfig
}

// NewChaCha20Poly1305JobEncryption creates a new ChaCha20-Poly1305 job encryption
func NewChaCha20Poly1305JobEncryption(password string, config JobEncryptionConfig) (*ChaCha20Poly1305JobEncryption, error) {
	if config.Algorithm == "" {
		config.Algorithm = AlgorithmChaCha20Poly1305
	}

	if config.KeyDerivation.Method == "" {
		config.KeyDerivation = KeyDerivationConfig{
			Method:     KeyDerivationArgon2,
			Iterations: 3,
			Memory:     64 * 1024,
			Threads:    4,
			SaltSize:   32,
		}
	}

	// Generate salt
	salt := make([]byte, config.KeyDerivation.SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key
	key, err := deriveKey(password, salt, config.KeyDerivation, 32) // 32 bytes for ChaCha20
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	return &ChaCha20Poly1305JobEncryption{
		key:    key,
		config: config,
	}, nil
}

// Encrypt encrypts data using ChaCha20-Poly1305
func (e *ChaCha20Poly1305JobEncryption) Encrypt(data []byte) ([]byte, error) {
	aead, err := chacha20poly1305.New(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create ChaCha20-Poly1305 cipher: %w", err)
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := aead.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// Decrypt decrypts data using ChaCha20-Poly1305
func (e *ChaCha20Poly1305JobEncryption) Decrypt(data []byte) ([]byte, error) {
	aead, err := chacha20poly1305.New(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create ChaCha20-Poly1305 cipher: %w", err)
	}

	nonceSize := aead.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

// EncryptJob encrypts a job
func (e *ChaCha20Poly1305JobEncryption) EncryptJob(job Job) (EncryptedJob, error) {
	// Serialize job data
	jobData := map[string]interface{}{
		"id":           job.GetID(),
		"name":         job.GetName(),
		"queue":        job.GetQueue(),
		"payload":      job.GetPayload(),
		"attempts":     job.GetAttempts(),
		"max_attempts": job.GetMaxRetries(),
		"delay":        job.GetDelay(),
		"created_at":   job.GetCreatedAt(),
	}

	data, err := json.Marshal(jobData)
	if err != nil {
		return EncryptedJob{}, fmt.Errorf("failed to serialize job: %w", err)
	}

	// Encrypt the data
	encryptedData, err := e.Encrypt(data)
	if err != nil {
		return EncryptedJob{}, fmt.Errorf("failed to encrypt job: %w", err)
	}

	// Create encrypted job
	encryptedJob := EncryptedJob{
		ID:            job.GetID(),
		Name:          job.GetName(),
		Queue:         job.GetQueue(),
		EncryptedData: base64.StdEncoding.EncodeToString(encryptedData),
		Algorithm:     e.config.Algorithm,
		KeyID:         e.config.KeyID,
		CreatedAt:     job.GetCreatedAt(),
		Metadata:      make(map[string]string),
	}

	return encryptedJob, nil
}

// DecryptJob decrypts an encrypted job
func (e *ChaCha20Poly1305JobEncryption) DecryptJob(encryptedJob EncryptedJob) (Job, error) {
	// Decode encrypted data
	encryptedData, err := base64.StdEncoding.DecodeString(encryptedJob.EncryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode encrypted data: %w", err)
	}

	// Decrypt the data
	data, err := e.Decrypt(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt job: %w", err)
	}

	// Deserialize job data
	var jobData map[string]interface{}
	if err := json.Unmarshal(data, &jobData); err != nil {
		return nil, fmt.Errorf("failed to deserialize job: %w", err)
	}

	// Create job from decrypted data
	job := &BaseJob{
		ID:         jobData["id"].(string),
		Name:       jobData["name"].(string),
		Queue:      jobData["queue"].(string),
		Payload:    jobData["payload"].(map[string]interface{}),
		Attempts:   int(jobData["attempts"].(float64)),
		MaxRetries: int(jobData["max_attempts"].(float64)),
		CreatedAt:  time.Now(), // Parse from jobData["created_at"]
	}

	// Parse delay if present
	if delay, ok := jobData["delay"].(float64); ok {
		job.Delay = time.Duration(delay)
	}

	return job, nil
}

// deriveKey derives a key from password and salt
func deriveKey(password string, salt []byte, config KeyDerivationConfig, keyLen int) ([]byte, error) {
	switch config.Method {
	case KeyDerivationArgon2:
		return argon2.IDKey([]byte(password), salt, uint32(config.Iterations),
			uint32(config.Memory), uint8(config.Threads), uint32(keyLen)), nil
	case KeyDerivationPBKDF2:
		// Use SHA-256 for PBKDF2
		key := make([]byte, keyLen)
		// This is a simplified implementation - in production, use a proper PBKDF2 library
		hash := sha256.Sum256(append([]byte(password), salt...))
		copy(key, hash[:])
		return key, nil
	default:
		return nil, fmt.Errorf("unsupported key derivation method: %s", config.Method)
	}
}

// KeyManager manages encryption keys
type KeyManager interface {
	GetKey(keyID string) ([]byte, error)
	AddKey(keyID string, key []byte) error
	RotateKey(keyID string) ([]byte, error)
	ListKeys() ([]string, error)
}

// MemoryKeyManager implements in-memory key management
type MemoryKeyManager struct {
	keys  map[string][]byte
	mutex sync.RWMutex
}

// NewMemoryKeyManager creates a new memory key manager
func NewMemoryKeyManager() *MemoryKeyManager {
	return &MemoryKeyManager{
		keys: make(map[string][]byte),
	}
}

// GetKey retrieves a key by ID
func (m *MemoryKeyManager) GetKey(keyID string) ([]byte, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	key, exists := m.keys[keyID]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", keyID)
	}

	return key, nil
}

// AddKey adds a new key
func (m *MemoryKeyManager) AddKey(keyID string, key []byte) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.keys[keyID] = key
	return nil
}

// RotateKey rotates an existing key
func (m *MemoryKeyManager) RotateKey(keyID string) ([]byte, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Generate new key
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		return nil, fmt.Errorf("failed to generate new key: %w", err)
	}

	m.keys[keyID] = newKey
	return newKey, nil
}

// ListKeys lists all key IDs
func (m *MemoryKeyManager) ListKeys() ([]string, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	keys := make([]string, 0, len(m.keys))
	for keyID := range m.keys {
		keys = append(keys, keyID)
	}

	return keys, nil
}

// EncryptedQueue wraps a queue with encryption
type EncryptedQueue struct {
	Queue
	encryption JobEncryption
}

// NewEncryptedQueue creates a new encrypted queue
func NewEncryptedQueue(queue Queue, encryption JobEncryption) *EncryptedQueue {
	return &EncryptedQueue{
		Queue:      queue,
		encryption: encryption,
	}
}

// Push pushes an encrypted job to the queue
func (q *EncryptedQueue) Push(ctx context.Context, job Job) error {
	// Encrypt the job
	encryptedJob, err := q.encryption.EncryptJob(job)
	if err != nil {
		return fmt.Errorf("failed to encrypt job: %w", err)
	}

	// Push encrypted job to underlying queue
	return q.Queue.Push(ctx, encryptedJob)
}

// Pop pops and decrypts a job from the queue
func (q *EncryptedQueue) Pop(ctx context.Context, queueName string) (Job, error) {
	// Pop job from underlying queue
	job, err := q.Queue.Pop(ctx, queueName)
	if err != nil {
		return nil, err
	}

	if job == nil {
		return nil, nil
	}

	// Check if job is encrypted
	if encryptedJob, ok := job.(EncryptedJob); ok {
		// Decrypt the job
		decryptedJob, err := q.encryption.DecryptJob(encryptedJob)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt job: %w", err)
		}
		return decryptedJob, nil
	}

	// Return job as-is if not encrypted
	return job, nil
}

// EncryptedJobHandler wraps a job handler with encryption support
type EncryptedJobHandler struct {
	handler    JobHandler
	encryption JobEncryption
}

// NewEncryptedJobHandler creates a new encrypted job handler
func NewEncryptedJobHandler(handler JobHandler, encryption JobEncryption) *EncryptedJobHandler {
	return &EncryptedJobHandler{
		handler:    handler,
		encryption: encryption,
	}
}

// Handle handles an encrypted job
func (h *EncryptedJobHandler) Handle(ctx context.Context, job Job) error {
	// Decrypt job if it's encrypted
	if encryptedJob, ok := job.(EncryptedJob); ok {
		decryptedJob, err := h.encryption.DecryptJob(encryptedJob)
		if err != nil {
			return fmt.Errorf("failed to decrypt job: %w", err)
		}
		job = decryptedJob
	}

	// Handle the decrypted job
	return h.handler.Handle(ctx, job)
}

// Failed handles job failure
func (h *EncryptedJobHandler) Failed(ctx context.Context, job Job, err error) error {
	// Decrypt job if it's encrypted
	if encryptedJob, ok := job.(EncryptedJob); ok {
		decryptedJob, err := h.encryption.DecryptJob(encryptedJob)
		if err != nil {
			return fmt.Errorf("failed to decrypt job: %w", err)
		}
		job = decryptedJob
	}

	// Handle the failure
	return h.handler.Failed(ctx, job, err)
}

// EncryptedWorker extends Worker with encryption support
type EncryptedWorker struct {
	*Worker
	encryption JobEncryption
}

// NewEncryptedWorker creates a new encrypted worker
func NewEncryptedWorker(queue Queue, queueName string, encryption JobEncryption) *EncryptedWorker {
	// Wrap the queue with encryption
	encryptedQueue := NewEncryptedQueue(queue, encryption)

	return &EncryptedWorker{
		Worker:     NewWorker(encryptedQueue, queueName),
		encryption: encryption,
	}
}

// SetJobHandler sets the job handler with encryption support
func (w *EncryptedWorker) SetJobHandler(handler JobHandler) {
	encryptedHandler := NewEncryptedJobHandler(handler, w.encryption)
	w.Worker.SetJobHandler(encryptedHandler)
}

// JobEncryptionBuilder provides a fluent interface for building encrypted jobs
type JobEncryptionBuilder struct {
	job        Job
	encryption JobEncryption
	config     JobEncryptionConfig
}

// NewJobEncryptionBuilder creates a new job encryption builder
func NewJobEncryptionBuilder(job Job) *JobEncryptionBuilder {
	return &JobEncryptionBuilder{
		job: job,
	}
}

// WithEncryption sets the encryption implementation
func (b *JobEncryptionBuilder) WithEncryption(encryption JobEncryption) *JobEncryptionBuilder {
	b.encryption = encryption
	return b
}

// WithConfig sets the encryption configuration
func (b *JobEncryptionBuilder) WithConfig(config JobEncryptionConfig) *JobEncryptionBuilder {
	b.config = config
	return b
}

// Build builds the encrypted job
func (b *JobEncryptionBuilder) Build() (EncryptedJob, error) {
	if b.encryption == nil {
		return EncryptedJob{}, fmt.Errorf("encryption implementation not set")
	}

	return b.encryption.EncryptJob(b.job)
}

// EncryptionError represents an encryption error
type EncryptionError struct {
	Operation string
	Err       error
}

// NewEncryptionError creates a new encryption error
func NewEncryptionError(operation string, err error) *EncryptionError {
	return &EncryptionError{
		Operation: operation,
		Err:       err,
	}
}

// Error implements the error interface
func (e *EncryptionError) Error() string {
	return fmt.Sprintf("encryption error during %s: %v", e.Operation, e.Err)
}

// Unwrap returns the underlying error
func (e *EncryptionError) Unwrap() error {
	return e.Err
}
