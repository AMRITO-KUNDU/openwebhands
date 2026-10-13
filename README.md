# 🌐 agentbrowser

**The Standard Browser Automation Framework for AI Agents**

[![Go Version](https://img.shields.io/badge/go-1.27.2-blue.svg)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](https://opensource.org/licenses/MIT)
[![MCP Compatible](https://img.shields.io/badge/MCP-2026%2F07%2F28-ff69b4.svg)](https://modelcontextprotocol.io)
[![Stars](https://img.shields.io/github/stars/yourusername/agentbrowser?style=social)](https://github.com/yourusername/agentbrowser)

---

## ⭐ **What is agentbrowser?**

**agentbrowser** is a **plugin-native, MCP-native browser agent framework** that provides a standardized way for AI agents (like Claude Code, Cursor, and others) to interact with web browsers through the **Model Context Protocol (MCP)**.

It combines:
- ✅ **Browser automation** via [go-rod](https://github.com/go-rod/rod) - a high-level Chrome DevTools Protocol driver
- ✅ **MCP compatibility** via [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) - the standard MCP implementation for Go
- ✅ **Token-efficient element mapping** via ZeroDOM-style filtering - reducing token usage from 2000+ to under 500 tokens per viewport
- ✅ **Plugin architecture** - extensible design with clean interfaces

---

## 🚀 **Quick Start**

### 1. Build the Binary

```bash
# Clone the repository
git clone https://github.com/yourusername/agentbrowser.git
cd agentbrowser

# Build the binary
go build -o agentbrowser ./apps/cli

# Verify it works
./agentbrowser --version
```

### 2. Test MCP Connection

```bash
# Send an MCP initialize request
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser

# List available tools
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}\n' | ./agentbrowser
```

### 3. Use with Python SDK

```bash
# Install Python SDK in development mode
pip install -e ./sdk/python

# Run the example
python examples/login.py
```

---

## 🏗️ **Architecture**

```
┌─────────────────────────────────────────────────────────────────┐
│                        agentbrowser                                │
├─────────────────────────────────────────────────────────────────┤
│                                                                     │
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────┐ │
│  │   MCP Server     │    │    Go Kernel     │    │   Plugins   │ │
│  │ (mark3labs/mcp)  │◄───►│  (contracts)     │◄───►│             │ │
│  └─────────────────┘    └─────────────────┘    └─────────────┘ │
│           │                        │                        │         │
│           ▼                        ▼                        ▼         │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    Chrome/Chromium Browser                      │ │
│  │                  (via go-rod CDP connection)                   │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                     │
└─────────────────────────────────────────────────────────────────┘
      │
      ▼
┌─────────────────────────────────────────────────────────────────┐
│                    MCP Client (Claude Code, Cursor, etc.)           │
└─────────────────────────────────────────────────────────────────┘
```

---

## 📚 **Core Concepts**

### 1. **MCP (Model Context Protocol)**

MCP is a standard protocol that allows AI agents to discover and use tools. agentbrowser implements MCP over stdio, making it compatible with:
- Claude Code
- Cursor
- Any MCP-compatible client

### 2. **Plugin Architecture**

agentbrowser uses a plugin-based architecture where each component is independent:

```
plugins/
├── browser-rod/          # Browser control (go-rod)
├── mapper-zerodom/       # Element mapping
├── action-fill/          # Fill form elements
├── action-click/         # Click elements
├── action-navigate/      # Navigate to URLs
├── action-wait/          # Wait utilities
├── observer-network/     # Network observation
├── protocol-mcp/         # MCP protocol
└── protocol-stdio/       # stdio fallback
```

### 3. **Token Efficiency**

agentbrowser uses **ZeroDOM-style filtering** to reduce token usage:
- Only interactive elements are returned (buttons, links, inputs, etc.)
- Flat list format: `[1] button 'Sign In'`
- ~10 tokens per element (vs. 2000+ for full DOM)
- Target: **< 500 tokens for entire page map**

---

## 🛠️ **Installation**

### Prerequisites

- **Go 1.27.2+** - [Download Go](https://go.dev/dl/)
- **Python 3.10+** (optional, for SDK) - [Download Python](https://www.python.org/downloads/)
- **Git** - [Download Git](https://git-scm.com/downloads)

### From Source

```bash
# Clone the repository
git clone https://github.com/yourusername/agentbrowser.git
cd agentbrowser

# Initialize Go workspace
go work sync

# Build all modules
go build ./...

# Build the main binary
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

---

## 📖 **Usage**

### CLI Usage

```bash
# Start the MCP server
./agentbrowser

# With custom PinchTab URL (optional)
PINCHTAB_URL=http://localhost:8080 ./agentbrowser

# With headless browser disabled (for debugging)
# Note: Browser is headless by default
```

### MCP Tools

agentbrowser exposes 4 MCP tools:

#### 1. `browser_map`

Returns the current page's interactive elements as a numbered list.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "browser_map"
  }
}
```

**Response:**
```json
{
  "content": [
    {
      "type": "text",
      "text": "[1] button 'Sign In'\n[2] link 'Home'\n[3] textbox 'Username'\n[4] textbox 'Password'"
    }
  ]
}
```

#### 2. `browser_fill`

Fills an element with a value.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 2,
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

#### 3. `browser_click`

Clicks an element.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "browser_click",
    "arguments": {
      "handle": "1"
    }
  }
}
```

#### 4. `browser_navigate`

Navigates to a URL.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "browser_navigate",
    "arguments": {
      "url": "https://example.com"
    }
  }
}
```

---

## 🎯 **Python SDK**

### Quick Example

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
    client.browser_click("1")
    
finally:
    client.close()
```

### Full Example

```python
import time
from agentbrowser import BrowserClient

def automate_login():
    client = BrowserClient("./agentbrowser")
    
    try:
        # Navigate to login page
        client.browser_navigate("https://example.com/login")
        
        # Get page elements
        elements = client.browser_map()
        print("Found elements:")
        print(elements)
        
        # Fill username and password
        client.browser_fill("1", "my_username")  # Assuming handle 1 is username
        client.browser_fill("2", "my_password")  # Assuming handle 2 is password
        
        # Click log
