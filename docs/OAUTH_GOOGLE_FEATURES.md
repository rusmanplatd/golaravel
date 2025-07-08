# Google-like OAuth Features Documentation

This document provides comprehensive information about the Google-like OAuth features implemented in the GoLaravel framework.

## 📋 Table of Contents

1. [Overview](#overview)
2. [Enhanced Consent Screen](#enhanced-consent-screen)
3. [Incremental Authorization](#incremental-authorization)
4. [Brand Verification System](#brand-verification-system)
5. [User OAuth Management](#user-oauth-management)
6. [Security Enhancements](#security-enhancements)
7. [OpenID Connect Improvements](#openid-connect-improvements)
8. [Device Authorization Flow](#device-authorization-flow)
9. [Admin Features](#admin-features)
10. [API Reference](#api-reference)
11. [Configuration](#configuration)
12. [Migration Guide](#migration-guide)

## 🌟 Overview

The GoLaravel OAuth implementation now provides a comprehensive, Google-like OAuth experience with modern security features, user-friendly interfaces, and enterprise-grade administrative tools.

### Key Features

- **Enhanced Consent Screen**: Google-like UI with clear permission categorization
- **Incremental Authorization**: Request permissions one at a time
- **Brand Verification**: Multi-level app verification system
- **User Management**: Complete OAuth app management dashboard
- **Security Features**: Advanced security monitoring and protection
- **Device Flow**: Support for TVs and limited-input devices
- **Admin Tools**: Comprehensive administrative interface

## 🎨 Enhanced Consent Screen

### Features

- **Modern UI Design**: Clean, Google-inspired interface
- **Permission Categorization**: Clear grouping of requested permissions
- **Security Messaging**: Transparent communication about app access
- **Incremental Display**: Shows previously granted vs. new permissions

### Usage

The consent screen is automatically displayed when users authorize OAuth applications. No additional configuration is required.

### Customization

The consent screen template is located at `resources/views/oauth/consent.html` and can be customized to match your brand:

```html
<!-- Customize the header -->
<div class="consent-header">
    <img src="your-logo.png" alt="Your App">
    <h1>Your App Name</h1>
</div>
```

## 🔄 Incremental Authorization

### Overview

Incremental authorization allows applications to request additional permissions without requiring full re-authorization.

### API Endpoints

#### Request Incremental Authorization

```http
POST /api/v1/oauth/incremental
Content-Type: application/json
Authorization: Bearer {access_token}

{
    "client_id": "your-client-id",
    "scope": "additional-scope",
    "state": "optional-state"
}
```

#### Grant Additional Scopes

```http
POST /api/v1/oauth/grant-scopes
Content-Type: application/json
Authorization: Bearer {access_token}

{
    "client_id": "your-client-id",
    "additional_scopes": ["scope1", "scope2"],
    "authorization_code": "auth-code-from-consent"
}
```

#### Check Scope Upgrade

```http
GET /api/v1/oauth/check-upgrade?client_id={client_id}&required_scopes=scope1,scope2
Authorization: Bearer {access_token}
```

### Example Implementation

```javascript
// Check if additional scopes are needed
const response = await fetch('/api/v1/oauth/check-upgrade?client_id=your-client&required_scopes=write,admin', {
    headers: {
        'Authorization': `Bearer ${accessToken}`
    }
});

const data = await response.json();

if (data.upgrade_required) {
    // Request incremental authorization
    const authResponse = await fetch('/api/v1/oauth/incremental', {
        method: 'POST',
        headers: {
            'Authorization': `Bearer ${accessToken}`,
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({
            client_id: 'your-client',
            scope: 'write admin'
        })
    });
    
    // Redirect user to consent screen
    window.location.href = authResponse.authorization_url;
}
```

## 🏷️ Brand Verification System

### Verification Levels

#### Basic Verification
- **Requirements**: Domain ownership verification
- **Max Scopes**: 5
- **Validity**: 1 year
- **Review**: Automatic

#### Standard Verification
- **Requirements**: Domain + business information + business license
- **Max Scopes**: 15
- **Validity**: 2 years
- **Review**: Manual

#### Enterprise Verification
- **Requirements**: Full documentation + incorporation certificate
- **Max Scopes**: Unlimited
- **Validity**: 3 years
- **Review**: Manual

### API Endpoints

#### Submit Verification Request

```http
POST /api/v1/oauth/clients/{client_id}/verification
Content-Type: application/json
Authorization: Bearer {access_token}

{
    "level": "standard",
    "domain": "example.com",
    "business_name": "Example Corp",
    "business_address": "123 Main St, City, State",
    "contact_email": "contact@example.com",
    "contact_phone": "+1-555-0123",
    "website_url": "https://example.com",
    "privacy_policy_url": "https://example.com/privacy",
    "terms_of_service_url": "https://example.com/terms",
    "description": "Our application helps users manage their data",
    "categories": ["productivity", "business"],
    "requested_scopes": ["profile", "email", "read", "write"]
}
```

#### Domain Verification Methods

1. **DNS TXT Record**
   ```
   _golaravel-verification.example.com TXT "golaravel-verification=your-token"
   ```

2. **HTML File**
   ```
   https://example.com/.well-known/golaravel-verification.txt
   Content: your-verification-token
   ```

3. **Meta Tag**
   ```html
   <meta name="golaravel-verification" content="your-verification-token">
   ```

#### Verify Domain

```http
POST /api/v1/oauth/clients/{client_id}/verification/verify-domain
Authorization: Bearer {access_token}
```

### Verification Workflow

1. **Submit Application**: Provide business details and domain
2. **Domain Verification**: Prove domain ownership
3. **Document Upload**: Submit required business documents
4. **Review Process**: Admin reviews application
5. **Approval/Rejection**: Receive verification decision
6. **Certificate Issuance**: Get verification certificate

## 👤 User OAuth Management

### Features

- **App Overview**: List all authorized applications
- **Permission Details**: View granted permissions per app
- **Usage Statistics**: See app usage patterns
- **Access Control**: Revoke or modify app permissions

### User Dashboard

Access the OAuth management dashboard at `/account/apps`.

### API Endpoints

#### List User's Apps

```http
GET /api/v1/account/apps
Authorization: Bearer {access_token}
```

#### Get App Details

```http
GET /api/v1/account/apps/{client_id}
Authorization: Bearer {access_token}
```

#### Revoke App Access

```http
POST /api/v1/account/apps/{client_id}/revoke
Authorization: Bearer {access_token}

{
    "revoke_tokens": true,
    "reason": "No longer needed"
}
```

#### Update App Permissions

```http
POST /api/v1/account/apps/{client_id}/permissions
Authorization: Bearer {access_token}

{
    "granted_scopes": ["profile", "email"],
    "revoked_scopes": ["write", "admin"]
}
```

## 🔒 Security Enhancements

### Features

- **Suspicious Activity Detection**: AI-powered anomaly detection
- **Geographic Restrictions**: IP-based location filtering
- **Rate Limiting**: Configurable request throttling
- **Enhanced Audit Logging**: Comprehensive security event tracking

### Configuration

```go
// Security configuration
securityConfig := &oauth.SecurityConfig{
    EnableSuspiciousActivityDetection: true,
    EnableGeographicRestrictions:      false,
    EnableRateLimiting:               true,
    MaxRequestsPerMinute:             60,
    MaxRequestsPerHour:               1000,
    AllowedCountries:                 []string{"US", "CA", "GB"},
    BlockedCountries:                 []string{"XX"},
    AuditLogLevel:                    "detailed",
}
```

### Security Events

The system automatically logs and monitors:

- **Login Anomalies**: Unusual login patterns
- **Geographic Anomalies**: Logins from unexpected locations
- **Rate Limit Violations**: Excessive API usage
- **Token Abuse**: Suspicious token usage patterns
- **Failed Authorization Attempts**: Multiple failed auth attempts

### API Endpoints

#### Get Security Events

```http
GET /api/v1/oauth/security/events
Authorization: Bearer {access_token}
```

#### Configure Security Settings

```http
PUT /api/v1/oauth/security/settings
Authorization: Bearer {access_token}

{
    "enable_geo_restrictions": true,
    "allowed_countries": ["US", "CA"],
    "rate_limit_per_minute": 100
}
```

## 🆔 OpenID Connect Improvements

### Features

- **Discovery Document**: Automatic configuration endpoint
- **Standard Claims**: Profile, email, phone, address claims
- **ID Tokens**: Proper JWT ID token generation
- **UserInfo Endpoint**: Standardized user information access

### Discovery Endpoint

```http
GET /.well-known/openid_configuration
```

Response:
```json
{
    "issuer": "https://your-domain.com",
    "authorization_endpoint": "https://your-domain.com/oauth/authorize",
    "token_endpoint": "https://your-domain.com/oauth/token",
    "userinfo_endpoint": "https://your-domain.com/oauth/userinfo",
    "jwks_uri": "https://your-domain.com/oauth/jwks",
    "scopes_supported": ["openid", "profile", "email"],
    "response_types_supported": ["code", "token", "id_token"],
    "grant_types_supported": ["authorization_code", "refresh_token"]
}
```

### UserInfo Endpoint

```http
GET /api/v1/oauth/userinfo
Authorization: Bearer {access_token}
```

Response:
```json
{
    "sub": "user-id",
    "name": "John Doe",
    "given_name": "John",
    "family_name": "Doe",
    "email": "john@example.com",
    "email_verified": true,
    "picture": "https://example.com/avatar.jpg"
}
```

## 📺 Device Authorization Flow

### Overview

The device authorization flow (RFC 8628) enables OAuth on devices with limited input capabilities, such as smart TVs, game consoles, and IoT devices.

### Flow Steps

1. **Device Requests Authorization**: Device gets device code and user code
2. **User Authorization**: User visits verification URL and enters user code
3. **Device Polls for Token**: Device polls until user completes authorization
4. **Token Issuance**: Device receives access token upon successful authorization

### API Endpoints

#### Initiate Device Authorization

```http
POST /api/v1/oauth/device/authorize
Content-Type: application/json

{
    "client_id": "your-client-id",
    "scope": "profile email"
}
```

Response:
```json
{
    "device_code": "device-code-here",
    "user_code": "ABCD-EFGH",
    "verification_uri": "https://your-domain.com/device",
    "verification_uri_complete": "https://your-domain.com/device?user_code=ABCD-EFGH",
    "expires_in": 600,
    "interval": 5
}
```

#### Poll for Token

```http
POST /api/v1/oauth/device/token
Content-Type: application/json

{
    "grant_type": "urn:ietf:params:oauth:grant-type:device_code",
    "device_code": "device-code-here",
    "client_id": "your-client-id"
}
```

### Device Implementation Example

```javascript
// Step 1: Request device authorization
const deviceAuth = await fetch('/api/v1/oauth/device/authorize', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
        client_id: 'your-client-id',
        scope: 'profile email'
    })
});

const authData = await deviceAuth.json();

// Step 2: Display user code to user
console.log(`Go to ${authData.verification_uri} and enter code: ${authData.user_code}`);

// Step 3: Poll for token
const pollForToken = async () => {
    try {
        const response = await fetch('/api/v1/oauth/device/token', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                grant_type: 'urn:ietf:params:oauth:grant-type:device_code',
                device_code: authData.device_code,
                client_id: 'your-client-id'
            })
        });

        if (response.status === 200) {
            const tokenData = await response.json();
            console.log('Access token:', tokenData.access_token);
            return tokenData;
        } else if (response.status === 428) {
            // Authorization pending, continue polling
            setTimeout(pollForToken, authData.interval * 1000);
        }
    } catch (error) {
        console.error('Polling error:', error);
    }
};

pollForToken();
```

### User Authorization Interface

Users can authorize devices by visiting `/device` and entering their device code. The interface provides:

- **Code Input**: Easy-to-use device code entry
- **App Information**: Details about the requesting application
- **Permission Review**: Clear list of requested permissions
- **Authorization Decision**: Approve or deny device access

## 🛠️ Admin Features

### Admin Dashboard

Access the admin dashboard at `/admin/oauth/dashboard` (requires admin role).

### Features

- **System Overview**: OAuth system health and statistics
- **Client Management**: Monitor and manage OAuth clients
- **Token Management**: View and revoke OAuth tokens
- **Security Monitoring**: Track security events and threats
- **Usage Analytics**: Analyze OAuth usage patterns
- **Policy Management**: Configure system-wide OAuth policies

### API Endpoints

#### Admin Dashboard

```http
GET /api/v1/admin/oauth/dashboard
Authorization: Bearer {admin_access_token}
```

#### List All Clients

```http
GET /api/v1/admin/oauth/clients?page=1&limit=20&status=active
Authorization: Bearer {admin_access_token}
```

#### Update Client Status

```http
PUT /api/v1/admin/oauth/clients/{client_id}/status
Authorization: Bearer {admin_access_token}

{
    "status": "suspended",
    "reason": "Policy violation"
}
```

#### System Policies

```http
GET /api/v1/admin/oauth/policies
Authorization: Bearer {admin_access_token}
```

```http
PUT /api/v1/admin/oauth/policies
Authorization: Bearer {admin_access_token}

{
    "token_policies": {
        "access_token_lifetime": 3600,
        "refresh_token_lifetime": 2592000
    },
    "security_policies": {
        "rate_limiting_enabled": true,
        "require_https": true
    }
}
```

## 📚 API Reference

### Authentication

All API endpoints require proper authentication:

- **User Endpoints**: Bearer token from OAuth flow
- **Admin Endpoints**: Bearer token with admin role

### Error Responses

```json
{
    "error": "invalid_request",
    "error_description": "The request is missing a required parameter",
    "error_uri": "https://docs.example.com/errors/invalid_request"
}
```

### Rate Limiting

API endpoints are rate-limited:

- **Public Endpoints**: 60 requests per minute
- **Authenticated Endpoints**: 1000 requests per hour
- **Admin Endpoints**: 5000 requests per hour

Rate limit headers:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 59
X-RateLimit-Reset: 1640995200
```

## ⚙️ Configuration

### Environment Variables

```env
# OAuth Configuration
OAUTH_ACCESS_TOKEN_LIFETIME=3600
OAUTH_REFRESH_TOKEN_LIFETIME=2592000
OAUTH_REQUIRE_PKCE=true
OAUTH_REQUIRE_HTTPS=true

# Security Configuration
OAUTH_ENABLE_RATE_LIMITING=true
OAUTH_ENABLE_GEO_RESTRICTIONS=false
OAUTH_MAX_REQUESTS_PER_MINUTE=60

# Brand Verification
OAUTH_AUTO_APPROVE_BASIC=false
OAUTH_VERIFICATION_EXPIRY_DAYS=365

# Device Authorization
OAUTH_DEVICE_CODE_LIFETIME=600
OAUTH_DEVICE_POLLING_INTERVAL=5
```

### Database Configuration

Run the migrations to set up the required database tables:

```bash
# Run OAuth migrations
./artisan migrate

# Seed default data
./artisan db:seed --class=OAuthSeeder
```

### Service Provider Registration

The OAuth services are automatically registered. To customize, modify `app/providers/oauth_service_provider.go`:

```go
func (p *OAuthServiceProvider) Register(container *container.Container) {
    // Register OAuth services
    container.Singleton("oauth.service", func() interface{} {
        return oauth.NewOAuthService(db, config)
    })
    
    // Register security service
    container.Singleton("oauth.security", func() interface{} {
        return oauth.NewSecurityService(db)
    })
}
```

## 🚀 Migration Guide

### From Basic OAuth to Google-like Features

1. **Run Database Migrations**
   ```bash
   ./artisan migrate
   ```

2. **Update Client Applications**
   - Implement incremental authorization flows
   - Update consent screen handling
   - Add device flow support if needed

3. **Configure Security Settings**
   - Enable rate limiting
   - Configure geographic restrictions
   - Set up security monitoring

4. **Brand Verification Setup**
   - Submit verification applications for existing clients
   - Implement domain verification
   - Upload required documents

5. **Admin Configuration**
   - Set up admin roles and permissions
   - Configure system policies
   - Enable audit logging

### Breaking Changes

- **Consent Screen**: Custom consent screens need updating
- **Token Format**: New token metadata fields added
- **API Endpoints**: Some endpoint URLs have changed
- **Security Headers**: Additional security headers required

### Backward Compatibility

The implementation maintains backward compatibility with:
- Existing OAuth 2.0 flows
- Current access tokens
- Existing client configurations

## 🤝 Support

For support and questions:

- **Documentation**: Check this guide and API documentation
- **Issues**: Report bugs on the project repository
- **Community**: Join the GoLaravel community forums
- **Enterprise**: Contact support for enterprise features

## 📄 License

This OAuth implementation is part of the GoLaravel framework and follows the same license terms.

---

*This documentation covers the Google-like OAuth features implemented in GoLaravel. For basic OAuth usage, refer to the main OAuth documentation.* 