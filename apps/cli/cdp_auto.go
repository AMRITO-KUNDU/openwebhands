package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

var browserWSPath = regexp.MustCompile(`^/devtools/browser/[A-Za-z0-9_-]+$`)

func chromeDebugRecord() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	var dir string
	switch runtime.GOOS {
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		dir = filepath.Join(local, "Google", "Chrome", "User Data")
	case "darwin":
		dir = filepath.Join(home, "Library", "Application Support", "Google", "Chrome")
	case "linux":
		config, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(config, "google-chrome")
	default:
		return "", fmt.Errorf("automatic Chrome discovery unsupported on this system")
	}
	return filepath.Join(dir, "DevToolsActivePort"), nil
}

func readChromeDebugRecord(path string, requiredPort int) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return "", fmt.Errorf("invalid Chrome debugging record")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return "", err
	}
	if len(data) > 4096 {
		return "", fmt.Errorf("invalid Chrome debugging record")
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		return "", fmt.Errorf("invalid Chrome debugging record")
	}
	port, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	uri := strings.TrimSpace(lines[1])
	if err != nil || port < 1 || port > 65535 || (requiredPort != 0 && port != requiredPort) || !browserWSPath.MatchString(uri) {
		return "", fmt.Errorf("invalid or mismatched Chrome debugging record")
	}
	return fmt.Sprintf("ws://127.0.0.1:%d%s", port, uri), nil
}

func autoChromeEndpoint(requiredPort int) (string, error) {
	path, err := chromeDebugRecord()
	if err == nil {
		if endpoint, e := readChromeDebugRecord(path, requiredPort); e == nil {
			return endpoint, nil
		}
	}
	return "", fmt.Errorf("Chrome debugging connection not available. In your running Chrome open chrome://inspect/#remote-debugging, enable Remote Debugging, then run openwebhands connect auto. Chrome may ask you to Allow.")
}
