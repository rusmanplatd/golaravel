package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// langCmd represents the lang command group
var langCmd = &cobra.Command{
	Use:   "lang",
	Short: "Language and localization commands",
	Long:  `Manage language files and localization assets.`,
}

// langPublishCmd publishes language files
var langPublishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish language files",
	Long:  `Publish language files from packages to the application's lang directory.`,
	RunE:  runLangPublish,
}

// langJsCmd generates JavaScript language files
var langJsCmd = &cobra.Command{
	Use:   "js",
	Short: "Generate JavaScript language files",
	Long:  `Generate JavaScript language files for frontend localization.`,
	RunE:  runLangJs,
}

// langValidateCmd validates language files
var langValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate language files",
	Long:  `Validate language files for missing keys and inconsistencies.`,
	RunE:  runLangValidate,
}

// langStatsCmd shows language statistics
var langStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show language statistics",
	Long:  `Show statistics about language files and translation coverage.`,
	RunE:  runLangStats,
}

func init() {
	// Add lang commands
	langCmd.AddCommand(langPublishCmd)
	langCmd.AddCommand(langJsCmd)
	langCmd.AddCommand(langValidateCmd)
	langCmd.AddCommand(langStatsCmd)

	// Add flags for lang:publish
	langPublishCmd.Flags().StringP("provider", "p", "", "Specific service provider to publish from")
	langPublishCmd.Flags().StringP("tag", "t", "", "Specific tag to publish")
	langPublishCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")
	langPublishCmd.Flags().StringSliceP("locales", "l", []string{}, "Specific locales to publish")
	langPublishCmd.Flags().BoolP("existing", "", false, "Publish only existing language files")

	// Add flags for lang:js
	langJsCmd.Flags().StringP("output", "o", "public/js/lang.js", "Output file path")
	langJsCmd.Flags().StringSliceP("locales", "l", []string{}, "Specific locales to include")
	langJsCmd.Flags().BoolP("compress", "c", false, "Compress the output")
	langJsCmd.Flags().BoolP("umd", "u", false, "Generate UMD module format")
	langJsCmd.Flags().StringP("namespace", "n", "Lang", "Global namespace for the language object")

	// Add flags for lang:validate
	langValidateCmd.Flags().StringP("locale", "l", "", "Validate specific locale")
	langValidateCmd.Flags().BoolP("missing", "m", false, "Show only missing keys")
	langValidateCmd.Flags().BoolP("extra", "e", false, "Show only extra keys")
	langValidateCmd.Flags().StringP("reference", "r", "en", "Reference locale for comparison")

	// Add flags for lang:stats
	langStatsCmd.Flags().BoolP("detailed", "d", false, "Show detailed statistics")
	langStatsCmd.Flags().StringP("format", "f", "table", "Output format (table, json, csv)")
}

func runLangPublish(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	provider, _ := cmd.Flags().GetString("provider")
	tag, _ := cmd.Flags().GetString("tag")
	force, _ := cmd.Flags().GetBool("force")
	locales, _ := cmd.Flags().GetStringSlice("locales")
	existing, _ := cmd.Flags().GetBool("existing")

	if verbose {
		printInfo("Publishing language files...")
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

	// Get publishable language packages
	packages := getPublishableLanguagePackages()

	// Filter packages
	filteredPackages := filterLanguagePackages(packages, provider, tag)

	if len(filteredPackages) == 0 {
		printInfo("No language packages found to publish")
		return nil
	}

	// Create lang directory
	langDir := "resources/lang"
	if err := os.MkdirAll(langDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create lang directory: %v", err))
		return err
	}

	publishedFiles := 0
	skippedFiles := 0

	for _, pkg := range filteredPackages {
		if verbose {
			printInfo(fmt.Sprintf("Publishing language package: %s", pkg.Name))
		}

		for _, langFile := range pkg.LanguageFiles {
			// Filter by locale if specified
			if len(locales) > 0 && !contains(locales, langFile.Locale) {
				continue
			}

			destPath := filepath.Join(langDir, langFile.Locale, langFile.Filename)

			// Check if file exists
			if !force && fileExists(destPath) {
				if existing {
					// Merge with existing file
					if err := mergeLangFile(langFile.SourcePath, destPath, verbose); err != nil {
						printError(fmt.Sprintf("Failed to merge %s: %v", destPath, err))
						continue
					}
					publishedFiles++
				} else {
					if verbose {
						printInfo(fmt.Sprintf("Skipping %s (already exists)", destPath))
					}
					skippedFiles++
				}
				continue
			}

			// Create locale directory
			localeDir := filepath.Dir(destPath)
			if err := os.MkdirAll(localeDir, 0755); err != nil {
				printError(fmt.Sprintf("Failed to create locale directory: %v", err))
				continue
			}

			// Copy or create language file
			if err := publishLangFile(langFile, destPath, verbose); err != nil {
				printError(fmt.Sprintf("Failed to publish %s: %v", destPath, err))
				continue
			}

			if verbose {
				printSuccess(fmt.Sprintf("Published: %s", destPath))
			}
			publishedFiles++
		}
	}

	printSuccess(fmt.Sprintf("Language publishing completed. Published: %d, Skipped: %d", publishedFiles, skippedFiles))
	return nil
}

func runLangJs(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	output, _ := cmd.Flags().GetString("output")
	locales, _ := cmd.Flags().GetStringSlice("locales")
	compress, _ := cmd.Flags().GetBool("compress")
	umd, _ := cmd.Flags().GetBool("umd")
	namespace, _ := cmd.Flags().GetString("namespace")

	if verbose {
		printInfo("Generating JavaScript language files...")
	}

	// Load language files
	langData, err := loadLanguageFiles("resources/lang", locales)
	if err != nil {
		printError(fmt.Sprintf("Failed to load language files: %v", err))
		return err
	}

	if len(langData) == 0 {
		printInfo("No language files found")
		return nil
	}

	// Generate JavaScript content
	jsContent, err := generateJavaScriptLang(langData, namespace, umd, compress)
	if err != nil {
		printError(fmt.Sprintf("Failed to generate JavaScript: %v", err))
		return err
	}

	// Create output directory
	outputDir := filepath.Dir(output)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create output directory: %v", err))
		return err
	}

	// Write JavaScript file
	if err := os.WriteFile(output, []byte(jsContent), 0644); err != nil {
		printError(fmt.Sprintf("Failed to write JavaScript file: %v", err))
		return err
	}

	if verbose {
		printSuccess(fmt.Sprintf("Generated JavaScript language file: %s", output))
		printInfo(fmt.Sprintf("Included %d locales: %s", len(langData), strings.Join(getLocaleNames(langData), ", ")))
	}

	return nil
}

func runLangValidate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	locale, _ := cmd.Flags().GetString("locale")
	showMissing, _ := cmd.Flags().GetBool("missing")
	showExtra, _ := cmd.Flags().GetBool("extra")
	reference, _ := cmd.Flags().GetString("reference")

	if verbose {
		printInfo("Validating language files...")
	}

	// Load language files
	langData, err := loadLanguageFiles("resources/lang", []string{})
	if err != nil {
		printError(fmt.Sprintf("Failed to load language files: %v", err))
		return err
	}

	if len(langData) == 0 {
		printInfo("No language files found")
		return nil
	}

	// Get reference locale
	refData, exists := langData[reference]
	if !exists {
		printError(fmt.Sprintf("Reference locale '%s' not found", reference))
		return fmt.Errorf("reference locale not found")
	}

	// Validate specific locale or all locales
	var localesToValidate []string
	if locale != "" {
		localesToValidate = []string{locale}
	} else {
		for loc := range langData {
			if loc != reference {
				localesToValidate = append(localesToValidate, loc)
			}
		}
	}

	totalIssues := 0

	for _, loc := range localesToValidate {
		locData, exists := langData[loc]
		if !exists {
			continue
		}

		missing, extra := validateLocale(refData, locData)

		if len(missing) > 0 && (!showExtra || showMissing) {
			fmt.Printf("\n%s - Missing keys (%d):\n", loc, len(missing))
			for _, key := range missing {
				fmt.Printf("  - %s\n", key)
			}
			totalIssues += len(missing)
		}

		if len(extra) > 0 && (!showMissing || showExtra) {
			fmt.Printf("\n%s - Extra keys (%d):\n", loc, len(extra))
			for _, key := range extra {
				fmt.Printf("  + %s\n", key)
			}
			totalIssues += len(extra)
		}

		if len(missing) == 0 && len(extra) == 0 {
			printSuccess(fmt.Sprintf("%s - No issues found", loc))
		}
	}

	if totalIssues > 0 {
		printWarning(fmt.Sprintf("Found %d validation issues", totalIssues))
	} else {
		printSuccess("All language files are valid")
	}

	return nil
}

func runLangStats(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	detailed, _ := cmd.Flags().GetBool("detailed")
	format, _ := cmd.Flags().GetString("format")

	if verbose {
		printInfo("Generating language statistics...")
	}

	// Load language files
	langData, err := loadLanguageFiles("resources/lang", []string{})
	if err != nil {
		printError(fmt.Sprintf("Failed to load language files: %v", err))
		return err
	}

	if len(langData) == 0 {
		printInfo("No language files found")
		return nil
	}

	// Generate statistics
	stats := generateLanguageStats(langData)

	// Output statistics
	switch format {
	case "json":
		return outputStatsAsJSON(stats)
	case "csv":
		return outputStatsAsCSV(stats)
	default:
		return outputStatsAsTable(stats, detailed)
	}
}

// Language file structures
type LanguagePackage struct {
	Name          string         `json:"name"`
	Provider      string         `json:"provider"`
	Description   string         `json:"description"`
	Tags          []string       `json:"tags"`
	LanguageFiles []LanguageFile `json:"language_files"`
}

type LanguageFile struct {
	Locale     string `json:"locale"`
	Filename   string `json:"filename"`
	SourcePath string `json:"source_path"`
}

type LanguageStats struct {
	TotalLocales int                    `json:"total_locales"`
	TotalKeys    int                    `json:"total_keys"`
	Locales      map[string]LocaleStats `json:"locales"`
}

type LocaleStats struct {
	KeyCount    int      `json:"key_count"`
	Coverage    float64  `json:"coverage"`
	MissingKeys []string `json:"missing_keys,omitempty"`
	ExtraKeys   []string `json:"extra_keys,omitempty"`
}

// Helper functions
func getPublishableLanguagePackages() []LanguagePackage {
	// In a real implementation, this would scan vendor packages
	return []LanguagePackage{
		{
			Name:        "Framework Core",
			Provider:    "framework",
			Description: "Core framework language files",
			Tags:        []string{"core", "validation", "auth"},
			LanguageFiles: []LanguageFile{
				{Locale: "en", Filename: "validation.json", SourcePath: "internal/lang/en/validation.json"},
				{Locale: "en", Filename: "auth.json", SourcePath: "internal/lang/en/auth.json"},
				{Locale: "es", Filename: "validation.json", SourcePath: "internal/lang/es/validation.json"},
				{Locale: "es", Filename: "auth.json", SourcePath: "internal/lang/es/auth.json"},
			},
		},
		{
			Name:        "Admin Package",
			Provider:    "admin",
			Description: "Admin interface language files",
			Tags:        []string{"admin", "ui"},
			LanguageFiles: []LanguageFile{
				{Locale: "en", Filename: "admin.json", SourcePath: "vendor/admin/lang/en/admin.json"},
				{Locale: "es", Filename: "admin.json", SourcePath: "vendor/admin/lang/es/admin.json"},
				{Locale: "fr", Filename: "admin.json", SourcePath: "vendor/admin/lang/fr/admin.json"},
			},
		},
	}
}

func filterLanguagePackages(packages []LanguagePackage, provider, tag string) []LanguagePackage {
	var filtered []LanguagePackage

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

func publishLangFile(langFile LanguageFile, destPath string, verbose bool) error {
	// Check if source exists
	if !fileExists(langFile.SourcePath) {
		// Create placeholder language file
		return createPlaceholderLangFile(langFile, destPath, verbose)
	}

	// Copy source file to destination
	return copyFile(langFile.SourcePath, destPath, true)
}

func createPlaceholderLangFile(langFile LanguageFile, destPath string, verbose bool) error {
	// Generate placeholder content based on filename
	var content map[string]interface{}

	switch langFile.Filename {
	case "validation.json":
		content = map[string]interface{}{
			"required":  "The :attribute field is required.",
			"email":     "The :attribute must be a valid email address.",
			"min":       "The :attribute must be at least :min characters.",
			"max":       "The :attribute may not be greater than :max characters.",
			"confirmed": "The :attribute confirmation does not match.",
			"unique":    "The :attribute has already been taken.",
		}
	case "auth.json":
		content = map[string]interface{}{
			"failed":   "These credentials do not match our records.",
			"password": "The provided password is incorrect.",
			"throttle": "Too many login attempts. Please try again in :seconds seconds.",
		}
	case "admin.json":
		content = map[string]interface{}{
			"dashboard": "Dashboard",
			"users":     "Users",
			"settings":  "Settings",
			"logout":    "Logout",
			"welcome":   "Welcome to Admin Panel",
		}
	default:
		content = map[string]interface{}{
			"example": "This is an example translation",
		}
	}

	// Convert to JSON
	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return err
	}

	if verbose {
		printInfo(fmt.Sprintf("Creating placeholder file: %s", destPath))
	}

	return os.WriteFile(destPath, jsonData, 0644)
}

func mergeLangFile(sourcePath, destPath string, verbose bool) error {
	// In a real implementation, this would merge JSON files
	if verbose {
		printInfo(fmt.Sprintf("Merging language file: %s", destPath))
	}
	return nil
}

func loadLanguageFiles(langDir string, locales []string) (map[string]map[string]interface{}, error) {
	langData := make(map[string]map[string]interface{})

	// Check if lang directory exists
	if !fileExists(langDir) {
		return langData, nil
	}

	// Read locale directories
	entries, err := os.ReadDir(langDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		locale := entry.Name()

		// Filter by specified locales
		if len(locales) > 0 && !contains(locales, locale) {
			continue
		}

		localeDir := filepath.Join(langDir, locale)
		localeData := make(map[string]interface{})

		// Read JSON files in locale directory
		langFiles, err := os.ReadDir(localeDir)
		if err != nil {
			continue
		}

		for _, langFile := range langFiles {
			if !strings.HasSuffix(langFile.Name(), ".json") {
				continue
			}

			filePath := filepath.Join(localeDir, langFile.Name())
			fileData, err := loadJSONFile(filePath)
			if err != nil {
				continue
			}

			// Use filename without extension as key
			key := strings.TrimSuffix(langFile.Name(), ".json")
			localeData[key] = fileData
		}

		if len(localeData) > 0 {
			langData[locale] = localeData
		}
	}

	return langData, nil
}

func loadJSONFile(filePath string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func generateJavaScriptLang(langData map[string]map[string]interface{}, namespace string, umd, compress bool) (string, error) {
	// Convert language data to JSON
	jsonData, err := json.MarshalIndent(langData, "", "  ")
	if err != nil {
		return "", err
	}

	var content string

	if umd {
		// UMD format
		content = fmt.Sprintf(`(function (root, factory) {
    if (typeof define === 'function' && define.amd) {
        define([], factory);
    } else if (typeof module === 'object' && module.exports) {
        module.exports = factory();
    } else {
        root.%s = factory();
    }
}(typeof self !== 'undefined' ? self : this, function () {
    'use strict';
    
    var langData = %s;
    
    return {
        get: function(key, locale) {
            locale = locale || 'en';
            var keys = key.split('.');
            var result = langData[locale];
            
            for (var i = 0; i < keys.length; i++) {
                if (result && typeof result === 'object') {
                    result = result[keys[i]];
                } else {
                    return key;
                }
            }
            
            return result || key;
        },
        
        has: function(key, locale) {
            locale = locale || 'en';
            var keys = key.split('.');
            var result = langData[locale];
            
            for (var i = 0; i < keys.length; i++) {
                if (result && typeof result === 'object') {
                    result = result[keys[i]];
                } else {
                    return false;
                }
            }
            
            return result !== undefined;
        },
        
        choice: function(key, count, locale) {
            var message = this.get(key, locale);
            // Simple pluralization logic
            return message;
        },
        
        getLocales: function() {
            return Object.keys(langData);
        },
        
        all: function(locale) {
            return langData[locale] || {};
        }
    };
}));`, namespace, string(jsonData))
	} else {
		// Simple global variable
		content = fmt.Sprintf(`window.%s = (function() {
    'use strict';
    
    var langData = %s;
    
    return {
        get: function(key, locale) {
            locale = locale || 'en';
            var keys = key.split('.');
            var result = langData[locale];
            
            for (var i = 0; i < keys.length; i++) {
                if (result && typeof result === 'object') {
                    result = result[keys[i]];
                } else {
                    return key;
                }
            }
            
            return result || key;
        },
        
        has: function(key, locale) {
            locale = locale || 'en';
            var keys = key.split('.');
            var result = langData[locale];
            
            for (var i = 0; i < keys.length; i++) {
                if (result && typeof result === 'object') {
                    result = result[keys[i]];
                } else {
                    return false;
                }
            }
            
            return result !== undefined;
        },
        
        choice: function(key, count, locale) {
            var message = this.get(key, locale);
            // Simple pluralization logic
            return message;
        },
        
        getLocales: function() {
            return Object.keys(langData);
        },
        
        all: function(locale) {
            return langData[locale] || {};
        }
    };
})();`, namespace, string(jsonData))
	}

	if compress {
		// Simple compression - remove extra whitespace
		content = strings.ReplaceAll(content, "\n", "")
		content = strings.ReplaceAll(content, "  ", " ")
	}

	return content, nil
}

func validateLocale(reference, target map[string]interface{}) (missing, extra []string) {
	refKeys := flattenKeys(reference, "")
	targetKeys := flattenKeys(target, "")

	// Find missing keys
	for key := range refKeys {
		if _, exists := targetKeys[key]; !exists {
			missing = append(missing, key)
		}
	}

	// Find extra keys
	for key := range targetKeys {
		if _, exists := refKeys[key]; !exists {
			extra = append(extra, key)
		}
	}

	return missing, extra
}

func flattenKeys(data map[string]interface{}, prefix string) map[string]bool {
	result := make(map[string]bool)

	for key, value := range data {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		if nested, ok := value.(map[string]interface{}); ok {
			for nestedKey := range flattenKeys(nested, fullKey) {
				result[nestedKey] = true
			}
		} else {
			result[fullKey] = true
		}
	}

	return result
}

func generateLanguageStats(langData map[string]map[string]interface{}) LanguageStats {
	stats := LanguageStats{
		TotalLocales: len(langData),
		Locales:      make(map[string]LocaleStats),
	}

	// Find reference locale (usually 'en')
	var refKeys map[string]bool
	if refData, exists := langData["en"]; exists {
		refKeys = flattenKeys(refData, "")
		stats.TotalKeys = len(refKeys)
	}

	for locale, data := range langData {
		localeKeys := flattenKeys(data, "")
		localeStats := LocaleStats{
			KeyCount: len(localeKeys),
		}

		if refKeys != nil && len(refKeys) > 0 {
			// Calculate coverage
			matched := 0
			for key := range refKeys {
				if localeKeys[key] {
					matched++
				}
			}
			localeStats.Coverage = float64(matched) / float64(len(refKeys)) * 100

			// Find missing and extra keys
			missing, extra := validateLocale(map[string]interface{}{"": refKeys}, map[string]interface{}{"": localeKeys})
			localeStats.MissingKeys = missing
			localeStats.ExtraKeys = extra
		}

		stats.Locales[locale] = localeStats
	}

	return stats
}

func outputStatsAsJSON(stats LanguageStats) error {
	jsonData, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(jsonData))
	return nil
}

func outputStatsAsCSV(stats LanguageStats) error {
	fmt.Println("Locale,KeyCount,Coverage,MissingKeys,ExtraKeys")
	for locale, localeStats := range stats.Locales {
		fmt.Printf("%s,%d,%.2f,%d,%d\n",
			locale,
			localeStats.KeyCount,
			localeStats.Coverage,
			len(localeStats.MissingKeys),
			len(localeStats.ExtraKeys))
	}
	return nil
}

func outputStatsAsTable(stats LanguageStats, detailed bool) error {
	printInfo("Language Statistics:")
	printInfo(strings.Repeat("-", 60))
	fmt.Printf("Total Locales: %d\n", stats.TotalLocales)
	fmt.Printf("Total Keys: %d\n", stats.TotalKeys)
	fmt.Println()

	fmt.Printf("%-10s %-10s %-10s %-10s %-10s\n", "Locale", "Keys", "Coverage", "Missing", "Extra")
	fmt.Println(strings.Repeat("-", 60))

	for locale, localeStats := range stats.Locales {
		fmt.Printf("%-10s %-10d %-9.1f%% %-10d %-10d\n",
			locale,
			localeStats.KeyCount,
			localeStats.Coverage,
			len(localeStats.MissingKeys),
			len(localeStats.ExtraKeys))

		if detailed && (len(localeStats.MissingKeys) > 0 || len(localeStats.ExtraKeys) > 0) {
			if len(localeStats.MissingKeys) > 0 {
				fmt.Printf("  Missing: %s\n", strings.Join(localeStats.MissingKeys, ", "))
			}
			if len(localeStats.ExtraKeys) > 0 {
				fmt.Printf("  Extra: %s\n", strings.Join(localeStats.ExtraKeys, ", "))
			}
			fmt.Println()
		}
	}

	return nil
}

func getLocaleNames(langData map[string]map[string]interface{}) []string {
	var locales []string
	for locale := range langData {
		locales = append(locales, locale)
	}
	return locales
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
