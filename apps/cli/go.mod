module agentbrowser/apps/cli

go 1.25.5

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/kernel v0.0.0
	agentbrowser/plugins/action-click v0.0.0
	agentbrowser/plugins/action-fill v0.0.0
	agentbrowser/plugins/action-form v0.0.0
	agentbrowser/plugins/action-auth v0.0.0
	agentbrowser/plugins/action-navigate v0.0.0
	agentbrowser/plugins/dispatcher-default v0.0.0
	agentbrowser/plugins/browser-lightpanda v0.0.0
	agentbrowser/plugins/extract-trafilatura v0.0.0
	agentbrowser/plugins/mapper-zerodom v0.0.0
	agentbrowser/plugins/observer-network v0.0.0
	agentbrowser/plugins/observer-events v0.0.0
	agentbrowser/plugins/observer-audit v0.0.0
	agentbrowser/plugins/observer-metrics v0.0.0
	agentbrowser/plugins/session-state v0.0.0
	agentbrowser/plugins/protocol-mcp v0.0.0
	agentbrowser/plugins/protocol-http v0.0.0
	agentbrowser/plugins/protocol-socket v0.0.0
	github.com/go-rod/rod v0.116.0
	github.com/mark3labs/mcp-go v1.2.1
)

require (
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.34.1 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.8.0 // indirect
	golang.org/x/text v0.14.0 // indirect
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/kernel => ../../kernel

replace agentbrowser/plugins/browser-lightpanda => ../../plugins/browser-lightpanda

replace agentbrowser/plugins/extract-trafilatura => ../../plugins/extract-trafilatura

replace agentbrowser/plugins/mapper-zerodom => ../../plugins/mapper-zerodom

replace agentbrowser/plugins/action-fill => ../../plugins/action-fill

replace agentbrowser/plugins/action-form => ../../plugins/action-form

replace agentbrowser/plugins/action-auth => ../../plugins/action-auth

replace agentbrowser/plugins/action-click => ../../plugins/action-click

replace agentbrowser/plugins/action-navigate => ../../plugins/action-navigate

replace agentbrowser/plugins/dispatcher-default => ../../plugins/dispatcher-default

replace agentbrowser/plugins/action-wait => ../../plugins/action-wait

replace agentbrowser/plugins/observer-network => ../../plugins/observer-network

replace agentbrowser/plugins/observer-events => ../../plugins/observer-events

replace agentbrowser/plugins/observer-audit => ../../plugins/observer-audit

replace agentbrowser/plugins/session-state => ../../plugins/session-state

replace agentbrowser/plugins/observer-metrics => ../../plugins/observer-metrics

replace agentbrowser/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace agentbrowser/plugins/protocol-http => ../../plugins/protocol-http

replace agentbrowser/plugins/protocol-socket => ../../plugins/protocol-socket

replace agentbrowser/plugins/protocol-stdio => ../../plugins/protocol-stdio
