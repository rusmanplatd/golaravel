# GoLaravel Framework Architecture Plan

## Overview
GoLaravel is a Go web framework inspired by Laravel's elegant architecture, providing a familiar structure for developers coming from PHP/Laravel while leveraging Go's performance and type safety.

## Core Architecture Principles

### 1. MVC Pattern
- **Models**: Data structures with validation and business logic
- **Views**: Template rendering (HTML, JSON responses)
- **Controllers**: HTTP request handling and response formatting

### 2. Dependency Injection
- Service container for managing dependencies
- Interface-based design for testability
- Constructor injection pattern

### 3. Middleware Pipeline
- Request/Response middleware chain
- Authentication, logging, CORS, rate limiting
- Similar to Laravel's middleware stack

### 4. Service Layer
- Business logic separation from controllers
- Domain-driven design principles
- Reusable service components

### 5. ULID-First Design
- **ULID for all IDs**: Universally Unique Lexicographically Sortable Identifiers
- **Benefits**: Sortable, URL-safe, 26 characters, timestamp-based
- **Database Performance**: Better indexing and range queries
- **Distributed Systems**: No collision risk, works across multiple instances

### 6. Audit Trail System
- **Comprehensive Tracking**: Who created/updated/deleted records
- **Compliance**: Built-in audit trail for regulatory requirements
- **Debugging**: Easy to trace data changes and user actions
- **Soft Deletes**: Preserve data integrity with soft deletion

### 7. Cursor-Based Pagination
- **Performance**: O(1) pagination vs O(n) offset-based
- **Consistency**: No duplicate/missing records during pagination
- **ULID Integration**: Leverage ULID's lexicographic ordering
- **Real-time Friendly**: Works well with live data updates

## Directory Structure

```
golaravel/
├── app/
│   ├── controllers/        # HTTP controllers
│   │   ├── api/           # API controllers
│   │   └── web/           # Web controllers
│   ├── models/            # Data models
│   ├── middleware/        # HTTP middleware
│   ├── services/          # Business logic services
│   ├── repositories/      # Data access layer
│   ├── providers/         # Service providers
│   ├── requests/          # Request validation
│   ├── responses/         # Response formatting
│   ├── events/            # Event definitions
│   ├── listeners/         # Event listeners
│   ├── jobs/              # Queue jobs
│   ├── notifications/     # Notification classes
│   └── oauth/             # OAuth2 related code
├── config/                # Configuration files
│   ├── app.go            # Application config
│   ├── database.go       # Database config
│   ├── cache.go          # Cache config
│   └── mail.go           # Mail config
├── database/
│   ├── migrations/        # Database migrations
│   ├── seeders/          # Database seeders
│   └── factories/        # Model factories
├── routes/               # Route definitions
│   ├── api.go           # API routes
│   ├── web.go           # Web routes
│   └── console.go       # Console routes
├── storage/
│   ├── logs/            # Log files
│   ├── cache/           # Cache files
│   └── uploads/         # File uploads
├── resources/
│   ├── views/           # HTML templates
│   ├── assets/          # CSS, JS, images
│   └── lang/            # Localization files
├── tests/               # Test files
│   ├── unit/           # Unit tests
│   ├── integration/    # Integration tests
│   └── fixtures/       # Test fixtures
├── cmd/                 # CLI commands (Artisan equivalent)
│   ├── main.go         # Main CLI entry point
│   └── commands/       # Individual commands
├── internal/            # Private framework code
│   ├── framework/      # Core framework
│   ├── container/      # DI container
│   ├── router/         # HTTP router
│   ├── database/       # Database layer
│   ├── cache/          # Caching layer
│   ├── queue/          # Job queue
│   ├── validation/     # Validation engine
│   ├── oauth/          # OAuth2 implementation
│   ├── activity/       # Activity logging
│   ├── events/         # Event system
│   ├── notifications/  # Notification system
│   └── middleware/     # Core middleware
├── pkg/                 # Public packages
│   ├── logger/         # Logging utilities
│   ├── helpers/        # Helper functions
│   └── errors/         # Error handling
├── main.go             # Application entry point
├── go.mod              # Go modules
├── go.sum              # Go modules checksum
├── .env                # Environment variables
├── .env.example        # Environment template
└── README.md           # Project documentation
```

## Core Components

### 1. Application Bootstrap (`internal/framework/application.go`)
```go
type Application struct {
    container *container.Container
    router    *router.Router
    config    *config.Config
    logger    logger.Logger
}

func NewApplication() *Application
func (app *Application) Boot() error
func (app *Application) Run() error
func (app *Application) RegisterProviders()
func (app *Application) RegisterMiddleware()
func (app *Application) RegisterRoutes()
```

### 2. Service Container (`internal/container/container.go`)
```go
type Container struct {
    bindings map[string]interface{}
    singletons map[string]interface{}
}

func (c *Container) Bind(key string, factory interface{})
func (c *Container) Singleton(key string, factory interface{})
func (c *Container) Make(key string) (interface{}, error)
func (c *Container) Resolve(target interface{}) error
```

### 3. HTTP Router (`internal/router/router.go`)
```go
type Router struct {
    engine *gin.Engine
    middleware []gin.HandlerFunc
    routes []Route
}

func NewRouter() *Router
func (r *Router) Group(prefix string, middleware ...gin.HandlerFunc) *RouterGroup
func (r *Router) GET(path string, handler gin.HandlerFunc)
func (r *Router) POST(path string, handler gin.HandlerFunc)
func (r *Router) Middleware(middleware ...gin.HandlerFunc)
```

### 4. Database Layer (`internal/database/database.go`)
```go
type Database struct {
    connections map[string]*gorm.DB
    config      *config.DatabaseConfig
}

func NewDatabase(config *config.DatabaseConfig) *Database
func (db *Database) Connection(name string) *gorm.DB
func (db *Database) Migrate() error
func (db *Database) Seed() error
```

### 5. Configuration System (`config/config.go`)
```go
type Config struct {
    App      AppConfig
    Database DatabaseConfig
    Cache    CacheConfig
    Mail     MailConfig
}

func LoadConfig() (*Config, error)
func (c *Config) Get(key string) interface{}
func (c *Config) Set(key string, value interface{})
```

## Key Features

### 1. Eloquent-like ORM with ULID and Audit Fields
```go
// Base model with ULID and audit fields
type BaseModel struct {
    ID        string    `json:"id" gorm:"primaryKey;type:char(26)"`
    CreatedAt time.Time `json:"created_at"`
    CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
    UpdatedAt time.Time `json:"updated_at"`
    UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`
    DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
    DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`
}

func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
    if m.ID == "" {
        m.ID = ulid.Make().String()
    }
    return nil
}

type User struct {
    BaseModel
    Name      string `json:"name" gorm:"not null"`
    Email     string `json:"email" gorm:"unique;not null"`
    Password  string `json:"-" gorm:"not null"`
    Roles     []Role `json:"roles" gorm:"many2many:user_roles;"`
}

func (u *User) Validate() error
func (u *User) HashPassword() error
func (u *User) HasRole(role string) bool
func (u *User) HasPermission(permission string) bool
```

### 2. Repository Pattern with Cursor Pagination
```go
type PaginatedResult struct {
    Data       interface{} `json:"data"`
    NextCursor *string     `json:"next_cursor"`
    PrevCursor *string     `json:"prev_cursor"`
    HasMore    bool        `json:"has_more"`
}

type UserRepositoryInterface interface {
    Create(user *User, createdBy string) error
    FindByID(id string) (*User, error)
    FindByEmail(email string) (*User, error)
    Update(user *User, updatedBy string) error
    Delete(id string, deletedBy string) error
    GetPaginated(cursor string, limit int, direction string) (*PaginatedResult, error)
}

type UserRepository struct {
    db *gorm.DB
}

func (r *UserRepository) GetPaginated(cursor string, limit int, direction string) (*PaginatedResult, error) {
    query := r.db.Model(&User{})
    
    if cursor != "" {
        if direction == "next" {
            query = query.Where("id > ?", cursor)
        } else {
            query = query.Where("id < ?", cursor)
        }
    }
    
    query = query.Order("id ASC").Limit(limit + 1)
    
    var users []User
    if err := query.Find(&users).Error; err != nil {
        return nil, err
    }
    
    hasMore := len(users) > limit
    if hasMore {
        users = users[:limit]
    }
    
    var nextCursor, prevCursor *string
    if len(users) > 0 {
        if hasMore {
            nextCursor = &users[len(users)-1].ID
        }
        if cursor != "" {
            prevCursor = &users[0].ID
        }
    }
    
    return &PaginatedResult{
        Data:       users,
        NextCursor: nextCursor,
        PrevCursor: prevCursor,
        HasMore:    hasMore,
    }, nil
}
```

### 3. Service Layer with Role Management
```go
type UserServiceInterface interface {
    CreateUser(req *requests.CreateUserRequest, createdBy string) (*User, error)
    GetUser(id string) (*User, error)
    UpdateUser(id string, req *requests.UpdateUserRequest, updatedBy string) (*User, error)
    DeleteUser(id string, deletedBy string) error
    GetUsersPaginated(cursor string, limit string) (*PaginatedResult, error)
    AssignRole(userID string, roleID string) error
    RemoveRole(userID string, roleID string) error
    CheckPermission(userID string, permission string) (bool, error)
}

type UserService struct {
    userRepo UserRepositoryInterface
    roleRepo RoleRepositoryInterface
    logger   logger.Logger
}

func (s *UserService) CheckPermission(userID string, permission string) (bool, error) {
    user, err := s.userRepo.FindByID(userID)
    if err != nil {
        return false, err
    }
    
    return user.HasPermission(permission), nil
}
```

### 4. Request Validation
```go
type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=2,max=100"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

func (r *CreateUserRequest) Validate() error
func (r *CreateUserRequest) Messages() map[string]string
```

### 5. Middleware System
```go
type AuthMiddleware struct {
    userService UserServiceInterface
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Authentication logic
        c.Next()
    }
}
```

### 6. Role and Permission System (Spatie-like)
```go
// Simple role and permission system
type Role struct {
    BaseModel
    Name        string       `json:"name" gorm:"unique;not null"`
    GuardName   string       `json:"guard_name" gorm:"not null;default:'web'"`
    Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions;"`
}

type Permission struct {
    BaseModel
    Name      string `json:"name" gorm:"unique;not null"`
    GuardName string `json:"guard_name" gorm:"not null;default:'web'"`
    Roles     []Role `json:"roles" gorm:"many2many:role_permissions;"`
}

type UserRole struct {
    UserID    string    `json:"user_id" gorm:"primaryKey;type:char(26)"`
    RoleID    string    `json:"role_id" gorm:"primaryKey;type:char(26)"`
    CreatedAt time.Time `json:"created_at"`
    CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
}

// Permission checking methods
func (u *User) HasRole(roleName string) bool
func (u *User) HasPermission(permissionName string) bool
func (u *User) HasAnyRole(roles ...string) bool
func (u *User) HasAllRoles(roles ...string) bool

// Role management service
type RoleServiceInterface interface {
    CreateRole(name string, permissions []string) (*Role, error)
    AssignPermissionToRole(roleID string, permissionID string) error
    CreatePermission(name string) (*Permission, error)
    GetUserRoles(userID string) ([]Role, error)
    GetUserPermissions(userID string) ([]Permission, error)
}
```

### 7. Permission Middleware
```go
type PermissionMiddleware struct {
    userService UserServiceInterface
}

func (m *PermissionMiddleware) RequirePermission(permission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id") // from auth middleware
        
        hasPermission, err := m.userService.CheckPermission(userID, permission)
        if err != nil || !hasPermission {
            c.JSON(403, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}

func (m *PermissionMiddleware) RequireRole(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id")
        
        user, err := m.userService.GetUser(userID)
        if err != nil || !user.HasRole(role) {
            c.JSON(403, gin.H{"error": "Insufficient role"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

### 8. Activity Logging System (Spatie-like)
```go
// Activity logging for audit trails
type ActivityLog struct {
    BaseModel
    LogName     string                 `json:"log_name" gorm:"index"`
    Description string                 `json:"description"`
    SubjectType string                 `json:"subject_type" gorm:"index"`
    SubjectID   string                 `json:"subject_id" gorm:"type:char(26);index"`
    CauserType  string                 `json:"causer_type" gorm:"index"`
    CauserID    string                 `json:"causer_id" gorm:"type:char(26);index"`
    Properties  map[string]interface{} `json:"properties" gorm:"type:jsonb"`
    Event       string                 `json:"event" gorm:"index"`
    BatchID     *string                `json:"batch_id,omitempty" gorm:"type:char(26);index"`
}

// Activity logger service
type ActivityLoggerInterface interface {
    Log(description string) *ActivityBuilder
    PerformOn(model interface{}) *ActivityBuilder
    CausedBy(user interface{}) *ActivityBuilder
    WithProperties(properties map[string]interface{}) *ActivityBuilder
    InLog(logName string) *ActivityBuilder
    Event(event string) *ActivityBuilder
    Save() error
}

// Usage example
func (s *UserService) CreateUser(req *requests.CreateUserRequest, createdBy string) (*User, error) {
    user := &User{
        Name:  req.Name,
        Email: req.Email,
    }
    
    if err := s.userRepo.Create(user, createdBy); err != nil {
        return nil, err
    }
    
    // Log the activity
    activity().Log("User created")
        .PerformOn(user)
        .CausedBy(createdBy)
        .WithProperties(map[string]interface{}{
            "attributes": user,
        })
        .InLog("user")
        .Event("created")
        .Save()
    
    return user, nil
}
```

### 9. OAuth2 Authentication System (Passport-like)
```go
// OAuth2 models
type OAuthClient struct {
    BaseModel
    Name         string `json:"name" gorm:"not null"`
    Secret       string `json:"secret" gorm:"not null"`
    RedirectURI  string `json:"redirect_uri"`
    Scopes       string `json:"scopes"`
    IsRevoked    bool   `json:"is_revoked" gorm:"default:false"`
    IsPersonal   bool   `json:"is_personal" gorm:"default:false"`
    IsPassword   bool   `json:"is_password" gorm:"default:false"`
}

type OAuthAccessToken struct {
    BaseModel
    UserID    string    `json:"user_id" gorm:"type:char(26);index"`
    ClientID  string    `json:"client_id" gorm:"type:char(26);index"`
    Name      string    `json:"name"`
    Scopes    string    `json:"scopes"`
    IsRevoked bool      `json:"is_revoked" gorm:"default:false"`
    ExpiresAt time.Time `json:"expires_at" gorm:"index"`
    User      User      `json:"user" gorm:"foreignKey:UserID"`
    Client    OAuthClient `json:"client" gorm:"foreignKey:ClientID"`
}

// OAuth2 service interface
type OAuthServiceInterface interface {
    CreateClient(name, redirectURI string, scopes []string) (*OAuthClient, error)
    IssueAccessToken(userID, clientID string, scopes []string) (*OAuthAccessToken, error)
    RefreshToken(refreshToken string) (*OAuthAccessToken, error)
    RevokeToken(tokenID string) error
    ValidateToken(token string) (*OAuthAccessToken, error)
    GetUserByToken(token string) (*User, error)
}

// OAuth2 middleware
type OAuthMiddleware struct {
    oauthService OAuthServiceInterface
}

func (m *OAuthMiddleware) Authenticate() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "Unauthorized"})
            c.Abort()
            return
        }
        
        // Remove "Bearer " prefix
        if len(token) > 7 && token[:7] == "Bearer " {
            token = token[7:]
        }
        
        accessToken, err := m.oauthService.ValidateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        c.Set("user_id", accessToken.UserID)
        c.Set("client_id", accessToken.ClientID)
        c.Set("scopes", accessToken.Scopes)
        
        c.Next()
    }
}
```

### 10. Rate Limiting and API Security
```go
// Rate limiting middleware
type RateLimiter struct {
    store cache.Store
}

func (rl *RateLimiter) Limit(requests int, window time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        key := fmt.Sprintf("rate_limit:%s", c.ClientIP())
        
        current, err := rl.store.Get(key)
        if err != nil {
            current = 0
        }
        
        if current.(int) >= requests {
            c.JSON(429, gin.H{
                "error": "Too many requests",
                "retry_after": window.Seconds(),
            })
            c.Abort()
            return
        }
        
        rl.store.Set(key, current.(int)+1, window)
        c.Next()
    }
}

// API versioning middleware
func APIVersion(version string) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Set("api_version", version)
        c.Header("API-Version", version)
        c.Next()
    }
}

// CORS middleware
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

### 11. CLI Commands (Artisan-like)
```go
type MakeControllerCommand struct {
    name string
}

func (cmd *MakeControllerCommand) Execute(args []string) error
func (cmd *MakeControllerCommand) Help() string

// OAuth2 CLI commands
type PassportInstallCommand struct{}
type PassportClientCommand struct{}
type PassportKeysCommand struct{}

// Additional CLI commands
type MakeMiddlewareCommand struct{}
type MakeServiceCommand struct{}
type MakeRepositoryCommand struct{}
type MakeNotificationCommand struct{}
type MakeJobCommand struct{}
type MakeEventCommand struct{}
type MakeListenerCommand struct{}

// Activity log commands
type ActivityLogClearCommand struct{}
type ActivityLogPruneCommand struct{}

// Queue commands
type QueueWorkCommand struct{}
type QueueRetryCommand struct{}
type QueueFailedCommand struct{}
type QueueClearCommand struct{}
```

## Database Layer Architecture

### 1. Connection Management
- Multiple database connections support
- Connection pooling
- Read/Write splitting capability
- Transaction management

### 2. Migration System
```go
type Migration struct {
    ID        string
    Batch     int
    CreatedAt time.Time
}

type Migrator interface {
    Up() error
    Down() error
    GetName() string
}
```

### 3. Query Builder
```go
type QueryBuilder struct {
    db    *gorm.DB
    table string
    query *gorm.DB
}

func (qb *QueryBuilder) Where(column, operator, value string) *QueryBuilder
func (qb *QueryBuilder) OrderBy(column, direction string) *QueryBuilder
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder
func (qb *QueryBuilder) Get() ([]map[string]interface{}, error)
```

## Caching Layer

### 1. Cache Interface
```go
type Cache interface {
    Get(key string) (interface{}, error)
    Set(key string, value interface{}, ttl time.Duration) error
    Delete(key string) error
    Clear() error
    Has(key string) bool
}
```

### 2. Cache Implementations
- Redis cache
- In-memory cache
- File-based cache

## Queue System

### 1. Job Interface
```go
type Job interface {
    Handle() error
    Failed(error) error
    GetName() string
    GetPayload() interface{}
}
```

### 2. Queue Implementations
- Redis queue
- Database queue
- In-memory queue

## Laravel-like Features

### 1. Activity Logging (Spatie-like)
- **Comprehensive Audit Trail**: Track all model changes and user activities
- **Flexible Logging**: Log any activity with custom properties and descriptions
- **Batch Operations**: Group related activities together with batch IDs
- **Polymorphic Relations**: Support for any model type as subject or causer
- **Query Interface**: Rich querying capabilities for activity logs

### 2. OAuth2 Server (Passport-like)
- **Full OAuth2 Implementation**: Authorization code, client credentials, password grants
- **JWT Token Support**: Secure, stateless authentication
- **Client Management**: Create and manage OAuth2 clients
- **Scope-based Authorization**: Fine-grained access control
- **Token Lifecycle**: Access tokens, refresh tokens, and revocation
- **Personal Access Tokens**: Simple API authentication for SPAs

### 3. API Security Features
- **Rate Limiting**: Configurable request throttling per IP/user
- **CORS Support**: Cross-origin resource sharing configuration
- **API Versioning**: Version-aware routing and responses
- **Request Validation**: Comprehensive input validation
- **Response Formatting**: Consistent API response structure

### 4. Advanced Middleware
```go
// Middleware stack examples
app.Use(
    middleware.CORS(),
    middleware.RateLimit(100, time.Hour),
    middleware.APIVersion("v1"),
    middleware.OAuth(),
    middleware.RequirePermission("api.read"),
    middleware.ActivityLogger(),
)
```

### 5. Event System
```go
type Event interface {
    GetName() string
    GetPayload() interface{}
}

type EventDispatcher interface {
    Dispatch(event Event) error
    Listen(eventName string, listener EventListener) error
}

// Usage example
func (s *UserService) CreateUser(req *CreateUserRequest) (*User, error) {
    user := &User{Name: req.Name, Email: req.Email}
    
    if err := s.userRepo.Create(user); err != nil {
        return nil, err
    }
    
    // Dispatch event
    s.eventDispatcher.Dispatch(&UserCreatedEvent{User: user})
    
    return user, nil
}
```

### 6. Notification System
```go
type Notification interface {
    Via() []string // channels: mail, database, slack, etc.
    ToMail() *MailMessage
    ToDatabase() map[string]interface{}
    ToSlack() *SlackMessage
}

type NotificationService interface {
    Send(notifiable interface{}, notification Notification) error
    SendNow(notifiable interface{}, notification Notification) error
}

// Usage example
type WelcomeNotification struct {
    User *User
}

func (n *WelcomeNotification) Via() []string {
    return []string{"mail", "database"}
}

func (n *WelcomeNotification) ToMail() *MailMessage {
    return &MailMessage{
        Subject: "Welcome to GoLaravel!",
        Template: "welcome",
        Data: map[string]interface{}{
            "user": n.User,
        },
    }
}
```

### 7. Job Queue with Retry Logic
```go
type JobQueue interface {
    Dispatch(job Job) error
    DispatchAfter(job Job, delay time.Duration) error
    DispatchOn(job Job, queue string) error
}

type RetryableJob struct {
    MaxRetries int
    BackoffDelay time.Duration
}

func (j *RetryableJob) ShouldRetry(attempt int, err error) bool {
    return attempt < j.MaxRetries
}

func (j *RetryableJob) GetBackoffDelay(attempt int) time.Duration {
    return j.BackoffDelay * time.Duration(attempt)
}
```

## Testing Strategy

### 1. Unit Testing
- Test all business logic in services
- Mock external dependencies
- Use table-driven tests

### 2. Integration Testing
- Test HTTP endpoints
- Test database operations
- Test middleware functionality

### 3. Test Helpers
```go
type TestCase struct {
    app    *Application
    db     *gorm.DB
    client *http.Client
}

func (tc *TestCase) SetUp()
func (tc *TestCase) TearDown()
func (tc *TestCase) CreateUser() *User
func (tc *TestCase) AssertJSON(response *http.Response, expected interface{})
```

## Performance Considerations

### 1. Connection Pooling
- Database connection pooling
- HTTP client pooling
- Cache connection pooling

### 2. Caching Strategy
- Response caching
- Query result caching
- Session caching

### 3. Async Processing
- Background job processing
- Event-driven architecture
- Queue-based processing

## Security Features

### 1. Authentication
- JWT token authentication
- Session-based authentication
- API key authentication

### 2. Authorization
- Role-based access control
- Policy-based authorization
- Middleware-based guards

### 3. Input Validation
- Request validation
- SQL injection prevention
- XSS protection

## Deployment Strategy

### 1. Configuration Management
- Environment-based configuration
- Secret management
- Feature flags

### 2. Logging and Monitoring
- Structured logging
- Error tracking
- Performance monitoring

### 3. Containerization
- Docker support
- Kubernetes deployment
- Health checks

## Key Dependencies

### Core Dependencies
- **github.com/oklog/ulid/v2** - ULID generation and parsing
- **github.com/gin-gonic/gin** - HTTP web framework
- **gorm.io/gorm** - ORM for database operations
- **github.com/go-playground/validator/v10** - Request validation
- **github.com/spf13/cobra** - CLI command framework
- **github.com/spf13/viper** - Configuration management
- **github.com/golang-jwt/jwt/v5** - JWT token handling
- **golang.org/x/crypto/bcrypt** - Password hashing

### OAuth2 and Security Dependencies
- **github.com/go-oauth2/oauth2/v4** - OAuth2 server implementation
- **github.com/golang-jwt/jwt/v5** - JWT token generation and validation
- **golang.org/x/time/rate** - Rate limiting functionality
- **github.com/rs/cors** - CORS middleware
- **crypto/rand** - Secure random generation for tokens

### Activity Logging Dependencies
- **encoding/json** - JSON serialization for activity properties
- **reflect** - Runtime reflection for model introspection
- **database/sql/driver** - Custom GORM data types

### Notification Dependencies
- **net/smtp** - Email sending
- **github.com/go-mail/mail** - Advanced email functionality
- **github.com/slack-go/slack** - Slack notifications
- **github.com/gorilla/websocket** - WebSocket notifications

### Database Drivers
- **gorm.io/driver/postgres** - PostgreSQL driver
- **gorm.io/driver/mysql** - MySQL driver
- **gorm.io/driver/sqlite** - SQLite driver

### Testing Dependencies
- **github.com/stretchr/testify** - Testing assertions and mocks
- **github.com/DATA-DOG/go-sqlmock** - SQL mocking for tests

## Implementation Benefits

### ULID Advantages
- **Sortable**: Natural ordering by creation time
- **Compact**: 26 characters vs 36 for UUID
- **URL-Safe**: No special characters
- **Collision-Free**: 128-bit randomness
- **Database-Friendly**: Better indexing performance

### Cursor Pagination Benefits
- **Consistent Results**: No duplicates during real-time updates
- **Performance**: O(1) complexity regardless of offset
- **Scalable**: Works efficiently with millions of records
- **Real-time**: Handles concurrent modifications gracefully

### Simple Role System Benefits
- **Easy to Understand**: Clear role-permission hierarchy
- **Flexible**: Supports multiple roles per user
- **Performant**: Efficient permission checking
- **Maintainable**: Simple to extend and modify

### Activity Logging Benefits
- **Complete Audit Trail**: Track all changes with who, what, when, and why
- **Compliance Ready**: Meet regulatory requirements for data tracking
- **Debugging Aid**: Easily trace issues and user actions
- **Flexible Properties**: Store custom data with each activity
- **Batch Operations**: Group related activities for better organization

### OAuth2 Server Benefits
- **Industry Standard**: Full OAuth2 specification compliance
- **Secure by Default**: JWT tokens with proper expiration and scopes
- **Scalable**: Stateless authentication suitable for microservices
- **Flexible Grants**: Support for various OAuth2 flows
- **Client Management**: Easy API client creation and management

### API Security Benefits
- **Rate Limiting**: Prevent abuse with configurable throttling
- **CORS Support**: Secure cross-origin requests
- **Version Management**: Maintain multiple API versions
- **Comprehensive Validation**: Input sanitization and validation
- **Consistent Responses**: Standardized error and success formats

### Event System Benefits
- **Decoupled Architecture**: Loose coupling between components
- **Extensible**: Easy to add new listeners without modifying existing code
- **Async Processing**: Handle events asynchronously for better performance
- **Testable**: Easy to test event-driven workflows
- **Scalable**: Distribute event processing across multiple workers

### Notification System Benefits
- **Multi-Channel**: Support for email, database, Slack, and custom channels
- **Flexible Templates**: Rich templating system for notifications
- **Queue Integration**: Async notification delivery
- **Personalization**: User-specific notification preferences
- **Reliable Delivery**: Retry mechanisms and failure handling

This architecture provides a solid foundation for building scalable web applications in Go while maintaining the familiar Laravel-like structure and patterns, with modern best practices for IDs, pagination, and access control. 