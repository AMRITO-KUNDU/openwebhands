module github.com/AMRITO-KUNDU/openwebhands

go 1.25.5

// Two modules: this one (sdk, plugins, apps) and contracts, which has no
// dependencies and is required by everything here. Everything else that used to
// be a module is a package in this one.
//
// The require names a real version so a downstream consumer can resolve
// contracts from the proxy; the replace below is what makes a clean clone build
// without one, and Go ignores it outside this module.
require github.com/AMRITO-KUNDU/openwebhands/contracts v0.43.0

require (
	github.com/cenkalti/backoff/v7 v7.0.1
	github.com/go-rod/rod v0.116.2
	github.com/goccy/go-yaml v1.19.2
	github.com/modelcontextprotocol/go-sdk v1.8.0
)

require (
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	github.com/ysmood/fetchup v0.2.3 // indirect
	github.com/ysmood/goob v0.4.0 // indirect
	github.com/ysmood/got v0.40.0 // indirect
	github.com/ysmood/gson v0.7.3 // indirect
	github.com/ysmood/leakless v0.9.0 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/time v0.15.0 // indirect
)

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ./contracts

// golang.org/x and gopkg.in are served from their canonical GitHub mirrors so
// the tree also resolves and builds in restricted networks. The code is
// byte-identical; only the fetch path differs.
replace golang.org/x/text => github.com/golang/text v0.19.0

replace golang.org/x/sys => github.com/golang/sys v0.26.0

replace golang.org/x/sync => github.com/golang/sync v0.8.0

replace golang.org/x/oauth2 => github.com/golang/oauth2 v0.35.0

replace golang.org/x/time => github.com/golang/time v0.15.0

replace golang.org/x/tools => github.com/golang/tools v0.26.0

replace golang.org/x/mod => github.com/golang/mod v0.21.0
