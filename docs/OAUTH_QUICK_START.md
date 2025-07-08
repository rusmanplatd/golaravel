# OAuth Quick Start Guide

Get up and running with GoLaravel's Google-like OAuth features in minutes!

## 🚀 Quick Setup

### 1. Run Database Migrations

```bash
# Run all OAuth migrations
./artisan migrate

# Verify tables were created
./artisan db:status
```

### 2. Create Your First OAuth Client

```bash
# Create a new OAuth client
./artisan oauth:client --name="My App" --redirect="https://myapp.com/callback"

# Output:
# Client ID: 01HX1234567890ABCDEFGHIJKL
# Client Secret: your-secret-here
```

### 3. Test Basic OAuth Flow

```javascript
// Redirect user to authorization
const authUrl = `https://your-domain.com/oauth/authorize?` +
  `client_id=01HX1234567890ABCDEFGHIJKL&` +
  `redirect_uri=https://myapp.com/callback&` +
  `response_type=code&` +
  `scope=profile email&` +
  `state=random-state-value`;

window.location.href = authUrl;
```

### 4. Exchange Code for Token

```javascript
// In your callback handler
const response = await fetch('https://your-domain.com/api/v1/oauth/token', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    grant_type: 'authorization_code',
    client_id: '01HX1234567890ABCDEFGHIJKL',
    client_secret: 'your-secret-here',
    code: 'auth-code-from-callback',
    redirect_uri: 'https://myapp.com/callback'
  })
});

const tokens = await response.json();
// tokens.access_token, tokens.refresh_token
```

## 🎯 Feature Quick Tests

### Test Incremental Authorization

```javascript
// Check if additional scopes are needed
const checkResponse = await fetch(
  '/api/v1/oauth/check-upgrade?client_id=your-client&required_scopes=write,admin',
  { headers: { 'Authorization': `Bearer ${accessToken}` }}
);

const check = await checkResponse.json();
if (check.upgrade_required) {
  // Request additional permissions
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
}
```

### Test Device Authorization

```javascript
// Step 1: Get device code
const deviceAuth = await fetch('/api/v1/oauth/device/authorize', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    client_id: 'your-client-id',
    scope: 'profile email'
  })
});

const authData = await deviceAuth.json();
console.log(`Visit: ${authData.verification_uri}`);
console.log(`Enter code: ${authData.user_code}`);

// Step 2: Poll for completion
const pollForToken = async () => {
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
    const tokens = await response.json();
    console.log('Success!', tokens.access_token);
  } else if (response.status === 428) {
    setTimeout(pollForToken, 5000); // Try again in 5 seconds
  }
};

pollForToken();
```

### Test Brand Verification

```javascript
// Submit verification request
const verification = await fetch('/api/v1/oauth/clients/your-client/verification', {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${accessToken}`,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    level: 'basic',
    domain: 'myapp.com',
    contact_email: 'contact@myapp.com',
    website_url: 'https://myapp.com',
    privacy_policy_url: 'https://myapp.com/privacy',
    terms_of_service_url: 'https://myapp.com/terms',
    description: 'My awesome application'
  })
});

const verificationData = await verification.json();
console.log('Verification token:', verificationData.verification_token);
```

## 🔧 Configuration Examples

### Basic Configuration

```env
# .env file
OAUTH_ACCESS_TOKEN_LIFETIME=3600
OAUTH_REFRESH_TOKEN_LIFETIME=2592000
OAUTH_REQUIRE_PKCE=true
OAUTH_ENABLE_RATE_LIMITING=true
```

### Security Configuration

```env
# Enhanced security
OAUTH_ENABLE_GEO_RESTRICTIONS=true
OAUTH_ALLOWED_COUNTRIES=US,CA,GB
OAUTH_MAX_REQUESTS_PER_MINUTE=60
OAUTH_ENABLE_SUSPICIOUS_ACTIVITY_DETECTION=true
```

## 🧪 Testing Endpoints

### Health Check

```bash
curl https://your-domain.com/.well-known/openid_configuration
```

### User Info

```bash
curl -H "Authorization: Bearer your-access-token" \
     https://your-domain.com/api/v1/oauth/userinfo
```

### Client Verification Status

```bash
curl https://your-domain.com/api/v1/oauth/clients/your-client-id/verification/status
```

## 📱 Frontend Integration

### React Example

```jsx
import { useState, useEffect } from 'react';

function OAuthButton() {
  const [user, setUser] = useState(null);

  const handleLogin = () => {
    const authUrl = `${process.env.REACT_APP_OAUTH_URL}/oauth/authorize?` +
      `client_id=${process.env.REACT_APP_CLIENT_ID}&` +
      `redirect_uri=${encodeURIComponent(window.location.origin + '/callback')}&` +
      `response_type=code&` +
      `scope=profile email&` +
      `state=${Math.random().toString(36)}`;
    
    window.location.href = authUrl;
  };

  return (
    <div>
      {user ? (
        <div>Welcome, {user.name}!</div>
      ) : (
        <button onClick={handleLogin}>
          Login with OAuth
        </button>
      )}
    </div>
  );
}
```

### Vue.js Example

```vue
<template>
  <div>
    <button v-if="!user" @click="login">Login with OAuth</button>
    <div v-else>Welcome, {{ user.name }}!</div>
  </div>
</template>

<script>
export default {
  data() {
    return {
      user: null
    };
  },
  methods: {
    login() {
      const authUrl = `${process.env.VUE_APP_OAUTH_URL}/oauth/authorize?` +
        `client_id=${process.env.VUE_APP_CLIENT_ID}&` +
        `redirect_uri=${encodeURIComponent(window.location.origin + '/callback')}&` +
        `response_type=code&` +
        `scope=profile email&` +
        `state=${Math.random().toString(36)}`;
      
      window.location.href = authUrl;
    }
  }
};
</script>
```

## 🛠️ CLI Commands

### OAuth Management

```bash
# Create OAuth client
./artisan oauth:client --name="App Name" --redirect="https://app.com/callback"

# List clients
./artisan oauth:clients

# Revoke client
./artisan oauth:revoke-client --client-id="client-id"

# Generate personal access token
./artisan oauth:personal-token --user-id="user-id" --scopes="read,write"
```

### Brand Verification

```bash
# List pending verifications
./artisan oauth:verifications --status=pending

# Approve verification
./artisan oauth:approve-verification --verification-id="verification-id"

# Reject verification
./artisan oauth:reject-verification --verification-id="verification-id" --reason="Reason"
```

### Device Authorization

```bash
# Cleanup expired device codes
./artisan oauth:cleanup-device-codes

# Device code statistics
./artisan oauth:device-stats
```

## 🐛 Troubleshooting

### Common Issues

**Invalid Client Error**
```bash
# Check if client exists
./artisan oauth:clients --client-id="your-client-id"

# Verify client is not revoked
./artisan oauth:client-status --client-id="your-client-id"
```

**Token Expired**
```javascript
// Refresh token
const response = await fetch('/api/v1/oauth/token', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    grant_type: 'refresh_token',
    refresh_token: 'your-refresh-token',
    client_id: 'your-client-id',
    client_secret: 'your-client-secret'
  })
});
```

**Rate Limited**
```javascript
// Check rate limit headers
console.log('Limit:', response.headers.get('X-RateLimit-Limit'));
console.log('Remaining:', response.headers.get('X-RateLimit-Remaining'));
console.log('Reset:', response.headers.get('X-RateLimit-Reset'));
```

### Debug Mode

```env
# Enable OAuth debug logging
OAUTH_DEBUG=true
LOG_LEVEL=debug
```

## 📖 Next Steps

1. **Read Full Documentation**: Check `docs/OAUTH_GOOGLE_FEATURES.md`
2. **Implement Security**: Configure rate limiting and geo-restrictions
3. **Brand Verification**: Submit your app for verification
4. **User Management**: Set up OAuth app management for users
5. **Admin Dashboard**: Configure admin access for monitoring

## 🔗 Useful Links

- [Full OAuth Documentation](./OAUTH_GOOGLE_FEATURES.md)
- [API Reference](./API_REFERENCE.md)
- [Security Best Practices](./SECURITY.md)
- [Migration Guide](./MIGRATION.md)

---

*Happy coding with GoLaravel's Google-like OAuth! 🚀* 