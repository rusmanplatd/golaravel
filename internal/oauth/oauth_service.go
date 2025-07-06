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
)

// OAuthServiceInterface defines OAuth2 service methods
type OAuthServiceInterface interface {
	CreateClient(name, redirectURI string, userID string, isPersonal, isPassword bool) (*models.OAuthClient, error)
	GetClient(clientID string) (*models.OAuthClient, error)
	ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error)
	CreateAccessToken(userID, clientID, name string, scopes []string, expiresAt time.Time) (*models.OAuthAccessToken, error)
	CreateRefreshToken(accessTokenID string, expiresAt time.Time) (*models.OAuthRefreshToken, error)
	GetAccessToken(tokenID string) (*models.OAuthAccessToken, error)
	GetRefreshToken(tokenID string) (*models.OAuthRefreshToken, error)
	RevokeAccessToken(tokenID string) error
	RevokeRefreshToken(tokenID string) error
	GenerateJWT(accessToken *models.OAuthAccessToken) (string, error)
	ValidateJWT(tokenString string) (*jwt.Token, error)
	CreatePersonalAccessToken(userID, name string, scopes []string) (*models.OAuthAccessToken, string, error)
	GetPersonalAccessClient() (*models.OAuthClient, error)
	CreateAuthorizationCode(userID, clientID string, scopes []string, challenge, challengeMethod string) (*models.OAuthAuthorizationCode, error)
	GetAuthorizationCode(code string) (*models.OAuthAuthorizationCode, error)
	RevokeAuthorizationCode(code string) error
	ExchangeAuthorizationCode(code, clientID, clientSecret, codeVerifier string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error)
	RefreshAccessToken(refreshTokenID string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error)
}

// OAuthService implements OAuth2 functionality
type OAuthService struct {
	db         *database.Database
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	issuer     string
}

// NewOAuthService creates a new OAuth2 service instance
func NewOAuthService(db *database.Database, privateKeyPEM, publicKeyPEM, issuer string) (*OAuthService, error) {
	service := &OAuthService{
		db:     db,
		issuer: issuer,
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
func (s *OAuthService) CreateClient(name, redirectURI string, userID string, isPersonal, isPassword bool) (*models.OAuthClient, error) {
	// Generate client secret
	secret, err := generateRandomString(40)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client secret: %w", err)
	}

	client := &models.OAuthClient{
		Name:        name,
		Secret:      secret,
		RedirectURI: redirectURI,
		UserID:      userID,
		IsPersonal:  isPersonal,
		IsPassword:  isPassword,
	}

	if err := s.db.Default().Create(client).Error; err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return client, nil
}

// GetClient retrieves an OAuth2 client by ID
func (s *OAuthService) GetClient(clientID string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ?", clientID).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// ValidateClient validates client credentials
func (s *OAuthService) ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ? AND secret = ? AND is_revoked = false", clientID, clientSecret).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// CreateAccessToken creates a new access token
func (s *OAuthService) CreateAccessToken(userID, clientID, name string, scopes []string, expiresAt time.Time) (*models.OAuthAccessToken, error) {
	token := &models.OAuthAccessToken{
		UserID:    userID,
		ClientID:  clientID,
		Name:      name,
		Scopes:    strings.Join(scopes, " "),
		ExpiresAt: expiresAt,
	}

	if err := s.db.Default().Create(token).Error; err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return token, nil
}

// CreateRefreshToken creates a new refresh token
func (s *OAuthService) CreateRefreshToken(accessTokenID string, expiresAt time.Time) (*models.OAuthRefreshToken, error) {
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
		return nil, err
	}
	return &token, nil
}

// GetRefreshToken retrieves a refresh token by ID
func (s *OAuthService) GetRefreshToken(tokenID string) (*models.OAuthRefreshToken, error) {
	var token models.OAuthRefreshToken
	if err := s.db.Default().Preload("AccessToken").Where("id = ?", tokenID).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

// RevokeAccessToken revokes an access token
func (s *OAuthService) RevokeAccessToken(tokenID string) error {
	return s.db.Default().Model(&models.OAuthAccessToken{}).Where("id = ?", tokenID).Update("is_revoked", true).Error
}

// RevokeRefreshToken revokes a refresh token
func (s *OAuthService) RevokeRefreshToken(tokenID string) error {
	return s.db.Default().Model(&models.OAuthRefreshToken{}).Where("id = ?", tokenID).Update("is_revoked", true).Error
}

// GenerateJWT generates a JWT token for an access token
func (s *OAuthService) GenerateJWT(accessToken *models.OAuthAccessToken) (string, error) {
	if s.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	// Create JWT claims
	claims := jwt.MapClaims{
		"iss":       s.issuer,
		"sub":       accessToken.UserID,
		"aud":       accessToken.ClientID,
		"exp":       accessToken.ExpiresAt.Unix(),
		"iat":       time.Now().Unix(),
		"jti":       accessToken.ID,
		"scope":     accessToken.Scopes,
		"token_use": "access",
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
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return token, nil
}

// CreatePersonalAccessToken creates a personal access token
func (s *OAuthService) CreatePersonalAccessToken(userID, name string, scopes []string) (*models.OAuthAccessToken, string, error) {
	// Get personal access client
	client, err := s.GetPersonalAccessClient()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get personal access client: %w", err)
	}

	// Create access token
	expiresAt := time.Now().Add(24 * time.Hour) // 24 hours
	accessToken, err := s.CreateAccessToken(userID, client.ID, name, scopes, expiresAt)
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
			client, err := s.CreateClient("Personal Access Client", "", "", true, false)
			if err != nil {
				return nil, err
			}

			personalClient = models.OAuthPersonalAccessClient{
				ClientID: client.ID,
			}
			if err := s.db.Default().Create(&personalClient).Error; err != nil {
				return nil, err
			}
			personalClient.Client = *client
		} else {
			return nil, err
		}
	}

	return &personalClient.Client, nil
}

// CreateAuthorizationCode creates an authorization code
func (s *OAuthService) CreateAuthorizationCode(userID, clientID string, scopes []string, challenge, challengeMethod string) (*models.OAuthAuthorizationCode, error) {
	code := &models.OAuthAuthorizationCode{
		UserID:          userID,
		ClientID:        clientID,
		Scopes:          strings.Join(scopes, " "),
		Challenge:       challenge,
		ChallengeMethod: challengeMethod,
		ExpiresAt:       time.Now().Add(10 * time.Minute), // 10 minutes
	}

	if err := s.db.Default().Create(code).Error; err != nil {
		return nil, fmt.Errorf("failed to create authorization code: %w", err)
	}

	return code, nil
}

// GetAuthorizationCode retrieves an authorization code
func (s *OAuthService) GetAuthorizationCode(code string) (*models.OAuthAuthorizationCode, error) {
	var authCode models.OAuthAuthorizationCode
	if err := s.db.Default().Where("id = ?", code).First(&authCode).Error; err != nil {
		return nil, err
	}
	return &authCode, nil
}

// RevokeAuthorizationCode revokes an authorization code
func (s *OAuthService) RevokeAuthorizationCode(code string) error {
	return s.db.Default().Model(&models.OAuthAuthorizationCode{}).Where("id = ?", code).Update("is_revoked", true).Error
}

// ExchangeAuthorizationCode exchanges an authorization code for tokens
func (s *OAuthService) ExchangeAuthorizationCode(code, clientID, clientSecret, codeVerifier string) (*models.OAuthAccessToken, *models.OAuthRefreshToken, error) {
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

	// Validate PKCE code verifier if present
	if authCode.Challenge != "" {
		if err := s.validatePKCECodeVerifier(authCode.Challenge, authCode.ChallengeMethod, codeVerifier); err != nil {
			return nil, nil, fmt.Errorf("PKCE validation failed: %w", err)
		}
	}

	// Create access token
	scopes := strings.Fields(authCode.Scopes)
	accessToken, err := s.CreateAccessToken(authCode.UserID, client.ID, "Authorization Code Token", scopes, time.Now().Add(24*time.Hour))
	if err != nil {
		return nil, nil, err
	}

	// Create refresh token
	refreshToken, err := s.CreateRefreshToken(accessToken.ID, time.Now().Add(30*24*time.Hour))
	if err != nil {
		return nil, nil, err
	}

	// Revoke authorization code
	if err := s.RevokeAuthorizationCode(code); err != nil {
		return nil, nil, err
	}

	return accessToken, refreshToken, nil
}

// validatePKCECodeVerifier validates the PKCE code verifier against the challenge
func (s *OAuthService) validatePKCECodeVerifier(challenge, challengeMethod, codeVerifier string) error {
	if codeVerifier == "" {
		return errors.New("code verifier is required when challenge is present")
	}

	switch challengeMethod {
	case "plain":
		// For plain method, the verifier should match the challenge exactly
		if codeVerifier != challenge {
			return errors.New("code verifier does not match challenge")
		}
	case "S256", "":
		// For S256 method (or default), hash the verifier and compare with challenge
		hasher := sha256.New()
		hasher.Write([]byte(codeVerifier))
		hashedVerifier := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hasher.Sum(nil))

		if hashedVerifier != challenge {
			return errors.New("code verifier does not match challenge")
		}
	default:
		return fmt.Errorf("unsupported challenge method: %s", challengeMethod)
	}

	return nil
}

// GeneratePKCEChallenge generates a PKCE code challenge and verifier pair
func (s *OAuthService) GeneratePKCEChallenge(method string) (verifier, challenge string, err error) {
	// Generate code verifier (43-128 characters, URL-safe)
	verifierBytes := make([]byte, 32) // 32 bytes = 43 characters when base64url encoded
	if _, err := rand.Read(verifierBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate code verifier: %w", err)
	}
	verifier = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(verifierBytes)

	switch method {
	case "plain":
		// For plain method, challenge is the same as verifier
		challenge = verifier
	case "S256", "":
		// For S256 method (default), hash the verifier
		hasher := sha256.New()
		hasher.Write([]byte(verifier))
		challenge = base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hasher.Sum(nil))
	default:
		return "", "", fmt.Errorf("unsupported challenge method: %s", method)
	}

	return verifier, challenge, nil
}

// ValidatePKCEChallenge validates a PKCE challenge
func (s *OAuthService) ValidatePKCEChallenge(challenge, method string) error {
	if challenge == "" {
		return errors.New("challenge cannot be empty")
	}

	// Validate challenge length (43-128 characters for base64url)
	if len(challenge) < 43 || len(challenge) > 128 {
		return errors.New("challenge must be between 43 and 128 characters")
	}

	// Validate challenge method
	switch method {
	case "plain", "S256", "":
		// Valid methods
	default:
		return fmt.Errorf("unsupported challenge method: %s", method)
	}

	// Validate that challenge is valid base64url (for S256)
	if method == "S256" || method == "" {
		if _, err := base64.URLEncoding.WithPadding(base64.NoPadding).DecodeString(challenge); err != nil {
			return errors.New("challenge must be valid base64url encoded")
		}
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
	scopes := strings.Fields(originalAccessToken.Scopes)
	newAccessToken, err := s.CreateAccessToken(originalAccessToken.UserID, originalAccessToken.ClientID, originalAccessToken.Name, scopes, time.Now().Add(24*time.Hour))
	if err != nil {
		return nil, nil, err
	}

	// Create new refresh token
	newRefreshToken, err := s.CreateRefreshToken(newAccessToken.ID, time.Now().Add(30*24*time.Hour))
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

// generateRandomString generates a random string of specified length
func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}
