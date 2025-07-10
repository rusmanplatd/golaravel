package template

import (
	"sync"
)

// StackManager manages template stacks for @push/@prepend/@stack directives
type StackManager struct {
	mu     sync.RWMutex
	stacks map[string]*Stack
}

// Stack represents a template stack
type Stack struct {
	Name    string
	Content []string
}

// NewStackManager creates a new stack manager
func NewStackManager() *StackManager {
	return &StackManager{
		stacks: make(map[string]*Stack),
	}
}

// Push adds content to the end of a stack
func (sm *StackManager) Push(stackName, content string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.stacks[stackName]; !exists {
		sm.stacks[stackName] = &Stack{
			Name:    stackName,
			Content: []string{},
		}
	}

	sm.stacks[stackName].Content = append(sm.stacks[stackName].Content, content)
}

// Prepend adds content to the beginning of a stack
func (sm *StackManager) Prepend(stackName, content string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.stacks[stackName]; !exists {
		sm.stacks[stackName] = &Stack{
			Name:    stackName,
			Content: []string{},
		}
	}

	// Insert at the beginning
	sm.stacks[stackName].Content = append([]string{content}, sm.stacks[stackName].Content...)
}

// Get returns the content of a stack
func (sm *StackManager) Get(stackName string) string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if stack, exists := sm.stacks[stackName]; exists {
		result := ""
		for _, content := range stack.Content {
			result += content + "\n"
		}
		return result
	}

	return ""
}

// Has checks if a stack exists and has content
func (sm *StackManager) Has(stackName string) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if stack, exists := sm.stacks[stackName]; exists {
		return len(stack.Content) > 0
	}

	return false
}

// Clear clears a stack
func (sm *StackManager) Clear(stackName string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.stacks[stackName]; exists {
		sm.stacks[stackName].Content = []string{}
	}
}

// ClearAll clears all stacks
func (sm *StackManager) ClearAll() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.stacks = make(map[string]*Stack)
}

// GetAll returns all stacks
func (sm *StackManager) GetAll() map[string]string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make(map[string]string)
	for name, stack := range sm.stacks {
		content := ""
		for _, item := range stack.Content {
			content += item + "\n"
		}
		result[name] = content
	}

	return result
}

// GetStackNames returns all stack names
func (sm *StackManager) GetStackNames() []string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	names := make([]string, 0, len(sm.stacks))
	for name := range sm.stacks {
		names = append(names, name)
	}

	return names
}

// Global stack manager instance
var globalStackManager *StackManager
var stackManagerMu sync.RWMutex

// GetGlobalStackManager returns the global stack manager
func GetGlobalStackManager() *StackManager {
	stackManagerMu.RLock()
	defer stackManagerMu.RUnlock()

	if globalStackManager == nil {
		globalStackManager = NewStackManager()
	}

	return globalStackManager
}

// SetGlobalStackManager sets the global stack manager
func SetGlobalStackManager(manager *StackManager) {
	stackManagerMu.Lock()
	defer stackManagerMu.Unlock()

	globalStackManager = manager
}
