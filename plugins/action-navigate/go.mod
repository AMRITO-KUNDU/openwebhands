module agentbrowser/plugins/action-navigate

go 1.25.5

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/plugins/browser-lightpanda v0.0.0
)

require (
	github.com/go-rod/rod v0.116.0 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.34.1 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.8.0 // indirect
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/plugins/browser-lightpanda => ../browser-lightpanda
