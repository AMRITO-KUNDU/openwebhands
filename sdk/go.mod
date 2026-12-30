module github.com/AMRITO-KUNDU/openwebhands/sdk

go 1.25.5

require (
	github.com/AMRITO-KUNDU/openwebhands/contracts v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/actions-native v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/mapper-dom v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/visual v0.0.0
	github.com/AMRITO-KUNDU/openwebhands/plugins/reader-markdown v0.0.0
)

require (
	github.com/cenkalti/backoff/v7 v7.0.1 // indirect
	github.com/go-rod/rod v0.116.2 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
)

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ../contracts

replace github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp => ../plugins/browser-cdp

replace github.com/AMRITO-KUNDU/openwebhands/plugins/mapper-dom => ../plugins/mapper-dom

replace github.com/AMRITO-KUNDU/openwebhands/plugins/visual => ../plugins/visual

replace github.com/AMRITO-KUNDU/openwebhands/plugins/actions-native => ../plugins/actions-native

replace github.com/AMRITO-KUNDU/openwebhands/plugins/reader-markdown => ../plugins/reader-markdown
