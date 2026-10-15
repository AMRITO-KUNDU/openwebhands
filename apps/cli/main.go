package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	click "agentbrowser/plugins/action-click"
	fill "agentbrowser/plugins/action-fill"
	form "agentbrowser/plugins/action-form"
	navigate "agentbrowser/plugins/action-navigate"
	browser "agentbrowser/plugins/browser-lightpanda"
	mapper "agentbrowser/plugins/mapper-zerodom"
	metrics "agentbrowser/plugins/observer-metrics"
	observer "agentbrowser/plugins/observer-network"
	mcp "agentbrowser/plugins/protocol-mcp"
	session "agentbrowser/plugins/session-state"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "dev"

// Config represents the application configuration. Values are resolved in this
// order of increasing precedence: built-in defaults < config file < env vars.
type Config struct {
	BrowserMode string
	CDPURL      string
	PinchTabURL string
	Headless    bool
	MetricsPort int
}

func defaults() Config {
	return Config{
		BrowserMode: "lightpanda",
		CDPURL:      "ws://127.0.0.1:9222",
		PinchTabURL: "http://127.0.0.1:8080",
		Headless:    true,
		MetricsPort: 9090,
	}
}

// applyFile parses a simple flat "key: value" YAML file (the format used by
// profiles/default.yaml and config.yaml). Nested sections are ignored; only the
// flat keys the binary understands are read.
func (c *Config) applyFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
		switch key {
		case "browser_mode":
			c.BrowserMode = val
		case "cdp_url":
			c.CDPURL = val
		case "pinchtab_url":
			c.PinchTabURL = val
		case "headless":
			c.Headless = val == "true"
		case "metrics_port":
			if n, err := strconv.Atoi(val); err == nil {
				c.MetricsPort = n
			}
		}
	}
}

func (c *Config) applyEnv() {
	if v := os.Getenv("BROWSER_MODE"); v != "" {
		c.BrowserMode = v
	}
	if v := os.Getenv("CDP_URL"); v != "" {
		c.CDPURL = v
	}
	if v := os.Getenv("PINCHTAB_URL"); v != "" {
		c.PinchTabURL = v
	}
	if v := os.Getenv("HEADLESS"); v != "" {
		c.Headless = v == "true"
	}
	if v := os.Getenv("METRICS_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.MetricsPort = n
		}
	}
}

func loadConfig(path string) Config {
	cfg := defaults()
	if path == "" {
		path = "config.yaml"
	}
	cfg.applyFile(path)
	cfg.applyEnv()
	return cfg
}

func main() {
	configPath := flag.String("config", "", "path to config file (default config.yaml if present)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("agentbrowser %s\n", Version)
		return
	}

	ctx := context.Background()
	cfg := loadConfig(*configPath)
	bus := kernel.NewBus()

	log.Printf("agentbrowser %s | browser_mode=%s cdp_url=%s pinchtab_url=%s headless=%v metrics_port=%d",
		Version, cfg.BrowserMode, cfg.CDPURL, cfg.PinchTabURL, cfg.Headless, cfg.MetricsPort)

	// Browser plugin.
	browserInst := browser.NewLightpandaBrowser(cfg.CDPURL)
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{Headless: cfg.Headless}); err != nil {
		log.Fatalf("failed to configure browser: %v", err)
	}
	defer browserInst.Close(ctx)

	// The tab connects to the browser lazily, on first use, so the server can
	// start (and answer tools/list) before a browser is reachable.
	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		log.Fatalf("failed to create tab: %v", err)
	}
	log.Printf("browser connection is lazy; will connect to %s on first tool call", cfg.CDPURL)

	// Mapper and dispatcher.
	mapperInst := mapper.NewZeroDOMMapper(cfg.PinchTabURL)
	dispatcher := &Dispatcher{
		Mapper:         mapperInst,
		FillAction:     &fill.FillAction{HandleMap: mapperInst.HandleMap},
		ClickAction:    &click.ClickAction{HandleMap: mapperInst.HandleMap},
		NavigateAction: &navigate.NavigateAction{},
		FormAction:     &form.FormAction{HandleMap: mapperInst.HandleMap},
	}

	deps := kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapperInst,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
	}

	// session-state plugin: provides contracts.SessionStore to the rest.
	sess := &session.SessionState{}
	if err := sess.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init session-state: %v", err)
	}
	if err := sess.Start(ctx); err != nil {
		log.Fatalf("failed to start session-state: %v", err)
	}
	defer sess.Stop(ctx)
	deps.Session = sess

	// Observer plugins: bus subscribers.
	obs := &observer.NetworkObserver{}
	if err := obs.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init observer: %v", err)
	}
	if err := obs.Start(ctx); err != nil {
		log.Fatalf("failed to start observer: %v", err)
	}
	defer obs.Stop(ctx)

	met := metrics.New(cfg.MetricsPort)
	if err := met.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init metrics: %v", err)
	}
	if err := met.Start(ctx); err != nil {
		log.Fatalf("failed to start metrics: %v", err)
	}
	defer met.Stop(ctx)

	// MCP protocol plugin (serves stdio; blocks until EOF).
	proto := &mcp.MCPProtocol{}
	if err := proto.Init(ctx, deps); err != nil {
		log.Fatalf("failed to initialize MCP protocol: %v", err)
	}
	if err := proto.Start(ctx); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}
