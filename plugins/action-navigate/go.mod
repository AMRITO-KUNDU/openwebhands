module agentbrowser/plugins/action-navigate

go 1.27.2

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/plugins/browser-rod v0.0.0
)

require (
	github.com/go-rod/rod v0.112.0 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/gson v0.7.1 // indirect
	github.com/ysmood/leakless v0.8.0 // indirect
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/plugins/browser-rod => ../browser-rod
