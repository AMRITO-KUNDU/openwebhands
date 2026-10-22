module openwebhands/plugins/observer-metrics

go 1.25.5

require (
	openwebhands/contracts v0.0.0
	openwebhands/kernel v0.0.0
)

require github.com/prometheus/client_golang v1.24.1 // indirect

replace openwebhands/contracts => ../../contracts

replace openwebhands/kernel => ../../kernel

replace golang.org/x/text => github.com/golang/text v0.19.0
