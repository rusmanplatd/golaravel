package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// vendorCmd represents the vendor command group
var vendorCmd = &cobra.Command{
	Use:   "vendor",
	Short: "Vendor package management commands",
	Long:  `Manage vendor packages including publishing assets and configurations.`,
}

// vendorPublishCmd publishes package assets and configurations
var vendorPublishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish package assets and configurations",
	Long:  `Publish package assets, configurations, and other files to the application directories.`,
	RunE:  runVendorPublish,
}

func init() {
	// Add vendor commands
	vendorCmd.AddCommand(vendorPublishCmd)

	// Add flags for vendor:publish
	vendorPublishCmd.Flags().StringP("provider", "p", "", "Specific service provider to publish from")
	vendorPublishCmd.Flags().StringP("tag", "t", "", "Specific tag to publish")
	vendorPublishCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")
	vendorPublishCmd.Flags().BoolP("all", "a", false, "Publish all available packages")
	vendorPublishCmd.Flags().StringSliceP("only", "o", []string{}, "Publish only specific files (comma-separated)")
	vendorPublishCmd.Flags().StringSliceP("except", "e", []string{}, "Skip specific files (comma-separated)")
	vendorPublishCmd.Flags().BoolP("dry-run", "d", false, "Show what would be published without actually publishing")
	vendorPublishCmd.Flags().BoolP("existing", "", false, "Publish and overwrite only the files that have already been published")
}

func runVendorPublish(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	provider, _ := cmd.Flags().GetString("provider")
	tag, _ := cmd.Flags().GetString("tag")
	force, _ := cmd.Flags().GetBool("force")
	all, _ := cmd.Flags().GetBool("all")
	only, _ := cmd.Flags().GetStringSlice("only")
	except, _ := cmd.Flags().GetStringSlice("except")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	existing, _ := cmd.Flags().GetBool("existing")

	if verbose {
		printInfo("Publishing vendor assets...")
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

	// Get publishable packages
	packages := getPublishablePackages()

	// Filter packages based on flags
	filteredPackages := filterPackages(packages, provider, tag, all)

	if len(filteredPackages) == 0 {
		if provider != "" || tag != "" {
			printInfo("No packages found matching the specified criteria")
		} else {
			printInfo("No publishable packages found")
		}
		return nil
	}

	// Show available packages if no specific selection
	if !all && provider == "" && tag == "" {
		return showAvailablePackages(filteredPackages)
	}

	// Process publishing
	totalFiles := 0
	publishedFiles := 0
	skippedFiles := 0
	errorFiles := 0

	for _, pkg := range filteredPackages {
		if verbose {
			printInfo(fmt.Sprintf("Publishing package: %s", pkg.Name))
		}

		for _, asset := range pkg.Assets {
			totalFiles++

			// Check filters
			if shouldSkipAsset(asset, only, except) {
				if verbose {
					printInfo(fmt.Sprintf("Skipping: %s (filtered)", asset.Source))
				}
				skippedFiles++
				continue
			}

			// Check if file exists and handle accordingly
			if shouldSkipExisting(asset, existing, force) {
				if verbose {
					printInfo(fmt.Sprintf("Skipping: %s (already exists)", asset.Destination))
				}
				skippedFiles++
				continue
			}

			if dryRun {
				printInfo(fmt.Sprintf("Would publish: %s -> %s", asset.Source, asset.Destination))
				continue
			}

			// Publish the asset
			if err := publishAsset(asset, force, verbose); err != nil {
				printError(fmt.Sprintf("Failed to publish %s: %v", asset.Source, err))
				errorFiles++
			} else {
				if verbose {
					printSuccess(fmt.Sprintf("Published: %s -> %s", asset.Source, asset.Destination))
				}
				publishedFiles++
			}
		}
	}

	// Summary
	if dryRun {
		printInfo(fmt.Sprintf("Dry run completed. Would publish %d files from %d packages", totalFiles-skippedFiles, len(filteredPackages)))
	} else {
		printSuccess(fmt.Sprintf("Publishing completed. Published: %d, Skipped: %d, Errors: %d", publishedFiles, skippedFiles, errorFiles))
	}

	return nil
}

// PublishablePackage represents a package that can be published
type PublishablePackage struct {
	Name        string             `json:"name"`
	Provider    string             `json:"provider"`
	Description string             `json:"description"`
	Tags        []string           `json:"tags"`
	Assets      []PublishableAsset `json:"assets"`
}

// PublishableAsset represents an asset that can be published
type PublishableAsset struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Type        string `json:"type"` // config, view, asset, migration, etc.
	Required    bool   `json:"required"`
}

// Helper functions
func getPublishablePackages() []PublishablePackage {
	// In a real implementation, this would scan vendor packages for publishable assets
	// For now, return some example packages
	return []PublishablePackage{
		{
			Name:        "GoLaravel Framework",
			Provider:    "framework",
			Description: "Core framework assets and configurations",
			Tags:        []string{"config", "views", "assets"},
			Assets: []PublishableAsset{
				{
					Source:      "internal/config/app.example.go",
					Destination: "config/app.go",
					Type:        "config",
					Required:    true,
				},
				{
					Source:      "internal/config/database.example.go",
					Destination: "config/database.go",
					Type:        "config",
					Required:    true,
				},
				{
					Source:      "resources/views/errors/404.blade.php",
					Destination: "resources/views/errors/404.blade.php",
					Type:        "view",
					Required:    false,
				},
			},
		},
		{
			Name:        "Authentication Package",
			Provider:    "auth",
			Description: "Authentication views and assets",
			Tags:        []string{"auth", "views", "assets"},
			Assets: []PublishableAsset{
				{
					Source:      "vendor/auth/views/login.blade.php",
					Destination: "resources/views/auth/login.blade.php",
					Type:        "view",
					Required:    false,
				},
				{
					Source:      "vendor/auth/views/register.blade.php",
					Destination: "resources/views/auth/register.blade.php",
					Type:        "view",
					Required:    false,
				},
				{
					Source:      "vendor/auth/config/auth.go",
					Destination: "config/auth.go",
					Type:        "config",
					Required:    true,
				},
			},
		},
		{
			Name:        "Admin Dashboard",
			Provider:    "admin",
			Description: "Admin dashboard assets and views",
			Tags:        []string{"admin", "dashboard", "assets"},
			Assets: []PublishableAsset{
				{
					Source:      "vendor/admin/assets/css/admin.css",
					Destination: "public/css/admin.css",
					Type:        "asset",
					Required:    false,
				},
				{
					Source:      "vendor/admin/assets/js/admin.js",
					Destination: "public/js/admin.js",
					Type:        "asset",
					Required:    false,
				},
				{
					Source:      "vendor/admin/views/dashboard.blade.php",
					Destination: "resources/views/admin/dashboard.blade.php",
					Type:        "view",
					Required:    false,
				},
			},
		},
	}
}

func filterPackages(packages []PublishablePackage, provider, tag string, all bool) []PublishablePackage {
	if all {
		return packages
	}

	var filtered []PublishablePackage

	for _, pkg := range packages {
		// Filter by provider
		if provider != "" && pkg.Provider != provider {
			continue
		}

		// Filter by tag
		if tag != "" {
			hasTag := false
			for _, t := range pkg.Tags {
				if t == tag {
					hasTag = true
					break
				}
			}
			if !hasTag {
				continue
			}
		}

		filtered = append(filtered, pkg)
	}

	return filtered
}

func showAvailablePackages(packages []PublishablePackage) error {
	printInfo("Available packages to publish:")
	printInfo(strings.Repeat("-", 60))

	for _, pkg := range packages {
		fmt.Printf("Provider: %s\n", pkg.Provider)
		fmt.Printf("Name: %s\n", pkg.Name)
		fmt.Printf("Description: %s\n", pkg.Description)
		fmt.Printf("Tags: %s\n", strings.Join(pkg.Tags, ", "))
		fmt.Printf("Assets: %d files\n", len(pkg.Assets))
		fmt.Println(strings.Repeat("-", 60))
	}

	printInfo("Usage examples:")
	printInfo("  vendor:publish --provider=auth")
	printInfo("  vendor:publish --tag=config")
	printInfo("  vendor:publish --all")
	printInfo("  vendor:publish --provider=admin --force")

	return nil
}

func shouldSkipAsset(asset PublishableAsset, only, except []string) bool {
	// Check 'only' filter
	if len(only) > 0 {
		found := false
		for _, pattern := range only {
			if strings.Contains(asset.Source, pattern) || strings.Contains(asset.Destination, pattern) {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}

	// Check 'except' filter
	for _, pattern := range except {
		if strings.Contains(asset.Source, pattern) || strings.Contains(asset.Destination, pattern) {
			return true
		}
	}

	return false
}

func shouldSkipExisting(asset PublishableAsset, existing, force bool) bool {
	// Check if destination file exists
	if _, err := os.Stat(asset.Destination); os.IsNotExist(err) {
		// File doesn't exist
		if existing {
			return true // Skip if we're only publishing existing files
		}
		return false
	}

	// File exists
	if existing {
		return false // Don't skip if we're publishing existing files
	}

	if force {
		return false // Don't skip if force is enabled
	}

	return true // Skip existing files by default
}

func publishAsset(asset PublishableAsset, force bool, verbose bool) error {
	// Create destination directory
	destDir := filepath.Dir(asset.Destination)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", destDir, err)
	}

	// Check if source exists
	if _, err := os.Stat(asset.Source); os.IsNotExist(err) {
		// Create a placeholder file for demo purposes
		return createPlaceholderFile(asset, verbose)
	}

	// Copy file
	return copyFile(asset.Source, asset.Destination, force)
}

func createPlaceholderFile(asset PublishableAsset, verbose bool) error {
	content := generatePlaceholderContent(asset)

	if verbose {
		printInfo(fmt.Sprintf("Creating placeholder file: %s", asset.Destination))
	}

	return os.WriteFile(asset.Destination, []byte(content), 0644)
}

func generatePlaceholderContent(asset PublishableAsset) string {
	switch asset.Type {
	case "config":
		return fmt.Sprintf(`// %s configuration
// This is a placeholder configuration file
// Published from: %s

package config

// Add your configuration here
`, filepath.Base(asset.Destination), asset.Source)

	case "view":
		return fmt.Sprintf(`{{/* %s view template */}}
{{/* This is a placeholder view template */}}
{{/* Published from: %s */}}

<div>
    <h1>Placeholder Template</h1>
    <p>This template was published from %s</p>
</div>
`, filepath.Base(asset.Destination), asset.Source, asset.Source)

	case "asset":
		if strings.HasSuffix(asset.Destination, ".css") {
			return fmt.Sprintf(`/* %s stylesheet */
/* This is a placeholder CSS file */
/* Published from: %s */

body {
    /* Add your styles here */
}
`, filepath.Base(asset.Destination), asset.Source)
		} else if strings.HasSuffix(asset.Destination, ".js") {
			return fmt.Sprintf(`// %s script
// This is a placeholder JavaScript file
// Published from: %s

console.log('Placeholder script loaded from %s');
`, filepath.Base(asset.Destination), asset.Source, asset.Source)
		}
		fallthrough

	default:
		return fmt.Sprintf(`# %s
# This is a placeholder file
# Published from: %s

# Add your content here
`, filepath.Base(asset.Destination), asset.Source)
	}
}

func copyFile(src, dst string, force bool) error {
	// Check if destination exists and force is not enabled
	if _, err := os.Stat(dst); err == nil && !force {
		return fmt.Errorf("destination file exists (use --force to overwrite)")
	}

	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	// Create destination file
	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	// Copy content
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	return nil
}
