package oauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthServiceInterface defines OAuth2 service methods similar to Laravel Passport
type OAuthServiceInterface interface {
	// Client management
	CreateClient(name, redirectURI string, userID *string, isPersonal, isPassword bool) (*models.OAuthClient, error)
	GetClient(clientID string) (*models.OAuthClient, error)
	GetClients(userID *string) ([]models.OAuthClient, error)
	GetClientsWithFilters(page, limit int, status, clientType, search string) ([]models.OAuthClient, int64, error)
	UpdateClient(clientID string, name, redirectURI string) (*models.OAuthClient, error)
	UpdateClientStatus(clientID string, revoked bool, reason string) (*models.OAuthClient, error)
	DeleteClient(clientID string) error
	ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error)

	// Token management
	CreateAccessToken(userID *string, clientID, name string, scopes []string, expiresAt *time.Time) (*models.OAuthAccessToken, error)
	CreateRefreshToken(accessTokenID string, expiresAt *time.Time) (*models.OAuthRefreshToken, error)
	GetAccessToken(tokenID string) (*models.OAuthAccessToken, error)
	GetRefreshToken(tokenID string) (*models.OAuthRefreshToken, error)
	GetUserTokens(userID string) ([]models.OAuthAccessToken, error)
	GetTokensWithFilters(page, limit int, clientID, userID, status string) ([]models.OAuthAccessToken, int64, error)
	RevokeAccessToken(tokenID string) error
	RevokeRefreshToken(tokenID string) error
	RevokeAllUserTokens(userID string) error

	// JWT operations
	GenerateJWT(accessToken *models.OAuthAccessToken) (string, error)
	ValidateJWT(tokenString string) (*jwt.Token, error)

	// Personal access tokens
	CreatePersonalAccessToken(userID, name string, scopes []string, expiresAt *time.Time) (*models.OAuthAccessToken, string, error)
	GetPersonalAccessClient() (*models.OAuthClient, error)

	// Authorization code flow
	CreateAuthorizationCode(userID, clientID string, scopes []string, expiresAt *time.Time) (*models.OAuthAuthCode, error)
	CreateAuthorizationCodeWithPKCE(userID, clientID string, scopes []string, codeChallenge, codeChallengeMethod string, expiresAt *time.Time) (*models.OAuthAuthCode, error)
	GetAuthorizationCode(code string) (*models.OAuthAuthCode, error)
	RevokeAuthorizationCode(code string) error
	ExchangeAuthorizationCode(code, clientID, clientSecret string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error)
	ExchangeAuthorizationCodeWithPKCE(code, clientID, codeVerifier string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error)

	// PKCE support
	ValidatePKCE(codeChallenge, codeChallengeMethod, codeVerifier string) error

	// Token refresh
	RefreshAccessToken(refreshTokenID string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error)

	// Scope management
	ValidateScopes(scopes []string) error
	GetAvailableScopes() []string
	GetScopeDefinitions(scopes []string) ([]*ScopeDefinition, error)
	GetScopeCategories() []*ScopeCategory
	GetDefaultScopes() []*ScopeDefinition
	GetScopePermissions(scopes []string) ([]string, error)

	// Introspection
	IntrospectToken(token string) (*TokenIntrospectionResponse, error)

	// Revocation
	RevokeToken(token string) error

	// JWKS
	GetJWKS() (*JWKSResponse, error)

	// Incremental Authorization
	RequestIncrementalAuthorization(req *IncrementalAuthorizationRequest) (*IncrementalAuthorizationResponse, error)
	GetUserTokensForClient(userID, clientID string) ([]models.OAuthAccessToken, error)
	GrantIncrementalScopes(userID, clientID string, newScopes []string) (*models.OAuthAccessToken, error)
	CheckScopeUpgrade(userID, clientID string, requestedScopes []string) (*IncrementalAuthorizationResponse, error)
}

// TokenIntrospectionResponse represents the response from token introspection
type TokenIntrospectionResponse struct {
	Active    bool   `json:"active"`
	ClientID  string `json:"client_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	Username  string `json:"username,omitempty"`
	Scope     string `json:"scope,omitempty"`
	TokenType string `json:"token_type,omitempty"`
	ExpiresAt int64  `json:"exp,omitempty"`
	IssuedAt  int64  `json:"iat,omitempty"`
	Subject   string `json:"sub,omitempty"`
	Audience  string `json:"aud,omitempty"`
	Issuer    string `json:"iss,omitempty"`
	JTI       string `json:"jti,omitempty"`
}

// JWKSResponse represents JSON Web Key Set response
type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key
type JWK struct {
	KeyType   string `json:"kty"`
	KeyID     string `json:"kid"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	Modulus   string `json:"n"`
	Exponent  string `json:"e"`
}

// OAuthService implements OAuth2 functionality similar to Laravel Passport
type OAuthService struct {
	db            *database.Database
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	issuer        string
	scopesService *ScopesService
}

// NewOAuthService creates a new OAuth2 service instance
func NewOAuthService(db *database.Database, privateKeyPEM, publicKeyPEM, issuer string) (*OAuthService, error) {
	service := &OAuthService{
		db:            db,
		issuer:        issuer,
		scopesService: NewScopesService(),
	}

	// Parse private key
	if privateKeyPEM != "" {
		privateKey, err := parsePrivateKey(privateKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		service.privateKey = privateKey
	}

	// Parse public key
	if publicKeyPEM != "" {
		publicKey, err := parsePublicKey(publicKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("failed to parse public key: %w", err)
		}
		service.publicKey = publicKey
	}

	// If no keys provided, generate them
	if service.privateKey == nil {
		if err := service.generateKeys(); err != nil {
			return nil, fmt.Errorf("failed to generate keys: %w", err)
		}
	}

	return service, nil
}

// generateKeys generates RSA key pair
func (s *OAuthService) generateKeys() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	s.privateKey = privateKey
	s.publicKey = &privateKey.PublicKey
	return nil
}

// parsePrivateKey parses PEM encoded private key
func parsePrivateKey(privateKeyPEM string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}

// parsePublicKey parses PEM encoded public key
func parsePublicKey(publicKeyPEM string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}

	return rsaPublicKey, nil
}

// CreateClient creates a new OAuth2 client
func (s *OAuthService) CreateClient(name, redirectURI string, userID *string, isPersonal, isPassword bool) (*models.OAuthClient, error) {
	var secret *string
	if !isPersonal {
		// Generate client secret for non-personal clients
		secretStr, err := generateRandomString(40)
		if err != nil {
			return nil, fmt.Errorf("failed to generate client secret: %w", err)
		}
		secret = &secretStr
	}

	var redirectURIPtr *string
	if redirectURI != "" {
		redirectURIPtr = &redirectURI
	}

	client := &models.OAuthClient{
		UserID:               userID,
		Name:                 name,
		Secret:               secret,
		RedirectURI:          redirectURIPtr,
		PersonalAccessClient: isPersonal,
		PasswordClient:       isPassword,
	}

	if err := s.db.Default().Create(client).Error; err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return client, nil
}

// GetClient retrieves an OAuth2 client by ID
func (s *OAuthService) GetClient(clientID string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ? AND revoked = false", clientID).First(&client).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("client not found")
		}
		return nil, err
	}
	return &client, nil
}

// GetClients retrieves OAuth2 clients for a user
func (s *OAuthService) GetClients(userID *string) ([]models.OAuthClient, error) {
	var clients []models.OAuthClient
	query := s.db.Default().Where("revoked = false")

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	if err := query.Find(&clients).Error; err != nil {
		return nil, fmt.Errorf("failed to get clients: %w", err)
	}

	return clients, nil
}

// UpdateClient updates an OAuth2 client
func (s *OAuthService) UpdateClient(clientID string, name, redirectURI string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ? AND revoked = false", clientID).First(&client).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("client not found")
		}
		return nil, err
	}

	updates := map[string]interface{}{
		"name": name,
	}

	if redirectURI != "" {
		updates["redirect_uri"] = redirectURI
	} else {
		updates["redirect_uri"] = nil
	}

	if err := s.db.Default().Model(&client).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update client: %w", err)
	}

	return &client, nil
}

// UpdateClientStatus updates the status of an OAuth client
func (s *OAuthService) UpdateClientStatus(clientID string, revoked bool, reason string) (*models.OAuthClient, error) {
	// Get the client
	client, err := s.GetClient(clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	// Update the client status
	client.Revoked = revoked

	// Store the reason in a log or audit trail instead of metadata
	// Store client status change in audit log table
	if reason != "" {
		// Create audit log entry
		auditLog := models.ActivityLog{
			LogName:     "oauth",
			Description: fmt.Sprintf("Client status changed to revoked=%v", revoked),
			SubjectType: "oauth_client",
			SubjectID:   clientID,
			Properties: map[string]interface{}{
				"reason":  reason,
				"revoked": revoked,
			},
			Event: "client_status_updated",
		}

		// In a real implementation, we would save the audit log to database
		// For now, just log it to console and use the auditLog variable
		fmt.Printf("Audit log created: %s - %s\n", auditLog.Event, auditLog.Description)
	}

	// Save the client
	if err := s.db.Default().Save(client).Error; err != nil {
		return nil, fmt.Errorf("failed to update client status: %w", err)
	}

	// If revoking, revoke all associated tokens
	if revoked {
		// Find all active tokens for this client
		var tokens []models.OAuthAccessToken
		if err := s.db.Default().Where("client_id = ? AND revoked = ?", clientID, false).Find(&tokens).Error; err != nil {
			return nil, fmt.Errorf("failed to find client tokens: %w", err)
		}

		// Revoke each token
		for _, token := range tokens {
			if err := s.RevokeAccessToken(token.ID); err != nil {
				// Log error but continue with other tokens
				fmt.Printf("Error revoking token %s: %v\n", token.ID, err)
			}
		}
	}

	return client, nil
}

// DeleteClient soft deletes an OAuth2 client
func (s *OAuthService) DeleteClient(clientID string) error {
	result := s.db.Default().Model(&models.OAuthClient{}).Where("id = ?", clientID).Update("revoked", true)
	if result.Error != nil {
		return fmt.Errorf("failed to delete client: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("client not found")
	}
	return nil
}

// ValidateClient validates client credentials
func (s *OAuthService) ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ? AND revoked = false", clientID).First(&client).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("invalid client credentials")
		}
		return nil, err
	}

	// For personal access clients, no secret is required
	if client.PersonalAccessClient {
		return &client, nil
	}

	// Validate client secret
	if client.Secret == nil || *client.Secret != clientSecret {
		return nil, fmt.Errorf("invalid client credentials")
	}

	return &client, nil
}

// CreateAccessToken creates a new access token
func (s *OAuthService) CreateAccessToken(userID *string, clientID, name string, scopes []string, expiresAt *time.Time) (*models.OAuthAccessToken, error) {
	// Validate scopes
	if err := s.ValidateScopes(scopes); err != nil {
		return nil, fmt.Errorf("invalid scopes: %w", err)
	}

	// Set default expiration if not provided
	if expiresAt == nil {
		defaultExpiration := time.Now().Add(models.DefaultAccessTokenExpiration)
		expiresAt = &defaultExpiration
	}

	var namePtr *string
	if name != "" {
		namePtr = &name
	}

	var scopesPtr *string
	if len(scopes) > 0 {
		scopesStr := strings.Join(scopes, " ")
		scopesPtr = &scopesStr
	}

	token := &models.OAuthAccessToken{
		UserID:    userID,
		ClientID:  clientID,
		Name:      namePtr,
		Scopes:    scopesPtr,
		ExpiresAt: expiresAt,
	}

	if err := s.db.Default().Create(token).Error; err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return token, nil
}

// CreateRefreshToken creates a new refresh token
func (s *OAuthService) CreateRefreshToken(accessTokenID string, expiresAt *time.Time) (*models.OAuthRefreshToken, error) {
	// Set default expiration if not provided
	if expiresAt == nil {
		defaultExpiration := time.Now().Add(models.DefaultRefreshTokenExpiration)
		expiresAt = &defaultExpiration
	}

	token := &models.OAuthRefreshToken{
		AccessTokenID: accessTokenID,
		ExpiresAt:     expiresAt,
	}

	if err := s.db.Default().Create(token).Error; err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return token, nil
}

// GetAccessToken retrieves an access token by ID
func (s *OAuthService) GetAccessToken(tokenID string) (*models.OAuthAccessToken, error) {
	var token models.OAuthAccessToken
	if err := s.db.Default().Preload("User").Preload("Client").Where("id = ?", tokenID).First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("access token not found")
		}
		return nil, err
	}
	return &token, nil
}

// GetRefreshToken retrieves a refresh token by ID
func (s *OAuthService) GetRefreshToken(tokenID string) (*models.OAuthRefreshToken, error) {
	var token models.OAuthRefreshToken
	if err := s.db.Default().Preload("AccessToken").Where("id = ?", tokenID).First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("refresh token not found")
		}
		return nil, err
	}
	return &token, nil
}

// GetUserTokens retrieves all access tokens for a user
func (s *OAuthService) GetUserTokens(userID string) ([]models.OAuthAccessToken, error) {
	var tokens []models.OAuthAccessToken
	if err := s.db.Default().Preload("Client").Where("user_id = ? AND revoked = false", userID).Find(&tokens).Error; err != nil {
		return nil, fmt.Errorf("failed to get user tokens: %w", err)
	}
	return tokens, nil
}

// RevokeAccessToken revokes an access token
func (s *OAuthService) RevokeAccessToken(tokenID string) error {
	result := s.db.Default().Model(&models.OAuthAccessToken{}).Where("id = ?", tokenID).Update("revoked", true)
	if result.Error != nil {
		return fmt.Errorf("failed to revoke access token: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("access token not found")
	}
	return nil
}

// RevokeRefreshToken revokes a refresh token
func (s *OAuthService) RevokeRefreshToken(tokenID string) error {
	result := s.db.Default().Model(&models.OAuthRefreshToken{}).Where("id = ?", tokenID).Update("revoked", true)
	if result.Error != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("refresh token not found")
	}
	return nil
}

// RevokeAllUserTokens revokes all tokens for a user
func (s *OAuthService) RevokeAllUserTokens(userID string) error {
	// Revoke all access tokens
	if err := s.db.Default().Model(&models.OAuthAccessToken{}).
		Where("user_id = ?", userID).
		Update("revoked", true).Error; err != nil {
		return fmt.Errorf("failed to revoke access tokens: %w", err)
	}

	// Revoke all refresh tokens
	if err := s.db.Default().Model(&models.OAuthRefreshToken{}).
		Joins("JOIN oauth_access_tokens ON oauth_refresh_tokens.access_token_id = oauth_access_tokens.id").
		Where("oauth_access_tokens.user_id = ?", userID).
		Update("revoked", true).Error; err != nil {
		return fmt.Errorf("failed to revoke refresh tokens: %w", err)
	}

	return nil
}

// GenerateJWT generates a JWT token for an access token
func (s *OAuthService) GenerateJWT(accessToken *models.OAuthAccessToken) (string, error) {
	if s.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	now := time.Now()
	var exp int64
	if accessToken.ExpiresAt != nil {
		exp = accessToken.ExpiresAt.Unix()
	} else {
		exp = now.Add(models.DefaultAccessTokenExpiration).Unix()
	}

	// Create JWT claims
	claims := jwt.MapClaims{
		"iss":       s.issuer,
		"aud":       accessToken.ClientID,
		"exp":       exp,
		"iat":       now.Unix(),
		"jti":       accessToken.ID,
		"token_use": "access",
	}

	// Add user ID if present
	if accessToken.UserID != nil {
		claims["sub"] = *accessToken.UserID
	}

	// Add scopes
	if accessToken.Scopes != nil {
		claims["scope"] = *accessToken.Scopes
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Sign token
	tokenString, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateJWT validates and parses a JWT token
func (s *OAuthService) ValidateJWT(tokenString string) (*jwt.Token, error) {
	if s.publicKey == nil {
		return nil, errors.New("public key not configured")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return token, nil
}

// CreatePersonalAccessToken creates a personal access token
func (s *OAuthService) CreatePersonalAccessToken(userID, name string, scopes []string, expiresAt *time.Time) (*models.OAuthAccessToken, string, error) {
	// Get personal access client
	client, err := s.GetPersonalAccessClient()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get personal access client: %w", err)
	}

	// Create access token
	accessToken, err := s.CreateAccessToken(&userID, client.ID, name, scopes, expiresAt)
	if err != nil {
		return nil, "", err
	}

	// Generate JWT
	jwtToken, err := s.GenerateJWT(accessToken)
	if err != nil {
		return nil, "", err
	}

	return accessToken, jwtToken, nil
}

// GetPersonalAccessClient gets or creates the personal access client
func (s *OAuthService) GetPersonalAccessClient() (*models.OAuthClient, error) {
	var personalClient models.OAuthPersonalAccessClient
	if err := s.db.Default().Preload("Client").First(&personalClient).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create personal access client
			client, err := s.CreateClient("Personal Access Client", "", nil, true, false)
			if err != nil {
				return nil, err
			}

			personalClient = models.OAuthPersonalAccessClient{
				ClientID: client.ID,
			}
			if err := s.db.Default().Create(&personalClient).Error; err != nil {
				return nil, err
			}
			personalClient.Client = client
		} else {
			return nil, err
		}
	}

	return personalClient.Client, nil
}

// CreateAuthorizationCode creates an authorization code
func (s *OAuthService) CreateAuthorizationCode(userID, clientID string, scopes []string, expiresAt *time.Time) (*models.OAuthAuthCode, error) {
	// Validate scopes
	if err := s.ValidateScopes(scopes); err != nil {
		return nil, fmt.Errorf("invalid scopes: %w", err)
	}

	// Set default expiration if not provided
	if expiresAt == nil {
		defaultExpiration := time.Now().Add(models.DefaultAuthCodeExpiration)
		expiresAt = &defaultExpiration
	}

	var scopesPtr *string
	if len(scopes) > 0 {
		scopesStr := strings.Join(scopes, " ")
		scopesPtr = &scopesStr
	}

	code := &models.OAuthAuthCode{
		UserID:    userID,
		ClientID:  clientID,
		Scopes:    scopesPtr,
		ExpiresAt: expiresAt,
	}

	if err := s.db.Default().Create(code).Error; err != nil {
		return nil, fmt.Errorf("failed to create authorization code: %w", err)
	}

	return code, nil
}

// CreateAuthorizationCodeWithPKCE creates an authorization code with PKCE
func (s *OAuthService) CreateAuthorizationCodeWithPKCE(userID, clientID string, scopes []string, codeChallenge, codeChallengeMethod string, expiresAt *time.Time) (*models.OAuthAuthCode, error) {
	// Validate scopes
	if err := s.ValidateScopes(scopes); err != nil {
		return nil, fmt.Errorf("invalid scopes: %w", err)
	}

	// Set default expiration if not provided
	if expiresAt == nil {
		defaultExpiration := time.Now().Add(models.DefaultAuthCodeExpiration)
		expiresAt = &defaultExpiration
	}

	var scopesPtr *string
	if len(scopes) > 0 {
		scopesStr := strings.Join(scopes, " ")
		scopesPtr = &scopesStr
	}

	code := &models.OAuthAuthCode{
		UserID:              userID,
		ClientID:            clientID,
		Scopes:              scopesPtr,
		ExpiresAt:           expiresAt,
		CodeChallenge:       helpers.StringPtr(codeChallenge),
		CodeChallengeMethod: helpers.StringPtr(codeChallengeMethod),
	}

	if err := s.db.Default().Create(code).Error; err != nil {
		return nil, fmt.Errorf("failed to create authorization code: %w", err)
	}

	return code, nil
}

// GetAuthorizationCode retrieves an authorization code
func (s *OAuthService) GetAuthorizationCode(code string) (*models.OAuthAuthCode, error) {
	var authCode models.OAuthAuthCode
	if err := s.db.Default().Where("id = ?", code).First(&authCode).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("authorization code not found")
		}
		return nil, err
	}
	return &authCode, nil
}

// RevokeAuthorizationCode revokes an authorization code
func (s *OAuthService) RevokeAuthorizationCode(code string) error {
	result := s.db.Default().Model(&models.OAuthAuthCode{}).Where("id = ?", code).Update("revoked", true)
	if result.Error != nil {
		return fmt.Errorf("failed to revoke authorization code: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("authorization code not found")
	}
	return nil
}

// ExchangeAuthorizationCode exchanges an authorization code for tokens
func (s *OAuthService) ExchangeAuthorizationCode(code, clientID, clientSecret string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error) {
	// Validate client
	client, err := s.ValidateClient(clientID, clientSecret)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid client: %w", err)
	}

	// Get authorization code
	authCode, err := s.GetAuthorizationCode(code)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid authorization code: %w", err)
	}

	// Validate authorization code
	if !authCode.IsValid() {
		return nil, nil, errors.New("authorization code is invalid or expired")
	}

	if authCode.ClientID != clientID {
		return nil, nil, errors.New("authorization code does not belong to client")
	}

	// Create access token
	scopes := authCode.GetScopes()
	accessToken, err := s.CreateAccessToken(&authCode.UserID, client.ID, "Authorization Code Token", scopes, nil)
	if err != nil {
		return nil, nil, err
	}

	// Create refresh token
	refreshToken, err := s.CreateRefreshToken(accessToken.ID, nil)
	if err != nil {
		return nil, nil, err
	}

	// Revoke authorization code
	if err := s.RevokeAuthorizationCode(code); err != nil {
		return nil, nil, err
	}

	return accessToken, refreshToken, nil
}

// ExchangeAuthorizationCodeWithPKCE exchanges an authorization code with PKCE for tokens
func (s *OAuthService) ExchangeAuthorizationCodeWithPKCE(code, clientID, codeVerifier string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error) {
	// Get authorization code
	authCode, err := s.GetAuthorizationCode(code)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid authorization code: %w", err)
	}

	// Validate authorization code
	if !authCode.IsValid() {
		return nil, nil, errors.New("authorization code is invalid or expired")
	}

	if authCode.ClientID != clientID {
		return nil, nil, errors.New("authorization code does not belong to client")
	}

	// Validate PKCE
	if authCode.HasPKCE() {
		if err := s.ValidatePKCE(authCode.GetCodeChallenge(), authCode.GetCodeChallengeMethod(), codeVerifier); err != nil {
			return nil, nil, fmt.Errorf("PKCE validation failed: %w", err)
		}
	}

	// Create access token
	scopes := authCode.GetScopes()
	accessToken, err := s.CreateAccessToken(&authCode.UserID, authCode.ClientID, "Authorization Code Token", scopes, nil)
	if err != nil {
		return nil, nil, err
	}

	// Create refresh token
	refreshToken, err := s.CreateRefreshToken(accessToken.ID, nil)
	if err != nil {
		return nil, nil, err
	}

	// Revoke authorization code
	if err := s.RevokeAuthorizationCode(code); err != nil {
		return nil, nil, err
	}

	return accessToken, refreshToken, nil
}

// ValidatePKCE validates the PKCE code challenge and verifier
func (s *OAuthService) ValidatePKCE(codeChallenge, codeChallengeMethod, codeVerifier string) error {
	if codeVerifier == "" {
		return errors.New("code verifier cannot be empty")
	}

	if codeChallenge == "" {
		return errors.New("code challenge cannot be empty")
	}

	// Default method is "plain"
	if codeChallengeMethod == "" {
		codeChallengeMethod = "plain"
	}

	switch codeChallengeMethod {
	case "plain":
		// For plain method, the verifier and challenge should be the same
		if codeVerifier != codeChallenge {
			return errors.New("code verifier does not match code challenge")
		}
	case "S256":
		// For S256 method, hash the verifier and compare with challenge
		hasher := sha256.New()
		hasher.Write([]byte(codeVerifier))
		hashed := hasher.Sum(nil)
		expectedChallenge := base64.RawURLEncoding.EncodeToString(hashed)

		if expectedChallenge != codeChallenge {
			return errors.New("code verifier does not match code challenge")
		}
	default:
		return fmt.Errorf("unsupported code challenge method: %s", codeChallengeMethod)
	}

	return nil
}

// RefreshAccessToken refreshes an access token using a refresh token
func (s *OAuthService) RefreshAccessToken(refreshTokenID string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error) {
	// Get refresh token
	refreshToken, err := s.GetRefreshToken(refreshTokenID)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Validate refresh token
	if !refreshToken.IsValid() {
		return nil, nil, errors.New("refresh token is invalid or expired")
	}

	// Get original access token
	originalAccessToken, err := s.GetAccessToken(refreshToken.AccessTokenID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get original access token: %w", err)
	}

	// Create new access token
	scopes := originalAccessToken.GetScopes()
	var name string
	if originalAccessToken.Name != nil {
		name = *originalAccessToken.Name
	}

	newAccessToken, err := s.CreateAccessToken(originalAccessToken.UserID, originalAccessToken.ClientID, name, scopes, nil)
	if err != nil {
		return nil, nil, err
	}

	// Create new refresh token
	newRefreshToken, err := s.CreateRefreshToken(newAccessToken.ID, nil)
	if err != nil {
		return nil, nil, err
	}

	// Revoke old tokens
	if err := s.RevokeAccessToken(originalAccessToken.ID); err != nil {
		return nil, nil, err
	}
	if err := s.RevokeRefreshToken(refreshToken.ID); err != nil {
		return nil, nil, err
	}

	return newAccessToken, newRefreshToken, nil
}

// ValidateScopes validates if the provided scopes are valid
func (s *OAuthService) ValidateScopes(scopes []string) error {
	// Allow "*" scope for backward compatibility
	for _, scope := range scopes {
		if scope == models.ScopeAll {
			continue
		}
	}

	return s.scopesService.ValidateScopes(scopes)
}

// GetAvailableScopes returns all available OAuth scopes
func (s *OAuthService) GetAvailableScopes() []string {
	return s.scopesService.GetScopeNames()
}

// GetScopeDefinitions returns detailed scope definitions for the given scopes
func (s *OAuthService) GetScopeDefinitions(scopes []string) ([]*ScopeDefinition, error) {
	return s.scopesService.GetScopes(scopes)
}

// GetScopeCategories returns all scope categories
func (s *OAuthService) GetScopeCategories() []*ScopeCategory {
	return s.scopesService.GetCategories()
}

// GetDefaultScopes returns all default scopes
func (s *OAuthService) GetDefaultScopes() []*ScopeDefinition {
	return s.scopesService.GetDefaultScopes()
}

// GetScopePermissions returns all permissions for the given scopes
func (s *OAuthService) GetScopePermissions(scopes []string) ([]string, error) {
	return s.scopesService.GetPermissions(scopes)
}

// IntrospectToken introspects a token and returns its details
func (s *OAuthService) IntrospectToken(tokenString string) (*TokenIntrospectionResponse, error) {
	// Validate JWT
	token, err := s.ValidateJWT(tokenString)
	if err != nil {
		return &TokenIntrospectionResponse{Active: false}, nil
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return &TokenIntrospectionResponse{Active: false}, nil
	}

	// Get token ID from claims
	tokenID, ok := claims["jti"].(string)
	if !ok {
		return &TokenIntrospectionResponse{Active: false}, nil
	}

	// Get access token from database
	accessToken, err := s.GetAccessToken(tokenID)
	if err != nil {
		return &TokenIntrospectionResponse{Active: false}, nil
	}

	// Check if token is still valid
	if !accessToken.IsValid() {
		return &TokenIntrospectionResponse{Active: false}, nil
	}

	// Build response
	response := &TokenIntrospectionResponse{
		Active:    true,
		ClientID:  accessToken.ClientID,
		TokenType: "Bearer",
		JTI:       accessToken.ID,
	}

	if accessToken.UserID != nil {
		response.UserID = *accessToken.UserID
		response.Subject = *accessToken.UserID
	}

	if accessToken.Scopes != nil {
		response.Scope = *accessToken.Scopes
	}

	if accessToken.ExpiresAt != nil {
		response.ExpiresAt = accessToken.ExpiresAt.Unix()
	}

	response.IssuedAt = accessToken.CreatedAt.Unix()
	response.Issuer = s.issuer
	response.Audience = accessToken.ClientID

	return response, nil
}

// RevokeToken revokes a token (access token or refresh token)
func (s *OAuthService) RevokeToken(tokenString string) error {
	// Try to parse as JWT first
	token, err := s.ValidateJWT(tokenString)
	if err == nil {
		// It's a JWT access token
		claims, ok := token.Claims.(jwt.MapClaims)
		if ok {
			if tokenID, ok := claims["jti"].(string); ok {
				return s.RevokeAccessToken(tokenID)
			}
		}
	}

	// Try as refresh token ID
	if err := s.RevokeRefreshToken(tokenString); err == nil {
		return nil
	}

	// Try as access token ID
	if err := s.RevokeAccessToken(tokenString); err == nil {
		return nil
	}

	return fmt.Errorf("token not found or invalid")
}

// GetJWKS returns the JSON Web Key Set for token verification
func (s *OAuthService) GetJWKS() (*JWKSResponse, error) {
	if s.publicKey == nil {
		return nil, errors.New("public key not available")
	}

	// Convert RSA public key to JWK format
	modulus := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	exponent := base64.RawURLEncoding.EncodeToString([]byte{0x01, 0x00, 0x01}) // 65537 in bytes

	jwk := JWK{
		KeyType:   "RSA",
		KeyID:     "oauth-key-1",
		Use:       "sig",
		Algorithm: "RS256",
		Modulus:   modulus,
		Exponent:  exponent,
	}

	return &JWKSResponse{
		Keys: []JWK{jwk},
	}, nil
}

// generateRandomString generates a random string of specified length
func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}

// IncrementalAuthorizationRequest represents a request for additional scopes
type IncrementalAuthorizationRequest struct {
	UserID          string   `json:"user_id"`
	ClientID        string   `json:"client_id"`
	ExistingScopes  []string `json:"existing_scopes"`
	RequestedScopes []string `json:"requested_scopes"`
	IncludeGranted  bool     `json:"include_granted"`
}

// IncrementalAuthorizationResponse represents the response for incremental authorization
type IncrementalAuthorizationResponse struct {
	RequiresConsent bool     `json:"requires_consent"`
	NewScopes       []string `json:"new_scopes"`
	GrantedScopes   []string `json:"granted_scopes"`
	AuthorizeURL    string   `json:"authorize_url,omitempty"`
}

// RequestIncrementalAuthorization handles incremental authorization requests
func (s *OAuthService) RequestIncrementalAuthorization(req *IncrementalAuthorizationRequest) (*IncrementalAuthorizationResponse, error) {
	// Get existing user tokens for this client
	existingTokens, err := s.GetUserTokensForClient(req.UserID, req.ClientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing tokens: %w", err)
	}

	// Collect all currently granted scopes
	grantedScopes := make(map[string]bool)
	for _, token := range existingTokens {
		if token.IsValid() {
			tokenScopes := token.GetScopes()
			for _, scope := range tokenScopes {
				grantedScopes[scope] = true
			}
		}
	}

	// Determine which scopes are new
	var newScopes []string
	var alreadyGrantedScopes []string

	for _, requestedScope := range req.RequestedScopes {
		if grantedScopes[requestedScope] {
			alreadyGrantedScopes = append(alreadyGrantedScopes, requestedScope)
		} else {
			newScopes = append(newScopes, requestedScope)
		}
	}

	// If no new scopes are requested, return existing grants
	if len(newScopes) == 0 {
		return &IncrementalAuthorizationResponse{
			RequiresConsent: false,
			NewScopes:       []string{},
			GrantedScopes:   alreadyGrantedScopes,
		}, nil
	}

	// Validate new scopes
	if err := s.ValidateScopes(newScopes); err != nil {
		return nil, fmt.Errorf("invalid scopes requested: %w", err)
	}

	// Check if any of the new scopes require user consent
	requiresConsent := s.requiresUserConsent(newScopes)

	response := &IncrementalAuthorizationResponse{
		RequiresConsent: requiresConsent,
		NewScopes:       newScopes,
		GrantedScopes:   alreadyGrantedScopes,
	}

	// If consent is required, generate authorization URL
	if requiresConsent {
		// Build authorization URL with incremental=true parameter
		authURL := fmt.Sprintf("/oauth/authorize?response_type=code&client_id=%s&scope=%s&incremental=true",
			req.ClientID, strings.Join(newScopes, " "))
		response.AuthorizeURL = authURL
	}

	return response, nil
}

// GetUserTokensForClient gets all valid tokens for a user and client
func (s *OAuthService) GetUserTokensForClient(userID, clientID string) ([]models.OAuthAccessToken, error) {
	var tokens []models.OAuthAccessToken
	err := s.db.Default().Where("user_id = ? AND client_id = ? AND revoked = false", userID, clientID).
		Find(&tokens).Error
	if err != nil {
		return nil, err
	}
	return tokens, nil
}

// requiresUserConsent determines if scopes require explicit user consent
func (s *OAuthService) requiresUserConsent(scopes []string) bool {
	for _, scope := range scopes {
		scopeDef, err := s.scopesService.GetScope(scope)
		if err != nil {
			// If we can't find the scope definition, require consent to be safe
			return true
		}

		// Admin scopes always require consent
		if scopeDef.IsAdmin {
			return true
		}

		// Sensitive scopes require consent
		if s.isSensitiveScope(scope) {
			return true
		}
	}

	return false
}

// isSensitiveScope checks if a scope is considered sensitive
func (s *OAuthService) isSensitiveScope(scope string) bool {
	sensitiveScopes := map[string]bool{
		"admin":              true,
		"write":              true,
		"files.delete":       true,
		"users.admin":        true,
		"system.admin":       true,
		"notifications.send": true,
	}

	return sensitiveScopes[scope]
}

// GrantIncrementalScopes grants additional scopes to an existing authorization
func (s *OAuthService) GrantIncrementalScopes(userID, clientID string, newScopes []string) (*models.OAuthAccessToken, error) {
	// Get the most recent valid token for this user/client
	var existingToken models.OAuthAccessToken
	err := s.db.Default().Where("user_id = ? AND client_id = ? AND revoked = false", userID, clientID).
		Order("created_at DESC").First(&existingToken).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to get existing token: %w", err)
	}

	// Combine existing scopes with new ones
	var allScopes []string
	if err != gorm.ErrRecordNotFound && existingToken.Scopes != nil {
		existingScopes := existingToken.GetScopes()
		allScopes = append(allScopes, existingScopes...)
	}

	// Add new scopes (deduplicate)
	scopeSet := make(map[string]bool)
	for _, scope := range allScopes {
		scopeSet[scope] = true
	}
	for _, scope := range newScopes {
		scopeSet[scope] = true
	}

	// Convert back to slice
	finalScopes := make([]string, 0, len(scopeSet))
	for scope := range scopeSet {
		finalScopes = append(finalScopes, scope)
	}

	// Create new access token with combined scopes
	newToken, err := s.CreateAccessToken(&userID, clientID, "Incremental Authorization Token", finalScopes, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create incremental token: %w", err)
	}

	// Optionally revoke the old token to prevent scope escalation attacks
	if err == nil && existingToken.ID != "" {
		_ = s.RevokeAccessToken(existingToken.ID) // Ignore error for old token revocation
	}

	return newToken, nil
}

// CheckScopeUpgrade checks if a token request is asking for scope upgrade
func (s *OAuthService) CheckScopeUpgrade(userID, clientID string, requestedScopes []string) (*IncrementalAuthorizationResponse, error) {
	// Get existing grants
	existingTokens, err := s.GetUserTokensForClient(userID, clientID)
	if err != nil {
		return nil, err
	}

	if len(existingTokens) == 0 {
		// No existing tokens, this is a fresh authorization
		return &IncrementalAuthorizationResponse{
			RequiresConsent: true,
			NewScopes:       requestedScopes,
			GrantedScopes:   []string{},
		}, nil
	}

	// Check for incremental authorization
	return s.RequestIncrementalAuthorization(&IncrementalAuthorizationRequest{
		UserID:          userID,
		ClientID:        clientID,
		RequestedScopes: requestedScopes,
		IncludeGranted:  true,
	})
}

// GetClientsWithFilters retrieves paginated OAuth clients with filters
func (s *OAuthService) GetClientsWithFilters(page, limit int, status, clientType, search string) ([]models.OAuthClient, int64, error) {
	query := s.db.Default().Model(&models.OAuthClient{})

	// Apply filters
	if status != "" {
		if status == "active" {
			query = query.Where("revoked = ?", false)
		} else if status == "revoked" {
			query = query.Where("revoked = ?", true)
		}
	}

	if clientType != "" {
		switch clientType {
		case "personal":
			query = query.Where("personal_access_client = ?", true)
		case "password":
			query = query.Where("password_client = ?", true)
		case "confidential":
			query = query.Where("personal_access_client = ? AND password_client = ?", false, false)
		}
	}

	if search != "" {
		search = "%" + search + "%"
		query = query.Where("name LIKE ?", search)
	}

	// Count total records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count clients: %w", err)
	}

	// Apply pagination
	offset := (page - 1) * limit
	var clients []models.OAuthClient
	if err := query.Offset(offset).Limit(limit).Find(&clients).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve clients: %w", err)
	}

	return clients, total, nil
}

// GetTokensWithFilters retrieves paginated OAuth tokens with filters
func (s *OAuthService) GetTokensWithFilters(page, limit int, clientID, userID, status string) ([]models.OAuthAccessToken, int64, error) {
	query := s.db.Default().Model(&models.OAuthAccessToken{}).
		Preload("User").
		Preload("Client")

	// Apply filters
	if clientID != "" {
		query = query.Where("client_id = ?", clientID)
	}

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	if status != "" {
		if status == "active" {
			query = query.Where("revoked = ? AND (expires_at IS NULL OR expires_at > ?)", false, time.Now())
		} else if status == "expired" {
			query = query.Where("revoked = ? AND expires_at <= ?", false, time.Now())
		} else if status == "revoked" {
			query = query.Where("revoked = ?", true)
		}
	}

	// Count total records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tokens: %w", err)
	}

	// Apply pagination
	offset := (page - 1) * limit
	var tokens []models.OAuthAccessToken
	if err := query.Offset(offset).Limit(limit).Find(&tokens).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve tokens: %w", err)
	}

	return tokens, total, nil
}
