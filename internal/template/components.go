package template

import (
	"fmt"
	"html/template"
	"reflect"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ComponentManager manages Blade components
type ComponentManager struct {
	components map[string]Component
	aliases    map[string]string
	logger     logger.Logger
	mu         sync.RWMutex
}

// Component represents a Blade component
type Component interface {
	Render(attributes map[string]interface{}, slot string) (string, error)
	GetName() string
	GetView() string
}

// ClassBasedComponent represents a class-based component
type ClassBasedComponent struct {
	Name       string
	View       string
	Data       func(attributes map[string]interface{}) map[string]interface{}
	Mount      func(attributes map[string]interface{}) error
	Boot       func() error
	Computed   map[string]func(attributes map[string]interface{}) interface{}
	Methods    map[string]func(attributes map[string]interface{}, args ...interface{}) interface{}
	Attributes ComponentAttributes
}

// ViewBasedComponent represents a simple view-based component
type ViewBasedComponent struct {
	Name string
	View string
}

// ComponentAttributes manages component attributes
type ComponentAttributes struct {
	Required []string
	Optional map[string]interface{}
	Casts    map[string]CastType
}

// CastType represents attribute casting types
type CastType string

const (
	CastString CastType = "string"
	CastInt    CastType = "int"
	CastFloat  CastType = "float"
	CastBool   CastType = "bool"
	CastArray  CastType = "array"
	CastObject CastType = "object"
	CastJSON   CastType = "json"
)

// ComponentSlot represents a component slot
type ComponentSlot struct {
	Name    string
	Content string
	Default string
}

// ComponentBag holds component data and methods
type ComponentBag struct {
	Attributes map[string]interface{}
	Slots      map[string]ComponentSlot
	Methods    map[string]func(...interface{}) interface{}
	Computed   map[string]interface{}
}

// NewComponentManager creates a new component manager
func NewComponentManager(logger logger.Logger) *ComponentManager {
	return &ComponentManager{
		components: make(map[string]Component),
		aliases:    make(map[string]string),
		logger:     logger,
	}
}

// Register registers a component
func (cm *ComponentManager) Register(component Component) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.components[component.GetName()] = component
	cm.logger.Debug("Component registered", logger.String("name", component.GetName()))
}

// RegisterClassBased registers a class-based component
func (cm *ComponentManager) RegisterClassBased(name, view string, config ComponentConfig) {
	component := &ClassBasedComponent{
		Name:       name,
		View:       view,
		Data:       config.Data,
		Mount:      config.Mount,
		Boot:       config.Boot,
		Computed:   config.Computed,
		Methods:    config.Methods,
		Attributes: config.Attributes,
	}

	cm.Register(component)
}

// RegisterViewBased registers a view-based component
func (cm *ComponentManager) RegisterViewBased(name, view string) {
	component := &ViewBasedComponent{
		Name: name,
		View: view,
	}

	cm.Register(component)
}

// RegisterAlias registers a component alias
func (cm *ComponentManager) RegisterAlias(alias, componentName string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.aliases[alias] = componentName
}

// Get retrieves a component
func (cm *ComponentManager) Get(name string) (Component, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// Check aliases first
	if alias, exists := cm.aliases[name]; exists {
		name = alias
	}

	component, exists := cm.components[name]
	return component, exists
}

// GetAll returns all registered components
func (cm *ComponentManager) GetAll() map[string]Component {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	components := make(map[string]Component)
	for name, component := range cm.components {
		components[name] = component
	}

	return components
}

// Render renders a component
func (cm *ComponentManager) Render(name string, attributes map[string]interface{}, slot string) (string, error) {
	component, exists := cm.Get(name)
	if !exists {
		return "", fmt.Errorf("component '%s' not found", name)
	}

	return component.Render(attributes, slot)
}

// ComponentConfig represents component configuration
type ComponentConfig struct {
	Data       func(attributes map[string]interface{}) map[string]interface{}
	Mount      func(attributes map[string]interface{}) error
	Boot       func() error
	Computed   map[string]func(attributes map[string]interface{}) interface{}
	Methods    map[string]func(attributes map[string]interface{}, args ...interface{}) interface{}
	Attributes ComponentAttributes
}

// ClassBasedComponent implementation

// Render renders the class-based component
func (c *ClassBasedComponent) Render(attributes map[string]interface{}, slot string) (string, error) {
	// Boot the component
	if c.Boot != nil {
		if err := c.Boot(); err != nil {
			return "", fmt.Errorf("component boot failed: %w", err)
		}
	}

	// Cast and validate attributes
	castedAttributes, err := c.castAttributes(attributes)
	if err != nil {
		return "", fmt.Errorf("attribute casting failed: %w", err)
	}

	// Validate required attributes
	if err := c.validateAttributes(castedAttributes); err != nil {
		return "", fmt.Errorf("attribute validation failed: %w", err)
	}

	// Mount the component
	if c.Mount != nil {
		if err := c.Mount(castedAttributes); err != nil {
			return "", fmt.Errorf("component mount failed: %w", err)
		}
	}

	// Prepare component data
	data := make(map[string]interface{})

	// Add attributes
	for key, value := range castedAttributes {
		data[key] = value
	}

	// Add component data
	if c.Data != nil {
		componentData := c.Data(castedAttributes)
		for key, value := range componentData {
			data[key] = value
		}
	}

	// Add computed properties
	for name, computedFunc := range c.Computed {
		data[name] = computedFunc(castedAttributes)
	}

	// Add methods
	if len(c.Methods) > 0 {
		methods := make(map[string]interface{})
		for name, method := range c.Methods {
			// Create closure that captures the method and attributes
			methods[name] = func(args ...interface{}) interface{} {
				return method(castedAttributes, args...)
			}
		}
		data["methods"] = methods
	}

	// Add slot content
	data["slot"] = slot

	// Render the view
	// This would integrate with the template engine
	return fmt.Sprintf("<!-- Component: %s -->\n<!-- View: %s -->\n<!-- Data: %v -->", c.Name, c.View, data), nil
}

// GetName returns the component name
func (c *ClassBasedComponent) GetName() string {
	return c.Name
}

// GetView returns the component view
func (c *ClassBasedComponent) GetView() string {
	return c.View
}

// castAttributes casts attributes to their specified types
func (c *ClassBasedComponent) castAttributes(attributes map[string]interface{}) (map[string]interface{}, error) {
	casted := make(map[string]interface{})

	for key, value := range attributes {
		castType, exists := c.Attributes.Casts[key]
		if !exists {
			casted[key] = value
			continue
		}

		castedValue, err := castValue(value, castType)
		if err != nil {
			return nil, fmt.Errorf("failed to cast attribute '%s': %w", key, err)
		}

		casted[key] = castedValue
	}

	// Add optional attributes with defaults
	for key, defaultValue := range c.Attributes.Optional {
		if _, exists := casted[key]; !exists {
			casted[key] = defaultValue
		}
	}

	return casted, nil
}

// validateAttributes validates required attributes
func (c *ClassBasedComponent) validateAttributes(attributes map[string]interface{}) error {
	for _, required := range c.Attributes.Required {
		if _, exists := attributes[required]; !exists {
			return fmt.Errorf("required attribute '%s' is missing", required)
		}
	}

	return nil
}

// ViewBasedComponent implementation

// Render renders the view-based component
func (c *ViewBasedComponent) Render(attributes map[string]interface{}, slot string) (string, error) {
	// Prepare data for the view
	data := make(map[string]interface{})

	// Add attributes
	for key, value := range attributes {
		data[key] = value
	}

	// Add slot content
	data["slot"] = slot

	// Render the view
	// This would integrate with the template engine
	return fmt.Sprintf("<!-- Component: %s -->\n<!-- View: %s -->\n<!-- Data: %v -->", c.Name, c.View, data), nil
}

// GetName returns the component name
func (c *ViewBasedComponent) GetName() string {
	return c.Name
}

// GetView returns the component view
func (c *ViewBasedComponent) GetView() string {
	return c.View
}

// Helper functions

// castValue casts a value to the specified type
func castValue(value interface{}, castType CastType) (interface{}, error) {
	switch castType {
	case CastString:
		return fmt.Sprintf("%v", value), nil
	case CastInt:
		return castToInt(value)
	case CastFloat:
		return castToFloat(value)
	case CastBool:
		return castToBool(value)
	case CastArray:
		return castToArray(value)
	case CastObject:
		return castToObject(value)
	case CastJSON:
		return castToJSON(value)
	default:
		return value, nil
	}
}

// castToInt casts value to int
func castToInt(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		// Try to parse string as int
		if i, err := fmt.Sscanf(v, "%d", new(int)); err == nil && i == 1 {
			var result int
			fmt.Sscanf(v, "%d", &result)
			return result, nil
		}
		return 0, fmt.Errorf("cannot cast string '%s' to int", v)
	default:
		return 0, fmt.Errorf("cannot cast %T to int", value)
	}
}

// castToFloat casts value to float64
func castToFloat(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		// Try to parse string as float
		if f, err := fmt.Sscanf(v, "%f", new(float64)); err == nil && f == 1 {
			var result float64
			fmt.Sscanf(v, "%f", &result)
			return result, nil
		}
		return 0, fmt.Errorf("cannot cast string '%s' to float", v)
	default:
		return 0, fmt.Errorf("cannot cast %T to float", value)
	}
}

// castToBool casts value to bool
func castToBool(value interface{}) (bool, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	case string:
		lower := strings.ToLower(v)
		switch lower {
		case "true", "1", "yes", "on":
			return true, nil
		case "false", "0", "no", "off", "":
			return false, nil
		default:
			return false, fmt.Errorf("cannot cast string '%s' to bool", v)
		}
	case int:
		return v != 0, nil
	case float64:
		return v != 0, nil
	default:
		return false, fmt.Errorf("cannot cast %T to bool", value)
	}
}

// castToArray casts value to array
func castToArray(value interface{}) ([]interface{}, error) {
	if value == nil {
		return []interface{}{}, nil
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		result := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result[i] = rv.Index(i).Interface()
		}
		return result, nil
	}

	return []interface{}{value}, nil
}

// castToObject casts value to map
func castToObject(value interface{}) (map[string]interface{}, error) {
	if value == nil {
		return make(map[string]interface{}), nil
	}

	if obj, ok := value.(map[string]interface{}); ok {
		return obj, nil
	}

	// Try to convert using reflection
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Map {
		result := make(map[string]interface{})
		for _, key := range rv.MapKeys() {
			keyStr := fmt.Sprintf("%v", key.Interface())
			result[keyStr] = rv.MapIndex(key).Interface()
		}
		return result, nil
	}

	return nil, fmt.Errorf("cannot cast %T to object", value)
}

// castToJSON casts value to JSON string
func castToJSON(value interface{}) (string, error) {
	// This would use json.Marshal in a real implementation
	return fmt.Sprintf("%v", value), nil
}

// Component builder for fluent component creation

// ComponentBuilder helps build components fluently
type ComponentBuilder struct {
	name       string
	view       string
	data       func(attributes map[string]interface{}) map[string]interface{}
	mount      func(attributes map[string]interface{}) error
	boot       func() error
	computed   map[string]func(attributes map[string]interface{}) interface{}
	methods    map[string]func(attributes map[string]interface{}, args ...interface{}) interface{}
	attributes ComponentAttributes
}

// NewComponentBuilder creates a new component builder
func NewComponentBuilder(name, view string) *ComponentBuilder {
	return &ComponentBuilder{
		name:     name,
		view:     view,
		computed: make(map[string]func(attributes map[string]interface{}) interface{}),
		methods:  make(map[string]func(attributes map[string]interface{}, args ...interface{}) interface{}),
		attributes: ComponentAttributes{
			Required: make([]string, 0),
			Optional: make(map[string]interface{}),
			Casts:    make(map[string]CastType),
		},
	}
}

// WithData sets the data function
func (cb *ComponentBuilder) WithData(data func(attributes map[string]interface{}) map[string]interface{}) *ComponentBuilder {
	cb.data = data
	return cb
}

// WithMount sets the mount function
func (cb *ComponentBuilder) WithMount(mount func(attributes map[string]interface{}) error) *ComponentBuilder {
	cb.mount = mount
	return cb
}

// WithBoot sets the boot function
func (cb *ComponentBuilder) WithBoot(boot func() error) *ComponentBuilder {
	cb.boot = boot
	return cb
}

// WithComputed adds a computed property
func (cb *ComponentBuilder) WithComputed(name string, computed func(attributes map[string]interface{}) interface{}) *ComponentBuilder {
	cb.computed[name] = computed
	return cb
}

// WithMethod adds a method
func (cb *ComponentBuilder) WithMethod(name string, method func(attributes map[string]interface{}, args ...interface{}) interface{}) *ComponentBuilder {
	cb.methods[name] = method
	return cb
}

// WithRequired adds required attributes
func (cb *ComponentBuilder) WithRequired(attributes ...string) *ComponentBuilder {
	cb.attributes.Required = append(cb.attributes.Required, attributes...)
	return cb
}

// WithOptional adds optional attributes with defaults
func (cb *ComponentBuilder) WithOptional(attribute string, defaultValue interface{}) *ComponentBuilder {
	cb.attributes.Optional[attribute] = defaultValue
	return cb
}

// WithCast adds attribute casting
func (cb *ComponentBuilder) WithCast(attribute string, castType CastType) *ComponentBuilder {
	cb.attributes.Casts[attribute] = castType
	return cb
}

// Build builds the component
func (cb *ComponentBuilder) Build() Component {
	return &ClassBasedComponent{
		Name:       cb.name,
		View:       cb.view,
		Data:       cb.data,
		Mount:      cb.mount,
		Boot:       cb.boot,
		Computed:   cb.computed,
		Methods:    cb.methods,
		Attributes: cb.attributes,
	}
}

// Register builds and registers the component
func (cb *ComponentBuilder) Register(manager *ComponentManager) {
	component := cb.Build()
	manager.Register(component)
}

// Common component helpers

// ButtonComponent creates a button component
func ButtonComponent() *ComponentBuilder {
	return NewComponentBuilder("button", "components.button").
		WithRequired("text").
		WithOptional("type", "button").
		WithOptional("class", "btn btn-primary").
		WithOptional("disabled", false).
		WithCast("disabled", CastBool).
		WithMethod("click", func(attributes map[string]interface{}, args ...interface{}) interface{} {
			return fmt.Sprintf("Button '%s' clicked", attributes["text"])
		})
}

// AlertComponent creates an alert component
func AlertComponent() *ComponentBuilder {
	return NewComponentBuilder("alert", "components.alert").
		WithRequired("message").
		WithOptional("type", "info").
		WithOptional("dismissible", true).
		WithCast("dismissible", CastBool).
		WithComputed("alertClass", func(attributes map[string]interface{}) interface{} {
			alertType := attributes["type"].(string)
			return fmt.Sprintf("alert alert-%s", alertType)
		})
}

// CardComponent creates a card component
func CardComponent() *ComponentBuilder {
	return NewComponentBuilder("card", "components.card").
		WithOptional("title", "").
		WithOptional("footer", "").
		WithOptional("class", "card").
		WithData(func(attributes map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"hasTitle":  attributes["title"] != "",
				"hasFooter": attributes["footer"] != "",
			}
		})
}

// Integration with template engine

// RegisterBladeDirectives registers component directives
func RegisterBladeDirectives(engine *Engine, manager *ComponentManager) {
	// @component directive
	engine.RegisterDirective("component", func(expression string) string {
		return fmt.Sprintf("{{/* Component: %s */}}", expression)
	})

	// @endcomponent directive
	engine.RegisterDirective("endcomponent", func(expression string) string {
		return "{{/* End Component */}}"
	})

	// @slot directive
	engine.RegisterDirective("slot", func(expression string) string {
		return fmt.Sprintf("{{/* Slot: %s */}}", expression)
	})

	// @endslot directive
	engine.RegisterDirective("endslot", func(expression string) string {
		return "{{/* End Slot */}}"
	})
}

// Template functions for components

// ComponentFunctions returns template functions for components
func ComponentFunctions(manager *ComponentManager) template.FuncMap {
	return template.FuncMap{
		"component": func(name string, attributes map[string]interface{}, slot string) template.HTML {
			result, err := manager.Render(name, attributes, slot)
			if err != nil {
				return template.HTML(fmt.Sprintf("<!-- Component Error: %s -->", err.Error()))
			}
			return template.HTML(result)
		},
		"hasComponent": func(name string) bool {
			_, exists := manager.Get(name)
			return exists
		},
	}
}
