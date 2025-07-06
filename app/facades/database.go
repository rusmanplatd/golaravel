package facades

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
)

// DB provides Laravel-like database facade
type DB struct {
	transactionManager *database.TransactionManager
}

var dbInstance *DB

// SetDBInstance sets the global database instance
func SetDBInstance(db *DB) {
	dbInstance = db
}

// GetDBInstance returns the global database instance
func GetDBInstance() *DB {
	return dbInstance
}

// Transaction executes a function within a database transaction
func Transaction(ctx context.Context, fn database.TransactionFunc) error {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.Transaction(ctx, fn)
}

// TransactionWithTimeout executes a function within a transaction with timeout
func TransactionWithTimeout(ctx context.Context, timeout time.Duration, fn database.TransactionFunc) error {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.TransactionWithOptions(ctx, fn, database.TransactionOptions{
		Timeout: timeout,
	})
}

// TransactionWithRetry executes a function within a transaction with retry logic
func TransactionWithRetry(ctx context.Context, fn database.TransactionFunc) error {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.TransactionWithRetry(ctx, fn)
}

// BeginTransaction starts a new transaction
func BeginTransaction(ctx context.Context) (*database.Transaction, error) {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.Begin(ctx)
}

// CommitTransaction commits a transaction
func CommitTransaction(tx *database.Transaction) error {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.Commit(tx)
}

// RollbackTransaction rolls back a transaction
func RollbackTransaction(tx *database.Transaction) error {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.Rollback(tx)
}

// GetTransactionMetrics returns transaction metrics
func GetTransactionMetrics() *database.TransactionMetrics {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.GetMetrics()
}

// GetActiveTransactions returns all active transactions
func GetActiveTransactions() map[string]*database.Transaction {
	if dbInstance == nil {
		panic("Database facade not initialized")
	}
	return dbInstance.transactionManager.GetActiveTransactions()
}

// Laravel-like helper methods

// AtomicTransaction executes multiple operations atomically
func AtomicTransaction(ctx context.Context, operations ...func(*gorm.DB) error) error {
	return Transaction(ctx, func(tx *gorm.DB) error {
		for _, operation := range operations {
			if err := operation(tx); err != nil {
				return err
			}
		}
		return nil
	})
}

// ConditionalTransaction executes a transaction only if condition is true
func ConditionalTransaction(ctx context.Context, condition bool, fn database.TransactionFunc) error {
	if !condition {
		return nil
	}
	return Transaction(ctx, fn)
}

// TransactionWithCallback executes a transaction with success/failure callbacks
func TransactionWithCallback(ctx context.Context, fn database.TransactionFunc, onSuccess, onFailure func()) error {
	err := Transaction(ctx, fn)
	if err != nil && onFailure != nil {
		onFailure()
	} else if err == nil && onSuccess != nil {
		onSuccess()
	}
	return err
}

// BatchTransaction executes multiple functions in separate transactions
func BatchTransaction(ctx context.Context, functions ...database.TransactionFunc) []error {
	errors := make([]error, len(functions))
	for i, fn := range functions {
		errors[i] = Transaction(ctx, fn)
	}
	return errors
}

// ParallelTransaction executes multiple functions in parallel transactions
func ParallelTransaction(ctx context.Context, functions ...database.TransactionFunc) []error {
	errors := make([]error, len(functions))
	done := make(chan bool, len(functions))

	for i, fn := range functions {
		go func(index int, function database.TransactionFunc) {
			errors[index] = Transaction(ctx, function)
			done <- true
		}(i, fn)
	}

	// Wait for all transactions to complete
	for i := 0; i < len(functions); i++ {
		<-done
	}

	return errors
}

// NewDB creates a new database facade instance
func NewDB(transactionManager *database.TransactionManager) *DB {
	return &DB{
		transactionManager: transactionManager,
	}
}
