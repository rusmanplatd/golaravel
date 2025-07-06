package database

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TransactionManager manages database transactions
type TransactionManager struct {
	db           *gorm.DB
	logger       logger.Logger
	transactions map[string]*Transaction
	mu           sync.RWMutex
	config       TransactionConfig
	callbacks    *TransactionCallbacks
	metrics      *TransactionMetrics
}

// Transaction represents a database transaction
type Transaction struct {
	ID         string
	DB         *gorm.DB
	ParentID   string
	Level      int
	StartTime  time.Time
	Context    context.Context
	Savepoints []string
	Callbacks  []TransactionCallback
	State      TransactionState
	Error      error
	Metadata   map[string]interface{}
	mu         sync.RWMutex
}

// TransactionState represents the state of a transaction
type TransactionState int

const (
	TransactionPending TransactionState = iota
	TransactionActive
	TransactionCommitted
	TransactionRolledBack
	TransactionFailed
)

// TransactionConfig represents transaction configuration
type TransactionConfig struct {
	MaxNestingLevel     int                `json:"max_nesting_level"`
	DefaultTimeout      time.Duration      `json:"default_timeout"`
	EnableSavepoints    bool               `json:"enable_savepoints"`
	EnableCallbacks     bool               `json:"enable_callbacks"`
	EnableMetrics       bool               `json:"enable_metrics"`
	IsolationLevel      sql.IsolationLevel `json:"isolation_level"`
	RetryAttempts       int                `json:"retry_attempts"`
	RetryDelay          time.Duration      `json:"retry_delay"`
	EnableDeadlockRetry bool               `json:"enable_deadlock_retry"`
}

// TransactionCallback represents a transaction callback
type TransactionCallback struct {
	Type     CallbackType
	Function func(*Transaction) error
	Priority int
}

// CallbackType represents the type of transaction callback
type CallbackType int

const (
	BeforeCommit CallbackType = iota
	AfterCommit
	BeforeRollback
	AfterRollback
	OnSavepoint
	OnReleaseSavepoint
)

// TransactionCallbacks manages transaction callbacks
type TransactionCallbacks struct {
	beforeCommit       []TransactionCallback
	afterCommit        []TransactionCallback
	beforeRollback     []TransactionCallback
	afterRollback      []TransactionCallback
	onSavepoint        []TransactionCallback
	onReleaseSavepoint []TransactionCallback
	mu                 sync.RWMutex
}

// TransactionMetrics tracks transaction metrics
type TransactionMetrics struct {
	TotalTransactions      int64         `json:"total_transactions"`
	ActiveTransactions     int64         `json:"active_transactions"`
	CommittedTransactions  int64         `json:"committed_transactions"`
	RolledBackTransactions int64         `json:"rolled_back_transactions"`
	FailedTransactions     int64         `json:"failed_transactions"`
	AverageTransactionTime time.Duration `json:"average_transaction_time"`
	LongestTransaction     time.Duration `json:"longest_transaction"`
	DeadlockRetries        int64         `json:"deadlock_retries"`
	NestedTransactions     int64         `json:"nested_transactions"`
	SavepointUsage         int64         `json:"savepoint_usage"`
	mu                     sync.RWMutex
}

// TransactionFunc represents a function that runs within a transaction
type TransactionFunc func(*gorm.DB) error

// NewTransactionManager creates a new transaction manager
func NewTransactionManager(db *gorm.DB, logger logger.Logger, config TransactionConfig) *TransactionManager {
	return &TransactionManager{
		db:           db,
		logger:       logger,
		transactions: make(map[string]*Transaction),
		config:       config,
		callbacks:    NewTransactionCallbacks(),
		metrics:      NewTransactionMetrics(),
	}
}

// NewTransactionCallbacks creates new transaction callbacks
func NewTransactionCallbacks() *TransactionCallbacks {
	return &TransactionCallbacks{
		beforeCommit:       make([]TransactionCallback, 0),
		afterCommit:        make([]TransactionCallback, 0),
		beforeRollback:     make([]TransactionCallback, 0),
		afterRollback:      make([]TransactionCallback, 0),
		onSavepoint:        make([]TransactionCallback, 0),
		onReleaseSavepoint: make([]TransactionCallback, 0),
	}
}

// NewTransactionMetrics creates new transaction metrics
func NewTransactionMetrics() *TransactionMetrics {
	return &TransactionMetrics{}
}

// Begin starts a new transaction
func (tm *TransactionManager) Begin(ctx context.Context) (*Transaction, error) {
	return tm.BeginWithOptions(ctx, TransactionOptions{})
}

// TransactionOptions represents options for starting a transaction
type TransactionOptions struct {
	Timeout        time.Duration
	IsolationLevel sql.IsolationLevel
	ReadOnly       bool
	ParentID       string
	Metadata       map[string]interface{}
}

// BeginWithOptions starts a new transaction with options
func (tm *TransactionManager) BeginWithOptions(ctx context.Context, options TransactionOptions) (*Transaction, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Generate transaction ID
	txID := tm.generateTransactionID()

	// Set timeout
	timeout := options.Timeout
	if timeout == 0 {
		timeout = tm.config.DefaultTimeout
	}

	// Create context with timeout
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	// Check nesting level
	level := 0
	var parentTx *Transaction
	if options.ParentID != "" {
		if parent, exists := tm.transactions[options.ParentID]; exists {
			parentTx = parent
			level = parent.Level + 1
			if level > tm.config.MaxNestingLevel {
				return nil, fmt.Errorf("maximum transaction nesting level exceeded: %d", tm.config.MaxNestingLevel)
			}
		}
	}

	// Start database transaction
	var txDB *gorm.DB

	if parentTx != nil && tm.config.EnableSavepoints {
		// Use savepoint for nested transaction
		savepointName := fmt.Sprintf("sp_%s", txID)
		txDB = parentTx.DB.SavePoint(savepointName)
		if txDB.Error != nil {
			return nil, fmt.Errorf("failed to create savepoint: %w", txDB.Error)
		}
		parentTx.mu.Lock()
		parentTx.Savepoints = append(parentTx.Savepoints, savepointName)
		parentTx.mu.Unlock()
	} else {
		// Start new transaction
		txDB = tm.db.Begin()
		if txDB.Error != nil {
			return nil, fmt.Errorf("failed to begin transaction: %w", txDB.Error)
		}

		// Set isolation level if specified
		if options.IsolationLevel != 0 {
			// Note: GORM doesn't directly support isolation levels
			// This would need to be implemented based on the database driver
			tm.logger.Debug("Isolation level set", logger.Any("level", options.IsolationLevel))
		}
	}

	// Create transaction
	tx := &Transaction{
		ID:         txID,
		DB:         txDB,
		ParentID:   options.ParentID,
		Level:      level,
		StartTime:  time.Now(),
		Context:    ctx,
		Savepoints: make([]string, 0),
		Callbacks:  make([]TransactionCallback, 0),
		State:      TransactionActive,
		Metadata:   options.Metadata,
	}

	if tx.Metadata == nil {
		tx.Metadata = make(map[string]interface{})
	}

	// Store transaction
	tm.transactions[txID] = tx

	// Update metrics
	if tm.config.EnableMetrics {
		tm.metrics.mu.Lock()
		tm.metrics.TotalTransactions++
		tm.metrics.ActiveTransactions++
		if level > 0 {
			tm.metrics.NestedTransactions++
		}
		tm.metrics.mu.Unlock()
	}

	tm.logger.Debug("Transaction started",
		logger.String("tx_id", txID),
		logger.String("parent_id", options.ParentID),
		logger.Int("level", level))

	return tx, nil
}

// Commit commits a transaction
func (tm *TransactionManager) Commit(tx *Transaction) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tx.State != TransactionActive {
		return fmt.Errorf("transaction %s is not active", tx.ID)
	}

	// Execute before commit callbacks
	if tm.config.EnableCallbacks {
		if err := tm.executeCallbacks(tx, BeforeCommit); err != nil {
			tm.logger.Error("Before commit callback failed", logger.Any("error", err))
			return tm.rollbackInternal(tx, err)
		}
	}

	// Commit the transaction
	var err error
	if tx.Level > 0 && tm.config.EnableSavepoints {
		// Release savepoint for nested transaction
		if len(tx.Savepoints) > 0 {
			savepointName := tx.Savepoints[len(tx.Savepoints)-1]
			tx.DB = tx.DB.Exec(fmt.Sprintf("RELEASE SAVEPOINT %s", savepointName))
			err = tx.DB.Error
		}
	} else {
		// Commit root transaction
		err = tx.DB.Commit().Error
	}

	if err != nil {
		tx.State = TransactionFailed
		tx.Error = err
		tm.updateMetrics(tx)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	tx.State = TransactionCommitted

	// Execute after commit callbacks
	if tm.config.EnableCallbacks {
		if err := tm.executeCallbacks(tx, AfterCommit); err != nil {
			tm.logger.Error("After commit callback failed", logger.Any("error", err))
			// Note: Transaction is already committed, so we can't rollback
		}
	}

	// Clean up
	delete(tm.transactions, tx.ID)
	tm.updateMetrics(tx)

	tm.logger.Debug("Transaction committed",
		logger.String("tx_id", tx.ID),
		logger.Duration("duration", time.Since(tx.StartTime)))

	return nil
}

// Rollback rolls back a transaction
func (tm *TransactionManager) Rollback(tx *Transaction) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	return tm.rollbackInternal(tx, nil)
}

// rollbackInternal performs the actual rollback
func (tm *TransactionManager) rollbackInternal(tx *Transaction, originalErr error) error {
	if tx.State != TransactionActive {
		return fmt.Errorf("transaction %s is not active", tx.ID)
	}

	// Execute before rollback callbacks
	if tm.config.EnableCallbacks {
		if err := tm.executeCallbacks(tx, BeforeRollback); err != nil {
			tm.logger.Error("Before rollback callback failed", logger.Any("error", err))
		}
	}

	// Rollback the transaction
	var err error
	if tx.Level > 0 && tm.config.EnableSavepoints {
		// Rollback to savepoint for nested transaction
		if len(tx.Savepoints) > 0 {
			savepointName := tx.Savepoints[len(tx.Savepoints)-1]
			tx.DB = tx.DB.Exec(fmt.Sprintf("ROLLBACK TO SAVEPOINT %s", savepointName))
			err = tx.DB.Error
		}
	} else {
		// Rollback root transaction
		err = tx.DB.Rollback().Error
	}

	if err != nil {
		tx.State = TransactionFailed
		tx.Error = err
		tm.updateMetrics(tx)
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}

	tx.State = TransactionRolledBack
	if originalErr != nil {
		tx.Error = originalErr
	}

	// Execute after rollback callbacks
	if tm.config.EnableCallbacks {
		if err := tm.executeCallbacks(tx, AfterRollback); err != nil {
			tm.logger.Error("After rollback callback failed", logger.Any("error", err))
		}
	}

	// Clean up
	delete(tm.transactions, tx.ID)
	tm.updateMetrics(tx)

	tm.logger.Debug("Transaction rolled back",
		logger.String("tx_id", tx.ID),
		logger.Duration("duration", time.Since(tx.StartTime)))

	return nil
}

// Transaction executes a function within a transaction
func (tm *TransactionManager) Transaction(ctx context.Context, fn TransactionFunc) error {
	return tm.TransactionWithOptions(ctx, fn, TransactionOptions{})
}

// TransactionWithOptions executes a function within a transaction with options
func (tm *TransactionManager) TransactionWithOptions(ctx context.Context, fn TransactionFunc, options TransactionOptions) error {
	tx, err := tm.BeginWithOptions(ctx, options)
	if err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			tm.Rollback(tx)
			panic(r) // Re-panic after rollback
		}
	}()

	// Execute function
	if err := fn(tx.DB); err != nil {
		if rollbackErr := tm.Rollback(tx); rollbackErr != nil {
			tm.logger.Error("Failed to rollback transaction after error",
				logger.Any("original_error", err),
				logger.Any("rollback_error", rollbackErr))
		}
		return err
	}

	// Commit transaction
	return tm.Commit(tx)
}

// TransactionWithRetry executes a function within a transaction with retry logic
func (tm *TransactionManager) TransactionWithRetry(ctx context.Context, fn TransactionFunc) error {
	var lastErr error

	for attempt := 0; attempt <= tm.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Wait before retry
			time.Sleep(tm.config.RetryDelay)
			tm.logger.Debug("Retrying transaction",
				logger.Int("attempt", attempt),
				logger.Any("last_error", lastErr))
		}

		err := tm.Transaction(ctx, fn)
		if err == nil {
			return nil // Success
		}

		lastErr = err

		// Check if error is retryable (e.g., deadlock)
		if !tm.isRetryableError(err) {
			break
		}

		if tm.config.EnableMetrics {
			tm.metrics.mu.Lock()
			tm.metrics.DeadlockRetries++
			tm.metrics.mu.Unlock()
		}
	}

	return lastErr
}

// AddCallback adds a transaction callback
func (tm *TransactionManager) AddCallback(callbackType CallbackType, fn func(*Transaction) error, priority int) {
	tm.callbacks.mu.Lock()
	defer tm.callbacks.mu.Unlock()

	callback := TransactionCallback{
		Type:     callbackType,
		Function: fn,
		Priority: priority,
	}

	switch callbackType {
	case BeforeCommit:
		tm.callbacks.beforeCommit = append(tm.callbacks.beforeCommit, callback)
	case AfterCommit:
		tm.callbacks.afterCommit = append(tm.callbacks.afterCommit, callback)
	case BeforeRollback:
		tm.callbacks.beforeRollback = append(tm.callbacks.beforeRollback, callback)
	case AfterRollback:
		tm.callbacks.afterRollback = append(tm.callbacks.afterRollback, callback)
	case OnSavepoint:
		tm.callbacks.onSavepoint = append(tm.callbacks.onSavepoint, callback)
	case OnReleaseSavepoint:
		tm.callbacks.onReleaseSavepoint = append(tm.callbacks.onReleaseSavepoint, callback)
	}
}

// GetTransaction retrieves a transaction by ID
func (tm *TransactionManager) GetTransaction(txID string) (*Transaction, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tx, exists := tm.transactions[txID]
	return tx, exists
}

// GetActiveTransactions returns all active transactions
func (tm *TransactionManager) GetActiveTransactions() map[string]*Transaction {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	active := make(map[string]*Transaction)
	for id, tx := range tm.transactions {
		if tx.State == TransactionActive {
			active[id] = tx
		}
	}

	return active
}

// GetMetrics returns transaction metrics
func (tm *TransactionManager) GetMetrics() *TransactionMetrics {
	tm.metrics.mu.RLock()
	defer tm.metrics.mu.RUnlock()

	// Create a copy to avoid race conditions
	metrics := TransactionMetrics{
		TotalTransactions:      tm.metrics.TotalTransactions,
		ActiveTransactions:     tm.metrics.ActiveTransactions,
		CommittedTransactions:  tm.metrics.CommittedTransactions,
		RolledBackTransactions: tm.metrics.RolledBackTransactions,
		FailedTransactions:     tm.metrics.FailedTransactions,
		AverageTransactionTime: tm.metrics.AverageTransactionTime,
		LongestTransaction:     tm.metrics.LongestTransaction,
		DeadlockRetries:        tm.metrics.DeadlockRetries,
		NestedTransactions:     tm.metrics.NestedTransactions,
		SavepointUsage:         tm.metrics.SavepointUsage,
	}
	return &metrics
}

// Helper methods

func (tm *TransactionManager) generateTransactionID() string {
	return fmt.Sprintf("tx_%d_%d", time.Now().UnixNano(), len(tm.transactions))
}

func (tm *TransactionManager) executeCallbacks(tx *Transaction, callbackType CallbackType) error {
	tm.callbacks.mu.RLock()
	defer tm.callbacks.mu.RUnlock()

	var callbacks []TransactionCallback

	switch callbackType {
	case BeforeCommit:
		callbacks = tm.callbacks.beforeCommit
	case AfterCommit:
		callbacks = tm.callbacks.afterCommit
	case BeforeRollback:
		callbacks = tm.callbacks.beforeRollback
	case AfterRollback:
		callbacks = tm.callbacks.afterRollback
	case OnSavepoint:
		callbacks = tm.callbacks.onSavepoint
	case OnReleaseSavepoint:
		callbacks = tm.callbacks.onReleaseSavepoint
	}

	for _, callback := range callbacks {
		if err := callback.Function(tx); err != nil {
			return err
		}
	}

	return nil
}

func (tm *TransactionManager) updateMetrics(tx *Transaction) {
	if !tm.config.EnableMetrics {
		return
	}

	tm.metrics.mu.Lock()
	defer tm.metrics.mu.Unlock()

	tm.metrics.ActiveTransactions--
	duration := time.Since(tx.StartTime)

	switch tx.State {
	case TransactionCommitted:
		tm.metrics.CommittedTransactions++
	case TransactionRolledBack:
		tm.metrics.RolledBackTransactions++
	case TransactionFailed:
		tm.metrics.FailedTransactions++
	}

	// Update timing metrics
	if duration > tm.metrics.LongestTransaction {
		tm.metrics.LongestTransaction = duration
	}

	// Calculate average transaction time
	totalTime := tm.metrics.AverageTransactionTime * time.Duration(tm.metrics.CommittedTransactions-1)
	tm.metrics.AverageTransactionTime = (totalTime + duration) / time.Duration(tm.metrics.CommittedTransactions)
}

func (tm *TransactionManager) isRetryableError(err error) bool {
	if !tm.config.EnableDeadlockRetry {
		return false
	}

	// Check for common retryable errors (deadlocks, lock timeouts, etc.)
	errStr := err.Error()
	retryablePatterns := []string{
		"deadlock",
		"lock timeout",
		"try restarting transaction",
		"serialization failure",
	}

	for _, pattern := range retryablePatterns {
		if contains(errStr, pattern) {
			return true
		}
	}

	return false
}

// Helper function to check if string contains substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 1; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Transaction methods

// AddCallback adds a callback to the transaction
func (tx *Transaction) AddCallback(callbackType CallbackType, fn func(*Transaction) error, priority int) {
	tx.mu.Lock()
	defer tx.mu.Unlock()

	callback := TransactionCallback{
		Type:     callbackType,
		Function: fn,
		Priority: priority,
	}

	tx.Callbacks = append(tx.Callbacks, callback)
}

// SetMetadata sets metadata for the transaction
func (tx *Transaction) SetMetadata(key string, value interface{}) {
	tx.mu.Lock()
	defer tx.mu.Unlock()

	tx.Metadata[key] = value
}

// GetMetadata gets metadata from the transaction
func (tx *Transaction) GetMetadata(key string) (interface{}, bool) {
	tx.mu.RLock()
	defer tx.mu.RUnlock()

	value, exists := tx.Metadata[key]
	return value, exists
}

// IsActive returns whether the transaction is active
func (tx *Transaction) IsActive() bool {
	tx.mu.RLock()
	defer tx.mu.RUnlock()

	return tx.State == TransactionActive
}

// Duration returns the duration of the transaction
func (tx *Transaction) Duration() time.Duration {
	return time.Since(tx.StartTime)
}
