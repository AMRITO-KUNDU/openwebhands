module openwebhands/plugins/protocol-mcp

go 1.25.5

require (
	github.com/modelcontextprotocol/go-sdk v1.8.0
	openwebhands/contracts v0.0.0
	openwebhands/kernel v0.0.0
	openwebhands/sdk v0.0.0
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/kernel => ../../kernel

replace openwebhands/sdk => ../../sdk
