module github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp

go 1.25.5

require (
	github.com/cenkalti/backoff/v7 v7.0.1
	github.com/go-rod/rod v0.116.2
	github.com/AMRITO-KUNDU/openwebhands/contracts v0.0.0
)

require (
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
)

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ../../contracts

replace golang.org/x/text => github.com/golang/text v0.19.0
