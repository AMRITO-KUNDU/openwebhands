package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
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

	fileMode := os.FileMode(0o600)
	data := make(map[string]any)
	if info, err := os.Stat(configPath); err == nil {
		if info.IsDir() {
			return false, fmt.Errorf("reading %s: path is a directory", configPath)
		}
		fileMode = info.Mode().Perm()
		raw, err := os.ReadFile(configPath)
		if err != nil {
			return false, fmt.Errorf("reading %s: %w", configPath, err)
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &data); err != nil {
				return false, fmt.Errorf("parsing JSON in %s: %w", configPath, err)
			}
			if data == nil {
				data = make(map[string]any)
			}
		}
		if !dryRun {
			bakPath := fmt.Sprintf("%s.bak-%s", configPath, time.Now().Format("20060102-150405"))
			if err := os.WriteFile(bakPath, raw, fileMode); err != nil {
				return false, fmt.Errorf("backing up %s to %s: %w", configPath, bakPath, err)
			}
		}
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("checking %s: %w", configPath, err)
	}

	var servers map[string]any
	if rawServers, exists := data["mcpServers"]; exists {
		if rawServers == nil {
			servers = make(map[string]any)
			data["mcpServers"] = servers
		} else {
			var ok bool
			servers, ok = rawServers.(map[string]any)
			if !ok {
				return false, fmt.Errorf("parsing %s: mcpServers must be an object", configPath)
			}
		}
	} else {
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

	if err := os.WriteFile(configPath, out, fileMode); err != nil {
		return false, fmt.Errorf("writing %s: %w", configPath, err)
	}

	return true, nil
}

func runConnect(args []string) {
	fmt.Fprintln(os.Stderr, "openwebhands connect is now an alias for openwebhands doctor.")
	runDoctor(args)
}
