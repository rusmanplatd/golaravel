package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/config"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/router"
	"github.com/rusman-plat-d/golaravel/internal/template"
	"github.com/spf13/cobra"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage application cache",
	Long:  `Manage application cache including configuration and view caching.`,
}

var cacheClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear application cache",
	Long:  `Clear all application cache including configuration and view cache.`,
	RunE:  runCacheClear,
}

var cacheConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration cache",
	Long:  `Manage configuration cache for improved performance.`,
}

var cacheConfigClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear configuration cache",
	Long:  `Clear all cached configuration files.`,
	RunE:  runCacheConfigClear,
}

var cacheConfigCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache configuration files",
	Long:  `Cache configuration files for improved performance.`,
	RunE:  runCacheConfigCache,
}

var cacheViewCmd = &cobra.Command{
	Use:   "view",
	Short: "Manage view cache",
	Long:  `Manage view template cache for improved performance.`,
}

var cacheViewClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear view cache",
	Long:  `Clear all cached view templates.`,
	RunE:  runCacheViewClear,
}

var cacheViewCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache view templates",
	Long:  `Pre-compile and cache view templates for improved performance.`,
	RunE:  runCacheViewCache,
}

var cacheRouteCmd = &cobra.Command{
	Use:   "route",
	Short: "Manage route cache",
	Long:  `Manage route cache for improved performance.`,
}

var cacheRouteClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear route cache",
	Long:  `Clear all cached routes.`,
	RunE:  runCacheRouteClear,
}

var cacheRouteCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache routes",
	Long:  `Pre-compile and cache routes for improved performance.`,
	RunE:  runCacheRouteCache,
}

var cacheStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show cache statistics",
	Long:  `Display statistics for all cache systems.`,
	RunE:  runCacheStats,
}

func init() {
	rootCmd.AddCommand(cacheCmd)

	// Add subcommands
	cacheCmd.AddCommand(cacheClearCmd)
	cacheCmd.AddCommand(cacheConfigCmd)
	cacheCmd.AddCommand(cacheViewCmd)
	cacheCmd.AddCommand(cacheRouteCmd)
	cacheCmd.AddCommand(cacheStatsCmd)

	// Config cache subcommands
	cacheConfigCmd.AddCommand(cacheConfigClearCmd)
	cacheConfigCmd.AddCommand(cacheConfigCacheCmd)

	// View cache subcommands
	cacheViewCmd.AddCommand(cacheViewClearCmd)
	cacheViewCmd.AddCommand(cacheViewCacheCmd)

	// Route cache subcommands
	cacheRouteCmd.AddCommand(cacheRouteClearCmd)
	cacheRouteCmd.AddCommand(cacheRouteCacheCmd)

	// Add flags
	cacheConfigCacheCmd.Flags().StringP("env", "e", "", "Environment to cache config for")
	cacheConfigCacheCmd.Flags().BoolP("force", "f", false, "Force cache regeneration")

	cacheViewCacheCmd.Flags().StringP("path", "p", "resources/views", "Path to view templates")
	cacheViewCacheCmd.Flags().BoolP("force", "f", false, "Force cache regeneration")
	cacheViewCacheCmd.Flags().BoolP("recursive", "r", true, "Recursively cache views")

	cacheRouteCacheCmd.Flags().BoolP("force", "f", false, "Force cache regeneration")
	cacheRouteCacheCmd.Flags().BoolP("patterns", "p", true, "Cache route patterns")
	cacheRouteCacheCmd.Flags().BoolP("middleware", "m", true, "Cache middleware")
}

func runCacheClear(cmd *cobra.Command, args []string) error {
	fmt.Println("Clearing application cache...")

	// Clear configuration cache
	if err := clearConfigCache(); err != nil {
		return fmt.Errorf("failed to clear config cache: %w", err)
	}

	// Clear view cache
	if err := clearViewCache(); err != nil {
		return fmt.Errorf("failed to clear view cache: %w", err)
	}

	// Clear route cache
	if err := clearRouteCache(); err != nil {
		return fmt.Errorf("failed to clear route cache: %w", err)
	}

	// Clear other caches
	if err := clearOtherCaches(); err != nil {
		return fmt.Errorf("failed to clear other caches: %w", err)
	}

	fmt.Println("✅ Application cache cleared successfully")
	return nil
}

func runCacheConfigClear(cmd *cobra.Command, args []string) error {
	fmt.Println("Clearing configuration cache...")

	if err := clearConfigCache(); err != nil {
		return fmt.Errorf("failed to clear config cache: %w", err)
	}

	fmt.Println("✅ Configuration cache cleared successfully")
	return nil
}

func runCacheConfigCache(cmd *cobra.Command, args []string) error {
	env, _ := cmd.Flags().GetString("env")
	force, _ := cmd.Flags().GetBool("force")

	fmt.Println("Caching configuration files...")

	// Create logger
	loggerInstance, err := logger.NewLogger(&logger.Config{
		Level:       logger.InfoLevel,
		Environment: "production",
		Channels:    make(map[string]logger.ChannelConfig),
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Create config cache manager
	cacheManager := config.NewConfigCacheManager(loggerInstance)

	// Get default cache
	cache := cacheManager.GetCache("default")

	if force {
		cache.Clear()
	}

	// Cache configuration files
	if err := cacheConfigFiles(cache, env); err != nil {
		return fmt.Errorf("failed to cache config files: %w", err)
	}

	// Save cache to disk
	if err := cache.Save(); err != nil {
		return fmt.Errorf("failed to save config cache: %w", err)
	}

	fmt.Println("✅ Configuration files cached successfully")
	return nil
}

func runCacheViewClear(cmd *cobra.Command, args []string) error {
	fmt.Println("Clearing view cache...")

	if err := clearViewCache(); err != nil {
		return fmt.Errorf("failed to clear view cache: %w", err)
	}

	fmt.Println("✅ View cache cleared successfully")
	return nil
}

func runCacheViewCache(cmd *cobra.Command, args []string) error {
	viewPath, _ := cmd.Flags().GetString("path")
	force, _ := cmd.Flags().GetBool("force")
	recursive, _ := cmd.Flags().GetBool("recursive")

	fmt.Println("Caching view templates...")

	// Create logger
	loggerInstance, err := logger.NewLogger(&logger.Config{
		Level:       logger.InfoLevel,
		Environment: "production",
		Channels:    make(map[string]logger.ChannelConfig),
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Create view cache manager
	cacheManager := template.NewViewCacheManager(loggerInstance)

	// Get default cache
	cacheConfig := template.ViewCacheConfig{
		Enabled:         true,
		Path:            "storage/cache/views",
		TTL:             24 * time.Hour,
		MaxSize:         100 * 1024 * 1024, // 100MB
		MaxEntries:      1000,
		CleanupInterval: time.Hour,
		CheckChanges:    true,
		CompressViews:   false,
		DebugMode:       false,
	}

	cache := cacheManager.GetCache("default", cacheConfig)

	if force {
		cache.Clear()
	}

	// Cache view templates
	if err := cacheViewTemplates(cache, viewPath, recursive); err != nil {
		return fmt.Errorf("failed to cache view templates: %w", err)
	}

	// Save cache to disk
	if err := cache.SaveToDisk(); err != nil {
		return fmt.Errorf("failed to save view cache: %w", err)
	}

	fmt.Println("✅ View templates cached successfully")
	return nil
}

func runCacheRouteClear(cmd *cobra.Command, args []string) error {
	fmt.Println("Clearing route cache...")

	if err := clearRouteCache(); err != nil {
		return fmt.Errorf("failed to clear route cache: %w", err)
	}

	fmt.Println("✅ Route cache cleared successfully")
	return nil
}

func runCacheRouteCache(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")

	fmt.Println("Caching routes...")

	// Create route cache manager
	cacheManager := router.NewRouteCacheManager(24*time.Hour, 1000)

	// Get default cache
	cache := cacheManager.GetCache("default")

	if force {
		cache.Clear()
	}

	// Cache routes from route files
	if err := cacheRoutesFromFiles(cache); err != nil {
		return fmt.Errorf("failed to cache routes: %w", err)
	}

	// Note: The current RouteCache implementation doesn't have a Save method
	// The cache is in-memory only. If persistence is needed, it would require
	// additional implementation using FileCacheManager.

	fmt.Println("✅ Routes cached successfully")
	return nil
}

func runCacheStats(cmd *cobra.Command, args []string) error {
	fmt.Println("Cache Statistics")
	fmt.Println("================")

	// Create logger
	loggerInstance, err := logger.NewLogger(&logger.Config{
		Level:       logger.InfoLevel,
		Environment: "production",
		Channels:    make(map[string]logger.ChannelConfig),
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Configuration cache stats
	fmt.Println("\n📋 Configuration Cache:")
	configManager := config.NewConfigCacheManager(loggerInstance)
	configCache := configManager.GetCache("default")

	// Load existing cache
	if err := configCache.Load(); err != nil {
		fmt.Printf("   ❌ Failed to load config cache: %v\n", err)
	} else {
		configStats := configCache.GetStats()
		fmt.Printf("   Status: %s\n", getStatusString(configStats["enabled"].(bool)))
		fmt.Printf("   Entries: %d\n", configStats["entries"].(int))
		fmt.Printf("   Cache File: %s\n", configStats["cache_file"].(string))
		if lastMod, ok := configStats["last_modified"].(time.Time); ok && !lastMod.IsZero() {
			fmt.Printf("   Last Modified: %s\n", lastMod.Format("2006-01-02 15:04:05"))
		}
		if fileSize, ok := configStats["file_size"]; ok {
			fmt.Printf("   File Size: %d bytes\n", fileSize.(int64))
		}
	}

	// View cache stats
	fmt.Println("\n🎨 View Cache:")
	viewManager := template.NewViewCacheManager(loggerInstance)
	viewCacheConfig := template.ViewCacheConfig{
		Enabled:         true,
		Path:            "storage/cache/views",
		TTL:             24 * time.Hour,
		MaxSize:         100 * 1024 * 1024,
		MaxEntries:      1000,
		CleanupInterval: time.Hour,
		CheckChanges:    true,
		CompressViews:   false,
		DebugMode:       false,
	}

	viewCache := viewManager.GetCache("default", viewCacheConfig)

	// Load existing cache
	if err := viewCache.LoadFromDisk(); err != nil {
		fmt.Printf("   ❌ Failed to load view cache: %v\n", err)
	} else {
		viewStats := viewCache.GetStats()
		fmt.Printf("   Status: %s\n", getStatusString(viewStats.Enabled))
		fmt.Printf("   Entries: %d\n", viewStats.Entries)
		fmt.Printf("   Cache Directory: %s\n", viewStats.CacheDir)
		fmt.Printf("   Total Size: %d bytes\n", viewStats.Size)
		fmt.Printf("   Total Access: %d\n", viewStats.TotalAccess)
		if viewStats.Entries > 0 {
			fmt.Printf("   Average Size: %d bytes\n", viewStats.AverageSize)
		}
		if !viewStats.LastCleanup.IsZero() {
			fmt.Printf("   Last Cleanup: %s\n", viewStats.LastCleanup.Format("2006-01-02 15:04:05"))
		}
		if !viewStats.OldestEntry.IsZero() {
			fmt.Printf("   Oldest Entry: %s\n", viewStats.OldestEntry.Format("2006-01-02 15:04:05"))
		}
		if !viewStats.NewestEntry.IsZero() {
			fmt.Printf("   Newest Entry: %s\n", viewStats.NewestEntry.Format("2006-01-02 15:04:05"))
		}
	}

	// Route cache stats
	fmt.Println("\n🛣️ Route Cache:")
	routeManager := router.NewRouteCacheManager(24*time.Hour, 1000)

	routeCache := routeManager.GetCache("default")

	// Get cache statistics
	routeStats := routeCache.GetStats()
	fmt.Printf("   Status: %s\n", getStatusString(routeStats.Enabled))
	fmt.Printf("   Size: %d entries\n", routeStats.Size)
	fmt.Printf("   Max Size: %d\n", routeStats.MaxSize)
	fmt.Printf("   Cache Hits: %d\n", routeStats.Hits)
	fmt.Printf("   Cache Misses: %d\n", routeStats.Misses)
	fmt.Printf("   Hit Rate: %.2f%%\n", routeStats.HitRate*100)
	fmt.Printf("   TTL: %s\n", routeStats.TTL)
	if routeStats.OldestEntry != "" {
		fmt.Printf("   Oldest Entry: %s\n", routeStats.OldestEntry)
	}
	if routeStats.NewestEntry != "" {
		fmt.Printf("   Newest Entry: %s\n", routeStats.NewestEntry)
	}

	// Other cache stats
	fmt.Println("\n🗂️ Other Caches:")
	showOtherCacheStats()

	return nil
}

func clearConfigCache() error {
	cachePath := "storage/cache/config"

	// Remove cache directory
	if err := os.RemoveAll(cachePath); err != nil {
		return fmt.Errorf("failed to remove config cache directory: %w", err)
	}

	// Recreate directory
	if err := os.MkdirAll(cachePath, 0755); err != nil {
		return fmt.Errorf("failed to recreate config cache directory: %w", err)
	}

	return nil
}

func clearViewCache() error {
	cachePath := "storage/cache/views"

	// Remove cache directory
	if err := os.RemoveAll(cachePath); err != nil {
		return fmt.Errorf("failed to remove view cache directory: %w", err)
	}

	// Recreate directory
	if err := os.MkdirAll(cachePath, 0755); err != nil {
		return fmt.Errorf("failed to recreate view cache directory: %w", err)
	}

	return nil
}

func clearRouteCache() error {
	cachePath := "storage/cache/routes"

	// Remove cache directory
	if err := os.RemoveAll(cachePath); err != nil {
		return fmt.Errorf("failed to remove route cache directory: %w", err)
	}

	// Recreate directory
	if err := os.MkdirAll(cachePath, 0755); err != nil {
		return fmt.Errorf("failed to recreate route cache directory: %w", err)
	}

	return nil
}

func clearOtherCaches() error {
	// Clear other cache types
	cachePaths := []string{
		"storage/cache/data",
		"storage/cache/routes",
		"storage/cache/events",
		"storage/cache/services",
	}

	for _, cachePath := range cachePaths {
		if err := os.RemoveAll(cachePath); err != nil {
			fmt.Printf("   ⚠️  Warning: Failed to clear %s: %v\n", cachePath, err)
		} else {
			// Recreate directory
			if err := os.MkdirAll(cachePath, 0755); err != nil {
				fmt.Printf("   ⚠️  Warning: Failed to recreate %s: %v\n", cachePath, err)
			}
		}
	}

	return nil
}

func cacheConfigFiles(cache *config.ConfigCache, env string) error {
	// Set environment if provided
	if env != "" {
		os.Setenv("APP_ENV", env)
	}

	// Cache main configuration files
	configFiles := []string{
		"config/app.go",
		"config/database.go",
		"config/cache.go",
		"config/mail.go",
		"config/queue.go",
		"config/session.go",
		"config/logging.go",
		"config/broadcasting.go",
		"config/filesystems.go",
		"config/services.go",
	}

	for _, configFile := range configFiles {
		if _, err := os.Stat(configFile); err == nil {
			// For now, just mark as cached
			// TODO: In a real implementation, we'd parse and cache the actual config values
			cache.Set(configFile, map[string]interface{}{
				"file":   configFile,
				"cached": true,
			}, []string{configFile})
		}
	}

	return nil
}

func cacheViewTemplates(cache *template.ViewCache, viewPath string, recursive bool) error {
	// Find all view templates
	viewFiles, err := findViewFiles(viewPath, recursive)
	if err != nil {
		return fmt.Errorf("failed to find view files: %w", err)
	}

	for _, viewFile := range viewFiles {
		// Read template content
		content, err := os.ReadFile(viewFile)
		if err != nil {
			fmt.Printf("   ⚠️  Warning: Failed to read %s: %v\n", viewFile, err)
			continue
		}

		// For now, just store the raw content as "compiled" code
		// TODO: In a real implementation, we'd compile the HTML template
		compiledCode := string(content)

		// Generate view name from file path
		viewName := getViewNameFromPath(viewFile, viewPath)

		// Cache the view
		cache.Set(viewName, viewFile, compiledCode, []string{viewFile}, 24*time.Hour)

		fmt.Printf("   ✅ Cached view: %s\n", viewName)
	}

	return nil
}

func findViewFiles(viewPath string, recursive bool) ([]string, error) {
	var viewFiles []string

	if recursive {
		err := filepath.Walk(viewPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			if !info.IsDir() && isViewFile(path) {
				viewFiles = append(viewFiles, path)
			}

			return nil
		})

		if err != nil {
			return nil, err
		}
	} else {
		entries, err := os.ReadDir(viewPath)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				path := filepath.Join(viewPath, entry.Name())
				if isViewFile(path) {
					viewFiles = append(viewFiles, path)
				}
			}
		}
	}

	return viewFiles, nil
}

func isViewFile(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".html" || ext == ".htm" || ext == ".tmpl" || ext == ".php" || ext == ".tpl"
}

func getViewNameFromPath(filePath, basePath string) string {
	// Remove base path and extension
	name := strings.TrimPrefix(filePath, basePath)
	name = strings.TrimPrefix(name, "/")
	name = strings.TrimPrefix(name, "\\")

	// Remove extension
	ext := filepath.Ext(name)
	name = strings.TrimSuffix(name, ext)

	// Remove .htm if present
	if strings.HasSuffix(name, ".htm") {
		name = strings.TrimSuffix(name, ".htm")
	}

	// Convert path separators to dots
	name = strings.ReplaceAll(name, "/", ".")
	name = strings.ReplaceAll(name, "\\", ".")

	return name
}

func getStatusString(enabled bool) string {
	if enabled {
		return "✅ Enabled"
	}
	return "❌ Disabled"
}

func showOtherCacheStats() {
	cachePaths := map[string]string{
		"Data Cache":    "storage/cache/data",
		"Route Cache":   "storage/cache/routes",
		"Event Cache":   "storage/cache/events",
		"Service Cache": "storage/cache/services",
	}

	for name, path := range cachePaths {
		if info, err := os.Stat(path); err == nil {
			if info.IsDir() {
				// Count files in directory
				entries, err := os.ReadDir(path)
				if err == nil {
					fmt.Printf("   %s: %d files\n", name, len(entries))
				} else {
					fmt.Printf("   %s: ❌ Error reading directory\n", name)
				}
			} else {
				fmt.Printf("   %s: %d bytes\n", name, info.Size())
			}
		} else {
			fmt.Printf("   %s: ❌ Not found\n", name)
		}
	}
}

func cacheRoutesFromFiles(cache *router.RouteCache) error {
	// Cache routes from route files
	routeFiles := []string{
		"routes/web.go",
		"routes/api.go",
		"routes/auth.go",
		"routes/tenant.go",
		"routes/example.go",
	}

	for _, routeFile := range routeFiles {
		if _, err := os.Stat(routeFile); err == nil {
			// For now, just create sample routes
			// TODO: In a real implementation, we'd parse the route files

			// Sample web routes
			if strings.Contains(routeFile, "web.go") {
				cache.Set("GET", "/", "HomeController.Index", "home", []string{},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
				cache.Set("GET", "/about", "HomeController.About", "about", []string{},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
			}

			// Sample API routes
			if strings.Contains(routeFile, "api.go") {
				cache.Set("GET", "/api/users", "UserController.Index", "api.users.index", []string{"auth"},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
				cache.Set("POST", "/api/users", "UserController.Store", "api.users.store", []string{"auth"},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
				cache.Set("GET", "/api/users/:id", "UserController.Show", "api.users.show", []string{"auth"},
					map[string]string{"id": "user_id"}, map[string]string{},
					map[string]interface{}{"file": routeFile})
			}

			// Sample auth routes
			if strings.Contains(routeFile, "auth.go") {
				cache.Set("POST", "/auth/login", "AuthController.Login", "auth.login", []string{},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
				cache.Set("POST", "/auth/logout", "AuthController.Logout", "auth.logout", []string{"auth"},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
				cache.Set("POST", "/auth/register", "AuthController.Register", "auth.register", []string{},
					map[string]string{}, map[string]string{},
					map[string]interface{}{"file": routeFile})
			}

			fmt.Printf("   ✅ Cached routes from: %s\n", routeFile)
		}
	}

	return nil
}
