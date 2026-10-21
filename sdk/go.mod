module agentbrowser/sdk

go 1.25.5

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/plugins/browser-lightpanda v0.0.0
	agentbrowser/plugins/dispatcher-default v0.0.0
	agentbrowser/plugins/mapper-zerodom v0.0.0
)

replace agentbrowser/contracts => ../contracts

replace agentbrowser/plugins/browser-lightpanda => ../plugins/browser-lightpanda

replace agentbrowser/plugins/dispatcher-default => ../plugins/dispatcher-default

replace agentbrowser/plugins/mapper-zerodom => ../plugins/mapper-zerodom
