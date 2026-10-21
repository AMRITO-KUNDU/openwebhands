module openwebhands/plugins/dispatcher-default

go 1.25.5

require (
	openwebhands/contracts v0.0.0
	openwebhands/plugins/action-auth v0.0.0
	openwebhands/plugins/action-click v0.0.0
	openwebhands/plugins/action-fill v0.0.0
	openwebhands/plugins/action-form v0.0.0
	openwebhands/plugins/action-navigate v0.0.0
)

replace openwebhands/contracts => ../../contracts

replace openwebhands/plugins/action-auth => ../action-auth

replace openwebhands/plugins/action-click => ../action-click

replace openwebhands/plugins/action-fill => ../action-fill

replace openwebhands/plugins/action-form => ../action-form

replace openwebhands/plugins/action-navigate => ../action-navigate
