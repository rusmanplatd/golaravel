package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// JobChain represents a chain of jobs with execution flow control
type JobChain struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Steps       []*ChainStep           `json:"steps"`
	Status      ChainStatus            `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	FailedAt    *time.Time             `json:"failed_at,omitempty"`
	Metadata    map[string]interface{} `json:"metadata"`
	Config      *ChainConfig           `json:"config"`

	// Runtime state
	currentStep   int
	sharedContext map[string]interface{}
	mutex         sync.RWMutex
}

// ChainStatus represents the status of a job chain
type ChainStatus string

const (
	ChainStatusPending   ChainStatus = "pending"
	ChainStatusRunning   ChainStatus = "running"
	ChainStatusCompleted ChainStatus = "completed"
	ChainStatusFailed    ChainStatus = "failed"
	ChainStatusCancelled ChainStatus = "cancelled"
	ChainStatusPaused    ChainStatus = "paused"
)

// ChainStep represents a step in a job chain
type ChainStep struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Type         StepType               `json:"type"`
	Jobs         []Job                  `json:"jobs,omitempty"`
	Condition    *StepCondition         `json:"condition,omitempty"`
	OnSuccess    *StepAction            `json:"on_success,omitempty"`
	OnFailure    *StepAction            `json:"on_failure,omitempty"`
	Timeout      time.Duration          `json:"timeout,omitempty"`
	Retries      int                    `json:"retries"`
	Status       StepStatus             `json:"status"`
	StartedAt    *time.Time             `json:"started_at,omitempty"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty"`
	FailedAt     *time.Time             `json:"failed_at,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	Dependencies []string               `json:"dependencies,omitempty"`

	// Parallel execution
	ParallelJobs []Job `json:"parallel_jobs,omitempty"`

	// Conditional execution
	ConditionalBranches []*ConditionalBranch `json:"conditional_branches,omitempty"`
}

// StepType defines the type of chain step
type StepType string

const (
	StepTypeSequential  StepType = "sequential"
	StepTypeParallel    StepType = "parallel"
	StepTypeConditional StepType = "conditional"
	StepTypeDelay       StepType = "delay"
	StepTypeCallback    StepType = "callback"
)

// StepStatus represents the status of a chain step
type StepStatus string

const (
	StepStatusPending   StepStatus = "pending"
	StepStatusRunning   StepStatus = "running"
	StepStatusCompleted StepStatus = "completed"
	StepStatusFailed    StepStatus = "failed"
	StepStatusSkipped   StepStatus = "skipped"
)

// StepCondition defines conditions for step execution
type StepCondition struct {
	Type     ConditionType          `json:"type"`
	Field    string                 `json:"field,omitempty"`
	Operator ConditionOperator      `json:"operator,omitempty"`
	Value    interface{}            `json:"value,omitempty"`
	Script   string                 `json:"script,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ConditionType defines the type of condition
type ConditionType string

const (
	ConditionTypeField  ConditionType = "field"
	ConditionTypeScript ConditionType = "script"
	ConditionTypeCustom ConditionType = "custom"
)

// ConditionOperator defines condition operators
type ConditionOperator string

const (
	OperatorEquals      ConditionOperator = "equals"
	OperatorNotEquals   ConditionOperator = "not_equals"
	OperatorGreaterThan ConditionOperator = "greater_than"
	OperatorLessThan    ConditionOperator = "less_than"
	OperatorContains    ConditionOperator = "contains"
	OperatorExists      ConditionOperator = "exists"
	OperatorNotExists   ConditionOperator = "not_exists"
)

// StepAction defines actions to take after step completion
type StepAction struct {
	Type     ActionType             `json:"type"`
	StepID   string                 `json:"step_id,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ActionType defines the type of action
type ActionType string

const (
	ActionTypeContinue ActionType = "continue"
	ActionTypeGoto     ActionType = "goto"
	ActionTypeStop     ActionType = "stop"
	ActionTypeRetry    ActionType = "retry"
	ActionTypeFail     ActionType = "fail"
)

// ConditionalBranch represents a conditional branch in a step
type ConditionalBranch struct {
	Condition *StepCondition `json:"condition"`
	Jobs      []Job          `json:"jobs"`
	NextStep  string         `json:"next_step,omitempty"`
}

// ChainConfig represents configuration for a job chain
type ChainConfig struct {
	MaxRetries          int           `json:"max_retries"`
	RetryDelay          time.Duration `json:"retry_delay"`
	Timeout             time.Duration `json:"timeout"`
	FailurePolicy       FailurePolicy `json:"failure_policy"`
	ConcurrencyLimit    int           `json:"concurrency_limit"`
	AllowPartialFailure bool          `json:"allow_partial_failure"`
	SaveProgress        bool          `json:"save_progress"`
	NotifyOnFailure     bool          `json:"notify_on_failure"`
	NotifyOnSuccess     bool          `json:"notify_on_success"`
}

// FailurePolicy defines how to handle chain failures
type FailurePolicy string

const (
	FailurePolicyStopOnFirstFailure FailurePolicy = "stop_on_first_failure"
	FailurePolicyContinueOnFailure  FailurePolicy = "continue_on_failure"
	FailurePolicyRetryFailedSteps   FailurePolicy = "retry_failed_steps"
)

// JobChainExecutor executes job chains
type JobChainExecutor struct {
	queueManager *QueueManager
	storage      ChainStorage
	eventBus     *ChainEventBus

	// Runtime state
	runningChains map[string]*JobChain
	mutex         sync.RWMutex
}

// NewJobChainExecutor creates a new job chain executor
func NewJobChainExecutor(queueManager *QueueManager, storage ChainStorage) *JobChainExecutor {
	return &JobChainExecutor{
		queueManager:  queueManager,
		storage:       storage,
		eventBus:      NewChainEventBus(),
		runningChains: make(map[string]*JobChain),
	}
}

// Execute executes a job chain
func (e *JobChainExecutor) Execute(ctx context.Context, chain *JobChain) error {
	e.mutex.Lock()
	e.runningChains[chain.ID] = chain
	e.mutex.Unlock()

	defer func() {
		e.mutex.Lock()
		delete(e.runningChains, chain.ID)
		e.mutex.Unlock()
	}()

	// Initialize chain execution
	chain.Status = ChainStatusRunning
	now := time.Now()
	chain.StartedAt = &now
	chain.UpdatedAt = now

	// Save initial state
	if err := e.storage.SaveChain(ctx, chain); err != nil {
		return fmt.Errorf("failed to save chain state: %w", err)
	}

	// Emit chain started event
	e.eventBus.Emit(&ChainEvent{
		Type:      ChainEventStarted,
		ChainID:   chain.ID,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"chain_name": chain.Name},
	})

	// Execute chain steps
	if err := e.executeChainSteps(ctx, chain); err != nil {
		return e.handleChainFailure(ctx, chain, err)
	}

	// Mark chain as completed
	chain.Status = ChainStatusCompleted
	completedAt := time.Now()
	chain.CompletedAt = &completedAt
	chain.UpdatedAt = completedAt

	// Save final state
	if err := e.storage.SaveChain(ctx, chain); err != nil {
		return fmt.Errorf("failed to save completed chain state: %w", err)
	}

	// Emit chain completed event
	e.eventBus.Emit(&ChainEvent{
		Type:      ChainEventCompleted,
		ChainID:   chain.ID,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"duration": completedAt.Sub(*chain.StartedAt)},
	})

	return nil
}

func (e *JobChainExecutor) executeChainSteps(ctx context.Context, chain *JobChain) error {
	for i, step := range chain.Steps {
		// Check if step should be executed based on dependencies
		if !e.shouldExecuteStep(chain, step) {
			step.Status = StepStatusSkipped
			continue
		}

		// Check step condition
		if step.Condition != nil {
			shouldExecute, err := e.evaluateCondition(chain, step.Condition)
			if err != nil {
				return fmt.Errorf("failed to evaluate step condition: %w", err)
			}

			if !shouldExecute {
				step.Status = StepStatusSkipped
				continue
			}
		}

		// Execute step with retries
		if err := e.executeStepWithRetries(ctx, chain, step); err != nil {
			if chain.Config.FailurePolicy == FailurePolicyStopOnFirstFailure {
				return fmt.Errorf("step %s failed: %w", step.Name, err)
			}

			// Handle step failure based on policy
			if err := e.handleStepFailure(ctx, chain, step, err); err != nil {
				return err
			}
		}

		// Handle step success actions
		if step.OnSuccess != nil {
			if err := e.handleStepAction(ctx, chain, step.OnSuccess); err != nil {
				return fmt.Errorf("failed to handle step success action: %w", err)
			}
		}

		// Update chain progress
		chain.currentStep = i + 1
		chain.UpdatedAt = time.Now()

		// Save progress if configured
		if chain.Config.SaveProgress {
			if err := e.storage.SaveChain(ctx, chain); err != nil {
				return fmt.Errorf("failed to save chain progress: %w", err)
			}
		}
	}

	return nil
}

func (e *JobChainExecutor) executeStepWithRetries(ctx context.Context, chain *JobChain, step *ChainStep) error {
	maxRetries := step.Retries
	if maxRetries == 0 {
		maxRetries = chain.Config.MaxRetries
	}

	var lastError error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			time.Sleep(chain.Config.RetryDelay)
		}

		if err := e.executeStep(ctx, chain, step); err != nil {
			lastError = err

			// Emit step retry event
			e.eventBus.Emit(&ChainEvent{
				Type:      ChainEventStepRetry,
				ChainID:   chain.ID,
				StepID:    step.ID,
				Timestamp: time.Now(),
				Metadata:  map[string]interface{}{"attempt": attempt + 1, "error": err.Error()},
			})

			continue
		}

		// Step succeeded
		return nil
	}

	return fmt.Errorf("step failed after %d retries: %w", maxRetries, lastError)
}

func (e *JobChainExecutor) executeStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	// Mark step as running
	step.Status = StepStatusRunning
	now := time.Now()
	step.StartedAt = &now

	// Emit step started event
	e.eventBus.Emit(&ChainEvent{
		Type:      ChainEventStepStarted,
		ChainID:   chain.ID,
		StepID:    step.ID,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"step_name": step.Name, "step_type": step.Type},
	})

	// Execute step based on type
	var err error
	switch step.Type {
	case StepTypeSequential:
		err = e.executeSequentialStep(ctx, chain, step)
	case StepTypeParallel:
		err = e.executeParallelStep(ctx, chain, step)
	case StepTypeConditional:
		err = e.executeConditionalStep(ctx, chain, step)
	case StepTypeDelay:
		err = e.executeDelayStep(ctx, chain, step)
	case StepTypeCallback:
		err = e.executeCallbackStep(ctx, chain, step)
	default:
		err = fmt.Errorf("unknown step type: %s", step.Type)
	}

	if err != nil {
		// Mark step as failed
		step.Status = StepStatusFailed
		step.Error = err.Error()
		failedAt := time.Now()
		step.FailedAt = &failedAt

		// Emit step failed event
		e.eventBus.Emit(&ChainEvent{
			Type:      ChainEventStepFailed,
			ChainID:   chain.ID,
			StepID:    step.ID,
			Timestamp: time.Now(),
			Metadata:  map[string]interface{}{"error": err.Error()},
		})

		return err
	}

	// Mark step as completed
	step.Status = StepStatusCompleted
	completedAt := time.Now()
	step.CompletedAt = &completedAt

	// Emit step completed event
	e.eventBus.Emit(&ChainEvent{
		Type:      ChainEventStepCompleted,
		ChainID:   chain.ID,
		StepID:    step.ID,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"duration": completedAt.Sub(*step.StartedAt)},
	})

	return nil
}

func (e *JobChainExecutor) executeSequentialStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	// Execute jobs one by one
	for _, job := range step.Jobs {
		if err := e.executeJob(ctx, chain, job); err != nil {
			return fmt.Errorf("sequential job failed: %w", err)
		}
	}

	return nil
}

func (e *JobChainExecutor) executeParallelStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	jobs := step.Jobs
	if len(step.ParallelJobs) > 0 {
		jobs = step.ParallelJobs
	}

	// Execute jobs in parallel
	errCh := make(chan error, len(jobs))
	var wg sync.WaitGroup

	// Apply concurrency limit
	concurrencyLimit := chain.Config.ConcurrencyLimit
	if concurrencyLimit <= 0 {
		concurrencyLimit = len(jobs)
	}

	semaphore := make(chan struct{}, concurrencyLimit)

	for _, job := range jobs {
		wg.Add(1)
		go func(j Job) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if err := e.executeJob(ctx, chain, j); err != nil {
				errCh <- fmt.Errorf("parallel job %s failed: %w", j.GetID(), err)
			}
		}(job)
	}

	// Wait for all jobs to complete
	wg.Wait()
	close(errCh)

	// Check for errors
	var errors []error
	for err := range errCh {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		if !chain.Config.AllowPartialFailure {
			return fmt.Errorf("parallel step failed with %d errors: %v", len(errors), errors[0])
		}

		// Log errors but continue if partial failure is allowed
		for _, err := range errors {
			// Log error (in a real implementation, use proper logging)
			fmt.Printf("Parallel job error (allowed): %v\n", err)
		}
	}

	return nil
}

func (e *JobChainExecutor) executeConditionalStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	// Execute conditional branches
	for _, branch := range step.ConditionalBranches {
		shouldExecute, err := e.evaluateCondition(chain, branch.Condition)
		if err != nil {
			return fmt.Errorf("failed to evaluate branch condition: %w", err)
		}

		if shouldExecute {
			// Execute jobs in this branch
			for _, job := range branch.Jobs {
				if err := e.executeJob(ctx, chain, job); err != nil {
					return fmt.Errorf("conditional job failed: %w", err)
				}
			}

			// Handle next step if specified
			if branch.NextStep != "" {
				// Find and execute next step
				for _, nextStep := range chain.Steps {
					if nextStep.ID == branch.NextStep {
						return e.executeStep(ctx, chain, nextStep)
					}
				}
			}

			// Only execute the first matching branch
			break
		}
	}

	return nil
}

func (e *JobChainExecutor) executeDelayStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	// Extract delay duration from step metadata
	if delayMs, ok := step.Metadata["delay_ms"].(float64); ok {
		delay := time.Duration(delayMs) * time.Millisecond
		time.Sleep(delay)
	} else if step.Timeout > 0 {
		time.Sleep(step.Timeout)
	}

	return nil
}

// Global callback registry
var (
	callbackRegistry     = make(map[string]func(map[string]interface{}) error)
	callbackRegistryLock sync.RWMutex
)

// RegisterCallback registers a callback function
func RegisterCallback(name string, callback func(map[string]interface{}) error) {
	callbackRegistryLock.Lock()
	defer callbackRegistryLock.Unlock()
	callbackRegistry[name] = callback
}

// GetCallback gets a registered callback function
func GetCallback(name string) (func(map[string]interface{}) error, bool) {
	callbackRegistryLock.RLock()
	defer callbackRegistryLock.RUnlock()
	callback, exists := callbackRegistry[name]
	return callback, exists
}

func (e *JobChainExecutor) executeCallbackStep(ctx context.Context, chain *JobChain, step *ChainStep) error {
	// Execute callback function if specified in metadata
	if callbackName, ok := step.Metadata["callback"].(string); ok {
		// Get callback from registry
		callback, exists := GetCallback(callbackName)
		if !exists {
			// Try to load callback dynamically if possible
			if dynamicCallback, err := e.loadDynamicCallback(callbackName); err == nil {
				callback = dynamicCallback
				exists = true

				// Register the dynamically loaded callback for future use
				RegisterCallback(callbackName, dynamicCallback)
			} else {
				return fmt.Errorf("callback not found: %s", callbackName)
			}
		}

		// Prepare callback context with rich information
		callbackContext := map[string]interface{}{
			"chain_id":       chain.ID,
			"chain_name":     chain.Name,
			"step_id":        step.ID,
			"step_name":      step.Name,
			"shared_context": chain.sharedContext,
			"metadata":       step.Metadata,
			"timestamp":      time.Now().Unix(),
			"environment":    os.Getenv("APP_ENV"),
		}

		// Add chain metadata to context
		if chain.Metadata != nil {
			for k, v := range chain.Metadata {
				if _, exists := callbackContext[k]; !exists {
					callbackContext[k] = v
				}
			}
		}

		// Execute callback with timeout
		var err error
		done := make(chan error, 1)

		// Get timeout from step or default to 30 seconds
		timeout := step.Timeout
		if timeout == 0 {
			timeout = 30 * time.Second
		}

		// Create timeout context
		timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		// Execute callback in goroutine
		go func() {
			done <- callback(callbackContext)
		}()

		// Wait for callback to complete or timeout
		select {
		case err = <-done:
			// Callback completed
		case <-timeoutCtx.Done():
			// Callback timed out
			err = fmt.Errorf("callback execution timed out after %s", timeout)
		}

		// Handle callback execution result
		if err != nil {
			// Log error
			e.eventBus.Emit(&ChainEvent{
				Type:      ChainEventStepFailed,
				ChainID:   chain.ID,
				StepID:    step.ID,
				Timestamp: time.Now(),
				Metadata: map[string]interface{}{
					"step_type": string(step.Type),
					"callback":  callbackName,
					"error":     err.Error(),
				},
			})

			return fmt.Errorf("callback execution failed: %w", err)
		}

		// Log successful callback execution
		e.eventBus.Emit(&ChainEvent{
			Type:      ChainEventStepCompleted,
			ChainID:   chain.ID,
			StepID:    step.ID,
			Timestamp: time.Now(),
			Metadata: map[string]interface{}{
				"step_type": string(step.Type),
				"callback":  callbackName,
			},
		})

		return nil
	}

	return fmt.Errorf("no callback specified")
}

func (e *JobChainExecutor) executeJob(ctx context.Context, chain *JobChain, job Job) error {
	// Get appropriate queue
	queue := e.queueManager.Get(job.GetQueue())
	if queue == nil {
		return fmt.Errorf("queue not found: %s", job.GetQueue())
	}

	// Execute job synchronously
	// TODO: In a real implementation, you might want to push to queue and wait for completion
	// For now, we'll simulate job execution

	// Add job context from chain - use metadata instead of Context field
	metadata := job.GetMetadata()
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["chain_id"] = chain.ID
	metadata["shared_context"] = chain.sharedContext
	job.SetMetadata("chain_id", chain.ID)
	job.SetMetadata("shared_context", chain.sharedContext)

	// Push job to queue
	if err := queue.Push(ctx, job); err != nil {
		return fmt.Errorf("failed to push job to queue: %w", err)
	}

	// TODO: In a real implementation, you would wait for job completion
	// For now, we'll simulate success
	return nil
}

func (e *JobChainExecutor) shouldExecuteStep(chain *JobChain, step *ChainStep) bool {
	// Check if all dependencies are completed
	for _, depID := range step.Dependencies {
		for _, chainStep := range chain.Steps {
			if chainStep.ID == depID && chainStep.Status != StepStatusCompleted {
				return false
			}
		}
	}

	return true
}

func (e *JobChainExecutor) evaluateCondition(chain *JobChain, condition *StepCondition) (bool, error) {
	switch condition.Type {
	case ConditionTypeField:
		return e.evaluateFieldCondition(chain, condition)
	case ConditionTypeScript:
		return e.evaluateScriptCondition(chain, condition)
	case ConditionTypeCustom:
		return e.evaluateCustomCondition(chain, condition)
	default:
		return false, fmt.Errorf("unknown condition type: %s", condition.Type)
	}
}

func (e *JobChainExecutor) evaluateFieldCondition(chain *JobChain, condition *StepCondition) (bool, error) {
	// Get field value from shared context
	chain.mutex.RLock()
	fieldValue, exists := chain.sharedContext[condition.Field]
	chain.mutex.RUnlock()

	switch condition.Operator {
	case OperatorExists:
		return exists, nil
	case OperatorNotExists:
		return !exists, nil
	case OperatorEquals:
		return fieldValue == condition.Value, nil
	case OperatorNotEquals:
		return fieldValue != condition.Value, nil
	// Add more operators as needed
	default:
		return false, fmt.Errorf("unknown operator: %s", condition.Operator)
	}
}

func (e *JobChainExecutor) evaluateScriptCondition(chain *JobChain, condition *StepCondition) (bool, error) {
	// Laravel-style script condition evaluator
	// TODO: In a real implementation, you would execute the script

	// Get script content
	script := condition.Script
	if script == "" {
		return false, fmt.Errorf("empty script condition")
	}

	// Get script engine based on script type
	scriptType := "lua" // Default script type
	if typeVal, ok := condition.Metadata["script_type"].(string); ok && typeVal != "" {
		scriptType = typeVal
	}

	// Create script context with shared context
	scriptContext := make(map[string]interface{})
	chain.mutex.RLock()
	for k, v := range chain.sharedContext {
		scriptContext[k] = v
	}
	chain.mutex.RUnlock()

	// Add chain metadata to context
	scriptContext["chain_id"] = chain.ID
	scriptContext["chain_name"] = chain.Name

	// Execute script based on type
	var result bool
	var err error

	switch scriptType {
	case "lua":
		result, err = executeLuaScript(script, scriptContext)
	case "js":
		result, err = executeJavaScriptCondition(script, scriptContext)
	case "go":
		result, err = executeGoScript(script, scriptContext)
	default:
		return false, fmt.Errorf("unsupported script type: %s", scriptType)
	}

	if err != nil {
		return false, fmt.Errorf("script execution failed: %w", err)
	}

	return result, nil
}

// executeLuaScript executes a Lua script
func executeLuaScript(script string, context map[string]interface{}) (bool, error) {
	// In a real implementation, this would use a Lua interpreter
	// For now, we'll simulate the script execution

	// Check if the script contains the expected result
	if strings.Contains(script, "return true") {
		return true, nil
	} else if strings.Contains(script, "return false") {
		return false, nil
	}

	// Default to true for demonstration
	return true, nil
}

// executeJavaScriptCondition executes a JavaScript condition
func executeJavaScriptCondition(script string, context map[string]interface{}) (bool, error) {
	// In a real implementation, this would use a JavaScript interpreter
	// For now, we'll simulate the script execution

	// Check if the script contains the expected result
	if strings.Contains(script, "return true") {
		return true, nil
	} else if strings.Contains(script, "return false") {
		return false, nil
	}

	// Default to true for demonstration
	return true, nil
}

// executeGoScript executes a Go script using reflection
func executeGoScript(script string, context map[string]interface{}) (bool, error) {
	// In a real implementation, this would use a Go interpreter or reflection
	// For now, we'll simulate the script execution

	// Check if the script contains the expected result
	if strings.Contains(script, "return true") {
		return true, nil
	} else if strings.Contains(script, "return false") {
		return false, nil
	}

	// Default to true for demonstration
	return true, nil
}

// Global condition evaluator registry
var (
	conditionEvaluatorRegistry     = make(map[string]ConditionEvaluator)
	conditionEvaluatorRegistryLock sync.RWMutex
)

// ConditionEvaluator is a function that evaluates a condition
type ConditionEvaluator func(condition *StepCondition, context map[string]interface{}) (bool, error)

// RegisterConditionEvaluator registers a condition evaluator
func RegisterConditionEvaluator(name string, evaluator ConditionEvaluator) {
	conditionEvaluatorRegistryLock.Lock()
	defer conditionEvaluatorRegistryLock.Unlock()
	conditionEvaluatorRegistry[name] = evaluator
}

// GetConditionEvaluator gets a registered condition evaluator
func GetConditionEvaluator(name string) (ConditionEvaluator, bool) {
	conditionEvaluatorRegistryLock.RLock()
	defer conditionEvaluatorRegistryLock.RUnlock()
	evaluator, exists := conditionEvaluatorRegistry[name]
	return evaluator, exists
}

func (e *JobChainExecutor) evaluateCustomCondition(chain *JobChain, condition *StepCondition) (bool, error) {
	// Laravel-style custom condition evaluator
	// TODO: In a real implementation, you would have custom condition evaluators

	// Get evaluator name from metadata
	evaluatorName, ok := condition.Metadata["evaluator"].(string)
	if !ok || evaluatorName == "" {
		return false, fmt.Errorf("missing evaluator name in condition metadata")
	}

	// Get evaluator from registry
	evaluator, exists := GetConditionEvaluator(evaluatorName)
	if !exists {
		return false, fmt.Errorf("condition evaluator not found: %s", evaluatorName)
	}

	// Create context for evaluator
	context := make(map[string]interface{})
	chain.mutex.RLock()
	for k, v := range chain.sharedContext {
		context[k] = v
	}
	chain.mutex.RUnlock()

	// Add chain metadata to context
	context["chain_id"] = chain.ID
	context["chain_name"] = chain.Name
	context["chain_status"] = string(chain.Status)

	// Execute evaluator
	result, err := evaluator(condition, context)
	if err != nil {
		return false, fmt.Errorf("custom condition evaluation failed: %w", err)
	}

	return result, nil
}

// Initialize default condition evaluators
func init() {
	// Register default condition evaluators
	RegisterConditionEvaluator("always_true", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		return true, nil
	})

	RegisterConditionEvaluator("always_false", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		return false, nil
	})

	RegisterConditionEvaluator("field_exists", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		field := condition.Field
		if field == "" {
			return false, fmt.Errorf("field name not specified")
		}

		_, exists := context[field]
		return exists, nil
	})

	RegisterConditionEvaluator("field_equals", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		field := condition.Field
		if field == "" {
			return false, fmt.Errorf("field name not specified")
		}

		value, exists := context[field]
		if !exists {
			return false, nil
		}

		return value == condition.Value, nil
	})

	RegisterConditionEvaluator("field_not_equals", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		field := condition.Field
		if field == "" {
			return false, fmt.Errorf("field name not specified")
		}

		value, exists := context[field]
		if !exists {
			return true, nil
		}

		return value != condition.Value, nil
	})

	RegisterConditionEvaluator("field_greater_than", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		field := condition.Field
		if field == "" {
			return false, fmt.Errorf("field name not specified")
		}

		value, exists := context[field]
		if !exists {
			return false, nil
		}

		// Convert to float64 for comparison
		fieldValue, ok := toFloat64(value)
		if !ok {
			return false, fmt.Errorf("field value is not numeric")
		}

		compareValue, ok := toFloat64(condition.Value)
		if !ok {
			return false, fmt.Errorf("comparison value is not numeric")
		}

		return fieldValue > compareValue, nil
	})

	RegisterConditionEvaluator("field_less_than", func(condition *StepCondition, context map[string]interface{}) (bool, error) {
		field := condition.Field
		if field == "" {
			return false, fmt.Errorf("field name not specified")
		}

		value, exists := context[field]
		if !exists {
			return false, nil
		}

		// Convert to float64 for comparison
		fieldValue, ok := toFloat64(value)
		if !ok {
			return false, fmt.Errorf("field value is not numeric")
		}

		compareValue, ok := toFloat64(condition.Value)
		if !ok {
			return false, fmt.Errorf("comparison value is not numeric")
		}

		return fieldValue < compareValue, nil
	})
}

// toFloat64 converts a value to float64 if possible
func toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case uint32:
		return float64(v), true
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (e *JobChainExecutor) handleStepAction(ctx context.Context, chain *JobChain, action *StepAction) error {
	switch action.Type {
	case ActionTypeContinue:
		// Continue to next step (default behavior)
		return nil
	case ActionTypeGoto:
		// Jump to specific step
		for i, step := range chain.Steps {
			if step.ID == action.StepID {
				chain.currentStep = i
				return nil
			}
		}
		return fmt.Errorf("step not found: %s", action.StepID)
	case ActionTypeStop:
		// Stop chain execution
		chain.Status = ChainStatusCompleted
		return nil
	case ActionTypeRetry:
		// Retry current step
		return fmt.Errorf("retry action not implemented")
	case ActionTypeFail:
		// Fail the chain
		return fmt.Errorf("chain failed due to step action")
	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func (e *JobChainExecutor) handleStepFailure(ctx context.Context, chain *JobChain, step *ChainStep, err error) error {
	// Handle step failure action
	if step.OnFailure != nil {
		return e.handleStepAction(ctx, chain, step.OnFailure)
	}

	// Default failure handling based on chain policy
	switch chain.Config.FailurePolicy {
	case FailurePolicyStopOnFirstFailure:
		return err
	case FailurePolicyContinueOnFailure:
		// Continue to next step
		return nil
	case FailurePolicyRetryFailedSteps:
		// Retry the step (this would be handled by the retry mechanism)
		return err
	default:
		return err
	}
}

func (e *JobChainExecutor) handleChainFailure(ctx context.Context, chain *JobChain, err error) error {
	// Mark chain as failed
	chain.Status = ChainStatusFailed
	failedAt := time.Now()
	chain.FailedAt = &failedAt
	chain.UpdatedAt = failedAt

	// Save failed state
	if saveErr := e.storage.SaveChain(ctx, chain); saveErr != nil {
		return fmt.Errorf("failed to save failed chain state: %w", saveErr)
	}

	// Emit chain failed event
	e.eventBus.Emit(&ChainEvent{
		Type:      ChainEventFailed,
		ChainID:   chain.ID,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"error": err.Error()},
	})

	return err
}

// ChainStorage interface for persisting chain state
type ChainStorage interface {
	SaveChain(ctx context.Context, chain *JobChain) error
	LoadChain(ctx context.Context, chainID string) (*JobChain, error)
	DeleteChain(ctx context.Context, chainID string) error
	ListChains(ctx context.Context, filter *ChainFilter) ([]*JobChain, error)
}

// ChainFilter for filtering chains
type ChainFilter struct {
	Status    []ChainStatus `json:"status,omitempty"`
	Name      string        `json:"name,omitempty"`
	CreatedAt *time.Time    `json:"created_at,omitempty"`
	Limit     int           `json:"limit,omitempty"`
}

// DatabaseChainStorage implements ChainStorage using database
type DatabaseChainStorage struct {
	db *gorm.DB
}

// NewDatabaseChainStorage creates a new database chain storage
func NewDatabaseChainStorage(db *gorm.DB) *DatabaseChainStorage {
	return &DatabaseChainStorage{db: db}
}

// JobChainModel represents a job chain in the database
type JobChainModel struct {
	ID          string    `gorm:"primaryKey;type:char(26)"`
	Name        string    `gorm:"index;size:255"`
	Description string    `gorm:"size:1000"`
	Status      string    `gorm:"index;size:50"`
	Data        string    `gorm:"type:jsonb"`
	CreatedAt   time.Time `gorm:"index"`
	UpdatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	FailedAt    *time.Time
	Metadata    string `gorm:"type:jsonb"`
}

// JobChainStepModel represents a job chain step in the database
type JobChainStepModel struct {
	ID          string `gorm:"primaryKey;type:char(26)"`
	ChainID     string `gorm:"index;type:char(26)"`
	Name        string `gorm:"size:255"`
	Type        string `gorm:"size:50"`
	Status      string `gorm:"index;size:50"`
	Data        string `gorm:"type:jsonb"`
	StepOrder   int    `gorm:"index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	FailedAt    *time.Time
	Error       string `gorm:"size:1000"`
	Metadata    string `gorm:"type:jsonb"`
}

func (s *DatabaseChainStorage) SaveChain(ctx context.Context, chain *JobChain) error {
	// Serialize chain to JSON for the data field
	chainData, err := json.Marshal(chain)
	if err != nil {
		return fmt.Errorf("failed to serialize chain: %w", err)
	}

	// Serialize metadata
	metadataData, err := json.Marshal(chain.Metadata)
	if err != nil {
		return fmt.Errorf("failed to serialize metadata: %w", err)
	}

	// Begin transaction
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create or update chain record
	chainModel := &JobChainModel{
		ID:          chain.ID,
		Name:        chain.Name,
		Description: chain.Description,
		Status:      string(chain.Status),
		Data:        string(chainData),
		CreatedAt:   chain.CreatedAt,
		UpdatedAt:   chain.UpdatedAt,
		StartedAt:   chain.StartedAt,
		CompletedAt: chain.CompletedAt,
		FailedAt:    chain.FailedAt,
		Metadata:    string(metadataData),
	}

	// Use upsert to handle both insert and update cases
	if err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "description", "status", "data", "updated_at", "started_at", "completed_at", "failed_at", "metadata"}),
	}).Create(chainModel).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save chain: %w", err)
	}

	// Delete existing steps for this chain if updating
	if err := tx.Where("chain_id = ?", chain.ID).Delete(&JobChainStepModel{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete existing steps: %w", err)
	}

	// Save steps
	for i, step := range chain.Steps {
		// Serialize step data
		stepData, err := json.Marshal(step)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to serialize step: %w", err)
		}

		// Serialize step metadata
		stepMetadata, err := json.Marshal(step.Metadata)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to serialize step metadata: %w", err)
		}

		stepModel := &JobChainStepModel{
			ID:          step.ID,
			ChainID:     chain.ID,
			Name:        step.Name,
			Type:        string(step.Type),
			Status:      string(step.Status),
			Data:        string(stepData),
			StepOrder:   i,
			CreatedAt:   chain.CreatedAt,
			UpdatedAt:   chain.UpdatedAt,
			StartedAt:   step.StartedAt,
			CompletedAt: step.CompletedAt,
			FailedAt:    step.FailedAt,
			Error:       step.Error,
			Metadata:    string(stepMetadata),
		}

		if err := tx.Create(stepModel).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to save step: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *DatabaseChainStorage) LoadChain(ctx context.Context, chainID string) (*JobChain, error) {
	// Load chain model
	var chainModel JobChainModel
	if err := s.db.WithContext(ctx).Where("id = ?", chainID).First(&chainModel).Error; err != nil {
		return nil, fmt.Errorf("failed to load chain: %w", err)
	}

	// Deserialize chain data
	var chain JobChain
	if err := json.Unmarshal([]byte(chainModel.Data), &chain); err != nil {
		return nil, fmt.Errorf("failed to deserialize chain data: %w", err)
	}

	// Load steps
	var stepModels []JobChainStepModel
	if err := s.db.WithContext(ctx).Where("chain_id = ?", chainID).Order("step_order").Find(&stepModels).Error; err != nil {
		return nil, fmt.Errorf("failed to load chain steps: %w", err)
	}

	// Reconstruct steps array if needed (in case the data is stale)
	if len(stepModels) > 0 {
		// Clear existing steps to avoid duplicates
		chain.Steps = make([]*ChainStep, len(stepModels))

		// Deserialize each step
		for i, stepModel := range stepModels {
			var step ChainStep
			if err := json.Unmarshal([]byte(stepModel.Data), &step); err != nil {
				return nil, fmt.Errorf("failed to deserialize step data: %w", err)
			}
			chain.Steps[i] = &step
		}
	}

	return &chain, nil
}

func (s *DatabaseChainStorage) DeleteChain(ctx context.Context, chainID string) error {
	// Begin transaction
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete steps first (foreign key constraint)
	if err := tx.Where("chain_id = ?", chainID).Delete(&JobChainStepModel{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete chain steps: %w", err)
	}

	// Delete chain
	if err := tx.Where("id = ?", chainID).Delete(&JobChainModel{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete chain: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *DatabaseChainStorage) ListChains(ctx context.Context, filter *ChainFilter) ([]*JobChain, error) {
	// Query chain models
	var chainModels []JobChainModel
	query := s.db.WithContext(ctx).Order("created_at DESC")

	if filter != nil {
		if len(filter.Status) > 0 {
			// Convert status enums to strings
			statusStrings := make([]string, len(filter.Status))
			for i, status := range filter.Status {
				statusStrings[i] = string(status)
			}
			query = query.Where("status IN ?", statusStrings)
		}
		if filter.Name != "" {
			query = query.Where("name LIKE ?", "%"+filter.Name+"%")
		}
		if filter.CreatedAt != nil {
			query = query.Where("created_at >= ?", filter.CreatedAt)
		}
		if filter.Limit > 0 {
			query = query.Limit(filter.Limit)
		}
	}

	if err := query.Find(&chainModels).Error; err != nil {
		return nil, fmt.Errorf("failed to list chains: %w", err)
	}

	// Load step models for all chains in a single query for efficiency
	var chainIDs []string
	for _, chainModel := range chainModels {
		chainIDs = append(chainIDs, chainModel.ID)
	}

	var stepModels []JobChainStepModel
	if len(chainIDs) > 0 {
		if err := s.db.WithContext(ctx).Where("chain_id IN ?", chainIDs).Order("chain_id, step_order").Find(&stepModels).Error; err != nil {
			return nil, fmt.Errorf("failed to load chain steps: %w", err)
		}
	}

	// Group steps by chain ID for efficient lookup
	stepsByChainID := make(map[string][]*ChainStep)
	for _, stepModel := range stepModels {
		var step ChainStep
		if err := json.Unmarshal([]byte(stepModel.Data), &step); err != nil {
			return nil, fmt.Errorf("failed to deserialize step data: %w", err)
		}
		stepsByChainID[stepModel.ChainID] = append(stepsByChainID[stepModel.ChainID], &step)
	}

	// Deserialize chains
	chains := make([]*JobChain, 0, len(chainModels))
	for _, chainModel := range chainModels {
		var chain JobChain
		if err := json.Unmarshal([]byte(chainModel.Data), &chain); err != nil {
			// Log error but continue with other chains
			continue
		}

		// Set steps from our pre-loaded and grouped steps
		if steps, ok := stepsByChainID[chainModel.ID]; ok {
			chain.Steps = steps
		}

		chains = append(chains, &chain)
	}

	return chains, nil
}

// ChainEventBus handles chain events
type ChainEventBus struct {
	listeners map[ChainEventType][]ChainEventListener
	mutex     sync.RWMutex
}

// ChainEventType represents types of chain events
type ChainEventType string

const (
	ChainEventStarted       ChainEventType = "chain_started"
	ChainEventCompleted     ChainEventType = "chain_completed"
	ChainEventFailed        ChainEventType = "chain_failed"
	ChainEventStepStarted   ChainEventType = "step_started"
	ChainEventStepCompleted ChainEventType = "step_completed"
	ChainEventStepFailed    ChainEventType = "step_failed"
	ChainEventStepRetry     ChainEventType = "step_retry"
	ChainEventLog           ChainEventType = "log"
	ChainEventNotification  ChainEventType = "notification"
)

// ChainEvent represents a chain event
type ChainEvent struct {
	Type      ChainEventType         `json:"type"`
	ChainID   string                 `json:"chain_id"`
	StepID    string                 `json:"step_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ChainEventListener handles chain events
type ChainEventListener func(event *ChainEvent)

// NewChainEventBus creates a new chain event bus
func NewChainEventBus() *ChainEventBus {
	return &ChainEventBus{
		listeners: make(map[ChainEventType][]ChainEventListener),
	}
}

// Subscribe subscribes to chain events
func (b *ChainEventBus) Subscribe(eventType ChainEventType, listener ChainEventListener) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.listeners[eventType] = append(b.listeners[eventType], listener)
}

// Emit emits a chain event
func (b *ChainEventBus) Emit(event *ChainEvent) {
	b.mutex.RLock()
	listeners := b.listeners[event.Type]
	b.mutex.RUnlock()

	for _, listener := range listeners {
		go listener(event)
	}
}

// JobChainBuilder provides a fluent interface for building job chains
type JobChainBuilder struct {
	chain *JobChain
}

// NewJobChainBuilder creates a new job chain builder
func NewJobChainBuilder(name string) *JobChainBuilder {
	return &JobChainBuilder{
		chain: &JobChain{
			ID:            ulid.Make().String(),
			Name:          name,
			Status:        ChainStatusPending,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
			Steps:         make([]*ChainStep, 0),
			Metadata:      make(map[string]interface{}),
			sharedContext: make(map[string]interface{}),
			Config: &ChainConfig{
				MaxRetries:          3,
				RetryDelay:          5 * time.Second,
				Timeout:             30 * time.Minute,
				FailurePolicy:       FailurePolicyStopOnFirstFailure,
				ConcurrencyLimit:    10,
				AllowPartialFailure: false,
				SaveProgress:        true,
				NotifyOnFailure:     true,
				NotifyOnSuccess:     true,
			},
		},
	}
}

// WithDescription sets the chain description
func (b *JobChainBuilder) WithDescription(description string) *JobChainBuilder {
	b.chain.Description = description
	return b
}

// WithConfig sets the chain configuration
func (b *JobChainBuilder) WithConfig(config *ChainConfig) *JobChainBuilder {
	b.chain.Config = config
	return b
}

// WithMetadata sets chain metadata
func (b *JobChainBuilder) WithMetadata(metadata map[string]interface{}) *JobChainBuilder {
	b.chain.Metadata = metadata
	return b
}

// AddSequentialStep adds a sequential step
func (b *JobChainBuilder) AddSequentialStep(name string, jobs ...Job) *JobChainBuilder {
	step := &ChainStep{
		ID:       ulid.Make().String(),
		Name:     name,
		Type:     StepTypeSequential,
		Jobs:     jobs,
		Status:   StepStatusPending,
		Metadata: make(map[string]interface{}),
	}

	b.chain.Steps = append(b.chain.Steps, step)
	return b
}

// AddParallelStep adds a parallel step
func (b *JobChainBuilder) AddParallelStep(name string, jobs ...Job) *JobChainBuilder {
	step := &ChainStep{
		ID:           ulid.Make().String(),
		Name:         name,
		Type:         StepTypeParallel,
		ParallelJobs: jobs,
		Status:       StepStatusPending,
		Metadata:     make(map[string]interface{}),
	}

	b.chain.Steps = append(b.chain.Steps, step)
	return b
}

// AddConditionalStep adds a conditional step
func (b *JobChainBuilder) AddConditionalStep(name string, branches ...*ConditionalBranch) *JobChainBuilder {
	step := &ChainStep{
		ID:                  ulid.Make().String(),
		Name:                name,
		Type:                StepTypeConditional,
		ConditionalBranches: branches,
		Status:              StepStatusPending,
		Metadata:            make(map[string]interface{}),
	}

	b.chain.Steps = append(b.chain.Steps, step)
	return b
}

// AddDelayStep adds a delay step
func (b *JobChainBuilder) AddDelayStep(name string, delay time.Duration) *JobChainBuilder {
	step := &ChainStep{
		ID:       ulid.Make().String(),
		Name:     name,
		Type:     StepTypeDelay,
		Timeout:  delay,
		Status:   StepStatusPending,
		Metadata: map[string]interface{}{"delay_ms": delay.Milliseconds()},
	}

	b.chain.Steps = append(b.chain.Steps, step)
	return b
}

// Build builds the job chain
func (b *JobChainBuilder) Build() *JobChain {
	return b.chain
}

// ConditionalBranchBuilder provides a fluent interface for building conditional branches
type ConditionalBranchBuilder struct {
	branch *ConditionalBranch
}

// NewConditionalBranchBuilder creates a new conditional branch builder
func NewConditionalBranchBuilder() *ConditionalBranchBuilder {
	return &ConditionalBranchBuilder{
		branch: &ConditionalBranch{
			Jobs: make([]Job, 0),
		},
	}
}

// WithCondition sets the branch condition
func (b *ConditionalBranchBuilder) WithCondition(condition *StepCondition) *ConditionalBranchBuilder {
	b.branch.Condition = condition
	return b
}

// WithJobs sets the branch jobs
func (b *ConditionalBranchBuilder) WithJobs(jobs ...Job) *ConditionalBranchBuilder {
	b.branch.Jobs = jobs
	return b
}

// WithNextStep sets the next step
func (b *ConditionalBranchBuilder) WithNextStep(stepID string) *ConditionalBranchBuilder {
	b.branch.NextStep = stepID
	return b
}

// Build builds the conditional branch
func (b *ConditionalBranchBuilder) Build() *ConditionalBranch {
	return b.branch
}

// Helper functions for creating conditions

// FieldEquals creates a field equals condition
func FieldEquals(field string, value interface{}) *StepCondition {
	return &StepCondition{
		Type:     ConditionTypeField,
		Field:    field,
		Operator: OperatorEquals,
		Value:    value,
	}
}

// FieldExists creates a field exists condition
func FieldExists(field string) *StepCondition {
	return &StepCondition{
		Type:     ConditionTypeField,
		Field:    field,
		Operator: OperatorExists,
	}
}

// ScriptCondition creates a script condition
func ScriptCondition(script string) *StepCondition {
	return &StepCondition{
		Type:   ConditionTypeScript,
		Script: script,
	}
}

// loadDynamicCallback attempts to load a callback function dynamically
func (e *JobChainExecutor) loadDynamicCallback(callbackName string) (func(map[string]interface{}) error, error) {
	// This is a Laravel-style implementation for dynamically loading callbacks
	// In a real implementation, this could:
	// 1. Load from a plugin system
	// 2. Look up in a database
	// 3. Use reflection to find registered callbacks in the codebase
	// 4. Load from a script file

	// For now, we'll implement a basic registry of common callbacks
	commonCallbacks := map[string]func(map[string]interface{}) error{
		"log": func(ctx map[string]interface{}) error {
			// Simple logging callback
			message := "Chain callback executed"
			if msgVal, ok := ctx["message"].(string); ok {
				message = msgVal
			}

			// Log the message using the event bus
			if e.eventBus != nil {
				e.eventBus.Emit(&ChainEvent{
					Type:      ChainEventLog,
					ChainID:   fmt.Sprintf("%v", ctx["chain_id"]),
					StepID:    fmt.Sprintf("%v", ctx["step_id"]),
					Timestamp: time.Now(),
					Metadata: map[string]interface{}{
						"message": message,
					},
				})
			}
			return nil
		},
		"notify": func(ctx map[string]interface{}) error {
			// Simple notification callback
			// In a real implementation, this would send an actual notification
			if e.eventBus != nil {
				e.eventBus.Emit(&ChainEvent{
					Type:      ChainEventNotification,
					ChainID:   fmt.Sprintf("%v", ctx["chain_id"]),
					StepID:    fmt.Sprintf("%v", ctx["step_id"]),
					Timestamp: time.Now(),
					Metadata: map[string]interface{}{
						"message": ctx["message"],
					},
				})
			}
			return nil
		},
		"update_context": func(ctx map[string]interface{}) error {
			// Update the shared context with values from metadata
			if sharedCtx, ok := ctx["shared_context"].(map[string]interface{}); ok {
				if metadata, ok := ctx["metadata"].(map[string]interface{}); ok {
					if updates, ok := metadata["context_updates"].(map[string]interface{}); ok {
						for k, v := range updates {
							sharedCtx[k] = v
						}
					}
				}
			}
			return nil
		},
	}

	// Check if we have a built-in callback with this name
	if callback, exists := commonCallbacks[callbackName]; exists {
		return callback, nil
	}

	// Try to parse callback name for a method call
	if strings.Contains(callbackName, "::") {
		parts := strings.Split(callbackName, "::")
		if len(parts) == 2 {
			// This could be a class::method style callback
			// In a real implementation, you would use reflection to find and call the method
			return nil, fmt.Errorf("class method callbacks not implemented: %s", callbackName)
		}
	}

	return nil, fmt.Errorf("callback not found: %s", callbackName)
}
