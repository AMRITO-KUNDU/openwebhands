package main

import (
	"context"
	"log"
	"os"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	browser "agentbrowser/plugins/browser-rod"
	mapper "agentbrowser/plugins/mapper-zerodom"
	fill "agentbrowser/plugins/action-fill"
	click "agentbrowser/plugins/action-click"
	navigate "agentbrowser/plugins/action-navigate"
	mcp "agentbrowser/plugins/protocol-mcp"
)

func main() {
	ctx := context.Background()
	bus := kernel.NewBus()

	// PinchTab URL - in production, this would be the URL where PinchTab server is running
	// For now, we'll use a default value. In production, make this configurable.
	pinchtabURL := os.Getenv("PINCHTAB_URL")
	if pinchtabURL == "" {
		pinchtabURL = "http://127.0.0.1:8080"
		log.Printf("Warning: PINCHTAB_URL not set, using default: %s", pinchtabURL)
	}

	// Initialize browser using go-rod
	browserInst := &browser.RodBrowser{}
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{
		Headless: true,
	}); err != nil {
		log.Fatalf("Failed to launch browser: %v", err)
	}
	defer browserInst.Close(ctx)

	// Create a new tab
	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		log.Fatalf("Failed to create tab: %v", err)
	}

	// Initialize mapper with PinchTab client
	mapperInst := mapper.NewZeroDOMMapper(pinchtabURL)

	// Initialize dispatcher with handle map from mapper
	// The action plugins will use the mapper's HandleMap to resolve handles to PinchTab refs
	dispatcher := &Dispatcher{
		FillAction:     &fill.FillAction{HandleMap: mapperInst.HandleMap},
		ClickAction:    &click.ClickAction{HandleMap: mapperInst.HandleMap},
		NavigateAction: &navigate.NavigateAction{},
	}

	// Initialize MCP protocol
	proto := &mcp.MCPProtocol{}
	if err := proto.Init(ctx, kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapperInst,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
	}); err != nil {
		log.Fatalf("Failed to initialize MCP protocol: %v", err)
	}

	// Start MCP server
	if err := proto.Start(ctx); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}
