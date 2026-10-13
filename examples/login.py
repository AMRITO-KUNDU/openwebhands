from agentbrowser import Agent, BrowserClient

client = BrowserClient("./agentbrowser")
agent = Agent(client)
result = agent.run("Go to https://example.com and tell me the heading text")
print(result)
client.close()
