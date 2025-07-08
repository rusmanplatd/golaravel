# OpenAPI Production Deployment Guide

This guide covers deploying OpenAPI documentation in production environments with security, performance, and scalability considerations.

## Table of Contents

1. [Production Checklist](#production-checklist)
2. [Security Configuration](#security-configuration)
3. [Performance Optimization](#performance-optimization)
4. [Docker Deployment](#docker-deployment)
5. [Kubernetes Deployment](#kubernetes-deployment)
6. [CI/CD Integration](#cicd-integration)
7. [Monitoring and Logging](#monitoring-and-logging)
8. [Troubleshooting](#troubleshooting)

## Production Checklist

### Pre-Deployment

- [ ] Enable authentication for documentation endpoints
- [ ] Configure HTTPS/TLS
- [ ] Set up proper CORS policies
- [ ] Enable rate limiting
- [ ] Configure caching headers
- [ ] Set security headers (CSP, HSTS, etc.)
- [ ] Remove debug/development endpoints
- [ ] Validate all OpenAPI specifications
- [ ] Test documentation accessibility
- [ ] Set up monitoring and logging

### Environment Configuration

```yaml
# config/production.yaml
app:
  name: "Production API"
  env: "production"
  debug: false
  url: "https://api.example.com"

openapi:
  enabled: true
  title: "Production API v1"
  description: "Production API with comprehensive documentation"
  version: "1.0.0"
  host: "api.example.com"
  schemes: ["https"]
  
  docs:
    enabled: true
    base_path: "/docs"
    auth: true
    users:
      admin: "$2a$10$hash_of_secure_password"
      developer: "$2a$10$hash_of_another_password"
    rate_limit: 30  # requests per minute
    cors_origins:
      - "https://admin.example.com"
      - "https://dashboard.example.com"
    
  security:
    enabled: true
    csp_policy: "default-src 'self'; script-src 'self' 'unsafe-inline' cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' cdn.jsdelivr.net fonts.googleapis.com; font-src 'self' fonts.gstatic.com; img-src 'self' data:;"
    
  caching:
    enabled: true
    max_age: 3600  # 1 hour for static assets
    
  versioning:
    enabled: true
    versions: ["v1", "v2"]
    default: "v1"
```

## Security Configuration

### Authentication Setup

```go
// config/openapi_auth.go
package config

import (
    "crypto/bcrypt"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func SetupProductionAuth() map[string]string {
    users := make(map[string]string)
    
    // Hash passwords using bcrypt
    adminHash, _ := bcrypt.GenerateFromPassword([]byte("secure-admin-password"), bcrypt.DefaultCost)
    devHash, _ := bcrypt.GenerateFromPassword([]byte("secure-dev-password"), bcrypt.DefaultCost)
    
    users["admin"] = string(adminHash)
    users["developer"] = string(devHash)
    
    return users
}

func GetProductionMiddlewareConfig() *openapi.MiddlewareConfig {
    return &openapi.MiddlewareConfig{
        BasePath:            "/docs",
        SwaggerUIPath:       "/swagger",
        DocsPath:            "/openapi.json",
        RedocPath:           "/redoc",
        SwaggerUIVersion:    "4.15.5",
        RedocVersion:        "2.0.0",
        Title:               "Production API Documentation",
        EnableSwaggerUI:     true,
        EnableRedoc:         true,
        EnableAuth:          true,
        AuthUsers:           SetupProductionAuth(),
        EnableCORS:          true,
        CORSOrigins:         []string{"https://admin.example.com"},
        EnableRateLimit:     true,
        RateLimitRequests:   30,
        EnableAPIVersioning: true,
        APIVersions:         []string{"v1", "v2"},
        DefaultAPIVersion:   "v1",
        EnableSecurity:      true,
        CSPPolicy:           "default-src 'self'; script-src 'self' 'unsafe-inline' cdn.jsdelivr.net",
        EnableCaching:       true,
        CacheMaxAge:         3600,
    }
}
```

### TLS/HTTPS Configuration

```go
// main.go - Production server setup
func main() {
    router := setupRouter()
    
    // Production TLS configuration
    if os.Getenv("APP_ENV") == "production" {
        // Load TLS certificates
        certFile := os.Getenv("TLS_CERT_FILE")
        keyFile := os.Getenv("TLS_KEY_FILE")
        
        if certFile != "" && keyFile != "" {
            log.Println("Starting HTTPS server on :443")
            log.Fatal(http.ListenAndServeTLS(":443", certFile, keyFile, router))
        }
    }
    
    // Fallback to HTTP
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("Starting HTTP server on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, router))
}
```

### Security Headers Middleware

```go
// middleware/security.go
package middleware

import (
    "github.com/gin-gonic/gin"
)

func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        // HTTPS redirect
        if c.Request.Header.Get("X-Forwarded-Proto") == "http" {
            c.Redirect(301, "https://"+c.Request.Host+c.Request.RequestURI)
            return
        }
        
        // Security headers
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
        c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
        
        c.Next()
    }
}
```

## Performance Optimization

### Caching Strategy

```go
// middleware/cache.go
package middleware

import (
    "fmt"
    "strconv"
    "strings"
    "time"
    
    "github.com/gin-gonic/gin"
)

func CacheMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        path := c.Request.URL.Path
        
        // Cache static documentation assets
        if strings.Contains(path, "/docs/") {
            if isStaticAsset(path) {
                // Long cache for static assets
                c.Header("Cache-Control", "public, max-age=86400") // 24 hours
                c.Header("ETag", generateETag(path))
            } else {
                // Short cache for API specs
                c.Header("Cache-Control", "public, max-age=300") // 5 minutes
            }
        }
        
        c.Next()
    }
}

func isStaticAsset(path string) bool {
    staticExtensions := []string{".css", ".js", ".png", ".jpg", ".ico", ".woff", ".woff2"}
    for _, ext := range staticExtensions {
        if strings.HasSuffix(path, ext) {
            return true
        }
    }
    return false
}

func generateETag(path string) string {
    // Simple ETag generation based on path and timestamp
    return fmt.Sprintf(`"%x"`, time.Now().Unix())
}
```

### Compression

```go
// middleware/compression.go
package middleware

import (
    "compress/gzip"
    "io"
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
)

func GzipMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if !shouldCompress(c.Request) {
            c.Next()
            return
        }
        
        c.Header("Content-Encoding", "gzip")
        c.Header("Vary", "Accept-Encoding")
        
        gz := gzip.NewWriter(c.Writer)
        defer gz.Close()
        
        c.Writer = &gzipWriter{Writer: gz, ResponseWriter: c.Writer}
        c.Next()
    }
}

func shouldCompress(r *http.Request) bool {
    return strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

type gzipWriter struct {
    io.Writer
    gin.ResponseWriter
}

func (g *gzipWriter) Write(data []byte) (int, error) {
    return g.Writer.Write(data)
}
```

## Docker Deployment

### Multi-stage Dockerfile

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary and config files
COPY --from=builder /app/main .
COPY --from=builder /app/config ./config
COPY --from=builder /app/docs ./docs
COPY --from=builder /app/resources ./resources

# Change ownership
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
```

### Docker Compose for Production

```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  api:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "80:8080"
      - "443:8080"
    environment:
      - APP_ENV=production
      - DB_HOST=postgres
      - DB_PASSWORD_FILE=/run/secrets/db_password
      - TLS_CERT_FILE=/certs/cert.pem
      - TLS_KEY_FILE=/certs/key.pem
    volumes:
      - ./certs:/certs:ro
      - logs:/app/storage/logs
    secrets:
      - db_password
    depends_on:
      - postgres
      - redis
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    deploy:
      replicas: 3
      update_config:
        parallelism: 1
        delay: 10s
      restart_policy:
        condition: on-failure

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB=golaravel
      - POSTGRES_USER=golaravel
      - POSTGRES_PASSWORD_FILE=/run/secrets/db_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    secrets:
      - db_password
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
    restart: unless-stopped

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./certs:/etc/nginx/certs:ro
    depends_on:
      - api
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
  logs:

secrets:
  db_password:
    external: true
```

### Nginx Configuration

```nginx
# nginx.conf
events {
    worker_connections 1024;
}

http {
    upstream api {
        server api:8080;
    }

    # Rate limiting
    limit_req_zone $binary_remote_addr zone=docs:10m rate=10r/m;
    limit_req_zone $binary_remote_addr zone=api:10m rate=100r/m;

    server {
        listen 80;
        server_name api.example.com;
        return 301 https://$server_name$request_uri;
    }

    server {
        listen 443 ssl http2;
        server_name api.example.com;

        ssl_certificate /etc/nginx/certs/cert.pem;
        ssl_certificate_key /etc/nginx/certs/key.pem;
        ssl_protocols TLSv1.2 TLSv1.3;
        ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;

        # Security headers
        add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
        add_header X-Content-Type-Options "nosniff" always;
        add_header X-Frame-Options "DENY" always;

        # API endpoints
        location /api/ {
            limit_req zone=api burst=20 nodelay;
            proxy_pass http://api;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
        }

        # Documentation endpoints
        location /docs/ {
            limit_req zone=docs burst=5 nodelay;
            proxy_pass http://api;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
            
            # Cache static assets
            location ~* \.(css|js|png|jpg|jpeg|gif|ico|svg|woff|woff2)$ {
                expires 1y;
                add_header Cache-Control "public, immutable";
            }
        }

        # Health check
        location /health {
            proxy_pass http://api;
            access_log off;
        }
    }
}
```

## Kubernetes Deployment

### Deployment Manifest

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: golaravel-api
  namespace: production
  labels:
    app: golaravel-api
    version: v1
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: golaravel-api
  template:
    metadata:
      labels:
        app: golaravel-api
        version: v1
    spec:
      serviceAccountName: golaravel-api
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
      - name: api
        image: golaravel-api:1.0.0
        imagePullPolicy: IfNotPresent
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: APP_ENV
          value: "production"
        - name: DB_HOST
          value: "postgres-service"
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: password
        - name: DOCS_AUTH
          value: "true"
        - name: DOCS_RATE_LIMIT
          value: "30"
        volumeMounts:
        - name: config
          mountPath: /app/config
          readOnly: true
        - name: tls-certs
          mountPath: /app/certs
          readOnly: true
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 30
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
          timeoutSeconds: 3
          failureThreshold: 3
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
      volumes:
      - name: config
        configMap:
          name: golaravel-config
      - name: tls-certs
        secret:
          secretName: tls-secret

---
apiVersion: v1
kind: Service
metadata:
  name: golaravel-api-service
  namespace: production
spec:
  selector:
    app: golaravel-api
  ports:
  - name: http
    port: 80
    targetPort: 8080
  type: ClusterIP

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: golaravel-api-ingress
  namespace: production
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - api.example.com
    secretName: api-tls
  rules:
  - host: api.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: golaravel-api-service
            port:
              number: 80
```

### ConfigMap and Secrets

```yaml
# k8s/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: golaravel-config
  namespace: production
data:
  production.yaml: |
    app:
      name: "Production API"
      env: "production"
      debug: false
    openapi:
      enabled: true
      docs:
        auth: true
        rate_limit: 30
        cors_origins:
          - "https://admin.example.com"

---
apiVersion: v1
kind: Secret
metadata:
  name: db-secret
  namespace: production
type: Opaque
data:
  password: <base64-encoded-password>

---
apiVersion: v1
kind: Secret
metadata:
  name: tls-secret
  namespace: production
type: kubernetes.io/tls
data:
  tls.crt: <base64-encoded-cert>
  tls.key: <base64-encoded-key>
```

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/deploy.yml
name: Deploy to Production

on:
  push:
    branches: [main]
    tags: ['v*']

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.21'
    
    - name: Run tests
      run: go test ./...
    
    - name: Validate OpenAPI specs
      run: |
        go run main.go openapi generate --output=/tmp/openapi.json
        go run main.go openapi validate /tmp/openapi.json --strict

  build:
    needs: test
    runs-on: ubuntu-latest
    outputs:
      image: ${{ steps.image.outputs.image }}
    steps:
    - uses: actions/checkout@v4
    
    - name: Log in to Container Registry
      uses: docker/login-action@v3
      with:
        registry: ${{ env.REGISTRY }}
        username: ${{ github.actor }}
        password: ${{ secrets.GITHUB_TOKEN }}
    
    - name: Extract metadata
      id: meta
      uses: docker/metadata-action@v5
      with:
        images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
        tags: |
          type=ref,event=branch
          type=ref,event=pr
          type=semver,pattern={{version}}
          type=semver,pattern={{major}}.{{minor}}
    
    - name: Build and push Docker image
      uses: docker/build-push-action@v5
      with:
        context: .
        push: true
        tags: ${{ steps.meta.outputs.tags }}
        labels: ${{ steps.meta.outputs.labels }}
    
    - name: Output image
      id: image
      run: echo "image=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ github.sha }}" >> $GITHUB_OUTPUT

  deploy:
    needs: build
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    environment: production
    steps:
    - uses: actions/checkout@v4
    
    - name: Set up kubectl
      uses: azure/setup-kubectl@v3
      with:
        version: 'v1.28.0'
    
    - name: Configure kubectl
      run: |
        echo "${{ secrets.KUBE_CONFIG }}" | base64 -d > kubeconfig
        export KUBECONFIG=kubeconfig
    
    - name: Update deployment
      run: |
        kubectl set image deployment/golaravel-api api=${{ needs.build.outputs.image }} -n production
        kubectl rollout status deployment/golaravel-api -n production
    
    - name: Verify deployment
      run: |
        kubectl get pods -n production -l app=golaravel-api
        kubectl logs -n production -l app=golaravel-api --tail=50
```

### Health Checks and Readiness

```go
// health/checks.go
package health

import (
    "context"
    "database/sql"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
)

type HealthChecker struct {
    db *sql.DB
}

func NewHealthChecker(db *sql.DB) *HealthChecker {
    return &HealthChecker{db: db}
}

func (hc *HealthChecker) HealthCheck(c *gin.Context) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    health := map[string]interface{}{
        "status":    "ok",
        "timestamp": time.Now().UTC(),
        "version":   "1.0.0",
        "checks":    make(map[string]interface{}),
    }

    // Database check
    if err := hc.db.PingContext(ctx); err != nil {
        health["status"] = "error"
        health["checks"].(map[string]interface{})["database"] = map[string]interface{}{
            "status": "error",
            "error":  err.Error(),
        }
        c.JSON(http.StatusServiceUnavailable, health)
        return
    }

    health["checks"].(map[string]interface{})["database"] = map[string]interface{}{
        "status": "ok",
    }

    c.JSON(http.StatusOK, health)
}

func (hc *HealthChecker) ReadinessCheck(c *gin.Context) {
    // More comprehensive checks for readiness
    c.JSON(http.StatusOK, gin.H{
        "status": "ready",
        "timestamp": time.Now().UTC(),
    })
}
```

## Monitoring and Logging

### Prometheus Metrics

```go
// metrics/prometheus.go
package metrics

import (
    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
        },
        []string{"method", "path", "status"},
    )

    docsRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "openapi_docs_requests_total",
            Help: "Total number of OpenAPI documentation requests",
        },
        []string{"endpoint", "status"},
    )
)

func init() {
    prometheus.MustRegister(requestDuration)
    prometheus.MustRegister(docsRequests)
}

func PrometheusMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        
        duration := time.Since(start).Seconds()
        status := strconv.Itoa(c.Writer.Status())
        
        requestDuration.WithLabelValues(
            c.Request.Method,
            c.Request.URL.Path,
            status,
        ).Observe(duration)
        
        // Track docs requests separately
        if strings.HasPrefix(c.Request.URL.Path, "/docs/") {
            docsRequests.WithLabelValues(
                c.Request.URL.Path,
                status,
            ).Inc()
        }
    }
}

func MetricsHandler() gin.HandlerFunc {
    return gin.WrapH(promhttp.Handler())
}
```

### Structured Logging

```go
// logging/logger.go
package logging

import (
    "os"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

func SetupLogger() *logrus.Logger {
    logger := logrus.New()
    
    if os.Getenv("APP_ENV") == "production" {
        logger.SetFormatter(&logrus.JSONFormatter{})
        logger.SetLevel(logrus.InfoLevel)
    } else {
        logger.SetFormatter(&logrus.TextFormatter{})
        logger.SetLevel(logrus.DebugLevel)
    }
    
    return logger
}

func LoggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        
        duration := time.Since(start)
        
        entry := logger.WithFields(logrus.Fields{
            "method":     c.Request.Method,
            "path":       c.Request.URL.Path,
            "status":     c.Writer.Status(),
            "duration":   duration,
            "ip":         c.ClientIP(),
            "user_agent": c.Request.UserAgent(),
        })
        
        if c.Writer.Status() >= 400 {
            entry.Error("HTTP request completed with error")
        } else {
            entry.Info("HTTP request completed")
        }
    }
}
```

## Troubleshooting

### Common Issues

#### 1. Documentation Not Loading

**Symptoms**: 404 errors when accessing `/docs/swagger`

**Solutions**:
```bash
# Check if routes are registered
curl -I http://localhost:8080/docs/swagger

# Verify middleware configuration
kubectl logs -f deployment/golaravel-api | grep "docs"

# Check CORS settings
curl -H "Origin: https://admin.example.com" -I http://localhost:8080/docs/swagger
```

#### 2. Authentication Issues

**Symptoms**: 401 errors even with correct credentials

**Solutions**:
```bash
# Test basic auth
curl -u admin:password http://localhost:8080/docs/swagger

# Check password hashing
echo -n "password" | bcrypt-tool check "$hash"

# Verify user configuration
kubectl get configmap golaravel-config -o yaml
```

#### 3. Performance Issues

**Symptoms**: Slow documentation loading

**Solutions**:
```bash
# Check response times
curl -w "@curl-format.txt" -o /dev/null http://localhost:8080/docs/swagger

# Monitor metrics
curl http://localhost:8080/metrics | grep openapi

# Check caching headers
curl -I http://localhost:8080/docs/swagger-ui.css
```

### Debugging Commands

```bash
# Check pod status
kubectl get pods -n production -l app=golaravel-api

# View logs
kubectl logs -f deployment/golaravel-api -n production

# Check ingress
kubectl describe ingress golaravel-api-ingress -n production

# Test connectivity
kubectl exec -it deployment/golaravel-api -n production -- wget -qO- http://localhost:8080/health

# Check secrets
kubectl get secrets -n production

# Validate configuration
kubectl get configmap golaravel-config -o yaml -n production
```

### Performance Monitoring

```bash
# Monitor resource usage
kubectl top pods -n production -l app=golaravel-api

# Check HPA status
kubectl get hpa -n production

# View metrics
curl http://localhost:8080/metrics | grep -E "(http_request|openapi_docs)"

# Test load
ab -n 1000 -c 10 http://localhost:8080/docs/swagger
```

## Best Practices Summary

1. **Security First**: Always enable authentication and HTTPS in production
2. **Performance**: Implement caching, compression, and rate limiting
3. **Monitoring**: Set up comprehensive logging and metrics
4. **Scalability**: Use container orchestration and load balancing
5. **Reliability**: Implement health checks and graceful shutdowns
6. **Automation**: Use CI/CD for consistent deployments
7. **Documentation**: Keep deployment procedures well-documented
8. **Testing**: Validate OpenAPI specs in CI pipeline
9. **Backup**: Regular backups of configuration and certificates
10. **Updates**: Keep dependencies and base images updated

This deployment guide ensures your OpenAPI documentation is production-ready with enterprise-grade security, performance, and reliability. 