package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Sanctum command group
var sanctumCmd = &cobra.Command{
	Use:   "sanctum",
	Short: "Laravel Sanctum API token management",
	Long:  `Manage API tokens and authentication using Laravel Sanctum-like functionality.`,
}

// sanctum:install command
var sanctumInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install Sanctum authentication scaffolding",
	Long:  `Install Sanctum authentication scaffolding including migrations, middleware, and configuration.`,
	RunE:  runSanctumInstall,
}

// sanctum:publish command
var sanctumPublishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish Sanctum configuration and assets",
	Long:  `Publish Sanctum configuration files, migrations, and other assets.`,
	RunE:  runSanctumPublish,
}

// sanctum:prune-expired command
var sanctumPruneExpiredCmd = &cobra.Command{
	Use:   "prune-expired",
	Short: "Prune expired Sanctum tokens",
	Long:  `Remove expired personal access tokens from the database.`,
	RunE:  runSanctumPruneExpired,
}

// sanctum:tokens command
var sanctumTokensCmd = &cobra.Command{
	Use:   "tokens",
	Short: "Manage Sanctum tokens",
	Long:  `Manage personal access tokens for API authentication.`,
}

// sanctum:tokens:create command
var sanctumTokensCreateCmd = &cobra.Command{
	Use:   "create [user_email] [name]",
	Short: "Create a new personal access token",
	Long:  `Create a new personal access token for API authentication.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runSanctumTokensCreate,
}

// sanctum:tokens:list command
var sanctumTokensListCmd = &cobra.Command{
	Use:   "list",
	Short: "List personal access tokens",
	Long:  `List all personal access tokens with their status and usage.`,
	RunE:  runSanctumTokensList,
}

// sanctum:tokens:revoke command
var sanctumTokensRevokeCmd = &cobra.Command{
	Use:   "revoke [token_id]",
	Short: "Revoke a personal access token",
	Long:  `Revoke a specific personal access token by ID.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runSanctumTokensRevoke,
}

// sanctum:tokens:prune command
var sanctumTokensPruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Prune unused tokens",
	Long:  `Remove unused or old personal access tokens based on last usage.`,
	RunE:  runSanctumTokensPrune,
}

// sanctum:abilities command
var sanctumAbilitiesCmd = &cobra.Command{
	Use:   "abilities",
	Short: "Manage token abilities",
	Long:  `Manage token abilities and permissions for fine-grained access control.`,
}

// sanctum:abilities:list command
var sanctumAbilitiesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available abilities",
	Long:  `List all available token abilities and their descriptions.`,
	RunE:  runSanctumAbilitiesList,
}

// sanctum:abilities:create command
var sanctumAbilitiesCreateCmd = &cobra.Command{
	Use:   "create [name] [description]",
	Short: "Create a new token ability",
	Long:  `Create a new token ability for fine-grained access control.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runSanctumAbilitiesCreate,
}

// sanctum:stats command
var sanctumStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show Sanctum statistics",
	Long:  `Display statistics about tokens, usage, and authentication patterns.`,
	RunE:  runSanctumStats,
}

// sanctum:test command
var sanctumTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test Sanctum authentication",
	Long:  `Test Sanctum authentication by validating tokens and middleware.`,
	RunE:  runSanctumTest,
}

func init() {
	rootCmd.AddCommand(sanctumCmd)
	sanctumCmd.AddCommand(sanctumInstallCmd)
	sanctumCmd.AddCommand(sanctumPublishCmd)
	sanctumCmd.AddCommand(sanctumPruneExpiredCmd)
	sanctumCmd.AddCommand(sanctumTokensCmd)
	sanctumCmd.AddCommand(sanctumAbilitiesCmd)
	sanctumCmd.AddCommand(sanctumStatsCmd)
	sanctumCmd.AddCommand(sanctumTestCmd)

	// Token subcommands
	sanctumTokensCmd.AddCommand(sanctumTokensCreateCmd)
	sanctumTokensCmd.AddCommand(sanctumTokensListCmd)
	sanctumTokensCmd.AddCommand(sanctumTokensRevokeCmd)
	sanctumTokensCmd.AddCommand(sanctumTokensPruneCmd)

	// Abilities subcommands
	sanctumAbilitiesCmd.AddCommand(sanctumAbilitiesListCmd)
	sanctumAbilitiesCmd.AddCommand(sanctumAbilitiesCreateCmd)

	// Add flags for sanctum:install
	sanctumInstallCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")
	sanctumInstallCmd.Flags().BoolP("api-only", "a", false, "Install API-only configuration")
	sanctumInstallCmd.Flags().BoolP("spa", "s", false, "Install SPA configuration")

	// Add flags for sanctum:publish
	sanctumPublishCmd.Flags().StringP("tag", "t", "", "Specific tag to publish")
	sanctumPublishCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")

	// Add flags for sanctum:prune-expired
	sanctumPruneExpiredCmd.Flags().IntP("hours", "h", 24, "Hours after expiration to prune")
	sanctumPruneExpiredCmd.Flags().BoolP("dry-run", "d", false, "Show what would be pruned without actually pruning")

	// Add flags for sanctum:tokens:create
	sanctumTokensCreateCmd.Flags().StringSliceP("abilities", "a", []string{}, "Token abilities (comma-separated)")
	sanctumTokensCreateCmd.Flags().StringP("expires", "e", "", "Token expiration (e.g., '24h', '7d', '30d')")
	sanctumTokensCreateCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for sanctum:tokens:list
	sanctumTokensListCmd.Flags().StringP("user", "u", "", "Filter by user email")
	sanctumTokensListCmd.Flags().BoolP("active", "", false, "Show only active tokens")
	sanctumTokensListCmd.Flags().BoolP("expired", "", false, "Show only expired tokens")
	sanctumTokensListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for sanctum:tokens:prune
	sanctumTokensPruneCmd.Flags().IntP("days", "d", 30, "Days since last use to consider for pruning")
	sanctumTokensPruneCmd.Flags().BoolP("unused-only", "u", false, "Prune only never-used tokens")
	sanctumTokensPruneCmd.Flags().BoolP("dry-run", "", false, "Show what would be pruned")

	// Add flags for sanctum:stats
	sanctumStatsCmd.Flags().BoolP("detailed", "d", false, "Show detailed statistics")
	sanctumStatsCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for sanctum:test
	sanctumTestCmd.Flags().StringP("token", "t", "", "Specific token to test")
	sanctumTestCmd.Flags().StringP("url", "u", "/api/user", "Test endpoint URL")
}

func runSanctumInstall(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	apiOnly, _ := cmd.Flags().GetBool("api-only")
	spa, _ := cmd.Flags().GetBool("spa")

	if verbose {
		printInfo("Installing Sanctum authentication scaffolding...")
	}

	manager := NewSanctumManager()
	config := SanctumInstallConfig{
		Force:   force,
		APIOnly: apiOnly,
		SPA:     spa,
	}

	result, err := manager.Install(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to install Sanctum: %v", err))
		return err
	}

	displaySanctumInstallResult(result, verbose)
	return nil
}

func runSanctumPublish(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	tag, _ := cmd.Flags().GetString("tag")
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Publishing Sanctum assets...")
	}

	manager := NewSanctumManager()
	config := SanctumPublishConfig{
		Tag:   tag,
		Force: force,
	}

	result, err := manager.Publish(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to publish Sanctum assets: %v", err))
		return err
	}

	displaySanctumPublishResult(result, verbose)
	return nil
}

func runSanctumPruneExpired(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	hours, _ := cmd.Flags().GetInt("hours")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if verbose {
		printInfo("Pruning expired Sanctum tokens...")
	}

	manager := NewSanctumManager()
	config := SanctumPruneConfig{
		Hours:  hours,
		DryRun: dryRun,
	}

	result, err := manager.PruneExpired(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to prune expired tokens: %v", err))
		return err
	}

	if dryRun {
		fmt.Printf("Would prune %d expired tokens\n", result.Count)
	} else {
		fmt.Printf("Pruned %d expired tokens\n", result.Count)
	}

	if verbose && len(result.Details) > 0 {
		fmt.Println("\nPruned tokens:")
		for _, detail := range result.Details {
			fmt.Printf("  - %s (expired %v ago)\n", detail.Name, detail.ExpiredSince)
		}
	}

	return nil
}

func runSanctumTokensCreate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	userEmail := args[0]
	tokenName := args[1]
	abilities, _ := cmd.Flags().GetStringSlice("abilities")
	expires, _ := cmd.Flags().GetString("expires")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo(fmt.Sprintf("Creating token '%s' for user %s...", tokenName, userEmail))
	}

	manager := NewSanctumManager()
	config := SanctumTokenCreateConfig{
		UserEmail: userEmail,
		Name:      tokenName,
		Abilities: abilities,
		Expires:   expires,
	}

	token, err := manager.CreateToken(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to create token: %v", err))
		return err
	}

	if jsonOutput {
		return outputTokenAsJSON(token)
	}

	fmt.Printf("Token created successfully!\n\n")
	fmt.Printf("Token ID: %s\n", token.ID)
	fmt.Printf("Name: %s\n", token.Name)
	fmt.Printf("User: %s\n", token.UserEmail)
	fmt.Printf("Plain text token: %s\n", token.PlainTextToken)
	if len(token.Abilities) > 0 {
		fmt.Printf("Abilities: %s\n", strings.Join(token.Abilities, ", "))
	}
	if token.ExpiresAt != nil {
		fmt.Printf("Expires: %s\n", token.ExpiresAt.Format("2006-01-02 15:04:05"))
	}

	printWarning("Make sure to copy the plain text token now. You won't be able to see it again!")

	return nil
}

func runSanctumTokensList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	user, _ := cmd.Flags().GetString("user")
	active, _ := cmd.Flags().GetBool("active")
	expired, _ := cmd.Flags().GetBool("expired")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Listing Sanctum tokens...")
	}

	manager := NewSanctumManager()
	config := SanctumTokenListConfig{
		User:    user,
		Active:  active,
		Expired: expired,
	}

	tokens, err := manager.ListTokens(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to list tokens: %v", err))
		return err
	}

	if jsonOutput {
		return outputTokensAsJSON(tokens)
	}

	displaySanctumTokens(tokens, verbose)
	return nil
}

func runSanctumTokensRevoke(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	tokenID := args[0]

	if verbose {
		printInfo(fmt.Sprintf("Revoking token %s...", tokenID))
	}

	manager := NewSanctumManager()
	err := manager.RevokeToken(tokenID)
	if err != nil {
		printError(fmt.Sprintf("Failed to revoke token: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Token %s revoked successfully", tokenID))
	return nil
}

func runSanctumTokensPrune(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	days, _ := cmd.Flags().GetInt("days")
	unusedOnly, _ := cmd.Flags().GetBool("unused-only")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if verbose {
		printInfo("Pruning unused Sanctum tokens...")
	}

	manager := NewSanctumManager()
	config := SanctumTokenPruneConfig{
		Days:       days,
		UnusedOnly: unusedOnly,
		DryRun:     dryRun,
	}

	result, err := manager.PruneTokens(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to prune tokens: %v", err))
		return err
	}

	if dryRun {
		fmt.Printf("Would prune %d tokens\n", result.Count)
	} else {
		fmt.Printf("Pruned %d tokens\n", result.Count)
	}

	if verbose && len(result.Details) > 0 {
		fmt.Println("\nPruned tokens:")
		for _, detail := range result.Details {
			fmt.Printf("  - %s (last used %v ago)\n", detail.Name, detail.LastUsedSince)
		}
	}

	return nil
}

func runSanctumAbilitiesList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Listing Sanctum abilities...")
	}

	manager := NewSanctumManager()
	abilities, err := manager.ListAbilities()
	if err != nil {
		printError(fmt.Sprintf("Failed to list abilities: %v", err))
		return err
	}

	displaySanctumAbilities(abilities, verbose)
	return nil
}

func runSanctumAbilitiesCreate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	name := args[0]
	description := args[1]

	if verbose {
		printInfo(fmt.Sprintf("Creating ability '%s'...", name))
	}

	manager := NewSanctumManager()
	ability, err := manager.CreateAbility(name, description)
	if err != nil {
		printError(fmt.Sprintf("Failed to create ability: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Ability '%s' created successfully", ability.Name))
	if verbose {
		fmt.Printf("Description: %s\n", ability.Description)
		fmt.Printf("Created at: %s\n", ability.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	return nil
}

func runSanctumStats(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	detailed, _ := cmd.Flags().GetBool("detailed")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Gathering Sanctum statistics...")
	}

	manager := NewSanctumManager()
	stats, err := manager.GetStats(detailed)
	if err != nil {
		printError(fmt.Sprintf("Failed to get statistics: %v", err))
		return err
	}

	if jsonOutput {
		return outputStatsAsJSON(stats)
	}

	displaySanctumStats(stats, verbose)
	return nil
}

func runSanctumTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	token, _ := cmd.Flags().GetString("token")
	url, _ := cmd.Flags().GetString("url")

	if verbose {
		printInfo("Testing Sanctum authentication...")
	}

	manager := NewSanctumManager()
	config := SanctumTestConfig{
		Token: token,
		URL:   url,
	}

	result, err := manager.Test(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to test Sanctum: %v", err))
		return err
	}

	displaySanctumTestResult(result, verbose)
	return nil
}

// SanctumManager handles Sanctum operations
type SanctumManager struct{}

func NewSanctumManager() *SanctumManager {
	return &SanctumManager{}
}

// Configuration structs
type SanctumInstallConfig struct {
	Force   bool
	APIOnly bool
	SPA     bool
}

type SanctumPublishConfig struct {
	Tag   string
	Force bool
}

type SanctumPruneConfig struct {
	Hours  int
	DryRun bool
}

type SanctumTokenCreateConfig struct {
	UserEmail string
	Name      string
	Abilities []string
	Expires   string
}

type SanctumTokenListConfig struct {
	User    string
	Active  bool
	Expired bool
}

type SanctumTokenPruneConfig struct {
	Days       int
	UnusedOnly bool
	DryRun     bool
}

type SanctumTestConfig struct {
	Token string
	URL   string
}

// Result structs
type SanctumInstallResult struct {
	GeneratedFiles []string `json:"generated_files"`
	Migrations     []string `json:"migrations"`
	Configuration  string   `json:"configuration"`
}

type SanctumPublishResult struct {
	PublishedFiles []string `json:"published_files"`
	Tag            string   `json:"tag"`
}

type SanctumPruneResult struct {
	Count   int                  `json:"count"`
	Details []SanctumPruneDetail `json:"details"`
}

type SanctumPruneDetail struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	ExpiredSince  time.Duration `json:"expired_since"`
	LastUsedSince time.Duration `json:"last_used_since"`
}

type SanctumToken struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	UserID         string     `json:"user_id"`
	UserEmail      string     `json:"user_email"`
	Abilities      []string   `json:"abilities"`
	PlainTextToken string     `json:"plain_text_token,omitempty"`
	LastUsed       *time.Time `json:"last_used"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	Active         bool       `json:"active"`
}

type SanctumAbility struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type SanctumStats struct {
	TotalTokens     int               `json:"total_tokens"`
	ActiveTokens    int               `json:"active_tokens"`
	ExpiredTokens   int               `json:"expired_tokens"`
	UnusedTokens    int               `json:"unused_tokens"`
	TotalUsers      int               `json:"total_users"`
	UsersWithTokens int               `json:"users_with_tokens"`
	Abilities       []string          `json:"abilities"`
	UsageStats      map[string]int    `json:"usage_stats,omitempty"`
	TopUsers        []SanctumUserStat `json:"top_users,omitempty"`
}

type SanctumUserStat struct {
	Email      string     `json:"email"`
	TokenCount int        `json:"token_count"`
	LastUsed   *time.Time `json:"last_used"`
}

type SanctumTestResult struct {
	Success      bool                   `json:"success"`
	Token        string                 `json:"token,omitempty"`
	User         string                 `json:"user,omitempty"`
	Abilities    []string               `json:"abilities,omitempty"`
	ResponseTime time.Duration          `json:"response_time"`
	StatusCode   int                    `json:"status_code"`
	Error        string                 `json:"error,omitempty"`
	Details      map[string]interface{} `json:"details,omitempty"`
}

// Implementation methods
func (sm *SanctumManager) Install(config SanctumInstallConfig) (*SanctumInstallResult, error) {
	result := &SanctumInstallResult{
		GeneratedFiles: []string{},
		Migrations:     []string{},
	}

	// Create directories
	dirs := []string{
		"app/middleware",
		"config",
		"database/migrations",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate configuration
	configFile := "config/sanctum.go"
	if !config.Force {
		if _, err := os.Stat(configFile); err == nil {
			return nil, fmt.Errorf("configuration file already exists, use --force to overwrite")
		}
	}

	configContent := generateSanctumConfig(config)
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write configuration: %w", err)
	}
	result.GeneratedFiles = append(result.GeneratedFiles, configFile)

	// Generate middleware
	middlewareFile := "app/middleware/sanctum_middleware.go"
	middlewareContent := generateSanctumMiddleware(config)
	if err := os.WriteFile(middlewareFile, []byte(middlewareContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write middleware: %w", err)
	}
	result.GeneratedFiles = append(result.GeneratedFiles, middlewareFile)

	// Generate migration
	migrationFile := fmt.Sprintf("database/migrations/%s_create_personal_access_tokens_table.go",
		time.Now().Format("20060102150405"))
	migrationContent := generateSanctumMigration()
	if err := os.WriteFile(migrationFile, []byte(migrationContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write migration: %w", err)
	}
	result.Migrations = append(result.Migrations, migrationFile)

	if config.APIOnly {
		result.Configuration = "api-only"
	} else if config.SPA {
		result.Configuration = "spa"
	} else {
		result.Configuration = "default"
	}

	return result, nil
}

func (sm *SanctumManager) Publish(config SanctumPublishConfig) (*SanctumPublishResult, error) {
	result := &SanctumPublishResult{
		PublishedFiles: []string{},
		Tag:            config.Tag,
	}

	// Mock implementation - in real scenario, this would publish actual assets
	publishableFiles := map[string][]string{
		"config":     {"config/sanctum.go"},
		"migrations": {"database/migrations/create_personal_access_tokens_table.go"},
		"middleware": {"app/middleware/sanctum_middleware.go"},
	}

	if config.Tag == "" {
		// Publish all
		for _, files := range publishableFiles {
			result.PublishedFiles = append(result.PublishedFiles, files...)
		}
	} else {
		// Publish specific tag
		if files, exists := publishableFiles[config.Tag]; exists {
			result.PublishedFiles = append(result.PublishedFiles, files...)
		}
	}

	return result, nil
}

func (sm *SanctumManager) PruneExpired(config SanctumPruneConfig) (*SanctumPruneResult, error) {
	// Mock implementation
	result := &SanctumPruneResult{
		Count:   0,
		Details: []SanctumPruneDetail{},
	}

	// Simulate finding expired tokens
	expiredTokens := []SanctumPruneDetail{
		{
			ID:           "01HN5Q7J8K9L0M1N2O3P4Q5R6S",
			Name:         "mobile-app-token",
			ExpiredSince: time.Hour * 48,
		},
		{
			ID:           "01HN5Q7J8K9L0M1N2O3P4Q5R6T",
			Name:         "api-access-token",
			ExpiredSince: time.Hour * 72,
		},
	}

	cutoff := time.Duration(config.Hours) * time.Hour
	for _, token := range expiredTokens {
		if token.ExpiredSince > cutoff {
			result.Details = append(result.Details, token)
			result.Count++
		}
	}

	return result, nil
}

func (sm *SanctumManager) CreateToken(config SanctumTokenCreateConfig) (*SanctumToken, error) {
	// Mock implementation
	token := &SanctumToken{
		ID:             "01HN5Q7J8K9L0M1N2O3P4Q5R6U",
		Name:           config.Name,
		UserID:         "01HN5Q7J8K9L0M1N2O3P4Q5R6V",
		UserEmail:      config.UserEmail,
		Abilities:      config.Abilities,
		PlainTextToken: "1|abcdefghijklmnopqrstuvwxyz1234567890",
		CreatedAt:      time.Now(),
		Active:         true,
	}

	if config.Expires != "" {
		if duration, err := time.ParseDuration(config.Expires); err == nil {
			expiresAt := time.Now().Add(duration)
			token.ExpiresAt = &expiresAt
		}
	}

	return token, nil
}

func (sm *SanctumManager) ListTokens(config SanctumTokenListConfig) ([]*SanctumToken, error) {
	// Mock implementation
	now := time.Now()
	lastWeek := now.AddDate(0, 0, -7)

	tokens := []*SanctumToken{
		{
			ID:        "01HN5Q7J8K9L0M1N2O3P4Q5R6U",
			Name:      "mobile-app",
			UserEmail: "user@example.com",
			Abilities: []string{"read", "write"},
			LastUsed:  &lastWeek,
			CreatedAt: now.AddDate(0, 0, -30),
			Active:    true,
		},
		{
			ID:        "01HN5Q7J8K9L0M1N2O3P4Q5R6V",
			Name:      "api-access",
			UserEmail: "admin@example.com",
			Abilities: []string{"*"},
			LastUsed:  &now,
			CreatedAt: now.AddDate(0, 0, -7),
			Active:    true,
		},
	}

	// Apply filters
	var filtered []*SanctumToken
	for _, token := range tokens {
		if config.User != "" && token.UserEmail != config.User {
			continue
		}
		if config.Active && !token.Active {
			continue
		}
		if config.Expired && (token.ExpiresAt == nil || token.ExpiresAt.After(now)) {
			continue
		}
		filtered = append(filtered, token)
	}

	return filtered, nil
}

func (sm *SanctumManager) RevokeToken(tokenID string) error {
	// Mock implementation
	return nil
}

func (sm *SanctumManager) PruneTokens(config SanctumTokenPruneConfig) (*SanctumPruneResult, error) {
	// Mock implementation
	result := &SanctumPruneResult{
		Count: 2,
		Details: []SanctumPruneDetail{
			{
				ID:            "01HN5Q7J8K9L0M1N2O3P4Q5R6W",
				Name:          "old-token",
				LastUsedSince: time.Hour * 24 * 45,
			},
			{
				ID:            "01HN5Q7J8K9L0M1N2O3P4Q5R6X",
				Name:          "unused-token",
				LastUsedSince: time.Hour * 24 * 60,
			},
		},
	}

	return result, nil
}

func (sm *SanctumManager) ListAbilities() ([]*SanctumAbility, error) {
	// Mock implementation
	abilities := []*SanctumAbility{
		{
			Name:        "read",
			Description: "Read access to resources",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
		},
		{
			Name:        "write",
			Description: "Write access to resources",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
		},
		{
			Name:        "delete",
			Description: "Delete access to resources",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
		},
		{
			Name:        "*",
			Description: "Full access to all resources",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
		},
	}

	return abilities, nil
}

func (sm *SanctumManager) CreateAbility(name, description string) (*SanctumAbility, error) {
	// Mock implementation
	ability := &SanctumAbility{
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}

	return ability, nil
}

func (sm *SanctumManager) GetStats(detailed bool) (*SanctumStats, error) {
	// Mock implementation
	stats := &SanctumStats{
		TotalTokens:     25,
		ActiveTokens:    18,
		ExpiredTokens:   3,
		UnusedTokens:    4,
		TotalUsers:      12,
		UsersWithTokens: 8,
		Abilities:       []string{"read", "write", "delete", "*"},
	}

	if detailed {
		stats.UsageStats = map[string]int{
			"api_calls_today":     1250,
			"api_calls_this_week": 8500,
			"unique_users_today":  15,
		}
		stats.TopUsers = []SanctumUserStat{
			{
				Email:      "admin@example.com",
				TokenCount: 5,
				LastUsed:   &[]time.Time{time.Now()}[0],
			},
			{
				Email:      "user@example.com",
				TokenCount: 3,
				LastUsed:   &[]time.Time{time.Now().AddDate(0, 0, -1)}[0],
			},
		}
	}

	return stats, nil
}

func (sm *SanctumManager) Test(config SanctumTestConfig) (*SanctumTestResult, error) {
	// Mock implementation
	start := time.Now()

	result := &SanctumTestResult{
		Success:      true,
		Token:        config.Token,
		User:         "test@example.com",
		Abilities:    []string{"read", "write"},
		ResponseTime: time.Since(start),
		StatusCode:   200,
		Details: map[string]interface{}{
			"middleware": "working",
			"database":   "connected",
			"cache":      "available",
		},
	}

	return result, nil
}

// Display functions
func displaySanctumInstallResult(result *SanctumInstallResult, verbose bool) {
	printSuccess("Sanctum installed successfully!")

	if verbose {
		fmt.Printf("\nGenerated files:\n")
		for _, file := range result.GeneratedFiles {
			fmt.Printf("  ✓ %s\n", file)
		}

		if len(result.Migrations) > 0 {
			fmt.Printf("\nMigrations:\n")
			for _, migration := range result.Migrations {
				fmt.Printf("  ✓ %s\n", migration)
			}
		}

		fmt.Printf("\nConfiguration: %s\n", result.Configuration)
	}

	printInfo("Next steps:")
	printInfo("  1. Run migrations: ./golaravel migrate")
	printInfo("  2. Add Sanctum middleware to your routes")
	printInfo("  3. Configure CORS for SPA applications")
}

func displaySanctumPublishResult(result *SanctumPublishResult, verbose bool) {
	printSuccess("Sanctum assets published successfully!")

	if verbose && len(result.PublishedFiles) > 0 {
		fmt.Printf("\nPublished files:\n")
		for _, file := range result.PublishedFiles {
			fmt.Printf("  ✓ %s\n", file)
		}
	}
}

func displaySanctumTokens(tokens []*SanctumToken, verbose bool) {
	if len(tokens) == 0 {
		printWarning("No tokens found")
		return
	}

	fmt.Printf("Found %d token(s):\n\n", len(tokens))

	for _, token := range tokens {
		status := "🟢 Active"
		if !token.Active {
			status = "🔴 Inactive"
		} else if token.ExpiresAt != nil && token.ExpiresAt.Before(time.Now()) {
			status = "🟡 Expired"
		}

		fmt.Printf("  %s %s\n", status, token.Name)
		fmt.Printf("    ID: %s\n", token.ID)
		fmt.Printf("    User: %s\n", token.UserEmail)

		if len(token.Abilities) > 0 {
			fmt.Printf("    Abilities: %s\n", strings.Join(token.Abilities, ", "))
		}

		if token.LastUsed != nil {
			fmt.Printf("    Last used: %s\n", token.LastUsed.Format("2006-01-02 15:04:05"))
		}

		if token.ExpiresAt != nil {
			fmt.Printf("    Expires: %s\n", token.ExpiresAt.Format("2006-01-02 15:04:05"))
		}

		fmt.Printf("    Created: %s\n", token.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}
}

func displaySanctumAbilities(abilities []*SanctumAbility, verbose bool) {
	if len(abilities) == 0 {
		printWarning("No abilities found")
		return
	}

	fmt.Printf("Available abilities:\n\n")

	for _, ability := range abilities {
		fmt.Printf("  • %s\n", ability.Name)
		if verbose {
			fmt.Printf("    Description: %s\n", ability.Description)
			fmt.Printf("    Created: %s\n", ability.CreatedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	}
}

func displaySanctumStats(stats *SanctumStats, verbose bool) {
	fmt.Printf("📊 Sanctum Statistics\n")
	fmt.Printf("====================\n\n")

	fmt.Printf("Tokens:\n")
	fmt.Printf("  Total: %d\n", stats.TotalTokens)
	fmt.Printf("  Active: %d\n", stats.ActiveTokens)
	fmt.Printf("  Expired: %d\n", stats.ExpiredTokens)
	fmt.Printf("  Unused: %d\n", stats.UnusedTokens)
	fmt.Println()

	fmt.Printf("Users:\n")
	fmt.Printf("  Total: %d\n", stats.TotalUsers)
	fmt.Printf("  With tokens: %d\n", stats.UsersWithTokens)
	fmt.Println()

	fmt.Printf("Abilities: %s\n", strings.Join(stats.Abilities, ", "))

	if verbose && stats.UsageStats != nil {
		fmt.Printf("\nUsage Statistics:\n")
		for key, value := range stats.UsageStats {
			fmt.Printf("  %s: %d\n", strings.ReplaceAll(key, "_", " "), value)
		}
	}

	if verbose && len(stats.TopUsers) > 0 {
		fmt.Printf("\nTop Users:\n")
		for _, user := range stats.TopUsers {
			lastUsed := "Never"
			if user.LastUsed != nil {
				lastUsed = user.LastUsed.Format("2006-01-02 15:04:05")
			}
			fmt.Printf("  %s: %d tokens (last used: %s)\n", user.Email, user.TokenCount, lastUsed)
		}
	}
}

func displaySanctumTestResult(result *SanctumTestResult, verbose bool) {
	if result.Success {
		printSuccess("Sanctum authentication test passed!")
	} else {
		printError("Sanctum authentication test failed!")
	}

	fmt.Printf("\nTest Results:\n")
	fmt.Printf("  Status Code: %d\n", result.StatusCode)
	fmt.Printf("  Response Time: %v\n", result.ResponseTime)

	if result.User != "" {
		fmt.Printf("  User: %s\n", result.User)
	}

	if len(result.Abilities) > 0 {
		fmt.Printf("  Abilities: %s\n", strings.Join(result.Abilities, ", "))
	}

	if result.Error != "" {
		fmt.Printf("  Error: %s\n", result.Error)
	}

	if verbose && result.Details != nil {
		fmt.Printf("\nDetails:\n")
		for key, value := range result.Details {
			fmt.Printf("  %s: %v\n", key, value)
		}
	}
}

// Output functions
func outputTokenAsJSON(token *SanctumToken) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputTokensAsJSON(tokens []*SanctumToken) error {
	data, err := json.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputStatsAsJSON(stats *SanctumStats) error {
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// Helper functions to generate files
func generateSanctumConfig(config SanctumInstallConfig) string {
	return `package config

import "time"

// SanctumConfig represents Sanctum configuration
type SanctumConfig struct {
	// Stateful domains for SPA authentication
	StatefulDomains []string

	// Guard for Sanctum authentication
	Guard string

	// Token expiration time
	Expiration time.Duration

	// Middleware for Sanctum
	Middleware []string

	// Token prefix
	TokenPrefix string
}

// DefaultSanctumConfig returns default Sanctum configuration
func DefaultSanctumConfig() *SanctumConfig {
	return &SanctumConfig{
		StatefulDomains: []string{"localhost", "127.0.0.1"},
		Guard:          "sanctum",
		Expiration:     24 * time.Hour,
		Middleware:     []string{"auth:sanctum"},
		TokenPrefix:    "Bearer",
	}
}
`
}

func generateSanctumMiddleware(config SanctumInstallConfig) string {
	return `package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SanctumMiddleware provides API token authentication
func SanctumMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c.Request)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// Validate token (implement your token validation logic)
		user, err := validateSanctumToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user in context
		c.Set("user", user)
		c.Next()
	}
}

func extractToken(r *http.Request) string {
	bearerToken := r.Header.Get("Authorization")
	if bearerToken != "" && strings.HasPrefix(bearerToken, "Bearer ") {
		return strings.TrimPrefix(bearerToken, "Bearer ")
	}
	return ""
}

func validateSanctumToken(token string) (interface{}, error) {
	// Implement your token validation logic here
	// This should check the token against your database
	return nil, nil
}
`
}

func generateSanctumMigration() string {
	return `package migrations

import (
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

func CreatePersonalAccessTokensTable(db *gorm.DB) error {
	return db.Exec(` + "`" + `
		CREATE TABLE IF NOT EXISTS personal_access_tokens (
			id CHAR(26) PRIMARY KEY,
			tokenable_type VARCHAR(255) NOT NULL,
			tokenable_id CHAR(26) NOT NULL,
			name VARCHAR(255) NOT NULL,
			token VARCHAR(64) NOT NULL UNIQUE,
			abilities TEXT,
			last_used_at TIMESTAMP NULL,
			expires_at TIMESTAMP NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			INDEX idx_personal_access_tokens_tokenable (tokenable_type, tokenable_id),
			INDEX idx_personal_access_tokens_token (token)
		)
	` + "`" + `).Error
}

func DropPersonalAccessTokensTable(db *gorm.DB) error {
	return db.Exec("DROP TABLE IF EXISTS personal_access_tokens").Error
}
`
}
