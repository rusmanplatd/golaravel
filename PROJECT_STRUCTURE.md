# GoLaravel Framework - Project Structure

## Overview

GoLaravel is a Go framework inspired by Laravel's architecture, providing MVC pattern, routing, middleware, ORM-like functionality, and CLI tools. This document outlines the complete project structure and explains the purpose of each component.

## Root Directory Structure

```
golaravel/
├── app/                    # Application layer (MVC components)
├── cmd/                    # CLI commands (Artisan equivalent)
├── config/                 # Configuration files
├── database/               # Database migrations, seeders, factories
├── docs/                   # Project documentation
├── examples/               # Usage examples
├── internal/               # Private framework code
├── pkg/                    # Public packages
├── public/                 # Web assets and entry point
├── resources/              # Views, assets, localization
├── routes/                 # Route definitions
├── storage/                # File storage, logs, cache
├── tests/                  # Test files
├── main.go                 # Application entry point
└── go.mod                  # Go module definition
```

## Application Layer (`app/`)

The `app/` directory contains the core application components following the MVC pattern:

### Controllers (`app/controllers/`)
- **Purpose**: Handle HTTP requests and responses
- **Structure**:
  - `api/` - API controllers for REST endpoints
  - `web/` - Web controllers for traditional web routes
  - `base_controller.go` - Base controller with common functionality

### Models (`app/models/`)
- **Purpose**: Data models and business entities
- **Key Features**:
  - All models embed `BaseModel` with ULID and audit fields
  - Soft delete support
  - GORM integration
  - **Key Models**:
    - `user.go` - User entity with role-based permissions
    - `role.go` - Role and permission system (Spatie-inspired)
    - `activity_log.go` - Audit trail system
    - `oauth.go` - OAuth2 authentication system
    - `tenant.go` - Multi-tenancy support

### Services (`app/services/`)
- **Purpose**: Business logic layer
- **Pattern**: Interface-based dependency injection
- **Examples**: `user_service.go`, `auth_service.go`, `role_permission_service.go`

### Repositories (`app/repositories/`)
- **Purpose**: Data access layer
- **Pattern**: Repository pattern with interfaces
- **Features**: CRUD operations, cursor-based pagination, tenant scoping

### Middleware (`app/middleware/`)
- **Purpose**: HTTP middleware for cross-cutting concerns
- **Examples**: Authentication, authorization, activity logging

### Other Components
- **Events** (`app/events/`) - Event system for decoupled communication
- **Listeners** (`app/listeners/`) - Event handlers
- **Jobs** (`app/jobs/`) - Background job processing
- **Policies** (`app/policies/`) - Authorization policies
- **Requests** (`app/requests/`) - Request validation
- **Resources** (`app/resources/`) - API resource transformations
- **Facades** (`app/facades/`) - Static proxy interfaces

## CLI Commands (`cmd/`)

Artisan-equivalent CLI commands for development and maintenance:

- **Database**: `migrate.go`, `seed.go`, `db.go`
- **Code Generation**: `make.go`, `model.go`, `factory.go`
- **Authentication**: `auth.go`, `passport.go`
- **Maintenance**: `cache.go`, `optimize.go`, `maintenance.go`
- **Development**: `serve.go`, `tinker.go`

## Internal Framework (`internal/`)

Private framework components not exposed to applications:

### Core Systems
- **Database** (`internal/database/`) - ORM and query builder
- **Router** (`internal/router/`) - HTTP routing system
- **Middleware** (`internal/middleware/`) - Built-in middleware
- **Authentication** (`internal/auth/`) - Auth system core
- **Cache** (`internal/cache/`) - Multi-driver caching
- **Queue** (`internal/queue/`) - Job queue system

### Advanced Features
- **Broadcasting** (`internal/broadcasting/`) - Real-time events
- **Notifications** (`internal/notifications/`) - Multi-channel notifications
- **OAuth** (`internal/oauth/`) - OAuth2 server implementation
- **Storage** (`internal/storage/`) - File storage abstraction
- **Observability** (`internal/observability/`) - Monitoring and metrics

## Database Layer (`database/`)

### Migrations (`database/migrations/`)
SQL migration files with timestamp-based ordering:
- User and authentication tables
- Role and permission system
- OAuth2 tables
- Activity logging
- Multi-tenancy support

### Seeders (`database/seeders/`)
Database seeding for development and testing:
- Default roles and permissions
- Sample users
- Test data

### Factories (`database/factories/`)
Model factories for testing and seeding:
- User factory with realistic data
- Tenant factory for multi-tenancy testing

## Resources and Views (`resources/`)

### Views (`resources/views/`)
HTML templates organized by feature:
- **Admin Panel**: User management, roles, permissions, activity logs
- **Authentication**: Login, registration, password reset
- **Layouts**: Base templates and components

### Assets (`resources/assets/`)
Frontend assets:
- CSS stylesheets
- JavaScript files
- Images and fonts

### Localization (`resources/lang/`)
Multi-language support with JSON files.

## Configuration (`config/`)

Configuration management with environment variable support:
- Database connections
- Cache drivers
- Mail settings
- Storage configurations

## Routes (`routes/`)

Route definitions organized by type:
- **API Routes** (`routes/api/`) - RESTful API endpoints
- **Web Routes** (`routes/web/`) - Traditional web routes

## Storage (`storage/`)

File storage organization:
- **App** (`storage/app/`) - Application files
- **Cache** (`storage/cache/`) - Cache files
- **Logs** (`storage/logs/`) - Application logs
- **Uploads** (`storage/uploads/`) - User uploads

## Key Architectural Decisions

### 1. ULID for All IDs
- **Rationale**: Lexicographically sortable, URL-safe, globally unique
- **Implementation**: Auto-generated in `BaseModel.BeforeCreate()`
- **Benefits**: Natural ordering, better performance than UUID

### 2. Audit Trail System
All models include audit fields:
- `created_at`, `created_by` - Creation tracking
- `updated_at`, `updated_by` - Modification tracking
- `deleted_at`, `deleted_by` - Soft deletion tracking

### 3. Role-Based Access Control (RBAC)
Spatie-inspired permission system:
- Roles contain multiple permissions
- Users can have multiple roles
- Guard-based permission checking
- Middleware for route protection

### 4. Multi-Tenancy Support
- Tenant-scoped repositories
- Automatic tenant filtering
- Isolated data per tenant

### 5. OAuth2 Authentication
Laravel Passport-inspired OAuth2 server:
- Personal access tokens
- Authorization code flow
- Refresh token support
- Scope-based permissions

### 6. Activity Logging
Comprehensive audit trail:
- All model changes tracked
- User action logging
- Batch operation support
- JSON property storage

### 7. Cursor-Based Pagination
- Better performance than offset pagination
- Consistent results during data changes
- ULID-based ordering

## Development Patterns

### 1. Dependency Injection
- Interface-based service layer
- Constructor injection in controllers
- Service provider registration

### 2. Repository Pattern
- Data access abstraction
- Interface-based repositories
- Tenant-aware implementations

### 3. Event-Driven Architecture
- Domain events for business logic
- Async event processing
- Decoupled system components

### 4. Middleware Pipeline
- Request/response processing
- Cross-cutting concerns
- Composable middleware stack

## Testing Strategy

### Structure
- **Unit Tests**: Business logic testing
- **Integration Tests**: End-to-end testing
- **Factory-Based**: Realistic test data

### Patterns
- Table-driven tests
- Mock external dependencies
- Test database isolation

## File Naming Conventions

### Go Files
- **Controllers**: `PascalCase` + `Controller` suffix
- **Models**: `PascalCase` singular
- **Services**: `PascalCase` + `Service` suffix
- **Repositories**: `PascalCase` + `Repository` suffix

### Database
- **Tables**: `snake_case` plural
- **Columns**: `snake_case`
- **Migrations**: Timestamp + descriptive name

### Routes
- **URLs**: `kebab-case`
- **API Endpoints**: RESTful conventions

## Performance Considerations

### Database
- Connection pooling
- Query optimization
- Index strategy for ULIDs
- Soft delete performance

### Caching
- Multi-driver support
- Query result caching
- Session caching
- Template caching

### Background Processing
- Job queue system
- Async event processing
- Batch operations

## Security Features

### Authentication
- Multi-factor authentication
- OAuth2 server
- Session management
- Password hashing (bcrypt)

### Authorization
- Role-based permissions
- Policy-based authorization
- API token scoping
- CSRF protection

### Auditing
- Complete activity logging
- User action tracking
- Data change history
- Security event monitoring

This structure provides a solid foundation for building scalable, maintainable web applications with Go while maintaining the familiar Laravel development experience. 