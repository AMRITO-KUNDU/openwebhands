# agentbrowser

**The Standard Browser Automation Framework for AI Agents**

[![Go Version](https://img.shields.io/badge/go-1.25.5-blue.svg)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](https://opensource.org/licenses/MIT)
[![MCP Compatible](https://img.shields.io/badge/MCP-2026%2F07%2F28-ff69b4.svg)](https://modelcontextprotocol.io)
[![GitHub Stars](https://img.shields.io/github/stars/AMRITO-KUNDU/agentbrowser?style=social)](https://github.com/AMRITO-KUNDU/agentbrowser)
[![Build Status](https://github.com/AMRITO-KUNDU/agentbrowser/actions/workflows/build.yml/badge.svg)](https://github.com/AMRITO-KUNDU/agentbrowser/actions)
[![Docker Image](https://img.shields.io/badge/docker-available-blue.svg)](https://github.com/AMRITO-KUNDU/agentbrowser/pkgs/container/agentbrowser)

---

## What is agentbrowser?

**agentbrowser** is a **plugin-native, MCP-native browser for AI agents** — a standardized way for agents (like **Claude Code, Cursor, and others**) to drive a real web browser through the **Model Context Protocol (MCP)**.

It is the browser *for* agents, not another agent. The framework carries the hard parts — page state, waits, element refs, sessions, observation — and the **control loop stays with the caller**. No goal→steps planner, no autonomous task runner (Constitution, Article XIII).

### Key Features

| Feature | Description | Benefit |
|---------|-------------|---------|
| **MCP Compatible** | Implements Model Context Protocol 2026-07-28 | Works with Claude Code, Cursor, and any MCP host |
| **Browser Automation** | Uses go-rod for Chrome DevTools Protocol | Auto-wait, iframe/shadow DOM support |
| **Token Efficient** | ZeroDOM-style filtering | < 500 tokens per page vs. 2000+ for screenshots |
| **Plugin Architecture** | Modular, extensible design | Easy to customize and extend |
| **Production Ready** | Docker, K8s, observability support | Enterprise deployable |
| **One-Click Install** | Simple installation on all platforms | Get started in minutes |

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        AI AGENT ECOSYSTEM                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐    │
│  │  Claude Code     │    │   Cursor         │    │   Custom AI     │    │
│  │                 │    │                 │    │   Agent         │    │
│  └────────┬────────┘    └────────┬────────┘    └────────┬────────┘    │
│           │                      │                      │              │
│           └──────────────────────┼──────────────────────┘              │
│                                  ▼                                            │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    agentbrowser                                │   │
│  │  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────┐ │   │
│  │  │   MCP Server     │    │    Go Kernel     │    │   Plugins   │ │   │
│  │  │ (mark3labs/mcp)  │◄───►│  (contracts)     │◄───►│             │ │   │
│  │  └─────────────────┘    └─────────────────┘    └─────────────┘ │   │
│  │           │                        │                        │         │   │
│  │           ▼                        ▼                        ▼         │   │
│  │  ┌─────────────────────────────────────────────────────────────┐ │   │
│  │  │                    Chrome/Chromium Browser                      │ │   │
│  │  │                  (via go-rod CDP connection)                   │ │   │
│  │  └─────────────────────────────────────────────────────────────┘ │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────┘
```

### Token Efficiency Comparison

| Approach | Tokens per Viewport | Description |
|----------|---------------------|-------------|
| Full DOM Dump | 10,000+ | Entire DOM as JSON |
| Screenshot + OCR | 2,000+ | Visual approach |
| agentbrowser ZeroDOM | **< 500** | Only interactive elements |
| agentbrowser (compact) | **~300** | Optimized format |

---

## Documentation

| Document | What it is |
|---|---|
| [docs/CONSTITUTION.md](docs/CONSTITUTION.md) | The standing law: the principles the project holds, and the one rule that defines it. |
| [docs/DESIGN.md](docs/DESIGN.md) | The design and the token model. |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | The module map. |
| [docs/PLUGINS.md](docs/PLUGINS.md) | How to write a plugin. |
| [docs/API.md](docs/API.md) | MCP tools, Go contracts, CLI and Python SDK reference. |
| [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | Deploying it: auth, TLS, probes, sizing, scaling and the known limits. |
| [docs/RUNBOOK.md](docs/RUNBOOK.md) | Run the live end-to-end test against a real browser. |
| [docs/PRINCIPLES-AUDIT.md](docs/PRINCIPLES-AUDIT.md) | How the code measures against the principles — including the gaps. |
| [docs/BENCHMARK.md](docs/BENCHMARK.md) | How to produce a measured number. |
| [docs/COMPETITOR-ROADMAP.md](docs/COMPETITOR-ROADMAP.md) | The field, and what to build next. |
| [CHANGELOG.md](CHANGELOG.md) | What changed, and when. |

Working on the project: [CONTRIBUTING.md](CONTRIBUTING.md) ·
[AGENTS.md](AGENTS.md) (for AI coding agents) · [GOVERNANCE.md](GOVERNANCE.md) ·
[SECURITY.md](SECURITY.md) · [SUPPORT.md](SUPPORT.md).

## Quick Start

### One-Click Installation

#### Linux/macOS

```bash
# Run the one-click installer
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/agentbrowser/master/install.sh | bash
```

#### Windows (PowerShell)

```powershell
# Run the one-click installer
iwr https://raw.githubusercontent.com/AMRITO-KUNDU/agentbrowser/master/install.ps1 -UseBasicParsing | iex
```

#### Manual Installation

```bash
# 1. Clone the repository
git clone https://github.com/AMRITO-KUNDU/agentbrowser.git
cd agentbrowser

# 2. Build the binary
go build -o agentbrowser ./apps/cli

# 3. Verify it works
./agentbrowser --version
```

### Test MCP Connection

```bash
# Send an MCP initialize request
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser

# List available tools
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}\n' | ./agentbrowser
```

Expected output:
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "tools": [
      {"name": "browser_map"},
      {"name": "browser_fill"},
      {"name": "browser_click"},
      {"name": "browser_navigate"}
    ]
  }
}
```

### Use with Python SDK

```bash
# 1. Install Python SDK
pip install -e ./sdk/python

# 2. Run the example
python examples/login.py
```

---

## Installation

### Prerequisites

> **Prerequisites**
> Run `scripts/setup-lightpanda.sh` once to download and start the Lightpanda browser.

| Requirement | Version | Install Link |
|-------------|---------|--------------|
| **Go** | 1.25.5+ | [https://go.dev/dl/](https://go.dev/dl/) |
| **Git** | Latest | [https://git-scm.com/downloads](https://git-scm.com/downloads) |
| **Chrome/Chromium** | Latest | [https://www.google.com/chrome/](https://www.google.com/chrome/) |
| **Python** (optional) | 3.10+ | [https://www.python.org/downloads/](https://www.python.org/downloads/) |

### From Source

```bash
# 1. Clone the repository
git clone https://github.com/AMRITO-KUNDU/agentbrowser.git
cd agentbrowser

# 2. Initialize Go workspace
go work sync

# 3. Build all modules
go build ./...

# 4. Build the main binary
go build -o agentbrowser ./apps/cli
```

### Go Dependencies

```bash
# Install all dependencies
go mod download

# Or let Go handle it automatically during build
```

### Python SDK (Optional)

```bash
# Install in development mode
cd sdk/python
pip install -e .

# Or install from PyPI (coming soon)
pip install agentbrowser
```

### Docker

```bash
# Build Docker image
docker build -t agentbrowser:latest .

# Run with Docker
docker run -it --rm -p 8080:8080 agentbrowser:latest
```

### Docker Compose (Production)

```yaml
version: '3.8'

services:
  agentbrowser:
    build: .
    ports:
      - "8080:8080"
    environment:
      - HEADLESS=true
      - MAX_INSTANCES=10
    restart: unless-stopped
```

---

## Usage

### CLI Usage

```bash
# Start the MCP server
./agentbrowser

# With custom configuration
./agentbrowser --config config.yaml

# With headless mode disabled (for debugging)
./agentbrowser --headless=false

# With custom Chrome binary
GOOGLE_CHROME_BIN=/usr/bin/google-chrome-stable ./agentbrowser

# With custom port
./agentbrowser --port 8081

# Health check
./agentbrowser --health-check

# Version
./agentbrowser --version

# Help
./agentbrowser --help
```

### Go SDK (embeddable)

The same engine is a Go library — no daemon, no subprocess, no runtime other than Go:

```go
import agentbrowser "agentbrowser/sdk"

c, err := agentbrowser.New(ctx, agentbrowser.Config{})
if err != nil {
    return err
}
defer c.Close()

if _, err := c.Navigate(ctx, "https://example.com"); err != nil {
    return err
}
page, err := c.Map(ctx) // interactive elements, each with a stable ref
for _, el := range page.Elements {
    fmt.Println(el.Handle, el.Role, el.Name)
}
_, err = c.Click(ctx, page.Elements[0].Handle)
```

It exposes navigation, map/snapshot/read/find, click/fill/select/check/upload/submit,
wait/eval/extract/assert, screenshot/PDF, console/network/dialogs, emulation,
request blocking, and tabs. Each client is its own workspace (tab + refs +
dispatcher). See [sdk/](sdk) for the full surface.

### MCP Tools

agentbrowser exposes **29 MCP tools** that AI agents can use — navigation, reading, acting, waiting/verifying, session/auth, media (screenshot, PDF), observation (console/network/dialogs) and control (emulate, block). See [docs/DESIGN.md](docs/DESIGN.md) for the design and [docs/API.md](docs/API.md) for the full inventory.

They are served over **stdio** (the default), or over **MCP Streamable HTTP** with `agentbrowser mcp-http --addr :8080` — so many agents can share one browser daemon instead of each spawning its own process.

#### 1. browser_map

Returns the current page's interactive elements as a numbered list.

**Example Output:**
```
[1] button 'Sign In'
[2] link 'Home'
[3] textbox 'Username'
[4] textbox 'Password'
[5] button 'Submit'
```

**Token Count:** ~10 tokens per element, **< 500 tokens for most pages**

#### 2. browser_fill

Fills an element with a value.

**Parameters:**
- `handle`: Element handle from browser_map (e.g., "3")
- `value`: Text to fill into the element

**Example:**
```json
{"handle": "3", "value": "my_username"}
```

#### 3. browser_click

Clicks an element.

**Parameters:**
- `handle`: Element handle from browser_map (e.g., "5")

**Example:**
```json
{"handle": "5"}
```

#### 4. browser_navigate

Navigates to a URL.

**Parameters:**
- `url`: URL to navigate to

**Example:**
```json
{"url": "https://example.com/login"}
```

#### 5. browser_read

Reads the page's text (capped and pageable), so an agent can understand a page —
not just list its elements — and decide where to go next.

**Parameters:**
- `max_chars` (optional): max characters to return (default 8000)
- `offset` (optional): start reading from this character offset
- `selector` (optional): CSS selector to restrict reading (default `body`)

#### 6. browser_wait

Waits until a JavaScript expression is truthy (or a timeout elapses) — resilience
instead of guessing.

**Parameters:**
- `condition` (required): JS expression that becomes truthy when ready
- `timeout_ms` (optional): timeout in milliseconds (default 30000)

#### 7-9. browser_back / browser_forward / browser_reload

History navigation and reload, for moving across multiple pages.

### Python SDK

```python
from agentbrowser import BrowserClient

# Initialize client
client = BrowserClient("./agentbrowser")

try:
    # Initialize MCP
    client.initialize()
    
    # Navigate to a URL
    client.browser_navigate("https://example.com")
    
    # Get page elements
    elements = client.browser_map()
    print(elements)
    
    # Fill a form
    client.browser_fill("3", "username")
    
    # Click a button
    client.browser_click("5")
    
finally:
    client.close()
```

### Full Workflow Example

```python
from agentbrowser import BrowserClient

def automate_login():
    client = BrowserClient("./agentbrowser")
    
    try:
        # Initialize
        client.initialize()
        
        # Navigate to login page
        print("Navigating to login page...")
        client.browser_navigate("https://example.com/login")
        
        # Get page elements
        print("\nPage elements:")
        elements = client.browser_map()
        print(elements)
        
        # Fill username and password
        # Note: Replace "1" and "2" with actual handles from your page
        print("\nFilling username...")
        client.browser_fill("1", "my_username")
        
        print("Filling password...")
        client.browser_fill("2", "my_password")
        
        # Click login button
        print("\nClicking login button...")
        client.browser_click("3")
        
        # Wait and verify
        print("\nVerifying login...")
        client.browser_navigate("https://example.com/dashboard")
        
        print("\nDashboard elements:")
        print(client.browser_map())
        
        print("\n✅ Login automation completed!")
        
    finally:
        client.close()

if __name__ == "__main__":
    automate_login()
```

---

## Configuration

### Configuration File

Create `config.yaml`:

```yaml
server:
  host: 0.0.0.0
  port: 8080
  max_connections: 100
  idle_timeout: 300s

browser:
  headless: true
  bin_path: /usr/bin/google-chrome-stable
  user_data_dir: /tmp/chrome-user-data

mapper:
  filter_interactive: true
  format: compact
  max_elements: 100
  token_budget: 500

logging:
  level: info
  format: json
  output: stdout

metrics:
  enabled: true
  port: 9090
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `HEADLESS` | Run browser in headless mode | `true` |
| `GOOGLE_CHROME_BIN` | Path to Chrome/Chromium binary | Auto-detected |
| `CHROME_USER_DATA_DIR` | User data directory | `/tmp/chrome-user-data` |
| `PINCHTAB_URL` | PinchTab server URL | `http://localhost:8080` |
| `MAX_INSTANCES` | Maximum browser instances | `10` |
| `LOG_LEVEL` | Logging level | `info` |
| `METRICS_PORT` | Prometheus metrics port | `9090` |

### Command Line Arguments

```bash
# Run with custom configuration
./agentbrowser --config config.yaml

# Override specific settings
./agentbrowser --headless --port 8081 --max-instances 20
```

---

## Architecture

### Core Components

```
agentbrowser/
├── apps/                      # Application entry points
│   └── cli/                  # Command-line interface
│
├── contracts/                # Core interfaces
│   ├── browser.go           # Browser interface
│   ├── mapper.go            # PageMapper interface
│   ├── action.go            # ActionDispatcher interface
│   ├── observer.go          # EventBus interface
│   └── ...
│
├── kernel/                   # Core plugin infrastructure
│   ├── plugin.go            # Plugin interface
│   └── bus.go               # Event bus
│
├── plugins/                  # Plugin implementations
│   ├── browser-lightpanda/          # Browser (go-rod)
│   ├── mapper-zerodom/       # DOM mapping
│   ├── action-fill/          # Fill action
│   ├── action-click/         # Click action
│   ├── action-navigate/      # Navigate action
│   ├── action-wait/          # Wait action
│   ├── observer-network/     # Network observer
│   ├── protocol-mcp/         # MCP protocol
│   └── protocol-stdio/       # stdio protocol
│
├── sdk/                      # SDKs
│   └── python/              # Python SDK
│
├── docs/                     # Documentation
│   ├── ARCHITECTURE.md       # Architecture details
│   ├── API.md               # API reference
│   ├── DEVELOPMENT.md       # Development guide
│   ├── PLUGINS.md           # Plugin development
│   └── PRODUCTION.md        # Production deployment
│
├── examples/                 # Usage examples
├── benchmarks/               # Performance tests
└── scripts/                  # Utility scripts
```

### Data Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    MCP CLIENT (Claude Code, Cursor)                   │
└───────────────────────────────┬─────────────────────────────────┘
                                        │
                                        ▼
┌─────────────────────────────────────────────────────────────────┐
│                    agentbrowser                                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                     │
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────┐ │
│  │  protocol-mcp    │    │  apps/cli        │    │  kernel      │ │
│  │  (MCP Server)    │◄───►│  (main.go)       │◄───►│  (Bus)       │ │
│  └─────────────────┘    └─────────────────┘    └─────────────┘ │
│           │                        │                        │         │
│           ▼                        ▼                        ▼         │
│  ┌─────────────────┐    ┌─────────────┐    ┌─────────────┐ │
│  │  protocol-mcp    │    │  dispatcher  │    │  observer-   │ │
│  │  (Tool Handlers) │    │             │    │  network     │ │
│  └────────┬────────┘    └──────┬──────┘    └─────────────┘ │
│           │                      │                          │
│           └──────────────────────┼──────────────────────┘         │
│                                  ▼                                 │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    Plugins                                │ │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐          │ │
│  │  │  browser-    │  │  mapper-     │  │  action-     │          │ │
│  │  │  rod        │  │  zerodom     │  │  fill        │          │ │
│  │  └─────────────┘  └─────────────┘  └─────────────┘          │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                           │                                              │
│                           ▼                                              │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    Chrome/Chromium                              │ │
│  │                  (via go-rod CDP connection)                     │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                     │
└─────────────────────────────────────────────────────────────────┘
```

### Plugin Lifecycle

```
1. REGISTRATION
   - CLI discovers plugins in plugins/ directory
   - Each plugin provides Name() and Manifest()
   
2. INITIALIZATION
   - CLI creates Dependencies struct
   - Each plugin's Init(ctx, deps) is called
   - Plugins can access other plugins through deps
   
3. STARTUP
   - Each plugin's Start(ctx) is called
   - Plugins can subscribe to events
   - Plugins can start background tasks
   
4. RUNTIME
   - Plugins process incoming requests
   - Plugins publish and consume events
   - Plugins maintain their own state
   
5. SHUTDOWN
   - Each plugin's Stop(ctx) is called (in reverse order)
   - Plugins clean up resources
   - Plugins unsubscribe from events
```

---

## Use Cases

### 1. Web Automation

Automate web interactions for testing, scraping, or workflow automation.

```python
from agentbrowser import BrowserClient

client = BrowserClient("./agentbrowser")
client.initialize()

# Automate a workflow
client.browser_navigate("https://example.com/admin")
client.browser_fill("1", "admin@example.com")
client.browser_fill("2", "password123")
client.browser_click("3")  # Login
client.browser_click("4")  # Delete old data
client.browser_click("5")  # Confirm
```

### 2. AI Agent Integration

Use with AI agents like Claude Code or Cursor:

```yaml
# Claude Code configuration
tools:
  - name: agentbrowser
    path: ./agentbrowser
    # Automatically discovers MCP tools
```

### 3. Testing

Test web applications with intelligent element finding:

```python
# Test a login flow
client.browser_navigate("https://example.com/login")
elements = client.browser_map()

# Find login form
test_login_form(elements)
```

### 4. Data Extraction

Extract structured data from web pages:

```python
# Get all links on a page
client.browser_navigate("https://example.com")
elements = client.browser_map()

# Filter links
links = [e for e in elements if e.role == "link"]
```

### 5. Monitoring

Monitor web applications for changes:

```python
# Get baseline
baseline = client.browser_map()

# Wait and check for changes
import time
time.sleep(5)
new_state = client.browser_map()

# Compare
# (Would use mapper.Diff() in Go)
```

---

## Performance

### Benchmarks

| Metric | Value | Notes |
|--------|-------|-------|
| MCP tool response time | < 100ms | p99 latency |
| browser_map response time | < 500ms | p99 latency |
| Token count per map | < 500 | Average |
| Memory per instance | ~200MB | Chrome + Go |
| Concurrent instances | 10+ | Configurable |

### Token Efficiency

**Why agentbrowser is token-efficient:**

1. **Only interactive elements**: Filters to buttons, links, inputs, etc.
2. **Flat format**: `[1] button 'Sign In'` instead of nested JSON
3. **No screenshots**: Doesn't waste tokens on visual information
4. **Deterministic**: Same elements get same handles across sessions

**Comparison:**
- Screenshot + OCR: 2000+ tokens per viewport
- Full DOM: 10000+ tokens
- **agentbrowser: < 500 tokens**

---

## Production Deployment

### Docker

```bash
# Build
docker build -t agentbrowser:latest .

# Run
docker run -d -p 8080:8080 agentbrowser:latest
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agentbrowser
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: agentbrowser
        image: agentbrowser:latest
        ports:
        - containerPort: 8080
        resources:
          limits:
            memory: 2Gi
            cpu: 2000m
```

### Load Balancing

```yaml
# docker-compose.yml
version: '3.8'

services:
  agentbrowser-1:
    build: .
    ports:
      - "8080:8080"
  
  agentbrowser-2:
    build: .
    ports:
      - "8081:8080"
  
  nginx:
    image: nginx
    ports:
      - "80:80"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
```

### Monitoring

agentbrowser exposes Prometheus metrics:

```
# HELP agentbrowser_requests_total Total MCP requests
agentbrowser_requests_total{tool="browser_map"} 123

# HELP agentbrowser_tokens_per_map Tokens per map call
agentbrowser_tokens_per_map_bucket{le="500"} 100
```

---

## Plugins

### Plugin Architecture

agentbrowser uses a **plugin-based architecture**:

| Plugin | Purpose | Technology |
|--------|---------|------------|
| `browser-lightpanda` | Browser automation | go-rod |
| `mapper-zerodom` | DOM mapping | CDP Accessibility Tree |
| `action-fill` | Fill form elements | go-rod |
| `action-click` | Click elements | go-rod |
| `action-navigate` | Navigate to URLs | go-rod |
| `action-wait` | Wait utilities | go-rod |
| `protocol-mcp` | MCP protocol | mark3labs/mcp-go |
| `protocol-stdio` | stdio fallback | Custom |
| `observer-network` | Network observation | Custom |

### Creating a Plugin

See [PLUGINS.md](./docs/PLUGINS.md) for complete plugin development guide.

---

## Roadmap

### v0.1.x (Current)
- [x] Basic MCP support
- [x] Browser automation with go-rod
- [x] ZeroDOM mapper
- [x] Basic action plugins
- [x] Python SDK
- [x] Docker support

### v0.2.0 (Next)
- [ ] PinchTab integration
- [ ] Enhanced error handling
- [ ] More action plugins
- [ ] Better element identification
- [ ] Performance optimizations

### v0.3.0 (Future)
- [ ] Multi-tab support
- [ ] Session management
- [ ] Authentication support
- [ ] File upload/download
- [ ] Advanced selectors

### v1.0.0 (Enterprise)
- [ ] Production-ready features
- [ ] Full observability
- [ ] High availability
- [ ] Security features
- [ ] Documentation

---

## Contributing

We welcome contributions! See [DEVELOPMENT.md](./docs/DEVELOPMENT.md) for:
- Development setup
- Code style guidelines
- Testing requirements
- Contribution workflow

### Getting Started

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Write tests
5. Update documentation
6. Submit a pull request

### Code of Conduct

This project follows a [Code of Conduct](CODE_OF_CONDUCT.md). Be respectful and inclusive.

---

## License

agentbrowser is licensed under the **MIT License**. See [LICENSE](LICENSE) for details.

---

## Support

### Getting Help

- **Documentation**: https://github.com/AMRITO-KUNDU/agentbrowser
- **Issues**: https://github.com/AMRITO-KUNDU/agentbrowser/issues
- **Discussions**: https://github.com/AMRITO-KUNDU/agentbrowser/discussions
- **Email**: support@agentbrowser.dev

### Reporting Issues

When reporting an issue, please include:
1. agentbrowser version (`./agentbrowser --version`)
2. Operating system
3. Chrome version
4. Steps to reproduce
5. Expected vs. actual behavior
6. Relevant logs

### Community

Join our community:
- **GitHub Discussions**: Ask questions, share ideas
- **GitHub Issues**: Report bugs, request features
- **Pull Requests**: Contribute code

---

## Acknowledgments

agentbrowser builds on these excellent projects:

- [go-rod](https://github.com/go-rod/rod) - High-level Chrome DevTools Protocol driver
- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) - MCP implementation for Go
- [Model Context Protocol](https://modelcontextprotocol.io) - Standard for AI tool integration

---

## References

- [Model Context Protocol Specification](https://modelcontextprotocol.io/specification)
- [go-rod Documentation](https://go-rod.github.io/)
- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go)
- [Chrome DevTools Protocol](https://chromedevtools.github.io/devtools-protocol/)

---

*Built with ❤️ for the AI agent community*

*Last updated: 2026-10-13*
