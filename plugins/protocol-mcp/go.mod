module github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-mcp

go 1.25.5

require (
	github.com/modelcontextprotocol/go-sdk v1.8.0
	github.com/AMRITO-KUNDU/openwebhands/contracts v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/sdk v0.0.0
)

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ../../contracts


replace github.com/AMRITO-KUNDU/openwebhands/sdk => ../../sdk
