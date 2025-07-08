package oauth

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// OpenIDConnectService handles OpenID Connect functionality
type OpenIDConnectService struct {
	oauthService *OAuthService
	issuer       string
}

// OpenIDConfiguration represents the OpenID Connect discovery document
type OpenIDConfiguration struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	UserInfoEndpoint                  string   `json:"userinfo_endpoint"`
	JWKSEndpoint                      string   `json:"jwks_uri"`
	RegistrationEndpoint              string   `json:"registration_endpoint,omitempty"`
	RevocationEndpoint                string   `json:"revocation_endpoint"`
	IntrospectionEndpoint             string   `json:"introspection_endpoint"`
	EndSessionEndpoint                string   `json:"end_session_endpoint,omitempty"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	ResponseModesSupported            []string `json:"response_modes_supported"`
	GrantTypesSupported               []string `json:"grant_types_supported"`
	SubjectTypesSupported             []string `json:"subject_types_supported"`
	IDTokenSigningAlgValuesSupported  []string `json:"id_token_signing_alg_values_supported"`
	ScopesSupported                   []string `json:"scopes_supported"`
	ClaimsSupported                   []string `json:"claims_supported"`
	CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	ClaimsParameterSupported          bool     `json:"claims_parameter_supported"`
	RequestParameterSupported         bool     `json:"request_parameter_supported"`
	RequestURIParameterSupported      bool     `json:"request_uri_parameter_supported"`
	RequireRequestURIRegistration     bool     `json:"require_request_uri_registration"`
}

// UserInfoResponse represents the response from the UserInfo endpoint
type UserInfoResponse struct {
	Subject             string        `json:"sub"`
	Name                string        `json:"name,omitempty"`
	GivenName           string        `json:"given_name,omitempty"`
	FamilyName          string        `json:"family_name,omitempty"`
	MiddleName          string        `json:"middle_name,omitempty"`
	Nickname            string        `json:"nickname,omitempty"`
	PreferredUsername   string        `json:"preferred_username,omitempty"`
	Profile             string        `json:"profile,omitempty"`
	Picture             string        `json:"picture,omitempty"`
	Website             string        `json:"website,omitempty"`
	Email               string        `json:"email,omitempty"`
	EmailVerified       bool          `json:"email_verified,omitempty"`
	Gender              string        `json:"gender,omitempty"`
	Birthdate           string        `json:"birthdate,omitempty"`
	ZoneInfo            string        `json:"zoneinfo,omitempty"`
	Locale              string        `json:"locale,omitempty"`
	PhoneNumber         string        `json:"phone_number,omitempty"`
	PhoneNumberVerified bool          `json:"phone_number_verified,omitempty"`
	Address             *AddressClaim `json:"address,omitempty"`
	UpdatedAt           int64         `json:"updated_at,omitempty"`

	// Custom claims
	CustomClaims map[string]interface{} `json:"-"`
}

// AddressClaim represents an address claim in OpenID Connect
type AddressClaim struct {
	Formatted     string `json:"formatted,omitempty"`
	StreetAddress string `json:"street_address,omitempty"`
	Locality      string `json:"locality,omitempty"`
	Region        string `json:"region,omitempty"`
	PostalCode    string `json:"postal_code,omitempty"`
	Country       string `json:"country,omitempty"`
}

// IDTokenClaims represents the claims in an ID token
type IDTokenClaims struct {
	jwt.RegisteredClaims

	// OpenID Connect standard claims
	Name                string        `json:"name,omitempty"`
	GivenName           string        `json:"given_name,omitempty"`
	FamilyName          string        `json:"family_name,omitempty"`
	MiddleName          string        `json:"middle_name,omitempty"`
	Nickname            string        `json:"nickname,omitempty"`
	PreferredUsername   string        `json:"preferred_username,omitempty"`
	Profile             string        `json:"profile,omitempty"`
	Picture             string        `json:"picture,omitempty"`
	Website             string        `json:"website,omitempty"`
	Email               string        `json:"email,omitempty"`
	EmailVerified       bool          `json:"email_verified,omitempty"`
	Gender              string        `json:"gender,omitempty"`
	Birthdate           string        `json:"birthdate,omitempty"`
	ZoneInfo            string        `json:"zoneinfo,omitempty"`
	Locale              string        `json:"locale,omitempty"`
	PhoneNumber         string        `json:"phone_number,omitempty"`
	PhoneNumberVerified bool          `json:"phone_number_verified,omitempty"`
	Address             *AddressClaim `json:"address,omitempty"`
	UpdatedAt           int64         `json:"updated_at,omitempty"`

	// OAuth2 specific claims
	Scope    string `json:"scope,omitempty"`
	ClientID string `json:"client_id,omitempty"`

	// Authentication context
	AuthTime            int64    `json:"auth_time,omitempty"`
	Nonce               string   `json:"nonce,omitempty"`
	AuthContextClassRef string   `json:"acr,omitempty"`
	AuthMethodsRefs     []string `json:"amr,omitempty"`
	AuthorizedParty     string   `json:"azp,omitempty"`

	// Custom claims
	CustomClaims map[string]interface{} `json:"-"`
}

// VerifyAudience verifies the audience claim
func (c *IDTokenClaims) VerifyAudience(expected string, required bool) bool {
	if !required && len(c.Audience) == 0 {
		return true
	}

	for _, aud := range c.Audience {
		if aud == expected {
			return true
		}
	}
	return false
}

// VerifyIssuer verifies the issuer claim
func (c *IDTokenClaims) VerifyIssuer(expected string, required bool) bool {
	if !required && c.Issuer == "" {
		return true
	}
	return c.Issuer == expected
}

// NewOpenIDConnectService creates a new OpenID Connect service
func NewOpenIDConnectService(oauthService *OAuthService, issuer string) *OpenIDConnectService {
	return &OpenIDConnectService{
		oauthService: oauthService,
		issuer:       issuer,
	}
}

// GetDiscoveryDocument returns the OpenID Connect discovery document
func (s *OpenIDConnectService) GetDiscoveryDocument(baseURL string) *OpenIDConfiguration {
	return &OpenIDConfiguration{
		Issuer:                            s.issuer,
		AuthorizationEndpoint:             baseURL + "/oauth/authorize",
		TokenEndpoint:                     baseURL + "/oauth/token",
		UserInfoEndpoint:                  baseURL + "/oauth/userinfo",
		JWKSEndpoint:                      baseURL + "/oauth/jwks",
		RevocationEndpoint:                baseURL + "/oauth/revoke",
		IntrospectionEndpoint:             baseURL + "/oauth/introspect",
		ResponseTypesSupported:            []string{"code", "token", "id_token", "code token", "code id_token", "token id_token", "code token id_token"},
		ResponseModesSupported:            []string{"query", "fragment", "form_post"},
		GrantTypesSupported:               []string{"authorization_code", "client_credentials", "refresh_token", "password", "urn:ietf:params:oauth:grant-type:device_code"},
		SubjectTypesSupported:             []string{"public"},
		IDTokenSigningAlgValuesSupported:  []string{"RS256"},
		ScopesSupported:                   s.getSupportedScopes(),
		ClaimsSupported:                   s.getSupportedClaims(),
		CodeChallengeMethodsSupported:     []string{"plain", "S256"},
		TokenEndpointAuthMethodsSupported: []string{"client_secret_basic", "client_secret_post", "none"},
		ClaimsParameterSupported:          true,
		RequestParameterSupported:         false,
		RequestURIParameterSupported:      false,
		RequireRequestURIRegistration:     false,
	}
}

// GenerateIDToken generates an ID token for the user
func (s *OpenIDConnectService) GenerateIDToken(user *models.User, client *models.OAuthClient, accessToken *models.OAuthAccessToken, nonce string, requestedClaims []string) (string, error) {
	now := time.Now()

	claims := &IDTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   user.ID,
			Audience:  []string{client.ID},
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)), // ID tokens expire in 1 hour
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        accessToken.ID, // Use access token ID as jti
		},
		Scope:           strings.Join(accessToken.GetScopes(), " "),
		ClientID:        client.ID,
		AuthTime:        now.Unix(),
		Nonce:           nonce,
		AuthorizedParty: client.ID,
		CustomClaims:    make(map[string]interface{}),
	}

	// Add user information based on scopes and requested claims
	s.addUserClaimsToIDToken(claims, user, accessToken.GetScopes(), requestedClaims)

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "default" // Key ID

	return token.SignedString(s.oauthService.privateKey)
}

// GetUserInfo returns user information for the UserInfo endpoint
func (s *OpenIDConnectService) GetUserInfo(accessToken *models.OAuthAccessToken, requestedClaims []string) (*UserInfoResponse, error) {
	// Get user
	var user models.User
	if err := s.oauthService.db.Default().Where("id = ?", *accessToken.UserID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	userInfo := &UserInfoResponse{
		Subject:      user.ID,
		CustomClaims: make(map[string]interface{}),
	}

	// Add claims based on scopes and requested claims
	s.addUserClaimsToUserInfo(userInfo, &user, accessToken.GetScopes(), requestedClaims)

	return userInfo, nil
}

// ValidateIDToken validates an ID token
func (s *OpenIDConnectService) ValidateIDToken(tokenString string, clientID string) (*IDTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &IDTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.oauthService.publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid ID token: %w", err)
	}

	claims, ok := token.Claims.(*IDTokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid ID token claims")
	}

	// Validate audience
	if !claims.VerifyAudience(clientID, true) {
		return nil, fmt.Errorf("invalid audience")
	}

	// Validate issuer
	if !claims.VerifyIssuer(s.issuer, true) {
		return nil, fmt.Errorf("invalid issuer")
	}

	return claims, nil
}

// addUserClaimsToIDToken adds user claims to ID token based on scopes and requested claims
func (s *OpenIDConnectService) addUserClaimsToIDToken(claims *IDTokenClaims, user *models.User, scopes []string, requestedClaims []string) {
	// Profile scope
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "name") {
		claims.Name = user.Name
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "preferred_username") {
		claims.PreferredUsername = user.Email // Use email as username
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "picture") && user.Avatar != "" {
		claims.Picture = user.Avatar
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "updated_at") {
		claims.UpdatedAt = user.UpdatedAt.Unix()
	}

	// Email scope
	if s.hasScopeOrClaim(scopes, requestedClaims, "email", "email") {
		claims.Email = user.Email
		claims.EmailVerified = user.EmailVerifiedAt != nil
	}
}

// addUserClaimsToUserInfo adds user claims to UserInfo response
func (s *OpenIDConnectService) addUserClaimsToUserInfo(userInfo *UserInfoResponse, user *models.User, scopes []string, requestedClaims []string) {
	// Profile scope
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "name") {
		userInfo.Name = user.Name
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "preferred_username") {
		userInfo.PreferredUsername = user.Email
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "picture") && user.Avatar != "" {
		userInfo.Picture = user.Avatar
	}
	if s.hasScopeOrClaim(scopes, requestedClaims, "profile", "updated_at") {
		userInfo.UpdatedAt = user.UpdatedAt.Unix()
	}

	// Email scope
	if s.hasScopeOrClaim(scopes, requestedClaims, "email", "email") {
		userInfo.Email = user.Email
		userInfo.EmailVerified = user.EmailVerifiedAt != nil
	}
}

// Helper methods

func (s *OpenIDConnectService) getSupportedScopes() []string {
	scopes := s.oauthService.GetAvailableScopes()

	// Add OpenID Connect standard scopes
	oidcScopes := []string{"openid", "profile", "email", "address", "phone", "offline_access"}

	// Merge and deduplicate
	scopeMap := make(map[string]bool)
	for _, scope := range scopes {
		scopeMap[scope] = true
	}
	for _, scope := range oidcScopes {
		scopeMap[scope] = true
	}

	result := make([]string, 0, len(scopeMap))
	for scope := range scopeMap {
		result = append(result, scope)
	}

	return result
}

func (s *OpenIDConnectService) getSupportedClaims() []string {
	return []string{
		"sub", "name", "given_name", "family_name", "middle_name", "nickname",
		"preferred_username", "profile", "picture", "website", "email", "email_verified",
		"gender", "birthdate", "zoneinfo", "locale", "phone_number", "phone_number_verified",
		"address", "updated_at", "aud", "iss", "iat", "exp", "auth_time", "nonce", "acr", "amr", "azp",
	}
}

func (s *OpenIDConnectService) hasScope(scopes []string, targetScope string) bool {
	for _, scope := range scopes {
		if scope == targetScope {
			return true
		}
	}
	return false
}

func (s *OpenIDConnectService) hasClaim(claims []string, targetClaim string) bool {
	for _, claim := range claims {
		if claim == targetClaim {
			return true
		}
	}
	return false
}

func (s *OpenIDConnectService) hasScopeOrClaim(scopes []string, claims []string, targetScope string, targetClaim string) bool {
	return s.hasScope(scopes, targetScope) || s.hasClaim(claims, targetClaim)
}
