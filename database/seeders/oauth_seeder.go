package seeders

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// OAuthSeeder handles seeding of OAuth clients and tokens
type OAuthSeeder struct {
	logger logger.Logger
}

// NewOAuthSeeder creates a new OAuth seeder
func NewOAuthSeeder(logger logger.Logger) *OAuthSeeder {
	return &OAuthSeeder{
		logger: logger,
	}
}

// Run executes the OAuth seeder
func (os *OAuthSeeder) Run(db *gorm.DB) error {
	os.logger.Info("Starting OAuth seeding...")

	// Get admin user for created_by field
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		return fmt.Errorf("admin user not found: %w", err)
	}

	// Create OAuth clients
	clients := []models.OAuthClient{
		{
			Name:                 "GoLaravel Web App",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "GoLaravel Mobile App",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "Personal Access Client",
			PersonalAccessClient: true,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "Password Grant Client",
			PersonalAccessClient: false,
			PasswordClient:       true,
			Revoked:              false,
		},
		{
			Name:                 "API Testing Client",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "Third Party Integration",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
	}

	var createdClients []models.OAuthClient

	for _, client := range clients {
		var existingClient models.OAuthClient
		err := db.Where("name = ?", client.Name).First(&existingClient).Error
		if err == nil {
			createdClients = append(createdClients, existingClient)
			continue // Client already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing OAuth client: %w", err)
		}

		client.ID = ulid.Make().String()
		client.CreatedBy = adminUser.ID
		client.UpdatedBy = adminUser.ID

		// Generate secret for non-personal clients
		if !client.PersonalAccessClient {
			secret := "secret-" + ulid.Make().String()[:16]
			client.Secret = &secret
		}

		// Set redirect URI for specific clients
		if client.Name == "GoLaravel Web App" {
			redirectURI := "http://localhost:3000/auth/callback"
			client.RedirectURI = &redirectURI
		} else if client.Name == "GoLaravel Mobile App" {
			redirectURI := "golaravel://auth/callback"
			client.RedirectURI = &redirectURI
		} else if client.Name == "Third Party Integration" {
			redirectURI := "https://example.com/oauth/callback"
			client.RedirectURI = &redirectURI
		}

		if err := db.Create(&client).Error; err != nil {
			return fmt.Errorf("failed to create OAuth client %s: %w", client.Name, err)
		}

		createdClients = append(createdClients, client)

		// Create personal access client record if needed
		if client.PersonalAccessClient {
			personalClient := models.OAuthPersonalAccessClient{
				ClientID: client.ID,
			}
			personalClient.ID = ulid.Make().String()
			personalClient.CreatedBy = adminUser.ID
			personalClient.UpdatedBy = adminUser.ID

			if err := db.Create(&personalClient).Error; err != nil {
				return fmt.Errorf("failed to create personal access client record: %w", err)
			}
		}

		os.logger.Info("OAuth client created successfully", logger.String("name", client.Name))
	}

	// Create sample access tokens for testing
	if err := os.createSampleTokens(db, createdClients); err != nil {
		return fmt.Errorf("failed to create sample tokens: %w", err)
	}

	os.logger.Info("OAuth seeding completed successfully")
	return nil
}

// createSampleTokens creates sample access tokens for testing
func (os *OAuthSeeder) createSampleTokens(db *gorm.DB, clients []models.OAuthClient) error {
	// Get admin user for token creation
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		os.logger.Info("Admin user not found, skipping token creation")
		return nil
	}

	// Find personal access client
	var personalClient models.OAuthClient
	found := false
	for _, client := range clients {
		if client.PersonalAccessClient {
			personalClient = client
			found = true
			break
		}
	}

	if !found {
		os.logger.Info("Personal access client not found, skipping token creation")
		return nil
	}

	// Create sample access tokens
	tokens := []models.OAuthAccessToken{
		{
			UserID:    &adminUser.ID,
			ClientID:  personalClient.ID,
			Name:      stringPtr("Admin Personal Token"),
			Scopes:    stringPtr("read write"),
			Revoked:   false,
			ExpiresAt: timePtr(time.Now().Add(365 * 24 * time.Hour)), // 1 year
		},
		{
			UserID:    &adminUser.ID,
			ClientID:  personalClient.ID,
			Name:      stringPtr("API Testing Token"),
			Scopes:    stringPtr("read"),
			Revoked:   false,
			ExpiresAt: timePtr(time.Now().Add(30 * 24 * time.Hour)), // 30 days
		},
		{
			UserID:    &adminUser.ID,
			ClientID:  personalClient.ID,
			Name:      stringPtr("Mobile App Token"),
			Scopes:    stringPtr("read write"),
			Revoked:   false,
			ExpiresAt: timePtr(time.Now().Add(90 * 24 * time.Hour)), // 90 days
		},
	}

	for _, token := range tokens {
		var existingToken models.OAuthAccessToken
		err := db.Where("name = ? AND user_id = ?", token.Name, token.UserID).First(&existingToken).Error
		if err == nil {
			continue // Token already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing access token: %w", err)
		}

		token.ID = ulid.Make().String()
		token.CreatedBy = adminUser.ID
		token.UpdatedBy = adminUser.ID

		if err := db.Create(&token).Error; err != nil {
			return fmt.Errorf("failed to create access token %s: %w", *token.Name, err)
		}

		// Create refresh token for the access token
		refreshToken := models.OAuthRefreshToken{
			AccessTokenID: token.ID,
			Revoked:       false,
			ExpiresAt:     timePtr(time.Now().Add(2 * 365 * 24 * time.Hour)), // 2 years
		}
		refreshToken.ID = ulid.Make().String()
		refreshToken.CreatedBy = adminUser.ID
		refreshToken.UpdatedBy = adminUser.ID

		if err := db.Create(&refreshToken).Error; err != nil {
			return fmt.Errorf("failed to create refresh token for %s: %w", *token.Name, err)
		}

		os.logger.Info("OAuth token created successfully", logger.String("name", *token.Name))
	}

	return nil
}

// Helper functions for pointer conversions
func stringPtr(s string) *string {
	return &s
}

func timePtr(t time.Time) *time.Time {
	return &t
}
