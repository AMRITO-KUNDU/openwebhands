module openwebhands/apps/cli

go 1.25.5

require (
	github.com/goccy/go-yaml v1.19.2
	openwebhands/contracts v0.0.0
	openwebhands/plugins/protocol-mcp v0.0.0
	openwebhands/sdk v0.0.0
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace openwebhands/sdk => ../../sdk
