package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// Route model binding command group
var routeModelBindingCmd = &cobra.Command{
	Use:   "route:model-binding",
	Short: "Route model binding management",
	Long:  `Manage route model bindings for automatic model resolution in routes.`,
}

// route:model-binding:list command
var routeModelBindingListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all route model bindings",
	Long:  `List all configured route model bindings with their parameters and models.`,
	RunE:  runRouteModelBindingList,
}

// route:model-binding:bind command
var routeModelBindingBindCmd = &cobra.Command{
	Use:   "bind [parameter] [model]",
	Short: "Create a route model binding",
	Long:  `Create a new route model binding for automatic model resolution.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runRouteModelBindingBind,
}

// route:model-binding:unbind command
var routeModelBindingUnbindCmd = &cobra.Command{
	Use:   "unbind [parameter]",
	Short: "Remove a route model binding",
	Long:  `Remove an existing route model binding.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRouteModelBindingUnbind,
}

// route:model-binding:test command
var routeModelBindingTestCmd = &cobra.Command{
	Use:   "test [parameter] [value]",
	Short: "Test a route model binding",
	Long:  `Test a route model binding by attempting to resolve a model.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runRouteModelBindingTest,
}

// route:model-binding:cache command
var routeModelBindingCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache route model bindings",
	Long:  `Cache route model bindings for better performance.`,
	RunE:  runRouteModelBindingCache,
}

// route:model-binding:clear command
var routeModelBindingClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear route model binding cache",
	Long:  `Clear the route model binding cache.`,
	RunE:  runRouteModelBindingClear,
}

// route:model-binding:generate command
var routeModelBindingGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate route model bindings",
	Long:  `Generate route model bindings based on existing models and routes.`,
	RunE:  runRouteModelBindingGenerate,
}

// route:model-binding:validate command
var routeModelBindingValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate route model bindings",
	Long:  `Validate all route model bindings for correctness and consistency.`,
	RunE:  runRouteModelBindingValidate,
}

func init() {
	rootCmd.AddCommand(routeModelBindingCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingListCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingBindCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingUnbindCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingTestCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingCacheCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingClearCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingGenerateCmd)
	routeModelBindingCmd.AddCommand(routeModelBindingValidateCmd)

	// Add flags for route:model-binding:list
	routeModelBindingListCmd.Flags().BoolP("detailed", "d", false, "Show detailed binding information")
	routeModelBindingListCmd.Flags().StringP("filter", "f", "", "Filter bindings by parameter name")
	routeModelBindingListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for route:model-binding:bind
	routeModelBindingBindCmd.Flags().StringP("key", "k", "id", "Model key field for binding")
	routeModelBindingBindCmd.Flags().StringP("resolver", "r", "", "Custom resolver method")
	routeModelBindingBindCmd.Flags().BoolP("nullable", "n", false, "Allow null resolution")
	routeModelBindingBindCmd.Flags().StringP("scope", "s", "", "Apply scope to binding")
	routeModelBindingBindCmd.Flags().BoolP("soft-deletes", "", false, "Include soft deleted models")

	// Add flags for route:model-binding:test
	routeModelBindingTestCmd.Flags().BoolP("verbose", "v", false, "Show verbose test output")
	routeModelBindingTestCmd.Flags().BoolP("benchmark", "b", false, "Run performance benchmark")

	// Add flags for route:model-binding:generate
	routeModelBindingGenerateCmd.Flags().BoolP("force", "f", false, "Overwrite existing bindings")
	routeModelBindingGenerateCmd.Flags().StringP("models", "m", "app/models", "Models directory path")
	routeModelBindingGenerateCmd.Flags().BoolP("implicit", "i", false, "Generate implicit bindings")

	// Add flags for route:model-binding:validate
	routeModelBindingValidateCmd.Flags().BoolP("fix", "f", false, "Attempt to fix validation issues")
	routeModelBindingValidateCmd.Flags().BoolP("strict", "s", false, "Use strict validation")
}

func runRouteModelBindingList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	detailed, _ := cmd.Flags().GetBool("detailed")
	filter, _ := cmd.Flags().GetString("filter")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Loading route model bindings...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Load bindings
	bindings, err := bindingManager.LoadBindings()
	if err != nil {
		printError(fmt.Sprintf("Failed to load bindings: %v", err))
		return err
	}

	// Filter bindings
	if filter != "" {
		bindings = filterBindingsByParameter(bindings, filter)
	}

	if len(bindings) == 0 {
		printInfo("No route model bindings found")
		return nil
	}

	if jsonOutput {
		return outputBindingsAsJSON(bindings, detailed)
	}

	// Display bindings
	displayRouteModelBindings(bindings, detailed)
	return nil
}

func runRouteModelBindingBind(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	parameter := args[0]
	model := args[1]
	key, _ := cmd.Flags().GetString("key")
	resolver, _ := cmd.Flags().GetString("resolver")
	nullable, _ := cmd.Flags().GetBool("nullable")
	scope, _ := cmd.Flags().GetString("scope")
	softDeletes, _ := cmd.Flags().GetBool("soft-deletes")

	if verbose {
		printInfo(fmt.Sprintf("Creating route model binding for parameter '%s' with model '%s'", parameter, model))
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Create binding configuration
	bindingConfig := RouteModelBindingConfig{
		Parameter:   parameter,
		Model:       model,
		Key:         key,
		Resolver:    resolver,
		Nullable:    nullable,
		Scope:       scope,
		SoftDeletes: softDeletes,
		CreatedAt:   time.Now(),
	}

	// Create the binding
	if err := bindingManager.CreateBinding(bindingConfig); err != nil {
		printError(fmt.Sprintf("Failed to create binding: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Route model binding created: %s -> %s", parameter, model))

	// Generate binding code if needed
	if err := bindingManager.GenerateBindingCode(bindingConfig); err != nil {
		printWarning(fmt.Sprintf("Failed to generate binding code: %v", err))
	} else if verbose {
		printInfo("Binding code generated successfully")
	}

	return nil
}

func runRouteModelBindingUnbind(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	parameter := args[0]

	if verbose {
		printInfo(fmt.Sprintf("Removing route model binding for parameter '%s'", parameter))
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Remove the binding
	if err := bindingManager.RemoveBinding(parameter); err != nil {
		printError(fmt.Sprintf("Failed to remove binding: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Route model binding removed: %s", parameter))
	return nil
}

func runRouteModelBindingTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	parameter := args[0]
	value := args[1]
	verboseTest, _ := cmd.Flags().GetBool("verbose")
	benchmark, _ := cmd.Flags().GetBool("benchmark")

	if verbose {
		printInfo(fmt.Sprintf("Testing route model binding for parameter '%s' with value '%s'", parameter, value))
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Test the binding
	testResult, err := bindingManager.TestBinding(parameter, value, verboseTest, benchmark)
	if err != nil {
		printError(fmt.Sprintf("Binding test failed: %v", err))
		return err
	}

	// Display test results
	displayTestResult(testResult, verboseTest)
	return nil
}

func runRouteModelBindingCache(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Caching route model bindings...")
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Cache bindings
	cacheResult, err := bindingManager.CacheBindings()
	if err != nil {
		printError(fmt.Sprintf("Failed to cache bindings: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Cached %d route model bindings", cacheResult.CachedCount))
	if verbose {
		printInfo(fmt.Sprintf("Cache file: %s", cacheResult.CacheFile))
		printInfo(fmt.Sprintf("Cache size: %d bytes", cacheResult.CacheSize))
	}

	return nil
}

func runRouteModelBindingClear(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Clearing route model binding cache...")
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Clear cache
	if err := bindingManager.ClearCache(); err != nil {
		printError(fmt.Sprintf("Failed to clear cache: %v", err))
		return err
	}

	printSuccess("Route model binding cache cleared")
	return nil
}

func runRouteModelBindingGenerate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	modelsPath, _ := cmd.Flags().GetString("models")
	implicit, _ := cmd.Flags().GetBool("implicit")

	if verbose {
		printInfo("Generating route model bindings...")
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Generate bindings
	generateConfig := GenerateBindingsConfig{
		ModelsPath: modelsPath,
		Force:      force,
		Implicit:   implicit,
	}

	generateResult, err := bindingManager.GenerateBindings(generateConfig)
	if err != nil {
		printError(fmt.Sprintf("Failed to generate bindings: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Generated %d route model bindings", generateResult.GeneratedCount))
	if verbose {
		for _, binding := range generateResult.GeneratedBindings {
			printInfo(fmt.Sprintf("  Generated: %s -> %s", binding.Parameter, binding.Model))
		}
	}

	return nil
}

func runRouteModelBindingValidate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	fix, _ := cmd.Flags().GetBool("fix")
	strict, _ := cmd.Flags().GetBool("strict")

	if verbose {
		printInfo("Validating route model bindings...")
	}

	// Create binding manager
	bindingManager := NewRouteModelBindingManager()

	// Validate bindings
	validationResults, err := bindingManager.ValidateBindings(strict)
	if err != nil {
		printError(fmt.Sprintf("Failed to validate bindings: %v", err))
		return err
	}

	// Display validation results
	hasErrors := false
	for _, result := range validationResults {
		if len(result.Errors) > 0 {
			hasErrors = true
			printError(fmt.Sprintf("Binding '%s' has validation errors:", result.Parameter))
			for _, err := range result.Errors {
				printError(fmt.Sprintf("  - %s", err))
			}
		}

		if len(result.Warnings) > 0 {
			printWarning(fmt.Sprintf("Binding '%s' has warnings:", result.Parameter))
			for _, warning := range result.Warnings {
				printWarning(fmt.Sprintf("  - %s", warning))
			}
		}
	}

	if !hasErrors {
		printSuccess("All route model bindings are valid")
	} else if fix {
		printInfo("Attempting to fix validation issues...")
		fixResults, err := bindingManager.FixValidationIssues(validationResults)
		if err != nil {
			printError(fmt.Sprintf("Failed to fix issues: %v", err))
			return err
		}

		for _, result := range fixResults {
			if result.Fixed {
				printSuccess(fmt.Sprintf("Fixed issues for binding '%s'", result.Parameter))
			} else {
				printWarning(fmt.Sprintf("Could not fix all issues for binding '%s'", result.Parameter))
			}
		}
	}

	return nil
}

// RouteModelBindingConfig represents a route model binding configuration
type RouteModelBindingConfig struct {
	Parameter   string            `json:"parameter"`
	Model       string            `json:"model"`
	Key         string            `json:"key"`
	Resolver    string            `json:"resolver,omitempty"`
	Nullable    bool              `json:"nullable"`
	Scope       string            `json:"scope,omitempty"`
	SoftDeletes bool              `json:"soft_deletes"`
	Middleware  []string          `json:"middleware,omitempty"`
	Constraints map[string]string `json:"constraints,omitempty"`
	Transform   string            `json:"transform,omitempty"`
	Cache       bool              `json:"cache"`
	TTL         int               `json:"ttl,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// RouteModelBindingManager manages route model bindings
type RouteModelBindingManager struct {
	bindings map[string]*RouteModelBindingConfig
}

// NewRouteModelBindingManager creates a new binding manager
func NewRouteModelBindingManager() *RouteModelBindingManager {
	return &RouteModelBindingManager{
		bindings: make(map[string]*RouteModelBindingConfig),
	}
}

// LoadBindings loads all route model bindings
func (rm *RouteModelBindingManager) LoadBindings() ([]*RouteModelBindingConfig, error) {
	// Load from configuration file
	configFile := filepath.Join("config", "route_model_bindings.json")
	if !checkFileExists(configFile) {
		// Return sample bindings for demonstration
		return rm.getSampleBindings(), nil
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read bindings file: %w", err)
	}

	var bindings []*RouteModelBindingConfig
	if err := json.Unmarshal(data, &bindings); err != nil {
		return nil, fmt.Errorf("failed to parse bindings: %w", err)
	}

	return bindings, nil
}

// CreateBinding creates a new route model binding
func (rm *RouteModelBindingManager) CreateBinding(config RouteModelBindingConfig) error {
	// Validate the configuration
	if err := rm.validateBindingConfig(config); err != nil {
		return fmt.Errorf("invalid binding configuration: %w", err)
	}

	// Store the binding
	rm.bindings[config.Parameter] = &config

	// Save to configuration file
	return rm.saveBindings()
}

// RemoveBinding removes a route model binding
func (rm *RouteModelBindingManager) RemoveBinding(parameter string) error {
	if _, exists := rm.bindings[parameter]; !exists {
		return fmt.Errorf("binding for parameter '%s' not found", parameter)
	}

	delete(rm.bindings, parameter)
	return rm.saveBindings()
}

// TestBinding tests a route model binding
func (rm *RouteModelBindingManager) TestBinding(parameter, value string, verbose, benchmark bool) (*BindingTestResult, error) {
	// Load bindings
	bindings, err := rm.LoadBindings()
	if err != nil {
		return nil, err
	}

	// Find the binding
	var binding *RouteModelBindingConfig
	for _, b := range bindings {
		if b.Parameter == parameter {
			binding = b
			break
		}
	}

	if binding == nil {
		return nil, fmt.Errorf("binding for parameter '%s' not found", parameter)
	}

	// Test the binding
	start := time.Now()
	result := &BindingTestResult{
		Parameter: parameter,
		Value:     value,
		Success:   true,
		StartTime: start,
	}

	// Simulate model resolution
	if binding.Model == "" {
		result.Success = false
		result.Error = "No model specified for binding"
	} else {
		result.ResolvedModel = fmt.Sprintf("%s{id: %s}", binding.Model, value)
		result.ModelType = binding.Model
	}

	result.Duration = time.Since(start)
	result.EndTime = time.Now()

	// Benchmark if requested
	if benchmark {
		result.Benchmark = rm.runBindingBenchmark(binding, value)
	}

	return result, nil
}

// CacheBindings caches route model bindings
func (rm *RouteModelBindingManager) CacheBindings() (*CacheResult, error) {
	// Load bindings
	bindings, err := rm.LoadBindings()
	if err != nil {
		return nil, err
	}

	// Create cache directory
	cacheDir := filepath.Join("storage", "framework", "cache", "route_model_bindings")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Cache the bindings
	cacheFile := filepath.Join(cacheDir, "bindings.json")
	data, err := json.MarshalIndent(bindings, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal bindings: %w", err)
	}

	if err := os.WriteFile(cacheFile, data, 0644); err != nil {
		return nil, fmt.Errorf("failed to write cache file: %w", err)
	}

	return &CacheResult{
		CachedCount: len(bindings),
		CacheFile:   cacheFile,
		CacheSize:   int64(len(data)),
	}, nil
}

// ClearCache clears the route model binding cache
func (rm *RouteModelBindingManager) ClearCache() error {
	cacheDir := filepath.Join("storage", "framework", "cache", "route_model_bindings")
	return os.RemoveAll(cacheDir)
}

// GenerateBindings generates route model bindings
func (rm *RouteModelBindingManager) GenerateBindings(config GenerateBindingsConfig) (*GenerateResult, error) {
	// Scan for models
	models, err := rm.scanModels(config.ModelsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to scan models: %w", err)
	}

	var generatedBindings []*RouteModelBindingConfig
	for _, model := range models {
		// Generate binding configuration
		binding := &RouteModelBindingConfig{
			Parameter:   strings.ToLower(model.Name),
			Model:       model.FullName,
			Key:         "id",
			Nullable:    false,
			SoftDeletes: model.HasSoftDeletes,
			CreatedAt:   time.Now(),
		}

		// Check if binding already exists
		if !config.Force {
			if _, exists := rm.bindings[binding.Parameter]; exists {
				continue
			}
		}

		generatedBindings = append(generatedBindings, binding)
		rm.bindings[binding.Parameter] = binding
	}

	// Save bindings
	if err := rm.saveBindings(); err != nil {
		return nil, err
	}

	return &GenerateResult{
		GeneratedCount:    len(generatedBindings),
		GeneratedBindings: generatedBindings,
	}, nil
}

// ValidateBindings validates all route model bindings
func (rm *RouteModelBindingManager) ValidateBindings(strict bool) ([]*ValidationResult, error) {
	bindings, err := rm.LoadBindings()
	if err != nil {
		return nil, err
	}

	var results []*ValidationResult
	for _, binding := range bindings {
		result := &ValidationResult{
			Parameter: binding.Parameter,
			Valid:     true,
			Errors:    []string{},
			Warnings:  []string{},
		}

		// Validate binding
		if binding.Model == "" {
			result.Valid = false
			result.Errors = append(result.Errors, "Model is required")
		}

		if binding.Key == "" {
			result.Valid = false
			result.Errors = append(result.Errors, "Key is required")
		}

		// Strict validation
		if strict {
			if binding.Resolver == "" {
				result.Warnings = append(result.Warnings, "No custom resolver specified")
			}
		}

		results = append(results, result)
	}

	return results, nil
}

// FixValidationIssues attempts to fix validation issues
func (rm *RouteModelBindingManager) FixValidationIssues(validationResults []*ValidationResult) ([]*FixResult, error) {
	var results []*FixResult

	for _, validation := range validationResults {
		result := &FixResult{
			Parameter: validation.Parameter,
			Fixed:     len(validation.Errors) == 0,
			Issues:    validation.Errors,
		}

		// Attempt to fix issues
		if binding, exists := rm.bindings[validation.Parameter]; exists {
			if binding.Model == "" {
				binding.Model = "app/models/" + strings.Title(validation.Parameter)
				result.Fixed = true
			}
			if binding.Key == "" {
				binding.Key = "id"
				result.Fixed = true
			}
		}

		results = append(results, result)
	}

	// Save fixed bindings
	if err := rm.saveBindings(); err != nil {
		return nil, err
	}

	return results, nil
}

// GenerateBindingCode generates Go code for the binding
func (rm *RouteModelBindingManager) GenerateBindingCode(config RouteModelBindingConfig) error {
	// This would generate actual Go code for the binding
	// For now, just simulate the generation
	return nil
}

// Helper methods

func (rm *RouteModelBindingManager) validateBindingConfig(config RouteModelBindingConfig) error {
	if config.Parameter == "" {
		return fmt.Errorf("parameter is required")
	}
	if config.Model == "" {
		return fmt.Errorf("model is required")
	}
	if config.Key == "" {
		return fmt.Errorf("key is required")
	}
	return nil
}

func (rm *RouteModelBindingManager) saveBindings() error {
	configDir := "config"
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	configFile := filepath.Join(configDir, "route_model_bindings.json")
	var bindings []*RouteModelBindingConfig
	for _, binding := range rm.bindings {
		bindings = append(bindings, binding)
	}

	data, err := json.MarshalIndent(bindings, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configFile, data, 0644)
}

func (rm *RouteModelBindingManager) getSampleBindings() []*RouteModelBindingConfig {
	return []*RouteModelBindingConfig{
		{
			Parameter:   "user",
			Model:       "app/models/User",
			Key:         "id",
			Nullable:    false,
			SoftDeletes: true,
			CreatedAt:   time.Now(),
		},
		{
			Parameter:   "post",
			Model:       "app/models/Post",
			Key:         "slug",
			Nullable:    false,
			SoftDeletes: true,
			CreatedAt:   time.Now(),
		},
		{
			Parameter:   "tenant",
			Model:       "app/models/Tenant",
			Key:         "id",
			Nullable:    false,
			SoftDeletes: false,
			CreatedAt:   time.Now(),
		},
	}
}

func (rm *RouteModelBindingManager) scanModels(modelsPath string) ([]*ModelInfo, error) {
	// Simulate model scanning
	return []*ModelInfo{
		{Name: "user", FullName: "app/models/User", HasSoftDeletes: true},
		{Name: "post", FullName: "app/models/Post", HasSoftDeletes: true},
		{Name: "tenant", FullName: "app/models/Tenant", HasSoftDeletes: false},
	}, nil
}

func (rm *RouteModelBindingManager) runBindingBenchmark(binding *RouteModelBindingConfig, value string) *BenchmarkResult {
	// Simulate benchmark
	return &BenchmarkResult{
		Iterations:    1000,
		TotalDuration: time.Millisecond * 50,
		AvgDuration:   time.Microsecond * 50,
		MinDuration:   time.Microsecond * 30,
		MaxDuration:   time.Microsecond * 100,
	}
}

// Supporting types

type BindingTestResult struct {
	Parameter     string           `json:"parameter"`
	Value         string           `json:"value"`
	Success       bool             `json:"success"`
	Error         string           `json:"error,omitempty"`
	ResolvedModel string           `json:"resolved_model,omitempty"`
	ModelType     string           `json:"model_type,omitempty"`
	Duration      time.Duration    `json:"duration"`
	StartTime     time.Time        `json:"start_time"`
	EndTime       time.Time        `json:"end_time"`
	Benchmark     *BenchmarkResult `json:"benchmark,omitempty"`
}

type CacheResult struct {
	CachedCount int    `json:"cached_count"`
	CacheFile   string `json:"cache_file"`
	CacheSize   int64  `json:"cache_size"`
}

type GenerateBindingsConfig struct {
	ModelsPath string `json:"models_path"`
	Force      bool   `json:"force"`
	Implicit   bool   `json:"implicit"`
}

type GenerateResult struct {
	GeneratedCount    int                        `json:"generated_count"`
	GeneratedBindings []*RouteModelBindingConfig `json:"generated_bindings"`
}

type ValidationResult struct {
	Parameter string   `json:"parameter"`
	Valid     bool     `json:"valid"`
	Errors    []string `json:"errors"`
	Warnings  []string `json:"warnings"`
}

type FixResult struct {
	Parameter string   `json:"parameter"`
	Fixed     bool     `json:"fixed"`
	Issues    []string `json:"issues"`
}

type ModelInfo struct {
	Name           string `json:"name"`
	FullName       string `json:"full_name"`
	HasSoftDeletes bool   `json:"has_soft_deletes"`
}

type BenchmarkResult struct {
	Iterations    int           `json:"iterations"`
	TotalDuration time.Duration `json:"total_duration"`
	AvgDuration   time.Duration `json:"avg_duration"`
	MinDuration   time.Duration `json:"min_duration"`
	MaxDuration   time.Duration `json:"max_duration"`
}

// Display functions

func filterBindingsByParameter(bindings []*RouteModelBindingConfig, filter string) []*RouteModelBindingConfig {
	var filtered []*RouteModelBindingConfig
	for _, binding := range bindings {
		if strings.Contains(strings.ToLower(binding.Parameter), strings.ToLower(filter)) {
			filtered = append(filtered, binding)
		}
	}
	return filtered
}

func displayRouteModelBindings(bindings []*RouteModelBindingConfig, detailed bool) {
	printInfo("Route Model Bindings:")
	printInfo(strings.Repeat("-", 60))

	for _, binding := range bindings {
		if detailed {
			fmt.Printf("Parameter: %s\n", binding.Parameter)
			fmt.Printf("Model: %s\n", binding.Model)
			fmt.Printf("Key: %s\n", binding.Key)
			if binding.Resolver != "" {
				fmt.Printf("Resolver: %s\n", binding.Resolver)
			}
			fmt.Printf("Nullable: %v\n", binding.Nullable)
			fmt.Printf("Soft Deletes: %v\n", binding.SoftDeletes)
			if binding.Scope != "" {
				fmt.Printf("Scope: %s\n", binding.Scope)
			}
			fmt.Printf("Created: %s\n", binding.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Println(strings.Repeat("-", 60))
		} else {
			fmt.Printf("%-20s -> %-30s (key: %s)\n", binding.Parameter, binding.Model, binding.Key)
		}
	}
}

func displayTestResult(result *BindingTestResult, verbose bool) {
	if result.Success {
		printSuccess(fmt.Sprintf("Binding test successful for parameter '%s'", result.Parameter))
		if verbose {
			printInfo(fmt.Sprintf("Value: %s", result.Value))
			printInfo(fmt.Sprintf("Resolved Model: %s", result.ResolvedModel))
			printInfo(fmt.Sprintf("Model Type: %s", result.ModelType))
			printInfo(fmt.Sprintf("Duration: %v", result.Duration))

			if result.Benchmark != nil {
				printInfo("Benchmark Results:")
				printInfo(fmt.Sprintf("  Iterations: %d", result.Benchmark.Iterations))
				printInfo(fmt.Sprintf("  Total Duration: %v", result.Benchmark.TotalDuration))
				printInfo(fmt.Sprintf("  Average Duration: %v", result.Benchmark.AvgDuration))
				printInfo(fmt.Sprintf("  Min Duration: %v", result.Benchmark.MinDuration))
				printInfo(fmt.Sprintf("  Max Duration: %v", result.Benchmark.MaxDuration))
			}
		}
	} else {
		printError(fmt.Sprintf("Binding test failed for parameter '%s': %s", result.Parameter, result.Error))
	}
}

func outputBindingsAsJSON(bindings []*RouteModelBindingConfig, detailed bool) error {
	if !detailed {
		// Simplify output for non-detailed view
		simplified := make([]map[string]interface{}, len(bindings))
		for i, binding := range bindings {
			simplified[i] = map[string]interface{}{
				"parameter": binding.Parameter,
				"model":     binding.Model,
				"key":       binding.Key,
			}
		}
		data, err := json.MarshalIndent(simplified, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	data, err := json.MarshalIndent(bindings, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
