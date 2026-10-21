module agentbrowser/plugins/dispatcher-default

go 1.25.5

require (
	agentbrowser/contracts v0.0.0
	agentbrowser/plugins/action-auth v0.0.0
	agentbrowser/plugins/action-click v0.0.0
	agentbrowser/plugins/action-fill v0.0.0
	agentbrowser/plugins/action-form v0.0.0
	agentbrowser/plugins/action-navigate v0.0.0
)

replace agentbrowser/contracts => ../../contracts

replace agentbrowser/plugins/action-auth => ../action-auth

replace agentbrowser/plugins/action-click => ../action-click

replace agentbrowser/plugins/action-fill => ../action-fill

replace agentbrowser/plugins/action-form => ../action-form

replace agentbrowser/plugins/action-navigate => ../action-navigate
