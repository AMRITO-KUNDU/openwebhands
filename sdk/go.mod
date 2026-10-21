module openwebhands/sdk

go 1.25.5

require (
	openwebhands/contracts v0.0.0
	openwebhands/plugins/browser-lightpanda v0.0.0
	openwebhands/plugins/dispatcher-default v0.0.0
	openwebhands/plugins/mapper-zerodom v0.0.0
)

replace openwebhands/contracts => ../contracts

replace openwebhands/plugins/browser-lightpanda => ../plugins/browser-lightpanda

replace openwebhands/plugins/dispatcher-default => ../plugins/dispatcher-default

replace openwebhands/plugins/mapper-zerodom => ../plugins/mapper-zerodom
