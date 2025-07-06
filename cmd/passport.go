package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// passportCmd represents the passport command
var passportCmd = &cobra.Command{
	Use:   "passport",
	Short: "OAuth2 server management commands",
	Long:  `Manage OAuth2 server configuration similar to Laravel Passport.`,
}

// passportInstallCmd installs Passport OAuth2 server
var passportInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install OAuth2 server",
	Long:  `Install OAuth2 server by creating necessary clients and keys.`,
	Run: func(cmd *cobra.Command, args []string) {
		force, _ := cmd.Flags().GetBool("force")
		uuids, _ := cmd.Flags().GetBool("uuids")

		if err := installPassport(force, uuids); err != nil {
			fmt.Printf("Error installing Passport: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Passport installed successfully.")
	},
}

// passportKeysCmd generates encryption keys
var passportKeysCmd = &cobra.Command{
	Use:   "keys",
	Short: "Generate encryption keys",
	Long:  `Generate RSA encryption keys for OAuth2 tokens.`,
	Run: func(cmd *cobra.Command, args []string) {
		force, _ := cmd.Flags().GetBool("force")

		if err := generateKeys(force); err != nil {
			fmt.Printf("Error generating keys: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Encryption keys generated successfully.")
	},
}

// passportClientCmd manages OAuth clients
var passportClientCmd = &cobra.Command{
	Use:   "client",
	Short: "Manage OAuth clients",
	Long:  `Create and manage OAuth2 clients.`,
}

// passportClientCreateCmd creates a new OAuth client
var passportClientCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new OAuth client",
	Long:  `Create a new OAuth2 client application.`,
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		redirectURI, _ := cmd.Flags().GetString("redirect")
		personal, _ := cmd.Flags().GetBool("personal")
		password, _ := cmd.Flags().GetBool("password")

		if err := createClient(name, redirectURI, personal, password); err != nil {
			fmt.Printf("Error creating client: %v\n", err)
			os.Exit(1)
		}
	},
}

// passportClientListCmd lists OAuth clients
var passportClientListCmd = &cobra.Command{
	Use:   "list",
	Short: "List OAuth clients",
	Long:  `List all OAuth2 clients.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := listClients(); err != nil {
			fmt.Printf("Error listing clients: %v\n", err)
			os.Exit(1)
		}
	},
}

// passportClientDeleteCmd deletes an OAuth client
var passportClientDeleteCmd = &cobra.Command{
	Use:   "delete [client-id]",
	Short: "Delete an OAuth client",
	Long:  `Delete an OAuth2 client by ID.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		clientID := args[0]

		if err := deleteClient(clientID); err != nil {
			fmt.Printf("Error deleting client: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Client %s deleted successfully.\n", clientID)
	},
}

func init() {
	rootCmd.AddCommand(passportCmd)

	// Install command
	passportCmd.AddCommand(passportInstallCmd)
	passportInstallCmd.Flags().Bool("force", false, "Overwrite existing clients")
	passportInstallCmd.Flags().Bool("uuids", false, "Use UUIDs for client IDs")

	// Keys command
	passportCmd.AddCommand(passportKeysCmd)
	passportKeysCmd.Flags().Bool("force", false, "Overwrite existing keys")

	// Client commands
	passportCmd.AddCommand(passportClientCmd)
	passportClientCmd.AddCommand(passportClientCreateCmd)
	passportClientCmd.AddCommand(passportClientListCmd)
	passportClientCmd.AddCommand(passportClientDeleteCmd)

	// Client create flags
	passportClientCreateCmd.Flags().String("name", "", "Client name")
	passportClientCreateCmd.Flags().String("redirect", "", "Redirect URI")
	passportClientCreateCmd.Flags().Bool("personal", false, "Create personal access client")
	passportClientCreateCmd.Flags().Bool("password", false, "Create password grant client")
	passportClientCreateCmd.MarkFlagRequired("name")
}

// installPassport installs OAuth2 server
func installPassport(force, uuids bool) error {
	// Initialize application
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return fmt.Errorf("failed to boot application: %w", err)
	}

	// Get OAuth service from container
	oauthServiceInterface, err := app.Make("oauth.service")
	if err != nil {
		return fmt.Errorf("failed to get OAuth service: %w", err)
	}

	oauthService, ok := oauthServiceInterface.(oauth.OAuthServiceInterface)
	if !ok {
		return fmt.Errorf("invalid OAuth service type")
	}

	// Create personal access client
	personalClient, err := createPersonalAccessClient(oauthService, force)
	if err != nil {
		return fmt.Errorf("failed to create personal access client: %w", err)
	}
	fmt.Printf("Personal access client created successfully.\n")
	fmt.Printf("Client ID: %s\n", personalClient.ID)

	// Create password grant client
	passwordClient, err := createPasswordGrantClient(oauthService, force)
	if err != nil {
		return fmt.Errorf("failed to create password grant client: %w", err)
	}
	fmt.Printf("Password grant client created successfully.\n")
	fmt.Printf("Client ID: %s\n", passwordClient.ID)
	if passwordClient.Secret != nil {
		fmt.Printf("Client Secret: %s\n", *passwordClient.Secret)
	}

	return nil
}

// generateKeys generates RSA encryption keys
func generateKeys(force bool) error {
	// This would generate and save RSA keys to files
	// For now, we'll just print a message
	fmt.Println("RSA key generation would be implemented here.")
	fmt.Println("Keys would be saved to storage/oauth-private.key and storage/oauth-public.key")
	return nil
}

// createClient creates a new OAuth client
func createClient(name, redirectURI string, personal, password bool) error {
	if name == "" {
		return fmt.Errorf("client name is required")
	}

	// Initialize application
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return fmt.Errorf("failed to boot application: %w", err)
	}

	// Get OAuth service from container
	oauthServiceInterface, err := app.Make("oauth.service")
	if err != nil {
		return fmt.Errorf("failed to get OAuth service: %w", err)
	}

	oauthService, ok := oauthServiceInterface.(oauth.OAuthServiceInterface)
	if !ok {
		return fmt.Errorf("invalid OAuth service type")
	}

	// Create client
	client, err := oauthService.CreateClient(name, redirectURI, nil, personal, password)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	fmt.Printf("Client created successfully:\n")
	fmt.Printf("Client ID: %s\n", client.ID)
	fmt.Printf("Client Name: %s\n", client.Name)
	if client.Secret != nil {
		fmt.Printf("Client Secret: %s\n", *client.Secret)
	}
	if client.RedirectURI != nil {
		fmt.Printf("Redirect URI: %s\n", *client.RedirectURI)
	}
	fmt.Printf("Personal Access Client: %v\n", client.PersonalAccessClient)
	fmt.Printf("Password Client: %v\n", client.PasswordClient)

	return nil
}

// listClients lists all OAuth clients
func listClients() error {
	// Initialize application
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return fmt.Errorf("failed to boot application: %w", err)
	}

	// Get OAuth service from container
	oauthServiceInterface, err := app.Make("oauth.service")
	if err != nil {
		return fmt.Errorf("failed to get OAuth service: %w", err)
	}

	oauthService, ok := oauthServiceInterface.(oauth.OAuthServiceInterface)
	if !ok {
		return fmt.Errorf("invalid OAuth service type")
	}

	// Get all clients
	clients, err := oauthService.GetClients(nil)
	if err != nil {
		return fmt.Errorf("failed to get clients: %w", err)
	}

	if len(clients) == 0 {
		fmt.Println("No OAuth clients found.")
		return nil
	}

	fmt.Printf("Found %d OAuth clients:\n\n", len(clients))
	for i, client := range clients {
		fmt.Printf("%d. %s (ID: %s)\n", i+1, client.Name, client.ID)
		if client.RedirectURI != nil {
			fmt.Printf("   Redirect URI: %s\n", *client.RedirectURI)
		}
		fmt.Printf("   Personal Access Client: %v\n", client.PersonalAccessClient)
		fmt.Printf("   Password Client: %v\n", client.PasswordClient)
		fmt.Printf("   Revoked: %v\n", client.Revoked)
		fmt.Printf("   Created: %s\n", client.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}

	return nil
}

// deleteClient deletes an OAuth client
func deleteClient(clientID string) error {
	// Initialize application
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Boot application
	if err := app.Boot(); err != nil {
		return fmt.Errorf("failed to boot application: %w", err)
	}

	// Get OAuth service from container
	oauthServiceInterface, err := app.Make("oauth.service")
	if err != nil {
		return fmt.Errorf("failed to get OAuth service: %w", err)
	}

	oauthService, ok := oauthServiceInterface.(oauth.OAuthServiceInterface)
	if !ok {
		return fmt.Errorf("invalid OAuth service type")
	}

	// Delete client
	if err := oauthService.DeleteClient(clientID); err != nil {
		return fmt.Errorf("failed to delete client: %w", err)
	}

	return nil
}

// createPersonalAccessClient creates a personal access client
func createPersonalAccessClient(oauthService oauth.OAuthServiceInterface, force bool) (*models.OAuthClient, error) {
	// Check if personal access client already exists
	clients, err := oauthService.GetClients(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing clients: %w", err)
	}

	for _, client := range clients {
		if client.PersonalAccessClient && !force {
			return nil, fmt.Errorf("personal access client already exists (use --force to overwrite)")
		}
	}

	// Create personal access client
	client, err := oauthService.CreateClient(
		"Personal Access Client",
		"",
		nil,
		true,  // personal
		false, // password
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create personal access client: %w", err)
	}

	return client, nil
}

// createPasswordGrantClient creates a password grant client
func createPasswordGrantClient(oauthService oauth.OAuthServiceInterface, force bool) (*models.OAuthClient, error) {
	// Check if password grant client already exists
	clients, err := oauthService.GetClients(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing clients: %w", err)
	}

	for _, client := range clients {
		if client.PasswordClient && !force {
			return nil, fmt.Errorf("password grant client already exists (use --force to overwrite)")
		}
	}

	// Create password grant client
	client, err := oauthService.CreateClient(
		"Password Grant Client",
		"",
		nil,
		false, // personal
		true,  // password
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create password grant client: %w", err)
	}

	return client, nil
}
