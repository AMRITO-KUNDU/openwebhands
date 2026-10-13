package main

import (
	"context"
	"log"
	"os"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	browser "agentbrowser/plugins/browser-lightpanda"
	mapper "agentbrowser/plugins/mapper-zerodom"
	fill "agentbrowser/plugins/action-fill"
	click "agentbrowser/plugins/action-click"
	navigate "agentbrowser/plugins/action-navigate"
	mcp "agentbrowser/plugins/protocol-mcp"
)

// Config represents the application configuration
type Config struct {
	BrowserMode string `yaml:"browser_mode"` // "lightpanda" or "chrome"
	CDPURL      string `yaml:"cdp_url"`      // default: ws://127.0.0.1:9222
}

func loadConfig() Config {
	// Load configuration from environment variables or use defaults
	cfg := Config{
		BrowserMode: os.Getenv("BROWSER_MODE"),
		CDPURL:      os.Getenv("CDP_URL"),
	}
	
	// Set defaults
	if cfg.BrowserMode == "" {
		cfg.BrowserMode = "lightpanda"
	}
	if cfg.CDPURL == "" {
		cfg.CDPURL = "ws://127.0.0.1:9222"
	}
	
	return cfg
}

func main() {
	ctx := context.Background()
	bus := kernel.NewBus()

	// Load configuration
	cfg := loadConfig()

	// PinchTab URL - in production, this would be the URL where PinchTab server is running
	// For now, we'll use a default value. In production, make this configurable.
	pinchtabURL := os.Getenv("PINCHTAB_URL")
	if pinchtabURL == "" {
		pinchtabURL = "http://127.0.0.1:8080"
		log.Printf("Warning: PINCHTAB_URL not set, using default: %s", pinchtabURL)
	}

	// Log the selected browser mode
	log.Printf("Browser mode: %s, CDP URL: %s", cfg.BrowserMode, cfg.CDPURL)
	
	// Initialize Lightpanda browser (only supported backend currently)
	browserInst := browser.NewLightpandaBrowser(cfg.CDPURL)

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
