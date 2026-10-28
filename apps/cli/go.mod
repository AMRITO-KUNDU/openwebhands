module openwebhands/apps/cli

go 1.25.5

require (
	github.com/go-rod/rod v0.116.2
	github.com/modelcontextprotocol/go-sdk v1.8.0
	openwebhands/contracts v0.0.0
	openwebhands/kernel v0.0.0
	openwebhands/plugins/action-auth v0.0.0
	openwebhands/plugins/action-click v0.0.0
	openwebhands/plugins/action-fill v0.0.0
	openwebhands/plugins/action-form v0.0.0
	openwebhands/plugins/action-navigate v0.0.0
	openwebhands/plugins/browser-cdp v0.0.0
	openwebhands/plugins/captcha-solver v0.0.0
	openwebhands/plugins/dispatcher-default v0.0.0
	openwebhands/plugins/extract-trafilatura v0.0.0
	openwebhands/plugins/mapper-zerodom v0.0.0
	openwebhands/plugins/observer-audit v0.0.0
	openwebhands/plugins/observer-events v0.0.0
	openwebhands/plugins/observer-metrics v0.0.0
	openwebhands/plugins/observer-webhook v0.0.0
	openwebhands/plugins/observer-network v0.0.0
	openwebhands/plugins/protocol-http v0.0.0
	openwebhands/plugins/protocol-mcp v0.0.0
	openwebhands/plugins/protocol-socket v0.0.0
	openwebhands/plugins/session-state v0.0.0
)

require (
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
	golang.org/x/text v0.19.0 // indirect
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/kernel => ../../kernel

replace openwebhands/plugins/browser-cdp => ../../plugins/browser-cdp

replace openwebhands/plugins/captcha-solver => ../../plugins/captcha-solver

replace openwebhands/plugins/extract-trafilatura => ../../plugins/extract-trafilatura

replace openwebhands/plugins/mapper-zerodom => ../../plugins/mapper-zerodom

replace openwebhands/plugins/action-fill => ../../plugins/action-fill

replace openwebhands/plugins/action-form => ../../plugins/action-form

replace openwebhands/plugins/action-auth => ../../plugins/action-auth

replace openwebhands/plugins/action-click => ../../plugins/action-click

replace openwebhands/plugins/action-navigate => ../../plugins/action-navigate

replace openwebhands/plugins/dispatcher-default => ../../plugins/dispatcher-default

replace openwebhands/plugins/action-wait => ../../plugins/action-wait

replace openwebhands/plugins/observer-network => ../../plugins/observer-network

replace openwebhands/plugins/observer-events => ../../plugins/observer-events

replace openwebhands/plugins/observer-audit => ../../plugins/observer-audit

replace openwebhands/plugins/session-state => ../../plugins/session-state

replace openwebhands/plugins/observer-metrics => ../../plugins/observer-metrics

replace openwebhands/plugins/observer-webhook => ../../plugins/observer-webhook

replace openwebhands/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace openwebhands/plugins/protocol-http => ../../plugins/protocol-http

replace openwebhands/plugins/protocol-socket => ../../plugins/protocol-socket

replace openwebhands/plugins/protocol-stdio => ../../plugins/protocol-stdio

replace openwebhands/plugins/record => ../../plugins/record

replace golang.org/x/text => github.com/golang/text v0.19.0
