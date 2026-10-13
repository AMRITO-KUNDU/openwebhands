module agentbrowser/apps/cli

go 1.27.2

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/kernel v0.0.0
	agentbrowser/plugins/action-click v0.0.0
	agentbrowser/plugins/action-fill v0.0.0
	agentbrowser/plugins/action-navigate v0.0.0
	agentbrowser/plugins/browser-rod v0.0.0
	agentbrowser/plugins/mapper-zerodom v0.0.0
	agentbrowser/plugins/protocol-mcp v0.0.0
)

require (
	github.com/go-rod/rod v0.112.0 // indirect
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mark3labs/mcp-go v1.2.1 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/gson v0.7.1 // indirect
	github.com/ysmood/leakless v0.8.0 // indirect
	golang.org/x/text v0.14.0 // indirect
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/kernel => ../../kernel

replace agentbrowser/plugins/browser-rod => ../../plugins/browser-rod

replace agentbrowser/plugins/mapper-zerodom => ../../plugins/mapper-zerodom

replace agentbrowser/plugins/action-fill => ../../plugins/action-fill

replace agentbrowser/plugins/action-click => ../../plugins/action-click

replace agentbrowser/plugins/action-navigate => ../../plugins/action-navigate

replace agentbrowser/plugins/action-wait => ../../plugins/action-wait

replace agentbrowser/plugins/observer-network => ../../plugins/observer-network

replace agentbrowser/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace agentbrowser/plugins/protocol-stdio => ../../plugins/protocol-stdio
