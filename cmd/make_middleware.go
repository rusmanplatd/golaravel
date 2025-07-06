package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var makeMiddlewareCmd = &cobra.Command{
	Use:   "make:middleware [name]",
	Short: "Create a new middleware",
	Long:  `Create a new middleware with optional authentication, rate limiting, and custom logic.`,
	Args:  cobra.ExactArgs(1),
	Run:   runMakeMiddleware,
}

var (
	middlewareAuth      bool
	middlewareRateLimit bool
	middlewareTerminate bool
	middlewareGlobal    bool
)

func init() {
	makeMiddlewareCmd.Flags().BoolVar(&middlewareAuth, "auth", false, "Generate authentication middleware")
	makeMiddlewareCmd.Flags().BoolVar(&middlewareRateLimit, "rate-limit", false, "Generate rate limiting middleware")
	makeMiddlewareCmd.Flags().BoolVar(&middlewareTerminate, "terminate", false, "Add terminate method")
	makeMiddlewareCmd.Flags().BoolVar(&middlewareGlobal, "global", false, "Register middleware globally")
}

func runMakeMiddleware(cmd *cobra.Command, args []string) {
	name := args[0]

	// Ensure name ends with Middleware
	if !strings.HasSuffix(name, "Middleware") {
		name += "Middleware"
	}

	middlewarePath := filepath.Join("app", "middleware", strings.ToLower(name)+".go")

	// Check if middleware already exists
	if _, err := os.Stat(middlewarePath); err == nil {
		fmt.Printf("Middleware %s already exists!\n", name)
		return
	}

	// Create middleware directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(middlewarePath), 0755); err != nil {
		fmt.Printf("Error creating middleware directory: %v\n", err)
		return
	}

	// Generate middleware content
	content, err := generateMiddlewareContent(name)
	if err != nil {
		fmt.Printf("Error generating middleware content: %v\n", err)
		return
	}

	// Write middleware file
	if err := os.WriteFile(middlewarePath, []byte(content), 0644); err != nil {
		fmt.Printf("Error writing middleware file: %v\n", err)
		return
	}

	fmt.Printf("Middleware %s created successfully.\n", name)

	if middlewareGlobal {
		fmt.Printf("Don't forget to register the middleware in your HTTP kernel.\n")
	}
}

func generateMiddlewareContent(name string) (string, error) {
	var tmpl *template.Template
	var err error

	if middlewareAuth {
		tmpl, err = template.New("auth").Parse(authMiddlewareTemplate)
	} else if middlewareRateLimit {
		tmpl, err = template.New("rate-limit").Parse(rateLimitMiddlewareTemplate)
	} else {
		tmpl, err = template.New("basic").Parse(basicMiddlewareTemplate)
	}

	if err != nil {
		return "", err
	}

	data := struct {
		Name      string
		Terminate bool
		Global    bool
	}{
		Name:      name,
		Terminate: middlewareTerminate,
		Global:    middlewareGlobal,
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// Middleware templates

const basicMiddlewareTemplate = `package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles HTTP middleware
type {{.Name}} struct{}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Handle processes the middleware
func (m *{{.Name}}) Handle() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// TODO: Implement your middleware logic here
		
		// Example: Add custom header
		ctx.Header("X-Custom-Header", "{{.Name}}")
		
		// Continue to next handler
		ctx.Next()
		
		{{if .Terminate}}// Terminate method - called after the response
		m.terminate(ctx){{end}}
	}
}

{{if .Terminate}}// terminate is called after the response has been sent
func (m *{{.Name}}) terminate(ctx *gin.Context) {
	// TODO: Implement cleanup logic here
	// This runs after the response has been sent to the client
}{{end}}

// Middleware function for easy registration
func {{.Name}}() gin.HandlerFunc {
	middleware := New{{.Name}}()
	return middleware.Handle()
}
`

const authMiddlewareTemplate = `package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles authentication middleware
type {{.Name}} struct{}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Handle processes the authentication middleware
func (m *{{.Name}}) Handle() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Get authorization header
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(ctx, http.StatusUnauthorized, "Authorization header required")
			ctx.Abort()
			return
		}

		// Extract token from Bearer header
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			response.Error(ctx, http.StatusUnauthorized, "Invalid authorization format")
			ctx.Abort()
			return
		}

		token := tokenParts[1]
		
		// TODO: Validate token and get user
		// user, err := m.validateToken(token)
		// if err != nil {
		//     response.Error(ctx, http.StatusUnauthorized, "Invalid token")
		//     ctx.Abort()
		//     return
		// }

		// TODO: Set user in context
		// ctx.Set("user", user)
		
		// Continue to next handler
		ctx.Next()
		
		{{if .Terminate}}// Terminate method - called after the response
		m.terminate(ctx){{end}}
	}
}

// validateToken validates the JWT token
func (m *{{.Name}}) validateToken(token string) (interface{}, error) {
	// TODO: Implement token validation logic
	// This should validate the JWT token and return the user
	return nil, nil
}

{{if .Terminate}}// terminate is called after the response has been sent
func (m *{{.Name}}) terminate(ctx *gin.Context) {
	// TODO: Implement cleanup logic here
	// Log authentication events, update last activity, etc.
}{{end}}

// Middleware function for easy registration
func {{.Name}}() gin.HandlerFunc {
	middleware := New{{.Name}}()
	return middleware.Handle()
}
`

const rateLimitMiddlewareTemplate = `package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// {{.Name}} handles rate limiting middleware
type {{.Name}} struct {
	requests map[string][]time.Time
	mu       sync.RWMutex
	limit    int
	window   time.Duration
}

// New{{.Name}} creates a new {{.Name}} instance
func New{{.Name}}(limit int, window time.Duration) *{{.Name}} {
	return &{{.Name}}{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

// Handle processes the rate limiting middleware
func (m *{{.Name}}) Handle() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Get client identifier (IP address or user ID)
		clientID := m.getClientID(ctx)
		
		// Check rate limit
		if m.isRateLimited(clientID) {
			response.Error(ctx, http.StatusTooManyRequests, "Rate limit exceeded")
			ctx.Abort()
			return
		}

		// Record request
		m.recordRequest(clientID)
		
		// Continue to next handler
		ctx.Next()
		
		{{if .Terminate}}// Terminate method - called after the response
		m.terminate(ctx){{end}}
	}
}

// getClientID gets the client identifier for rate limiting
func (m *{{.Name}}) getClientID(ctx *gin.Context) string {
	// TODO: Implement client identification logic
	// This could be IP address, user ID, API key, etc.
	return ctx.ClientIP()
}

// isRateLimited checks if the client has exceeded the rate limit
func (m *{{.Name}}) isRateLimited(clientID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	requests, exists := m.requests[clientID]
	if !exists {
		return false
	}

	// Count requests within the time window
	now := time.Now()
	cutoff := now.Add(-m.window)
	
	validRequests := 0
	for _, requestTime := range requests {
		if requestTime.After(cutoff) {
			validRequests++
		}
	}

	return validRequests >= m.limit
}

// recordRequest records a new request for the client
func (m *{{.Name}}) recordRequest(clientID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-m.window)

	// Get existing requests
	requests, exists := m.requests[clientID]
	if !exists {
		requests = make([]time.Time, 0)
	}

	// Filter out old requests and add new one
	validRequests := make([]time.Time, 0)
	for _, requestTime := range requests {
		if requestTime.After(cutoff) {
			validRequests = append(validRequests, requestTime)
		}
	}
	
	validRequests = append(validRequests, now)
	m.requests[clientID] = validRequests
}

{{if .Terminate}}// terminate is called after the response has been sent
func (m *{{.Name}}) terminate(ctx *gin.Context) {
	// TODO: Implement cleanup logic here
	// Log rate limit events, update metrics, etc.
}{{end}}

// Middleware function for easy registration with default settings
func {{.Name}}() gin.HandlerFunc {
	middleware := New{{.Name}}(60, time.Minute) // 60 requests per minute
	return middleware.Handle()
}

// Custom{{.Name}} allows custom rate limit settings
func Custom{{.Name}}(limit int, window time.Duration) gin.HandlerFunc {
	middleware := New{{.Name}}(limit, window)
	return middleware.Handle()
}
`
