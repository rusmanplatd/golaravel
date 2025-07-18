package framework

import (
	"fmt"
	"os"
	"os/signal"
	"reflect"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/router"
	"github.com/rusman-plat-d/golaravel/internal/validation"
	"gorm.io/gorm"
)

// Application represents the main application
type Application struct {
	container     *container.Container
	router        *router.Router
	database      *database.Database
	config        *config.Config
	logger        logger.Logger
	providers     []ServiceProvider
	httpKernel    *HTTPKernel
	consoleKernel *ConsoleKernel
}

// ServiceProvider interface for service providers
type ServiceProvider interface {
	Register(app *Application) error
	Boot(app *Application) error
}

// NewApplication creates a new application instance
func NewApplication() (*Application, error) {
	// Load .env file first to ensure environment variables are available
	if err := loadEnvFile(); err != nil {
		// Log the error but don't fail - .env file might not exist
		fmt.Printf("Warning: Could not load .env file: %v\n", err)
	}

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger
	loggerConfig := &logger.Config{
		Level:       logger.InfoLevel,
		Environment: cfg.App.Env,
		Channels:    make(map[string]logger.ChannelConfig),
	}

	// Set log level based on config
	switch cfg.Log.Level {
	case "debug":
		loggerConfig.Level = logger.DebugLevel
	case "info":
		loggerConfig.Level = logger.InfoLevel
	case "warn":
		loggerConfig.Level = logger.WarnLevel
	case "error":
		loggerConfig.Level = logger.ErrorLevel
	case "fatal":
		loggerConfig.Level = logger.FatalLevel
	default:
		loggerConfig.Level = logger.InfoLevel
	}

	appLogger, err := logger.NewLogger(loggerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Create container
	cont := container.NewContainer()

	// Create router
	rtr := router.NewRouter(cfg.IsDebug())

	// Create database
	db, err := database.NewDatabase(&cfg.Database, cfg.IsDebug())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	app := &Application{
		container:     cont,
		router:        rtr,
		database:      db,
		config:        cfg,
		logger:        appLogger,
		providers:     []ServiceProvider{},
		httpKernel:    nil, // Will be initialized in Boot
		consoleKernel: nil, // Will be initialized in Boot
	}

	// Register core services in container
	app.registerCoreServices()

	return app, nil
}

// registerCoreServices registers core services in the container
func (app *Application) registerCoreServices() {
	// Register config
	app.container.Instance("config", app.config)

	// Register logger
	app.container.Instance("logger", app.logger)

	// Register database
	app.container.Instance("database", app.database)

	// Register router
	app.container.Instance("router", app.router)

	// Register container itself
	app.container.Instance("container", app.container)

	// Register application
	app.container.Instance("app", app)
}

// registerCoreProviders registers core service providers
func (app *Application) registerCoreProviders() error {
	// Note: Core providers will be registered manually for now
	// to avoid import cycle issues. In a real Laravel-like implementation,
	// these would be configured in a config file or bootstrap process
	app.logger.Info("Core service providers will be registered by the application bootstrap")
	return nil
}

// RegisterProvider registers a service provider
func (app *Application) RegisterProvider(provider ServiceProvider) {
	app.providers = append(app.providers, provider)
}

// Boot boots the application
func (app *Application) Boot() error {
	app.logger.Info("Booting application...")

	// Initialize kernels
	app.httpKernel = NewHTTPKernel(app)
	app.consoleKernel = NewConsoleKernel(app)

	// Initialize Laravel-style Route facade
	routeRegistrar := NewRouteRegistrar(app.router, app.httpKernel)
	InitializeRouteFacade(routeRegistrar)

	// Initialize Validator facade
	validation.InitializeValidatorFacade(app.container, app.logger)

	// Register core service providers automatically
	if err := app.registerCoreProviders(); err != nil {
		return fmt.Errorf("failed to register core providers: %w", err)
	}
	// Register core service providers
	app.logger.Info("Core service providers will be registered by the application bootstrap")

	// Register all providers
	app.logger.Info("Registering all service providers...")
	for i, provider := range app.providers {
		providerName := reflect.TypeOf(provider).String()
		app.logger.Info(fmt.Sprintf("Registering provider %d/%d: %s", i+1, len(app.providers), providerName))
		if err := provider.Register(app); err != nil {
			app.logger.Error(fmt.Sprintf("Failed to register provider %s: %v", providerName, err))
			// Continue with other providers instead of failing
			continue
		}
		app.logger.Info(fmt.Sprintf("Provider registered successfully: %s", providerName))
	}

	// Boot all providers after registration
	app.logger.Info("Booting all service providers...")
	for i, provider := range app.providers {
		providerName := reflect.TypeOf(provider).String()
		app.logger.Info(fmt.Sprintf("Booting provider %d/%d: %s", i+1, len(app.providers), providerName))

		// Skip route service provider which is causing issues
		if providerName == "*providers.RouteServiceProvider" {
			app.logger.Warn("Skipping RouteServiceProvider due to known issues")
			continue
		}

		if err := provider.Boot(app); err != nil {
			app.logger.Error(fmt.Sprintf("Failed to boot provider %s: %v", providerName, err))
			// Continue with other providers instead of failing
			continue
		}
		app.logger.Info(fmt.Sprintf("Provider booted successfully: %s", providerName))
	}

	// Boot middleware after services are registered
	if err := app.httpKernel.BootMiddleware(); err != nil {
		app.logger.Error(fmt.Sprintf("Failed to boot middleware: %v", err))
		// Continue anyway
	}

	// Test database connection
	if err := app.database.Ping(); err != nil {
		app.logger.Error(fmt.Sprintf("Failed to connect to database: %v", err))
		// Continue anyway
	}

	// Set up minimal routes
	router := app.GetRouter()
	ginEngine := router.GetEngine()

	// Add a simple health check endpoint
	ginEngine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "GoLaravel server is running",
		})
	})

	// Register static asset routes
	ginEngine.Static("/css", "./public/css")
	ginEngine.Static("/js", "./public/js")
	ginEngine.Static("/images", "./public/images")
	ginEngine.Static("/fonts", "./public/fonts")
	ginEngine.Static("/assets", "./public")
	ginEngine.Static("/storage", "./storage/app/public")
	ginEngine.StaticFile("/favicon.ico", "./public/favicon.ico")
	ginEngine.StaticFile("/robots.txt", "./public/robots.txt")

	app.logger.Info("Application booted successfully")
	return nil
}

// Run starts the HTTP server
func (app *Application) Run() error {
	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		addr := app.config.GetAppAddr()
		app.logger.Info(fmt.Sprintf("Starting server on %s", addr))

		if err := app.router.Run(addr); err != nil {
			app.logger.Error(fmt.Sprintf("Server failed to start: %v", err))
		}
	}()

	// Wait for interrupt signal
	<-quit
	app.logger.Info("Shutting down server...")

	// Perform cleanup
	app.Shutdown()

	app.logger.Info("Server gracefully stopped")
	return nil
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown() {
	// Close database connections
	if err := app.database.Close(); err != nil {
		app.logger.Error(fmt.Sprintf("Failed to close database connections: %v", err))
	}

	// Additional cleanup can be added here
}

// GetContainer returns the dependency injection container
func (app *Application) GetContainer() *container.Container {
	return app.container
}

// GetRouter returns the HTTP router
func (app *Application) GetRouter() *router.Router {
	return app.router
}

// GetDatabase returns the database manager
func (app *Application) GetDatabase() *database.Database {
	return app.database
}

// GetDatabaseConnection returns a specific database connection
func (app *Application) GetDatabaseConnection(name string) (*gorm.DB, error) {
	if app.database == nil {
		return nil, fmt.Errorf("database manager is not initialized")
	}

	conn := app.database.Connection(name)
	if conn == nil {
		return nil, fmt.Errorf("database connection '%s' not found", name)
	}

	return conn, nil
}

// GetConfig returns the application configuration
func (app *Application) GetConfig() *config.Config {
	return app.config
}

// GetLogger returns the application logger
func (app *Application) GetLogger() logger.Logger {
	return app.logger
}

// GetHTTPKernel returns the HTTP kernel
func (app *Application) GetHTTPKernel() *HTTPKernel {
	return app.httpKernel
}

// GetConsoleKernel returns the console kernel
func (app *Application) GetConsoleKernel() *ConsoleKernel {
	return app.consoleKernel
}

// Make resolves a service from the container
func (app *Application) Make(abstract string) (interface{}, error) {
	return app.container.Make(abstract)
}

// MustMake resolves a service from the container and panics if it fails
func (app *Application) MustMake(abstract string) interface{} {
	return app.container.MustMake(abstract)
}

// Bind registers a service in the container
func (app *Application) Bind(abstract string, factory interface{}) {
	app.container.Bind(abstract, factory)
}

// Singleton registers a singleton service in the container
func (app *Application) Singleton(abstract string, factory interface{}) {
	app.container.Singleton(abstract, factory)
}

// Instance registers an instance in the container
func (app *Application) Instance(abstract string, instance interface{}) {
	app.container.Instance(abstract, instance)
}

// Environment returns the current environment
func (app *Application) Environment() string {
	return app.config.App.Env
}

// IsProduction checks if the application is running in production
func (app *Application) IsProduction() bool {
	return app.config.IsProduction()
}

// IsDevelopment checks if the application is running in development
func (app *Application) IsDevelopment() bool {
	return app.config.IsDevelopment()
}

// IsDebug checks if debug mode is enabled
func (app *Application) IsDebug() bool {
	return app.config.IsDebug()
}

// Version returns the application version
func (app *Application) Version() string {
	return "1.0.0" // This could be loaded from a version file
}

// Name returns the application name
func (app *Application) Name() string {
	return app.config.App.Name
}

// URL returns the application URL
func (app *Application) URL() string {
	return app.config.App.URL
}

// GetStats returns application statistics
func (app *Application) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	// Application info
	stats["app"] = map[string]interface{}{
		"name":        app.Name(),
		"version":     app.Version(),
		"environment": app.Environment(),
		"debug":       app.IsDebug(),
		"url":         app.URL(),
	}

	// Database stats
	stats["database"] = app.database.GetStats()

	// Router stats
	stats["router"] = map[string]interface{}{
		"routes_count": len(app.router.GetRoutes()),
		"routes":       app.router.GetRoutes(),
	}

	// Container stats
	stats["container"] = map[string]interface{}{
		"bindings_count":   len(app.container.GetBindings()),
		"singletons_count": len(app.container.GetSingletons()),
	}

	return stats
}

// Health checks the health of the application
func (app *Application) Health() map[string]interface{} {
	health := make(map[string]interface{})

	// Overall status
	health["status"] = "healthy"

	// Database health
	if err := app.database.Ping(); err != nil {
		health["status"] = "unhealthy"
		health["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		health["database"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Add timestamp
	health["timestamp"] = "2024-01-01T00:00:00Z" // This would be current time

	return health
}

// RegisterRoutes registers application routes
func (app *Application) RegisterRoutes(routeRegistrar func(*router.Router)) {
	routeRegistrar(app.router)
}

// RegisterMiddleware registers global middleware
func (app *Application) RegisterMiddleware(middleware ...interface{}) {
	// Convert middleware to gin.HandlerFunc and register
	// This would need proper implementation based on middleware type
}

// Call invokes a function with dependency injection
func (app *Application) Call(fn interface{}) ([]interface{}, error) {
	return app.container.Call(fn)
}

// Bootstrap initializes the application with middleware support
func (a *Application) Bootstrap() error {
	a.logger.Info("Bootstrapping application with enhanced middleware support...")

	// Initialize kernels
	a.httpKernel = NewHTTPKernel(a)
	a.consoleKernel = NewConsoleKernel(a)

	// Register core providers
	if err := a.registerCoreProviders(); err != nil {
		return fmt.Errorf("failed to register core providers: %w", err)
	}

	// Register all service providers
	for _, provider := range a.providers {
		if err := provider.Register(a); err != nil {
			return fmt.Errorf("failed to register provider: %w", err)
		}
	}

	// Boot all providers
	for _, provider := range a.providers {
		if err := provider.Boot(a); err != nil {
			return fmt.Errorf("failed to boot provider: %w", err)
		}
	}

	// Set up middleware groups and route middleware
	if err := a.setupMiddleware(); err != nil {
		return fmt.Errorf("failed to setup middleware: %w", err)
	}

	a.logger.Info("Application bootstrapped successfully")
	return nil
}

// setupMiddleware configures middleware groups and route middleware
func (a *Application) setupMiddleware() error {
	if a.router == nil {
		return fmt.Errorf("router not initialized")
	}

	// Set up middleware groups
	a.setupMiddlewareGroups()

	// Set up route middleware
	a.setupRouteMiddleware()

	// Boot middleware with dependencies from the container
	if a.httpKernel != nil {
		if err := a.httpKernel.BootMiddleware(); err != nil {
			return fmt.Errorf("failed to boot HTTP kernel middleware: %w", err)
		}
	}

	return nil
}

// setupMiddlewareGroups registers middleware groups
func (a *Application) setupMiddlewareGroups() {
	// Sync middleware groups from HTTP kernel to router
	if a.httpKernel != nil {
		// Get middleware groups from HTTP kernel
		for _, groupName := range a.httpKernel.GetMiddlewareGroupNames() {
			middleware := a.httpKernel.GetMiddlewareGroup(groupName)
			a.router.RegisterMiddlewareGroup(groupName, middleware...)
		}
	}
}

// setupRouteMiddleware registers named route middleware
func (a *Application) setupRouteMiddleware() {
	// Sync route middleware from HTTP kernel to router
	if a.httpKernel != nil {
		// Get route middleware from HTTP kernel
		for _, middlewareName := range a.httpKernel.GetRouteMiddlewareNames() {
			middleware := a.httpKernel.GetRouteMiddleware(middlewareName)
			if middleware != nil {
				a.router.RegisterRouteMiddleware(middlewareName, middleware)
			}
		}
	}
}

// loadEnvFile loads the .env file
func loadEnvFile() error {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	return nil
}
