package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"openwebhands/contracts"
)

// runDoctor keeps the process-facing command thin so the diagnosis and prompt
// behavior can be tested without launching a browser or exiting the test process.
func runDoctor(args []string) {
	if err := runDoctorWithIO(args, os.Stdin, os.Stdout, os.Stderr, stdinIsTerminal(os.Stdin)); err != nil {
		fmt.Fprintf(os.Stderr, "doctor: %v\n", err)
		os.Exit(1)
	}
}

func stdinIsTerminal(in *os.File) bool {
	info, err := in.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func askYesNo(in io.Reader, out io.Writer, question string) (bool, error) {
	reader := bufio.NewReader(in)
	for {
		fmt.Fprintf(out, "%s [y/N] ", question)
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return false, err
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y":
			return true, nil
		case "n", "":
			return false, nil
		default:
			fmt.Fprintln(out, "Please answer y or n.")
			if err == io.EOF {
				return false, nil
			}
		}
	}
}

func openWebHandsConfigured(configPath, executable string) (bool, error) {
	raw, err := os.ReadFile(configPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading %s: %w", configPath, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return false, nil
	}

	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, fmt.Errorf("parsing JSON in %s: %w", configPath, err)
	}
	serversJSON, exists := root["mcpServers"]
	if !exists || bytes.Equal(bytes.TrimSpace(serversJSON), []byte("null")) {
		return false, nil
	}
	var servers map[string]json.RawMessage
	if err := json.Unmarshal(serversJSON, &servers); err != nil {
		return false, fmt.Errorf("parsing mcpServers in %s: %w", configPath, err)
	}
	if servers == nil {
		return false, nil
	}
	entryJSON, configured := servers["openwebhands"]
	if !configured {
		return false, nil
	}
	var entry map[string]json.RawMessage
	if err := json.Unmarshal(entryJSON, &entry); err != nil || entry == nil {
		return false, nil
	}
	urlJSON, hasURL := entry["url"]
	if hasURL {
		var url string
		if err := json.Unmarshal(urlJSON, &url); err == nil && strings.TrimSpace(url) != "" {
			return true, nil
		}
	}
	commandJSON, hasCommand := entry["command"]
	if !hasCommand {
		return false, nil
	}
	var command string
	if err := json.Unmarshal(commandJSON, &command); err != nil || strings.TrimSpace(command) == "" {
		return false, nil
	}
	return command == executable, nil
}

func runDoctorWithIO(args []string, in io.Reader, out, errOut io.Writer, interactive bool) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: openwebhands doctor [--config PATH] [--browser] [--client ID] [--print] [--yes]")
		fmt.Fprintln(errOut, "Diagnose local setup. Client configuration is changed only after a y/n confirmation.")
	}
	configPath := fs.String("config", "", "path to config file (default config.yaml if present)")
	checkBrowser := fs.Bool("browser", false, "launch/check the browser and open a disposable about:blank tab")
	targetClient := fs.String("client", "", "inspect one client: claude-desktop, cursor, windsurf, claude-code, cline, roo-code")
	printOnly := fs.Bool("print", false, "print the MCP configuration snippet without changing files")
	yes := fs.Bool("yes", false, "approve the listed local agent-config changes without prompting")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	exe, err := getSelfExecutable()
	if err != nil {
		exe = "openwebhands"
	}
	if *printOnly {
		snippet := map[string]any{
			"mcpServers": map[string]any{
				"openwebhands": map[string]any{"command": exe},
			},
		}
		b, err := json.MarshalIndent(snippet, "", "  ")
		if err != nil {
			return fmt.Errorf("formatting configuration snippet: %w", err)
		}
		fmt.Fprintln(out, "Paste this into your agent's MCP configuration:")
		fmt.Fprintln(out, string(b))
		return nil
	}

	fmt.Fprintf(out, "%s doctor\n", contracts.ProductName)
	var failures []error
	cfg, configErr := loadConfig(*configPath)
	if configErr != nil {
		fmt.Fprintf(out, "[FAIL] Configuration: %v\n", configErr)
		failures = append(failures, fmt.Errorf("configuration: %w", configErr))
	} else {
		fmt.Fprintln(out, "[PASS] Configuration is valid")
		fmt.Fprintf(out, "[INFO] Browser mode: %s\n", cfg.Mode)
	}

	if *checkBrowser {
		if configErr != nil {
			fmt.Fprintln(out, "[SKIP] Browser check requires a valid configuration")
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			err := probeBrowser(ctx, cfg)
			cancel()
			if err != nil {
				fmt.Fprintf(out, "[FAIL] Browser check: %v\n", err)
				failures = append(failures, fmt.Errorf("browser check: %w", err))
			} else {
				fmt.Fprintln(out, "[PASS] Browser opened and closed a disposable about:blank tab")
			}
		}
	} else {
		fmt.Fprintln(out, "[SKIP] Browser connection was not tested; use --browser to test it")
	}

	clients := detectClients()
	if *targetClient != "" {
		var selected *AgentClient
		for i := range clients {
			if clients[i].ID == *targetClient {
				selected = &clients[i]
				break
			}
		}
		if selected == nil {
			return fmt.Errorf("unknown client %q; supported clients: claude-desktop, cursor, windsurf, claude-code, cline, roo-code", *targetClient)
		}
		clients = []AgentClient{*selected}
	} else {
		var detected []AgentClient
		for _, client := range clients {
			if client.Installed {
				detected = append(detected, client)
			}
		}
		clients = detected
	}

	var needsSetup []AgentClient
	for _, client := range clients {
		configured, checkErr := openWebHandsConfigured(client.ConfigPath, exe)
		switch {
		case checkErr != nil:
			fmt.Fprintf(out, "[FAIL] %s configuration: %v\n", client.Name, checkErr)
			failures = append(failures, fmt.Errorf("%s configuration: %w", client.Name, checkErr))
		case configured:
			fmt.Fprintf(out, "[PASS] %s already has an OpenWebHands MCP entry\n", client.Name)
		default:
			fmt.Fprintf(out, "[WARN] %s is not configured (%s)\n", client.Name, client.ConfigPath)
			needsSetup = append(needsSetup, client)
		}
	}
	if len(clients) == 0 {
		fmt.Fprintln(out, "[INFO] No supported agent clients were detected in their standard locations")
		fmt.Fprintln(out, "Use --client ID to prepare one client, or --print to copy the MCP snippet")
	}

	if len(needsSetup) > 0 {
		fmt.Fprintln(out, "\nLocal files that would change:")
		for _, client := range needsSetup {
			fmt.Fprintf(out, "  %s: %s\n", client.Name, client.ConfigPath)
		}

		approved := *yes
		if !approved && interactive {
			approved, err = askYesNo(in, out, "Add or update OpenWebHands in these agent configurations?")
			if err != nil {
				return fmt.Errorf("reading confirmation: %w", err)
			}
		}

		if !approved {
			if interactive {
				fmt.Fprintln(out, "No changes made.")
			} else {
				fmt.Fprintln(out, "No changes made. Run this command in a terminal and answer y, or rerun with --yes to approve.")
			}
		} else {
			for _, client := range needsSetup {
				if _, err := injectOpenWebHands(client.ConfigPath, exe, false); err != nil {
					fmt.Fprintf(out, "[FAIL] %s: %v\n", client.Name, err)
					failures = append(failures, fmt.Errorf("configure %s: %w", client.Name, err))
					continue
				}
				fmt.Fprintf(out, "[PASS] Configured %s\n", client.Name)
			}
			fmt.Fprintln(out, "Restart the agent client to load the new MCP configuration.")
		}
	}

	return errors.Join(failures...)
}
