module github.com/AMRITO-KUNDU/openwebhands/apps/cli

go 1.25.5

require (
	github.com/goccy/go-yaml v1.19.2
	github.com/AMRITO-KUNDU/openwebhands/contracts v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-http v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-mcp v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/sdk v0.0.0
)

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ../../contracts

replace github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-http => ../../plugins/protocol-http

replace github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-mcp => ../../plugins/protocol-mcp

replace github.com/AMRITO-KUNDU/openwebhands/sdk => ../../sdk
