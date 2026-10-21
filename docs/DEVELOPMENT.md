# Development Guide

## Overview

This guide provides everything you need to know to develop, extend, and contribute to openwebhands.

---

## Table of Contents
1. [Getting Started](#getting-started)
2. [Project Structure](#project-structure)
3. [Building the Project](#building-the-project)
4. [Plugin Development](#plugin-development)
5. [Testing](#testing)
6. [Debugging](#debugging)
7. [Contributing](#contributing)
8. [Code Style](#code-style)
9. [Release Process](#release-process)

---

## Getting Started

### Prerequisites

- **Go 1.27.2+** - [Download Go](https://go.dev/dl/)
- **Git** - [Download Git](https://git-scm.com/downloads)
- **Chrome/Chromium** - Required for browser automation
- **Python 3.10+** (optional) - For Python SDK development

### Installation

```bash
# Clone the repository
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands

# Initialize Go workspace
go work sync

# Install dependencies
go mod download

# Build the project
go build -o openwebhands ./apps/cli
```

---

## Project Structure

```
openwebhands/
├── apps/                      # Application entry points
│   └── cli/                  # Command-line interface
│       ├── main.go          # Main entry point
│       ├── dispatcher.go    # Dispatcher implementation
│       └── go.mod           # Go module file
│
├── contracts/                # Core interfaces (shared dependencies)
│   ├── browser.go           # Browser interface
│   ├── mapper.go            # PageMapper interface
│   ├── action.go            # ActionDispatcher interface
│   ├── observer.go          # EventBus interface
│   ├── agent.go             # Agent interface
│   ├── llm.go               # LLM interface
│   ├── manifest.go          # Plugin manifest
│   └── go.mod               # Go module file
│
├── kernel/                   # Core plugin infrastructure
│   ├── plugin.go            # Plugin interface
│   └── bus.go               # Event bus implementation
│
├── plugins/                  # Plugin implementations
│   ├── browser-lightpanda/          # Browser plugin (go-rod)
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── mapper-zerodom/       # Page mapper plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── action-fill/          # Fill action plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── action-click/         # Click action plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── action-navigate/      # Navigate action plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── action-wait/          # Wait action plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── observer-network/     # Network observer plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   ├── protocol-mcp/         # MCP protocol plugin
│   │   ├── plugin.go        # Plugin implementation
│   │   └── go.mod           # Go module file
│   │
│   └── protocol-stdio/       # stdio protocol plugin
│       ├── plugin.go        # Plugin implementation
│       └── go.mod           # Go module file
│
├── sdk/                      # SDK implementations
│   └── python/              # Python SDK
│       ├── openwebhands/    # Python package
│       │   ├── __init__.py
│       │   └── client.py   # Python client
│       └── pyproject.toml   # Python project configuration
│
├── examples/                 # Example usage
│   ├── login.py             # Login example
│   └── ...                 # More examples
│
├── benchmarks/               # Performance benchmarks
│   └── run.py               # Benchmark script
│
├── docs/                     # Documentation
│   ├── CONSTITUTION.md      # The standing principles
│   ├── DESIGN.md            # Design and the module map
│   ├── API.md               # API reference
│   ├── DEVELOPMENT.md       # This file
│   ├── PLUGINS.md           # Plugin development guide
│   ├── DEPLOYMENT.md        # Deployment guide
│   ├── RESILIENCE.md        # What makes it work on real pages
│   └── RUNBOOK.md           # Operational runbook
│
├── scripts/                  # Utility scripts
│   ├── live-test.py         # Live end-to-end checks against a real browser
│   ├── corpus-test.py       # A corpus of real sites
│   └── benchmark.py         # Benchmarks
│
├── .github/                  # GitHub configuration
│   └── workflows/           # GitHub Actions workflows
│       ├── build.yml        # Build workflow
│       ├── test.yml         # Test workflow
│       └── release.yml      # Release workflow
│
├── go.work                  # Go workspace file
├── go.work.sum              # Go workspace checksums
├── go.mod                   # Root Go module file (if any)
├── Makefile                 # Makefile for common tasks
├── README.md                # Main README
├── LICENSE                  # License file
├── install.sh               # One-click installer (Linux/macOS)
└── install.ps1              # One-click installer (Windows)
```

---

## Building the Project

### Build All Modules

```bash
# Sync Go workspace
go work sync

# Build all Go modules
go build ./...

# Build the main binary
go build -o openwebhands ./apps/cli
```

### Build for Different Platforms

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o openwebhands-linux ./apps/cli

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o openwebhands-mac-intel ./apps/cli

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o openwebhands-mac-arm ./apps/cli

# Windows
GOOS=windows GOARCH=amd64 go build -o openwebhands.exe ./apps/cli
```

### Docker Build

```bash
# Build Docker image
docker build -t openwebhands:latest .

# Build with multi-platform support
docker buildx build --platform linux/amd64,linux/arm64,darwin/amd64,darwin/arm64 -t openwebhands:latest --push .
```

### Makefile Commands

```bash
# Build everything
make build

# Build for release
make release

# Clean build artifacts
make clean

# Run tests
make test

# Run all checks
make check

# Build Docker image
make docker

# Push Docker image
make push
```

---

## Plugin Development

### Creating a New Plugin

#### Step 1: Define the Plugin Structure

```bash
# Create plugin directory
mkdir -p plugins/your-plugin
cd plugins/your-plugin

# Create plugin.go
touch plugin.go

# Initialize Go module
go mod init openwebhands/plugins/your-plugin
```

#### Step 2: Implement the Plugin Interface

```go
package main

import (
    "context"
    "openwebhands/contracts"
    "openwebhands/kernel"
)

// YourPlugin implements kernel.Plugin interface
type YourPlugin struct {
    // Add your plugin state here
    config Config
}

// Config represents your plugin configuration
type Config struct {
    // Add your configuration fields
}

// Name returns the plugin name
func (p *YourPlugin) Name() string {
    return "your-plugin"
}

// Manifest returns the plugin manifest
func (p *YourPlugin) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Name:     "your-plugin",
        Version:  "0.1.0",
        Language: "go",
        Entry:    "./plugins/your-plugin",
        Provides: []string{"capability1", "capability2"},
        Requires: []string{"contracts.Browser"},
        Config:   map[string]any{"setting": "value"},
    }
}

// Init initializes the plugin
func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Initialize your plugin
    // Access dependencies from deps
    p.config = Config{
        // Initialize from deps or environment
    }
    return nil
}

// Start starts the plugin
func (p *YourPlugin) Start(ctx context.Context) error {
    // Start your plugin
    // Subscribe to events, start background tasks, etc.
    return nil
}

// Stop stops the plugin
func (p *YourPlugin) Stop(ctx context.Context) error {
    // Clean up resources
    return nil
}
```

#### Step 3: Add to Workspace

Edit `go.work`:

```bash
# In go.work, add your plugin to the use directive
go work use ./plugins/your-plugin
```

#### Step 4: Add to CLI

Edit `apps/cli/main.go`:

```go
import (
    // ... other imports
    "openwebhands/plugins/your-plugin"
)

func main() {
    // ... existing code
    
    // Initialize your plugin
    yourPlugin := &yourplugin.YourPlugin{}
    if err := yourPlugin.Init(ctx, kernel.Dependencies{
        Browser:    browser,
        Mapper:     mapper,
        Dispatcher: dispatcher,
        Tab:        tab,
        Bus:        bus,
    }); err != nil {
        log.Fatalf("Failed to initialize your-plugin: %v", err)
    }
    
    if err := yourPlugin.Start(ctx); err != nil {
        log.Fatalf("Failed to start your-plugin: %v", err)
    }
    
    // ... rest of the code
}
```

### Plugin Types

#### Browser Plugin

Implements `contracts.Browser` interface:

```go
type BrowserPlugin struct {
    // Implements contracts.Browser
}

func (b *BrowserPlugin) Launch(ctx context.Context, cfg contracts.LaunchConfig) error
func (b *BrowserPlugin) Close(ctx context.Context) error
func (b *BrowserPlugin) NewTab(ctx context.Context) (contracts.Tab, error)
func (b *BrowserPlugin) Tabs(ctx context.Context) ([]contracts.Tab, error)
func (b *BrowserPlugin) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error)
```

#### Mapper Plugin

Implements `contracts.PageMapper` interface:

```go
type MapperPlugin struct {
    // Implements contracts.PageMapper
}

func (m *MapperPlugin) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error)
func (m *MapperPlugin) Diff(before, after contracts.PageState) contracts.PageDelta
```

#### Action Plugin

Implements part of `contracts.ActionDispatcher` interface:

```go
type ActionPlugin struct {
    // Implements specific actions
}

func (a *ActionPlugin) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error)
func (a *ActionPlugin) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error)
func (a *ActionPlugin) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error)
```

#### Protocol Plugin

Handles protocol communication:

```go
type ProtocolPlugin struct {
    // Implements kernel.Plugin
}

func (p *ProtocolPlugin) Init(ctx context.Context, deps kernel.Dependencies) error
func (p *ProtocolPlugin) Start(ctx context.Context) error
func (p *ProtocolPlugin) Stop(ctx context.Context) error
```

### Plugin Lifecycle

```
Initialization:
  1. CLI loads all plugins
  2. CLI creates Dependencies struct
  3. For each plugin:
     - Call Init(ctx, deps)
  4. For each plugin:
     - Call Start(ctx)
  
Runtime:
  - Plugins run in background
  - Plugins can subscribe to events
  - Plugins can publish events
  - Plugins can provide capabilities to other plugins
  
Shutdown:
  1. CLI receives shutdown signal
  2. For each plugin (in reverse order):
     - Call Stop(ctx)
  3. Clean up resources
```

### Inter-Plugin Communication

#### Using the Event Bus

```go
// In your plugin's Init or Start method
func (p *YourPlugin) Start(ctx context.Context) error {
    // Subscribe to events
    deps.Bus.Subscribe("action.after", func(e contracts.Event) {
        // Handle action completion
        fmt.Printf("Action completed: %v\n", e.Payload)
    })
    
    // Publish events
    deps.Bus.Publish("your-plugin.event", contracts.Event{
        Topic:     "your-plugin.event",
        Timestamp: time.Now(),
        Source:    "your-plugin",
        Payload:   map[string]any{"data": "value"},
    })
    
    return nil
}
```

#### Accessing Dependencies

```go
func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Access browser
    browser := deps.Browser
    
    // Access mapper
    mapper := deps.Mapper
    
    // Access dispatcher
    dispatcher := deps.Dispatcher
    
    // Access current tab
    tab := deps.Tab
    
    // Access event bus
    bus := deps.Bus
    
    return nil
}
```

---

## Testing

### Unit Tests

```go
package yourplugin

import (
    "context"
    "testing"
)

func TestYourFunction(t *testing.T) {
    ctx := context.Background()
    
    // Setup
    plugin := &YourPlugin{}
    
    // Test
    result, err := plugin.YourFunction(ctx, input)
    if err != nil {
        t.Fatalf("Expected no error, got: %v", err)
    }
    
    if result != expected {
        t.Errorf("Expected %v, got %v", expected, result)
    }
}
```

### Integration Tests

```go
package integration

import (
    "context"
    "testing"
    "openwebhands/contracts"
    "openwebhands/plugins/browser-lightpanda"
)

func TestBrowserIntegration(t *testing.T) {
    ctx := context.Background()
    
    // Setup browser
    browser := &rod.LightpandaBrowser{}
    if err := browser.Launch(ctx, contracts.LaunchConfig{Headless: true}); err != nil {
        t.Fatalf("Failed to launch browser: %v", err)
    }
    defer browser.Close(ctx)
    
    // Test navigation
    tab, err := browser.NewTab(ctx)
    if err != nil {
        t.Fatalf("Failed to create tab: %v", err)
    }
    
    if err := tab.Navigate(ctx, "https://example.com"); err != nil {
        t.Fatalf("Failed to navigate: %v", err)
    }
    
    url, err := tab.URL(ctx)
    if err != nil {
        t.Fatalf("Failed to get URL: %v", err)
    }
    
    if url != "https://example.com/" {
        t.Errorf("Expected URL %s, got %s", "https://example.com/", url)
    }
}
```

### End-to-End Tests

```python
# tests/e2e/test_basic.py
import subprocess
import json
import time

def test_mcp_handshake():
    """Test MCP handshake"""
    proc = subprocess.Popen(
        ["./openwebhands"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    
    # Send initialize request
    request = {
        "jsonrpc": "2.0",
        "id": 1,
        "method": "initialize",
        "params": {
            "protocolVersion": "2025-06-18",
            "capabilities": {},
            "clientInfo": {"name": "test", "version": "1.0"}
        }
    }
    
    proc.stdin.write(json.dumps(request) + "\n")
    proc.stdin.flush()
    
    # Read response
    response = proc.stdout.readline()
    result = json.loads(response)
    
    assert result["jsonrpc"] == "2.0"
    assert result["id"] == 1
    assert "result" in result
    
    proc.terminate()

def test_tools_list():
    """Test tools/list endpoint"""
    proc = subprocess.Popen(
        ["./openwebhands"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    
    # Initialize
    init_request = {
        "jsonrpc": "2.0",
        "id": 1,
        "method": "initialize",
        "params": {
            "protocolVersion": "2025-06-18",
            "capabilities": {},
            "clientInfo": {"name": "test", "version": "1.0"}
        }
    }
    
    proc.stdin.write(json.dumps(init_request) + "\n")
    proc.stdin.flush()
    
    # List tools
    list_request = {
        "jsonrpc": "2.0",
        "id": 2,
        "method": "tools/list",
        "params": {}
    }
    
    proc.stdin.write(json.dumps(list_request) + "\n")
    proc.stdin.flush()
    
    # Read responses (skip init, get list)
    proc.stdout.readline()  # Skip init response
    response = proc.stdout.readline()
    result = json.loads(response)
    
    assert result["jsonrpc"] == "2.0"
    assert result["id"] == 2
    assert "result" in result
    assert "tools" in result["result"]
    assert len(result["result"]["tools"]) >= 4
    
    proc.terminate()
```

### Run Tests

```bash
# Run Go tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestBrowserIntegration ./plugins/browser-lightpanda

# Run Python tests
cd tests
python -m pytest

# Run e2e tests
python tests/e2e/test_basic.py
```

### Test Configuration

```yaml
# tests/config.yaml
browser:
  headless: true
  timeout: 30s

server:
  port: 8081

logging:
  level: debug
```

---

## Debugging

### Go Debugging

```bash
# Run with debug logging
DEBUG=true LOG_LEVEL=debug ./openwebhands

# Run with delve debugger
dlv debug ./apps/cli -- headless=true

# Set breakpoints
dlv exec ./openwebhands --break main.main

# Inspect variables
(dlv) p variableName
(dlv) p *variablePointer
```

### Chrome Debugging

```bash
# Enable Chrome debug logging
GOOGLE_CHROME_ARGS="--enable-logging --v=1 --log-net-log=net.log" ./openwebhands

# Remote debugging port
GOOGLE_CHROME_ARGS="--remote-debugging-port=9222" ./openwebhands

# View Chrome logs
cat /tmp/chrome-debug.log
```

### MCP Debugging

```bash
# Log all MCP requests/responses
DEBUG_MCP=true ./openwebhands

# Test MCP handshake manually
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./openwebhands

# Test tools/list manually
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}\n' | ./openwebhands
```

### Network Debugging

```bash
# Check network connections
netstat -tuln | grep openwebhands
lsof -i :8080

# Test connectivity
curl -v http://localhost:8080/health
telnet localhost 8080
```

---

## Contributing

### Contribution Guidelines

1. **Fork the repository**
2. **Create a feature branch**
3. **Make your changes**
4. **Write tests**
5. **Update documentation**
6. **Submit a pull request**

### Pull Request Checklist

- [ ] Code follows the style guide
- [ ] All tests pass
- [ ] New tests added for new functionality
- [ ] Documentation updated
- [ ] No breaking changes (unless necessary)
- [ ] Commit messages are descriptive
- [ ] Pull request description explains the changes

### Code Review Process

1. **Automated checks** (GitHub Actions)
   - Build passes
   - Tests pass
   - Code formatting (gofmt)
   - Linting (golangci-lint)
   - Security scanning (gosec)

2. **Manual review**
   - Maintainers review the code
   - Feedback provided within 48 hours
   - Address all feedback

3. **Merge**
   - Squash and merge for feature branches
   - Merge commit for bug fixes

### Commit Message Format

```
type(scope): subject

body

footer
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes
- `refactor`: Code refactoring
- `perf`: Performance improvements
- `test`: Test changes
- `chore`: Other changes

**Example:**
```
feat(browser-lightpanda): add support for Chrome flags

This commit adds support for configuring Chrome with custom flags
through the LaunchConfig struct.

Fixes #123
```

---

## Code Style

### Go Style Guide

1. **Formatting**
   - Use `gofmt` for formatting
   - Run `gofmt -s -w .` to format all files

2. **Naming**
   - Use camelCase for variables and functions
   - Use PascalCase for exported types and functions
   - Use all lowercase for package names

3. **Comments**
   - Use `//` for line comments
   - Use `/* */` for block comments
   - Use `//go:linkname` for linker directives
   - Start comments with the name of the thing being described

4. **Error Handling**
   - Check errors explicitly
   - Wrap errors with context
   - Use `fmt.Errorf` for creating errors

5. **Imports**
   - Group imports by package
   - Separate standard library, third-party, and local imports
   - Use `goimports` for managing imports

6. **Testing**
   - Use table-driven tests for similar test cases
   - Keep tests short and focused
   - Test both success and error cases

### Example Code

```go
// Good example
package mapper

import (
    "context"
    "fmt"
    
    "github.com/go-rod/rod"
    "openwebhands/contracts"
)

// ZeroDOMMapper implements contracts.PageMapper
type ZeroDOMMapper struct {
    handleMap map[string]int64
}

// NewZeroDOMMapper creates a new ZeroDOMMapper
func NewZeroDOMMapper() *ZeroDOMMapper {
    return &ZeroDOMMapper{
        handleMap: make(map[string]int64),
    }
}

// Map implements contracts.PageMapper
func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
    // Implementation
}

// Bad example (what to avoid)
package mapper

import * from "context"  // Don't use wildcard imports

// ZDM is unclear abbreviation
type ZDM struct { // Use descriptive names
    hm map[string]int64 // Unclear variable name
}

// New creates a new ZDM
type ZDM struct{} // Missing documentation

// Map does the mapping
func (m *ZDM) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
    // ...
}
```

---

## Release Process

### Versioning

openwebhands uses Semantic Versioning (SemVer 2.0.0):

- **MAJOR**: Breaking changes to the API
- **MINOR**: Backwards-compatible new features
- **PATCH**: Backwards-compatible bug fixes

### Release Steps

1. **Update version**
   ```bash
   # Update version in all relevant files
   sed -i 's/0.1.0/0.2.0/g' README.md docs/* examples/*
   
   # Update go.mod files
   sed -i 's/module openwebhands.*//' contracts/go.mod kernel/go.mod plugins/*/go.mod
   ```

2. **Update changelog**
   ```markdown
   ## v0.2.0 (2026-XX-XX)
   
   ### Features
   - Added new feature X
   - Added new feature Y
   
   ### Bug Fixes
   - Fixed bug in Z
   
   ### Breaking Changes
   - Changed API for A
   ```

3. **Create release branch**
   ```bash
   git checkout -b release/v0.2.0
   git commit -am "Prepare release v0.2.0"
   ```

4. **Run tests**
   ```bash
   make test
   ```

5. **Create GitHub release**
   ```bash
   git tag v0.2.0
   git push origin v0.2.0
   
   # Create release on GitHub
   gh release create v0.2.0 --notes "Release notes"
   ```

6. **Publish artifacts**
   ```bash
   # Build binaries
   make release
   
   # Upload to GitHub release
   gh release upload v0.2.0 openwebhands-linux-amd64
   gh release upload v0.2.0 openwebhands-linux-arm64
   gh release upload v0.2.0 openwebhands-darwin-amd64
   gh release upload v0.2.0 openwebhands-darwin-arm64
   gh release upload v0.2.0 openwebhands-windows-amd64.exe
   
   # Publish Docker image
   make push
   ```

7. **Update documentation**
   - Update README.md
   - Update version in documentation
   - Update installation instructions

8. **Announce release**
   - Update GitHub release notes
   - Post to Discord/Slack
   - Send email to mailing list
   - Update website

---

## Troubleshooting

### Common Development Issues

#### 1. Go module not found

**Error:** `cannot find module openwebhands/contracts`

**Solution:**
```bash
# Initialize Go workspace
go work init ./kernel ./contracts ./plugins/* ./apps/cli

# Sync dependencies
go work sync
```

#### 2. Import path issues

**Error:** `cannot find package`

**Solution:**
```bash
# Make sure go.mod files are correct
# Check import paths in code match go.mod module paths
```

#### 3. Chrome not found

**Error:** `executable file not found in $PATH`

**Solution:**
```bash
# Install Chrome
# Linux
debian: sudo apt-get install -y google-chrome-stable
fedora: sudo dnf install -y google-chrome-stable

# macOS
brew install --cask google-chrome

# Or specify path
GOOGLE_CHROME_BIN=/path/to/chrome ./openwebhands
```

#### 4. Port already in use

**Error:** `listen tcp :8080: bind: address already in use`

**Solution:**
```bash
# Find and kill the process
lsof -i :8080
kill -9 <PID>

# Or use a different port
./openwebhands --port 8081
```

#### 5. Permission denied

**Error:** `permission denied`

**Solution:**
```bash
# Make binary executable
chmod +x openwebhands

# Or run with sudo (not recommended for development)
sudo ./openwebhands
```

---

## Resources

- [Go Documentation](https://go.dev/doc)
- [Go Modules](https://go.dev/doc/modules)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)
- [Model Context Protocol](https://modelcontextprotocol.io)

---

## Community

- **GitHub Discussions**: https://github.com/AMRITO-KUNDU/openwebhands/discussions
- **Issues**: https://github.com/AMRITO-KUNDU/openwebhands/issues
- **Pull Requests**: https://github.com/AMRITO-KUNDU/openwebhands/pulls
- **Email**: support@openwebhands.dev

---

*Last updated: 2026-10-13*
