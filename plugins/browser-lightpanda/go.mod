module agentbrowser/plugins/browser-lightpanda

go 1.24

require (
	github.com/go-rod/rod v0.116.0
	github.com/lightpanda-io/browser v0.4.1
	agentbrowser/contracts v0.0.0
)

replace agentbrowser/contracts => ../../contracts
