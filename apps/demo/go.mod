module openwebhands/apps/demo

go 1.25.5

require openwebhands/sdk v0.0.0

require (
	github.com/cenkalti/backoff/v7 v7.0.1 // indirect
	github.com/go-rod/rod v0.116.2 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
	openwebhands/contracts v0.0.0 // indirect
	openwebhands/kernel v0.0.0 // indirect
	openwebhands/plugins/actions v0.0.0 // indirect
	openwebhands/plugins/browser-cdp v0.0.0 // indirect
	openwebhands/plugins/mapper-dom v0.0.0 // indirect
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/kernel => ../../kernel

replace openwebhands/plugins/actions => ../../plugins/actions

replace openwebhands/plugins/browser-cdp => ../../plugins/browser-cdp

replace openwebhands/plugins/mapper-dom => ../../plugins/mapper-dom

replace openwebhands/sdk => ../../sdk
