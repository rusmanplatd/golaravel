package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/app/providers"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Template management commands",
	Long:  `Manage HTML templates including cache operations and compilation.`,
}

var viewClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear the template cache",
	Long:  `Clear all compiled template cache to force recompilation.`,
	RunE:  runViewClear,
}

var viewCompileCmd = &cobra.Command{
	Use:   "compile",
	Short: "Compile all templates",
	Long:  `Precompile all HTML templates for better performance.`,
	RunE:  runViewCompile,
}

var viewListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available templates",
	Long:  `List all HTML templates found in the views directory.`,
	RunE:  runViewList,
}

var viewCheckCmd = &cobra.Command{
	Use:   "check [template]",
	Short: "Check template syntax",
	Long:  `Check the syntax of a specific template or all templates.`,
	RunE:  runViewCheck,
}

func init() {
	// Add subcommands
	viewCmd.AddCommand(viewClearCmd)
	viewCmd.AddCommand(viewCompileCmd)
	viewCmd.AddCommand(viewListCmd)
	viewCmd.AddCommand(viewCheckCmd)

	// Add flags
	viewListCmd.Flags().BoolP("details", "d", false, "Show detailed information")
	viewCheckCmd.Flags().BoolP("all", "a", false, "Check all templates")
}

func runViewClear(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Clearing template cache...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Register template service provider
	app.RegisterProvider(providers.NewTemplateServiceProvider())

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Get template engine
	engine := template.GetGlobalBladeEngine()
	if engine == nil {
		printError("Template engine not initialized")
		return fmt.Errorf("template engine not initialized")
	}

	// Clear cache
	engine.ClearCache()

	printSuccess("Template cache cleared successfully")
	return nil
}

func runViewCompile(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Compiling templates...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Register template service provider
	app.RegisterProvider(providers.NewTemplateServiceProvider())

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Get template engine
	engine := template.GetGlobalBladeEngine()
	if engine == nil {
		printError("Template engine not initialized")
		return fmt.Errorf("template engine not initialized")
	}

	// Load templates (this compiles them)
	viewsPath := filepath.Join("resources", "views")
	if err := engine.LoadTemplates(viewsPath); err != nil {
		printError(fmt.Sprintf("Failed to compile templates: %v", err))
		return err
	}

	printSuccess("Templates compiled successfully")
	return nil
}

func runViewList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	details, _ := cmd.Flags().GetBool("details")

	if verbose {
		printInfo("Listing templates...")
	}

	// Find template files
	viewsPath := filepath.Join("resources", "views")
	templates := []string{}

	err := filepath.Walk(viewsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Process .blade.php, .blade.html, .blade, and .html files (same as BladeEngine)
		if !strings.HasSuffix(path, ".blade.php") &&
			!strings.HasSuffix(path, ".blade.html") &&
			!strings.HasSuffix(path, ".blade") &&
			!strings.HasSuffix(path, ".html") {
			return nil
		}

		// Get template name (relative to views directory)
		relPath, err := filepath.Rel(viewsPath, path)
		if err != nil {
			return err
		}

		// Remove file extension for template name
		name := strings.TrimSuffix(relPath, filepath.Ext(relPath))
		// Remove .blade extension if present (same as BladeEngine)
		if strings.HasSuffix(name, ".blade") {
			name = strings.TrimSuffix(name, ".blade")
		}

		// Convert path separators to dots for template names
		name = strings.ReplaceAll(name, string(filepath.Separator), ".")

		templates = append(templates, name)

		return nil
	})

	if err != nil {
		printError(fmt.Sprintf("Failed to scan templates: %v", err))
		return err
	}

	if len(templates) == 0 {
		printWarning("No templates found")
		return nil
	}

	fmt.Printf("Found %d template(s):\n\n", len(templates))

	for _, tmpl := range templates {
		if details {
			// Get file info - try different extensions
			templatePath := filepath.Join(viewsPath, strings.ReplaceAll(tmpl, ".", string(filepath.Separator))+".blade.html")
			if _, err := os.Stat(templatePath); os.IsNotExist(err) {
				templatePath = filepath.Join(viewsPath, strings.ReplaceAll(tmpl, ".", string(filepath.Separator))+".blade.php")
			}
			if _, err := os.Stat(templatePath); os.IsNotExist(err) {
				templatePath = filepath.Join(viewsPath, strings.ReplaceAll(tmpl, ".", string(filepath.Separator))+".blade")
			}
			if _, err := os.Stat(templatePath); os.IsNotExist(err) {
				templatePath = filepath.Join(viewsPath, strings.ReplaceAll(tmpl, ".", string(filepath.Separator))+".html")
			}

			if info, err := os.Stat(templatePath); err == nil {
				fmt.Printf("  %-30s %s (%d bytes)\n", tmpl, info.ModTime().Format("2006-01-02 15:04:05"), info.Size())
			} else {
				fmt.Printf("  %s\n", tmpl)
			}
		} else {
			fmt.Printf("  %s\n", tmpl)
		}
	}

	fmt.Println()
	return nil
}

func runViewCheck(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	checkAll, _ := cmd.Flags().GetBool("all")

	if verbose {
		printInfo("Checking template syntax...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Register template service provider
	app.RegisterProvider(providers.NewTemplateServiceProvider())

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Get template engine
	engine := template.GetGlobalBladeEngine()
	if engine == nil {
		printError("Template engine not initialized")
		return fmt.Errorf("template engine not initialized")
	}

	var templatesToCheck []string

	if checkAll || len(args) == 0 {
		// Find all templates
		viewsPath := filepath.Join("resources", "views")
		err := filepath.Walk(viewsPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			if info.IsDir() {
				return nil
			}

			// Process .blade.php, .blade.html, .blade, and .html files (same as BladeEngine)
			if !strings.HasSuffix(path, ".blade.php") &&
				!strings.HasSuffix(path, ".blade.html") &&
				!strings.HasSuffix(path, ".blade") &&
				!strings.HasSuffix(path, ".html") {
				return nil
			}

			// Get template name (relative to views directory)
			relPath, err := filepath.Rel(viewsPath, path)
			if err != nil {
				return err
			}

			// Remove file extension for template name
			name := strings.TrimSuffix(relPath, filepath.Ext(relPath))
			// Remove .blade extension if present (same as BladeEngine)
			if strings.HasSuffix(name, ".blade") {
				name = strings.TrimSuffix(name, ".blade")
			}

			// Convert path separators to dots for template names
			name = strings.ReplaceAll(name, string(filepath.Separator), ".")

			templatesToCheck = append(templatesToCheck, name)

			return nil
		})

		if err != nil {
			printError(fmt.Sprintf("Failed to scan templates: %v", err))
			return err
		}
	} else {
		templatesToCheck = args
	}

	if len(templatesToCheck) == 0 {
		printWarning("No templates to check")
		return nil
	}

	errors := 0
	for _, tmpl := range templatesToCheck {
		// Try to render the template (this will compile it)
		_, err := engine.Render(tmpl, map[string]interface{}{})
		if err != nil {
			printError(fmt.Sprintf("Template '%s': %v", tmpl, err))
			errors++
		} else {
			if verbose {
				printSuccess(fmt.Sprintf("Template '%s': OK", tmpl))
			}
		}
	}

	if errors > 0 {
		printError(fmt.Sprintf("Found %d error(s) in templates", errors))
		return fmt.Errorf("template syntax errors found")
	}

	printSuccess(fmt.Sprintf("All %d template(s) passed syntax check", len(templatesToCheck)))
	return nil
}
