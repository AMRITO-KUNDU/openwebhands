module agentbrowser/plugins/browser-chromedp

go 1.26

require (
	agentbrowser/contracts v0.0.0
	github.com/chromedp/chromedp v0.21.0
)

require (
	github.com/chromedp/cdproto v0.157.8 // indirect
	github.com/go-json-experiment/json v0.0.0-20260214004413-d219187c3433 // indirect
)

replace agentbrowser/contracts => ../../contracts
