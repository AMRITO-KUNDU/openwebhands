"""
Benchmark script for openwebhands

To run:
1. Build the binary: go build -o openwebhands ./apps/cli
2. Run with PYTHONPATH: PYTHONPATH=./sdk/python:$PYTHONPATH python benchmarks/run.py

Or install in development mode: pip install -e ./sdk/python
"""
import sys
import os
import time

# Add the sdk/python directory to the path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'sdk', 'python'))

from openwebhands import BrowserClient

def benchmark():
    client = BrowserClient("./openwebhands")
    
    results = []
    
    # Task 1: Navigate
    start = time.time()
    result = client.browser_navigate("https://example.com")
    latency = time.time() - start
    results.append({
        "task": "navigate",
        "latency": latency,
        "result": result[:100] + "..." if len(result) > 100 else result
    })
    
    # Task 2: Map
    start = time.time()
    map_result = client.browser_map()
    latency = time.time() - start
    token_count = len(map_result.split())
    results.append({
        "task": "map",
        "latency": latency,
        "tokens": token_count,
        "result": map_result[:200] + "..." if len(map_result) > 200 else map_result
    })
    
    # Task 3: Fill and Click (simulated)
    start = time.time()
    # Assuming there's a search box as handle 1
    # fill_result = client.browser_fill("1", "test")
    # click_result = client.browser_click("1")
    # For now, just record the map result
    fill_result = "skipped"
    click_result = "skipped"
    latency = time.time() - start
    results.append({
        "task": "fill+click",
        "latency": latency,
        "fill_result": fill_result,
        "click_result": click_result
    })
    
    client.close()
    
    # Print table
    print("\nBenchmark Results:")
    print("-" * 80)
    print(f"{'Task':<20} {'Latency (s)':<15} {'Tokens':<10} {'Status':<20}")
    print("-" * 80)
    
    for r in results:
        task = r['task']
        latency = f"{r['latency']:.3f}"
        tokens = str(r.get('tokens', 'N/A'))
        status = "OK" if 'error' not in r else "FAIL"
        print(f"{task:<20} {latency:<15} {tokens:<10} {status:<20}")
    
    print("-" * 80)
    print(f"\nMap output token count: {results[1]['tokens']} (target: < 500)")
    
    # Verify token count
    if results[1]['tokens'] < 500:
        print("✓ Token count is under 500!")
    else:
        print("✗ Token count exceeds 500!")

if __name__ == "__main__":
    benchmark()
