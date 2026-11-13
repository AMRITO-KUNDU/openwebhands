package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"openwebhands/contracts"
)

type AgentClient struct {
	ID         string
	Name       string
	ConfigPath string
	Installed  bool
}

// detectClients returns all known AI agent clients and their detected status.
func detectClients() []AgentClient {
	home, _ := os.UserHomeDir()
	appData := os.Getenv("APPDATA")

	var clients []AgentClient

	// 1. Claude Desktop
	var claudeDesktopPath string
	switch runtime.GOOS {
	case "windows":
		if appData != "" {
			claudeDesktopPath = filepath.Join(appData, "Claude", "claude_desktop_config.json")
		}
	case "darwin":
		claudeDesktopPath = filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json")
	default: // linux
		claudeDesktopPath = filepath.Join(home, ".config", "Claude", "claude_desktop_config.json")
	}
	if claudeDesktopPath != "" {
		installed := dirExists(filepath.Dir(claudeDesktopPath)) || fileExists(claudeDesktopPath)
		clients = append(clients, AgentClient{
			ID:         "claude-desktop",
			Name:       "Claude Desktop",
			ConfigPath: claudeDesktopPath,
			Installed:  installed,
		})
	}

	// 2. Cursor
	cursorGlobal := filepath.Join(home, ".cursor", "mcp.json")
	cursorInstalled := dirExists(filepath.Join(home, ".cursor")) || fileExists(cursorGlobal)
	clients = append(clients, AgentClient{
		ID:         "cursor",
		Name:       "Cursor IDE",
		ConfigPath: cursorGlobal,
		Installed:  cursorInstalled,
	})

	// 3. Windsurf
	windsurfPath := filepath.Join(home, ".codeium", "windsurf", "mcp_config.json")
	windsurfInstalled := dirExists(filepath.Join(home, ".codeium", "windsurf")) || fileExists(windsurfPath)
	clients = append(clients, AgentClient{
		ID:         "windsurf",
		Name:       "Windsurf (Cascade)",
		ConfigPath: windsurfPath,
		Installed:  windsurfInstalled,
	})

	// 4. Claude Code
	claudeCodePath := filepath.Join(home, ".claude.json")
	_, claudeInPath := exec.LookPath("claude")
	claudeInstalled := (claudeInPath == nil) || fileExists(claudeCodePath)
	clients = append(clients, AgentClient{
		ID:         "claude-code",
		Name:       "Claude Code CLI",
		ConfigPath: claudeCodePath,
		Installed:  claudeInstalled,
	})

	// 5. Cline (VS Code)
	var clinePath string
	switch runtime.GOOS {
	case "windows":
		if appData != "" {
			clinePath = filepath.Join(appData, "Code", "User", "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json")
		}
	case "darwin":
		clinePath = filepath.Join(home, "Library", "Application Support", "Code", "User", "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json")
	default:
		clinePath = filepath.Join(home, ".config", "Code", "User", "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json")
	}
	if clinePath != "" {
		installed := dirExists(filepath.Dir(clinePath)) || fileExists(clinePath)
		clients = append(clients, AgentClient{
			ID:         "cline",
			Name:       "Cline (VS Code)",
			ConfigPath: clinePath,
			Installed:  installed,
		})
	}

	// 6. Roo Code (VS Code)
	var rooPath string
	switch runtime.GOOS {
	case "windows":
		if appData != "" {
			rooPath = filepath.Join(appData, "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline", "settings", "cline_mcp_settings.json")
		}
	case "darwin":
		rooPath = filepath.Join(home, "Library", "Application Support", "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline", "settings", "cline_mcp_settings.json")
	default:
		rooPath = filepath.Join(home, ".config", "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline", "settings", "cline_mcp_settings.json")
	}
	if rooPath != "" {
		installed := dirExists(filepath.Dir(rooPath)) || fileExists(rooPath)
		clients = append(clients, AgentClient{
			ID:         "roo-code",
			Name:       "Roo Code",
			ConfigPath: rooPath,
			Installed:  installed,
		})
	}

	return clients
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// detectEverydayBrowsers checks for standard browser paths on this OS.
func detectEverydayBrowsers() []string {
	var browsers []string
	switch runtime.GOOS {
	case "windows":
		checkPaths := []struct {
			name string
			path string
		}{
			{"Google Chrome", filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")},
			{"Google Chrome (User)", filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe")},
			{"Microsoft Edge", filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe")},
			{"Brave", filepath.Join(os.Getenv("ProgramFiles"), "BraveSoftware", "Brave-Browser", "Application", "brave.exe")},
		}
		for _, b := range checkPaths {
			if fileExists(b.path) {
				browsers = append(browsers, fmt.Sprintf("%s (%s)", b.name, b.path))
			}
		}
	case "darwin":
		checkPaths := []struct {
			name string
			path string
		}{
			{"Google Chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"},
			{"Brave", "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"},
			{"Microsoft Edge", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"},
			{"Arc", "/Applications/Arc.app/Contents/MacOS/Arc"},
		}
		for _, b := range checkPaths {
			if fileExists(b.path) {
				browsers = append(browsers, b.name)
			}
		}
	case "linux":
		for _, bin := range []string{"google-chrome", "chromium", "brave-browser", "microsoft-edge"} {
			if p, err := exec.LookPath(bin); err == nil {
				browsers = append(browsers, fmt.Sprintf("%s (%s)", bin, p))
			}
		}
	}
	return browsers
}

func getSelfExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Abs(exe)
}

func injectOpenWebHands(configPath, exePath string, dryRun bool) (bool, error) {
	dir := filepath.Dir(configPath)
	if !dryRun && !dirExists(dir) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false, fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	data := make(map[string]any)
	if fileExists(configPath) {
		raw, err := os.ReadFile(configPath)
		if err != nil {
			return false, fmt.Errorf("reading %s: %w", configPath, err)
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &data); err != nil {
				return false, fmt.Errorf("parsing JSON in %s: %w", configPath, err)
			}
		}
		// Create backup
		if !dryRun {
			bakPath := fmt.Sprintf("%s.bak-%s", configPath, time.Now().Format("20060102-150405"))
			_ = os.WriteFile(bakPath, raw, 0o644)
		}
	}

	servers, ok := data["mcpServers"].(map[string]any)
	if !ok || servers == nil {
		servers = make(map[string]any)
		data["mcpServers"] = servers
	}

	servers["openwebhands"] = map[string]any{
		"command": exePath,
	}

	if dryRun {
		return true, nil
	}

	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return false, fmt.Errorf("formatting JSON: %w", err)
	}

	if err := os.WriteFile(configPath, out, 0o644); err != nil {
		return false, fmt.Errorf("writing %s: %w", configPath, err)
	}

	return true, nil
}

func runConnect(args []string) {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	printOnly := fs.Bool("print", false, "print the JSON config snippets without writing files")
	all := fs.Bool("all", true, "wire into all detected clients automatically")
	targetClient := fs.String("client", "", "target a specific client (claude-desktop, cursor, windsurf, claude-code, cline, roo-code)")
	fs.Parse(args)
	_ = all

	exe, err := getSelfExecutable()
	if err != nil {
		exe = "openwebhands"
	}

	fmt.Printf("\n✨ %s connect — Clerk-level 1-click agent wiring\n", contracts.ProductName)
	fmt.Printf("Executable: %s\n", exe)
	fmt.Printf("%s\n\n", strings.Repeat("─", 68))

	if *printOnly {
		snippet := map[string]any{
			"mcpServers": map[string]any{
				"openwebhands": map[string]any{
					"command": exe,
				},
			},
		}
		b, _ := json.MarshalIndent(snippet, "", "  ")
		fmt.Println("Paste this into your agent's MCP configuration:")
		fmt.Println(string(b))
		return
	}

	clients := detectClients()
	fmt.Println("🔍 Scanning for local AI agent harnesses:")
	var available []AgentClient
	for _, c := range clients {
		status := "not detected"
		if c.Installed {
			status = "detected"
			available = append(available, c)
		}
		if *targetClient != "" && c.ID != *targetClient {
			continue
		}
		mark := " "
		if c.Installed {
			mark = "✓"
		}
		fmt.Printf("  [%s] %-18s (%s) → %s\n", mark, c.Name, status, c.ConfigPath)
	}
	fmt.Println()

	// Browser detection
	browsers := detectEverydayBrowsers()
	if len(browsers) > 0 {
		fmt.Println("🌐 Everyday Browsers detected on this machine:")
		for _, b := range browsers {
			fmt.Printf("  • %s\n", b)
		}
		fmt.Println("  Tip (OpenCode Browse style): Start Chrome with --remote-debugging-port=9222 to share your logins!")
		fmt.Println()
	}

	if len(available) == 0 && *targetClient == "" {
		fmt.Println("No supported agent harnesses detected in standard paths.")
		fmt.Println("You can print paste-ready config with: openwebhands connect --print")
		return
	}

	// Filter targets
	targets := available
	if *targetClient != "" {
		targets = nil
		for _, c := range clients {
			if c.ID == *targetClient {
				targets = append(targets, c)
			}
		}
	}

	fmt.Printf("Wiring openwebhands into %d agent harness(es)...\n", len(targets))
	for _, t := range targets {
		ok, err := injectOpenWebHands(t.ConfigPath, exe, false)
		if err != nil {
			fmt.Printf("  ❌ %s: %v\n", t.Name, err)
		} else if ok {
			fmt.Printf("  ✅ %-18s → %s (backup created)\n", t.Name, t.ConfigPath)
		}
	}

	fmt.Printf("\n%s\n", strings.Repeat("─", 68))
	fmt.Println("🎉 Connection complete! Open Claude Desktop, Cursor, or Windsurf and try:")
	fmt.Println("   \"Navigate to https://example.com and describe the page\"")
	fmt.Println()
}
