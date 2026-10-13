"""
Example: Using agentbrowser with Python

This example shows how to use the agentbrowser MCP server from Python.
In production, use LangChain's MCP client for full integration.

To run this example:
1. Make sure the agentbrowser binary is built: go build -o agentbrowser ./apps/cli
2. Install the Python SDK in development mode: pip install -e ./sdk/python
3. Run: python examples/login.py

Or run with PYTHONPATH:
PYTHONPATH=./sdk/python:$PYTHONPATH python examples/login.py
"""
import sys
import os

# Add the sdk/python directory to the path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'sdk', 'python'))

from agentbrowser import BrowserClient

# Initialize client
client = BrowserClient("./agentbrowser")

try:
    # Initialize MCP connection
    init_response = client.initialize()
    print(f"MCP initialized: {init_response}")
    
    # List available tools
    tools = client.list_tools()
    print(f"Available tools: {tools}")
    
    # Navigate to a URL
    result = client.browser_navigate("https://example.com")
    print(f"Navigated: {result}")
    
    # Get page map
    map_result = client.browser_map()
    print(f"Page elements:\n{map_result}")
    
    # Example: Click the first link if it exists
    # This is just an example - actual handles depend on the page
    # fill_result = client.browser_fill("1", "test value")
    # click_result = client.browser_click("1")
    
finally:
    # Close the client
    client.close()
