module openwebhands/plugins/captcha-solver

go 1.25.5

require openwebhands/contracts v0.0.0

require github.com/cenkalti/backoff/v7 v7.0.1 // indirect

replace openwebhands/contracts => ../../contracts

replace golang.org/x/text => github.com/golang/text v0.19.0
