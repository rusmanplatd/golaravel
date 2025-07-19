package providers

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/rusman-plat-d/golaravel/internal/container"
)

// ServiceProvider represents a service provider interface
type ServiceProvider interface {
	Register(container *container.Container) error
	Boot(container *container.Container) error
	GetName() string
	GetVersion() string
	GetDependencies() []string
}

// BaseServiceProvider provides a base implementation of ServiceProvider
type BaseServiceProvider struct {
	name         string
	version      string
	dependencies []string
	deferred     bool
	provides     []string
}

// NewBaseServiceProvider creates a new base service provider
func NewBaseServiceProvider(name, version string) *BaseServiceProvider {
	return &BaseServiceProvider{
		name:         name,
		version:      version,
		dependencies: []string{},
		provides:     []string{},
	}
}

// GetName returns the provider name
func (p *BaseServiceProvider) GetName() string {
	return p.name
}

// GetVersion returns the provider version
func (p *BaseServiceProvider) GetVersion() string {
	return p.version
}

// GetDependencies returns the provider dependencies
func (p *BaseServiceProvider) GetDependencies() []string {
	return p.dependencies
}

// SetDependencies sets the provider dependencies
func (p *BaseServiceProvider) SetDependencies(dependencies []string) *BaseServiceProvider {
	p.dependencies = dependencies
	return p
}

// IsDeferred returns whether the provider is deferred
func (p *BaseServiceProvider) IsDeferred() bool {
	return p.deferred
}

// SetDeferred sets whether the provider is deferred
func (p *BaseServiceProvider) SetDeferred(deferred bool) *BaseServiceProvider {
	p.deferred = deferred
	return p
}

// GetProvides returns the services this provider provides
func (p *BaseServiceProvider) GetProvides() []string {
	return p.provides
}

// SetProvides sets the services this provider provides
func (p *BaseServiceProvider) SetProvides(provides []string) *BaseServiceProvider {
	p.provides = provides
	return p
}

// Register registers services in the container (default implementation)
func (p *BaseServiceProvider) Register(container *container.Container) error {
	return nil
}

// Boot boots the service provider (default implementation)
func (p *BaseServiceProvider) Boot(container *container.Container) error {
	return nil
}

// DeferredServiceProvider represents a deferred service provider
type DeferredServiceProvider interface {
	ServiceProvider
	IsDeferred() bool
	GetProvides() []string
}

// PackageServiceProvider represents a package service provider
type PackageServiceProvider interface {
	ServiceProvider
	GetPackageName() string
	GetPackageVersion() string
	GetConfigPath() string
	GetMigrationPath() string
	GetViewPath() string
	GetTranslationPath() string
	GetAssetPath() string
}

// ProviderRegistry manages service providers
type ProviderRegistry struct {
	providers         map[string]ServiceProvider
	deferredProviders map[string]DeferredServiceProvider
	packageProviders  map[string]PackageServiceProvider
	bootedProviders   map[string]bool
	loadedProviders   map[string]bool
	container         *container.Container
	autoDiscovery     bool
	discoveryPaths    []string
}

// NewProviderRegistry creates a new provider registry
func NewProviderRegistry(container *container.Container) *ProviderRegistry {
	return &ProviderRegistry{
		providers:         make(map[string]ServiceProvider),
		deferredProviders: make(map[string]DeferredServiceProvider),
		packageProviders:  make(map[string]PackageServiceProvider),
		bootedProviders:   make(map[string]bool),
		loadedProviders:   make(map[string]bool),
		container:         container,
		autoDiscovery:     true,
		discoveryPaths:    []string{"app/providers", "vendor"},
	}
}

// SetAutoDiscovery enables or disables auto-discovery
func (r *ProviderRegistry) SetAutoDiscovery(enabled bool) *ProviderRegistry {
	r.autoDiscovery = enabled
	return r
}

// SetDiscoveryPaths sets the paths for auto-discovery
func (r *ProviderRegistry) SetDiscoveryPaths(paths []string) *ProviderRegistry {
	r.discoveryPaths = paths
	return r
}

// Register registers a service provider
func (r *ProviderRegistry) Register(provider ServiceProvider) error {
	name := provider.GetName()

	// Check if already registered
	if _, exists := r.providers[name]; exists {
		return fmt.Errorf("provider %s is already registered", name)
	}

	// Check dependencies
	for _, dep := range provider.GetDependencies() {
		if _, exists := r.providers[dep]; !exists {
			return fmt.Errorf("dependency %s not found for provider %s", dep, name)
		}
	}

	// Register the provider
	r.providers[name] = provider

	// Handle deferred providers
	if deferredProvider, ok := provider.(DeferredServiceProvider); ok && deferredProvider.IsDeferred() {
		r.deferredProviders[name] = deferredProvider
	} else {
		// Register immediately for non-deferred providers
		if err := provider.Register(r.container); err != nil {
			return fmt.Errorf("failed to register provider %s: %w", name, err)
		}
		r.loadedProviders[name] = true
	}

	// Handle package providers
	if packageProvider, ok := provider.(PackageServiceProvider); ok {
		r.packageProviders[name] = packageProvider
	}

	return nil
}

// Boot boots all registered providers
func (r *ProviderRegistry) Boot() error {
	// First, load any deferred providers that are needed
	if err := r.loadDeferredProviders(); err != nil {
		return err
	}

	// Boot all providers in dependency order
	for _, provider := range r.providers {
		if !r.bootedProviders[provider.GetName()] {
			if err := r.bootProvider(provider); err != nil {
				return err
			}
		}
	}

	return nil
}

// bootProvider boots a single provider
func (r *ProviderRegistry) bootProvider(provider ServiceProvider) error {
	name := provider.GetName()

	// Boot dependencies first
	for _, depName := range provider.GetDependencies() {
		if !r.bootedProviders[depName] {
			if depProvider, exists := r.providers[depName]; exists {
				if err := r.bootProvider(depProvider); err != nil {
					return err
				}
			}
		}
	}

	// Boot the provider
	if err := provider.Boot(r.container); err != nil {
		return fmt.Errorf("failed to boot provider %s: %w", name, err)
	}

	r.bootedProviders[name] = true
	return nil
}

// loadDeferredProviders loads deferred providers when their services are needed
func (r *ProviderRegistry) loadDeferredProviders() error {
	for name, provider := range r.deferredProviders {
		if !r.loadedProviders[name] {
			// Check if any of the services this provider provides are needed
			for _, service := range provider.GetProvides() {
				if r.container.Bound(service) {
					// Register the provider
					if err := provider.Register(r.container); err != nil {
						return fmt.Errorf("failed to register deferred provider %s: %w", name, err)
					}
					r.loadedProviders[name] = true
					break
				}
			}
		}
	}
	return nil
}

// Get returns a registered provider by name
func (r *ProviderRegistry) Get(name string) (ServiceProvider, bool) {
	provider, exists := r.providers[name]
	return provider, exists
}

// GetAll returns all registered providers
func (r *ProviderRegistry) GetAll() map[string]ServiceProvider {
	return r.providers
}

// GetDeferred returns all deferred providers
func (r *ProviderRegistry) GetDeferred() map[string]DeferredServiceProvider {
	return r.deferredProviders
}

// GetPackage returns all package providers
func (r *ProviderRegistry) GetPackage() map[string]PackageServiceProvider {
	return r.packageProviders
}

// IsBooted checks if a provider is booted
func (r *ProviderRegistry) IsBooted(name string) bool {
	return r.bootedProviders[name]
}

// IsLoaded checks if a provider is loaded
func (r *ProviderRegistry) IsLoaded(name string) bool {
	return r.loadedProviders[name]
}

// DiscoverProviders discovers providers automatically
func (r *ProviderRegistry) DiscoverProviders() error {
	if !r.autoDiscovery {
		return nil
	}

	for _, path := range r.discoveryPaths {
		if err := r.discoverInPath(path); err != nil {
			return err
		}
	}

	return nil
}

// discoverInPath discovers providers in a specific path
func (r *ProviderRegistry) discoverInPath(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil // Path doesn't exist, skip
	}

	return filepath.WalkDir(path, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Look for composer.json files (for package discovery)
		if d.Name() == "composer.json" {
			return r.discoverFromComposer(filePath)
		}

		// Look for golaravel.json files (for Go package discovery)
		if d.Name() == "golaravel.json" {
			return r.discoverFromGolaravel(filePath)
		}

		return nil
	})
}

// discoverFromComposer discovers providers from composer.json
func (r *ProviderRegistry) discoverFromComposer(composerPath string) error {
	data, err := os.ReadFile(composerPath)
	if err != nil {
		return err
	}

	var composer ComposerPackage
	if err := json.Unmarshal(data, &composer); err != nil {
		return err
	}

	// Check if this package has Laravel/GoLaravel providers
	if composer.Extra.Laravel.Providers != nil {
		for _, providerClass := range composer.Extra.Laravel.Providers {
			// Laravel-style provider instantiation
			// Resolve provider instance from container if available
			var provider ServiceProvider
			if r.container.Bound(providerClass) {
				instance, err := r.container.Make(providerClass)
				if err == nil {
					if p, ok := instance.(ServiceProvider); ok {
						provider = p
					}
				}
			}

			// If not resolved from container, create using reflection
			if provider == nil {
				var err error
				provider, err = createProviderFromClassName(providerClass)
				if err != nil {
					// Log error but continue with other providers
					log.Printf("Failed to instantiate provider %s: %v", providerClass, err)
					continue
				}
			}

			// Register the provider
			if err := r.Register(provider); err != nil {
				log.Printf("Failed to register provider %s: %v", providerClass, err)
			}
		}
	}

	return nil
}

// discoverFromGolaravel discovers providers from golaravel.json
func (r *ProviderRegistry) discoverFromGolaravel(golaravelPath string) error {
	data, err := os.ReadFile(golaravelPath)
	if err != nil {
		return err
	}

	var config GoLaravelPackage
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	// Register providers from the package
	for _, providerConfig := range config.Providers {
		// Laravel-style provider instantiation
		// First try to resolve from container by class name
		var provider ServiceProvider
		if r.container.Bound(providerConfig.Class) {
			instance, err := r.container.Make(providerConfig.Class)
			if err == nil {
				if p, ok := instance.(ServiceProvider); ok {
					provider = p
				}
			}
		}

		// If not resolved from container, create using reflection
		if provider == nil {
			var err error
			provider, err = createProviderFromClassName(providerConfig.Class)
			if err != nil {
				// Log error but continue with other providers
				log.Printf("Failed to instantiate provider %s: %v", providerConfig.Class, err)
				continue
			}
		}

		// Set provider properties from config
		if baseProvider, ok := provider.(interface {
			SetDeferred(bool) *BaseServiceProvider
			SetProvides([]string) *BaseServiceProvider
			SetDependencies([]string) *BaseServiceProvider
		}); ok {
			baseProvider.SetDeferred(providerConfig.Deferred)
			baseProvider.SetProvides(providerConfig.Provides)
			baseProvider.SetDependencies(providerConfig.Dependencies)
		}

		// Register the provider
		if err := r.Register(provider); err != nil {
			log.Printf("Failed to register provider %s: %v", providerConfig.Class, err)
		}
	}

	return nil
}

// createProviderFromClassName creates a service provider instance from a class name
func createProviderFromClassName(className string) (ServiceProvider, error) {
	// In a real implementation, this would use reflection to instantiate the provider
	// For now, we'll use the provider factory if available

	// Check if we have a factory for this provider
	if factory, exists := globalProviderFactory.registry[className]; exists {
		return factory(), nil
	}

	// Try to find the provider type by name using reflection
	providerType, err := findTypeByName(className)
	if err != nil {
		return nil, fmt.Errorf("provider class not found: %s", className)
	}

	// Create a new instance of the provider
	providerValue := reflect.New(providerType)
	provider, ok := providerValue.Interface().(ServiceProvider)
	if !ok {
		return nil, fmt.Errorf("type %s does not implement ServiceProvider interface", className)
	}

	return provider, nil
}

// findTypeByName finds a type by its name using reflection
func findTypeByName(name string) (reflect.Type, error) {
	// This is a simplified implementation that only works for registered types
	// In a real implementation, this would scan all packages

	// Try to find the type in the registry
	for _, provider := range registeredProviderTypes {
		providerType := reflect.TypeOf(provider)
		if providerType.String() == name || providerType.Elem().String() == name {
			return providerType.Elem(), nil
		}
	}

	return nil, fmt.Errorf("type not found: %s", name)
}

// Global provider factory for registering provider factories
var globalProviderFactory = NewProviderFactory()

// Registry of provider types for reflection-based instantiation
var registeredProviderTypes []interface{}

// ComposerPackage represents a composer package
type ComposerPackage struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Type        string                 `json:"type"`
	Require     map[string]string      `json:"require"`
	Autoload    map[string]interface{} `json:"autoload"`
	Extra       ComposerExtra          `json:"extra"`
}

// ComposerExtra represents composer extra configuration
type ComposerExtra struct {
	Laravel LaravelExtra `json:"laravel"`
}

// LaravelExtra represents Laravel-specific composer configuration
type LaravelExtra struct {
	Providers []string               `json:"providers"`
	Aliases   map[string]string      `json:"aliases"`
	Config    map[string]interface{} `json:"config"`
}

// GoLaravelPackage represents a GoLaravel package configuration
type GoLaravelPackage struct {
	Name         string                 `json:"name"`
	Version      string                 `json:"version"`
	Description  string                 `json:"description"`
	Providers    []GoLaravelProvider    `json:"providers"`
	Config       map[string]interface{} `json:"config"`
	Migrations   []string               `json:"migrations"`
	Views        map[string]string      `json:"views"`
	Translations map[string]string      `json:"translations"`
	Assets       map[string]string      `json:"assets"`
	Commands     []string               `json:"commands"`
}

// GoLaravelProvider represents a provider configuration
type GoLaravelProvider struct {
	Name         string   `json:"name"`
	Class        string   `json:"class"`
	Deferred     bool     `json:"deferred"`
	Provides     []string `json:"provides"`
	Dependencies []string `json:"dependencies"`
}

// ProviderFactory creates service providers
type ProviderFactory struct {
	registry map[string]func() ServiceProvider
}

// NewProviderFactory creates a new provider factory
func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{
		registry: make(map[string]func() ServiceProvider),
	}
}

// Register registers a provider factory function
func (f *ProviderFactory) Register(name string, factory func() ServiceProvider) {
	f.registry[name] = factory
}

// Create creates a provider by name
func (f *ProviderFactory) Create(name string) (ServiceProvider, error) {
	factory, exists := f.registry[name]
	if !exists {
		return nil, fmt.Errorf("provider factory %s not found", name)
	}

	return factory(), nil
}

// GetRegistered returns all registered provider names
func (f *ProviderFactory) GetRegistered() []string {
	var names []string
	for name := range f.registry {
		names = append(names, name)
	}
	return names
}

// ProviderManager manages the entire provider system
type ProviderManager struct {
	registry *ProviderRegistry
	factory  *ProviderFactory
	config   *ProviderConfig
}

// ProviderConfig represents provider configuration
type ProviderConfig struct {
	AutoDiscovery  bool     `json:"auto_discovery"`
	DiscoveryPaths []string `json:"discovery_paths"`
	EagerLoad      []string `json:"eager_load"`
	DeferredLoad   []string `json:"deferred_load"`
	PackagePaths   []string `json:"package_paths"`
	CacheDiscovery bool     `json:"cache_discovery"`
	CachePath      string   `json:"cache_path"`
}

// NewProviderManager creates a new provider manager
func NewProviderManager(container *container.Container) *ProviderManager {
	return &ProviderManager{
		registry: NewProviderRegistry(container),
		factory:  NewProviderFactory(),
		config: &ProviderConfig{
			AutoDiscovery:  true,
			DiscoveryPaths: []string{"app/providers", "vendor"},
			EagerLoad:      []string{},
			DeferredLoad:   []string{},
			PackagePaths:   []string{"vendor"},
			CacheDiscovery: true,
			CachePath:      "storage/cache/providers.json",
		},
	}
}

// SetConfig sets the provider configuration
func (m *ProviderManager) SetConfig(config *ProviderConfig) *ProviderManager {
	m.config = config
	m.registry.SetAutoDiscovery(config.AutoDiscovery)
	m.registry.SetDiscoveryPaths(config.DiscoveryPaths)
	return m
}

// Register registers a service provider
func (m *ProviderManager) Register(provider ServiceProvider) error {
	return m.registry.Register(provider)
}

// RegisterFactory registers a provider factory
func (m *ProviderManager) RegisterFactory(name string, factory func() ServiceProvider) {
	m.factory.Register(name, factory)
}

// Boot boots all providers
func (m *ProviderManager) Boot() error {
	// Discover providers if auto-discovery is enabled
	if m.config.AutoDiscovery {
		if err := m.discoverProviders(); err != nil {
			return err
		}
	}

	// Load eager providers
	for _, providerName := range m.config.EagerLoad {
		if provider, err := m.factory.Create(providerName); err == nil {
			if err := m.registry.Register(provider); err != nil {
				return err
			}
		}
	}

	// Boot all providers
	return m.registry.Boot()
}

// discoverProviders discovers providers with caching
func (m *ProviderManager) discoverProviders() error {
	// Check cache first
	if m.config.CacheDiscovery {
		if cached, err := m.loadCachedProviders(); err == nil && cached != nil {
			return m.loadProvidersFromCache(cached)
		}
	}

	// Discover providers
	if err := m.registry.DiscoverProviders(); err != nil {
		return err
	}

	// Cache discovery results
	if m.config.CacheDiscovery {
		return m.cacheProviders()
	}

	return nil
}

// loadCachedProviders loads providers from cache
func (m *ProviderManager) loadCachedProviders() ([]CachedProvider, error) {
	data, err := os.ReadFile(m.config.CachePath)
	if err != nil {
		return nil, err
	}

	var cached []CachedProvider
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, err
	}

	return cached, nil
}

// loadProvidersFromCache loads providers from cached data
func (m *ProviderManager) loadProvidersFromCache(cached []CachedProvider) error {
	for _, providerData := range cached {
		if provider, err := m.factory.Create(providerData.Name); err == nil {
			if err := m.registry.Register(provider); err != nil {
				return err
			}
		}
	}
	return nil
}

// cacheProviders caches discovered providers
func (m *ProviderManager) cacheProviders() error {
	var cached []CachedProvider

	for name, provider := range m.registry.GetAll() {
		cached = append(cached, CachedProvider{
			Name:         name,
			Version:      provider.GetVersion(),
			Dependencies: provider.GetDependencies(),
		})
	}

	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return err
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(filepath.Dir(m.config.CachePath), 0755); err != nil {
		return err
	}

	return os.WriteFile(m.config.CachePath, data, 0644)
}

// CachedProvider represents a cached provider
type CachedProvider struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Dependencies []string `json:"dependencies"`
}

// GetRegistry returns the provider registry
func (m *ProviderManager) GetRegistry() *ProviderRegistry {
	return m.registry
}

// GetFactory returns the provider factory
func (m *ProviderManager) GetFactory() *ProviderFactory {
	return m.factory
}

// GetConfig returns the provider configuration
func (m *ProviderManager) GetConfig() *ProviderConfig {
	return m.config
}

// ClearCache clears the provider cache
func (m *ProviderManager) ClearCache() error {
	if _, err := os.Stat(m.config.CachePath); err == nil {
		return os.Remove(m.config.CachePath)
	}
	return nil
}

// Reflection-based provider discovery helpers

// DiscoverProvidersInPackage discovers providers in a Go package using reflection
func DiscoverProvidersInPackage(packagePath string) ([]ServiceProvider, error) {
	var providers []ServiceProvider

	// This would need to be implemented based on Go's reflection capabilities
	// and how providers are structured in packages

	return providers, nil
}

// GetProviderFromType creates a provider from a reflect.Type
func GetProviderFromType(providerType reflect.Type) (ServiceProvider, error) {
	// Check if the type implements ServiceProvider
	providerInterface := reflect.TypeOf((*ServiceProvider)(nil)).Elem()
	if !providerType.Implements(providerInterface) {
		return nil, fmt.Errorf("type %s does not implement ServiceProvider", providerType.Name())
	}

	// Create new instance
	providerValue := reflect.New(providerType).Elem()
	provider, ok := providerValue.Interface().(ServiceProvider)
	if !ok {
		return nil, fmt.Errorf("failed to convert %s to ServiceProvider", providerType.Name())
	}

	return provider, nil
}

// ScanForProviders scans for providers in a directory
func ScanForProviders(dir string) ([]string, error) {
	var providerFiles []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(d.Name(), "_provider.go") {
			providerFiles = append(providerFiles, path)
		}

		return nil
	})

	return providerFiles, err
}
