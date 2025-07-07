package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// clear-compiled command
var clearCompiledCmd = &cobra.Command{
	Use:   "clear-compiled",
	Short: "Remove the compiled class file",
	Long:  `Remove compiled files, cached configurations, and other generated files to ensure a clean state.`,
	RunE:  runClearCompiled,
}

func init() {
	rootCmd.AddCommand(clearCompiledCmd)

	// Add flags
	clearCompiledCmd.Flags().BoolP("force", "f", false, "Force removal without confirmation")
	clearCompiledCmd.Flags().BoolP("all", "a", false, "Clear all compiled and cached files")
	clearCompiledCmd.Flags().StringSliceP("exclude", "e", []string{}, "Exclude specific file patterns")
	clearCompiledCmd.Flags().BoolP("dry-run", "d", false, "Show what would be removed without actually removing")
}

func runClearCompiled(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	all, _ := cmd.Flags().GetBool("all")
	exclude, _ := cmd.Flags().GetStringSlice("exclude")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if verbose {
		printInfo("Clearing compiled files...")
	}

	manager := NewClearCompiledManager()
	config := ClearCompiledConfig{
		Force:   force,
		All:     all,
		Exclude: exclude,
		DryRun:  dryRun,
	}

	result, err := manager.Clear(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to clear compiled files: %v", err))
		return err
	}

	displayClearCompiledResult(result, verbose)
	return nil
}

// ClearCompiledManager handles clearing compiled files
type ClearCompiledManager struct{}

func NewClearCompiledManager() *ClearCompiledManager {
	return &ClearCompiledManager{}
}

// Configuration struct
type ClearCompiledConfig struct {
	Force   bool
	All     bool
	Exclude []string
	DryRun  bool
}

// Result struct
type ClearCompiledResult struct {
	RemovedFiles []string `json:"removed_files"`
	RemovedDirs  []string `json:"removed_dirs"`
	FreedSpace   string   `json:"freed_space"`
	Count        int      `json:"count"`
	DryRun       bool     `json:"dry_run"`
	SkippedFiles []string `json:"skipped_files,omitempty"`
}

// File patterns to clear
var compiledFilePatterns = map[string][]string{
	"cache": {
		"storage/framework/cache/*",
		"storage/framework/config.php",
		"storage/framework/routes.php",
		"storage/framework/events.php",
		"storage/framework/schedule.php",
		"storage/app/cache/*",
		"bootstrap/cache/*",
	},
	"compiled": {
		"storage/framework/compiled.php",
		"storage/framework/services.php",
		"storage/framework/packages.php",
		"vendor/composer/autoload_*.php",
	},
	"sessions": {
		"storage/framework/sessions/*",
		"storage/app/sessions/*",
	},
	"views": {
		"storage/framework/views/*",
		"storage/app/views/*",
	},
	"logs": {
		"storage/logs/*.log",
		"storage/logs/laravel-*.log",
	},
	"temp": {
		"storage/app/tmp/*",
		"storage/framework/tmp/*",
		"tmp/*",
		"temp/*",
	},
	"build": {
		"public/build/*",
		"public/hot",
		"public/mix-manifest.json",
		"public/js/app.js",
		"public/css/app.css",
		"dist/*",
		"build/*",
	},
	"go_build": {
		"*.exe",
		"main",
		"golaravel",
		"app",
		"server",
		"cmd/main",
		"bin/*",
	},
	"test": {
		"coverage.out",
		"coverage.html",
		"test-results.xml",
		"*.test",
		"testdata/output/*",
	},
}

// Implementation methods
func (ccm *ClearCompiledManager) Clear(config ClearCompiledConfig) (*ClearCompiledResult, error) {
	var removedFiles []string
	var removedDirs []string
	var skippedFiles []string
	var totalSize int64

	// Determine which patterns to use
	patterns := []string{}
	if config.All {
		// Include all patterns
		for _, patternList := range compiledFilePatterns {
			patterns = append(patterns, patternList...)
		}
	} else {
		// Default patterns (cache and compiled only)
		patterns = append(patterns, compiledFilePatterns["cache"]...)
		patterns = append(patterns, compiledFilePatterns["compiled"]...)
		patterns = append(patterns, compiledFilePatterns["go_build"]...)
	}

	// Process each pattern
	for _, pattern := range patterns {
		if ccm.shouldExclude(pattern, config.Exclude) {
			continue
		}

		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue // Skip invalid patterns
		}

		for _, match := range matches {
			// Check if file/dir exists
			info, err := os.Stat(match)
			if os.IsNotExist(err) {
				continue
			}

			if ccm.shouldExclude(match, config.Exclude) {
				skippedFiles = append(skippedFiles, match)
				continue
			}

			// Calculate size before removal
			if info != nil {
				if info.IsDir() {
					size, _ := ccm.getDirSize(match)
					totalSize += size
				} else {
					totalSize += info.Size()
				}
			}

			if config.DryRun {
				if info.IsDir() {
					removedDirs = append(removedDirs, match)
				} else {
					removedFiles = append(removedFiles, match)
				}
				continue
			}

			// Actually remove the file/directory
			err = os.RemoveAll(match)
			if err != nil {
				skippedFiles = append(skippedFiles, fmt.Sprintf("%s (error: %v)", match, err))
				continue
			}

			if info.IsDir() {
				removedDirs = append(removedDirs, match)
			} else {
				removedFiles = append(removedFiles, match)
			}
		}
	}

	// Clear specific Go build artifacts
	if config.All {
		goBuildFiles := []string{
			"go.sum.backup",
			"vendor/modules.txt",
			".env.backup",
			".env.local",
			".env.testing",
		}

		for _, file := range goBuildFiles {
			if ccm.shouldExclude(file, config.Exclude) {
				continue
			}

			if _, err := os.Stat(file); err == nil {
				if !config.DryRun {
					err = os.Remove(file)
					if err != nil {
						skippedFiles = append(skippedFiles, fmt.Sprintf("%s (error: %v)", file, err))
						continue
					}
				}
				removedFiles = append(removedFiles, file)
			}
		}
	}

	result := &ClearCompiledResult{
		RemovedFiles: removedFiles,
		RemovedDirs:  removedDirs,
		FreedSpace:   ccm.formatSize(totalSize),
		Count:        len(removedFiles) + len(removedDirs),
		DryRun:       config.DryRun,
		SkippedFiles: skippedFiles,
	}

	return result, nil
}

// Helper methods
func (ccm *ClearCompiledManager) shouldExclude(path string, excludePatterns []string) bool {
	for _, pattern := range excludePatterns {
		matched, _ := filepath.Match(pattern, filepath.Base(path))
		if matched {
			return true
		}
		// Also check full path
		matched, _ = filepath.Match(pattern, path)
		if matched {
			return true
		}
	}
	return false
}

func (ccm *ClearCompiledManager) getDirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

func (ccm *ClearCompiledManager) formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// Display functions
func displayClearCompiledResult(result *ClearCompiledResult, verbose bool) {
	if result.DryRun {
		printInfo(fmt.Sprintf("Would remove %d items, freeing %s", result.Count, result.FreedSpace))
	} else {
		printSuccess(fmt.Sprintf("Cleared %d compiled files, freed %s", result.Count, result.FreedSpace))
	}

	if verbose || result.DryRun {
		if len(result.RemovedFiles) > 0 {
			fmt.Printf("\n%s Files:\n", getActionVerb(result.DryRun))
			for _, file := range result.RemovedFiles {
				fmt.Printf("  ✓ %s\n", file)
			}
		}

		if len(result.RemovedDirs) > 0 {
			fmt.Printf("\n%s Directories:\n", getActionVerb(result.DryRun))
			for _, dir := range result.RemovedDirs {
				fmt.Printf("  ✓ %s/\n", dir)
			}
		}

		if len(result.SkippedFiles) > 0 {
			fmt.Printf("\nSkipped:\n")
			for _, file := range result.SkippedFiles {
				fmt.Printf("  ⚠ %s\n", file)
			}
		}
	}

	if result.Count == 0 {
		printInfo("No compiled files found to clear")
	}
}

func getActionVerb(dryRun bool) string {
	if dryRun {
		return "Would remove"
	}
	return "Removed"
}
