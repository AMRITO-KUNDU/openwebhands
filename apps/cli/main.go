package main

import (
	"context"
	"log"
	"agentbrowser/contracts"
	"agentbrowser/kernel"
	chromedp "agentbrowser/plugins/browser-chromedp"
	zerodom "agentbrowser/plugins/mapper-zerodom"
	fill "agentbrowser/plugins/action-fill"
	click "agentbrowser/plugins/action-click"
	navigate "agentbrowser/plugins/action-navigate"
	mcp "agentbrowser/plugins/protocol-mcp"
)

func main() {
	ctx := context.Background()
	bus := kernel.NewBus()

	browserInst := &chromedp.ChromedpBrowser{}
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{Headless: true}); err != nil {
		log.Fatal(err)
	}
	defer browserInst.Close(ctx)

	tab, err := browserInst.NewTab(ctx)
	if err != nil { log.Fatal(err) }

	mapper := zerodom.NewZeroDOMMapper()

	// Create dispatcher with handle map from mapper
	dispatcher := &Dispatcher{
		FillAction:     &fill.FillAction{HandleMap: mapper.HandleMap},
		ClickAction:    &click.ClickAction{HandleMap: mapper.HandleMap},
		NavigateAction: &navigate.NavigateAction{},
	}

	proto := &mcp.MCPProtocol{}
	if err := proto.Init(ctx, kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapper,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
	}); err != nil { log.Fatal(err) }

	if err := proto.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
