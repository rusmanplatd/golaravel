# GoLaravel Framework - Cursor Rules & Development Guidelines

## Overview

This document outlines the development rules, coding standards, and architectural guidelines for the GoLaravel framework. These rules ensure consistency, maintainability, and adherence to Go best practices while maintaining Laravel-like conventions.

## Project Philosophy

GoLaravel aims to bring Laravel's elegant syntax and developer experience to the Go ecosystem while maintaining Go's performance characteristics and type safety. The framework follows these core principles:

1. **Developer Experience First**: Intuitive APIs and familiar Laravel patterns
2. **Type Safety**: Leverage Go's type system for compile-time error detection
3. **Performance**: Maintain Go's performance advantages
4. **Scalability**: Support for large-scale applications
5. **Testability**: Built-in testing support and dependency injection

## Go Best Practices

### Code Style and Formatting

#### 1. Use `gofmt` for Consistent Formatting
```bash
# Format all Go files
gofmt -w .

# Check formatting
gofmt -l .
```

#### 2. Follow Go Naming Conventions
```go
// ✅ Good - Exported types use PascalCase
type UserController struct {}
type UserService interface {}

// ✅ Good - Unexported types use camelCase
type userRepository struct {}
type configManager struct {}

// ❌ Bad - Inconsistent naming
type user_controller struct {}
type UserSERVICE interface {}
```

#### 3. Use Meaningful Names
```go
// ✅ Good - Clear, descriptive names
func (s *UserService) CreateUserWithValidation(req CreateUserRequest) (*User, error)
func (r *UserRepository) FindByEmailAndTenant(email, tenantID string) (*User, error)

// ❌ Bad - Vague or abbreviated names
func (s *UserService) Create(req interface{}) (interface{}, error)
func (r *UserRepository) Find(e, t string) (*User, error)
```

#### 4. Avoid Generic Names
```go
// ❌ Bad - Using generic terms like 'enhanced', 'advanced', 'comprehensive'
type EnhancedUserService struct {}
type AdvancedAuthMiddleware struct {}
type ComprehensiveValidator struct {}

// ✅ Good - Specific, descriptive names
type UserService struct {}
type JWTAuthMiddleware struct {}
type RequestValidator struct {}
```

### Function and Method Guidelines

#### 1. Keep Functions Small and Focused
```go
// ✅ Good - Single responsibility, max 50 lines
func (s *UserService) CreateUser(req CreateUserRequest) (*User, error) {
    if err := s.validateCreateRequest(req); err != nil {
        return nil, err
    }
    
    hashedPassword, err := s.hashPassword(req.Password)
    if err != nil {
        return nil, err
    }
    
    user := &User{
        Email:    req.Email,
        Password: hashedPassword,
        Name:     req.Name,
    }
    
    return s.userRepository.Create(user)
}

// Helper methods for complex operations
func (s *UserService) validateCreateRequest(req CreateUserRequest) error {
    // Validation logic
}

func (s *UserService) hashPassword(password string) (string, error) {
    // Password hashing logic
}
```

#### 2. Use Interfaces for Dependency Injection
```go
// ✅ Good - Interface-based dependency injection
type UserServiceInterface interface {
    CreateUser(req CreateUserRequest) (*User, error)
    GetUser(id string) (*User, error)
    UpdateUser(id string, req UpdateUserRequest) (*User, error)
    DeleteUser(id string) error
}

type UserService struct {
    userRepository UserRepositoryInterface
    emailService   EmailServiceInterface
}

func NewUserService(userRepo UserRepositoryInterface, emailSvc EmailServiceInterface) UserServiceInterface {
    return &UserService{
        userRepository: userRepo,
        emailService:   emailSvc,
    }
}
```

### Error Handling

#### 1. Always Handle Errors Explicitly
```go
// ✅ Good - Explicit error handling
func (s *UserService) CreateUser(req CreateUserRequest) (*User, error) {
    user, err := s.userRepository.Create(req.ToUser())
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    if err := s.emailService.SendWelcomeEmail(user.Email); err != nil {
        // Log error but don't fail the operation
        log.Printf("failed to send welcome email: %v", err)
    }
    
    return user, nil
}

// ❌ Bad - Ignoring errors
func (s *UserService) CreateUser(req CreateUserRequest) (*User, error) {
    user, _ := s.userRepository.Create(req.ToUser()) // Don't ignore errors
    s.emailService.SendWelcomeEmail(user.Email)      // Don't ignore errors
    return user, nil
}
```

#### 2. Use Custom Error Types
```go
// ✅ Good - Custom error types for domain-specific errors
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error on field %s: %s", e.Field, e.Message)
}

type NotFoundError struct {
    Resource string
    ID       string
}

func (e NotFoundError) Error() string {
    return fmt.Sprintf("%s with ID %s not found", e.Resource, e.ID)
}
```

#### 3. Wrap Errors with Context
```go
// ✅ Good - Adding context to errors
func (r *UserRepository) FindByID(id string) (*User, error) {
    var user User
    err := r.db.Where("id = ?", id).First(&user).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, NotFoundError{Resource: "User", ID: id}
        }
        return nil, fmt.Errorf("failed to find user with ID %s: %w", id, err)
    }
    return &user, nil
}
```

## Laravel-like Architecture Rules

### Directory Structure and Organization

#### 1. Follow Laravel-inspired Directory Structure
```
app/
├── controllers/     # HTTP controllers (thin layer)
├── models/         # Data models with business logic
├── services/       # Business logic layer
├── repositories/   # Data access layer
├── middleware/     # HTTP middleware
├── requests/       # Request validation
├── resources/      # API resource transformations
├── policies/       # Authorization policies
├── events/         # Domain events
├── listeners/      # Event handlers
├── jobs/           # Background jobs
├── mail/           # Email templates and logic
└── providers/      # Service providers
```

#### 2. Naming Conventions

##### Controllers
```go
// ✅ Good - PascalCase with "Controller" suffix
type UserController struct {
    userService UserServiceInterface
}

type AuthController struct {
    authService AuthServiceInterface
}

// ❌ Bad - Inconsistent naming
type user_controller struct {}
type authCTRL struct {}
```

##### Models
```go
// ✅ Good - PascalCase singular
type User struct {
    BaseModel
    Email    string `json:"email" gorm:"unique;not null"`
    Password string `json:"-" gorm:"not null"`
    Name     string `json:"name" gorm:"not null"`
}

type BlogPost struct {
    BaseModel
    Title   string `json:"title" gorm:"not null"`
    Content string `json:"content" gorm:"type:text"`
    UserID  string `json:"user_id" gorm:"type:char(26)"`
}

// ❌ Bad - Plural or inconsistent naming
type Users struct {} // Should be User
type blog_post struct {} // Should be BlogPost
```

##### Services
```go
// ✅ Good - PascalCase with "Service" suffix
type UserService struct {
    userRepository UserRepositoryInterface
}

type EmailService struct {
    mailDriver MailDriverInterface
}

// ❌ Bad - Missing suffix or inconsistent naming
type UserLogic struct {}
type email_service struct {}
```

##### Database Tables
```sql
-- ✅ Good - snake_case plural
CREATE TABLE users (...);
CREATE TABLE blog_posts (...);
CREATE TABLE user_roles (...);

-- ❌ Bad - Inconsistent naming
CREATE TABLE User (...);
CREATE TABLE blogPost (...);
```

### ID and Database Standards

#### 1. ULID for All Primary Keys
```go
// ✅ Good - ULID implementation in BaseModel with Eloquent functionality
type BaseModel struct {
    ID        string     `json:"id" gorm:"primaryKey;type:char(26)"`
    CreatedAt time.Time  `json:"created_at"`
    CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
    UpdatedAt time.Time  `json:"updated_at"`
    UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
    DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
    DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`

    // Eloquent functionality
    database.EloquentModel `json:"-" gorm:"-"`
    relationshipManager    *database.RelationshipManager `json:"-" gorm:"-"`
    scopeManager           *database.ScopeManager        `json:"-" gorm:"-"`
}

func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
    if m.ID == "" {
        m.ID = ulid.Make().String()
    }
    return nil
}

// Additional helper methods for audit trail
func (m *BaseModel) SetCreatedBy(userID string) {
    m.CreatedBy = userID
}

func (m *BaseModel) SetUpdatedBy(userID string) {
    m.UpdatedBy = userID
}

func (m *BaseModel) SetDeletedBy(userID string) {
    now := time.Now()
    m.DeletedAt = &now
    m.DeletedBy = &userID
}

// Eloquent-style relationship and scope management
func (m *BaseModel) InitializeEloquent(db *gorm.DB) {
    m.EloquentModel.SetDB(db)
    m.relationshipManager = database.NewRelationshipManager(m, db)
    m.scopeManager = database.NewScopeManager()
    m.scopeManager.AddGlobalScope(&database.SoftDeleteScope{})
}
```

#### 2. Audit Fields in All Models
```go
// ✅ Good - All models embed BaseModel with audit fields
type User struct {
    BaseModel  // Provides ID, timestamps, and audit fields
    Email      string `json:"email" gorm:"unique;not null"`
    Password   string `json:"-" gorm:"not null"`
    Name       string `json:"name" gorm:"not null"`
}

// ✅ Good - Foreign keys use ULID
type BlogPost struct {
    BaseModel
    Title    string `json:"title" gorm:"not null"`
    Content  string `json:"content" gorm:"type:text"`
    UserID   string `json:"user_id" gorm:"type:char(26)"` // ULID foreign key
    User     User   `json:"user" gorm:"foreignKey:UserID"`
}
```

#### 3. Soft Deletes Implementation
```go
// ✅ Good - Soft delete with audit trail
func (r *UserRepository) Delete(id string, deletedBy string) error {
    now := time.Now()
    return r.db.Model(&User{}).
        Where("id = ? AND deleted_at IS NULL", id).
        Updates(map[string]interface{}{
            "deleted_at": &now,
            "deleted_by": deletedBy,
            "updated_at": now,
            "updated_by": deletedBy,
        }).Error
}
```

### Framework Patterns

#### 1. Controllers - Keep Them Thin
```go
// ✅ Good - Thin controller, delegates to service
type UserController struct {
    userService UserServiceInterface
}

func (c *UserController) CreateUser(ctx *gin.Context) {
    var req CreateUserRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.Error(ctx, http.StatusBadRequest, "Invalid request format")
        return
    }
    
    // Get current user for audit trail
    currentUser := auth.GetCurrentUser(ctx)
    req.CreatedBy = currentUser.ID
    
    user, err := c.userService.CreateUser(req)
    if err != nil {
        if validationErr, ok := err.(ValidationError); ok {
            response.ValidationError(ctx, validationErr)
            return
        }
        response.Error(ctx, http.StatusInternalServerError, "Failed to create user")
        return
    }
    
    response.Success(ctx, UserResource{}.Transform(user))
}

// ❌ Bad - Fat controller with business logic
func (c *UserController) CreateUser(ctx *gin.Context) {
    var req CreateUserRequest
    ctx.ShouldBindJSON(&req)
    
    // Validation logic (should be in service)
    if req.Email == "" {
        response.Error(ctx, 400, "Email required")
        return
    }
    
    // Business logic (should be in service)
    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
    
    // Database operations (should be in repository)
    user := User{
        Email:    req.Email,
        Password: string(hashedPassword),
        Name:     req.Name,
    }
    db.Create(&user)
    
    response.Success(ctx, user)
}
```

#### 2. Services - Business Logic Layer
```go
// ✅ Good - Service with comprehensive dependency injection
type UserService struct {
    *BaseService
    userRepo              repositories.UserRepositoryInterface
    rolePermissionService RolePermissionServiceInterface
    validator             *validator.Validate
}

func NewUserService(
    db *database.Database,
    logger logger.Logger,
    userRepo repositories.UserRepositoryInterface,
    rolePermissionService RolePermissionServiceInterface,
) UserServiceInterface {
    return &UserService{
        BaseService:           NewBaseService(db, logger),
        userRepo:              userRepo,
        rolePermissionService: rolePermissionService,
        validator:             validator.New(),
    }
}

// ✅ Good - BaseService provides common functionality
type BaseService struct {
    db     *database.Database
    logger logger.Logger
    ctx    context.Context
}

func (s *BaseService) Transaction(fn func(*gorm.DB) error) error {
    if s.db == nil {
        return errors.New("database not initialized")
    }
    return s.db.Transaction(fn)
}

func (s *BaseService) HandleError(err error, message string) error {
    s.LogError(message, logger.ErrorField(err))
    return fmt.Errorf("%s: %w", message, err)
}

// ✅ Good - Service method with comprehensive error handling and validation
func (s *UserService) Register(req *RegisterRequest) (*models.User, error) {
    // Validate request
    if err := s.validator.Struct(req); err != nil {
        return nil, s.HandleError(err, "validation failed for user registration")
    }

    // Check if user already exists
    existingUser, err := s.userRepo.FindByEmail(req.Email)
    if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, s.HandleError(err, "failed to check existing user")
    }
    if existingUser != nil {
        return nil, fmt.Errorf("user with email %s already exists", req.Email)
    }

    // Create new user with transaction
    var user *models.User
    err = s.Transaction(func(tx *gorm.DB) error {
        user = &models.User{
            Name:     req.Name,
            Email:    strings.ToLower(req.Email),
            Password: req.Password, // Will be hashed in BeforeCreate hook
            IsActive: true,
        }

        // Create user in database
        if err := s.userRepo.CreateUser(user); err != nil {
            return err
        }

        // Assign default role
        defaultRole, err := s.rolePermissionService.GetRoleByName("user", "web")
        if err == nil {
            s.rolePermissionService.AssignRoleToUser(user.ID, defaultRole.ID)
        }

        return nil
    })

    if err != nil {
        return nil, s.HandleError(err, "failed to create user")
    }

    s.LogInfo("User registered successfully", logger.String("email", user.Email))
    return user, nil
}
```

#### 3. Repository Pattern
```go
// ✅ Good - Repository interface with comprehensive methods
type UserRepositoryInterface interface {
    BaseRepositoryInterface
    
    // User-specific methods
    CreateUser(user *models.User) error
    FindByID(id string) (*models.User, error)
    FindByEmail(email string) (*models.User, error)
    UpdateUser(user *models.User) error
    DeleteUser(id string) error
    GetUsersWithPagination(page, perPage int) (*repositories.PaginationResult, error)
    GetUsersWithCursor(cursor string, limit int) (*repositories.CursorPaginationResult, error)
    
    // Role and permission methods
    AssignRoleToUser(userID, roleID string, teamID ...string) error
    RevokeRoleFromUser(userID, roleID string, teamID ...string) error
    GetUserRoles(userID string) ([]models.Role, error)
    GetUserPermissions(userID string) ([]models.Permission, error)
}

// ✅ Good - BaseRepository interface for common operations
type BaseRepositoryInterface interface {
    Create(model interface{}) error
    Update(model interface{}) error
    Delete(id string) error
    SoftDelete(id string, deletedBy string) error
    FindByID(id string, model interface{}) error
    FindAll(models interface{}) error
    FindWithPagination(models interface{}, page, perPage int) (*PaginationResult, error)
    FindWithCursor(models interface{}, cursor string, limit int) (*CursorPaginationResult, error)
    Count(model interface{}) (int64, error)
    Exists(id string, model interface{}) (bool, error)
    SetDB(db *database.Database)
    SetContext(ctx context.Context)
    GetDB() *gorm.DB
    Transaction(fn func(*gorm.DB) error) error
}

// ✅ Good - Repository implementation extending BaseRepository
type UserRepository struct {
    *BaseRepository
}

func NewUserRepository(db *database.Database) UserRepositoryInterface {
    return &UserRepository{
        BaseRepository: NewBaseRepository(db),
    }
}

func (r *UserRepository) CreateUser(user *models.User) error {
    if err := r.GetDB().Create(user).Error; err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    return nil
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
    var user models.User
    if err := r.GetDB().Where("email = ? AND deleted_at IS NULL", email).First(&user).Error; err != nil {
        return nil, err
    }
    return &user, nil
}

// ✅ Good - Cursor-based pagination implementation
func (r *UserRepository) GetUsersWithCursor(cursor string, limit int) (*repositories.CursorPaginationResult, error) {
    var users []models.User
    query := r.GetDB().Where("deleted_at IS NULL").Order("id ASC")
    
    if cursor != "" {
        query = query.Where("id > ?", cursor)
    }
    
    if err := query.Limit(limit + 1).Find(&users).Error; err != nil {
        return nil, fmt.Errorf("failed to get paginated users: %w", err)
    }
    
    hasMore := len(users) > limit
    if hasMore {
        users = users[:limit]
    }
    
    var nextCursor *string
    if hasMore && len(users) > 0 {
        cursor := users[len(users)-1].ID
        nextCursor = &cursor
    }
    
    return &repositories.CursorPaginationResult{
        Data:       users,
        NextCursor: nextCursor,
        HasMore:    hasMore,
    }, nil
}

// ✅ Good - Traditional pagination implementation
func (r *UserRepository) GetUsersWithPagination(page, perPage int) (*repositories.PaginationResult, error) {
    var users []models.User
    var total int64
    
    db := r.GetDB().Where("deleted_at IS NULL")
    
    // Count total records
    if err := db.Model(&models.User{}).Count(&total).Error; err != nil {
        return nil, fmt.Errorf("failed to count users: %w", err)
    }
    
    // Calculate pagination
    offset := (page - 1) * perPage
    lastPage := int((total + int64(perPage) - 1) / int64(perPage))
    
    // Get paginated data
    if err := db.Offset(offset).Limit(perPage).Find(&users).Error; err != nil {
        return nil, fmt.Errorf("failed to get paginated users: %w", err)
    }
    
    return &repositories.PaginationResult{
        Data:        users,
        Total:       total,
        PerPage:     perPage,
        CurrentPage: page,
        LastPage:    lastPage,
        From:        offset + 1,
        To:          offset + len(users),
    }, nil
}
```

#### 4. Middleware Pattern
```go
// ✅ Good - Standard Go middleware pattern
func AuthMiddleware(authService AuthServiceInterface) gin.HandlerFunc {
    return func(ctx *gin.Context) {
        token := extractToken(ctx)
        if token == "" {
            response.Error(ctx, http.StatusUnauthorized, "Missing authentication token")
            ctx.Abort()
            return
        }
        
        user, err := authService.ValidateToken(token)
        if err != nil {
            response.Error(ctx, http.StatusUnauthorized, "Invalid authentication token")
            ctx.Abort()
            return
        }
        
        // Store user in context
        ctx.Set("user", user)
        ctx.Next()
    }
}

// ✅ Good - Permission middleware
func RequirePermission(permission string) gin.HandlerFunc {
    return func(ctx *gin.Context) {
        user := auth.GetCurrentUser(ctx)
        if user == nil {
            response.Error(ctx, http.StatusUnauthorized, "Authentication required")
            ctx.Abort()
            return
        }
        
        if !user.HasPermission(permission) {
            response.Error(ctx, http.StatusForbidden, "Insufficient permissions")
            ctx.Abort()
            return
        }
        
        ctx.Next()
    }
}
```

### Role-Based Access Control (RBAC)

#### 1. Role and Permission Models
```go
// ✅ Good - Advanced Spatie-inspired RBAC with hierarchy
type Role struct {
    BaseModel
    Name        string       `json:"name" gorm:"unique;not null" validate:"required,min=2,max=50"`
    GuardName   string       `json:"guard_name" gorm:"not null;default:'web'" validate:"required"`
    Description string       `json:"description,omitempty"`
    ParentID    *string      `json:"parent_id,omitempty" gorm:"type:char(26)"`
    Level       int          `json:"level" gorm:"default:0"`
    Path        string       `json:"path,omitempty"`
    Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
    Users       []User       `json:"users,omitempty" gorm:"many2many:user_roles;"`
    Parent      *Role        `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
    Children    []Role       `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

type Permission struct {
    BaseModel
    Name        string `json:"name" gorm:"unique;not null" validate:"required,min=2,max=100"`
    GuardName   string `json:"guard_name" gorm:"not null;default:'web'" validate:"required"`
    Description string `json:"description,omitempty"`
    Roles       []Role `json:"roles,omitempty" gorm:"many2many:role_permissions;"`
    Users       []User `json:"users,omitempty" gorm:"many2many:user_permissions;"`
}

// ✅ Good - User with roles and direct permissions
type User struct {
    BaseModel
    Name            string     `json:"name" gorm:"not null" validate:"required,min=2,max=100"`
    Email           string     `json:"email" gorm:"unique;not null" validate:"required,email"`
    EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
    Password        string     `json:"-" gorm:"not null" validate:"required,min=8"`
    IsActive        bool       `json:"is_active" gorm:"default:true"`
    LastLoginAt     *time.Time `json:"last_login_at,omitempty"`

    // Relationships
    Roles       []Role       `json:"roles,omitempty" gorm:"many2many:user_roles;"`
    Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:user_permissions;"`
    Tenants     []Tenant     `json:"tenants,omitempty" gorm:"many2many:user_tenants;"`
}

// ✅ Good - Advanced permission checking with wildcard support
func (u *User) HasRole(roleName string) bool {
    for _, role := range u.Roles {
        if role.Name == roleName {
            return true
        }
    }
    return false
}

func (u *User) HasPermission(permissionName string) bool {
    // Check direct permissions first
    for _, permission := range u.Permissions {
        if permission.Name == permissionName || traits.MatchesWildcard(permission.Name, permissionName) {
            return true
        }
    }

    // Check permissions via roles
    for _, role := range u.Roles {
        if role.HasPermission(permissionName) || role.HasWildcardPermission(permissionName) {
            return true
        }
    }
    return false
}

// ✅ Good - Role permission checking with wildcard support
func (r *Role) HasPermission(permissionName string) bool {
    for _, permission := range r.Permissions {
        if permission.Name == permissionName {
            return true
        }
    }
    return false
}

func (r *Role) HasWildcardPermission(permissionName string) bool {
    for _, permission := range r.Permissions {
        if traits.MatchesWildcard(permission.Name, permissionName) {
            return true
        }
    }
    return false
}

// ✅ Good - Wildcard permission matching
func MatchesWildcard(wildcard, permission string) bool {
    if wildcard == "*" {
        return true
    }

    // Handle patterns like "users.*"
    if strings.HasSuffix(wildcard, ".*") {
        prefix := strings.TrimSuffix(wildcard, ".*")
        return strings.HasPrefix(permission, prefix+".") && len(permission) > len(prefix)+1
    }

    // Handle patterns like "users.view.*"
    if strings.HasSuffix(wildcard, "*") {
        prefix := strings.TrimSuffix(wildcard, "*")
        return strings.HasPrefix(permission, prefix)
    }

    return false
}
```

#### 2. Route Protection
```go
// ✅ Good - Route protection with middleware
func SetupRoutes(r *gin.Engine, controllers *Controllers) {
    api := r.Group("/api/v1")
    api.Use(middleware.AuthMiddleware(controllers.AuthService))
    
    // User management routes - require specific permissions
    users := api.Group("/users")
    users.GET("", middleware.RequirePermission("users.view"), controllers.User.GetUsers)
    users.POST("", middleware.RequirePermission("users.create"), controllers.User.CreateUser)
    users.PUT("/:id", middleware.RequirePermission("users.update"), controllers.User.UpdateUser)
    users.DELETE("/:id", middleware.RequirePermission("users.delete"), controllers.User.DeleteUser)
    
    // Admin routes - require admin role
    admin := api.Group("/admin")
    admin.Use(middleware.RequireRole("admin"))
    admin.GET("/dashboard", controllers.Admin.Dashboard)
}
```

### Activity Logging

#### 1. Activity Log Model
```go
// ✅ Good - Comprehensive activity logging (Spatie-inspired)
type ActivityLog struct {
    BaseModel

    // Log information
    LogName     string `json:"log_name" gorm:"index"`
    Description string `json:"description" gorm:"not null"`

    // Subject information (the model being acted upon)
    SubjectType string `json:"subject_type" gorm:"index"`
    SubjectID   string `json:"subject_id" gorm:"type:char(26);index"`

    // Causer information (who performed the action)
    CauserType string  `json:"causer_type" gorm:"index"`
    CauserID   *string `json:"causer_id,omitempty" gorm:"type:char(26);index"`

    // Additional data
    Properties map[string]interface{} `json:"properties" gorm:"type:jsonb"`
    Event      string                 `json:"event" gorm:"index"`
    BatchID    *string                `json:"batch_id,omitempty" gorm:"type:char(26);index"`
}

// Helper methods for activity log
func (al *ActivityLog) IsForSubject(subjectType, subjectID string) bool {
    return al.SubjectType == subjectType && al.SubjectID == subjectID
}

func (al *ActivityLog) IsCausedBy(causerType, causerID string) bool {
    if al.CauserID == nil {
        return causerID == ""
    }
    return al.CauserType == causerType && *al.CauserID == causerID
}

// Common activity log constants
const (
    // Log names
    LogNameDefault  = "default"
    LogNameAuth     = "auth"
    LogNameAdmin    = "admin"
    LogNameSecurity = "security"
    LogNameAPI      = "api"
    LogNameSystem   = "system"

    // Common events
    EventCreated  = "created"
    EventUpdated  = "updated"
    EventDeleted  = "deleted"
    EventRestored = "restored"
    EventViewed   = "viewed"
    EventLogin    = "login"
    EventLogout   = "logout"
)
```

#### 2. Activity Logger Interface
```go
// ✅ Good - Fluent activity logging interface
type ActivityLoggerInterface interface {
    Log(description string) ActivityBuilderInterface
}

type ActivityBuilderInterface interface {
    PerformOn(model interface{}) ActivityBuilderInterface
    CausedBy(user interface{}) ActivityBuilderInterface
    WithProperties(properties map[string]interface{}) ActivityBuilderInterface
    InLog(logName string) ActivityBuilderInterface
    WithEvent(event string) ActivityBuilderInterface
    Save() error
}

// Usage example
activityLogger.Log("User password changed").
    PerformOn(user).
    CausedBy(currentUser).
    WithProperties(map[string]interface{}{
        "ip_address": ctx.ClientIP(),
        "user_agent": ctx.GetHeader("User-Agent"),
    }).
    InLog("security").
    Save()
```

### Configuration Management

#### 1. Environment-based Configuration
```go
// ✅ Good - Structured configuration with environment variables
type Config struct {
    App      AppConfig      `mapstructure:"app"`
    Database DatabaseConfig `mapstructure:"database"`
    Cache    CacheConfig    `mapstructure:"cache"`
    Mail     MailConfig     `mapstructure:"mail"`
    OAuth    OAuthConfig    `mapstructure:"oauth"`
}

type AppConfig struct {
    Name        string `mapstructure:"name" default:"GoLaravel"`
    Environment string `mapstructure:"env" default:"development"`
    Debug       bool   `mapstructure:"debug" default:"true"`
    URL         string `mapstructure:"url" default:"http://localhost:8080"`
    Port        int    `mapstructure:"port" default:"8080"`
}

type DatabaseConfig struct {
    Connection string `mapstructure:"connection" default:"postgres"`
    Host       string `mapstructure:"host" default:"localhost"`
    Port       int    `mapstructure:"port" default:"5432"`
    Database   string `mapstructure:"database"`
    Username   string `mapstructure:"username"`
    Password   string `mapstructure:"password"`
}
```

## Testing Guidelines

### 1. Unit Testing Structure
```go
// ✅ Good - Table-driven tests
func TestUserService_CreateUser(t *testing.T) {
    tests := []struct {
        name           string
        request        CreateUserRequest
        mockSetup      func(*mocks.UserRepository, *mocks.EmailService)
        expectedError  string
        expectedResult *User
    }{
        {
            name: "successful user creation",
            request: CreateUserRequest{
                Email:     "test@example.com",
                Password:  "password123",
                Name:      "Test User",
                CreatedBy: "admin-ulid",
            },
            mockSetup: func(userRepo *mocks.UserRepository, emailSvc *mocks.EmailService) {
                userRepo.On("FindByEmail", "test@example.com").Return(nil, nil)
                userRepo.On("Create", mock.AnythingOfType("*User")).Return(&User{
                    BaseModel: BaseModel{ID: "user-ulid"},
                    Email:     "test@example.com",
                    Name:      "Test User",
                }, nil)
                emailSvc.On("SendWelcomeEmail", "test@example.com").Return(nil)
            },
            expectedResult: &User{
                BaseModel: BaseModel{ID: "user-ulid"},
                Email:     "test@example.com",
                Name:      "Test User",
            },
        },
        {
            name: "duplicate email error",
            request: CreateUserRequest{
                Email:     "existing@example.com",
                Password:  "password123",
                Name:      "Test User",
                CreatedBy: "admin-ulid",
            },
            mockSetup: func(userRepo *mocks.UserRepository, emailSvc *mocks.EmailService) {
                userRepo.On("FindByEmail", "existing@example.com").Return(&User{
                    Email: "existing@example.com",
                }, nil)
            },
            expectedError: "Email already exists",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup mocks
            userRepo := &mocks.UserRepository{}
            emailSvc := &mocks.EmailService{}
            activityLogger := &mocks.ActivityLogger{}
            
            if tt.mockSetup != nil {
                tt.mockSetup(userRepo, emailSvc)
            }
            
            // Create service
            service := NewUserService(userRepo, emailSvc, activityLogger)
            
            // Execute test
            result, err := service.CreateUser(tt.request)
            
            // Assertions
            if tt.expectedError != "" {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.expectedError)
                assert.Nil(t, result)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expectedResult.Email, result.Email)
                assert.Equal(t, tt.expectedResult.Name, result.Name)
            }
            
            // Verify mocks
            userRepo.AssertExpectations(t)
            emailSvc.AssertExpectations(t)
        })
    }
}
```

### 2. Integration Testing
```go
// ✅ Good - Integration test with test database
func TestUserController_CreateUser_Integration(t *testing.T) {
    // Setup test database
    testDB := setupTestDatabase(t)
    defer cleanupTestDatabase(t, testDB)
    
    // Setup dependencies
    userRepo := repositories.NewUserRepository(testDB)
    emailSvc := &mocks.EmailService{}
    activityLogger := &mocks.ActivityLogger{}
    userService := services.NewUserService(userRepo, emailSvc, activityLogger)
    controller := controllers.NewUserController(userService)
    
    // Setup test server
    router := gin.New()
    router.POST("/users", controller.CreateUser)
    
    // Test data
    requestBody := CreateUserRequest{
        Email:    "test@example.com",
        Password: "password123",
        Name:     "Test User",
    }
    
    // Execute request
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/users", jsonReader(requestBody))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    // Assertions
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    
    // Verify user was created in database
    var user User
    err = testDB.Where("email = ?", "test@example.com").First(&user).Error
    assert.NoError(t, err)
    assert.Equal(t, "Test User", user.Name)
}
```

## Performance Guidelines

### 1. Database Optimization
```go
// ✅ Good - Efficient pagination with ULID ordering
func (r *UserRepository) GetPaginated(cursor string, limit int, filters UserFilters) (*PaginatedResult[User], error) {
    query := r.db.Model(&User{}).
        Where("deleted_at IS NULL").
        Order("id ASC") // ULID provides natural ordering
    
    // Apply filters
    if filters.Email != "" {
        query = query.Where("email ILIKE ?", "%"+filters.Email+"%")
    }
    if filters.Role != "" {
        query = query.Joins("JOIN user_roles ON users.id = user_roles.user_id").
            Joins("JOIN roles ON user_roles.role_id = roles.id").
            Where("roles.name = ?", filters.Role)
    }
    
    // Cursor-based pagination
    if cursor != "" {
        query = query.Where("id > ?", cursor)
    }
    
    var users []User
    if err := query.Limit(limit + 1).Find(&users).Error; err != nil {
        return nil, fmt.Errorf("failed to get paginated users: %w", err)
    }
    
    hasNext := len(users) > limit
    if hasNext {
        users = users[:limit]
    }
    
    var nextCursor string
    if hasNext && len(users) > 0 {
        nextCursor = users[len(users)-1].ID
    }
    
    return &PaginatedResult[User]{
        Data:       users,
        NextCursor: nextCursor,
        HasNext:    hasNext,
    }, nil
}
```

### 2. Caching Strategy
```go
// ✅ Good - Service-level caching
type UserService struct {
    userRepository UserRepositoryInterface
    cache          CacheInterface
}

func (s *UserService) GetUser(id string) (*User, error) {
    // Check cache first
    cacheKey := fmt.Sprintf("user:%s", id)
    if cached, err := s.cache.Get(cacheKey); err == nil {
        var user User
        if err := json.Unmarshal(cached, &user); err == nil {
            return &user, nil
        }
    }
    
    // Get from database
    user, err := s.userRepository.FindByID(id)
    if err != nil {
        return nil, err
    }
    
    // Cache the result
    if userJSON, err := json.Marshal(user); err == nil {
        s.cache.Set(cacheKey, userJSON, 15*time.Minute)
    }
    
    return user, nil
}

func (s *UserService) UpdateUser(id string, req UpdateUserRequest) (*User, error) {
    user, err := s.userRepository.Update(id, req.ToMap())
    if err != nil {
        return nil, err
    }
    
    // Invalidate cache
    cacheKey := fmt.Sprintf("user:%s", id)
    s.cache.Delete(cacheKey)
    
    return user, nil
}
```

## Security Best Practices

### 1. Input Validation
```go
// ✅ Good - Comprehensive request validation
type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email,max=255"`
    Password string `json:"password" validate:"required,min=8,max=72"`
    Name     string `json:"name" validate:"required,min=2,max=100"`
}

func (r CreateUserRequest) Validate() error {
    validate := validator.New()
    
    if err := validate.Struct(r); err != nil {
        var validationErrors []ValidationError
        for _, err := range err.(validator.ValidationErrors) {
            validationErrors = append(validationErrors, ValidationError{
                Field:   strings.ToLower(err.Field()),
                Message: getValidationMessage(err),
            })
        }
        return MultipleValidationErrors{Errors: validationErrors}
    }
    
    // Custom validation
    if err := r.validatePassword(); err != nil {
        return err
    }
    
    return nil
}

func (r CreateUserRequest) validatePassword() error {
    // Check password complexity
    if !regexp.MustCompile(`[A-Z]`).MatchString(r.Password) {
        return ValidationError{Field: "password", Message: "must contain at least one uppercase letter"}
    }
    if !regexp.MustCompile(`[a-z]`).MatchString(r.Password) {
        return ValidationError{Field: "password", Message: "must contain at least one lowercase letter"}
    }
    if !regexp.MustCompile(`[0-9]`).MatchString(r.Password) {
        return ValidationError{Field: "password", Message: "must contain at least one number"}
    }
    return nil
}
```

### 2. Authentication and Authorization
```go
// ✅ Good - Secure JWT token handling
type AuthService struct {
    userRepository UserRepositoryInterface
    jwtSecret      string
    tokenExpiry    time.Duration
}

func (s *AuthService) GenerateToken(user *User) (string, error) {
    claims := jwt.MapClaims{
        "user_id": user.ID,
        "email":   user.Email,
        "exp":     time.Now().Add(s.tokenExpiry).Unix(),
        "iat":     time.Now().Unix(),
        "sub":     user.ID,
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (*User, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(s.jwtSecret), nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("invalid token: %w", err)
    }
    
    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        userID, ok := claims["user_id"].(string)
        if !ok {
            return nil, fmt.Errorf("invalid user_id in token")
        }
        
        user, err := s.userRepository.FindByID(userID)
        if err != nil {
            return nil, fmt.Errorf("user not found: %w", err)
        }
        
        return user, nil
    }
    
    return nil, fmt.Errorf("invalid token claims")
}
```

## Import Organization

### 1. Standard Import Grouping
```go
// ✅ Good - Properly organized imports
package controllers

import (
    // Standard library imports
    "context"
    "fmt"
    "net/http"
    "time"
    
    // Third-party imports
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
    "gorm.io/gorm"
    
    // Local imports
    "yourproject/app/models"
    "yourproject/app/requests"
    "yourproject/app/services"
    "yourproject/internal/response"
)
```

## Commit Message Standards

### 1. Conventional Commits Format
```
feat: add user role management system
fix: resolve ULID generation race condition
docs: update API documentation for authentication
style: format code according to gofmt standards
refactor: extract common validation logic to base service
test: add integration tests for user controller
chore: update dependencies to latest versions
```

### 2. Detailed Commit Messages
```
feat: implement OAuth2 authorization server

- Add OAuth2 client, access token, and refresh token models
- Implement authorization code flow with PKCE support
- Add token introspection and revocation endpoints
- Include comprehensive test coverage for OAuth2 flows
- Update documentation with OAuth2 setup instructions

Closes #123
```

## Development Commands

### 1. Server Management
```bash
# Start development server
go run main.go serve

# Kill running server (if needed)
lsof -i :8080
kill $pid

# Run with hot reload (if air is installed)
air
```

### 2. Database Operations
```bash
# Run migrations
go run main.go migrate

# Rollback migrations
go run main.go migrate:rollback

# Seed database
go run main.go seed

# Reset database
go run main.go migrate:reset
```

### 3. Code Generation
```bash
# Generate model
go run main.go make:model User

# Generate controller
go run main.go make:controller UserController

# Generate service
go run main.go make:service UserService

# Generate repository
go run main.go make:repository UserRepository
```

This comprehensive set of rules ensures consistent, maintainable, and scalable Go code that follows Laravel-inspired patterns while leveraging Go's strengths. 