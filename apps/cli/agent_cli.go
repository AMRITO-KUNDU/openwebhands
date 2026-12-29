package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

var agentID = regexp.MustCompile(`^[0-9]+-[0-9]+$`)
var treeID = regexp.MustCompile(`(?m)^( *)(\[([0-9]+-[0-9]+)\])`)

func normalizeRef(raw string) (string, error) {
	id := strings.TrimPrefix(strings.Trim(raw, "[]"), "@e")
	if !agentID.MatchString(id) {
		return "", fmt.Errorf("expected a snapshot reference, e.g. @e1-2; run snapshot first")
	}
	return id, nil
}
func displayRefs(tree string) string { return treeID.ReplaceAllString(tree, `${1}[@e${3}]`) }

func runAgentCLI(args []string) error {
	fs := flag.NewFlagSet("openwebhands", flag.ContinueOnError)
	name := os.Getenv("OPENWEBHANDS_SESSION")
	if name == "" {
		name = "default"
	}
	session := fs.String("session", name, "isolated CLI session")
	config := fs.String("config", "", "configuration file")
	headed := fs.Bool("headed", false, "show browser window when starting a session")
	asJSON := fs.Bool("json", false, "machine-readable output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	args = fs.Args()
	if len(args) == 0 {
		return errors.New("choose a command; run openwebhands help")
	}
	command, rest := args[0], args[1:]
	// --json is common after a command, except when it is an actual operand.
	if (command == "snapshot" || command == "get" || command == "close") && len(rest) > 0 && rest[len(rest)-1] == "--json" {
		*asJSON = true
		rest = rest[:len(rest)-1]
	}

	method, path := "GET", ""
	var body any
	imagePath := ""
	snapshotInteractive := false
	switch command {
	case "open", "goto":
		if len(rest) != 1 {
			return fmt.Errorf("usage: openwebhands open <url>")
		}
		target := rest[0]
		if !strings.Contains(target, ":") {
			target = "https://" + target
		}
		u, err := url.Parse(target)
		if err != nil || u.Scheme == "" {
			return fmt.Errorf("invalid URL %q", rest[0])
		}
		method, path = "POST", "/v1/goto"
		body = map[string]any{"url": target}
	case "snapshot":
		sf := flag.NewFlagSet("snapshot", flag.ContinueOnError)
		interactive := sf.Bool("i", false, "action-focused view with headings")
		full := sf.Bool("full", false, "include all passive text")
		filter := sf.String("filter", "", "filter by substring or /regexp/")
		depth := sf.Int("depth", -1, "maximum depth")
		if err := sf.Parse(rest); err != nil {
			return err
		}
		if sf.NArg() != 0 {
			return fmt.Errorf("usage: snapshot [-i] [--full] [--filter TEXT] [--depth N]")
		}
		q := url.Values{}
		if *full {
			q.Set("full", "true")
		}
		if *filter != "" {
			q.Set("filter", *filter)
		}
		if *depth >= 0 {
			q.Set("max_depth", strconv.Itoa(*depth))
		}
		path = "/v1/snapshot?" + q.Encode()
		snapshotInteractive = *interactive
	case "click", "hover", "check", "uncheck", "scroll-to":
		if len(rest) != 1 {
			return fmt.Errorf("usage: openwebhands %s <ref>", command)
		}
		id, err := normalizeRef(rest[0])
		if err != nil {
			return err
		}
		op := command
		if command == "scroll-to" {
			op = "scroll_to"
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"op": op, "id": id}
	case "fill", "type", "select":
		if len(rest) != 2 {
			return fmt.Errorf("usage: openwebhands %s <ref> <value>", command)
		}
		id, err := normalizeRef(rest[0])
		if err != nil {
			return err
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"op": command, "id": id, "value": rest[1]}
	case "press":
		if len(rest) != 1 && len(rest) != 2 {
			return fmt.Errorf("usage: openwebhands press [ref] <key>")
		}
		payload := map[string]any{"op": "press", "value": rest[len(rest)-1]}
		if len(rest) == 2 {
			id, err := normalizeRef(rest[0])
			if err != nil {
				return err
			}
			payload["id"] = id
		}
		method, path = "POST", "/v1/run"
		body = payload
	case "back", "forward", "reload":
		if len(rest) != 0 {
			return fmt.Errorf("usage: openwebhands %s", command)
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"op": command}
	case "scroll":
		if len(rest) < 1 || len(rest) > 2 {
			return fmt.Errorf("usage: openwebhands scroll up|down|left|right [pixels]")
		}
		pixels := 500
		if len(rest) == 2 {
			n, err := strconv.Atoi(rest[1])
			if err != nil || n < 1 || n > 100000 {
				return fmt.Errorf("pixels must be in 1..100000")
			}
			pixels = n
		}
		dx, dy := 0, 0
		switch rest[0] {
		case "up":
			dy = -pixels
		case "down":
			dy = pixels
		case "left":
			dx = -pixels
		case "right":
			dx = pixels
		default:
			return fmt.Errorf("unknown scroll direction")
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"op": "scroll", "dx": dx, "dy": dy}
	case "tab":
		path = "/v1/tabs"
		if len(rest) > 0 && rest[0] != "list" {
			method = "POST"
			switch rest[0] {
			case "new":
				if len(rest) > 2 {
					return fmt.Errorf("usage: tab new [url]")
				}
				payload := map[string]any{"op": "new"}
				if len(rest) == 2 {
					payload["url"] = rest[1]
				}
				body = payload
			case "select", "close":
				if len(rest) > 2 || (rest[0] == "select" && len(rest) != 2) {
					return fmt.Errorf("usage: tab select <id> | tab close [id]")
				}
				payload := map[string]any{"op": rest[0]}
				if len(rest) == 2 {
					payload["id"] = rest[1]
				}
				body = payload
			default:
				return fmt.Errorf("usage: tab list|new|select|close")
			}
		} else if len(rest) > 1 {
			return fmt.Errorf("usage: tab list")
		}
	case "wait":
		if len(rest) == 1 {
			ms, err := strconv.Atoi(rest[0])
			if err != nil || ms < 0 || ms > 120000 {
				return fmt.Errorf("usage: wait <ms> | wait --url <substring>")
			}
			time.Sleep(time.Duration(ms) * time.Millisecond)
			if *asJSON {
				printJSON(map[string]any{"completed": 1})
			} else {
				fmt.Println("OK")
			}
			return nil
		}
		if len(rest) != 2 || rest[0] != "--url" {
			return fmt.Errorf("usage: wait <ms> | wait --url <substring>")
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"op": "wait-url", "value": rest[1]}
	case "get":
		if len(rest) != 1 {
			return fmt.Errorf("usage: openwebhands get text|title|url")
		}
		switch rest[0] {
		case "text":
			path = "/v1/text"
		case "title", "url":
			path = "/v1/page"
		default:
			return fmt.Errorf("unknown get property %q", rest[0])
		}
	case "eval":
		if len(rest) != 1 {
			return fmt.Errorf("usage: openwebhands eval <javascript-expression>")
		}
		method, path = "POST", "/v1/run"
		body = map[string]any{"code": "return (" + rest[0] + ");"}
	case "screenshot":
		sf := flag.NewFlagSet("screenshot", flag.ContinueOnError)
		full := sf.Bool("full", false, "capture the full page")
		if err := sf.Parse(rest); err != nil {
			return err
		}
		if sf.NArg() != 1 {
			return fmt.Errorf("usage: openwebhands screenshot [--full] <path.png>")
		}
		imagePath = sf.Arg(0)
		path = "/v1/screenshot"
		if *full {
			path += "?full_page=true"
		}
	case "close":
		if len(rest) != 0 {
			return fmt.Errorf("usage: openwebhands close")
		}
		method, path = "POST", "/_cli/close"
	default:
		return fmt.Errorf("unknown command %q; run openwebhands help", command)
	}
	dir, err := sessionDir(*session)
	if err != nil {
		return err
	}
	state, ok, err := existingDaemon(dir)
	if err != nil {
		return err
	}
	if !ok {
		if command == "close" {
			if *asJSON {
				fmt.Println(`{"closed":true}`)
			} else {
				fmt.Println("Session already closed")
			}
			return nil
		}
		if command != "open" && command != "goto" {
			return fmt.Errorf("no session is open; run openwebhands open <url>")
		}
		state, err = ensureDaemon(dir, *config, *headed)
		if err != nil {
			return err
		}
	} else if *headed || *config != "" {
		if command == "open" || command == "goto" {
			return fmt.Errorf("session already running; close it before changing launch settings")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 190*time.Second)
	defer cancel()
	data, err := state.call(ctx, method, path, body)
	if err != nil {
		return err
	}
	if command == "close" {
		for i := 0; i < 200; i++ {
			current, e := readDaemon(dir)
			if os.IsNotExist(e) || (e == nil && current.Token != state.Token) {
				if *asJSON {
					fmt.Println(`{"closed":true}`)
				} else {
					fmt.Println("Session closed")
				}
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		return fmt.Errorf("shutdown requested but the session did not finish closing")
	}
	if imagePath != "" {
		if err := os.WriteFile(imagePath, data, 0600); err != nil {
			return err
		}
		if *asJSON {
			printJSON(map[string]any{"path": imagePath})
		} else {
			fmt.Println(imagePath)
		}
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("invalid daemon response: %w", err)
	}
	if command == "snapshot" {
		tree, ok := result["tree"].(string)
		if !ok {
			return fmt.Errorf("daemon returned no snapshot tree")
		}
		if snapshotInteractive {
			tree = openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: `/^\s*(\[[0-9]+-[0-9]+\]|heading:|notice:)/`})
		}
		result["tree"] = displayRefs(tree)
		if !*asJSON {
			fmt.Println(result["tree"])
			return nil
		}
	}
	if *asJSON {
		printJSON(result)
		return nil
	}
	switch command {
	case "open", "goto":
		fmt.Printf("%s\n%s\n", result["title"], result["url"])
	case "get":
		if value, ok := result[rest[0]]; ok {
			fmt.Println(value)
		} else {
			return fmt.Errorf("daemon returned no %s", rest[0])
		}
	case "eval":
		printJSON(result["value"])
	case "tab":
		tabs, ok := result["tabs"].([]any)
		if !ok {
			return fmt.Errorf("daemon returned no tabs")
		}
		for _, item := range tabs {
			tab, ok := item.(map[string]any)
			if !ok {
				continue
			}
			marker := " "
			if tab["active"] == true {
				marker = "*"
			}
			fmt.Printf("%s %s  %s  %s\n", marker, tab["id"], tab["title"], tab["url"])
		}
	default:
		if result["completed"] != float64(1) {
			return fmt.Errorf("action did not complete")
		}
		fmt.Println("OK")
	}
	return nil
}
func printJSON(value any) {
	data, err := json.Marshal(value)
	if err != nil {
		fmt.Println("null")
		return
	}
	fmt.Println(string(data))
}
