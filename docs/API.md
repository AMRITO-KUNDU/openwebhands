# API Reference

## Overview

This document provides a comprehensive reference for all openwebhands APIs, including MCP tools, Go interfaces, and Python SDK methods.

---

## Table of Contents
1. [MCP API](#mcp-api)
2. [Go Contracts API](#go-contracts-api)
3. [Go Kernel API](#go-kernel-api)
4. [Python SDK API](#python-sdk-api)
5. [CLI Reference](#cli-reference)
6. [Configuration API](#configuration-api)
7. [Examples](#examples)

---

## MCP API

openwebhands implements the Model Context Protocol (MCP) 2025-06-18 specification. All communication is via JSON-RPC 2.0 over stdio (or HTTP for future versions).

### Protocol Handshake

#### Initialize

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2025-06-18",
    "capabilities": {
      "tools": {}
    },
    "clientInfo": {
      "name": "Claude Code",
      "version": "1.0.0"
    }
  }
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2025-06-18",
    "capabilities": {
      "tools": {}
    },
    "serverInfo": {
      "name": "openwebhands",
      "version": "0.1.0"
    }
  }
}
```

### Tools Management

openwebhands exposes **29 MCP tools**. They group as: navigation
(`browser_navigate`, `browser_back`, `browser_forward`, `browser_reload`,
`browser_tabs`); reading (`browser_map`, `browser_snapshot`, `browser_read`,
`browser_find`); acting (`browser_click`, `browser_fill`, `browser_select`,
`browser_check`, `browser_upload`, `browser_submit`); waiting and verifying
(`browser_wait`, `browser_assert`, `browser_eval`, `browser_extract`); session and
auth (`browser_storage_save`, `browser_storage_load`, `browser_totp`); media
(`browser_screenshot`, `browser_pdf`); observation (`browser_console`,
`browser_network`, `browser_dialogs`); and control (`browser_emulate`,
`browser_block`).

#### List Tools

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/list",
  "params": {}
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "tools": [
      {
        "name": "browser_map",
        "description": "Return the current page's interactive elements as a numbered list. Call this first to see what you can interact with.",
        "inputSchema": {
          "type": "object",
          "properties": {},
          "required": []
        }
      },
      {
        "name": "browser_fill",
        "description": "Fill element [handle] with a value. Use the handle from browser_map.",
        "inputSchema": {
          "type": "object",
          "properties": {
            "handle": {
              "type": "string",
              "description": "element handle from browser_map, e.g. '3'"
            },
            "value": {
              "type": "string",
              "description": "text to fill into the element"
            }
          },
          "required": ["handle", "value"]
        }
      },
      {
        "name": "browser_click",
        "description": "Click element [handle]. Returns a delta showing what changed.",
        "inputSchema": {
          "type": "object",
          "properties": {
            "handle": {
              "type": "string",
              "description": "element handle from browser_map"
            }
          },
          "required": ["handle"]
        }
      },
      {
        "name": "browser_navigate",
        "description": "Navigate to a URL. Returns the new page URL and title.",
        "inputSchema": {
          "type": "object",
          "properties": {
            "url": {
              "type": "string",
              "description": "URL to navigate to"
            }
          },
          "required": ["url"]
        }
      }
    ]
  }
}
```

#### Call Tool

**Request (browser_map):**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "browser_map"
  }
}
```

**Response (browser_map):**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[1] button 'Sign In'\n[2] link 'Home'\n[3] textbox 'Username'\n[4] textbox 'Password'\n[5] button 'Submit'"
      }
    ]
  }
}
```

**Request (browser_fill):**
```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "browser_fill",
    "arguments": {
      "handle": "3",
      "value": "john_doe"
    }
  }
}
```

**Response (browser_fill):**
```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"result\":\"ok\",\"delta\":\"+[3] textbox 'john_doe'\\n\"}"
      }
    ]
  }
}
```

**Request (browser_click):**
```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "browser_click",
    "arguments": {
      "handle": "1"
    }
  }
}
```

**Response (browser_click):**
```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"result\":\"ok\",\"delta\":\"\\n\"}"
      }
    ]
  }
}
```

**Request (browser_navigate):**
```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "method": "tools/call",
  "params": {
    "name": "browser_navigate",
    "arguments": {
      "url": "https://example.com/login"
    }
  }
}
```

**Response (browser_navigate):**
```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"url\":\"https://example.com/login\",\"title\":\"Login Page\"}"
      }
    ]
  }
}
```

### Notifications

openwebhands may send notifications to the client for events like:

```json
{
  "jsonrpc": "2.0",
  "method": "notifications/notify",
  "params": {
    "notification": {
      "method": "onToolExecution",
      "params": {
        "tool": "browser_map",
        "duration": 150,
        "status": "success"
      }
    }
  }
}
```

---

## Go Contracts API

The `contracts` package defines the core interfaces for openwebhands. All plugins implement these interfaces.

### Browser Contract

```go
package contracts

import "context"

// Browser interface for managing browser instances
type Browser interface {
    // Launch starts a new browser instance with the given configuration
    // Returns error if the browser cannot be launched
    Launch(ctx context.Context, cfg LaunchConfig) error
    
    // Close shuts down the browser and all its tabs
    // Returns error if the browser cannot be closed cleanly
    Close(ctx context.Context) error
    
    // NewTab creates a new browser tab
    // Returns the new Tab instance and error if tab creation fails
    NewTab(ctx context.Context) (Tab, error)
    
    // Tabs returns all currently open tabs
    // Returns slice of Tab instances and error if listing fails
    Tabs(ctx context.Context) ([]Tab, error)
    
    // SendCDP sends a Chrome DevTools Protocol command to the specified tab
    // method: CDP method name (e.g., "Runtime.evaluate")
    // params: CDP parameters as any type
    // Returns the CDP response and error if the command fails
    SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)
}

// Tab interface for managing browser tabs
type Tab interface {
    // ID returns the unique identifier for this tab
    ID() string
    
    // Navigate navigates to the specified URL
    // Returns error if navigation fails
    Navigate(ctx context.Context, url string) error
    
    // URL returns the current page URL
    // Returns the URL and error if retrieval fails
    URL(ctx context.Context) (string, error)
    
    // Close closes this tab
    // Returns error if the tab cannot be closed
    Close(ctx context.Context) error
}

// LaunchConfig contains configuration options for launching the browser
type LaunchConfig struct {
    Headless    bool   // Run browser in headless mode (no GUI)
    UserDataDir string // Directory for Chrome user data
    ExecPath    string // Path to Chrome/Chromium executable
}
```

### Mapper Contract

```go
package contracts

import "context"

// PageMapper interface for extracting page structure
type PageMapper interface {
    // Map extracts interactive elements from the current page
    // Returns PageState containing the page structure and error if extraction fails
    Map(ctx context.Context, tab Tab) (PageState, error)
    
    // Diff computes the difference between two page states
    // Returns PageDelta containing added, removed, and changed elements
    Diff(before, after PageState) PageDelta
}

// PageState represents the state of a page at a point in time
type PageState struct {
    URL      string    // Current page URL
    Title    string    // Page title
    Elements []Element // List of interactive elements
    Tokens   int       // Estimated token count for this state
}

// Element represents an interactive element on the page
type Element struct {
    Handle string            // Unique handle for this element (e.g., "1", "2", "3")
    Role   string            // Role of the element (e.g., "button", "textbox")
    Name   string            // Human-readable name or label
    Value  string            // Current value (for inputs)
    Attrs  map[string]string // Additional attributes (id, class, etc.)
}

// PageDelta represents the difference between two page states
type PageDelta struct {
    Added   []Element // Elements that were added
    Removed []Element // Elements that were removed
    Changed []Element // Elements that were changed
}
```

### Action Contract

```go
package contracts

import "context"

// ActionDispatcher interface for executing actions on page elements
type ActionDispatcher interface {
    // Fill fills the specified element with the given value
    // Returns ActionResult and error if the action fails
    Fill(ctx context.Context, tab Tab, handle string, value string) (ActionResult, error)
    
    // Click clicks the specified element
    // Returns ActionResult and error if the action fails
    Click(ctx context.Context, tab Tab, handle string) (ActionResult, error)
    
    // Navigate navigates to the specified URL
    // Returns ActionResult and error if the action fails
    Navigate(ctx context.Context, tab Tab, url string) (ActionResult, error)
}

// ActionResult represents the result of an action
type ActionResult struct {
    OK      bool        // Whether the action succeeded
    Message string      // Human-readable message
    Delta   *PageDelta  // Page delta after the action (if applicable)
}
```

### Observer Contract

```go
package contracts

import "time"

// EventBus interface for publishing and subscribing to events
type EventBus interface {
    // Publish publishes an event to the specified topic
    Publish(topic string, event Event)
    
    // Subscribe subscribes to events on the specified topic
    // The handler function is called for each event
    Subscribe(topic string, handler func(Event))
}

// Event represents an event in the system
type Event struct {
    Topic     string         // Event topic (e.g., "action.after", "navigate.after")
    Timestamp time.Time      // When the event occurred
    Source    string         // Source of the event (e.g., "browser", "mapper")
    Payload   map[string]any // Event data
}
```

### No Agent Contract (by design)

There is deliberately no `Agent` type in `contracts`. openwebhands is a browser
**for** agents, not an agent: it owns the *how* (state, waits, refs, sessions,
observation) and never the *what* or the *why*. The extension point for anyone
building an agent on top is the Tool API — `Browser`, `Tab`, `PageMapper`,
`ActionDispatcher`, `Observer`. A test enforces this (Constitution, Article XIII).

### Observer Contract

```go
package contracts

// Observer exposes what the page did — console output, network activity and
// dialogs — so an agent never has to notice them itself.
type Observer interface {
    Console() []ConsoleMessage
    Network() []NetworkEvent
    Dialogs() []Dialog
    ClearEvents()
}
```

### Emulation and PDF Contracts

```go
package contracts

// Emulation overrides how the page presents itself.
type Emulation struct {
    Width, Height       int
    DeviceScale         float64
    Mobile              bool
    UserAgent           string
    Timezone            string
    Locale              string
    Latitude, Longitude float64
    Offline             bool
    ColorScheme         string // "light" or "dark"
}

// PDFOptions controls PDF export.
type PDFOptions struct {
    Landscape       bool
    PrintBackground bool
}
```

### LLM Contract

```go
package contracts

import "context"

// LLM interface for large language model interactions
type LLM interface {
    // Complete generates a completion from the model
    // Returns the completion text and error if generation fails
    Complete(ctx context.Context, messages []Message) (string, error)
}

// Message represents a message in a conversation
type Message struct {
    Role    string // Message role (e.g., "system", "user", "assistant")
    Content string // Message content
}
```

### Manifest Contract

```go
package contracts

// Manifest represents a plugin manifest
type Manifest struct {
    Name     string   `yaml:"name"`      // Plugin name
    Version  string   `yaml:"version"`  // Plugin version
    Language string   `yaml:"language"` // Implementation language
    Entry    string   `yaml:"entry"`    // Entry point (e.g., path to binary)
    Provides []string `yaml:"provides"` // Capabilities provided
    Requires []string `yaml:"requires"` // Capabilities required
    Config   map[string]any `yaml:"config"` // Plugin configuration
}
```

---

## Go Kernel API

The `kernel` package provides the plugin infrastructure for openwebhands.

### Plugin Interface

```go
package kernel

import (
    "context"
    "openwebhands/contracts"
)

// Plugin interface that all plugins must implement
type Plugin interface {
    // Name returns the plugin name
    Name() string
    
    // Manifest returns the plugin manifest
    Manifest() contracts.Manifest
    
    // Init initializes the plugin with dependencies
    // Called once during plugin loading
    Init(ctx context.Context, deps Dependencies) error
    
    // Start starts the plugin
    // Called after all plugins are initialized
    Start(ctx context.Context) error
    
    // Stop stops the plugin
    // Called during shutdown
    Stop(ctx context.Context) error
}

// Dependencies contains the dependencies available to plugins
type Dependencies struct {
    Browser    contracts.Browser        // Browser instance
    Mapper     contracts.PageMapper     // Page mapper instance
    Dispatcher contracts.ActionDispatcher // Action dispatcher
    LLM        contracts.LLM            // LLM instance (optional)
    Bus        contracts.EventBus       // Event bus
    Tab        contracts.Tab            // Current tab
}
```

### Event Bus

```go
package kernel

import (
    "sync"
    "openwebhands/contracts"
)

// Bus implements contracts.EventBus
type Bus struct {
    mu       sync.RWMutex
    handlers map[string][]func(contracts.Event)
}

// NewBus creates a new event bus
func NewBus() *Bus {
    return &Bus{handlers: make(map[string][]func(contracts.Event))}
}

// Publish publishes an event to all subscribers of the topic
func (b *Bus) Publish(topic string, event contracts.Event) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    for _, h := range b.handlers[topic] {
        go h(event) // Call handlers concurrently
    }
}

// Subscribe subscribes to events on a topic
func (b *Bus) Subscribe(topic string, handler func(contracts.Event)) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.handlers[topic] = append(b.handlers[topic], handler)
}
```

---

## Python SDK API

The Python SDK provides a convenient interface for using openwebhands from Python applications.

### BrowserClient

```python
from openwebhands import BrowserClient

class BrowserClient:
    """
    A subprocess wrapper for openwebhands that communicates via MCP over stdio.
    
    In production, use LangChain's MCP client instead:
    
        from langchain_community.tools.mcp import MCPSearch
        # or use the MCP client directly
    """
    
    def __init__(self, binary_path: str = "./openwebhands")
        """
        Initialize the browser client.
        
        Args:
            binary_path: Path to the openwebhands binary
        """
    
    def initialize(self) -> dict
        """
        Send initialize request to the MCP server.
        
        Returns:
            dict: JSON-RPC response from the initialize call
        """
    
    def list_tools(self) -> dict
        """
        List all available MCP tools.
        
        Returns:
            dict: JSON-RPC response containing the list of tools
        """
    
    def call_tool(self, name: str, arguments: dict) -> dict
        """
        Call a tool by name with the given arguments.
        
        Args:
            name: Tool name to call
            arguments: Dictionary of arguments for the tool
            
        Returns:
            dict: JSON-RPC response from the tool call
        """
    
    def browser_map(self) -> str
        """
        Call the browser_map tool and return the page elements.
        
        Returns:
            str: Numbered list of interactive elements on the page
            
        Raises:
            Exception: If the tool call fails
        """
    
    def browser_fill(self, handle: str, value: str) -> str
        """
        Call the browser_fill tool to fill an element with a value.
        
        Args:
            handle: Element handle from browser_map
            value: Value to fill
            
        Returns:
            str: Result of the fill operation
            
        Raises:
            Exception: If the tool call fails
        """
    
    def browser_click(self, handle: str) -> str
        """
        Call the browser_click tool to click an element.
        
        Args:
            handle: Element handle from browser_map
            
        Returns:
            str: Result of the click operation
            
        Raises:
            Exception: If the tool call fails
        """
    
    def browser_navigate(self, url: str) -> str
        """
        Call the browser_navigate tool to navigate to a URL.
        
        Args:
            url: URL to navigate to
            
        Returns:
            str: Result containing the new URL and page title
            
        Raises:
            Exception: If the tool call fails
        """
    
    def close(self)
        """
        Close the browser client and terminate the subprocess.
        """
```

### Usage Examples

#### Basic Usage

```python
from openwebhands import BrowserClient

# Create a client
client = BrowserClient("./openwebhands")

try:
    # Initialize MCP
    client.initialize()
    
    # Navigate to a URL
    client.browser_navigate("https://example.com")
    
    # Get page elements
    elements = client.browser_map()
    print(elements)
    
finally:
    client.close()
```

#### Form Filling

```python
from openwebhands import BrowserClient

def fill_form():
    client = BrowserClient("./openwebhands")
    
    try:
        # Navigate to login page
        client.browser_navigate("https://example.com/login")
        
        # Get elements
        elements = client.browser_map()
        print("Form elements:")
        print(elements)
        
        # Fill username and password (handles depend on page)
        client.browser_fill("1", "my_username")
        client.browser_fill("2", "my_password")
        
        # Submit form
        client.browser_click("3")
        
        # Verify navigation
        result = client.browser_navigate("https://example.com/dashboard")
        print(f"Navigated to: {result}")
        
    finally:
        client.close()

fill_form()
```

#### Error Handling

```python
from openwebhands import BrowserClient
import sys

def robust_interaction():
    client = BrowserClient("./openwebhands")
    
    try:
        client.initialize()
        
        try:
            client.browser_navigate("https://example.com")
        except Exception as e:
            print(f"Navigation failed: {e}")
            sys.exit(1)
        
        try:
            elements = client.browser_map()
        except Exception as e:
            print(f"Map failed: {e}")
            sys.exit(1)
        
        print("Success!")
        
    finally:
        client.close()
```

---

## CLI Reference

### Synopsis

```
openwebhands [OPTIONS]
```

### Options

| Option | Description | Default | Required |
|--------|-------------|---------|----------|
| `--config` | Path to configuration file | `` | No |
| `--headless` | Run browser in headless mode | `true` | No |
| `--port` | Port to listen on | `8080` | No |
| `--host` | Host to listen on | `localhost` | No |
| `--max-instances` | Maximum browser instances | `10` | No |
| `--chrome-bin` | Path to Chrome/Chromium binary | Auto-detected | No |
| `--user-data-dir` | Chrome user data directory | `/tmp/chrome-user-data` | No |
| `--pinchtab-url` | PinchTab server URL | `http://localhost:8080` | No |
| `--debug` | Enable debug logging | `false` | No |
| `--log-level` | Logging level | `info` | No |
| `--metrics-port` | Prometheus metrics port | `9090` | No |
| `--otel-endpoint` | OpenTelemetry endpoint | `` | No |
| `--daemon` | Run as daemon | `false` | No |
| `--health-check` | Run health check and exit | `false` | No |
| `--version` | Print version and exit | `false` | No |
| `--help` | Print help and exit | `false` | No |

### Examples

```bash
# Basic usage
./openwebhands

# With custom configuration
./openwebhands --config config.yaml

# With headless mode disabled (for debugging)
./openwebhands --headless=false

# With custom Chrome binary
./openwebhands --chrome-bin /usr/bin/google-chrome-stable

# With custom port
./openwebhands --port 8081

# With debug logging
./openwebhands --debug --log-level debug

# Health check
./openwebhands --health-check

# Version
./openwebhands --version

# Help
./openwebhands --help
```

### Configuration File

See [Configuration API](#configuration-api) for configuration file format.

---

## Configuration API

openwebhands supports configuration via YAML file or environment variables.

### Configuration Structure

```yaml
# config.yaml
server:
  host: 0.0.0.0
  port: 8080
  max_connections: 100
  idle_timeout: 300s

browser:
  headless: true
  bin_path: /usr/bin/google-chrome-stable
  user_data_dir: /tmp/chrome-user-data
  args:
    - --no-sandbox
    - --disable-gpu
    - --disable-dev-shm-usage

mapper:
  pinchtab_url: http://localhost:8080
  filter_interactive: true
  format: compact
  max_elements: 100
  token_budget: 500

plugins:
  browser: browser-lightpanda
  mapper: mapper-zerodom
  protocol: protocol-mcp
  actions:
    fill: action-fill
    click: action-click
    navigate: action-navigate
    wait: action-wait
  observers:
    network: observer-network

logging:
  level: info
  format: json
  output: stdout
  file: /var/log/openwebhands/app.log

metrics:
  enabled: true
  port: 9090
  path: /metrics
  prometheus:
    enabled: true
    namespace: openwebhands

observability:
  tracing:
    enabled: true
    exporter: otlp
    endpoint: localhost:4317
    sample_rate: 1.0
  logging:
    enabled: true
    level: info
```

### Environment Variables

All configuration options can also be set via environment variables:

| Configuration | Environment Variable | Default |
|---------------|---------------------|---------|
| server.host | OPENWEBHANDS_HOST | `localhost` |
| server.port | OPENWEBHANDS_PORT | `8080` |
| browser.headless | OPENWEBHANDS_HEADLESS | `true` |
| browser.bin_path | GOOGLE_CHROME_BIN | Auto-detected |
| browser.user_data_dir | CHROME_USER_DATA_DIR | `/tmp/chrome-user-data` |
| mapper.pinchtab_url | PINCHTAB_URL | `http://localhost:8080` |
| mapper.format | OPENWEBHANDS_FORMAT | `compact` |
| logging.level | LOG_LEVEL | `info` |
| logging.format | LOG_FORMAT | `json` |
| metrics.enabled | METRICS_ENABLED | `true` |
| metrics.port | METRICS_PORT | `9090` |
| observability.tracing.enabled | OTEL_ENABLED | `false` |
| observability.tracing.endpoint | OTEL_EXPORTER_OTLP_ENDPOINT | `` |

### Precedence

Configuration is loaded in the following order (later values override earlier ones):

1. Default values
2. Configuration file (`config.yaml`)
3. Environment variables
4. Command-line arguments

---

## Examples

### Go Example

```go
package main

import (
    "context"
    "fmt"
    "openwebhands/contracts"
    "openwebhands/kernel"
    "openwebhands/plugins/browser-lightpanda"
    "openwebhands/plugins/mapper-zerodom"
    "openwebhands/plugins/action-fill"
    "openwebhands/plugins/action-click"
    "openwebhands/plugins/protocol-mcp"
)

func main() {
    ctx := context.Background()
    bus := kernel.NewBus()

    // Initialize browser
    browser := &rod.LightpandaBrowser{}
    if err := browser.Launch(ctx, contracts.LaunchConfig{Headless: true}); err != nil {
        panic(err)
    }
    defer browser.Close(ctx)

    // Create tab
    tab, err := browser.NewTab(ctx)
    if err != nil {
        panic(err)
    }

    // Initialize mapper
    mapper := zerodom.NewZeroDOMMapper()

    // Initialize action plugins
    fillAction := &fill.FillAction{}
    clickAction := &click.ClickAction{}

    // Initialize MCP protocol
    mcpProtocol := &mcp.MCPProtocol{}
    if err := mcpProtocol.Init(ctx, kernel.Dependencies{
        Browser:    browser,
        Mapper:     mapper,
        Dispatcher: nil, // Would need a dispatcher
        Tab:        tab,
        Bus:        bus,
    }); err != nil {
        panic(err)
    }

    // Start MCP server
    if err := mcpProtocol.Start(ctx); err != nil {
        panic(err)
    }
}
```

### Python Example with LangChain

```python
from langchain.agents import create_agent
from langchain.tools import tool
from openwebhands import BrowserClient

class OpenWebHandsTools:
    def __init__(self, client: BrowserClient):
        self.client = client
    
    @tool
    def browser_map(self) -> str:
        """Return the current page's interactive elements as a numbered list."""
        return self.client.browser_map()
    
    @tool
    def browser_fill(self, handle: str, value: str) -> str:
        """Fill element [handle] with value."""
        return self.client.browser_fill(handle, value)
    
    @tool
    def browser_click(self, handle: str) -> str:
        """Click element [handle]."""
        return self.client.browser_click(handle)
    
    @tool
    def browser_navigate(self, url: str) -> str:
        """Navigate to URL."""
        return self.client.browser_navigate(url)

# Create client
client = BrowserClient("./openwebhands")
tools = OpenWebHandsTools(client)

# Create agent
agent = create_agent(
    model="gpt-4",
    tools=[tools.browser_map, tools.browser_fill, tools.browser_click, tools.browser_navigate],
)

# Run task
result = agent.run("Go to example.com and tell me what you see")
print(result)

# Close client
client.close()
```

---

## Error Codes

| Error Code | HTTP Status | Description | Resolution |
|------------|-------------|-------------|------------|
| `ERR_INVALID_REQUEST` | 400 | Invalid JSON-RPC request | Check request format |
| `ERR_METHOD_NOT_FOUND` | 404 | Method not found | Check method name |
| `ERR_INVALID_PARAMS` | 400 | Invalid parameters | Check parameter types |
| `ERR_BROWSER_NOT_RUNNING` | 503 | Browser not running | Start browser first |
| `ERR_TAB_NOT_FOUND` | 404 | Tab not found | Create tab first |
| `ERR_ELEMENT_NOT_FOUND` | 404 | Element not found | Check element handle |
| `ERR_TIMEOUT` | 504 | Operation timed out | Increase timeout |
| `ERR_OUT_OF_MEMORY` | 507 | Out of memory | Reduce load |
| `ERR_TOO_MANY_REQUESTS` | 429 | Rate limit exceeded | Wait and retry |
| `ERR_INTERNAL` | 500 | Internal server error | Check logs |

---

## Versioning

openwebhands follows semantic versioning (SemVer 2.0.0):

- **MAJOR** version: Breaking changes to the API
- **MINOR** version: Backwards-compatible new features
- **PATCH** version: Backwards-compatible bug fixes

---

## Changelog

### v0.1.0 (2026-10-13)

**Initial Release**

- Added MCP protocol support (mark3labs/mcp-go; later migrated to the official modelcontextprotocol/go-sdk)
- Added browser automation (go-rod)
- Added ZeroDOM mapper
- Added action plugins (fill, click, navigate, wait)
- Added Python SDK
- Added comprehensive documentation

---

## Contributing

See [DEVELOPMENT.md](./DEVELOPMENT.md) for contribution guidelines.

---

## License

openwebhands is licensed under the Apache License 2.0. See [LICENSE](../LICENSE) for details.
