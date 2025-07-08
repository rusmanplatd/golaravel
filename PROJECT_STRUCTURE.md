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
- **Purpose**: Data models and business entities with rich functionality
- **Key Features**:
  - All models embed `BaseModel` with ULID and comprehensive audit fields
  - Eloquent-style relationship management and query scopes
  - Soft delete support with audit trail
  - GORM integration with custom hooks and methods
  - **Key Models**:
    - `user.go` - User entity with hierarchical role-based permissions, multi-tenant support
    - `role.go` - Role and permission system with inheritance and wildcard support
    - `activity_log.go` - Comprehensive audit trail with subject-causer pattern
    - `oauth.go` - Complete OAuth2 server implementation (clients, tokens, scopes)
    - `tenant.go` - Multi-tenancy with role-based access per tenant
    - `session.go` - Advanced session management with device tracking and security
    - `notification.go` - Multi-channel notification system with preferences
    - `file.go` - File management with variants, sharing, and processing
    - `setting.go` - Hierarchical settings system with user overrides

### Services (`app/services/`)
- **Purpose**: Business logic layer with comprehensive functionality
- **Pattern**: Interface-based dependency injection with base service inheritance
- **Key Features**:
  - All services extend `BaseService` with database, logger, and context management
  - Transaction support for multi-step operations
  - Comprehensive error handling and logging
  - **Service Examples**:
    - `user_service.go` - User management with role assignment and validation
    - `auth_service.go` - Complete authentication with multi-tenant support
    - `role_permission_service.go` - RBAC management with hierarchy support
    - `session_service.go` - Session lifecycle and device management
    - `file_service.go` - File upload, processing, and sharing
    - `setting_service.go` - Configuration management with user overrides
    - `notification_service.go` - Multi-channel notification delivery

### Repositories (`app/repositories/`)
- **Purpose**: Data access layer with advanced query capabilities
- **Pattern**: Repository pattern with interfaces extending `BaseRepository`
- **Features**: 
  - Standard CRUD operations with soft delete support
  - Cursor-based and offset pagination with comprehensive metadata
  - Advanced filtering, searching, and sorting capabilities
  - Tenant-scoped data access with automatic filtering
  - Transaction support and context management
  - **Pagination Types**:
    - `PaginationResult` - Traditional offset-based pagination
    - `CursorPaginationResult` - Performance-optimized cursor pagination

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

Comprehensive Artisan-equivalent CLI commands for development and maintenance:

### Database Operations
- **Migrations**: `migrate`, `migrate:fresh`, `migrate:refresh`, `migrate:rollback`, `migrate:status`
- **Seeding**: `db:seed`, with class-specific and environment-specific options
- **Database Management**: `db:wipe`, `db:status`, `db:backup`, `db:restore`

### Code Generation (`make:*`)
- **Models**: `make:model` with migration and factory options
- **Controllers**: `make:controller` with resource and API variants
- **Services**: `make:service` with interface generation
- **Repositories**: `make:repository` with interface patterns
- **Middleware**: `make:middleware` with various templates
- **Requests**: `make:request` with validation rules
- **Events/Listeners**: `make:event`, `make:listener`
- **Jobs**: `make:job` for background processing
- **Notifications**: `make:notification` with multiple channels

### Authentication & Authorization
- **Auth Scaffolding**: `auth:install`, `auth:scaffold`, `auth:views`
- **User Management**: `auth:user:create`, `auth:user:password`, `auth:user:verify`
- **Session Management**: `auth:sessions:clear`, `auth:sessions:list`
- **Token Management**: `auth:tokens:create`, `auth:tokens:revoke`, `auth:tokens:list`
- **OAuth2**: `passport:install`, `passport:keys`, `passport:client:create`
- **Sanctum**: `sanctum:install`, `sanctum:tokens:*`, `sanctum:prune-expired`

### Performance & Optimization
- **Caching**: `cache:clear`, `cache:config`, `cache:view`, `cache:route`, `cache:stats`
- **Optimization**: `optimize`, `optimize:clear` for production performance
- **Compilation**: `clear-compiled` for development cleanup

### Development Tools
- **Server**: `serve` with configurable host and port
- **Interactive Shell**: `tinker` for REPL-style interaction
- **Routes**: `route:list`, `route:cache`, `route:clear`
- **Configuration**: `config:cache`, `config:clear`
- **Views**: `view:cache`, `view:clear`

### Maintenance & Monitoring
- **Maintenance Mode**: `down`, `up` with custom messages and bypasses
- **Logs**: `logs:clear`, `logs:tail`, `logs:stats`, `logs:rotate`
- **Queues**: `queue:work`, `queue:restart`, `queue:retry`, `queue:failed`
- **Events**: `event:generate`, `event:list`, `event:cache`, `event:test`
- **Notifications**: `notification:send`, `notification:cleanup`, `notification:stats`

### Internationalization
- **Language**: `lang:publish`, `lang:js`, `lang:validate`, `lang:stats`

### Package Management
- **Packages**: `package:discover`, `package:list`, `package:install`, `package:publish`

### API Documentation
- **OpenAPI**: `openapi:generate`, `openapi:validate`, `openapi:serve`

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
- **Implementation**: Auto-generated in `BaseModel.BeforeCreate()` using `ulid.Make().String()`
- **Benefits**: Natural ordering, better performance than UUID, 26-character fixed length
- **Storage**: All IDs use `char(26)` database type for optimal performance

### 2. Comprehensive Audit Trail System
All models embed `BaseModel` with complete audit tracking:
- `created_at`, `created_by` - Creation tracking with timestamp and user ID
- `updated_at`, `updated_by` - Modification tracking with timestamp and user ID  
- `deleted_at`, `deleted_by` - Soft deletion tracking with timestamp and user ID
- **Additional Features**: Automatic ULID generation, Eloquent-style functionality, relationship management

### 3. Role-Based Access Control (RBAC)
Spatie-inspired permission system with advanced features:
- **Hierarchical Roles**: Parent-child role relationships with path-based inheritance
- **Wildcard Permissions**: Support for patterns like `users.*` and `admin.*`
- **Guard-based System**: Multiple guards (web, api) for different contexts
- **Direct User Permissions**: Users can have direct permissions beyond role-based ones
- **Team/Tenant Scoping**: Role and permission assignments can be scoped to specific tenants
- **Trait-based Implementation**: `HasRoles` trait provides permission checking utilities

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

### 6. Activity Logging (Spatie-inspired)
Comprehensive audit trail system:
- **Subject-Causer Pattern**: Track what was changed and who changed it
- **Flexible Property Storage**: JSONB properties for storing change details
- **Event-based Logging**: Support for custom events (created, updated, deleted, etc.)
- **Batch Operations**: Group related activities with batch IDs
- **Log Namespacing**: Organize logs by categories (auth, admin, security, api)
- **Morph Relationships**: Track activities across different model types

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