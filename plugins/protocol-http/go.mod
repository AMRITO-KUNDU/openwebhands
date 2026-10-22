module openwebhands/plugins/protocol-http

go 1.25.5

require (
	openwebhands/contracts v0.0.0
	openwebhands/kernel v0.0.0
	openwebhands/plugins/protocol-mcp v0.0.0
	github.com/modelcontextprotocol/go-sdk v1.8.0
)

require (
	github.com/google/jsonschema-go v0.4.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	github.com/spf13/cast v1.7.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/text v0.19.0 // indirect
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/kernel => ../../kernel

replace openwebhands/plugins/protocol-mcp => ../protocol-mcp
