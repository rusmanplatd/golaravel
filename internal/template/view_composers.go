package template

import (
	"context"
	"reflect"
	"strings"
	"sync"
	"time"
)

// ViewComposer defines the interface for view composers
type ViewComposer interface {
	Compose(data map[string]interface{}) map[string]interface{}
}

// ViewCreator defines the interface for view creators
type ViewCreator interface {
	Create(data map[string]interface{}) map[string]interface{}
}

// ComposerFunc is a function type that implements ViewComposer
type ComposerFunc func(data map[string]interface{}) map[string]interface{}

// Compose implements ViewComposer interface
func (f ComposerFunc) Compose(data map[string]interface{}) map[string]interface{} {
	return f(data)
}

// CreatorFunc is a function type that implements ViewCreator
type CreatorFunc func(data map[string]interface{}) map[string]interface{}

// Create implements ViewCreator interface
func (f CreatorFunc) Create(data map[string]interface{}) map[string]interface{} {
	return f(data)
}

// ViewComposerManager manages view composers and creators
type ViewComposerManager struct {
	mu        sync.RWMutex
	composers map[string][]ViewComposer
	creators  map[string][]ViewCreator
	globals   map[string]interface{}
}

// NewViewComposerManager creates a new view composer manager
func NewViewComposerManager() *ViewComposerManager {
	return &ViewComposerManager{
		composers: make(map[string][]ViewComposer),
		creators:  make(map[string][]ViewCreator),
		globals:   make(map[string]interface{}),
	}
}

// Composer registers a view composer for specific views
func (m *ViewComposerManager) Composer(views []string, composer ViewComposer) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, view := range views {
		// Normalize view name
		view = m.normalizeViewName(view)
		m.composers[view] = append(m.composers[view], composer)
	}
}

// ComposerFunc registers a function as a view composer
func (m *ViewComposerManager) ComposerFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	m.Composer(views, ComposerFunc(fn))
}

// Creator registers a view creator for specific views
func (m *ViewComposerManager) Creator(views []string, creator ViewCreator) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, view := range views {
		// Normalize view name
		view = m.normalizeViewName(view)
		m.creators[view] = append(m.creators[view], creator)
	}
}

// CreatorFunc registers a function as a view creator
func (m *ViewComposerManager) CreatorFunc(views []string, fn func(data map[string]interface{}) map[string]interface{}) {
	m.Creator(views, CreatorFunc(fn))
}

// Share adds global data that will be available to all views
func (m *ViewComposerManager) Share(key string, value interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.globals[key] = value
}

// ShareMany adds multiple global data items
func (m *ViewComposerManager) ShareMany(data map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for key, value := range data {
		m.globals[key] = value
	}
}

// ComposeView applies composers and creators to view data
func (m *ViewComposerManager) ComposeView(viewName string, data map[string]interface{}) map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Normalize view name
	viewName = m.normalizeViewName(viewName)

	// Start with global data
	result := make(map[string]interface{})
	for key, value := range m.globals {
		result[key] = value
	}

	// Add provided data
	for key, value := range data {
		result[key] = value
	}

	// Apply creators first
	if creators, exists := m.creators[viewName]; exists {
		for _, creator := range creators {
			result = creator.Create(result)
		}
	}

	// Apply wildcard creators
	for pattern, creators := range m.creators {
		if m.matchesPattern(viewName, pattern) {
			for _, creator := range creators {
				result = creator.Create(result)
			}
		}
	}

	// Apply composers
	if composers, exists := m.composers[viewName]; exists {
		for _, composer := range composers {
			result = composer.Compose(result)
		}
	}

	// Apply wildcard composers
	for pattern, composers := range m.composers {
		if m.matchesPattern(viewName, pattern) {
			for _, composer := range composers {
				result = composer.Compose(result)
			}
		}
	}

	return result
}

// normalizeViewName normalizes view names for consistent matching
func (m *ViewComposerManager) normalizeViewName(viewName string) string {
	// Convert path separators to dots
	viewName = strings.ReplaceAll(viewName, "/", ".")
	viewName = strings.ReplaceAll(viewName, "\\", ".")

	// Remove leading/trailing dots
	viewName = strings.Trim(viewName, ".")

	return viewName
}

// matchesPattern checks if a view name matches a pattern (supports wildcards)
func (m *ViewComposerManager) matchesPattern(viewName, pattern string) bool {
	// Exact match
	if viewName == pattern {
		return true
	}

	// Wildcard patterns
	if strings.Contains(pattern, "*") {
		return m.matchWildcard(viewName, pattern)
	}

	// Prefix matching for nested views
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, ".*")
		return strings.HasPrefix(viewName, prefix+".")
	}

	return false
}

// matchWildcard performs wildcard matching
func (m *ViewComposerManager) matchWildcard(viewName, pattern string) bool {
	// Simple wildcard matching
	if pattern == "*" {
		return true
	}

	// Split by asterisks
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return viewName == pattern
	}

	// Check if view name starts with first part
	if parts[0] != "" && !strings.HasPrefix(viewName, parts[0]) {
		return false
	}

	// Check if view name ends with last part
	if parts[len(parts)-1] != "" && !strings.HasSuffix(viewName, parts[len(parts)-1]) {
		return false
	}

	// Check middle parts
	current := viewName
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] != "" {
			idx := strings.Index(current, parts[i])
			if idx == -1 {
				return false
			}
			current = current[idx+len(parts[i]):]
		}
	}

	return true
}

// ClassBasedComposer allows using class-based composers
type ClassBasedComposer struct {
	instance interface{}
	method   string
}

// NewClassBasedComposer creates a new class-based composer
func NewClassBasedComposer(instance interface{}, method string) *ClassBasedComposer {
	return &ClassBasedComposer{
		instance: instance,
		method:   method,
	}
}

// Compose calls the compose method on the class instance
func (c *ClassBasedComposer) Compose(data map[string]interface{}) map[string]interface{} {
	return c.callMethod(data)
}

// Create calls the create method on the class instance
func (c *ClassBasedComposer) Create(data map[string]interface{}) map[string]interface{} {
	return c.callMethod(data)
}

// callMethod uses reflection to call the method on the instance
func (c *ClassBasedComposer) callMethod(data map[string]interface{}) map[string]interface{} {
	value := reflect.ValueOf(c.instance)
	method := value.MethodByName(c.method)

	if !method.IsValid() {
		return data
	}

	// Call the method with data
	args := []reflect.Value{reflect.ValueOf(data)}
	results := method.Call(args)

	if len(results) > 0 {
		if result, ok := results[0].Interface().(map[string]interface{}); ok {
			return result
		}
	}

	return data
}

// ContextualComposer allows composers to access context
type ContextualComposer struct {
	composer func(ctx context.Context, data map[string]interface{}) map[string]interface{}
}

// NewContextualComposer creates a new contextual composer
func NewContextualComposer(composer func(ctx context.Context, data map[string]interface{}) map[string]interface{}) *ContextualComposer {
	return &ContextualComposer{
		composer: composer,
	}
}

// Compose implements ViewComposer interface
func (c *ContextualComposer) Compose(data map[string]interface{}) map[string]interface{} {
	// Get context from data if available
	ctx := context.Background()
	if ctxValue, exists := data["_context"]; exists {
		if contextValue, ok := ctxValue.(context.Context); ok {
			ctx = contextValue
		}
	}

	return c.composer(ctx, data)
}

// ConditionalComposer allows conditional composition
type ConditionalComposer struct {
	condition func(data map[string]interface{}) bool
	composer  ViewComposer
}

// NewConditionalComposer creates a new conditional composer
func NewConditionalComposer(condition func(data map[string]interface{}) bool, composer ViewComposer) *ConditionalComposer {
	return &ConditionalComposer{
		condition: condition,
		composer:  composer,
	}
}

// Compose implements ViewComposer interface
func (c *ConditionalComposer) Compose(data map[string]interface{}) map[string]interface{} {
	if c.condition(data) {
		return c.composer.Compose(data)
	}
	return data
}

// ComposerChain allows chaining multiple composers
type ComposerChain struct {
	composers []ViewComposer
}

// NewComposerChain creates a new composer chain
func NewComposerChain(composers ...ViewComposer) *ComposerChain {
	return &ComposerChain{
		composers: composers,
	}
}

// Add adds a composer to the chain
func (c *ComposerChain) Add(composer ViewComposer) *ComposerChain {
	c.composers = append(c.composers, composer)
	return c
}

// Compose implements ViewComposer interface
func (c *ComposerChain) Compose(data map[string]interface{}) map[string]interface{} {
	result := data
	for _, composer := range c.composers {
		result = composer.Compose(result)
	}
	return result
}

// Common composer helpers

// WithUser adds current user to view data
func WithUser(userProvider func() interface{}) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if user := userProvider(); user != nil {
			data["currentUser"] = user
			data["user"] = user
		}
		return data
	})
}

// WithConfig adds configuration values to view data
func WithConfig(configProvider func() map[string]interface{}) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if config := configProvider(); config != nil {
			data["config"] = config
		}
		return data
	})
}

// WithTimestamp adds current timestamp to view data
func WithTimestamp() ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		data["timestamp"] = time.Now().Unix()
		data["now"] = time.Now()
		return data
	})
}

// WithCSRF adds CSRF token to view data
func WithCSRF(tokenProvider func() string) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if token := tokenProvider(); token != "" {
			data["csrfToken"] = token
			data["_token"] = token
		}
		return data
	})
}

// WithFlash adds flash messages to view data
func WithFlash(flashProvider func() map[string]interface{}) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if flash := flashProvider(); flash != nil {
			data["flash"] = flash
		}
		return data
	})
}

// WithErrors adds validation errors to view data
func WithErrors(errorsProvider func() map[string][]string) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if errors := errorsProvider(); errors != nil {
			data["errors"] = errors
		}
		return data
	})
}

// WithOldInput adds old input values to view data
func WithOldInput(oldInputProvider func() map[string]interface{}) ViewComposer {
	return ComposerFunc(func(data map[string]interface{}) map[string]interface{} {
		if oldInput := oldInputProvider(); oldInput != nil {
			data["old"] = oldInput
		}
		return data
	})
}
