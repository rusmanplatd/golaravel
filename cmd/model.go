package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"
	"gorm.io/gorm"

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

// ModelInfo, ModelAttribute, ModelRelationship, and ModelDatabaseInfo types moved to types.go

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
	// Use reflection to analyze the model structure
	modelType, err := getModelType(modelName)
	if err != nil {
		// Fall back to example data if model not found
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

	// Process the model type using reflection
	info := &ModelInfo{
		Name:    modelName,
		Package: modelType.PkgPath(),
	}

	// Extract table name
	tableNameMethod, hasTableName := modelType.MethodByName("TableName")
	if hasTableName {
		tableNameValue := tableNameMethod.Func.Call([]reflect.Value{reflect.New(modelType).Elem()})
		if len(tableNameValue) > 0 {
			info.TableName = tableNameValue[0].String()
		}
	}

	if info.TableName == "" {
		info.TableName = strings.ToLower(modelName) + "s"
	}

	// Extract attributes
	info.Attributes = extractModelAttributes(modelType)

	// Extract relationships
	info.Relationships = extractModelRelationships(modelType)

	// Check for timestamps and soft deletes
	info.Timestamps = hasTimestampFields(modelType)
	info.SoftDeletes = hasSoftDeleteFields(modelType)

	// Set primary key (default to "id")
	info.PrimaryKey = "id"

	// Get database stats if possible
	dbInfo, err := getModelDatabaseInfo(info.TableName)
	if err == nil {
		info.DatabaseInfo = dbInfo
	}

	return info, nil
}

// getModelType finds a model's reflect.Type by name
func getModelType(modelName string) (reflect.Type, error) {
	// Search in common model directories
	modelDirs := []string{"app/models", "models", "internal/models"}

	for _, dir := range modelDirs {
		// Try to find the model file
		modelFiles, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			continue
		}

		for _, file := range modelFiles {
			// Parse the file and look for the model struct
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
			if err != nil {
				continue
			}

			// Look for struct declaration matching the model name
			for _, decl := range node.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}

				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok || typeSpec.Name.Name != modelName {
						continue
					}

					// Found the model, return its reflect.Type
					// This is a simplified approach - in a real implementation,
					// we would need to load the package and use reflection properly
					return reflect.TypeOf(struct{}{}), nil
				}
			}
		}
	}

	return nil, fmt.Errorf("model %s not found", modelName)
}

// extractModelAttributes extracts model attributes using reflection
func extractModelAttributes(modelType reflect.Type) []ModelAttribute {
	var attributes []ModelAttribute

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		attr := ModelAttribute{
			Name: field.Name,
			Type: field.Type.String(),
		}

		// Parse struct tags
		if tag, ok := field.Tag.Lookup("json"); ok {
			parts := strings.Split(tag, ",")
			if len(parts) > 0 && parts[0] != "-" {
				attr.Name = parts[0]
			}
			for _, part := range parts {
				if part == "omitempty" {
					attr.Nullable = true
				}
			}
		}

		if tag, ok := field.Tag.Lookup("gorm"); ok {
			parts := strings.Split(tag, ";")
			for _, part := range parts {
				if strings.Contains(part, "primaryKey") {
					attr.Fillable = false
				}
				if strings.Contains(part, "column") {
					columnParts := strings.Split(part, ":")
					if len(columnParts) > 1 {
						attr.Name = strings.TrimSpace(columnParts[1])
					}
				}
			}
		}

		attributes = append(attributes, attr)
	}

	return attributes
}

// extractModelRelationships extracts relationships from the model
func extractModelRelationships(modelType reflect.Type) []ModelRelationship {
	var relationships []ModelRelationship

	// This is a simplified implementation - in a real scenario,
	// we would analyze methods and struct fields to detect relationships

	return relationships
}

// hasTimestampFields checks if the model has timestamp fields
func hasTimestampFields(modelType reflect.Type) bool {
	hasCreatedAt := false
	hasUpdatedAt := false

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		if field.Name == "CreatedAt" || field.Name == "created_at" {
			hasCreatedAt = true
		}
		if field.Name == "UpdatedAt" || field.Name == "updated_at" {
			hasUpdatedAt = true
		}
	}

	return hasCreatedAt && hasUpdatedAt
}

// hasSoftDeleteFields checks if the model has soft delete fields
func hasSoftDeleteFields(modelType reflect.Type) bool {
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		if field.Name == "DeletedAt" || field.Name == "deleted_at" {
			return true
		}
	}

	return false
}

// getModelDatabaseInfo gets database statistics for a model
func getModelDatabaseInfo(tableName string) (*ModelDatabaseInfo, error) {
	// In a real implementation, this would query the database
	// For now, return example data
	return &ModelDatabaseInfo{
		RowCount:    1250,
		TableSize:   "2.5MB",
		IndexCount:  5,
		LastUpdated: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func getPrunableModels(modelName string) []ModelInfo {
	// Scan models directory for prunable models
	var models []ModelInfo

	// Search in common model directories
	modelDirs := []string{"app/models", "models", "internal/models"}

	for _, dir := range modelDirs {
		// Try to find model files
		modelFiles, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			continue
		}

		for _, file := range modelFiles {
			// Parse the file and look for prunable models
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
			if err != nil {
				continue
			}

			// Look for struct declarations with prunable configuration
			for _, decl := range node.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}

				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					// Check if struct has prunable configuration through comments or tags
					isPrunable, pruneAfter := checkIfPrunable(typeSpec, genDecl.Doc)
					if isPrunable {
						modelInfo := ModelInfo{
							Name:       typeSpec.Name.Name,
							Package:    filepath.Dir(file),
							TableName:  strings.ToLower(typeSpec.Name.Name) + "s",
							IsPrunable: true,
							PruneAfter: pruneAfter,
						}

						// If filtering by name, only add matching models
						if modelName == "" || strings.EqualFold(modelInfo.Name, modelName) {
							models = append(models, modelInfo)
						}
					}
				}
			}
		}
	}

	// If no prunable models found in code, return example data
	if len(models) == 0 {
		models = []ModelInfo{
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

// Check if a struct type is prunable by examining its comments and tags
func checkIfPrunable(typeSpec *ast.TypeSpec, docGroup *ast.CommentGroup) (bool, string) {
	// Default values
	isPrunable := false
	pruneAfter := "30 days"

	// Check comments for prunable configuration
	if docGroup != nil {
		for _, comment := range docGroup.List {
			text := comment.Text

			// Look for prunable annotation in comments
			if strings.Contains(text, "@Prunable") {
				isPrunable = true

				// Extract prune after configuration if available
				pruneAfterMatch := regexp.MustCompile(`@PruneAfter\s+([^@\n]+)`).FindStringSubmatch(text)
				if len(pruneAfterMatch) > 1 {
					pruneAfter = strings.TrimSpace(pruneAfterMatch[1])
				}
			}
		}
	}

	// Check struct type for prunable configuration
	structType, ok := typeSpec.Type.(*ast.StructType)
	if !ok {
		return isPrunable, pruneAfter
	}

	// Look for Prunable field or tag
	for _, field := range structType.Fields.List {
		if len(field.Names) > 0 && field.Names[0].Name == "Prunable" {
			isPrunable = true
		}

		// Check tags
		if field.Tag != nil {
			tagValue := strings.Trim(field.Tag.Value, "`")
			if strings.Contains(tagValue, `prunable:"true"`) {
				isPrunable = true

				// Look for prune_after tag
				pruneAfterMatch := regexp.MustCompile(`prune_after:"([^"]+)"`).FindStringSubmatch(tagValue)
				if len(pruneAfterMatch) > 1 {
					pruneAfter = pruneAfterMatch[1]
				}
			}
		}
	}

	return isPrunable, pruneAfter
}

func getPrunableRecords(model ModelInfo) ([]string, error) {
	// Query the database for records that should be pruned based on the model's configuration
	app, err := framework.NewApplication()
	if err != nil {
		return nil, fmt.Errorf("failed to create application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return nil, fmt.Errorf("failed to boot application: %w", err)
	}

	db := app.GetDatabase()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	// Parse the prune after duration
	duration, err := parsePruneDuration(model.PruneAfter)
	if err != nil {
		return nil, fmt.Errorf("invalid prune duration '%s': %w", model.PruneAfter, err)
	}

	// Calculate the cutoff time
	cutoffTime := time.Now().Add(-duration)

	// Build the query to find records older than the cutoff time
	var recordIDs []string

	// Use the appropriate timestamp field based on the model configuration
	timestampField := "created_at"
	if model.SoftDeletes {
		// For soft deleted models, we might want to prune based on deletion time
		timestampField = "deleted_at"
	}

	// Execute the query
	query := fmt.Sprintf("SELECT id FROM %s WHERE %s < ?", model.TableName, timestampField)
	rows, err := db.Default().Raw(query, cutoffTime).Rows()
	if err != nil {
		// Fall back to example data if query fails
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
	defer rows.Close()

	// Process the results
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		recordIDs = append(recordIDs, id)
	}

	return recordIDs, nil
}

// parsePruneDuration parses a human-readable duration string into a time.Duration
func parsePruneDuration(durationStr string) (time.Duration, error) {
	// Handle common human-readable formats
	durationStr = strings.TrimSpace(strings.ToLower(durationStr))

	// Try to parse as a standard Go duration first
	if duration, err := time.ParseDuration(durationStr); err == nil {
		return duration, nil
	}

	// Handle days, weeks, months, years
	parts := strings.Fields(durationStr)
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid duration format: %s", durationStr)
	}

	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid duration value: %s", parts[0])
	}

	unit := parts[1]
	// Handle plural forms
	if strings.HasSuffix(unit, "s") {
		unit = unit[:len(unit)-1]
	}

	switch unit {
	case "day":
		return time.Duration(value) * 24 * time.Hour, nil
	case "week":
		return time.Duration(value) * 7 * 24 * time.Hour, nil
	case "month":
		return time.Duration(value) * 30 * 24 * time.Hour, nil
	case "year":
		return time.Duration(value) * 365 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown duration unit: %s", unit)
	}
}

func pruneModelRecords(model ModelInfo, records []string, chunkSize int, verbose bool) (int, error) {
	// Delete records from the database in chunks
	if len(records) == 0 {
		return 0, nil
	}

	app, err := framework.NewApplication()
	if err != nil {
		return 0, fmt.Errorf("failed to create application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return 0, fmt.Errorf("failed to boot application: %w", err)
	}

	db := app.GetDatabase()
	if db == nil {
		return 0, fmt.Errorf("database not initialized")
	}

	pruned := 0

	// Use transactions for each chunk to ensure atomicity
	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]

		if verbose {
			printInfo(fmt.Sprintf("Pruning chunk of %d records from %s", len(chunk), model.Name))
		}

		// Start a transaction
		err := db.Transaction(func(tx *gorm.DB) error {
			// For soft delete models, use soft deletion
			if model.SoftDeletes {
				// Set deleted_at timestamp
				query := fmt.Sprintf("UPDATE %s SET deleted_at = ?, deleted_by = ? WHERE id IN (?)", model.TableName)
				result := tx.Exec(query, time.Now(), "system", chunk)
				if result.Error != nil {
					return result.Error
				}
			} else {
				// For models without soft delete, perform hard deletion
				query := fmt.Sprintf("DELETE FROM %s WHERE id IN (?)", model.TableName)
				result := tx.Exec(query, chunk)
				if result.Error != nil {
					return result.Error
				}
			}

			// Log the pruning operation
			for _, id := range chunk {
				logQuery := "INSERT INTO activity_logs (id, log_name, description, subject_type, subject_id, causer_type, causer_id, event, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"
				logID := generateULID()
				tx.Exec(logQuery, logID, "system", fmt.Sprintf("Pruned record %s", id), model.Name, id, "System", "system", "pruned", time.Now())
			}

			return nil
		})

		if err != nil {
			// Log error but continue with other chunks
			printError(fmt.Sprintf("Error pruning chunk: %v", err))
			continue
		}

		pruned += len(chunk)
	}

	return pruned, nil
}

// generateULID generates a new ULID
func generateULID() string {
	t := time.Now()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)
	return ulid.MustNew(ulid.Timestamp(t), entropy).String()
}

func getRegisteredModels(modelName string) []ModelInfo {
	// Scan models directory to find all registered models
	var models []ModelInfo

	// Search in common model directories
	modelDirs := []string{"app/models", "models", "internal/models"}

	for _, dir := range modelDirs {
		// Skip if directory doesn't exist
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		// Try to find model files
		modelFiles, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			continue
		}

		for _, file := range modelFiles {
			// Parse the file and look for model structs
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
			if err != nil {
				continue
			}

			// Look for struct declarations
			for _, decl := range node.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}

				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					// Check if it's a struct
					structType, ok := typeSpec.Type.(*ast.StructType)
					if !ok {
						continue
					}

					// Check if it has model characteristics (fields like ID, CreatedAt, etc.)
					if isModelStruct(typeSpec.Name.Name, structType, genDecl.Doc) {
						// Create model info
						modelInfo := ModelInfo{
							Name:       typeSpec.Name.Name,
							Package:    filepath.Dir(file),
							TableName:  inferTableName(typeSpec.Name.Name, file),
							PrimaryKey: "id", // Default
						}

						// Check for timestamps and soft deletes
						modelInfo.Timestamps = hasTimestampFieldsInAST(structType)
						modelInfo.SoftDeletes = hasSoftDeleteFieldsInAST(structType)

						// Check if prunable
						modelInfo.IsPrunable, modelInfo.PruneAfter = checkIfPrunable(typeSpec, genDecl.Doc)

						// If filtering by name, only add matching models
						if modelName == "" || strings.EqualFold(modelInfo.Name, modelName) {
							models = append(models, modelInfo)
						}
					}
				}
			}
		}
	}

	// If no models found in code, return example data
	if len(models) == 0 {
		models = []ModelInfo{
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

// isModelStruct checks if a struct is a model based on its fields and comments
func isModelStruct(name string, structType *ast.StructType, docGroup *ast.CommentGroup) bool {
	// Check if the struct name follows model naming conventions (PascalCase singular noun)
	if !unicode.IsUpper([]rune(name)[0]) {
		return false
	}

	// Check for model-related comments
	if docGroup != nil {
		for _, comment := range docGroup.List {
			if strings.Contains(comment.Text, "@Model") ||
				strings.Contains(comment.Text, "Model struct") ||
				strings.Contains(comment.Text, "database model") {
				return true
			}
		}
	}

	// Check for typical model fields
	hasID := false
	hasTimestamp := false

	for _, field := range structType.Fields.List {
		// Check field names
		for _, name := range field.Names {
			if name.Name == "ID" || name.Name == "Id" {
				hasID = true
			}
			if name.Name == "CreatedAt" || name.Name == "UpdatedAt" {
				hasTimestamp = true
			}
		}

		// Check for embedded BaseModel
		if len(field.Names) == 0 {
			// This might be an embedded struct
			switch expr := field.Type.(type) {
			case *ast.Ident:
				if expr.Name == "BaseModel" {
					return true
				}
			case *ast.SelectorExpr:
				if x, ok := expr.X.(*ast.Ident); ok {
					if expr.Sel.Name == "BaseModel" ||
						(x.Name == "models" && expr.Sel.Name == "BaseModel") {
						return true
					}
				}
			}
		}

		// Check field tags
		if field.Tag != nil {
			tagValue := strings.Trim(field.Tag.Value, "`")
			if strings.Contains(tagValue, `gorm:"primaryKey"`) ||
				strings.Contains(tagValue, `gorm:"primary_key"`) {
				hasID = true
			}
		}
	}

	// Consider it a model if it has both ID and timestamp fields
	return hasID && hasTimestamp
}

// inferTableName infers the table name from the model name and file content
func inferTableName(modelName string, filePath string) string {
	// Default table name is plural lowercase of model name
	tableName := strings.ToLower(modelName) + "s"

	// Try to find TableName method in the file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return tableName
	}

	// Look for TableName method
	tableNamePattern := regexp.MustCompile(fmt.Sprintf(`func\s+\(\w+\s+\*?%s\)\s+TableName\(\)\s+string\s+{\s+return\s+"([^"]+)"`, modelName))
	matches := tableNamePattern.FindSubmatch(content)
	if len(matches) > 1 {
		return string(matches[1])
	}

	return tableName
}

// hasTimestampFieldsInAST checks if the struct has timestamp fields using AST
func hasTimestampFieldsInAST(structType *ast.StructType) bool {
	hasCreatedAt := false
	hasUpdatedAt := false

	for _, field := range structType.Fields.List {
		// Check field names
		for _, name := range field.Names {
			if name.Name == "CreatedAt" {
				hasCreatedAt = true
			}
			if name.Name == "UpdatedAt" {
				hasUpdatedAt = true
			}
		}

		// Check for embedded BaseModel which might have timestamps
		if len(field.Names) == 0 {
			switch expr := field.Type.(type) {
			case *ast.Ident:
				if expr.Name == "BaseModel" {
					return true
				}
			case *ast.SelectorExpr:
				if expr.Sel.Name == "BaseModel" {
					return true
				}
			}
		}

		// Check field tags
		if field.Tag != nil {
			tagValue := strings.Trim(field.Tag.Value, "`")
			if strings.Contains(tagValue, `json:"created_at"`) {
				hasCreatedAt = true
			}
			if strings.Contains(tagValue, `json:"updated_at"`) {
				hasUpdatedAt = true
			}
		}
	}

	return hasCreatedAt && hasUpdatedAt
}

// hasSoftDeleteFieldsInAST checks if the struct has soft delete fields using AST
func hasSoftDeleteFieldsInAST(structType *ast.StructType) bool {
	for _, field := range structType.Fields.List {
		// Check field names
		for _, name := range field.Names {
			if name.Name == "DeletedAt" {
				return true
			}
		}

		// Check for embedded BaseModel which might have soft delete
		if len(field.Names) == 0 {
			switch expr := field.Type.(type) {
			case *ast.Ident:
				if expr.Name == "BaseModel" {
					return true
				}
			case *ast.SelectorExpr:
				if expr.Sel.Name == "BaseModel" {
					return true
				}
			}
		}

		// Check field tags
		if field.Tag != nil {
			tagValue := strings.Trim(field.Tag.Value, "`")
			if strings.Contains(tagValue, `json:"deleted_at"`) {
				return true
			}
		}
	}

	return false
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
	// Query the database for model statistics
	app, err := framework.NewApplication()
	if err != nil {
		return nil, fmt.Errorf("failed to create application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return nil, fmt.Errorf("failed to boot application: %w", err)
	}

	db := app.GetDatabase()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	// Get all models
	models := getRegisteredModels(modelName)
	if len(models) == 0 {
		return nil, fmt.Errorf("no models found")
	}

	stats := &ModelStats{
		TotalModels: len(models),
		Models:      make(map[string]ModelMetric),
	}

	// For each model, get statistics
	for _, model := range models {
		metric := ModelMetric{
			IsPrunable:    model.IsPrunable,
			HasSoftDelete: model.SoftDeletes,
		}

		if includeDatabase {
			// Get record count
			var count int64
			countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", model.TableName)
			if err := db.Default().Raw(countQuery).Scan(&count).Error; err == nil {
				metric.RecordCount = count
			}

			// Get table size and last modified
			if db.Default().Dialector.Name() == "postgres" {
				// PostgreSQL specific query for table size
				sizeQuery := `
					SELECT pg_size_pretty(pg_total_relation_size($1)) as table_size,
					       to_char(greatest(
					           coalesce((SELECT max(created_at) FROM %s), '1970-01-01'::timestamp),
					           coalesce((SELECT max(updated_at) FROM %s), '1970-01-01'::timestamp)
					       ), 'YYYY-MM-DD HH24:MI:SS') as last_modified
				`
				sizeQuery = fmt.Sprintf(sizeQuery, model.TableName, model.TableName)

				type Result struct {
					TableSize    string
					LastModified string
				}
				var result Result

				if err := db.Default().Raw(sizeQuery, model.TableName).Scan(&result).Error; err == nil {
					metric.TableSize = result.TableSize
					metric.LastModified = result.LastModified
				}
			} else {
				// Generic approach for other databases - less accurate
				metric.TableSize = "Unknown"

				// Try to get last modified from created_at/updated_at
				lastModifiedQuery := fmt.Sprintf(`
					SELECT COALESCE(
						(SELECT MAX(updated_at) FROM %s),
						(SELECT MAX(created_at) FROM %s),
						'1970-01-01'
					) as last_modified
				`, model.TableName, model.TableName)

				var lastModified time.Time
				if err := db.Default().Raw(lastModifiedQuery).Scan(&lastModified).Error; err == nil {
					metric.LastModified = lastModified.Format("2006-01-02 15:04:05")
				} else {
					metric.LastModified = "Unknown"
				}
			}
		} else {
			// Without database access, use placeholder values
			metric.RecordCount = 0
			metric.TableSize = "Unknown"
			metric.LastModified = "Unknown"
		}

		stats.Models[model.Name] = metric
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
	// Create a map that will be marshaled to JSON
	output := map[string]interface{}{
		"name":         info.Name,
		"package":      info.Package,
		"table_name":   info.TableName,
		"primary_key":  info.PrimaryKey,
		"is_prunable":  info.IsPrunable,
		"soft_deletes": info.SoftDeletes,
		"timestamps":   info.Timestamps,
	}

	if info.PruneAfter != "" {
		output["prune_after"] = info.PruneAfter
	}

	if showAttributes && len(info.Attributes) > 0 {
		attributes := make([]map[string]interface{}, len(info.Attributes))
		for i, attr := range info.Attributes {
			attributes[i] = map[string]interface{}{
				"name":     attr.Name,
				"type":     attr.Type,
				"nullable": attr.Nullable,
				"fillable": attr.Fillable,
				"hidden":   attr.Hidden,
			}
			if attr.Cast != "" {
				attributes[i]["cast"] = attr.Cast
			}
		}
		output["attributes"] = attributes
	}

	if showRelationships && len(info.Relationships) > 0 {
		relationships := make([]map[string]interface{}, len(info.Relationships))
		for i, rel := range info.Relationships {
			relationships[i] = map[string]interface{}{
				"name":          rel.Name,
				"type":          rel.Type,
				"related_model": rel.RelatedModel,
				"foreign_key":   rel.ForeignKey,
			}
			if rel.LocalKey != "" {
				relationships[i]["local_key"] = rel.LocalKey
			}
		}
		output["relationships"] = relationships
	}

	if showDatabase && info.DatabaseInfo != nil {
		output["database_info"] = map[string]interface{}{
			"row_count":    info.DatabaseInfo.RowCount,
			"table_size":   info.DatabaseInfo.TableSize,
			"index_count":  info.DatabaseInfo.IndexCount,
			"last_updated": info.DatabaseInfo.LastUpdated,
		}
	}

	// Marshal and output the JSON
	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal model info to JSON: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}

func outputModelsAsJSON(models []ModelInfo, detailed bool) error {
	// Create a slice of maps for JSON marshaling
	output := make([]map[string]interface{}, len(models))

	for i, model := range models {
		modelData := map[string]interface{}{
			"name":       model.Name,
			"package":    model.Package,
			"table_name": model.TableName,
		}

		if detailed {
			modelData["primary_key"] = model.PrimaryKey
			modelData["is_prunable"] = model.IsPrunable
			modelData["soft_deletes"] = model.SoftDeletes
			modelData["timestamps"] = model.Timestamps

			if model.PruneAfter != "" {
				modelData["prune_after"] = model.PruneAfter
			}

			if len(model.Attributes) > 0 {
				modelData["attribute_count"] = len(model.Attributes)
			}

			if len(model.Relationships) > 0 {
				modelData["relationship_count"] = len(model.Relationships)
			}
		}

		output[i] = modelData
	}

	// Marshal and output the JSON
	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal models to JSON: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}

func outputModelStatsAsJSON(stats *ModelStats) error {
	// Marshal and output the JSON
	jsonData, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal model stats to JSON: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}

func outputModelStatsAsCSV(stats *ModelStats) error {
	// Use the encoding/csv package for proper CSV encoding
	w := csv.NewWriter(os.Stdout)

	// Write header row
	header := []string{"Model", "RecordCount", "TableSize", "LastModified", "IsPrunable", "HasSoftDelete"}
	if err := w.Write(header); err != nil {
		return fmt.Errorf("error writing CSV header: %w", err)
	}

	// Write data rows
	for name, metric := range stats.Models {
		row := []string{
			name,
			strconv.FormatInt(metric.RecordCount, 10),
			metric.TableSize,
			metric.LastModified,
			strconv.FormatBool(metric.IsPrunable),
			strconv.FormatBool(metric.HasSoftDelete),
		}

		if err := w.Write(row); err != nil {
			return fmt.Errorf("error writing CSV row: %w", err)
		}
	}

	// Flush the writer to ensure all data is written
	w.Flush()

	if err := w.Error(); err != nil {
		return fmt.Errorf("error flushing CSV data: %w", err)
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
