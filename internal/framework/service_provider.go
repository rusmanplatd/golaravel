package framework

import (
	"reflect"

	"github.com/rusman-plat-d/golaravel/internal/container"
)

// ExtendedServiceProvider interface extends the basic ServiceProvider with Laravel-like features
type ExtendedServiceProvider interface {
	ServiceProvider

	// GetProvides returns the services provided by this provider (for deferred providers)
	GetProvides() []string

	// IsDeferred returns whether this provider is deferred
	IsDeferred() bool
}

// BaseServiceProvider provides common functionality for service providers
type BaseServiceProvider struct {
	app       *Application
	container *container.Container
	deferred  bool
	provides  []string
}

// NewBaseServiceProvider creates a new base service provider
func NewBaseServiceProvider() *BaseServiceProvider {
	return &BaseServiceProvider{
		deferred: false,
		provides: []string{},
	}
}

// SetApplication sets the application instance
func (sp *BaseServiceProvider) SetApplication(app *Application) {
	sp.app = app
	sp.container = app.GetContainer()
}

// Register default implementation - to be overridden by concrete providers
func (sp *BaseServiceProvider) Register(app *Application) error {
	sp.SetApplication(app)
	return nil
}

// Boot default implementation - to be overridden by concrete providers
func (sp *BaseServiceProvider) Boot(app *Application) error {
	return nil
}

// GetProvides returns the services provided by this provider
func (sp *BaseServiceProvider) GetProvides() []string {
	return sp.provides
}

// IsDeferred returns whether this provider is deferred
func (sp *BaseServiceProvider) IsDeferred() bool {
	return sp.deferred
}

// SetDeferred marks the provider as deferred
func (sp *BaseServiceProvider) SetDeferred(deferred bool) {
	sp.deferred = deferred
}

// SetProvides sets the services provided by this provider
func (sp *BaseServiceProvider) SetProvides(provides []string) {
	sp.provides = provides
}

// Helper methods for service registration

// Bind registers a service in the container
func (sp *BaseServiceProvider) Bind(abstract string, factory interface{}) {
	if sp.container != nil {
		sp.container.Bind(abstract, factory)
	}
}

// Singleton registers a singleton service in the container
func (sp *BaseServiceProvider) Singleton(abstract string, factory interface{}) {
	if sp.container != nil {
		sp.container.Singleton(abstract, factory)
	}
}

// Instance registers an instance in the container
func (sp *BaseServiceProvider) Instance(abstract string, instance interface{}) {
	if sp.container != nil {
		sp.container.Instance(abstract, instance)
	}
}

// Alias creates an alias for a service
func (sp *BaseServiceProvider) Alias(abstract, alias string) {
	if sp.container != nil {
		sp.container.Alias(abstract, alias)
	}
}

// Extend allows extending a service after it's resolved
func (sp *BaseServiceProvider) Extend(abstract string, extender func(interface{}) interface{}) {
	if sp.container != nil {
		sp.container.Extend(abstract, extender)
	}
}

// Tag assigns a tag to services
func (sp *BaseServiceProvider) Tag(abstracts []string, tag string) {
	if sp.container != nil {
		sp.container.Tag(abstracts, tag)
	}
}

// Make resolves a service from the container
func (sp *BaseServiceProvider) Make(abstract string) (interface{}, error) {
	if sp.container != nil {
		return sp.container.Make(abstract)
	}
	return nil, container.ErrServiceNotFound
}

// MustMake resolves a service from the container and panics if it fails
func (sp *BaseServiceProvider) MustMake(abstract string) interface{} {
	if sp.container != nil {
		return sp.container.MustMake(abstract)
	}
	panic("container not available")
}

// App returns the application instance
func (sp *BaseServiceProvider) App() *Application {
	return sp.app
}

// Container returns the container instance
func (sp *BaseServiceProvider) Container() *container.Container {
	return sp.container
}

// Config returns the application configuration
func (sp *BaseServiceProvider) Config() interface{} {
	if sp.app != nil {
		return sp.app.GetConfig()
	}
	return nil
}

// Logger returns the application logger
func (sp *BaseServiceProvider) Logger() interface{} {
	if sp.app != nil {
		return sp.app.GetLogger()
	}
	return nil
}

// PublishableServiceProvider interface for providers that can publish assets
type PublishableServiceProvider interface {
	ServiceProvider

	// GetPublishes returns the assets to be published
	GetPublishes() map[string]string

	// GetPublishGroups returns the publish groups
	GetPublishGroups() map[string][]string
}

// DeferrableServiceProvider interface for deferred providers
type DeferrableServiceProvider interface {
	ServiceProvider

	// GetWhen returns the events that trigger loading of this provider
	GetWhen() []string
}

// ServiceProviderRegistry manages service provider registration
type ServiceProviderRegistry struct {
	providers         []ServiceProvider
	extendedProviders []ExtendedServiceProvider
	deferredProviders map[string]ExtendedServiceProvider
	loadedProviders   map[string]bool
	manifest          *ProviderManifest
}

// ProviderManifest represents the service provider manifest
type ProviderManifest struct {
	Providers map[string]ProviderInfo `json:"providers"`
	Eager     []string                `json:"eager"`
	Deferred  map[string][]string     `json:"deferred"`
	When      map[string][]string     `json:"when"`
}

// ProviderInfo contains information about a service provider
type ProviderInfo struct {
	Name     string   `json:"name"`
	Class    string   `json:"class"`
	Provides []string `json:"provides,omitempty"`
	When     []string `json:"when,omitempty"`
	Deferred bool     `json:"deferred"`
}

// NewServiceProviderRegistry creates a new service provider registry
func NewServiceProviderRegistry() *ServiceProviderRegistry {
	return &ServiceProviderRegistry{
		providers:         make([]ServiceProvider, 0),
		extendedProviders: make([]ExtendedServiceProvider, 0),
		deferredProviders: make(map[string]ExtendedServiceProvider),
		loadedProviders:   make(map[string]bool),
		manifest: &ProviderManifest{
			Providers: make(map[string]ProviderInfo),
			Eager:     make([]string, 0),
			Deferred:  make(map[string][]string),
			When:      make(map[string][]string),
		},
	}
}

// Register registers a service provider
func (spr *ServiceProviderRegistry) Register(provider ServiceProvider) {
	providerName := reflect.TypeOf(provider).Elem().Name()

	// Check if provider implements ExtendedServiceProvider
	if extProvider, ok := provider.(ExtendedServiceProvider); ok {
		spr.extendedProviders = append(spr.extendedProviders, extProvider)

		if extProvider.IsDeferred() {
			// Store deferred provider for later loading
			for _, service := range extProvider.GetProvides() {
				spr.deferredProviders[service] = extProvider
			}

			// Add to manifest
			spr.manifest.Deferred[providerName] = extProvider.GetProvides()

			if deferrable, ok := extProvider.(DeferrableServiceProvider); ok {
				spr.manifest.When[providerName] = deferrable.GetWhen()
			}
		} else {
			// Register eager provider
			spr.providers = append(spr.providers, provider)
			spr.manifest.Eager = append(spr.manifest.Eager, providerName)
		}

		// Add provider info to manifest
		info := ProviderInfo{
			Name:     providerName,
			Class:    reflect.TypeOf(provider).String(),
			Provides: extProvider.GetProvides(),
			Deferred: extProvider.IsDeferred(),
		}

		if deferrable, ok := extProvider.(DeferrableServiceProvider); ok {
			info.When = deferrable.GetWhen()
		}

		spr.manifest.Providers[providerName] = info
	} else {
		// Basic service provider - always eager
		spr.providers = append(spr.providers, provider)
		spr.manifest.Eager = append(spr.manifest.Eager, providerName)

		// Add provider info to manifest
		info := ProviderInfo{
			Name:     providerName,
			Class:    reflect.TypeOf(provider).String(),
			Deferred: false,
		}

		spr.manifest.Providers[providerName] = info
	}
}

// LoadDeferred loads a deferred service provider
func (spr *ServiceProviderRegistry) LoadDeferred(service string, app *Application) error {
	if extProvider, exists := spr.deferredProviders[service]; exists {
		providerName := reflect.TypeOf(extProvider).Elem().Name()

		if !spr.loadedProviders[providerName] {
			// Cast to ServiceProvider to call Register and Boot methods
			provider := ServiceProvider(extProvider)

			if err := provider.Register(app); err != nil {
				return err
			}

			if err := provider.Boot(app); err != nil {
				return err
			}

			spr.loadedProviders[providerName] = true
		}
	}

	return nil
}

// GetProviders returns all registered providers
func (spr *ServiceProviderRegistry) GetProviders() []ServiceProvider {
	return spr.providers
}

// GetManifest returns the provider manifest
func (spr *ServiceProviderRegistry) GetManifest() *ProviderManifest {
	return spr.manifest
}

// IsLoaded checks if a provider is loaded
func (spr *ServiceProviderRegistry) IsLoaded(providerName string) bool {
	return spr.loadedProviders[providerName]
}
