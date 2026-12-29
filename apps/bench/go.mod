module github.com/AMRITO-KUNDU/openwebhands/apps/bench

go 1.25.5

require github.com/AMRITO-KUNDU/openwebhands/sdk v0.0.0

replace github.com/AMRITO-KUNDU/openwebhands/sdk => ../../sdk

replace github.com/AMRITO-KUNDU/openwebhands/contracts => ../../contracts



replace github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp => ../../plugins/browser-cdp

replace github.com/AMRITO-KUNDU/openwebhands/plugins/mapper-dom => ../../plugins/mapper-dom

replace github.com/AMRITO-KUNDU/openwebhands/plugins/visual => ../../plugins/visual

replace github.com/AMRITO-KUNDU/openwebhands/plugins/actions-native => ../../plugins/actions-native
