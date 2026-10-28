module openwebhands/plugins/limits-default

go 1.25.5

require openwebhands/contracts v0.0.0

require golang.org/x/time v0.15.0 // indirect

replace openwebhands/contracts => ../../contracts

replace golang.org/x/text => github.com/golang/text v0.19.0

replace golang.org/x/time => github.com/golang/time v0.15.0
