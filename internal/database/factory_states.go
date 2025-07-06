package database

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// FactoryState represents a factory state that modifies attributes
type FactoryState struct {
	Name        string
	Modifier    func(map[string]interface{}) map[string]interface{}
	Conditions  []StateCondition
	Priority    int
	Description string
	Metadata    map[string]interface{}
}

// StateCondition represents a condition for applying a state
type StateCondition struct {
	Field    string
	Operator string
	Value    interface{}
}

// FactoryStateManager manages factory states
type FactoryStateManager struct {
	states map[string]map[string]*FactoryState // modelType -> stateName -> state
	mu     sync.RWMutex
	logger logger.Logger
}

// StateBuilder helps build factory states fluently
type StateBuilder struct {
	state   *FactoryState
	manager *FactoryStateManager
}

// FactoryWithStates extends the basic factory with state support
type FactoryWithStates struct {
	factory   *Factory
	states    []string
	stateData map[string]interface{}
	count     int
	modelType string
	manager   *FactoryStateManager
}

// StateDefinition represents a state definition for registration
type StateDefinition struct {
	Name        string
	ModelType   string
	Attributes  map[string]interface{}
	Modifier    func(map[string]interface{}) map[string]interface{}
	Conditions  []StateCondition
	Priority    int
	Description string
}

// NewFactoryStateManager creates a new factory state manager
func NewFactoryStateManager(logger logger.Logger) *FactoryStateManager {
	return &FactoryStateManager{
		states: make(map[string]map[string]*FactoryState),
		logger: logger,
	}
}

// RegisterState registers a new factory state
func (fsm *FactoryStateManager) RegisterState(modelType string, state *FactoryState) error {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	if fsm.states[modelType] == nil {
		fsm.states[modelType] = make(map[string]*FactoryState)
	}

	if _, exists := fsm.states[modelType][state.Name]; exists {
		return fmt.Errorf("state '%s' already exists for model type '%s'", state.Name, modelType)
	}

	fsm.states[modelType][state.Name] = state

	fsm.logger.Debug("Factory state registered",
		logger.String("model_type", modelType),
		logger.String("state_name", state.Name),
		logger.String("description", state.Description))

	return nil
}

// RegisterStateDefinition registers a state from definition
func (fsm *FactoryStateManager) RegisterStateDefinition(def StateDefinition) error {
	state := &FactoryState{
		Name:        def.Name,
		Conditions:  def.Conditions,
		Priority:    def.Priority,
		Description: def.Description,
		Metadata:    make(map[string]interface{}),
	}

	// Create modifier function
	if def.Modifier != nil {
		state.Modifier = def.Modifier
	} else if def.Attributes != nil {
		// Create modifier from attributes
		state.Modifier = func(attrs map[string]interface{}) map[string]interface{} {
			for key, value := range def.Attributes {
				attrs[key] = value
			}
			return attrs
		}
	} else {
		return fmt.Errorf("state definition must have either Modifier or Attributes")
	}

	return fsm.RegisterState(def.ModelType, state)
}

// GetState retrieves a state for a model type
func (fsm *FactoryStateManager) GetState(modelType, stateName string) (*FactoryState, error) {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	if fsm.states[modelType] == nil {
		return nil, fmt.Errorf("no states registered for model type '%s'", modelType)
	}

	state, exists := fsm.states[modelType][stateName]
	if !exists {
		return nil, fmt.Errorf("state '%s' not found for model type '%s'", stateName, modelType)
	}

	return state, nil
}

// GetStates returns all states for a model type
func (fsm *FactoryStateManager) GetStates(modelType string) map[string]*FactoryState {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	if fsm.states[modelType] == nil {
		return make(map[string]*FactoryState)
	}

	// Return a copy to avoid race conditions
	states := make(map[string]*FactoryState)
	for name, state := range fsm.states[modelType] {
		states[name] = state
	}

	return states
}

// ApplyStates applies multiple states to attributes
func (fsm *FactoryStateManager) ApplyStates(modelType string, stateNames []string, attributes map[string]interface{}) (map[string]interface{}, error) {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	if fsm.states[modelType] == nil {
		return attributes, fmt.Errorf("no states registered for model type '%s'", modelType)
	}

	// Collect states with their priorities
	var statesToApply []*FactoryState
	for _, stateName := range stateNames {
		state, exists := fsm.states[modelType][stateName]
		if !exists {
			return attributes, fmt.Errorf("state '%s' not found for model type '%s'", stateName, modelType)
		}

		// Check conditions
		if fsm.checkConditions(state.Conditions, attributes) {
			statesToApply = append(statesToApply, state)
		}
	}

	// Sort states by priority (higher priority first)
	for i := 0; i < len(statesToApply)-1; i++ {
		for j := i + 1; j < len(statesToApply); j++ {
			if statesToApply[i].Priority < statesToApply[j].Priority {
				statesToApply[i], statesToApply[j] = statesToApply[j], statesToApply[i]
			}
		}
	}

	// Apply states
	result := make(map[string]interface{})
	for key, value := range attributes {
		result[key] = value
	}

	for _, state := range statesToApply {
		result = state.Modifier(result)
		fsm.logger.Debug("Applied factory state",
			logger.String("model_type", modelType),
			logger.String("state_name", state.Name),
			logger.Int("priority", state.Priority))
	}

	return result, nil
}

// checkConditions checks if all conditions are met
func (fsm *FactoryStateManager) checkConditions(conditions []StateCondition, attributes map[string]interface{}) bool {
	for _, condition := range conditions {
		value, exists := attributes[condition.Field]
		if !exists {
			return false
		}

		if !fsm.evaluateCondition(condition, value) {
			return false
		}
	}
	return true
}

// evaluateCondition evaluates a single condition
func (fsm *FactoryStateManager) evaluateCondition(condition StateCondition, value interface{}) bool {
	switch condition.Operator {
	case "=", "==", "eq":
		return reflect.DeepEqual(value, condition.Value)
	case "!=", "ne":
		return !reflect.DeepEqual(value, condition.Value)
	case ">", "gt":
		return fsm.compareValues(value, condition.Value) > 0
	case ">=", "gte":
		return fsm.compareValues(value, condition.Value) >= 0
	case "<", "lt":
		return fsm.compareValues(value, condition.Value) < 0
	case "<=", "lte":
		return fsm.compareValues(value, condition.Value) <= 0
	case "in":
		return fsm.valueInSlice(value, condition.Value)
	case "not_in":
		return !fsm.valueInSlice(value, condition.Value)
	case "contains":
		return fsm.stringContains(value, condition.Value)
	case "starts_with":
		return fsm.stringStartsWith(value, condition.Value)
	case "ends_with":
		return fsm.stringEndsWith(value, condition.Value)
	default:
		return false
	}
}

// compareValues compares two values for ordering
func (fsm *FactoryStateManager) compareValues(a, b interface{}) int {
	// Simple comparison for common types
	switch va := a.(type) {
	case int:
		if vb, ok := b.(int); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case int64:
		if vb, ok := b.(int64); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case float64:
		if vb, ok := b.(float64); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	case string:
		if vb, ok := b.(string); ok {
			if va < vb {
				return -1
			} else if va > vb {
				return 1
			}
			return 0
		}
	}
	return 0
}

// valueInSlice checks if value is in slice
func (fsm *FactoryStateManager) valueInSlice(value, slice interface{}) bool {
	sliceValue := reflect.ValueOf(slice)
	if sliceValue.Kind() != reflect.Slice {
		return false
	}

	for i := 0; i < sliceValue.Len(); i++ {
		if reflect.DeepEqual(value, sliceValue.Index(i).Interface()) {
			return true
		}
	}
	return false
}

// stringContains checks if string contains substring
func (fsm *FactoryStateManager) stringContains(value, substr interface{}) bool {
	strValue, ok1 := value.(string)
	strSubstr, ok2 := substr.(string)
	if !ok1 || !ok2 {
		return false
	}
	return contains(strValue, strSubstr)
}

// stringStartsWith checks if string starts with prefix
func (fsm *FactoryStateManager) stringStartsWith(value, prefix interface{}) bool {
	strValue, ok1 := value.(string)
	strPrefix, ok2 := prefix.(string)
	if !ok1 || !ok2 {
		return false
	}
	return len(strValue) >= len(strPrefix) && strValue[:len(strPrefix)] == strPrefix
}

// stringEndsWith checks if string ends with suffix
func (fsm *FactoryStateManager) stringEndsWith(value, suffix interface{}) bool {
	strValue, ok1 := value.(string)
	strSuffix, ok2 := suffix.(string)
	if !ok1 || !ok2 {
		return false
	}
	return len(strValue) >= len(strSuffix) && strValue[len(strValue)-len(strSuffix):] == strSuffix
}

// NewStateBuilder creates a new state builder
func (fsm *FactoryStateManager) NewStateBuilder(name string) *StateBuilder {
	return &StateBuilder{
		state: &FactoryState{
			Name:       name,
			Conditions: make([]StateCondition, 0),
			Priority:   0,
			Metadata:   make(map[string]interface{}),
		},
		manager: fsm,
	}
}

// StateBuilder methods for fluent interface

// WithModifier sets the modifier function
func (sb *StateBuilder) WithModifier(modifier func(map[string]interface{}) map[string]interface{}) *StateBuilder {
	sb.state.Modifier = modifier
	return sb
}

// WithAttributes sets attributes to override
func (sb *StateBuilder) WithAttributes(attributes map[string]interface{}) *StateBuilder {
	sb.state.Modifier = func(attrs map[string]interface{}) map[string]interface{} {
		for key, value := range attributes {
			attrs[key] = value
		}
		return attrs
	}
	return sb
}

// WithCondition adds a condition
func (sb *StateBuilder) WithCondition(field, operator string, value interface{}) *StateBuilder {
	sb.state.Conditions = append(sb.state.Conditions, StateCondition{
		Field:    field,
		Operator: operator,
		Value:    value,
	})
	return sb
}

// WithPriority sets the priority
func (sb *StateBuilder) WithPriority(priority int) *StateBuilder {
	sb.state.Priority = priority
	return sb
}

// WithDescription sets the description
func (sb *StateBuilder) WithDescription(description string) *StateBuilder {
	sb.state.Description = description
	return sb
}

// WithMetadata adds metadata
func (sb *StateBuilder) WithMetadata(key string, value interface{}) *StateBuilder {
	sb.state.Metadata[key] = value
	return sb
}

// Register registers the state for a model type
func (sb *StateBuilder) Register(modelType string) error {
	return sb.manager.RegisterState(modelType, sb.state)
}

// Factory extension methods

// WithState creates a factory with states
func (f *Factory) WithState(stateName string) *FactoryWithStates {
	return &FactoryWithStates{
		factory:   f,
		states:    []string{stateName},
		stateData: make(map[string]interface{}),
		count:     1,
		modelType: f.modelType.Name(),
		manager:   f.stateManager,
	}
}

// WithStates creates a factory with multiple states
func (f *Factory) WithStates(stateNames ...string) *FactoryWithStates {
	return &FactoryWithStates{
		factory:   f,
		states:    stateNames,
		stateData: make(map[string]interface{}),
		count:     1,
		modelType: f.modelType.Name(),
		manager:   f.stateManager,
	}
}

// FactoryWithStates methods

// Count sets the number of models to create
func (fws *FactoryWithStates) Count(count int) *FactoryWithStates {
	fws.count = count
	return fws
}

// With adds additional data
func (fws *FactoryWithStates) With(key string, value interface{}) *FactoryWithStates {
	fws.stateData[key] = value
	return fws
}

// WithData adds multiple data fields
func (fws *FactoryWithStates) WithData(data map[string]interface{}) *FactoryWithStates {
	for key, value := range data {
		fws.stateData[key] = value
	}
	return fws
}

// Create creates models with states applied
func (fws *FactoryWithStates) Create() ([]interface{}, error) {
	var results []interface{}

	for i := 0; i < fws.count; i++ {
		// Generate base attributes
		attributes := fws.factory.generateAttributes()

		// Add state data
		for key, value := range fws.stateData {
			attributes[key] = value
		}

		// Apply states
		if fws.manager != nil {
			modifiedAttributes, err := fws.manager.ApplyStates(fws.modelType, fws.states, attributes)
			if err != nil {
				return nil, fmt.Errorf("failed to apply states: %w", err)
			}
			attributes = modifiedAttributes
		}

		// Create model
		model, err := fws.factory.createModel(attributes)
		if err != nil {
			return nil, fmt.Errorf("failed to create model: %w", err)
		}

		results = append(results, model)
	}

	return results, nil
}

// Make creates models without persisting to database
func (fws *FactoryWithStates) Make() ([]interface{}, error) {
	var results []interface{}

	for i := 0; i < fws.count; i++ {
		// Generate base attributes
		attributes := fws.factory.generateAttributes()

		// Add state data
		for key, value := range fws.stateData {
			attributes[key] = value
		}

		// Apply states
		if fws.manager != nil {
			modifiedAttributes, err := fws.manager.ApplyStates(fws.modelType, fws.states, attributes)
			if err != nil {
				return nil, fmt.Errorf("failed to apply states: %w", err)
			}
			attributes = modifiedAttributes
		}

		// Make model (don't persist)
		model, err := fws.factory.makeModel(attributes)
		if err != nil {
			return nil, fmt.Errorf("failed to make model: %w", err)
		}

		results = append(results, model)
	}

	return results, nil
}

// Common state definitions

// RegisterCommonStates registers common states for user models
func RegisterCommonUserStates(manager *FactoryStateManager) error {
	// Active user state
	err := manager.RegisterStateDefinition(StateDefinition{
		Name:        "active",
		ModelType:   "User",
		Description: "User with active status",
		Attributes: map[string]interface{}{
			"is_active":   true,
			"verified_at": "2024-01-01 00:00:00",
			"last_login":  "2024-01-01 00:00:00",
		},
		Priority: 10,
	})
	if err != nil {
		return err
	}

	// Inactive user state
	err = manager.RegisterStateDefinition(StateDefinition{
		Name:        "inactive",
		ModelType:   "User",
		Description: "User with inactive status",
		Attributes: map[string]interface{}{
			"is_active":   false,
			"verified_at": nil,
			"last_login":  nil,
		},
		Priority: 10,
	})
	if err != nil {
		return err
	}

	// Admin user state
	err = manager.RegisterStateDefinition(StateDefinition{
		Name:        "admin",
		ModelType:   "User",
		Description: "User with admin role",
		Attributes: map[string]interface{}{
			"role":        "admin",
			"is_active":   true,
			"verified_at": "2024-01-01 00:00:00",
		},
		Priority: 20,
	})
	if err != nil {
		return err
	}

	// Verified user state
	err = manager.RegisterStateDefinition(StateDefinition{
		Name:        "verified",
		ModelType:   "User",
		Description: "User with verified email",
		Attributes: map[string]interface{}{
			"email_verified_at": "2024-01-01 00:00:00",
			"verified_at":       "2024-01-01 00:00:00",
		},
		Priority: 15,
	})
	if err != nil {
		return err
	}

	// Unverified user state
	err = manager.RegisterStateDefinition(StateDefinition{
		Name:        "unverified",
		ModelType:   "User",
		Description: "User with unverified email",
		Attributes: map[string]interface{}{
			"email_verified_at": nil,
			"verified_at":       nil,
		},
		Priority: 15,
	})
	if err != nil {
		return err
	}

	return nil
}
