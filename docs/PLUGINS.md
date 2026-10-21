# Plugin Development Guide

## Overview

This guide provides comprehensive information on developing plugins for openwebhands. Plugins are the building blocks that extend openwebhands's functionality.

---

## Table of Contents
1. [Plugin Architecture](#plugin-architecture)
2. [Plugin Types](#plugin-types)
3. [Creating a Plugin](#creating-a-plugin)
4. [Browser Plugins](#browser-plugins)
5. [Mapper Plugins](#mapper-plugins)
6. [Action Plugins](#action-plugins)
7. [Protocol Plugins](#protocol-plugins)
8. [Observer Plugins](#observer-plugins)
9. [Plugin Configuration](#plugin-configuration)
10. [Plugin Lifecycle](#plugin-lifecycle)
11. [Best Practices](#best-practices)
12. [Examples](#examples)

---

## Plugin Architecture

openwebhands uses a **plugin-based architecture** where each component is a separate plugin. This design provides:

- **Modularity**: Plugins can be developed, tested, and deployed independently
- **Extensibility**: Easy to add new functionality without modifying core code
- **Flexibility**: Plugins can be swapped out for different implementations
- **Isolation**: Plugins run independently with well-defined interfaces

### Plugin Types Overview

| Plugin Type | Purpose | Interface | Example |
|-------------|---------|-----------|---------|
| Browser | Browser automation | `contracts.Browser` | `browser-lightpanda` |
| Mapper | DOM/page mapping | `contracts.PageMapper` | `mapper-zerodom` |
| Action | Page actions (fill, click, navigate) | `contracts.ActionDispatcher` | `action-fill`, `action-click` |
| Protocol | Communication protocols | `kernel.Plugin` | `protocol-mcp`, `protocol-stdio` |
| Observer | Event observation | `kernel.Plugin` | `observer-network` |

---

## Plugin Types

### 1. Browser Plugins

**Purpose**: Manage browser instances and tabs

**Interface**: `contracts.Browser`

**Responsibilities**:
- Launch and close browser instances
- Create and manage browser tabs
- Send Chrome DevTools Protocol commands
- Handle browser configuration

**Example**: `plugins/browser-lightpanda/`

### 2. Mapper Plugins

**Purpose**: Extract and structure page information

**Interface**: `contracts.PageMapper`

**Responsibilities**:
- Extract interactive elements from pages
- Filter elements based on criteria
- Format element information
- Compute differences between page states

**Example**: `plugins/mapper-zerodom/`

### 3. Action Plugins

**Purpose**: Execute actions on page elements

**Interface**: `contracts.ActionDispatcher` (partial implementation)

**Responsibilities**:
- Fill form elements
- Click elements
- Navigate to URLs
- Wait for conditions

**Examples**: `plugins/action-fill/`, `plugins/action-click/`, `plugins/action-navigate/`, `plugins/action-wait/`

### 4. Protocol Plugins

**Purpose**: Handle communication protocols

**Interface**: `kernel.Plugin`

**Responsibilities**:
- Handle protocol initialization
- Manage tool registration
- Process incoming requests
- Format responses

**Examples**: `plugins/protocol-mcp/`, `plugins/protocol-stdio/`

### 5. Observer Plugins

**Purpose**: Observe and react to events

**Interface**: `kernel.Plugin`

**Responsibilities**:
- Subscribe to events
- Process event data
- Publish new events
- Maintain observer state

**Example**: `plugins/observer-network/`

---

## Creating a Plugin

### Step-by-Step Guide

#### 1. Choose a Plugin Type

Decide what functionality your plugin will provide:
- Browser automation? → Browser plugin
- DOM extraction? → Mapper plugin
- Page actions? → Action plugin
- Communication? → Protocol plugin
- Monitoring? → Observer plugin

#### 2. Set Up the Plugin Directory

```bash
# Create plugin directory
mkdir -p plugins/your-plugin-name
cd plugins/your-plugin-name

# Create main plugin file
touch plugin.go

# Initialize Go module (optional, can use workspace)
go mod init openwebhands/plugins/your-plugin-name
```

#### 3. Implement the Plugin Interface

All plugins must implement the `kernel.Plugin` interface:

```go
package main

import (
    "context"
    "openwebhands/contracts"
    "openwebhands/kernel"
)

// YourPlugin implements kernel.Plugin
type YourPlugin struct {
    // Plugin state
    config   Config
    browser  contracts.Browser
    mapper   contracts.PageMapper
    bus      contracts.EventBus
    // ... other dependencies
}

// Config represents plugin configuration
type Config struct {
    // Your configuration fields
    Setting1 string
    Setting2 int
}

// Name returns the plugin name
func (p *YourPlugin) Name() string {
    return "your-plugin-name"
}

// Manifest returns the plugin manifest
func (p *YourPlugin) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Name:     "your-plugin-name",
        Version:  "0.1.0",
        Language: "go",
        Entry:    "./plugins/your-plugin-name",
        Provides: []string{"capability1", "capability2"},
        Requires: []string{"contracts.Browser", "contracts.PageMapper"},
        Config: map[string]any{
            "setting1": "default",
            "setting2": 42,
        },
    }
}

// Init initializes the plugin
func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Store dependencies
    p.browser = deps.Browser
    p.mapper = deps.Mapper
    p.bus = deps.Bus
    
    // Load configuration
    p.config = Config{
        Setting1: "value",
        Setting2: 100,
    }
    
    // Initialize plugin state
    return nil
}

// Start starts the plugin
func (p *YourPlugin) Start(ctx context.Context) error {
    // Subscribe to events
    p.bus.Subscribe("action.after", p.onActionAfter)
    
    // Start background tasks
    go p.backgroundTask(ctx)
    
    return nil
}

// Stop stops the plugin
func (p *YourPlugin) Stop(ctx context.Context) error {
    // Clean up resources
    return nil
}

// onActionAfter is called when an action completes
func (p *YourPlugin) onActionAfter(e contracts.Event) {
    // Handle the event
}

// backgroundTask runs in the background
func (p *YourPlugin) backgroundTask(ctx context.Context) {
    // Background processing
}
```

#### 4. Add Plugin to Workspace

Edit `go.work`:

```bash
# Add your plugin to the workspace
go work use ./plugins/your-plugin-name

# Sync dependencies
go work sync
```

#### 5. Register Plugin in CLI

Edit `apps/cli/main.go`:

```go
import (
    // ... other imports
    yourplugin "openwebhands/plugins/your-plugin-name"
)

func main() {
    ctx := context.Background()
    bus := kernel.NewBus()
    
    // ... existing plugin initialization
    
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
    
    // Add to cleanup
    // ... existing cleanup code
    defer yourPlugin.Stop(ctx)
    
    // ... rest of the code
}
```

#### 6. Build and Test

```bash
# Build your plugin
go build ./plugins/your-plugin-name

# Build the entire project
go build -o openwebhands ./apps/cli

# Test your plugin
./openwebhands
```

---

## Browser Plugins

### Purpose

Browser plugins handle browser automation. They launch, control, and manage browser instances.

### Interface

```go
type Browser interface {
    Launch(ctx context.Context, cfg LaunchConfig) error
    Close(ctx context.Context) error
    NewTab(ctx context.Context) (Tab, error)
    Tabs(ctx context.Context) ([]Tab, error)
    SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)
}

type Tab interface {
    ID() string
    Navigate(ctx context.Context, url string) error
    URL(ctx context.Context) (string, error)
    Close(ctx context.Context) error
}

type LaunchConfig struct {
    Headless    bool
    UserDataDir string
    ExecPath    string
}
```

### Example: browser-lightpanda

The `browser-lightpanda` plugin uses [go-rod](https://github.com/go-rod/rod) for browser automation:

```go
package main

import (
    "context"
    "github.com/go-rod/rod"
    "openwebhands/contracts"
)

type LightpandaBrowser struct {
    browser *rod.Browser
    pages   map[string]*LightpandaTab
}

type LightpandaTab struct {
    page *rod.Page
    id   string
}

func (b *LightpandaBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
    // Configure browser
    opts := []rod.BrowserOption{
        rod.BrowserTimeout(time.Minute),
    }
    
    if cfg.Headless {
        opts = append(opts, rod.BrowserHeadless)
    }
    
    if cfg.UserDataDir != "" {
        opts = append(opts, rod.BrowserUserDataDir(cfg.UserDataDir))
    }
    
    // Launch browser
    browser := rod.New().MustConnect()
    b.browser = browser
    b.pages = make(map[string]*LightpandaTab)
    
    return nil
}

func (b *LightpandaBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
    page := b.browser.MustPage("about:blank")
    id := fmt.Sprintf("tab-%d", len(b.pages)+1)
    
    tab := &LightpandaTab{
        page: page,
        id:   id,
    }
    
    b.pages[id] = tab
    return tab, nil
}

func (t *LightpandaTab) Navigate(ctx context.Context, url string) error {
    return t.page.MustNavigate(url).MustWaitStable()
}

func (t *LightpandaTab) URL(ctx context.Context) (string, error) {
    return t.page.MustInfo().URL, nil
}

// ... other methods
```

### Alternative Browser Implementations

You could create browser plugins for:
- **Playwright** (via Go bindings)
- **Puppeteer** (via Node.js bindings)
- **Selenium** (via WebDriver)
- **Custom browser engine**

---

## Mapper Plugins

### Purpose

Mapper plugins extract and structure information from web pages. They identify interactive elements and format them for AI consumption.

### Interface

```go
type PageMapper interface {
    Map(ctx context.Context, tab Tab) (PageState, error)
    Diff(before, after PageState) PageDelta
}

type PageState struct {
    URL      string
    Title    string
    Elements []Element
    Tokens   int
}

type Element struct {
    Handle string
    Role   string
    Name   string
    Value  string
    Attrs  map[string]string
}

type PageDelta struct {
    Added   []Element
    Removed []Element
    Changed []Element
}
```

### Example: mapper-zerodom

The `mapper-zerodom` plugin uses Chrome DevTools Protocol to extract the accessibility tree:

```go
package main

import (
    "context"
    "github.com/go-rod/rod"
    "github.com/go-rod/rod/lib/proto"
    "openwebhands/contracts"
)

type ZeroDOMMapper struct {
    handleMap map[string]int64
}

var interactiveRoles = map[string]bool{
    "button": true, "link": true, "textbox": true, "checkbox": true,
    "radio": true, "combobox": true, "menuitem": true, "tab": true,
    "switch": true, "slider": true, "searchbox": true,
}

func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
    // Get the actual tab
    rodTab := tab.(*LightpandaTab)
    
    // Get accessibility tree
    nodes, err := rodTab.page.GetAXTree()
    if err != nil {
        return contracts.PageState{}, err
    }
    
    // Filter interactive elements
    elements := []contracts.Element{}
    handle := 0
    
    for _, node := range nodes {
        if node.Ignored {
            continue
        }
        
        role := string(node.Role)
        if !interactiveRoles[role] {
            continue
        }
        
        name := getElementName(node)
        if name == "" {
            continue
        }
        
        handle++
        handleStr := fmt.Sprintf("%d", handle)
        m.handleMap[handleStr] = node.BackendDOMNodeID
        
        elements = append(elements, contracts.Element{
            Handle: handleStr,
            Role:   role,
            Name:   name,
        })
    }
    
    // Calculate token count
    var sb strings.Builder
    for _, e := range elements {
        sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
    }
    
    return contracts.PageState{
        URL:      rodTab.page.MustInfo().URL,
        Title:   rodTab.page.MustInfo().Title,
        Elements: elements,
        Tokens:   len(sb.String()) / 4, // Approximate token count
    }, nil
}

func (m *ZeroDOMMapper) Diff(before, after contracts.PageState) contracts.PageDelta {
    beforeSet := make(map[string]contracts.Element)
    for _, e := range before.Elements {
        beforeSet[e.Handle] = e
    }
    
    afterSet := make(map[string]contracts.Element)
    for _, e := range after.Elements {
        afterSet[e.Handle] = e
    }
    
    var delta contracts.PageDelta
    
    for h, e := range afterSet {
        if _, ok := beforeSet[h]; !ok {
            delta.Added = append(delta.Added, e)
        }
    }
    
    for h, e := range beforeSet {
        if _, ok := afterSet[h]; !ok {
            delta.Removed = append(delta.Removed, e)
        }
    }
    
    return delta
}

func getElementName(node *proto.Node) string {
    // Extract name from accessibility properties
    for _, prop := range node.Properties {
        if prop.Name == "name" {
            if s, ok := prop.Value.Value.(string); ok {
                return s
            }
        }
    }
    return ""
}
```

### Token Efficiency

**Key to ZeroDOM's efficiency:**

1. **Only interactive elements**: Filter to buttons, links, inputs, etc.
2. **Flat format**: `[1] button 'Sign In'` instead of nested JSON
3. **Compact representation**: ~10 tokens per element
4. **Deterministic handles**: Consistent element identification

**Token comparison:**
- Full DOM dump: ~10,000+ tokens
- Screenshot + OCR: ~2,000 tokens
- ZeroDOM: ~300-500 tokens for most pages

### Alternative Mapper Implementations

You could create mapper plugins for:
- **PinchTab integration** (HTTP API)
- **DOM-based extraction** (parse HTML)
- **Visual mapping** (screenshot + OCR)
- **Custom accessibility tree** parsing

---

## Action Plugins

### Purpose

Action plugins execute interactions with page elements. They translate AI decisions into browser actions.

### Interface

```go
type ActionDispatcher interface {
    Fill(ctx context.Context, tab Tab, handle string, value string) (ActionResult, error)
    Click(ctx context.Context, tab Tab, handle string) (ActionResult, error)
    Navigate(ctx context.Context, tab Tab, url string) (ActionResult, error)
}

type ActionResult struct {
    OK      bool
    Message string
    Delta   *PageDelta
}
```

### Example: action-fill

```go
package main

import (
    "context"
    "github.com/go-rod/rod"
    "openwebhands/contracts"
)

type FillAction struct {
    // Could store state like handle mapping
}

func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
    // Get the actual tab
    rodTab := tab.(*LightpandaTab)
    
    // Find element by handle
    // In production, this would use the handle map from the mapper
    element := rodTab.page.MustElementByXPath(fmt.Sprintf("//*[@data-handle='%s']", handle))
    
    // Focus and fill
    element.MustFocus()
    element.MustInput(value)
    
    return contracts.ActionResult{
        OK:      true,
        Message: "filled",
    }, nil
}
```

### Example: action-click

```go
package main

import (
    "context"
    "github.com/go-rod/rod"
    "openwebhands/contracts"
)

type ClickAction struct{}

func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
    rodTab := tab.(*LightpandaTab)
    
    // Find and click element
    element := rodTab.page.MustElementByXPath(fmt.Sprintf("//*[@data-handle='%s']", handle))
    element.MustClick()
    
    return contracts.ActionResult{
        OK:      true,
        Message: "clicked",
    }, nil
}
```

### Handling Element Identification

**Challenge**: How to reliably identify elements across page changes

**Solutions:**

1. **XPath**: Use XPath expressions (brittle to DOM changes)
2. **CSS Selectors**: Use CSS selectors (better but still brittle)
3. **Accessibility Tree IDs**: Use Chrome's BackendDOMNodeID (stable but session-specific)
4. **Custom Attributes**: Add data-handle attributes to elements (requires JS injection)
5. **PinchTab References**: Use PinchTab's stable references (e0, e1, e2)

---

## Protocol Plugins

### Purpose

Protocol plugins handle communication between openwebhands and AI agents. They implement the Model Context Protocol (MCP) or other protocols.

### Interface

```go
type Plugin interface {
    Name() string
    Manifest() contracts.Manifest
    Init(ctx context.Context, deps Dependencies) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

### Example: protocol-mcp

The `protocol-mcp` plugin uses [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go):

```go
package main

import (
    "context"
    "github.com/mark3labs/mcp-go/mcp"
    "github.com/mark3labs/mcp-go/server"
    "openwebhands/contracts"
    "openwebhands/kernel"
)

type MCPProtocol struct {
    mapper     contracts.PageMapper
    dispatcher contracts.ActionDispatcher
    tab        contracts.Tab
    handlers   *Handlers
}

type Handlers struct {
    mapper     contracts.PageMapper
    dispatcher contracts.ActionDispatcher
    tab        contracts.Tab
}

func (p *MCPProtocol) Init(ctx context.Context, deps kernel.Dependencies) error {
    p.mapper = deps.Mapper
    p.dispatcher = deps.Dispatcher
    p.tab = deps.Tab
    
    p.handlers = &Handlers{
        Mapper:     deps.Mapper,
        Dispatcher: deps.Dispatcher,
        Tab:        deps.Tab,
    }
    
    return nil
}

func (p *MCPProtocol) Start(ctx context.Context) error {
    // Create MCP server
    s := server.NewMCPServer("openwebhands", "0.1.0",
        server.WithToolCapabilities(true),
    )
    
    // Register tools
    mcp.AddTool(server, &mcp.Tool{
        Name:        "browser_map",
        Description: "Return the current page's interactive elements as a numbered list.",
    }, p.handlers.BrowserMap)
    
    mcp.AddTool(server, &mcp.Tool{
        Name:        "browser_fill",
        Description: "Fill element [handle] with a value.",
    }, p.handlers.BrowserFill)
    
    mcp.AddTool(server, &mcp.Tool{
        Name:        "browser_click",
        Description: "Click element [handle].",
    }, p.handlers.BrowserClick)
    
    mcp.AddTool(server, &mcp.Tool{
        Name:        "browser_navigate",
        Description: "Navigate to a URL.",
    }, p.handlers.BrowserNavigate)
    
    // Start server
    return server.ServeStdio(s)
}

func (h *Handlers) BrowserMap(ctx context.Context, req *mcp.CallToolRequest, input MapInput) (*mcp.CallToolResult, MapOutput, error) {
    state, err := h.Mapper.Map(ctx, h.Tab)
    if err != nil {
        return nil, MapOutput{}, err
    }
    
    var sb strings.Builder
    for _, e := range state.Elements {
        sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
    }
    
    return nil, MapOutput{Elements: sb.String()}, nil
}
```

### MCP Tool Registration

**Required fields for each tool:**
- `Name`: Tool name (e.g., "browser_map")
- `Description`: Human-readable description
- `InputSchema`: JSON Schema for input validation
- `Handler`: Function to call when tool is invoked

**Best practices:**
- Use clear, descriptive names
- Write helpful descriptions
- Include examples in descriptions
- Validate all inputs
- Return meaningful errors

---

## Observer Plugins

### Purpose

Observer plugins monitor and react to events in the system. They don't directly affect the main flow but can provide additional functionality.

### Interface

```go
type Plugin interface {
    Name() string
    Manifest() contracts.Manifest
    Init(ctx context.Context, deps Dependencies) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

### Example: observer-network

```go
package main

import (
    "context"
    "openwebhands/contracts"
    "openwebhands/kernel"
)

type NetworkObserver struct {
    bus   contracts.EventBus
    state NetworkState
}

type NetworkState struct {
    Requests     []NetworkRequest
    LastRequest time.Time
}

type NetworkRequest struct {
    URL      string
    Method   string
    Status   int
    Duration time.Duration
}

func (o *NetworkObserver) Init(ctx context.Context, deps kernel.Dependencies) error {
    o.bus = deps.Bus
    o.state = NetworkState{
        Requests: make([]NetworkRequest, 0),
    }
    return nil
}

func (o *NetworkObserver) Start(ctx context.Context) error {
    // Subscribe to navigation events
    o.bus.Subscribe("navigate.after", func(e contracts.Event) {
        if url, ok := e.Payload["url"].(string); ok {
            o.state.Requests = append(o.state.Requests, NetworkRequest{
                URL:    url,
                Method: "GET",
                Status: 200,
            })
        }
    })
    
    // Subscribe to action events
    o.bus.Subscribe("action.after", func(e contracts.Event) {
        if action, ok := e.Payload["action"].(string); ok {
            o.state.LastRequest = time.Now()
            // Record action
        }
    })
    
    return nil
}

func (o *NetworkObserver) Stop(ctx context.Context) error {
    // Clean up
    return nil
}
```

### Use Cases for Observer Plugins

1. **Network monitoring**: Track all network requests
2. **Performance monitoring**: Measure action durations
3. **Error tracking**: Collect and report errors
4. **Usage analytics**: Track tool usage statistics
5. **Audit logging**: Log all actions for security

---

## Plugin Configuration

### Configuration Methods

1. **Environment Variables**
   ```bash
   YOUR_PLUGIN_SETTING=value ./openwebhands
   ```

2. **Configuration File**
   ```yaml
   plugins:
     your-plugin:
       setting1: value1
       setting2: value2
   ```

3. **Manifest Configuration**
   ```go
   func (p *YourPlugin) Manifest() contracts.Manifest {
       return contracts.Manifest{
           Config: map[string]any{
               "default_setting": "default_value",
           },
       }
   }
   ```

4. **Dependencies**
   ```go
   func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
       // Access other plugins through dependencies
       p.browser = deps.Browser
       p.mapper = deps.Mapper
       return nil
   }
   ```

### Configuration Validation

```go
func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Validate configuration
    if p.config.Setting1 == "" {
        return fmt.Errorf("setting1 is required")
    }
    
    if p.config.Setting2 < 0 {
        return fmt.Errorf("setting2 must be non-negative")
    }
    
    return nil
}
```

---

## Plugin Lifecycle

### Lifecycle Methods

| Method | When Called | Purpose |
|--------|-------------|---------|
| `Name()` | During registration | Return plugin name |
| `Manifest()` | During registration | Return plugin metadata |
| `Init()` | During startup | Initialize plugin with dependencies |
| `Start()` | After all Init() calls | Start plugin operations |
| `Stop()` | During shutdown | Clean up resources |

### Lifecycle Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    PLUGIN LIFECYCLE                             │
├─────────────────────────────────────────────────────────────┤
│                                                                  │
│  Registration                          Startup                │
│       │                                │                     │
│       ▼                                ▼                     │
│  ┌─────────┐              ┌─────────────┐                │
│  │ Name()  │              │ Init()      │                │
│  └────┬────┘              │             │                │
│       │                 │ Dependencies│                │
│       ▼                 │ injected    │                │
│  ┌─────────┐              └──────┬──────┘                │
│  │Manifest()                │                     │
│  └────┬────┘                 │                     │
│       │                    │                     │
│       ▼                    ▼                     │
│  ┌─────────────┐     ┌─────────────┐                │
│  │ Registered   │────►│ Start()     │                │
│  └─────────────┘     │             │                │
│                       │ Running     │                │
│                       └──────┬──────┘                │
│                              │                      │
│                              ▼                      │
│                       ┌─────────────┐                │
│                       │ Processing  │                │
│                       │ requests    │                │
│                       └─────────────┘                │
│                              │                      │
│         Shutdown              │                      │
│              │               │                      │
│              ▼               ▼                      │
│  ┌─────────────────────────────────────────────┐ │
│  │ Stop()                                        │ │
│  │  - Clean up resources                         │ │
│  │  - Unsubscribe from events                    │ │
│  │  - Close connections                          │ │
│  └─────────────────────────────────────────────┘ │
│                                                                  │
└─────────────────────────────────────────────────────────────┘
```

### Error Handling

```go
func (p *YourPlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Validate dependencies
    if deps.Browser == nil {
        return fmt.Errorf("browser dependency is required")
    }
    
    // Initialize
    if err := p.initializeSomething(); err != nil {
        return fmt.Errorf("failed to initialize: %w", err)
    }
    
    return nil
}

func (p *YourPlugin) Start(ctx context.Context) error {
    // Start background tasks
    go func() {
        if err := p.backgroundTask(ctx); err != nil {
            // Log error but don't return (already started)
            log.Printf("Background task failed: %v", err)
        }
    }()
    
    return nil
}

func (p *YourPlugin) Stop(ctx context.Context) error {
    // Clean up
    if err := p.cleanup(); err != nil {
        // Log error but continue cleanup
        log.Printf("Cleanup error: %v", err)
    }
    
    return nil
}
```

---

## Best Practices

### 1. Follow the Interface

- **Always implement all required interface methods**
- **Return meaningful errors** (not just `nil` or generic errors)
- **Document your methods** with comments
- **Use context for cancellation** and timeouts

### 2. Error Handling

- **Validate inputs** in Init() and method calls
- **Wrap errors** with context using `fmt.Errorf`
- **Log errors** appropriately
- **Don't panic** (let errors propagate up)

### 3. Resource Management

- **Clean up in Stop()** (close connections, files, etc.)
- **Use context for cancellation**
- **Handle graceful shutdown**
- **Avoid memory leaks** (unsubscribe from events)

### 4. Concurrency

- **Use goroutines** for long-running operations
- **Synchronize access** to shared state with mutexes
- **Avoid race conditions**
- **Use WaitGroups** for coordinating goroutines

### 5. Logging

- **Use structured logging** (JSON format)
- **Include context** (request IDs, correlation IDs)
- **Log at appropriate levels** (debug, info, warn, error)
- **Don't log sensitive data**

### 6. Testing

- **Write unit tests** for your plugin
- **Write integration tests** with other plugins
- **Test error cases**
- **Mock dependencies** in tests

### 7. Documentation

- **Document your plugin** in the code
- **Add README.md** in your plugin directory
- **Update main documentation** to mention your plugin
- **Include examples** of usage

---

## Examples

### Complete Plugin Example: counter-observer

This observer plugin counts how many times each tool is called.

```go
// plugins/observer-counter/plugin.go
package main

import (
    "context"
    "fmt"
    "sync"
    
    "openwebhands/contracts"
    "openwebhands/kernel"
)

// CounterObserver counts tool invocations
type CounterObserver struct {
    bus     contracts.EventBus
    counters map[string]int
    mu      sync.RWMutex
}

// Name returns the plugin name
func (o *CounterObserver) Name() string {
    return "observer-counter"
}

// Manifest returns the plugin manifest
func (o *CounterObserver) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Name:     "observer-counter",
        Version:  "0.1.0",
        Language: "go",
        Entry:    "./plugins/observer-counter",
        Provides: []string{"metrics", "counter"},
        Requires: []string{},
        Config:   map[string]any{},
    }
}

// Init initializes the plugin
func (o *CounterObserver) Init(ctx context.Context, deps kernel.Dependencies) error {
    o.bus = deps.Bus
    o.counters = make(map[string]int)
    return nil
}

// Start starts the plugin
func (o *CounterObserver) Start(ctx context.Context) error {
    // Subscribe to all tool call events
    o.bus.Subscribe("tool.call", o.onToolCall)
    return nil
}

// Stop stops the plugin
func (o *CounterObserver) Stop(ctx context.Context) error {
    // Print final counts
    o.mu.RLock()
    defer o.mu.RUnlock()
    
    fmt.Println("Tool invocation counts:")
    for tool, count := range o.counters {
        fmt.Printf("  %s: %d\n", tool, count)
    }
    
    return nil
}

// onToolCall is called when any tool is called
func (o *CounterObserver) onToolCall(e contracts.Event) {
    if tool, ok := e.Payload["tool"].(string); ok {
        o.mu.Lock()
        defer o.mu.Unlock()
        o.counters[tool]++
    }
}

// GetCount returns the count for a specific tool
func (o *CounterObserver) GetCount(tool string) int {
    o.mu.RLock()
    defer o.mu.RUnlock()
    return o.counters[tool]
}
```

### Plugin with Custom Configuration

```go
// plugins/example-with-config/plugin.go
package main

import (
    "context"
    "fmt"
    
    "openwebhands/contracts"
    "openwebhands/kernel"
)

// Config represents plugin configuration
type Config struct {
    Greeting string
    Count   int
}

// ExamplePlugin demonstrates configuration
type ExamplePlugin struct {
    config Config
}

func (p *ExamplePlugin) Name() string {
    return "example-with-config"
}

func (p *ExamplePlugin) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Name:     "example-with-config",
        Version:  "0.1.0",
        Language: "go",
        Entry:    "./plugins/example-with-config",
        Provides: []string{"example"},
        Requires: []string{},
        Config: map[string]any{
            "greeting": "Hello",
            "count":   5,
        },
    }
}

func (p *ExamplePlugin) Init(ctx context.Context, deps kernel.Dependencies) error {
    // Load configuration from manifest
    if greeting, ok := deps.Manifest.Config["greeting"].(string); ok {
        p.config.Greeting = greeting
    }
    
    if count, ok := deps.Manifest.Config["count"].(float64); ok {
        p.config.Count = int(count)
    }
    
    return nil
}

func (p *ExamplePlugin) Start(ctx context.Context) error {
    for i := 0; i < p.config.Count; i++ {
        fmt.Printf("%s from plugin! (iteration %d)\n", p.config.Greeting, i+1)
    }
    return nil
}

func (p *ExamplePlugin) Stop(ctx context.Context) error {
    return nil
}
```

---

## Troubleshooting

### Plugin Not Loading

**Symptoms**: Plugin is not being initialized

**Checklist**:
- [ ] Plugin directory exists in `plugins/`
- [ ] Plugin implements `kernel.Plugin` interface
- [ ] Plugin is added to `go.work`
- [ ] Plugin is imported in `apps/cli/main.go`
- [ ] Plugin is registered with `Init()` and `Start()` calls
- [ ] No compilation errors

### Plugin Compilation Errors

**Symptoms**: Plugin fails to compile

**Checklist**:
- [ ] All imports are correct
- [ ] Go module dependencies are satisfied
- [ ] Interface implementations are complete
- [ ] No syntax errors

**Debug**:
```bash
# Build just the plugin
go build ./plugins/your-plugin

# Check for errors
```

### Plugin Runtime Errors

**Symptoms**: Plugin panics or returns errors at runtime

**Checklist**:
- [ ] Dependencies are properly injected
- [ ] Configuration is valid
- [ ] Error handling is in place
- [ ] No nil pointer dereferences

**Debug**:
```bash
# Run with debug logging
DEBUG=true LOG_LEVEL=debug ./openwebhands

# Check logs
journalctl -u openwebhands -f
```

---

## Advanced Topics

### Plugin Dependencies

Plugins can depend on other plugins. Use the `Requires` field in the manifest:

```go
func (p *YourPlugin) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Requires: []string{"contracts.Browser", "contracts.PageMapper"},
        // ...
    }
}
```

The system will ensure dependencies are loaded before your plugin.

### Plugin Capabilities

Plugins can expose capabilities to other plugins. Use the `Provides` field in the manifest:

```go
func (p *YourPlugin) Manifest() contracts.Manifest {
    return contracts.Manifest{
        Provides: []string{"custom.capability"},
        // ...
    }
}
```

### Dynamic Plugin Loading

For advanced use cases, plugins can be loaded dynamically:

```go
// Load plugin by name
plugin, err := LoadPlugin("your-plugin")
if err != nil {
    log.Fatal(err)
}

// Initialize
if err := plugin.Init(ctx, deps); err != nil {
    log.Fatal(err)
}

// Start
if err := plugin.Start(ctx); err != nil {
    log.Fatal(err)
}
```

---

## Resources

- [Go Documentation](https://go.dev/doc)
- [Go Interfaces](https://go.dev/tour/methods/9)
- [JSON-RPC 2.0](https://www.jsonrpc.org/specification)
- [Model Context Protocol](https://modelcontextprotocol.io)
- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go)
- [go-rod](https://github.com/go-rod/rod)

---

## Community

- **GitHub Discussions**: https://github.com/AMRITO-KUNDU/openwebhands/discussions
- **Issues**: https://github.com/AMRITO-KUNDU/openwebhands/issues
- **Pull Requests**: https://github.com/AMRITO-KUNDU/openwebhands/pulls

---

*Last updated: 2026-10-13*
