package cmd

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var keyCmd = &cobra.Command{
	Use:   "key",
	Short: "Key management commands",
	Long:  `Commands for managing application keys.`,
}

var keyGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a new application key",
	Long:  `Generate a new application key for encryption.`,
	RunE:  runKeyGenerate,
}

func init() {
	keyCmd.AddCommand(keyGenerateCmd)
	keyGenerateCmd.Flags().BoolP("show", "s", false, "Display the key instead of updating .env file")
	keyGenerateCmd.Flags().BoolP("force", "f", false, "Force key generation even if one already exists")
}

func runKeyGenerate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	show, _ := cmd.Flags().GetBool("show")
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Generating application key...")
	}

	// Generate a new key
	key, err := generateKey()
	if err != nil {
		printError(fmt.Sprintf("Failed to generate key: %v", err))
		return err
	}

	encodedKey := "base64:" + base64.StdEncoding.EncodeToString(key)

	if show {
		// Just display the key
		fmt.Printf("Application key: %s\n", encodedKey)
		return nil
	}

	// Update .env file
	envFile := ".env"

	// Check if .env file exists
	if !checkFileExists(envFile) {
		// Create .env file from .env.example if it exists
		if checkFileExists(".env.example") {
			if err := copyFile(".env.example", envFile); err != nil {
				printError(fmt.Sprintf("Failed to create .env file: %v", err))
				return err
			}
			printInfo("Created .env file from .env.example")
		} else {
			// Create a basic .env file
			if err := createBasicEnvFile(envFile); err != nil {
				printError(fmt.Sprintf("Failed to create .env file: %v", err))
				return err
			}
			printInfo("Created basic .env file")
		}
	}

	// Update the key in .env file
	if err := updateEnvKey(envFile, encodedKey, force); err != nil {
		printError(fmt.Sprintf("Failed to update .env file: %v", err))
		return err
	}

	printSuccess("Application key generated successfully")

	if verbose {
		printInfo(fmt.Sprintf("Key: %s", encodedKey))
	}

	return nil
}

func generateKey() ([]byte, error) {
	// Generate a 32-byte (256-bit) key
	key := make([]byte, 32)
	_, err := rand.Read(key)
	return key, err
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func createBasicEnvFile(filename string) error {
	content := `APP_NAME=GoLaravel
APP_ENV=local
APP_DEBUG=true
APP_URL=http://localhost:8080
APP_PORT=8080
APP_KEY=

DB_CONNECTION=postgres
DB_HOST=localhost
DB_PORT=5432
DB_DATABASE=golaravel
DB_USERNAME=postgres
DB_PASSWORD=password
`
	return os.WriteFile(filename, []byte(content), 0644)
}

func updateEnvKey(filename, key string, force bool) error {
	// Read the file
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	content := string(data)
	lines := strings.Split(content, "\n")

	var updated bool
	var hasExistingKey bool

	// Update existing APP_KEY line or add new one
	for i, line := range lines {
		if strings.HasPrefix(line, "APP_KEY=") {
			hasExistingKey = true
			existingKey := strings.TrimPrefix(line, "APP_KEY=")

			// Check if key already exists and force is not set
			if existingKey != "" && !force {
				return fmt.Errorf("application key already exists. Use --force to overwrite")
			}

			lines[i] = "APP_KEY=" + key
			updated = true
			break
		}
	}

	// If no APP_KEY line found, add it
	if !hasExistingKey {
		lines = append(lines, "APP_KEY="+key)
		updated = true
	}

	if updated {
		// Write back to file
		newContent := strings.Join(lines, "\n")
		return os.WriteFile(filename, []byte(newContent), 0644)
	}

	return nil
}
