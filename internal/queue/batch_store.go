package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// DatabaseBatchStore implements BatchStore using a database
type DatabaseBatchStore struct {
	db        *gorm.DB
	tableName string
}

// NewDatabaseBatchStore creates a new database batch store
func NewDatabaseBatchStore(db *gorm.DB, tableName string) *DatabaseBatchStore {
	if tableName == "" {
		tableName = "job_batches"
	}
	return &DatabaseBatchStore{
		db:        db,
		tableName: tableName,
	}
}

// BatchRecord represents a batch record in the database
type BatchRecord struct {
	ID               string     `gorm:"primaryKey;type:char(26)" json:"id"`
	Name             string     `gorm:"index" json:"name"`
	TotalJobs        int        `json:"total_jobs"`
	PendingJobs      int        `json:"pending_jobs"`
	ProcessedJobs    int        `json:"processed_jobs"`
	FailedJobs       int        `json:"failed_jobs"`
	CancelledJobs    int        `json:"cancelled_jobs"`
	Status           string     `gorm:"index" json:"status"`
	CreatedAt        time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	CancelledAt      *time.Time `json:"cancelled_at,omitempty"`
	FailedAt         *time.Time `json:"failed_at,omitempty"`
	Options          string     `gorm:"type:text" json:"options"`  // JSON
	Jobs             string     `gorm:"type:text" json:"jobs"`     // JSON
	Metadata         string     `gorm:"type:text" json:"metadata"` // JSON
	AllowFailures    bool       `json:"allow_failures"`
	FailureThreshold int        `json:"failure_threshold"`
}

// StoreBatch stores a job batch
func (s *DatabaseBatchStore) StoreBatch(ctx context.Context, batch *JobBatch) error {
	record, err := s.batchToRecord(batch)
	if err != nil {
		return fmt.Errorf("failed to convert batch to record: %w", err)
	}

	if err := s.db.WithContext(ctx).Table(s.tableName).Create(record).Error; err != nil {
		return fmt.Errorf("failed to store batch: %w", err)
	}

	return nil
}

// GetBatch retrieves a job batch by ID
func (s *DatabaseBatchStore) GetBatch(ctx context.Context, batchID string) (*JobBatch, error) {
	var record BatchRecord

	if err := s.db.WithContext(ctx).Table(s.tableName).Where("id = ?", batchID).First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("batch not found: %s", batchID)
		}
		return nil, fmt.Errorf("failed to get batch: %w", err)
	}

	batch, err := s.recordToBatch(&record)
	if err != nil {
		return nil, fmt.Errorf("failed to convert record to batch: %w", err)
	}

	return batch, nil
}

// UpdateBatch updates a job batch
func (s *DatabaseBatchStore) UpdateBatch(ctx context.Context, batch *JobBatch) error {
	record, err := s.batchToRecord(batch)
	if err != nil {
		return fmt.Errorf("failed to convert batch to record: %w", err)
	}

	if err := s.db.WithContext(ctx).Table(s.tableName).Where("id = ?", batch.ID).Updates(record).Error; err != nil {
		return fmt.Errorf("failed to update batch: %w", err)
	}

	return nil
}

// DeleteBatch deletes a job batch
func (s *DatabaseBatchStore) DeleteBatch(ctx context.Context, batchID string) error {
	if err := s.db.WithContext(ctx).Table(s.tableName).Where("id = ?", batchID).Delete(&BatchRecord{}).Error; err != nil {
		return fmt.Errorf("failed to delete batch: %w", err)
	}

	return nil
}

// ListBatches lists job batches with pagination
func (s *DatabaseBatchStore) ListBatches(ctx context.Context, limit, offset int) ([]*JobBatch, error) {
	var records []BatchRecord

	query := s.db.WithContext(ctx).Table(s.tableName).Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to list batches: %w", err)
	}

	batches := make([]*JobBatch, 0, len(records))
	for _, record := range records {
		batch, err := s.recordToBatch(&record)
		if err != nil {
			continue // Skip invalid records
		}
		batches = append(batches, batch)
	}

	return batches, nil
}

// PruneBatches removes old batches
func (s *DatabaseBatchStore) PruneBatches(ctx context.Context, before time.Time) (int64, error) {
	result := s.db.WithContext(ctx).Table(s.tableName).Where("created_at < ?", before).Delete(&BatchRecord{})
	if result.Error != nil {
		return 0, fmt.Errorf("failed to prune batches: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// Helper methods

// batchToRecord converts a JobBatch to a BatchRecord
func (s *DatabaseBatchStore) batchToRecord(batch *JobBatch) (*BatchRecord, error) {
	// Serialize options
	optionsData, err := json.Marshal(batch.Options)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize options: %w", err)
	}

	// Serialize jobs
	jobsData, err := json.Marshal(batch.Jobs)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize jobs: %w", err)
	}

	// Serialize metadata
	metadataData, err := json.Marshal(batch.Metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize metadata: %w", err)
	}

	record := &BatchRecord{
		ID:               batch.ID,
		Name:             batch.Name,
		TotalJobs:        batch.TotalJobs,
		PendingJobs:      batch.PendingJobs,
		ProcessedJobs:    batch.ProcessedJobs,
		FailedJobs:       batch.FailedJobs,
		CancelledJobs:    batch.CancelledJobs,
		Status:           string(batch.Status),
		CreatedAt:        batch.CreatedAt,
		UpdatedAt:        batch.UpdatedAt,
		CompletedAt:      batch.CompletedAt,
		CancelledAt:      batch.CancelledAt,
		FailedAt:         batch.FailedAt,
		Options:          string(optionsData),
		Jobs:             string(jobsData),
		Metadata:         string(metadataData),
		AllowFailures:    batch.AllowFailures,
		FailureThreshold: batch.FailureThreshold,
	}

	return record, nil
}

// recordToBatch converts a BatchRecord to a JobBatch
func (s *DatabaseBatchStore) recordToBatch(record *BatchRecord) (*JobBatch, error) {
	// Deserialize options
	var options BatchOptions
	if err := json.Unmarshal([]byte(record.Options), &options); err != nil {
		return nil, fmt.Errorf("failed to deserialize options: %w", err)
	}

	// Deserialize jobs
	var jobs []BatchJob
	if err := json.Unmarshal([]byte(record.Jobs), &jobs); err != nil {
		return nil, fmt.Errorf("failed to deserialize jobs: %w", err)
	}

	// Deserialize metadata
	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(record.Metadata), &metadata); err != nil {
		metadata = make(map[string]interface{})
	}

	batch := &JobBatch{
		ID:               record.ID,
		Name:             record.Name,
		TotalJobs:        record.TotalJobs,
		PendingJobs:      record.PendingJobs,
		ProcessedJobs:    record.ProcessedJobs,
		FailedJobs:       record.FailedJobs,
		CancelledJobs:    record.CancelledJobs,
		Status:           BatchStatus(record.Status),
		CreatedAt:        record.CreatedAt,
		UpdatedAt:        record.UpdatedAt,
		CompletedAt:      record.CompletedAt,
		CancelledAt:      record.CancelledAt,
		FailedAt:         record.FailedAt,
		Options:          options,
		Jobs:             jobs,
		Metadata:         metadata,
		AllowFailures:    record.AllowFailures,
		FailureThreshold: record.FailureThreshold,
	}

	return batch, nil
}

// CreateBatchTable creates the batch table if it doesn't exist
func (s *DatabaseBatchStore) CreateBatchTable() error {
	return s.db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id VARCHAR(26) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			total_jobs INTEGER NOT NULL DEFAULT 0,
			pending_jobs INTEGER NOT NULL DEFAULT 0,
			processed_jobs INTEGER NOT NULL DEFAULT 0,
			failed_jobs INTEGER NOT NULL DEFAULT 0,
			cancelled_jobs INTEGER NOT NULL DEFAULT 0,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			completed_at TIMESTAMP NULL,
			cancelled_at TIMESTAMP NULL,
			failed_at TIMESTAMP NULL,
			options TEXT,
			jobs TEXT,
			metadata TEXT,
			allow_failures BOOLEAN NOT NULL DEFAULT FALSE,
			failure_threshold INTEGER NOT NULL DEFAULT 0
		);
	`, s.tableName)).Error
}

// CreateIndexes creates indexes for better performance
func (s *DatabaseBatchStore) CreateIndexes() error {
	indexes := []string{
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_status ON %s(status)", s.tableName, s.tableName),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_created_at ON %s(created_at)", s.tableName, s.tableName),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_name ON %s(name)", s.tableName, s.tableName),
	}

	for _, indexSQL := range indexes {
		if err := s.db.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// MemoryBatchStore implements BatchStore using in-memory storage
type MemoryBatchStore struct {
	batches map[string]*JobBatch
	mutex   sync.RWMutex
}

// NewMemoryBatchStore creates a new memory batch store
func NewMemoryBatchStore() *MemoryBatchStore {
	return &MemoryBatchStore{
		batches: make(map[string]*JobBatch),
	}
}

// StoreBatch stores a job batch in memory
func (s *MemoryBatchStore) StoreBatch(ctx context.Context, batch *JobBatch) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Deep copy the batch to avoid reference issues
	batchCopy := *batch
	batchCopy.Jobs = make([]BatchJob, len(batch.Jobs))
	copy(batchCopy.Jobs, batch.Jobs)

	if batch.Metadata != nil {
		batchCopy.Metadata = make(map[string]interface{})
		for k, v := range batch.Metadata {
			batchCopy.Metadata[k] = v
		}
	}

	s.batches[batch.ID] = &batchCopy
	return nil
}

// GetBatch retrieves a job batch by ID from memory
func (s *MemoryBatchStore) GetBatch(ctx context.Context, batchID string) (*JobBatch, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	batch, exists := s.batches[batchID]
	if !exists {
		return nil, fmt.Errorf("batch not found: %s", batchID)
	}

	// Return a copy to avoid reference issues
	batchCopy := *batch
	batchCopy.Jobs = make([]BatchJob, len(batch.Jobs))
	copy(batchCopy.Jobs, batch.Jobs)

	if batch.Metadata != nil {
		batchCopy.Metadata = make(map[string]interface{})
		for k, v := range batch.Metadata {
			batchCopy.Metadata[k] = v
		}
	}

	return &batchCopy, nil
}

// UpdateBatch updates a job batch in memory
func (s *MemoryBatchStore) UpdateBatch(ctx context.Context, batch *JobBatch) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.batches[batch.ID]; !exists {
		return fmt.Errorf("batch not found: %s", batch.ID)
	}

	// Deep copy the batch
	batchCopy := *batch
	batchCopy.Jobs = make([]BatchJob, len(batch.Jobs))
	copy(batchCopy.Jobs, batch.Jobs)

	if batch.Metadata != nil {
		batchCopy.Metadata = make(map[string]interface{})
		for k, v := range batch.Metadata {
			batchCopy.Metadata[k] = v
		}
	}

	s.batches[batch.ID] = &batchCopy
	return nil
}

// DeleteBatch deletes a job batch from memory
func (s *MemoryBatchStore) DeleteBatch(ctx context.Context, batchID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.batches, batchID)
	return nil
}

// ListBatches lists job batches with pagination from memory
func (s *MemoryBatchStore) ListBatches(ctx context.Context, limit, offset int) ([]*JobBatch, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Convert map to slice and sort by creation time
	batches := make([]*JobBatch, 0, len(s.batches))
	for _, batch := range s.batches {
		batchCopy := *batch
		batchCopy.Jobs = make([]BatchJob, len(batch.Jobs))
		copy(batchCopy.Jobs, batch.Jobs)

		if batch.Metadata != nil {
			batchCopy.Metadata = make(map[string]interface{})
			for k, v := range batch.Metadata {
				batchCopy.Metadata[k] = v
			}
		}

		batches = append(batches, &batchCopy)
	}

	// Sort by creation time (newest first)
	for i := 0; i < len(batches)-1; i++ {
		for j := i + 1; j < len(batches); j++ {
			if batches[i].CreatedAt.Before(batches[j].CreatedAt) {
				batches[i], batches[j] = batches[j], batches[i]
			}
		}
	}

	// Apply pagination
	start := offset
	if start >= len(batches) {
		return []*JobBatch{}, nil
	}

	end := start + limit
	if limit <= 0 || end > len(batches) {
		end = len(batches)
	}

	return batches[start:end], nil
}

// PruneBatches removes old batches from memory
func (s *MemoryBatchStore) PruneBatches(ctx context.Context, before time.Time) (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	var pruned int64
	for id, batch := range s.batches {
		if batch.CreatedAt.Before(before) {
			delete(s.batches, id)
			pruned++
		}
	}

	return pruned, nil
}
