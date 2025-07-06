# GoLaravel Authentication System

This document describes the comprehensive authentication system implemented in the GoLaravel framework.

## Features

The authentication system provides the following features:

- **User Registration** with email verification
- **User Login** with JWT token generation
- **Forgot Password** with secure email-based reset
- **Password Reset** using secure tokens
- **Change Password** for authenticated users
- **Email Verification** with secure tokens
- **Profile Management** (get/update user profile)
- **Token Management** (refresh tokens, logout)
- **Role-Based Access Control** (RBAC)
- **Permission-Based Authorization**
- **OAuth2-like token system** with access and refresh tokens
- **Comprehensive Middleware** for authentication and authorization
- **Rate Limiting** for security
- **Audit Trail** with ULID-based IDs

## Architecture

### Models

1. **User** (`app/models/user.go`)
   - Base user model with ULID, audit fields
   - Password hashing with bcrypt
   - Email verification tracking
   - Role and permission relationships

2. **PasswordResetToken** (`app/models/password_reset_token.go`)
   - Secure token generation for password resets
   - Expiration and usage tracking
   - One-time use tokens

3. **EmailVerificationToken** (`app/models/email_verification_token.go`)
   - Secure token generation for email verification
   - Expiration and usage tracking
   - One-time use tokens

4. **Role & Permission** (`app/models/role.go`)
   - Role-based access control
   - Many-to-many relationships
   - Guard-based permissions

5. **OAuth Models** (`app/models/oauth.go`)
   - OAuth2-like access tokens
   - Refresh tokens
   - Client management

### Services

1. **AuthService** (`app/services/auth_service.go`)
   - Complete authentication business logic
   - Token management
   - Email sending integration
   - User status validation

2. **EmailService** (`internal/email/email_service.go`)
   - SMTP-based email sending
   - HTML email templates
   - Password reset and verification emails

### Controllers

1. **AuthController** (`app/controllers/api/AuthController.go`)
   - RESTful authentication endpoints
   - Request validation
   - Error handling
   - Response formatting

### Middleware

1. **AuthMiddleware** (`internal/middleware/auth.go`)
   - JWT token validation
   - User context injection
   - Enhanced authentication with user status checks
   - Role and permission checking

### Routes

1. **Auth Routes** (`routes/auth.go`)
   - Complete route setup
   - Middleware application
   - Rate limiting
   - Public and protected routes

## API Endpoints

### Public Endpoints (No Authentication Required)

#### Register User
```http
POST /api/auth/register
Content-Type: application/json

{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "password_confirmation": "password123"
}
```

#### Login
```http
POST /api/auth/login
Content-Type: application/json

{
    "email": "john@example.com",
    "password": "password123"
}
```

#### Forgot Password
```http
POST /api/auth/forgot-password
Content-Type: application/json

{
    "email": "john@example.com"
}
```

#### Reset Password
```http
POST /api/auth/reset-password
Content-Type: application/json

{
    "token": "reset_token_from_email",
    "email": "john@example.com",
    "password": "newpassword123",
    "password_confirmation": "newpassword123"
}
```

#### Verify Email
```http
POST /api/auth/verify-email
Content-Type: application/json

{
    "token": "verification_token_from_email",
    "email": "john@example.com"
}
```

#### Resend Verification
```http
POST /api/auth/resend-verification
Content-Type: application/json

{
    "email": "john@example.com"
}
```

#### Refresh Token
```http
POST /api/auth/refresh
Content-Type: application/json

{
    "refresh_token": "your_refresh_token"
}
```

### Protected Endpoints (Authentication Required)

#### Get Profile
```http
GET /api/auth/profile
Authorization: Bearer <access_token>
```

#### Update Profile
```http
PUT /api/auth/profile
Authorization: Bearer <access_token>
Content-Type: application/json

{
    "name": "John Smith",
    "email": "johnsmith@example.com",
    "avatar": "https://example.com/avatar.jpg"
}
```

#### Change Password
```http
POST /api/auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
    "current_password": "password123",
    "new_password": "newpassword123",
    "new_password_confirmation": "newpassword123"
}
```

#### Logout
```http
POST /api/auth/logout
Authorization: Bearer <access_token>
Content-Type: application/json

{
    "revoke_all_tokens": false
}
```

## Database Migrations

Run the following migrations to set up the database:

```sql
-- Users table (should already exist)
-- Password reset tokens table
-- Email verification tokens table
-- OAuth tables (access tokens, refresh tokens, clients)
-- Roles and permissions tables
```

Migration files are located in `database/migrations/`:
- `002_create_password_reset_tokens_table.sql`
- `003_create_email_verification_tokens_table.sql`

## Configuration

### Environment Variables

```env
# Database
DB_CONNECTION=postgres
DB_HOST=localhost
DB_PORT=5432
DB_DATABASE=golaravel
DB_USERNAME=postgres
DB_PASSWORD=Your_Strong_P455word

# Email
MAIL_MAILER=smtp
MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USERNAME=your-email@gmail.com
MAIL_PASSWORD=your-app-password
MAIL_FROM_ADDRESS=noreply@yourdomain.com
MAIL_FROM_NAME="Your App Name"

# App
APP_URL=https://api.yourdomain.com
FRONTEND_URL=https://app.yourdomain.com

# JWT
JWT_SECRET=your-jwt-secret-key
JWT_ISSUER=https://yourdomain.com
```

## Security Features

1. **Password Hashing**: bcrypt with salt
2. **Secure Tokens**: Cryptographically secure random tokens
3. **Token Expiration**: All tokens have expiration times
4. **One-time Use**: Reset and verification tokens are single-use
5. **Rate Limiting**: Prevents brute force attacks
6. **CORS Protection**: Configurable CORS settings
7. **Input Validation**: Comprehensive request validation
8. **SQL Injection Protection**: Parameterized queries with GORM
9. **JWT Security**: RS256 signing with RSA keys
10. **Audit Trail**: Complete logging of authentication events

## Middleware Usage

### Basic Authentication
```go
router.Use(middleware.AuthMiddleware(oauthService))
```

### Enhanced Authentication with User Status Checks
```go
router.Use(middleware.EnhancedAuthMiddleware(oauthService, true, true))
// Parameters: requireEmailVerification, requireActiveUser
```

### Role-Based Access Control
```go
router.Use(middleware.RequireRole("admin", "moderator"))
```

### Permission-Based Access Control
```go
router.Use(middleware.RequirePermission("users.create", "users.update"))
```

### Email Verification Required
```go
router.Use(middleware.RequireEmailVerification())
```

### Active User Required
```go
router.Use(middleware.RequireActiveUser())
```

## Response Format

All API responses follow a consistent format:

### Success Response
```json
{
    "success": true,
    "message": "Operation successful",
    "data": {
        // Response data
    },
    "timestamp": "2024-01-01T12:00:00Z"
}
```

### Error Response
```json
{
    "success": false,
    "message": "Error message",
    "errors": {
        // Detailed error information
    },
    "timestamp": "2024-01-01T12:00:00Z"
}
```

### Authentication Response
```json
{
    "success": true,
    "message": "Login successful",
    "data": {
        "access_token": "eyJhbGciOiJSUzI1NiIs...",
        "token_type": "Bearer",
        "expires_in": 86400,
        "refresh_token": "01HQZX...",
        "scope": "*",
        "user": {
            "id": "01HQZX...",
            "name": "John Doe",
            "email": "john@example.com",
            "email_verified_at": "2024-01-01T12:00:00Z",
            "is_active": true,
            "roles": [
                {
                    "id": "01HQZX...",
                    "name": "user",
                    "permissions": []
                }
            ]
        }
    }
}
```

## Error Codes

- **400 Bad Request**: Invalid request data
- **401 Unauthorized**: Authentication required or invalid credentials
- **403 Forbidden**: Insufficient permissions or account restrictions
- **404 Not Found**: Resource not found
- **422 Unprocessable Entity**: Validation errors
- **429 Too Many Requests**: Rate limit exceeded
- **500 Internal Server Error**: Server error

## Best Practices

1. **Always use HTTPS** in production
2. **Implement proper CORS** settings
3. **Use environment variables** for sensitive configuration
4. **Enable rate limiting** on authentication endpoints
5. **Log authentication events** for security monitoring
6. **Regularly rotate JWT signing keys**
7. **Implement proper session management**
8. **Use secure password policies**
9. **Enable email verification** for new accounts
10. **Implement account lockout** for failed login attempts

## Testing

The authentication system includes comprehensive tests covering:

- User registration and validation
- Login and token generation
- Password reset flow
- Email verification flow
- Middleware functionality
- Role and permission checking
- Error handling
- Security features

Run tests with:
```bash
go test ./app/services/... -v
go test ./app/controllers/... -v
go test ./internal/middleware/... -v
```

## Contributing

When contributing to the authentication system:

1. Follow the established patterns and conventions
2. Add comprehensive tests for new features
3. Update documentation for API changes
4. Ensure security best practices are followed
5. Test with real email providers
6. Validate all input data
7. Handle errors gracefully
8. Log important events

## Support

For issues or questions about the authentication system:

1. Check the documentation first
2. Review the test files for examples
3. Examine the middleware implementations
4. Check the service layer for business logic
5. Validate database migrations are applied
6. Verify environment configuration
7. Test with proper SMTP settings 