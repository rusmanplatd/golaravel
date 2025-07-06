package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"
)

var makeMigrationCmd = &cobra.Command{
	Use:   "migration [name]",
	Short: "Generate a migration file",
	Long:  "Generate a new database migration file with up and down methods.",
	Args:  cobra.ExactArgs(1),
	RunE:  runMakeMigration,
}

func init() {
	makeMigrationCmd.Flags().StringP("create", "c", "", "Create a new table")
	makeMigrationCmd.Flags().StringP("table", "t", "", "Specify the table name")
	makeCmd.AddCommand(makeMigrationCmd)
}

func runMakeMigration(cmd *cobra.Command, args []string) error {
	name := args[0]
	createTable, _ := cmd.Flags().GetString("create")
	tableName, _ := cmd.Flags().GetString("table")

	// Generate timestamp
	timestamp := time.Now().Format("20060102_150405")

	// Generate filename
	filename := fmt.Sprintf("%s_%s.sql", timestamp, strings.ToLower(strings.ReplaceAll(name, " ", "_")))

	// Determine migration type and generate appropriate template
	var migrationContent string
	if createTable != "" {
		migrationContent = generateCreateTableMigration(createTable)
	} else if tableName != "" {
		migrationContent = generateTableMigration(tableName, name)
	} else {
		migrationContent = generateBasicMigration(name)
	}

	// Ensure migrations directory exists
	migrationsDir := "database/migrations"
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}

	// Check if file already exists
	filePath := filepath.Join(migrationsDir, filename)
	if checkFileExists(filePath) {
		printError(fmt.Sprintf("Migration file %s already exists", filename))
		return fmt.Errorf("migration file already exists")
	}

	// Write migration file
	if err := os.WriteFile(filePath, []byte(migrationContent), 0644); err != nil {
		return fmt.Errorf("failed to write migration file: %w", err)
	}

	printSuccess(fmt.Sprintf("Generated migration: %s", filePath))
	return nil
}

func generateCreateTableMigration(tableName string) string {
	tmpl := `-- Create {{.TableName}} table
-- Up Migration
CREATE TABLE IF NOT EXISTS {{.TableName}} (
    id CHAR(26) PRIMARY KEY,
    -- Add your columns here
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26),
    deleted_at TIMESTAMP,
    deleted_by CHAR(26)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_{{.TableName}}_name ON {{.TableName}}(name);
CREATE INDEX IF NOT EXISTS idx_{{.TableName}}_is_active ON {{.TableName}}(is_active);
CREATE INDEX IF NOT EXISTS idx_{{.TableName}}_created_at ON {{.TableName}}(created_at);
CREATE INDEX IF NOT EXISTS idx_{{.TableName}}_deleted_at ON {{.TableName}}(deleted_at);

-- Add comments
COMMENT ON TABLE {{.TableName}} IS '{{.TableName}} table';
COMMENT ON COLUMN {{.TableName}}.id IS 'ULID primary key';
COMMENT ON COLUMN {{.TableName}}.name IS 'Name of the {{.TableName}}';
COMMENT ON COLUMN {{.TableName}}.description IS 'Description of the {{.TableName}}';
COMMENT ON COLUMN {{.TableName}}.is_active IS 'Whether the {{.TableName}} is active';
COMMENT ON COLUMN {{.TableName}}.created_at IS 'When the record was created';
COMMENT ON COLUMN {{.TableName}}.created_by IS 'Who created the record';
COMMENT ON COLUMN {{.TableName}}.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN {{.TableName}}.updated_by IS 'Who last updated the record';
COMMENT ON COLUMN {{.TableName}}.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN {{.TableName}}.deleted_by IS 'Who soft deleted the record';

-- Down Migration
-- DROP TABLE IF EXISTS {{.TableName}};
`

	t := template.Must(template.New("create_table").Parse(tmpl))
	var result strings.Builder
	t.Execute(&result, map[string]string{"TableName": tableName})
	return result.String()
}

func generateTableMigration(tableName, migrationName string) string {
	tmpl := `-- {{.MigrationName}} for {{.TableName}} table
-- Up Migration
-- Add your SQL statements here
-- Example:
-- ALTER TABLE {{.TableName}} ADD COLUMN new_column VARCHAR(255);
-- CREATE INDEX IF NOT EXISTS idx_{{.TableName}}_new_column ON {{.TableName}}(new_column);

-- Down Migration
-- Add your rollback SQL statements here
-- Example:
-- ALTER TABLE {{.TableName}} DROP COLUMN IF EXISTS new_column;
-- DROP INDEX IF EXISTS idx_{{.TableName}}_new_column;
`

	t := template.Must(template.New("table_migration").Parse(tmpl))
	var result strings.Builder
	t.Execute(&result, map[string]string{
		"TableName":     tableName,
		"MigrationName": migrationName,
	})
	return result.String()
}

func generateBasicMigration(migrationName string) string {
	tmpl := `-- {{.MigrationName}}
-- Up Migration
-- Add your SQL statements here

-- Down Migration
-- Add your rollback SQL statements here
`

	t := template.Must(template.New("basic_migration").Parse(tmpl))
	var result strings.Builder
	t.Execute(&result, map[string]string{"MigrationName": migrationName})
	return result.String()
}
