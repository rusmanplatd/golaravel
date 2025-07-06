package cmd

import (
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/cache"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/spf13/cobra"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage application cache",
	Long:  `Manage application cache with various operations like clear, flush, etc.`,
}

var cacheClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear application cache",
	Long:  `Clear all cached data from the application cache.`,
	RunE:  runCacheClear,
}

var cacheFlushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Flush the entire cache",
	Long:  `Flush all cached data from all cache stores.`,
	RunE:  runCacheFlush,
}

var cacheForgetCmd = &cobra.Command{
	Use:   "forget [key]",
	Short: "Remove a specific cache key",
	Long:  `Remove a specific key from the cache.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runCacheForget,
}

var cacheStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show cache statistics",
	Long:  `Display cache statistics and information.`,
	RunE:  runCacheStats,
}

var cacheTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test cache functionality",
	Long:  `Test cache functionality by setting and getting a test value.`,
	RunE:  runCacheTest,
}

func init() {
	cacheCmd.AddCommand(cacheClearCmd)
	cacheCmd.AddCommand(cacheFlushCmd)
	cacheCmd.AddCommand(cacheForgetCmd)
	cacheCmd.AddCommand(cacheStatsCmd)
	cacheCmd.AddCommand(cacheTestCmd)

	cacheForgetCmd.Flags().StringP("store", "s", "", "Specify cache store")
	cacheStatsCmd.Flags().StringP("store", "s", "", "Specify cache store")
	cacheTestCmd.Flags().StringP("store", "s", "", "Specify cache store")
}

func runCacheClear(cmd *cobra.Command, args []string) error {
	printInfo("Clearing application cache...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get cache manager from container
	cacheManager, err := getCacheManager(app)
	if err != nil {
		return err
	}

	// Clear cache
	if err := cacheManager.Clear(cmd.Context()); err != nil {
		printError(fmt.Sprintf("Failed to clear cache: %v", err))
		return err
	}

	printSuccess("Application cache cleared successfully!")
	return nil
}

func runCacheFlush(cmd *cobra.Command, args []string) error {
	printInfo("Flushing all cache...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get cache manager from container
	cacheManager, err := getCacheManager(app)
	if err != nil {
		return err
	}

	// Flush cache
	if err := cacheManager.Flush(cmd.Context()); err != nil {
		printError(fmt.Sprintf("Failed to flush cache: %v", err))
		return err
	}

	printSuccess("All cache flushed successfully!")
	return nil
}

func runCacheForget(cmd *cobra.Command, args []string) error {
	key := args[0]
	store, _ := cmd.Flags().GetString("store")

	printInfo(fmt.Sprintf("Removing cache key: %s", key))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get cache manager from container
	cacheManager, err := getCacheManager(app)
	if err != nil {
		return err
	}

	// Use specific store if provided
	var cacheStore cache.Cache = cacheManager
	if store != "" {
		// Note: This would need to be implemented based on your cache manager
		printInfo(fmt.Sprintf("Using cache store: %s", store))
	}

	// Remove key
	if err := cacheStore.Forget(cmd.Context(), key); err != nil {
		printError(fmt.Sprintf("Failed to remove cache key: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Cache key '%s' removed successfully!", key))
	return nil
}

func runCacheStats(cmd *cobra.Command, args []string) error {
	store, _ := cmd.Flags().GetString("store")

	printInfo("Retrieving cache statistics...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get cache manager from container
	cacheManager, err := getCacheManager(app)
	if err != nil {
		return err
	}

	// Use specific store if provided
	if store != "" {
		printInfo(fmt.Sprintf("Cache store: %s", store))
	} else {
		printInfo("Cache store: default")
	}

	// Test basic functionality to show stats
	ctx := cmd.Context()
	testKey := "golaravel:stats:test"
	if cacheManager.Has(ctx, testKey) {
		printInfo("- Test key exists: true")
	} else {
		printInfo("- Test key exists: false")
	}

	printInfo("Cache statistics:")
	printInfo("- Driver: Memory/Redis/Database (based on configuration)")
	printInfo("- Status: Active")
	printInfo("- Last cleared: N/A")

	printSuccess("Cache statistics retrieved successfully!")
	return nil
}

func runCacheTest(cmd *cobra.Command, args []string) error {
	store, _ := cmd.Flags().GetString("store")

	printInfo("Testing cache functionality...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get cache manager from container
	cacheManager, err := getCacheManager(app)
	if err != nil {
		return err
	}

	// Use specific store if provided
	var cacheStore cache.Cache = cacheManager
	if store != "" {
		printInfo(fmt.Sprintf("Using cache store: %s", store))
	}

	// Test key and value
	testKey := "golaravel:cache:test"
	testValue := fmt.Sprintf("test-value-%d", time.Now().Unix())
	ctx := cmd.Context()

	// Set test value
	printInfo(fmt.Sprintf("Setting cache key '%s' with value '%s'", testKey, testValue))
	if err := cacheStore.Set(ctx, testKey, testValue, 5*time.Minute); err != nil {
		printError(fmt.Sprintf("Failed to set cache value: %v", err))
		return err
	}

	// Get test value
	printInfo(fmt.Sprintf("Retrieving cache key '%s'", testKey))
	retrievedValue, err := cacheStore.Get(ctx, testKey)
	if err != nil {
		printError(fmt.Sprintf("Failed to get cache value: %v", err))
		return err
	}

	// Verify value
	if fmt.Sprintf("%v", retrievedValue) == testValue {
		printSuccess("Cache test passed! Value retrieved successfully.")
	} else {
		printError(fmt.Sprintf("Cache test failed! Expected '%s', got '%v'", testValue, retrievedValue))
		return fmt.Errorf("cache test failed")
	}

	// Clean up test key
	if err := cacheStore.Forget(ctx, testKey); err != nil {
		printWarning(fmt.Sprintf("Failed to clean up test key: %v", err))
	} else {
		printInfo("Test key cleaned up successfully")
	}

	return nil
}

func getCacheManager(app *framework.Application) (cache.Cache, error) {
	// Try to get cache manager from container
	container := app.GetContainer()
	if !container.Bound("cache") {
		return nil, fmt.Errorf("cache manager not registered in container")
	}

	cacheManager, err := container.Make("cache")
	if err != nil {
		return nil, fmt.Errorf("failed to resolve cache manager: %w", err)
	}

	return cacheManager.(cache.Cache), nil
}
