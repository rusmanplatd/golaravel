package container

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"go/ast"
	"go/parser"
	"go/token"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// Helper function to create a strings field for logging
func stringsField(key string, values []string) logger.Field {
	return logger.String(key, strings.Join(values, ", "))
}

// ServiceDiscovery manages automatic service discovery and registration
type ServiceDiscovery struct {
	container   *Container
	registry    *ServiceRegistry
	discoverers []Discoverer
	scanPaths   []string
	logger      logger.Logger
	mu          sync.RWMutex
	config      DiscoveryConfig
}

// ServiceRegistry maintains a registry of discovered services
type ServiceRegistry struct {
	services map[string]*ServiceDefinition
	tags     map[string][]string
	aliases  map[string]string
	mu       sync.RWMutex
}

// ServiceDefinition represents a discovered service
type ServiceDefinition struct {
	Name         string
	Type         reflect.Type
	Constructor  interface{}
	Dependencies []string
	Tags         []string
	Singleton    bool
	Lazy         bool
	Priority     int
	Metadata     map[string]interface{}
	Factory      ServiceFactory
	Lifecycle    ServiceLifecycle
}

// Discoverer interface for service discovery implementations
type Discoverer interface {
	Discover(paths []string) ([]*ServiceDefinition, error)
	CanDiscover(path string) bool
	GetName() string
}

// ServiceFactory creates service instances
type ServiceFactory func(container *Container) (interface{}, error)

// ServiceLifecycle manages service lifecycle
type ServiceLifecycle interface {
	OnCreate(instance interface{}) error
	OnDestroy(instance interface{}) error
	OnStart(instance interface{}) error
	OnStop(instance interface{}) error
}

// DiscoveryConfig represents service discovery configuration
type DiscoveryConfig struct {
	AutoScan        bool     `json:"auto_scan"`
	ScanPaths       []string `json:"scan_paths"`
	EnableTags      bool     `json:"enable_tags"`
	EnableAliases   bool     `json:"enable_aliases"`
	EnableLifecycle bool     `json:"enable_lifecycle"`
	CacheDiscovery  bool     `json:"cache_discovery"`
	ParallelScan    bool     `json:"parallel_scan"`
	ExcludePatterns []string `json:"exclude_patterns"`
	IncludePatterns []string `json:"include_patterns"`
}

// AnnotationDiscoverer discovers services using struct tags/annotations
type AnnotationDiscoverer struct {
	logger logger.Logger
}

// ReflectionDiscoverer discovers services using reflection
type ReflectionDiscoverer struct {
	logger logger.Logger
}

// InterfaceDiscoverer discovers services implementing specific interfaces
type InterfaceDiscoverer struct {
	interfaces []reflect.Type
	logger     logger.Logger
}

// NewServiceDiscovery creates a new service discovery system
func NewServiceDiscovery(container *Container, logger logger.Logger, config DiscoveryConfig) *ServiceDiscovery {
	return &ServiceDiscovery{
		container:   container,
		registry:    NewServiceRegistry(),
		discoverers: make([]Discoverer, 0),
		scanPaths:   config.ScanPaths,
		logger:      logger,
		config:      config,
	}
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
	return &ServiceRegistry{
		services: make(map[string]*ServiceDefinition),
		tags:     make(map[string][]string),
		aliases:  make(map[string]string),
	}
}

// AddDiscoverer adds a service discoverer
func (sd *ServiceDiscovery) AddDiscoverer(discoverer Discoverer) {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	sd.discoverers = append(sd.discoverers, discoverer)
	sd.logger.Debug("Service discoverer added", logger.String("name", discoverer.GetName()))
}

// AddScanPath adds a path to scan for services
func (sd *ServiceDiscovery) AddScanPath(path string) {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	sd.scanPaths = append(sd.scanPaths, path)
}

// Discover discovers and registers services
func (sd *ServiceDiscovery) Discover() error {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	if sd.config.ParallelScan {
		return sd.discoverParallel()
	}
	return sd.discoverSequential()
}

// discoverSequential performs sequential service discovery
func (sd *ServiceDiscovery) discoverSequential() error {
	for _, discoverer := range sd.discoverers {
		services, err := discoverer.Discover(sd.scanPaths)
		if err != nil {
			sd.logger.Error("Service discovery failed",
				logger.String("discoverer", discoverer.GetName()),
				logger.Any("error", err))
			continue
		}

		for _, service := range services {
			if err := sd.registerService(service); err != nil {
				sd.logger.Error("Failed to register service",
					logger.String("service", service.Name),
					logger.Any("error", err))
			}
		}
	}

	return nil
}

// discoverParallel performs parallel service discovery
func (sd *ServiceDiscovery) discoverParallel() error {
	type discoveryResult struct {
		discoverer string
		services   []*ServiceDefinition
		err        error
	}

	results := make(chan discoveryResult, len(sd.discoverers))

	// Start discovery in parallel
	for _, discoverer := range sd.discoverers {
		go func(d Discoverer) {
			services, err := d.Discover(sd.scanPaths)
			results <- discoveryResult{
				discoverer: d.GetName(),
				services:   services,
				err:        err,
			}
		}(discoverer)
	}

	// Collect results
	for i := 0; i < len(sd.discoverers); i++ {
		result := <-results

		if result.err != nil {
			sd.logger.Error("Service discovery failed",
				logger.String("discoverer", result.discoverer),
				logger.Any("error", result.err))
			continue
		}

		for _, service := range result.services {
			if err := sd.registerService(service); err != nil {
				sd.logger.Error("Failed to register service",
					logger.String("service", service.Name),
					logger.Any("error", err))
			}
		}
	}

	return nil
}

// registerService registers a discovered service
func (sd *ServiceDiscovery) registerService(service *ServiceDefinition) error {
	// Register in registry
	if err := sd.registry.Register(service); err != nil {
		return err
	}

	// Register in container
	if service.Singleton {
		sd.container.Singleton(service.Name, service.Factory)
	} else {
		sd.container.Bind(service.Name, service.Factory)
	}

	// Register aliases
	if sd.config.EnableAliases {
		for alias, serviceName := range sd.registry.aliases {
			if serviceName == service.Name {
				sd.container.Alias(alias, service.Name)
			}
		}
	}

	sd.logger.Debug("Service registered",
		logger.String("name", service.Name),
		logger.String("type", service.Type.String()),
		logger.Bool("singleton", service.Singleton),
		stringsField("tags", service.Tags))

	return nil
}

// GetRegistry returns the service registry
func (sd *ServiceDiscovery) GetRegistry() *ServiceRegistry {
	return sd.registry
}

// ServiceRegistry methods

// Register registers a service definition
func (sr *ServiceRegistry) Register(service *ServiceDefinition) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	if _, exists := sr.services[service.Name]; exists {
		return fmt.Errorf("service '%s' already registered", service.Name)
	}

	sr.services[service.Name] = service

	// Register tags
	for _, tag := range service.Tags {
		if sr.tags[tag] == nil {
			sr.tags[tag] = make([]string, 0)
		}
		sr.tags[tag] = append(sr.tags[tag], service.Name)
	}

	return nil
}

// Get retrieves a service definition
func (sr *ServiceRegistry) Get(name string) (*ServiceDefinition, bool) {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	service, exists := sr.services[name]
	return service, exists
}

// GetByTag retrieves services by tag
func (sr *ServiceRegistry) GetByTag(tag string) []*ServiceDefinition {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	serviceNames, exists := sr.tags[tag]
	if !exists {
		return nil
	}

	services := make([]*ServiceDefinition, 0, len(serviceNames))
	for _, name := range serviceNames {
		if service, exists := sr.services[name]; exists {
			services = append(services, service)
		}
	}

	return services
}

// AddAlias adds an alias for a service
func (sr *ServiceRegistry) AddAlias(alias, serviceName string) {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	sr.aliases[alias] = serviceName
}

// GetAll returns all registered services
func (sr *ServiceRegistry) GetAll() map[string]*ServiceDefinition {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	services := make(map[string]*ServiceDefinition)
	for name, service := range sr.services {
		services[name] = service
	}

	return services
}

// AnnotationDiscoverer implementation

// NewAnnotationDiscoverer creates a new annotation discoverer
func NewAnnotationDiscoverer(logger logger.Logger) *AnnotationDiscoverer {
	return &AnnotationDiscoverer{
		logger: logger,
	}
}

// Discover discovers services using struct tags
func (ad *AnnotationDiscoverer) Discover(paths []string) ([]*ServiceDefinition, error) {
	services := make([]*ServiceDefinition, 0)

	// Laravel-style annotation discovery implementation
	// TODO: In a real implementation, you would scan Go files and parse struct tags

	ad.logger.Debug("Annotation discovery started", stringsField("paths", paths))

	// Walk through all paths
	for _, path := range paths {
		if err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// Skip directories and non-Go files
			if info.IsDir() || !strings.HasSuffix(filePath, ".go") {
				return nil
			}

			// Parse Go file for struct tags
			fileServices, err := ad.discoverServicesInFile(filePath)
			if err != nil {
				ad.logger.Warn("Error discovering services in file",
					logger.String("file", filePath),
					logger.ErrorField(err))
				return nil // Continue with other files
			}

			services = append(services, fileServices...)
			return nil
		}); err != nil {
			ad.logger.Error("Error walking path",
				logger.String("path", path),
				logger.ErrorField(err))
		}
	}

	ad.logger.Info("Annotation discovery completed",
		logger.Int("services_found", len(services)))

	return services, nil
}

// discoverServicesInFile discovers services in a Go file
func (ad *AnnotationDiscoverer) discoverServicesInFile(filePath string) ([]*ServiceDefinition, error) {
	services := make([]*ServiceDefinition, 0)

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse file with go/parser
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}

	// Get package name
	packageName := file.Name.Name

	// Extract struct declarations with service annotations
	ast.Inspect(file, func(n ast.Node) bool {
		// Look for struct type declarations
		typeSpec, ok := n.(*ast.TypeSpec)
		if !ok || typeSpec.Type == nil {
			return true
		}

		structType, ok := typeSpec.Type.(*ast.StructType)
		if !ok {
			return true
		}

		// Check for service tag in struct comments
		serviceTag := ad.extractServiceTag(typeSpec.Doc)
		if serviceTag == "" {
			return true
		}

		// Create service definition
		serviceName := serviceTag
		if serviceName == "" {
			// Default to struct name with package prefix
			serviceName = packageName + "." + typeSpec.Name.Name
		}

		// Create type using reflection (in a real implementation)
		// For now, we'll create a placeholder type
		serviceType := reflect.TypeOf(struct{}{})

		// Create service definition
		service := &ServiceDefinition{
			Name:         serviceName,
			Type:         serviceType,
			Dependencies: ad.extractDependencies(structType),
			Tags:         ad.extractTags(typeSpec.Doc),
			Singleton:    ad.extractSingleton(typeSpec.Doc),
			Lazy:         ad.extractLazy(typeSpec.Doc),
			Priority:     ad.extractPriority(typeSpec.Doc),
			Metadata:     ad.extractMetadata(typeSpec.Doc),
		}

		services = append(services, service)

		ad.logger.Debug("Discovered service",
			logger.String("name", serviceName),
			logger.String("file", filePath))

		return true
	})

	return services, nil
}

// extractServiceTag extracts the service tag from doc comments
func (ad *AnnotationDiscoverer) extractServiceTag(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}

	for _, comment := range doc.List {
		text := comment.Text

		// Look for @Service annotation
		if match := serviceTagRegex.FindStringSubmatch(text); len(match) > 1 {
			return match[1]
		}
	}

	return ""
}

// extractDependencies extracts dependencies from struct fields
func (ad *AnnotationDiscoverer) extractDependencies(structType *ast.StructType) []string {
	var dependencies []string

	if structType.Fields == nil {
		return dependencies
	}

	for _, field := range structType.Fields.List {
		// Check for inject tag
		if field.Tag != nil {
			tag := strings.Trim(field.Tag.Value, "`")

			// Parse struct tag
			structTag := reflect.StructTag(tag)

			// Check for inject tag
			if injectTag, ok := structTag.Lookup("inject"); ok {
				if injectTag == "" {
					// Use field type as dependency name
					if len(field.Names) > 0 {
						dependencies = append(dependencies, field.Names[0].Name)
					}
				} else {
					dependencies = append(dependencies, injectTag)
				}
			}
		}
	}

	return dependencies
}

// extractTags extracts tags from doc comments
func (ad *AnnotationDiscoverer) extractTags(doc *ast.CommentGroup) []string {
	if doc == nil {
		return nil
	}

	var tags []string

	for _, comment := range doc.List {
		text := comment.Text

		// Look for @Tags annotation
		if match := tagsRegex.FindStringSubmatch(text); len(match) > 1 {
			// Split tags by comma
			for _, tag := range strings.Split(match[1], ",") {
				tags = append(tags, strings.TrimSpace(tag))
			}
		}
	}

	return tags
}

// extractSingleton extracts singleton flag from doc comments
func (ad *AnnotationDiscoverer) extractSingleton(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}

	for _, comment := range doc.List {
		// Look for @Singleton annotation
		if singletonRegex.MatchString(comment.Text) {
			return true
		}
	}

	return false
}

// extractLazy extracts lazy flag from doc comments
func (ad *AnnotationDiscoverer) extractLazy(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}

	for _, comment := range doc.List {
		// Look for @Lazy annotation
		if lazyRegex.MatchString(comment.Text) {
			return true
		}
	}

	return false
}

// extractPriority extracts priority from doc comments
func (ad *AnnotationDiscoverer) extractPriority(doc *ast.CommentGroup) int {
	if doc == nil {
		return 0
	}

	for _, comment := range doc.List {
		text := comment.Text

		// Look for @Priority annotation
		if match := priorityRegex.FindStringSubmatch(text); len(match) > 1 {
			priority, err := strconv.Atoi(match[1])
			if err == nil {
				return priority
			}
		}
	}

	return 0
}

// extractMetadata extracts metadata from doc comments
func (ad *AnnotationDiscoverer) extractMetadata(doc *ast.CommentGroup) map[string]interface{} {
	metadata := make(map[string]interface{})

	if doc == nil {
		return metadata
	}

	for _, comment := range doc.List {
		text := comment.Text

		// Look for @Metadata annotation
		if match := metadataRegex.FindStringSubmatch(text); len(match) > 2 {
			key := match[1]
			value := match[2]
			metadata[key] = value
		}
	}

	return metadata
}

// Regex patterns for annotation parsing
var (
	serviceTagRegex = regexp.MustCompile(`@Service\s*\(\s*["']?([^"'\)]+)["']?\s*\)`)
	tagsRegex       = regexp.MustCompile(`@Tags\s*\(\s*["']?([^"'\)]+)["']?\s*\)`)
	singletonRegex  = regexp.MustCompile(`@Singleton`)
	lazyRegex       = regexp.MustCompile(`@Lazy`)
	priorityRegex   = regexp.MustCompile(`@Priority\s*\(\s*(\d+)\s*\)`)
	metadataRegex   = regexp.MustCompile(`@Metadata\s*\(\s*["']?([^"'\)]+)["']?\s*,\s*["']?([^"'\)]+)["']?\s*\)`)
)

// ReflectionDiscoverer implementation

// NewReflectionDiscoverer creates a new reflection discoverer
func NewReflectionDiscoverer(logger logger.Logger) *ReflectionDiscoverer {
	return &ReflectionDiscoverer{
		logger: logger,
	}
}

// Discover discovers services using reflection
func (rd *ReflectionDiscoverer) Discover(paths []string) ([]*ServiceDefinition, error) {
	services := make([]*ServiceDefinition, 0)

	rd.logger.Debug("Reflection discovery started", stringsField("paths", paths))

	// Example: Auto-discover services based on naming conventions
	// - Services ending with "Service"
	// - Repositories ending with "Repository"
	// - Controllers ending with "Controller"

	return services, nil
}

// CanDiscover checks if the discoverer can handle the path
func (rd *ReflectionDiscoverer) CanDiscover(path string) bool {
	return true
}

// GetName returns the discoverer name
func (rd *ReflectionDiscoverer) GetName() string {
	return "reflection"
}

// InterfaceDiscoverer implementation

// NewInterfaceDiscoverer creates a new interface discoverer
func NewInterfaceDiscoverer(interfaces []reflect.Type, logger logger.Logger) *InterfaceDiscoverer {
	return &InterfaceDiscoverer{
		interfaces: interfaces,
		logger:     logger,
	}
}

// Discover discovers services implementing specific interfaces
func (id *InterfaceDiscoverer) Discover(paths []string) ([]*ServiceDefinition, error) {
	services := make([]*ServiceDefinition, 0)

	id.logger.Debug("Interface discovery started",
		stringsField("paths", paths),
		logger.Int("interfaces", len(id.interfaces)))

	// Example: Discover types implementing specific interfaces
	for _, interfaceType := range id.interfaces {
		// Find all types implementing this interface
		id.logger.Debug("Discovering implementations",
			logger.String("interface", interfaceType.String()))
	}

	return services, nil
}

// CanDiscover checks if the discoverer can handle the path
func (id *InterfaceDiscoverer) CanDiscover(path string) bool {
	return true
}

// GetName returns the discoverer name
func (id *InterfaceDiscoverer) GetName() string {
	return "interface"
}

// ServiceBuilder helps build service definitions fluently
type ServiceBuilder struct {
	definition *ServiceDefinition
	registry   *ServiceRegistry
}

// NewServiceBuilder creates a new service builder
func NewServiceBuilder(name string, serviceType reflect.Type) *ServiceBuilder {
	return &ServiceBuilder{
		definition: &ServiceDefinition{
			Name:         name,
			Type:         serviceType,
			Dependencies: make([]string, 0),
			Tags:         make([]string, 0),
			Metadata:     make(map[string]interface{}),
		},
	}
}

// WithConstructor sets the constructor function
func (sb *ServiceBuilder) WithConstructor(constructor interface{}) *ServiceBuilder {
	sb.definition.Constructor = constructor
	return sb
}

// WithFactory sets the factory function
func (sb *ServiceBuilder) WithFactory(factory ServiceFactory) *ServiceBuilder {
	sb.definition.Factory = factory
	return sb
}

// WithDependencies sets the service dependencies
func (sb *ServiceBuilder) WithDependencies(dependencies ...string) *ServiceBuilder {
	sb.definition.Dependencies = append(sb.definition.Dependencies, dependencies...)
	return sb
}

// WithTags adds tags to the service
func (sb *ServiceBuilder) WithTags(tags ...string) *ServiceBuilder {
	sb.definition.Tags = append(sb.definition.Tags, tags...)
	return sb
}

// AsSingleton marks the service as singleton
func (sb *ServiceBuilder) AsSingleton() *ServiceBuilder {
	sb.definition.Singleton = true
	return sb
}

// AsLazy marks the service as lazy-loaded
func (sb *ServiceBuilder) AsLazy() *ServiceBuilder {
	sb.definition.Lazy = true
	return sb
}

// WithPriority sets the service priority
func (sb *ServiceBuilder) WithPriority(priority int) *ServiceBuilder {
	sb.definition.Priority = priority
	return sb
}

// WithMetadata adds metadata to the service
func (sb *ServiceBuilder) WithMetadata(key string, value interface{}) *ServiceBuilder {
	sb.definition.Metadata[key] = value
	return sb
}

// WithLifecycle sets the service lifecycle
func (sb *ServiceBuilder) WithLifecycle(lifecycle ServiceLifecycle) *ServiceBuilder {
	sb.definition.Lifecycle = lifecycle
	return sb
}

// Build builds the service definition
func (sb *ServiceBuilder) Build() *ServiceDefinition {
	// Set default factory if not provided
	if sb.definition.Factory == nil && sb.definition.Constructor != nil {
		sb.definition.Factory = func(container *Container) (interface{}, error) {
			return container.callConstructor(sb.definition.Constructor, sb.definition.Dependencies)
		}
	}

	return sb.definition
}

// Register registers the service definition
func (sb *ServiceBuilder) Register(registry *ServiceRegistry) error {
	definition := sb.Build()
	return registry.Register(definition)
}

// Helper functions for container integration
func (c *Container) callConstructor(constructor interface{}, dependencies []string) (interface{}, error) {
	constructorValue := reflect.ValueOf(constructor)
	constructorType := constructorValue.Type()

	if constructorType.Kind() != reflect.Func {
		return nil, fmt.Errorf("constructor must be a function")
	}

	// Resolve dependencies
	args := make([]reflect.Value, constructorType.NumIn())
	for i := 0; i < constructorType.NumIn(); i++ {
		paramType := constructorType.In(i)

		var dependency interface{}
		var err error

		if i < len(dependencies) {
			// Use explicit dependency name
			dependency, err = c.Make(dependencies[i])
		} else {
			// Try to resolve by type
			dependency, err = c.MakeByType(paramType)
		}

		if err != nil {
			return nil, fmt.Errorf("failed to resolve dependency %d: %w", i, err)
		}

		args[i] = reflect.ValueOf(dependency)
	}

	// Call constructor
	results := constructorValue.Call(args)
	if len(results) == 0 {
		return nil, fmt.Errorf("constructor must return at least one value")
	}

	// Check for error return
	if len(results) == 2 {
		if err, ok := results[1].Interface().(error); ok && err != nil {
			return nil, err
		}
	}

	return results[0].Interface(), nil
}

// MakeByType resolves a service by its type
func (c *Container) MakeByType(serviceType reflect.Type) (interface{}, error) {
	// This would need to be implemented in the container
	// For now, return an error
	return nil, fmt.Errorf("type resolution not implemented: %s", serviceType.String())
}

// DefaultServiceLifecycle provides a default implementation
type DefaultServiceLifecycle struct{}

func (dsl *DefaultServiceLifecycle) OnCreate(instance interface{}) error {
	return nil
}

func (dsl *DefaultServiceLifecycle) OnDestroy(instance interface{}) error {
	return nil
}

func (dsl *DefaultServiceLifecycle) OnStart(instance interface{}) error {
	return nil
}

func (dsl *DefaultServiceLifecycle) OnStop(instance interface{}) error {
	return nil
}

// AutoDiscovery provides automatic service discovery based on conventions
func AutoDiscovery(container *Container, logger logger.Logger, config DiscoveryConfig) *ServiceDiscovery {
	discovery := NewServiceDiscovery(container, logger, config)

	// Add default discoverers
	discovery.AddDiscoverer(NewAnnotationDiscoverer(logger))
	discovery.AddDiscoverer(NewReflectionDiscoverer(logger))

	// Add common interface discoverers
	commonInterfaces := []reflect.Type{
		// Add common interfaces here
		// reflect.TypeOf((*SomeInterface)(nil)).Elem(),
	}
	discovery.AddDiscoverer(NewInterfaceDiscoverer(commonInterfaces, logger))

	return discovery
}

// CanDiscover checks if the discoverer can handle the path
func (ad *AnnotationDiscoverer) CanDiscover(path string) bool {
	return strings.HasSuffix(path, ".go")
}

// GetName returns the discoverer name
func (ad *AnnotationDiscoverer) GetName() string {
	return "annotation"
}
