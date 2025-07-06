package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var routeCmd = &cobra.Command{
	Use:   "route",
	Short: "Route related commands",
	Long:  `Commands for managing and inspecting routes.`,
}

var routeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all routes",
	Long:  `List all registered routes in the application.`,
	RunE:  runRouteList,
}

var routeCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache routes for better performance",
	Long:  `Cache routes to improve application performance.`,
	RunE:  runRouteCache,
}

var routeClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear route cache",
	Long:  `Clear the route cache.`,
	RunE:  runRouteClear,
}

func init() {
	routeCmd.AddCommand(routeListCmd)
	routeCmd.AddCommand(routeCacheCmd)
	routeCmd.AddCommand(routeClearCmd)

	routeListCmd.Flags().StringP("method", "m", "", "Filter by HTTP method")
	routeListCmd.Flags().StringP("path", "p", "", "Filter by path pattern")
	routeListCmd.Flags().BoolP("compact", "c", false, "Show compact output")
}

func runRouteList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	method, _ := cmd.Flags().GetString("method")
	path, _ := cmd.Flags().GetString("path")
	compact, _ := cmd.Flags().GetBool("compact")

	if verbose {
		printInfo("Loading application routes...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Register routes
	app.RegisterRoutes(registerRoutes)

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Get routes
	router := app.GetRouter()
	routes := router.GetRoutes()

	if len(routes) == 0 {
		printInfo("No routes registered")
		return nil
	}

	// Filter routes
	filteredRoutes := filterRoutes(routes, method, path)

	if len(filteredRoutes) == 0 {
		printInfo("No routes match the specified filters")
		return nil
	}

	// Display routes
	displayRoutes(filteredRoutes, compact)

	return nil
}

func runRouteCache(cmd *cobra.Command, args []string) error {
	printInfo("Route caching not yet implemented")
	printInfo("This would cache routes for better performance")
	return nil
}

func runRouteClear(cmd *cobra.Command, args []string) error {
	printInfo("Route cache clearing not yet implemented")
	printInfo("This would clear the route cache")
	return nil
}

func filterRoutes(routes []map[string]interface{}, method, path string) []map[string]interface{} {
	if method == "" && path == "" {
		return routes
	}

	var filtered []map[string]interface{}
	for _, route := range routes {
		// Filter by method
		if method != "" {
			if routeMethod, ok := route["method"].(string); ok {
				if !strings.EqualFold(routeMethod, method) {
					continue
				}
			}
		}

		// Filter by path
		if path != "" {
			if routePath, ok := route["path"].(string); ok {
				if !strings.Contains(routePath, path) {
					continue
				}
			}
		}

		filtered = append(filtered, route)
	}

	return filtered
}

func displayRoutes(routes []map[string]interface{}, compact bool) {
	if compact {
		displayCompactRoutes(routes)
	} else {
		displayDetailedRoutes(routes)
	}
}

func displayCompactRoutes(routes []map[string]interface{}) {
	fmt.Printf("%-8s %-30s %s\n", "METHOD", "PATH", "HANDLER")
	fmt.Println(strings.Repeat("-", 70))

	for _, route := range routes {
		method := getStringValue(route, "method", "GET")
		path := getStringValue(route, "path", "/")
		handler := getStringValue(route, "handler", "unknown")

		fmt.Printf("%-8s %-30s %s\n", method, path, handler)
	}
}

func displayDetailedRoutes(routes []map[string]interface{}) {
	for i, route := range routes {
		if i > 0 {
			fmt.Println()
		}

		fmt.Printf("Route #%d:\n", i+1)
		fmt.Printf("  Method:     %s\n", getStringValue(route, "method", "GET"))
		fmt.Printf("  Path:       %s\n", getStringValue(route, "path", "/"))
		fmt.Printf("  Handler:    %s\n", getStringValue(route, "handler", "unknown"))

		if middleware, ok := route["middleware"]; ok {
			fmt.Printf("  Middleware: %v\n", middleware)
		}

		if params, ok := route["params"]; ok {
			fmt.Printf("  Params:     %v\n", params)
		}
	}
}

func getStringValue(route map[string]interface{}, key, defaultValue string) string {
	if value, ok := route[key].(string); ok {
		return value
	}
	return defaultValue
}
