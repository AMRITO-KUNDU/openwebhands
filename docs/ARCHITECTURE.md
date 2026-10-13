# Architecture Documentation

## Overview

## Browser Backend

agentbrowser uses Lightpanda as the default browser backend. Lightpanda is a headless browser built in Zig for AI agents. It runs 9x faster and uses 16x less memory than Chrome. It has no visual rendering — this is by design. For tasks requiring screenshots or visual layout, set `browser_mode: chrome` in the profile.

agentbrowser follows a **clean, modular architecture** with clear separation of concerns. This document provides a detailed breakdown of the architecture.

## Core Components

### 1. Repository Structure

```
agentbrowser/
├── apps/                  # Application entry points
│   └── cli/              # Command-line interface
│       ├── main.go      # Main entry point
│       └── dispatcher.go # Dispatcher implementation
│
├── contracts/            # Core interfaces (shared dependencies)
│   ├── browser.go        # Browser interface
│   ├── mapper.go        # PageMapper interface
│   ├── action.go        # ActionDispatcher interface
│   ├── observer.go      # EventBus interface
│   ├── agent.go         # Agent interface
│   ├── llm.go           # LLM interface
│   └── manifest.go      # Plugin manifest
│
├── kernel/               # Core plugin infrastructure
│   ├── plugin.go        # Plugin interface
│   └── bus.go           # Event bus implementation
│
├── plugins/              # Plugin implementations
│   ├── browser-lightpanda/      # Browser plugin (go-rod)
│   ├── mapper-zerodom/   # Page mapper plugin
│   ├── action-fill/      # Fill action plugin
│   ├── action-click/     # Click action plugin
│   ├── action-navigate/  # Navigate action plugin
│   ├── action-wait/      # Wait action plugin
│   ├── observer-network/ # Network observer plugin
│   ├── protocol-mcp/     # MCP protocol plugin
│   └── protocol-stdio/   # stdio protocol plugin
│
├── sdk/                  # SDK implementations
│   └── python/          # Python SDK
│       └── agentbrowser/
│           ├── __init__.py
│           └── client.py # Python client
│
├── examples/             # Example usage
│   └── login.py         # Login example
│
├── benchmarks/           # Performance benchmarks
│   └── run.py           # Benchmark script
│
├── docs/                 # Documentation
│   ├── ARCHITECTURE.md   # This file
│   ├── DEVELOPMENT.md   # Development guide
│   ├── PLUGINS.md       # Plugin development
│   └── MCP.md           # MCP protocol details
│
├── go.work              # Go workspace
├── go.work.sum          # Go workspace checksums
├── Makefile             # Build automation
└── README.md            # Main readme
```

## 2. Data Flow

```
┌─────────────────────────────────────────────────────────────────────┐
│                         MCP Client (Claude Code, Cursor)                  │
└───────────────────────────────┬─────────────────────────────────────┘
                                        │
                                        ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    agentbrowser (Binary)                                │
├─────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │                    apps/cli/main.go                               │ │
│  │  ┌────────────────────────────────────────────────────────────┐  │ │
│  │  │  1. Initialize all plugins                                    │  │ │
│  │  │  2. Wire dependencies between plugins                         │  │ │
│  │  │  3. Start MCP server                                          │  │ │
│  │  └────────────────────────────────────────────────────────────┘  │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                            │                                            │
│                            ▼                                            │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │              kernel/NewBus() - Event Bus                            │ │
│  └─────────────────────────────────────────────────────────────────┘ │
│                            │                                            │
│  ┌─────────────────────┐    ┌─────────────────┐    ┌────────────┐ │
│  │  Browser Plugin      │    │  Mapper Plugin    │    │  MCP        │ │
│  │  (browser-lightpanda)       │    │  (mapper-zerodom) │    │  Protocol   │ │
│  │                     │    │                  │    │  (protocol-  │ │
│  │  - RodBrowser       │    │  - ZeroDOMMapper  │    │   mcp)       │ │
│  │  - RodPage          │    │  - HandleMap      │    │            │ │
│  │                     │    │                  │    │  - Tools:   │ │
│  └─────────────────────┘    └─────────────────┘    │   * browser_ │ │
│         │                  │                 map        │ │
│         ▼                  ▼                 fill       │ │
│  ┌─────────────────────────────────────────────────────────────┐ │ │
│  │                    Chrome/Chromium Browser                        │ │ │
│  │                  (via go-rod CDP connection)                       │ │ │
│  └─────────────────────────────────────────────────────────────┘ │ │
│                                                                         │
└─────────────────────────────────────────────────────────────────────┘
```

## 3. Plugin Lifecycle

### Initialization Order

1. **Browser Plugin** - Launches Chrome/Chromium via go-rod
2. **Tab Creation** - Creates a new browser tab
3. **Mapper Plugin** - Initializes with PinchTab URL
4. **Dispatcher** - Wires up all action plugins
5. **MCP Protocol** - Initializes with all dependencies
6. **MCP Server Start** - Starts listening on stdio

### Dependency Injection

The `kernel.Dependencies` struct is passed to each plugin during initialization:

```go
type Dependencies struct {
    Browser    contracts.Browser        // Browser instance
    Mapper     contracts.PageMapper     // Page mapper instance
    Dispatcher contracts.ActionDispatcher // Action dispatcher
    LLM        contracts.LLM            // LLM instance (optional)
    Bus        contracts.EventBus       // Event bus
    Tab        contracts.Tab            // Current tab
}
```

### Event Flow

```
User Request (MCP)
    │
    ▼
MCP Protocol Plugin
    │
    ▼
Event Bus (Publish)
    │
    ├──► Browser Plugin (if browser action)
    │
    ├──► Mapper Plugin (if map action)
    │
    └──► Action Plugins (if fill/click/navigate)
            │
            ▼
    Browser Tab (Chrome/Chromium)
            │
            ▼
    DOM Updates
            │
            ▼
    Event Bus (Publish - e.g., "action.after")
            │
            ▼
    Observer Plugins (e.g., network observer)
```

## 4. Contract Interfaces

### Browser Contract

```go
type Browser interface {
    // Launch starts the browser with the given configuration
    Launch(ctx context.Context, cfg LaunchConfig) error
    
    // Close shuts down the browser
    Close(ctx context.Context) error
    
    // NewTab creates a new browser tab
    NewTab(ctx context.Context) (Tab, error)
    
    // Tabs returns all open tabs
    Tabs(ctx context.Context) ([]Tab, error)
    
    // SendCDP sends a Chrome DevTools Protocol command
    SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)
}

type LaunchConfig struct {
    Headless    bool   // Run in headless mode
    UserDataDir string // User data directory
    ExecPath    string // Path to browser executable
}
```

### Tab Contract

```go
type Tab interface {
    // ID returns the unique tab identifier
    ID() string
    
    // Navigate navigates to the given URL
    Navigate(ctx context.Context, url string) error
    
    // URL returns the current page URL
    URL(ctx context.Context) (string, error)
    
    // Close closes the tab
    Close(ctx context.Context) error
}
```

### PageMapper Contract

```go
type PageMapper interface {
    // Map extracts interactive elements from the page
    Map(ctx context.Context, tab Tab) (PageState, error)
    
    // Diff computes the difference between two page states
    Diff(before, after PageState) PageDelta
}

type PageState struct {
    URL      string     // Current page URL
    Title    string     // Page title
    Ele
