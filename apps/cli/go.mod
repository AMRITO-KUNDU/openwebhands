module agentbrowser/apps/cli

go 1.26

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/kernel v0.0.0
	agentbrowser/plugins/action-click v0.0.0
	agentbrowser/plugins/action-fill v0.0.0
	agentbrowser/plugins/action-navigate v0.0.0
	agentbrowser/plugins/browser-chromedp v0.0.0
	agentbrowser/plugins/mapper-zerodom v0.0.0
	agentbrowser/plugins/protocol-mcp v0.0.0
)

require (
	github.com/chromedp/cdproto v0.157.8 // indirect
	github.com/chromedp/chromedp v0.21.0 // indirect
	github.com/go-json-experiment/json v0.0.0-20260214004413-d219187c3433 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/modelcontextprotocol/go-sdk v1.7.0 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/time v0.15.0 // indirect
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/kernel => ../../kernel

replace agentbrowser/plugins/browser-chromedp => ../../plugins/browser-chromedp

replace agentbrowser/plugins/mapper-zerodom => ../../plugins/mapper-zerodom

replace agentbrowser/plugins/action-fill => ../../plugins/action-fill

replace agentbrowser/plugins/action-click => ../../plugins/action-click

replace agentbrowser/plugins/action-navigate => ../../plugins/action-navigate

replace agentbrowser/plugins/action-wait => ../../plugins/action-wait

replace agentbrowser/plugins/observer-network => ../../plugins/observer-network

replace agentbrowser/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace agentbrowser/plugins/protocol-stdio => ../../plugins/protocol-stdio
