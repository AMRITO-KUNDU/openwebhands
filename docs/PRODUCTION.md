# Production Deployment Guide

## Overview

This guide covers production deployment, enterprise integration, and battle-testing strategies for agentbrowser.

## Table of Contents
1. [Production Architecture](#production-architecture)
2. [Deployment Options](#deployment-options)
3. [Configuration Management](#configuration-management)
4. [Monitoring and Observability](#monitoring-and-observability)
5. [Scaling Strategies](#scaling-strategies)
6. [Security Considerations](#security-considerations)
7. [High Availability](#high-availability)
8. [Disaster Recovery](#disaster-recovery)
9. [Performance Optimization](#performance-optimization)
10. [CI/CD Pipeline](#cicd-pipeline)
11. [Battle Testing Checklist](#battle-testing-checklist)

---

## Production Architecture

### Recommended Production Deployment

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        PRODUCTION ENVIRONMENT                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐    │
│  │  Load Balancer   │    │   Reverse Proxy  │    │   Monitoring     │    │
│  │  (HAProxy/Nginx) │────►│   (Nginx/Traefik)│────►│  (Prometheus)    │    │
│  └─────────────────┘    └─────────────────┘    └─────────────────┘    │
│                           │                                              │
│                           ▼                                              │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    agentbrowser Instances                          │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐               │   │
│  │  │  Instance 1 │  │  Instance 2 │  │  Instance N │               │   │
│  │  │  (Port 8080)│  │  (Port 8081)│  │  (Port 808N)│               │   │
│  │  └─────────────┘  └─────────────┘  └─────────────┘               │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                           │                                              │
│                           ▼                                              │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    Chrome/Chromium Instances                        │   │
│  │  (Containerized or bare metal)                                     │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        AI AGENT HOSTS                                      │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐       │
│  │ Claude Code │  │   Cursor    │  │   Custom   │  │   LangChain │       │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘       │
└─────────────────────────────────────────────────────────────────────────┘
```

### Containerized Deployment

```
┌─────────────────────────────────────────────────────────────────┐
│                    Docker Container                                    │
├─────────────────────────────────────────────────────────────────┤
│                                                                     │
│  ┌─────────────────┐    ┌─────────────────┐                     │
│  │  agentbrowser   │    │  Chrome/Chromium  │                     │
│  │  Binary          │    │  (headless)       │                     │
│  └─────────────────┘    └─────────────────┘                     │
│           │                        │                              │
│           └────────────────┬───────────────┘                              │
│                            ▼                                              │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    MCP over stdio                              │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                     │
└─────────────────────────────────────────────────────────────────┘
```

### Microservices Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  Browser Service │    │  Mapper Service  │    │  Action Service  │
│  (go-rod)        │    │  (ZeroDOM)       │    │  (Dispatcher)     │
└────────┬────────┘    └────────┬────────┘    └────────┬────────┘
         │                      │                      │
         └──────────────────────┼──────────────────────┘
                                  ▼
                    ┌─────────────────┐
                    │   MCP Gateway    │
                    │  (mark3labs/mcp) │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   Message Queue   │
                    │  (Redis/NATS)     │
                    └────────┬────────┘
                             │
         ┌──────────────────────┼──────────────────────┐
         ▼                      ▼                      ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│  AI Agent 1      │  │  AI Agent 2      │  │  AI Agent N      │
│  (Claude Code)   │  │  (Cursor)        │  │  (Custom)        │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

---

## Deployment Options

### Option 1: Local Development Deployment

Best for: Development, testing, single-user scenarios

```bash
# Build and run locally
go build -o agentbrowser ./apps/cli
./agentbrowser

# With custom configuration
PINCHTAB_URL=http://localhost:8080 ./agentbrowser
GOOGLE_CHROME_BIN=/path/to/chrome ./agentbrowser
```

**Pros:**
- Simple setup
- No infrastructure required
- Fast iteration

**Cons:**
- Not scalable
- Single point of failure
- No monitoring

---

### Option 2: Docker Container Deployment

Best for: Production, CI/CD, container orchestration

#### Dockerfile

```dockerfile
# Build stage
FROM golang:1.27.2 AS builder

WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o agentbrowser ./apps/cli

# Runtime stage
FROM ubuntu:24.04

# Install Chrome
RUN apt-get update && apt-get install -y \
    wget \
    gnupg \
    ca-certificates \
    fonts-liberation \
    libasound2 \
    libatk-bridge2.0-0 \
    libatk1.0-0 \
    libatspi2.0-0 \
    libcups2 \
    libdbus-1-3 \
    libdrm2 \
    libgbm1 \
    libgtk-3-0 \
    libnspr4 \
    libnss3 \
    libxcomposite1 \
    libxdamage1 \
    libxfixes3 \
    libxrandr2 \
    libxshmfence1 \
    && rm -rf /var/lib/apt/lists/*

# Install Chrome
RUN wget -q -O - https://dl-ssl.google.com/linux/linux_signing_key.pub | apt-key add - \
    && echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" >> /etc/apt/sources.list.d/google.list \
    && apt-get update \
    && apt-get install -y google-chrome-stable \
    && rm -rf /var/lib/apt/lists/*

# Create user
RUN useradd -m agentbrowser
USER agentbrowser

WORKDIR /app

# Copy binary
COPY --from=builder /app/agentbrowser .

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ./agentbrowser --health-check || exit 1

# Run
CMD ["./agentbrowser"]
```

#### docker-compose.yml

```yaml
version: '3.8'

services:
  agentbrowser:
    build: .
    container_name: agentbrowser
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - GOOGLE_CHROME_BIN=/usr/bin/google-chrome-stable
      - HEADLESS=true
      - MAX_INSTANCES=10
    volumes:
      - ./data:/app/data
    healthcheck:
      test: ["CMD", "./agentbrowser", "--health-check"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 5s
    resources:
      limits:
        memory: 2G
        cpus: 2
      reservations:
        memory: 512M
        cpus: 0.5

  # Multiple instances for load balancing
  agentbrowser-2:
    build: .
    container_name: agentbrowser-2
    restart: unless-stopped
    ports:
      - "8081:8080"
    environment:
      - GOOGLE_CHROME_BIN=/usr/bin/google-chrome-stable
      - HEADLESS=true
      - INSTANCE_ID=2

  agentbrowser-3:
    build: .
    container_name: agentbrowser-3
    restart: unless-stopped
    ports:
      - "8082:8080"
    environment:
      - GOOGLE_CHROME_BIN=/usr/bin/google-chrome-stable
      - HEADLESS=true
      - INSTANCE_ID=3

  nginx:
    image: nginx:alpine
    container_name: nginx-proxy
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
    depends_on:
      - agentbrowser
      - agentbrowser-2
      - agentbrowser-3
```

#### nginx.conf for Load Balancing

```nginx
upstream agentbrowser {
    server agentbrowser:8080;
    server agentbrowser-2:8080;
    server agentbrowser-3:8080;
    
    # Least connections load balancing
    least_conn;
    
    # Health checks
    # Requires nginx upstream_conf module
}

server {
    listen 80;
    listen [::]:80;
    server_name agentbrowser.example.com;
    
    # MCP protocol over HTTP (if enabled)
    location /mcp {
        proxy_pass http://agentbrowser/mcp;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    # Health check endpoint
    location /health {
        proxy_pass http://agentbrowser/health;
    }
    
    # Stdio fallback (WebSocket for browser stdio)
    location /stdio {
        proxy_pass http://agentbrowser/stdio;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

**Pros:**
- Isolated environment
- Easy to deploy and scale
- Consistent across environments
- Good for CI/CD

**Cons:**
- Overhead of container runtime
- Chrome in container has limitations
- Requires container orchestration for scaling

---

### Option 3: Kubernetes Deployment

Best for: Enterprise, large-scale deployments

#### kubernetes/agentbrowser-deployment.yaml

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agentbrowser
  labels:
    app: agentbrowser
spec:
  replicas: 3
  selector:
    matchLabels:
      app: agentbrowser
  strategy:
    rollingUpdate:
      maxSurge: 25%
      maxUnavailable: 25%
    type: RollingUpdate
  template:
    metadata:
      labels:
        app: agentbrowser
    spec:
      containers:
      - name: agentbrowser
        image: ghcr.io/amrito-kundu/agentbrowser:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: mcp
        env:
        - name: GOOGLE_CHROME_BIN
          value: /usr/bin/google-chrome-stable
        - name: HEADLESS
          value: "true"
        - name: MAX_INSTANCES
          value: "10"
        - name: NODE_NAME
          valueFrom:
            fieldRef:
              fieldPath: spec.nodeName
        resources:
          limits:
            memory: 2Gi
            cpu: 2000m
          requests:
            memory: 512Mi
            cpu: 500m
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 3
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 15
          periodSeconds: 5
          timeoutSeconds: 2
          failureThreshold: 2
        volumeMounts:
        - name: chrome-cache
          mountPath: /home/agentbrowser/.cache
        - name: chrome-config
          mountPath: /home/agentbrowser/.config
        securityContext:
          runAsNonRoot: true
          runAsUser: 1000
          readOnlyRootFilesystem: false
          allowPrivilegeEscalation: false
          capabilities:
            drop:
            - ALL
      volumes:
      - name: chrome-cache
        emptyDir: {}
      - name: chrome-config
        emptyDir: {}
      nodeSelector:
        kubernetes.io/arch: amd64
      tolerations:
      - key: "dedicated"
        operator: "Equal"
        value: "agentbrowser"
        effect: "NoSchedule"
---
apiVersion: v1
kind: Service
metadata:
  name: agentbrowser
  labels:
    app: agentbrowser
spec:
  selector:
    app: agentbrowser
  ports:
  - name: mcp
    port: 8080
    targetPort: 8080
  type: ClusterIP
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: agentbrowser-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: agentbrowser
  minReplicas: 2
  maxReplicas: 20
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  - type: External
    external:
      metric:
        name: mcp_requests_per_second
        selector:
          matchLabels:
            app: agentbrowser
      target:
        type: AverageValue
        averageValue: 100
```

**Pros:**
- Auto-scaling
- Self-healing
- High availability
- Resource management
- Rolling deployments

**Cons:**
- Complex setup
- Requires Kubernetes expertise
- Chrome in Kubernetes has limitations

---

### Option 4: Serverless Deployment (AWS Lambda, GCP Cloud Run)

Best for: Event-driven, serverless architectures

#### AWS Lambda

```yaml
# template.yaml
AWSTemplateFormatVersion: '2010-09-09'
Transform: AWS::Serverless-2016-10-31

Resources:
  AgentBrowserFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: ./bin/
      Handler: agentbrowser
      Runtime: go1.x
      MemorySize: 2048
      Timeout: 300
      Environment:
        Variables:
          HEADLESS: true
          MAX_INSTANCES: 5
      Events:
        ApiEvent:
          Type: Api
          Properties:
            Path: /mcp
            Method: POST
      Layers:
        - !Ref ChromeLayer

  ChromeLayer:
    Type: AWS::Serverless::LayerVersion
    Properties:
      LayerName: chrome-layer
      Description: Chrome browser for Lambda
      ContentUri: ./chrome-layer/
      CompatibleRuntimes:
        - go1.x
      LicenseInfo: MIT
```

**Note:** Chrome in Lambda has severe limitations. Consider using AWS App Runner or ECS instead.

---

## Configuration Management

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `HEADLESS` | Run browser in headless mode | `true` | No |
| `GOOGLE_CHROME_BIN` | Path to Chrome/Chromium binary | Auto-detected | No |
| `CHROME_USER_DATA_DIR` | User data directory for Chrome | `/tmp/chrome-user-data` | No |
| `PINCHTAB_URL` | PinchTab server URL | `http://localhost:8080` | No |
| `MAX_INSTANCES` | Maximum concurrent browser instances | `10` | No |
| `IDLE_TIMEOUT` | Idle timeout in seconds | `300` | No |
| `DEBUG` | Enable debug logging | `false` | No |
| `LOG_LEVEL` | Logging level (debug, info, warn, error) | `info` | No |
| `METRICS_PORT` | Port for Prometheus metrics | `9090` | No |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | OpenTelemetry endpoint | `` | No |

### Configuration File

Create `config.yaml`:

```yaml
# config.yaml
browser:
  headless: true
  bin_path: /usr/bin/google-chrome-stable
  user_data_dir: /tmp/chrome-user-data
  args:
    - --no-sandbox
    - --disable-gpu
    - --disable-dev-shm-usage
    - --remote-debugging-port=9222

mapper:
  pinchtab_url: http://localhost:8080
  filter_interactive: true
  format: compact

server:
  host: 0.0.0.0
  port: 8080
  max_connections: 100
  idle_timeout: 300s

logging:
  level: info
  format: json
  output: stdout

metrics:
  enabled: true
  port: 9090
  path: /metrics

tracing:
  enabled: true
  exporter: otlp
  endpoint: localhost:4317
```

### Command Line Arguments

```bash
# Start with custom configuration
./agentbrowser --config config.yaml

# Override specific settings
./agentbrowser --headless --port 8081 --max-instances 20

# Run in foreground (default)
./agentbrowser

# Run in background as daemon
./agentbrowser --daemon

# Health check
./agentbrowser --health-check

# Version
./agentbrowser --version

# Help
./agentbrowser --help
```

---

## Monitoring and Observability

### Metrics

agentbrowser exports Prometheus-compatible metrics:

```
# HELP agentbrowser_requests_total Total number of MCP requests
# TYPE agentbrowser_requests_total counter
agentbrowser_requests_total{tool="browser_map"} 123
agentbrowser_requests_total{tool="browser_click"} 45

# HELP agentbrowser_request_duration_seconds Duration of MCP requests
# TYPE agentbrowser_request_duration_seconds histogram
agentbrowser_request_duration_seconds_bucket{tool="browser_map",le="0.01"} 50
agentbrowser_request_duration_seconds_bucket{tool="browser_map",le="0.1"} 100

# HELP agentbrowser_browser_instances Total browser instances
# TYPE agentbrowser_browser_instances gauge
agentbrowser_browser_instances 3

# HELP agentbrowser_active_tabs Active browser tabs
# TYPE agentbrowser_active_tabs gauge
agentbrowser_active_tabs 1

# HELP agentbrowser_memory_usage_bytes Memory usage in bytes
# TYPE agentbrowser_memory_usage_bytes gauge
agentbrowser_memory_usage_bytes 1.2e+09

# HELP agentbrowser_tokens_per_map Tokens per map call
# TYPE agentbrowser_tokens_per_map histogram
agentbrowser_tokens_per_map_bucket{le="100"} 10
agentbrowser_tokens_per_map_bucket{le="500"} 100
agentbrowser_tokens_per_map_bucket{le="1000"} 105

# HELP agentbrowser_errors_total Total number of errors
# TYPE agentbrowser_errors_total counter
agentbrowser_errors_total{type="browser_launch"} 2
agentbrowser_errors_total{type="timeout"} 5
```

### Logging

agentbrowser uses structured logging (JSON format recommended for production):

```json
{
  "timestamp": "2026-10-13T12:34:56.789Z",
  "level": "INFO",
  "service": "agentbrowser",
  "component": "mcp-server",
  "request_id": "abc123",
  "tool": "browser_map",
  "duration_ms": 150,
  "elements_count": 42,
  "tokens": 385,
  "msg": "Tool call completed successfully"
}

{
  "timestamp": "2026-10-13T12:35:01.234Z",
  "level": "ERROR",
  "service": "agentbrowser",
  "component": "browser",
  "request_id": "def456",
  "error": "context deadline exceeded",
  "duration_ms": 5000,
  "msg": "Browser launch timeout"
}
```

### Tracing

Distributed tracing with OpenTelemetry:

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/sdk/resource"
    traceSDK "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func initTracer() (*traceSDK.TracerProvider, error) {
    exporter, err := otlptracegrpc.New(
        context.Background(),
        otlptracegrpc.WithEndpoint("otel-collector:4317"),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, err
    }
    
    tp := traceSDK.NewTracerProvider(
        traceSDK.WithBatcher(exporter),
        traceSDK.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName("agentbrowser"),
            semconv.ServiceVersion("0.1.0"),
        )),
    )
    
    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ))
    
    return tp, nil
}
```

### Health Checks

```bash
# Liveness probe
curl http://localhost:8080/health
# Response: {"status":"ok"}

# Readiness probe
curl http://localhost:8080/ready
# Response: {"status":"ready","browser":"ok","mcp":"ok"}

# Detailed health
curl http://localhost:8080/health/detailed
# Response:
# {
#   "status": "ok",
#   "version": "0.1.0",
#   "uptime": "1h23m45s",
#   "browser": {
#     "status": "running",
#     "instances": 3,
#     "active_tabs": 1
#   },
#   "mcp": {
#     "status": "running",
#     "tools": 4,
#     "requests_processed": 1234
#   }
# }
```

### Monitoring Stack

**Recommended monitoring stack:**

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  agentbrowser    │    │  Prometheus      │    │   Grafana        │
│  Instances       │────►│  (Metrics)       │────►│   (Dashboards)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │
         ▼
┌─────────────────┐    ┌─────────────────┐
│  OpenTelemetry   │────►│   Jaeger/Tempo   │
│  Collector       │    │   (Traces)       │
└─────────────────┘    └─────────────────┘
         │
         ▼
┌─────────────────┐    ┌─────────────────┐
│  ELK Stack       │    │   Loki           │
│  (Logs)          │    │   (Logs)         │
└─────────────────┘    └─────────────────┘
```

---

## Scaling Strategies

### Vertical Scaling

```yaml
# Docker Compose with resource limits
version: '3.8'

services:
  agentbrowser:
    image: ghcr.io/amrito-kundu/agentbrowser:latest
    deploy:
      resources:
        limits:
          cpus: '4.0'
          memory: 8G
        reservations:
          cpus: '2.0'
          memory: 4G
```

**When to use:**
- Single instance handling high load
- Few concurrent users (< 50)
- Simple to manage

**Limitations:**
- Single point of failure
- Limited by single machine resources

---

### Horizontal Scaling

```yaml
# Docker Compose with multiple instances
version: '3.8'

services:
  agentbrowser:
    image: ghcr.io/amrito-kundu/agentbrowser:latest
    deploy:
      replicas: 5
      resources:
        limits:
          cpus: '2.0'
          memory: 4G
    environment:
      - MAX_INSTANCES=10
```

**When to use:**
- Multiple concurrent users (> 50)
- Need high availability
- Want to distribute load

**Load balancing strategies:**
- Round Robin
- Least Connections
- IP Hash (for session affinity)
- Weighted (based on instance capacity)

---

### Browser Pooling

```go
// Browser pool configuration
type BrowserPoolConfig struct {
    MinSize     int           // Minimum browsers in pool
    MaxSize     int           // Maximum browsers in pool
    IdleTimeout time.Duration // Time before idle browser is closed
    CleanupInterval time.Duration // How often to clean up idle browsers
}

// Example: Pool with 2-10 browsers
pool := NewBrowserPool(BrowserPoolConfig{
    MinSize:     2,
    MaxSize:     10,
    IdleTimeout: 5 * time.Minute,
    CleanupInterval: 1 * time.Minute,
})
```

**Connection pooling:**
- Reuse Chrome DevTools Protocol connections
- Reduce connection overhead
- Better resource utilization

---

### Session Affinity

For stateful interactions, use session affinity:

```
┌─────────────────┐    ┌─────────────────┐
│   Client A       │    │   Client B       │
│  Session: abc123 │────►│  Instance 1      │
└─────────────────┘    │  (Session: abc123)│
                     └─────────────────┘
                           │
┌─────────────────┐    │
│   Client C       │────┘
│  Session: def456 │    │
└─────────────────┘    ┌─────────────────┐
                     │  Instance 2      │
                     │  (Session: def456)│
                     └─────────────────┘
```

---

## Security Considerations

### Authentication and Authorization

#### Basic Authentication

```yaml
# Docker Compose with authentication
services:
  agentbrowser:
    image: ghcr.io/amrito-kundu/agentbrowser:latest
    environment:
      - BASIC_AUTH_USERNAME=admin
      - BASIC_AUTH_PASSWORD=secret
    ports:
      - "8080:8080"
```

#### JWT Authentication

```go
// JWT authentication middleware
func JWTAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return []byte(os.Getenv("JWT_SECRET")), nil
        })
        
        if err != nil || !token.Valid {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        claims := token.Claims.(jwt.MapClaims)
        ctx := context.WithValue(r.Context(), "user", claims["sub"])
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

#### API Keys

```go
// API key authentication
func APIKeyAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        apiKey := r.Header.Get("X-API-Key")
        if apiKey == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        // Validate API key against database
        if !isValidAPIKey(apiKey) {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

### Network Security

#### Firewall Rules

```yaml
# Kubernetes NetworkPolicy
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: agentbrowser-network-policy
spec:
  podSelector:
    matchLabels:
      app: agentbrowser
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: nginx-proxy
    ports:
    - protocol: TCP
      port: 8080
  egress:
  - to:
    - ipBlock:
        cidr: 0.0.0.0/0
    ports:
    - protocol: TCP
      port: 443  # HTTPS for external resources
    - protocol: TCP
      port: 53   # DNS
```

#### TLS/SSL

```nginx
# Nginx TLS configuration
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name agentbrowser.example.com;
    
    ssl_certificate /etc/letsencrypt/live/agentbrowser.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/agentbrowser.example.com/privkey.pem;
    
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers on;
    ssl_ciphers 'ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384';
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;
    
    location /mcp {
        proxy_pass http://agentbrowser:8080/mcp;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### Browser Security

#### Chrome Flags for Security

```go
// Secure Chrome configuration
func NewSecureBrowserConfig() chromedp.ExecAllocatorOption {
    return chromedp.ExecAllocatorOptions{
        chromedp.Flag("no-sandbox", true), // Required for some environments
        chromedp.Flag("disable-setuid-sandbox", true),
        chromedp.Flag("disable-dev-shm-usage", true), // Required in Docker
        chromedp.Flag("disable-gpu", true),
        chromedp.Flag("disable-software-rasterizer", true),
        chromedp.Flag("disable-extensions", true),
        chromedp.Flag("disable-plugins-discovery", true),
        chromedp.Flag("disable-ipc-flooding-protection", true),
        chromedp.Flag("disable-popup-blocking", true),
        chromedp.Flag("ignore-certificate-errors", true), // For testing only
        chromedp.Flag("allow-running-insecure-content", true), // For testing only
        chromedp.Flag("disable-web-security", false), // Keep enabled in production
        chromedp.UserDataDir("/tmp/chrome-user-data"),
        chromedp.ExecPath("/usr/bin/google-chrome-stable"),
    }
}
```

#### Content Security Policy (CSP)

When interacting with web pages:

```go
// CSP settings for browser
func WithCSP(csp string) chromedp.ExecAllocatorOption {
    return chromedp.ExecAllocatorOptions{
        chromedp.Flag("enable-blink-features", "ContentSecurityPolicy"),
        // CSP headers are handled at the HTTP level
    }
}
```

### Data Security

#### Encryption at Rest

```yaml
# Kubernetes with encrypted volumes
apiVersion: v1
kind: Secret
metadata:
  name: chrome-user-data-encryption-key
stringData:
  encryption-key: "$(openssl rand -base64 32)"
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: chrome-user-data-pvc
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 1Gi
  storageClassName: encrypted-storage-class
```

#### Encryption in Transit

- All MCP communication should be over TLS
- Use mTLS for service-to-service communication
- Encrypt sensitive data in logs

### Rate Limiting

```go
// Rate limiting middleware
import "golang.org/x/time/rate"

func RateLimitMiddleware(next http.Handler) http.Handler {
    limiter := rate.NewLimiter(rate.Every(time.Second), 100) // 100 requests/second
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !limiter.Allow() {
            http.Error(w, "Too many requests", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}

// Per-IP rate limiting
func IPRateLimitMiddleware(next http.Handler) http.Handler {
    limiters := make(map[string]*rate.Limiter)
    mu := &sync.Mutex{}
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ip := r.RemoteAddr
        
        mu.Lock()
        limiter, exists := limiters[ip]
        if !exists {
            limiter = rate.NewLimiter(rate.Every(time.Second), 10)
            limiters[ip] = limiter
        }
        mu.Unlock()
        
        if !limiter.Allow() {
            http.Error(w, "Too many requests", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

---

## High Availability

### Multi-Region Deployment

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Region US      │    │   Region EU      │    │   Region Asia    │
│  ├─────────────┐│    │  ├─────────────┐│    │  ├─────────────┐│
│  │ Instance 1   ││    │  │ Instance 1   ││    │  │ Instance 1   ││
│  │ Instance 2   ││    │  │ Instance 2   ││    │  │ Instance 2   ││
│  └─────────────┘│    │  └─────────────┘│    │  └─────────────┘│
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                      │                      │
         └──────────────────────┼──────────────────────┘
                                  ▼
                         ┌─────────────────┐
                         │  Global Load     │
                         │  Balancer        │
                         │  (GeoDNS/Cloud   │
                         │   Load Balancer) │
                         └─────────────────┘
```

### Active-Active Configuration

```yaml
# Multi-region Kubernetes
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agentbrowser
spec:
  replicas: 3
  template:
    spec:
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchExpressions:
                - key: app
                  operator: In
                  values:
                  - agentbrowser
              topologyKey: kubernetes.io/hostname
```

### Active-Passive (Hot Standby)

```
┌─────────────────┐    ┌─────────────────┐
│   Primary        │    │   Secondary      │
│   Instance       │◄───►│   Instance       │
│   (Active)       │    │   (Standby)      │
└─────────────────┘    └─────────────────┘
         │
         ▼
┌─────────────────┐
│   Load Balancer  │
│   (Health Checks)│
└─────────────────┘
```

---

## Disaster Recovery

### Backup Strategy

#### Database Backup

```yaml
# Kubernetes CronJob for backups
apiVersion: batch/v1
kind: CronJob
metadata:
  name: agentbrowser-backup
spec:
  schedule: "0 2 * * *"  # Daily at 2 AM
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: alpine
            command:
            - /bin/sh
            - -c
            - |
              tar -czvf /backups/agentbrowser-$(date +%Y%m%d).tar.gz /data
              aws s3 cp /backups/agentbrowser-$(date +%Y%m%d).tar.gz s3://backups/agentbrowser/
            volumeMounts:
            - name: data
              mountPath: /data
            - name: backup
              mountPath: /backups
          restartPolicy: OnFailure
          volumes:
          - name: data
            persistentVolumeClaim:
              claimName: agentbrowser-data
          - name: backup
            emptyDir: {}
```

#### Configuration Backup

```bash
# Backup configuration
tar -czvf agentbrowser-config-$(date +%Y%m%d).tar.gz \
    config.yaml \
    plugins/ \
    kernel/ \
    contracts/

# Encrypt backup
gpg --encrypt --recipient user@example.com agentbrowser-config-*.tar.gz
```

### Recovery Procedures

#### Cold Start Recovery

1. **Restore from backup:**
   ```bash
   # Download backup
   aws s3 cp s3://backups/agentbrowser/agentbrowser-20261013.tar.gz ./
   
   # Extract
   tar -xzvf agentbrowser-20261013.tar.gz
   
   # Start
   ./agentbrowser --config config.yaml
   ```

2. **Rebuild from source:**
   ```bash
   git clone https://github.com/AMRITO-KUNDU/agentbrowser.git
   cd agentbrowser
   go build -o agentbrowser ./apps/cli
   ./agentbrowser
   ```

#### Warm Start Recovery

```yaml
# Kubernetes with warm standby
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agentbrowser
spec:
  replicas: 2
  template:
    spec:
      containers:
      - name: agentbrowser
        image: ghcr.io/amrito-kundu/agentbrowser:latest
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 15
          periodSeconds: 10
```

---

## Performance Optimization

### Token Efficiency

#### ZeroDOM Filtering

```go
// ZeroDOM mapper configuration
type ZeroDOMConfig struct {
    // Only return these interactive roles
    InteractiveRoles []string
    
    // Max elements to return
    MaxElements int
    
    // Token budget per page
    TokenBudget int
    
    // Compact format (reduces tokens by 40%)
    CompactFormat bool
}

// Default configuration
func DefaultZeroDOMConfig() ZeroDOMConfig {
    return ZeroDOMConfig{
        InteractiveRoles: []string{
            "button", "link", "textbox", "checkbox",
            "radio", "combobox", "menuitem", "tab",
            "switch", "slider", "searchbox",
        },
        MaxElements: 100,
        TokenBudget: 500,
        CompactFormat: true,
    }
}
```

**Token comparison:**
- Full DOM: ~10,000+ tokens
- Screenshot + OCR: ~2,000 tokens
- ZeroDOM (default): ~500 tokens
- ZeroDOM (compact): ~300 tokens
- ZeroDOM (with context): ~100 tokens

#### PinchTab Integration

```go
// PinchTab client for production
package pinchtab

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
)

type PinchTabClient struct {
    baseURL string
    client  *http.Client
}

func NewPinchTabClient(url string) *PinchTabClient {
    return &PinchTabClient{
        baseURL: url,
        client:  &http.Client{Timeout: 30 * time.Second},
    }
}

func (p *PinchTabClient) GetSnapshot(ctx context.Context, filter, format string) ([]byte, error) {
    url := fmt.Sprintf("%s/snapshot?filter=%s&format=%s", p.baseURL, filter, format)
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    
    resp, err := p.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("pinchtab returned status %d", resp.StatusCode)
    }
    
    var buf bytes.Buffer
    if _, err := buf.ReadFrom(resp.Body); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}

func (p *PinchTabClient) GetDiff(ctx context.Context, before, after string) ([]byte, error) {
    url := fmt.Sprintf("%s/diff?before=%s&after=%s", p.baseURL, before, after)
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    
    resp, err := p.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("pinchtab diff returned status %d", resp.StatusCode)
    }
    
    var buf bytes.Buffer
    if _, err := buf.ReadFrom(resp.Body); err != nil {
        return nil, err
    }
    
    return buf.Bytes(), nil
}
```

### Caching

#### Response Caching

```go
// LRU cache for page maps
import "github.com/hashicorp/golang-lru"

type PageCache struct {
    cache *lru.Cache
    ttl   time.Duration
}

func NewPageCache(size int, ttl time.Duration) *PageCache {
    cache, _ := lru.New(size)
    return &PageCache{
        cache: cache,
        ttl:   ttl,
    }
}

func (c *PageCache) Get(url string) (PageState, bool) {
    if val, ok := c.cache.Get(url); ok {
        if entry, ok := val.(CacheEntry); ok {
            if time.Since(entry.timestamp) < c.ttl {
                return entry.state, true
            }
        }
    }
    return PageState{}, false
}

func (c *PageCache) Set(url string, state PageState) {
    c.cache.Add(url, CacheEntry{
        state:     state,
        timestamp: time.Now(),
    })
}

type CacheEntry struct {
    state     PageState
    timestamp time.Time
}
```

#### Browser Session Caching

```go
// Cache browser sessions
func (b *BrowserPool) GetSession(ctx context.Context, sessionID string) (*BrowserSession, error) {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    if session, exists := b.sessions[sessionID]; exists {
        if time.Since(session.lastUsed) < b.idleTimeout {
            session.lastUsed = time.Now()
            return session, nil
        }
        // Session expired, remove it
        delete(b.sessions, sessionID)
    }
    
    // Create new session
    session := &BrowserSession{
        id:        sessionID,
        browser:   b.createBrowser(),
        lastUsed: time.Now(),
    }
    
    b.sessions[sessionID] = session
    return session, nil
}
```

### Connection Pooling

```go
// Chrome DevTools Protocol connection pool
import "github.com/go-rod/rod/lib/devices"

type CDPConnectionPool struct {
    connections chan *rod.Browser
    maxSize    int
    factory    func() (*rod.Browser, error)
}

func NewCDPConnectionPool(maxSize int, factory func() (*rod.Browser, error)) *CDPConnectionPool {
    pool := &CDPConnectionPool{
        connections: make(chan *rod.Browser, maxSize),
        maxSize:    maxSize,
        factory:    factory,
    }
    
    // Initialize pool
    for i := 0; i < maxSize; i++ {
        if conn, err := factory(); err == nil {
            pool.connections <- conn
        }
    }
    
    return pool
}

func (p *CDPConnectionPool) Get() (*rod.Browser, error) {
    select {
    case conn := <-p.connections:
        return conn, nil
    default:
        return p.factory()
    }
}

func (p *CDPConnectionPool) Put(conn *rod.Browser) {
    select {
    case p.connections <- conn:
        // Connection returned to pool
    default:
        // Pool is full, close the connection
        conn.MustClose()
    }
}
```

### Performance Tuning

#### Chrome Flags for Performance

```go
// Performance-optimized Chrome configuration
func NewPerformanceBrowserConfig() chromedp.ExecAllocatorOption {
    return chromedp.ExecAllocatorOptions{
        chromedp.Flag("no-sandbox", true),
        chromedp.Flag("disable-gpu", true),
        chromedp.Flag("disable-dev-shm-usage", true),
        chromedp.Flag("disable-software-rasterizer", true),
        chromedp.Flag("disable-background-networking", false),
        chromedp.Flag("enable-features", "NetworkService,NetworkServiceInProcess"),
        chromedp.Flag("disable-features", "VizDisplayCompositor"),
        chromedp.Flag("disable-ipc-flooding-protection", true),
        chromedp.Flag("disable-background-timer-throttling", true),
        chromedp.Flag("disable-backgrounding-occluded-windows", true),
        chromedp.Flag("disable-renderer-backgrounding", true),
    }
}
```

#### Resource Limits

```yaml
# Kubernetes resource configuration
resources:
  limits:
    memory: 4Gi
    cpu: 2000m
    ephemeral-storage: 2Gi
  requests:
    memory: 1Gi
    cpu: 500m
    ephemeral-storage: 1Gi
```

---

## CI/CD Pipeline

### GitHub Actions

```yaml
# .github/workflows/build-and-test.yml
name: Build and Test

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.27.2'
    
    - name: Set up Chrome
      run: |
        sudo apt-get update
        sudo apt-get install -y wget gnupg
        wget -q -O - https://dl-ssl.google.com/linux/linux_signing_key.pub | sudo apt-key add -
        echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" | sudo tee /etc/apt/sources.list.d/google.list
        sudo apt-get update
        sudo apt-get install -y google-chrome-stable
    
    - name: Install dependencies
      run: |
        go mod download
        go work sync
    
    - name: Build
      run: |
        go build -o agentbrowser ./apps/cli
        go build ./...
    
    - name: Run Go tests
      run: |
        go test ./...
    
    - name: Test MCP handshake
      run: |
        echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser
    
    - name: Upload artifacts
      uses: actions/upload-artifact@v3
      with:
        name: agentbrowser
        path: agentbrowser

  test-python:
    runs-on: ubuntu-latest
    needs: build
    steps:
    - uses: actions/checkout@v4
    
    - name: Set up Python
      uses: actions/setup-python@v4
      with:
        python-version: '3.11'
    
    - name: Install Python SDK
      run: |
        cd sdk/python
        pip install -e .
        cd ../..
    
    - name: Run Python tests
      run: |
        cd examples
        python -c "import sys; sys.path.insert(0, '../sdk/python'); from agentbrowser import BrowserClient; print('Import test passed')"

  docker:
    runs-on: ubuntu-latest
    needs: build
    steps:
    - uses: actions/checkout@v4
    
    - name: Build Docker image
      run: |
        docker build -t ghcr.io/amrito-kundu/agentbrowser:latest .
        docker build -t ghcr.io/amrito-kundu/agentbrowser:${{ github.sha }} .
    
    - name: Push Docker image
      if: github.ref == 'refs/heads/main'
      run: |
        echo "${{ secrets.GITHUB_TOKEN }}" | docker login ghcr.io -u AMRITO-KUNDU --password-stdin
        docker push ghcr.io/amrito-kundu/agentbrowser:latest
        docker push ghcr.io/amrito-kundu/agentbrowser:${{ github.sha }}
```

### GitLab CI

```yaml
# .gitlab-ci.yml
stages:
  - build
  - test
  - deploy

variables:
  GO_VERSION: "1.27.2"
  DOCKER_IMAGE: "registry.gitlab.com/amrito-kundu/agentbrowser"

build:
  stage: build
  image: golang:${GO_VERSION}
  before_script:
    - apt-get update && apt-get install -y wget gnupg
    - wget -q -O - https://dl-ssl.google.com/linux/linux_signing_key.pub | apt-key add -
    - echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" | tee /etc/apt/sources.list.d/google.list
    - apt-get update && apt-get install -y google-chrome-stable
  script:
    - go mod download
    - go work sync
    - go build -o agentbrowser ./apps/cli
    - go build ./...
  artifacts:
    paths:
      - agentbrowser

.test:
  stage: test
  image: golang:${GO_VERSION}
  before_script:
    - apt-get update && apt-get install -y wget gnupg
    - wget -q -O - https://dl-ssl.google.com/linux/linux_signing_key.pub | apt-key add -
    - echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" | tee /etc/apt/sources.list.d/google.list
    - apt-get update && apt-get install -y google-chrome-stable
  script:
    - go test ./...

python-test:
  stage: test
  image: python:3.11
  script:
    - pip install -e ./sdk/python
    - python -c "from agentbrowser import BrowserClient; print('Import test passed')"

docker:
  stage: deploy
  image: docker:latest
  services:
    - docker:dind
  script:
    - docker login -u gitlab-ci-token -p $CI_JOB_TOKEN registry.gitlab.com
    - docker build -t ${DOCKER_IMAGE}:latest .
    - docker build -t ${DOCKER_IMAGE}:${CI_COMMIT_SHA} .
    - docker push ${DOCKER_IMAGE}:latest
    - docker push ${DOCKER_IMAGE}:${CI_COMMIT_SHA}
  only:
    - main
```

---

## Battle Testing Checklist

### Pre-Deployment

- [ ] **Code Review**
  - [ ] All code has been reviewed
  - [ ] Security vulnerabilities addressed
  - [ ] Performance concerns addressed
  - [ ] Documentation updated

- [ ] **Testing**
  - [ ] Unit tests pass
  - [ ] Integration tests pass
  - [ ] End-to-end tests pass
  - [ ] Load tests pass
  - [ ] Security tests pass

- [ ] **Dependencies**
  - [ ] All dependencies are up-to-date
  - [ ] No known vulnerabilities in dependencies
  - [ ] License compliance checked

- [ ] **Configuration**
  - [ ] Production configuration prepared
  - [ ] Secrets managed securely
  - [ ] Environment-specific settings configured

- [ ] **Infrastructure**
  - [ ] Servers provisioned
  - [ ] Network configured
  - [ ] Storage configured
  - [ ] Monitoring configured

---

### Deployment

- [ ] **Deploy to Staging**
  - [ ] Staging environment deployed
  - [ ] Smoke tests pass
  - [ ] Performance tests pass

- [ ] **Deploy to Production**
  - [ ] Blue-green deployment
  - [ ] Canary deployment
  - [ ] Rollback plan tested

- [ ] **Verification**
  - [ ] Health checks pass
  - [ ] MCP tools list returns correctly
  - [ ] browser_map returns elements
  - [ ] All actions work (fill, click, navigate)
  - [ ] Token count < 500 for browser_map

---

### Post-Deployment

- [ ] **Monitoring**
  - [ ] Metrics are being collected
  - [ ] Alerts are configured
  - [ ] Logs are being aggregated
  - [ ] Traces are being collected

- [ ] **Performance**
  - [ ] Response times within SLA
  - [ ] Error rates within SLA
  - [ ] Resource usage within limits

- [ ] **Security**
  - [ ] Authentication working
  - [ ] Authorization working
  - [ ] Encryption working
  - [ ] No sensitive data in logs

- [ ] **Documentation**
  - [ ] README updated
  - [ ] API documentation updated
  - [ ] Architecture documentation updated
  - [ ] Deployment documentation updated

---

### Ongoing

- [ ] **Maintenance**
  - [ ] Regular backups
  - [ ] Dependency updates
  - [ ] Security patches
  - [ ] Performance tuning

- [ ] **Improvement**
  - [ ] Collect user feedback
  - [ ] Monitor error rates
  - [ ] Monitor performance
  - [ ] Plan next features

---

## Performance SLAs

| Metric | Target | Measurement |
|--------|--------|-------------|
| MCP tool response time | < 100ms | p99 latency |
| browser_map response time | < 500ms | p99 latency |
| browser_fill response time | < 200ms | p99 latency |
| browser_click response time | < 200ms | p99 latency |
| browser_navigate response time | < 2s | p99 latency |
| Token count per browser_map | < 500 | Average |
| Uptime | > 99.9% | Monthly |
| Error rate | < 0.1% | Requests |
| Memory usage | < 2GB per instance | Average |
| CPU usage | < 70% per instance | Average |

---

## Troubleshooting Guide

### Common Issues

#### 1. Chrome not found

**Error:** `executable file not found in $PATH`

**Solution:**
```bash
# Install Chrome
sudo apt-get install -y google-chrome-stable

# Or specify path
GOOGLE_CHROME_BIN=/path/to/chrome ./agentbrowser
```

#### 2. Chrome version incompatible

**Error:** ` Chrome version must be >= X.Y.Z.W`

**Solution:**
```bash
# Update Chrome
google-chrome-stable --version
sudo apt-get upgrade google-chrome-stable
```

#### 3. Port already in use

**Error:** `listen tcp :8080: bind: address already in use`

**Solution:**
```bash
# Find and kill the process
lsof -i :8080
kill -9 <PID>

# Or use a different port
./agentbrowser --port 8081
```

#### 4. Connection refused

**Error:** `connection refused`

**Solution:**
```bash
# Check if Chrome is running
ps aux | grep chrome

# Check if agentbrowser is running
ps aux | grep agentbrowser

# Check logs
journalctl -u agentbrowser -f
```

#### 5. Timeout

**Error:** `context deadline exceeded`

**Solution:**
```bash
# Increase timeout
./agentbrowser --timeout 60s

# Check Chrome logs
cat /tmp/chrome-debug.log
```

#### 6. Out of memory

**Error:** `killed` or `out of memory`

**Solution:**
```bash
# Increase memory limits
docker run --memory 4g ...

# Reduce concurrent instances
./agentbrowser --max-instances 5
```

#### 7. Invalid MCP request

**Error:** `invalid JSON-RPC request`

**Solution:**
```bash
# Check request format
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser

# Validate JSON
python -m json.tool < request.json
```

#### 8. Permission denied

**Error:** `permission denied`

**Solution:**
```bash
# Check file permissions
ls -la /path/to/file

# Fix permissions
chmod +x agentbrowser
chown user:user /path/to/file
```

---

## Support

### Getting Help

1. **Documentation:** https://github.com/AMRITO-KUNDU/agentbrowser
2. **Issues:** https://github.com/AMRITO-KUNDU/agentbrowser/issues
3. **Discussions:** https://github.com/AMRITO-KUNDU/agentbrowser/discussions
4. **Email:** support@agentbrowser.dev

### Reporting Issues

When reporting an issue, please include:

1. **Version:** `./agentbrowser --version`
2. **OS:** Linux/macOS/Windows
3. **Chrome version:** `google-chrome-stable --version`
4. **Steps to reproduce:**
5. **Expected behavior:**
6. **Actual behavior:**
7. **Logs:**
   ```bash
   # Enable debug logging
   DEBUG=true ./agentbrowser
   
   # Save logs to file
   ./agentbrowser 2>&1 | tee agentbrowser.log
   ```

### Debug Mode

```bash
# Enable debug logging
DEBUG=true LOG_LEVEL=debug ./agentbrowser

# Enable Chrome debug logging
GOOGLE_CHROME_ARGS="--enable-logging --v=1 --log-net-log=net.log" ./agentbrowser

# Save all logs
mkdir -p logs
./agentbrowser 2>&1 | tee logs/agentbrowser.log
```

---

## References

- [Model Context Protocol (MCP)](https://modelcontextprotocol.io)
- [go-rod Documentation](https://github.com/go-rod/rod)
- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go)
- [PinchTab](https://github.com/pinchtab/pinchtab)
- [OpenTelemetry](https://opentelemetry.io)
- [Prometheus](https://prometheus.io)
- [Grafana](https://grafana.com)

---

*Last updated: 2026-10-13*
