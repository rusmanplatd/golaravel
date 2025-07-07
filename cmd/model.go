package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// modelCmd represents the model command group
var modelCmd = &cobra.Command{
	Use:   "model",
	Short: "Model management commands",
	Long:  `Manage application models with various operations.`,
}

// modelShowCmd shows model information
var modelShowCmd = &cobra.Command{
	Use:   "show [model]",
	Short: "Show information about a model",
	Long:  `Display detailed information about a model including its attributes, relationships, and database table.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runModelShow,
}

// modelPruneCmd prunes old model records
var modelPruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Prune old model records",
	Long:  `Remove old model records that are eligible for pruning based on their configuration.`,
	RunE:  runModelPrune,
}

// modelValidateCmd validates model definitions
var modelValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate model definitions",
	Long:  `Validate model definitions for consistency and best practices.`,
	RunE:  runModelValidate,
}

// modelListCmd lists all models
var modelListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all application models",
	Long:  `List all registered models in the application.`,
	RunE:  runModelList,
}

// modelStatsCmd shows model statistics
var modelStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show model statistics",
	Long:  `Display statistics about models and their database usage.`,
	RunE:  runModelStats,
}

func init() {
	// Add model commands
	modelCmd.AddCommand(modelShowCmd)
	modelCmd.AddCommand(modelPruneCmd)
	modelCmd.AddCommand(modelValidateCmd)
	modelCmd.AddCommand(modelListCmd)
	modelCmd.AddCommand(modelStatsCmd)

	// Add flags for model:show
	modelShowCmd.Flags().BoolP("attributes", "a", false, "Show model attributes")
	modelShowCmd.Flags().BoolP("relationships", "r", false, "Show model relationships")
	modelShowCmd.Flags().BoolP("database", "d", false, "Show database information")
	modelShowCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for model:prune
	modelPruneCmd.Flags().StringP("model", "m", "", "Specific model to prune")
	modelPruneCmd.Flags().BoolP("dry-run", "d", false, "Show what would be pruned without actually pruning")
	modelPruneCmd.Flags().IntP("chunk", "c", 1000, "Number of records to process at once")
	modelPruneCmd.Flags().BoolP("force", "f", false, "Force pruning without confirmation")

	// Add flags for model:validate
	modelValidateCmd.Flags().StringP("model", "m", "", "Specific model to validate")
	modelValidateCmd.Flags().BoolP("strict", "s", false, "Use strict validation rules")

	// Add flags for model:list
	modelListCmd.Flags().BoolP("detailed", "d", false, "Show detailed information")
	modelListCmd.Flags().StringP("filter", "f", "", "Filter models by name pattern")
	modelListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for model:stats
	modelStatsCmd.Flags().StringP("model", "m", "", "Show stats for specific model")
	modelStatsCmd.Flags().BoolP("database", "d", false, "Include database statistics")
	modelStatsCmd.Flags().StringP("format", "f", "table", "Output format (table, json, csv)")
}

func runModelShow(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	modelName := args[0]
	showAttributes, _ := cmd.Flags().GetBool("attributes")
	showRelationships, _ := cmd.Flags().GetBool("relationships")
	showDatabase, _ := cmd.Flags().GetBool("database")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo(fmt.Sprintf("Loading model information for: %s", modelName))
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

	// Get model information
	modelInfo, err := getModelInfo(modelName)
	if err != nil {
		printError(fmt.Sprintf("Failed to get model information: %v", err))
		return err
	}

	if jsonOutput {
		return outputModelInfoAsJSON(modelInfo, showAttributes, showRelationships, showDatabase)
	}

	// Display model information
	displayModelInfo(modelInfo, showAttributes, showRelationships, showDatabase)
	return nil
}

func runModelPrune(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	modelName, _ := cmd.Flags().GetString("model")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	chunkSize, _ := cmd.Flags().GetInt("chunk")
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Starting model pruning...")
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

	// Get prunable models
	prunableModels := getPrunableModels(modelName)

	if len(prunableModels) == 0 {
		printInfo("No prunable models found")
		return nil
	}

	totalPruned := 0

	for _, model := range prunableModels {
		if verbose {
			printInfo(fmt.Sprintf("Processing model: %s", model.Name))
		}

		// Check if model has pruning configuration
		if !model.IsPrunable {
			if verbose {
				printInfo(fmt.Sprintf("Skipping %s (not prunable)", model.Name))
			}
			continue
		}

		// Get records to prune
		prunableRecords, err := getPrunableRecords(model)
		if err != nil {
			printError(fmt.Sprintf("Failed to get prunable records for %s: %v", model.Name, err))
			continue
		}

		if len(prunableRecords) == 0 {
			if verbose {
				printInfo(fmt.Sprintf("No records to prune for %s", model.Name))
			}
			continue
		}

		if dryRun {
			printInfo(fmt.Sprintf("Would prune %d records from %s", len(prunableRecords), model.Name))
			continue
		}

		// Confirm pruning if not forced
		if !force {
			printWarning(fmt.Sprintf("About to prune %d records from %s", len(prunableRecords), model.Name))
			printInfo("Use --force to skip this confirmation")
			continue
		}

		// Prune records in chunks
		pruned, err := pruneModelRecords(model, prunableRecords, chunkSize, verbose)
		if err != nil {
			printError(fmt.Sprintf("Failed to prune %s: %v", model.Name, err))
			continue
		}

		if verbose {
			printSuccess(fmt.Sprintf("Pruned %d records from %s", pruned, model.Name))
		}
		totalPruned += pruned
	}

	if dryRun {
		printInfo("Dry run completed - no records were actually pruned")
	} else {
		printSuccess(fmt.Sprintf("Pruning completed. Total records pruned: %d", totalPruned))
	}

	return nil
}

func runModelValidate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	modelName, _ := cmd.Flags().GetString("model")
	strict, _ := cmd.Flags().GetBool("strict")

	if verbose {
		printInfo("Validating model definitions...")
	}

	// Get models to validate
	models := getRegisteredModels(modelName)

	if len(models) == 0 {
		printInfo("No models found to validate")
		return nil
	}

	totalIssues := 0

	for _, model := range models {
		if verbose {
			printInfo(fmt.Sprintf("Validating model: %s", model.Name))
		}

		issues := validateModel(model, strict)

		if len(issues) > 0 {
			fmt.Printf("\n%s - Issues found (%d):\n", model.Name, len(issues))
			for _, issue := range issues {
				fmt.Printf("  ⚠️  %s\n", issue)
			}
			totalIssues += len(issues)
		} else {
			printSuccess(fmt.Sprintf("%s - No issues found", model.Name))
		}
	}

	if totalIssues > 0 {
		printWarning(fmt.Sprintf("Found %d validation issues", totalIssues))
	} else {
		printSuccess("All models passed validation")
	}

	return nil
}

func runModelList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	detailed, _ := cmd.Flags().GetBool("detailed")
	filter, _ := cmd.Flags().GetString("filter")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Loading registered models...")
	}

	// Get registered models
	models := getRegisteredModels("")

	// Filter models if needed
	if filter != "" {
		models = filterModelsByPattern(models, filter)
	}

	if len(models) == 0 {
		printInfo("No models found")
		return nil
	}

	if jsonOutput {
		return outputModelsAsJSON(models, detailed)
	}

	// Display models in table format
	displayModelList(models, detailed)
	return nil
}

func runModelStats(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	modelName, _ := cmd.Flags().GetString("model")
	includeDatabase, _ := cmd.Flags().GetBool("database")
	format, _ := cmd.Flags().GetString("format")

	if verbose {
		printInfo("Generating model statistics...")
	}

	// Get model statistics
	stats, err := generateModelStats(modelName, includeDatabase)
	if err != nil {
		printError(fmt.Sprintf("Failed to generate statistics: %v", err))
		return err
	}

	// Output statistics
	switch format {
	case "json":
		return outputModelStatsAsJSON(stats)
	case "csv":
		return outputModelStatsAsCSV(stats)
	default:
		return outputModelStatsAsTable(stats)
	}
}

// Model information structures
type ModelInfo struct {
	Name          string              `json:"name"`
	Package       string              `json:"package"`
	TableName     string              `json:"table_name"`
	PrimaryKey    string              `json:"primary_key"`
	Attributes    []ModelAttribute    `json:"attributes"`
	Relationships []ModelRelationship `json:"relationships"`
	Methods       []string            `json:"methods"`
	IsPrunable    bool                `json:"is_prunable"`
	PruneAfter    string              `json:"prune_after,omitempty"`
	SoftDeletes   bool                `json:"soft_deletes"`
	Timestamps    bool                `json:"timestamps"`
	DatabaseInfo  *ModelDatabaseInfo  `json:"database_info,omitempty"`
}

type ModelAttribute struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Default  string `json:"default,omitempty"`
	Fillable bool   `json:"fillable"`
	Hidden   bool   `json:"hidden"`
	Cast     string `json:"cast,omitempty"`
}

type ModelRelationship struct {
	Name         string `json:"name"`
	Type         string `json:"type"` // hasOne, hasMany, belongsTo, belongsToMany
	RelatedModel string `json:"related_model"`
	ForeignKey   string `json:"foreign_key,omitempty"`
	LocalKey     string `json:"local_key,omitempty"`
}

type ModelDatabaseInfo struct {
	RowCount    int64  `json:"row_count"`
	TableSize   string `json:"table_size"`
	IndexCount  int    `json:"index_count"`
	LastUpdated string `json:"last_updated"`
}

type ModelStats struct {
	TotalModels int                    `json:"total_models"`
	Models      map[string]ModelMetric `json:"models"`
}

type ModelMetric struct {
	RecordCount   int64  `json:"record_count"`
	TableSize     string `json:"table_size"`
	LastModified  string `json:"last_modified"`
	IsPrunable    bool   `json:"is_prunable"`
	HasSoftDelete bool   `json:"has_soft_delete"`
}

// Helper functions
func getModelInfo(modelName string) (*ModelInfo, error) {
	// In a real implementation, this would use reflection to analyze the model
	// For now, return example model information
	return &ModelInfo{
		Name:       modelName,
		Package:    "app/models",
		TableName:  strings.ToLower(modelName) + "s",
		PrimaryKey: "id",
		Attributes: []ModelAttribute{
			{Name: "id", Type: "string", Nullable: false, Fillable: false, Hidden: false, Cast: "ulid"},
			{Name: "name", Type: "string", Nullable: false, Fillable: true, Hidden: false},
			{Name: "email", Type: "string", Nullable: false, Fillable: true, Hidden: false},
			{Name: "password", Type: "string", Nullable: false, Fillable: true, Hidden: true},
			{Name: "created_at", Type: "time.Time", Nullable: false, Fillable: false, Hidden: false},
			{Name: "updated_at", Type: "time.Time", Nullable: false, Fillable: false, Hidden: false},
		},
		Relationships: []ModelRelationship{
			{Name: "posts", Type: "hasMany", RelatedModel: "Post", ForeignKey: "user_id"},
			{Name: "profile", Type: "hasOne", RelatedModel: "Profile", ForeignKey: "user_id"},
		},
		Methods:     []string{"GetFullName", "IsActive", "GetPosts"},
		IsPrunable:  false,
		SoftDeletes: true,
		Timestamps:  true,
		DatabaseInfo: &ModelDatabaseInfo{
			RowCount:    1250,
			TableSize:   "2.5MB",
			IndexCount:  5,
			LastUpdated: time.Now().Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func getPrunableModels(modelName string) []ModelInfo {
	// In a real implementation, this would scan for models with pruning configuration
	models := []ModelInfo{
		{
			Name:       "ActivityLog",
			Package:    "app/models",
			TableName:  "activity_logs",
			IsPrunable: true,
			PruneAfter: "30 days",
		},
		{
			Name:       "LoginAttempt",
			Package:    "app/models",
			TableName:  "login_attempts",
			IsPrunable: true,
			PruneAfter: "7 days",
		},
		{
			Name:       "PasswordReset",
			Package:    "app/models",
			TableName:  "password_resets",
			IsPrunable: true,
			PruneAfter: "1 hour",
		},
	}

	if modelName != "" {
		var filtered []ModelInfo
		for _, model := range models {
			if strings.EqualFold(model.Name, modelName) {
				filtered = append(filtered, model)
			}
		}
		return filtered
	}

	return models
}

func getPrunableRecords(model ModelInfo) ([]string, error) {
	// In a real implementation, this would query the database
	// For now, return some example record IDs
	switch model.Name {
	case "ActivityLog":
		return []string{"log1", "log2", "log3", "log4", "log5"}, nil
	case "LoginAttempt":
		return []string{"attempt1", "attempt2"}, nil
	case "PasswordReset":
		return []string{"reset1"}, nil
	default:
		return []string{}, nil
	}
}

func pruneModelRecords(model ModelInfo, records []string, chunkSize int, verbose bool) (int, error) {
	// In a real implementation, this would delete records from the database
	// For now, simulate the pruning process
	pruned := 0

	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]

		if verbose {
			printInfo(fmt.Sprintf("Pruning chunk of %d records from %s", len(chunk), model.Name))
		}

		// Simulate deletion time
		time.Sleep(100 * time.Millisecond)

		pruned += len(chunk)
	}

	return pruned, nil
}

func getRegisteredModels(modelName string) []ModelInfo {
	// In a real implementation, this would scan the models directory
	models := []ModelInfo{
		{
			Name:        "User",
			Package:     "app/models",
			TableName:   "users",
			PrimaryKey:  "id",
			IsPrunable:  false,
			SoftDeletes: true,
			Timestamps:  true,
		},
		{
			Name:        "Post",
			Package:     "app/models",
			TableName:   "posts",
			PrimaryKey:  "id",
			IsPrunable:  false,
			SoftDeletes: true,
			Timestamps:  true,
		},
		{
			Name:        "ActivityLog",
			Package:     "app/models",
			TableName:   "activity_logs",
			PrimaryKey:  "id",
			IsPrunable:  true,
			PruneAfter:  "30 days",
			SoftDeletes: false,
			Timestamps:  true,
		},
	}

	if modelName != "" {
		var filtered []ModelInfo
		for _, model := range models {
			if strings.EqualFold(model.Name, modelName) {
				filtered = append(filtered, model)
			}
		}
		return filtered
	}

	return models
}

func validateModel(model ModelInfo, strict bool) []string {
	var issues []string

	// Check for common issues
	if model.PrimaryKey == "" {
		issues = append(issues, "Missing primary key definition")
	}

	if model.TableName == "" {
		issues = append(issues, "Missing table name")
	}

	if len(model.Attributes) == 0 {
		issues = append(issues, "No attributes defined")
	}

	// Strict validation
	if strict {
		if !model.Timestamps {
			issues = append(issues, "Timestamps not enabled (recommended)")
		}

		if !model.SoftDeletes {
			issues = append(issues, "Soft deletes not enabled (recommended)")
		}

		// Check for audit fields
		hasCreatedBy := false
		hasUpdatedBy := false
		for _, attr := range model.Attributes {
			if attr.Name == "created_by" {
				hasCreatedBy = true
			}
			if attr.Name == "updated_by" {
				hasUpdatedBy = true
			}
		}

		if !hasCreatedBy {
			issues = append(issues, "Missing created_by audit field")
		}
		if !hasUpdatedBy {
			issues = append(issues, "Missing updated_by audit field")
		}
	}

	return issues
}

func filterModelsByPattern(models []ModelInfo, pattern string) []ModelInfo {
	var filtered []ModelInfo
	for _, model := range models {
		if strings.Contains(strings.ToLower(model.Name), strings.ToLower(pattern)) {
			filtered = append(filtered, model)
		}
	}
	return filtered
}

func generateModelStats(modelName string, includeDatabase bool) (*ModelStats, error) {
	// In a real implementation, this would query the database
	stats := &ModelStats{
		TotalModels: 3,
		Models: map[string]ModelMetric{
			"User": {
				RecordCount:   1250,
				TableSize:     "2.5MB",
				LastModified:  time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04:05"),
				IsPrunable:    false,
				HasSoftDelete: true,
			},
			"Post": {
				RecordCount:   5420,
				TableSize:     "12.3MB",
				LastModified:  time.Now().Add(-30 * time.Minute).Format("2006-01-02 15:04:05"),
				IsPrunable:    false,
				HasSoftDelete: true,
			},
			"ActivityLog": {
				RecordCount:   45230,
				TableSize:     "89.7MB",
				LastModified:  time.Now().Add(-5 * time.Minute).Format("2006-01-02 15:04:05"),
				IsPrunable:    true,
				HasSoftDelete: false,
			},
		},
	}

	if modelName != "" {
		filteredModels := make(map[string]ModelMetric)
		if metric, exists := stats.Models[modelName]; exists {
			filteredModels[modelName] = metric
			stats.Models = filteredModels
			stats.TotalModels = 1
		} else {
			stats.Models = make(map[string]ModelMetric)
			stats.TotalModels = 0
		}
	}

	return stats, nil
}

func displayModelInfo(info *ModelInfo, showAttributes, showRelationships, showDatabase bool) {
	printInfo("Model Information:")
	printInfo(strings.Repeat("-", 60))

	fmt.Printf("Name: %s\n", info.Name)
	fmt.Printf("Package: %s\n", info.Package)
	fmt.Printf("Table: %s\n", info.TableName)
	fmt.Printf("Primary Key: %s\n", info.PrimaryKey)
	fmt.Printf("Prunable: %t\n", info.IsPrunable)
	if info.PruneAfter != "" {
		fmt.Printf("Prune After: %s\n", info.PruneAfter)
	}
	fmt.Printf("Soft Deletes: %t\n", info.SoftDeletes)
	fmt.Printf("Timestamps: %t\n", info.Timestamps)

	if showAttributes && len(info.Attributes) > 0 {
		fmt.Println("\nAttributes:")
		for _, attr := range info.Attributes {
			flags := []string{}
			if attr.Fillable {
				flags = append(flags, "fillable")
			}
			if attr.Hidden {
				flags = append(flags, "hidden")
			}
			if attr.Nullable {
				flags = append(flags, "nullable")
			}

			flagStr := ""
			if len(flags) > 0 {
				flagStr = fmt.Sprintf(" (%s)", strings.Join(flags, ", "))
			}

			fmt.Printf("  - %s: %s%s\n", attr.Name, attr.Type, flagStr)
		}
	}

	if showRelationships && len(info.Relationships) > 0 {
		fmt.Println("\nRelationships:")
		for _, rel := range info.Relationships {
			fmt.Printf("  - %s: %s -> %s\n", rel.Name, rel.Type, rel.RelatedModel)
		}
	}

	if showDatabase && info.DatabaseInfo != nil {
		fmt.Println("\nDatabase Information:")
		fmt.Printf("  Row Count: %d\n", info.DatabaseInfo.RowCount)
		fmt.Printf("  Table Size: %s\n", info.DatabaseInfo.TableSize)
		fmt.Printf("  Index Count: %d\n", info.DatabaseInfo.IndexCount)
		fmt.Printf("  Last Updated: %s\n", info.DatabaseInfo.LastUpdated)
	}
}

func displayModelList(models []ModelInfo, detailed bool) {
	printInfo("Registered Models:")
	printInfo(strings.Repeat("-", 80))

	for _, model := range models {
		fmt.Printf("Name: %s\n", model.Name)
		fmt.Printf("Table: %s\n", model.TableName)
		fmt.Printf("Package: %s\n", model.Package)

		if detailed {
			fmt.Printf("Primary Key: %s\n", model.PrimaryKey)
			fmt.Printf("Attributes: %d\n", len(model.Attributes))
			fmt.Printf("Relationships: %d\n", len(model.Relationships))
			fmt.Printf("Prunable: %t\n", model.IsPrunable)
			fmt.Printf("Soft Deletes: %t\n", model.SoftDeletes)
			fmt.Printf("Timestamps: %t\n", model.Timestamps)
		}

		fmt.Println(strings.Repeat("-", 80))
	}

	printSuccess(fmt.Sprintf("Listed %d models", len(models)))
}

func outputModelInfoAsJSON(info *ModelInfo, showAttributes, showRelationships, showDatabase bool) error {
	// In a real implementation, would use proper JSON marshaling
	fmt.Printf(`{
  "name": "%s",
  "package": "%s",
  "table_name": "%s",
  "primary_key": "%s",
  "is_prunable": %t,
  "soft_deletes": %t,
  "timestamps": %t`, info.Name, info.Package, info.TableName, info.PrimaryKey, info.IsPrunable, info.SoftDeletes, info.Timestamps)

	if showAttributes {
		fmt.Printf(`,
  "attributes": [`)
		for i, attr := range info.Attributes {
			fmt.Printf(`
    {
      "name": "%s",
      "type": "%s",
      "nullable": %t,
      "fillable": %t,
      "hidden": %t
    }`, attr.Name, attr.Type, attr.Nullable, attr.Fillable, attr.Hidden)
			if i < len(info.Attributes)-1 {
				fmt.Printf(",")
			}
		}
		fmt.Printf(`
  ]`)
	}

	fmt.Printf(`
}
`)
	return nil
}

func outputModelsAsJSON(models []ModelInfo, detailed bool) error {
	fmt.Println("[")
	for i, model := range models {
		fmt.Printf(`  {
    "name": "%s",
    "package": "%s",
    "table_name": "%s"`, model.Name, model.Package, model.TableName)

		if detailed {
			fmt.Printf(`,
    "primary_key": "%s",
    "is_prunable": %t,
    "soft_deletes": %t,
    "timestamps": %t`, model.PrimaryKey, model.IsPrunable, model.SoftDeletes, model.Timestamps)
		}

		fmt.Printf(`
  }`)
		if i < len(models)-1 {
			fmt.Printf(",")
		}
		fmt.Println()
	}
	fmt.Println("]")
	return nil
}

func outputModelStatsAsJSON(stats *ModelStats) error {
	fmt.Printf(`{
  "total_models": %d,
  "models": {`, stats.TotalModels)

	i := 0
	for name, metric := range stats.Models {
		fmt.Printf(`
    "%s": {
      "record_count": %d,
      "table_size": "%s",
      "last_modified": "%s",
      "is_prunable": %t,
      "has_soft_delete": %t
    }`, name, metric.RecordCount, metric.TableSize, metric.LastModified, metric.IsPrunable, metric.HasSoftDelete)

		if i < len(stats.Models)-1 {
			fmt.Printf(",")
		}
		i++
	}

	fmt.Printf(`
  }
}
`)
	return nil
}

func outputModelStatsAsCSV(stats *ModelStats) error {
	fmt.Println("Model,RecordCount,TableSize,LastModified,IsPrunable,HasSoftDelete")
	for name, metric := range stats.Models {
		fmt.Printf("%s,%d,%s,%s,%t,%t\n",
			name,
			metric.RecordCount,
			metric.TableSize,
			metric.LastModified,
			metric.IsPrunable,
			metric.HasSoftDelete)
	}
	return nil
}

func outputModelStatsAsTable(stats *ModelStats) error {
	printInfo("Model Statistics:")
	printInfo(strings.Repeat("-", 80))
	fmt.Printf("Total Models: %d\n\n", stats.TotalModels)

	fmt.Printf("%-15s %-12s %-12s %-20s %-10s %-12s\n",
		"Model", "Records", "Size", "Last Modified", "Prunable", "Soft Delete")
	fmt.Println(strings.Repeat("-", 80))

	for name, metric := range stats.Models {
		fmt.Printf("%-15s %-12d %-12s %-20s %-10t %-12t\n",
			name,
			metric.RecordCount,
			metric.TableSize,
			metric.LastModified,
			metric.IsPrunable,
			metric.HasSoftDelete)
	}

	return nil
}
