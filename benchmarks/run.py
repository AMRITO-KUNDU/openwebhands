import time
import json
from agentbrowser import BrowserClient

def benchmark():
    client = BrowserClient("./agentbrowser")
    
    results = []
    
    # Task 1: Navigate
    start = time.time()
    result = client.navigate("https://example.com")
    latency = time.time() - start
    results.append({
        "task": "navigate",
        "latency": latency,
        "result": result[:100] + "..." if len(result) > 100 else result
    })
    
    # Task 2: Map
    start = time.time()
    map_result = client.map()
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
    fill_result = client.fill(1, "test")
    click_result = client.click(1)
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
