package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var agentID = regexp.MustCompile(`^[0-9]+-[0-9]+$`)
var shortAgentID = regexp.MustCompile(`^e[0-9]+$`)
var cliTabID = regexp.MustCompile(`^t[0-9]+$`)
var internalNode = regexp.MustCompile(`(?:node|bound):[A-Za-z0-9_-]+`)

func displayRef(id string) string {
	if i := strings.LastIndex(id, "-"); i >= 0 {
		return "e" + id[i+1:]
	}
	return strings.TrimPrefix(id, "@")
}

type cliFlags struct {
	session, config, cdpEndpoint  string
	headed, json, observe         bool
	expect                        openwebhands.AgentExpectation
	observeFilter                 string
	observeContext, observeWaitMS int
}

func parseGlobal(args []string) (cliFlags, []string, error) {
	f := cliFlags{session: os.Getenv("OPENWEBHANDS_SESSION"), observeContext: 4, observeWaitMS: 10000}
	if f.session == "" {
		f.session = "default"
	}
	if v := os.Getenv("OPENWEBHANDS_JSON"); v == "1" || v == "true" {
		f.json = true
	}
	if v := os.Getenv("OPENWEBHANDS_OBSERVE"); v == "1" || v == "true" {
		f.observe = true
	}
	out := []string{}
	observationOptions := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			out = append(out, args[i:]...)
			break
		}
		key, val, eq := strings.Cut(a, "=")
		switch key {
		case "--session", "--config", "--cdp", "--expect-text", "--expect-url", "--observe-filter", "--observe-context", "--observe-wait-ms":
			if !eq {
				if i+1 >= len(args) {
					return f, nil, fmt.Errorf("%s requires a value", key)
				}
				i++
				val = args[i]
			}
			if key == "--session" {
				f.session = val
			} else if key == "--cdp" {
				f.cdpEndpoint = val
			} else if key == "--observe-filter" {
				if strings.TrimSpace(val) == "" {
					return f, nil, fmt.Errorf("--observe-filter requires nonempty text")
				}
				f.observeFilter = val
			} else if key == "--observe-context" || key == "--observe-wait-ms" {
				observationOptions = true
				n, e := strconv.Atoi(val)
				max := 12
				if key == "--observe-wait-ms" {
					max = 30000
				}
				if e != nil || n < 0 || n > max {
					return f, nil, fmt.Errorf("%s requires integer 0..%d", key, max)
				}
				if key == "--observe-context" {
					f.observeContext = n
				} else {
					f.observeWaitMS = n
				}
			} else if key == "--expect-text" {
				if strings.TrimSpace(val) == "" {
					return f, nil, fmt.Errorf("--expect-text requires nonempty text")
				}
				f.expect.Text = val
			} else if key == "--expect-url" {
				if strings.TrimSpace(val) == "" {
					return f, nil, fmt.Errorf("--expect-url requires a nonempty substring")
				}
				f.expect.URLContains = val
			} else {
				f.config = val
			}
		case "--headed", "--json", "--observe":
			b := true
			if eq {
				var err error
				b, err = strconv.ParseBool(val)
				if err != nil {
					return f, nil, fmt.Errorf("%s expects true or false", key)
				}
			} else if i+1 < len(args) && (args[i+1] == "true" || args[i+1] == "false") {
				i++
				b = args[i] == "true"
			}
			if key == "--headed" {
				f.headed = b
			} else if key == "--observe" {
				f.observe = b
			} else {
				f.json = b
			}
		default:
			out = append(out, a)
		}
	}
	if observationOptions && f.observeFilter == "" {
		return f, nil, fmt.Errorf("--observe-context and --observe-wait-ms require --observe-filter")
	}
	if f.observeFilter != "" {
		f.observe = true
	}
	return f, out, nil
}
func wantsJSON(args []string) bool {
	for i, a := range args {
		if a == "--" {
			break
		}
		if a == "--json" {
			return i+1 >= len(args) || args[i+1] != "false"
		}
		if a == "--json=true" {
			return true
		}
		if a == "--json=false" {
			return false
		}
	}
	v := os.Getenv("OPENWEBHANDS_JSON")
	return v == "1" || v == "true"
}
func cliErrorCode(err error) string {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "stale") || strings.Contains(msg, "call snapshot") || strings.Contains(msg, "take a snapshot"):
		return "stale_ref"
	case strings.Contains(msg, "ambiguous"):
		return "ambiguous_selector"
	case strings.Contains(msg, "disabled"):
		return "disabled"
	case strings.Contains(msg, "covered") || strings.Contains(msg, "obstruct"):
		return "not_interactable"
	case strings.Contains(msg, "not visible") || strings.Contains(msg, "hidden"):
		return "not_visible"
	case strings.Contains(msg, "navigation error"):
		return "navigation_error"
	case strings.Contains(msg, "no matching element") || strings.Contains(msg, "no element") || strings.Contains(msg, "not found"):
		return "not_found"
	case strings.Contains(msg, "timed out") || strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline"):
		return "timeout"
	case strings.Contains(msg, "code mode") || strings.Contains(msg, "unauthorized"):
		return "policy_denied"
	case strings.Contains(msg, "usage") || strings.Contains(msg, "unknown command") || strings.Contains(msg, "flag") || strings.Contains(msg, "invalid"):
		return "invalid_argument"
	default:
		return "action_failed"
	}
}
func cleanError(err error) string {
	return internalNode.ReplaceAllString(err.Error(), "<element reference>")
}
func printCLIError(err error, jsonOutput bool) {
	if jsonOutput {
		printJSON(map[string]any{"success": false, "error": cleanError(err), "code": cliErrorCode(err)})
	} else {
		fmt.Fprintln(os.Stderr, "error:", cleanError(err))
	}
}
func targetOperand(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	ref := strings.Trim(raw, "[]")
	if strings.HasPrefix(ref, "@e") {
		id := strings.TrimPrefix(ref, "@")
		if shortAgentID.MatchString(id) || agentID.MatchString(strings.TrimPrefix(id, "e")) {
			return map[string]any{"id": id}, nil
		}
		return nil, fmt.Errorf("invalid snapshot reference %q", raw)
	}
	if shortAgentID.MatchString(ref) || agentID.MatchString(ref) {
		return map[string]any{"id": ref}, nil
	}
	if raw == "" {
		return nil, fmt.Errorf("a selector or reference is required")
	}
	return map[string]any{"selector": raw, "kind": "css"}, nil
}
func targetURL(raw string) string {
	if raw == "" {
		return "about:blank"
	}
	if !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "about:") && !strings.HasPrefix(raw, "data:") && !strings.HasPrefix(raw, "file:") && !strings.HasPrefix(raw, "blob:") {
		return "https://" + raw
	}
	return raw
}
func flagset(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}
func removeBoundary(args []string) []string {
	for i, a := range args {
		if a == "--" {
			return append(append([]string{}, args[:i]...), args[i+1:]...)
		}
	}
	return args
}
func splitOwnOptions(args []string, known map[string]bool) (opts map[string]string, pos []string, err error) {
	opts = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		k, v, eq := strings.Cut(a, "=")
		if takes, ok := known[k]; ok {
			if takes && !eq {
				if i+1 >= len(args) {
					return nil, nil, fmt.Errorf("%s requires a value", k)
				}
				i++
				v = args[i]
			}
			if !takes {
				v = "true"
			}
			opts[k] = v
		} else if strings.HasPrefix(a, "--") {
			return nil, nil, fmt.Errorf("unknown flag %s", a)
		} else {
			pos = append(pos, a)
		}
	}
	return
}

func sessionInventory(name string) ([]map[string]any, error) {
	dir, err := sessionDir(name)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(dir)
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	sessions := []map[string]any{}
	for _, entry := range entries {
		if !entry.IsDir() || !sessionName.MatchString(entry.Name()) {
			continue
		}
		target := filepath.Join(root, entry.Name())
		_, active, err := existingDaemon(target)
		if err != nil {
			return nil, err
		}
		if active {
			sessions = append(sessions, map[string]any{"name": entry.Name(), "active": true})
		}
	}
	return sessions, nil
}
func closeAllSessions(name string) error {
	dir, err := sessionDir(name)
	if err != nil {
		return err
	}
	root := filepath.Dir(dir)
	list, err := sessionInventory(name)
	if err != nil {
		return err
	}
	for _, item := range list {
		target := filepath.Join(root, item["name"].(string))
		state, ok, err := existingDaemon(target)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		_, err = state.call(ctx, "POST", "/_cli/close", nil)
		cancel()
		if err != nil {
			return err
		}
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			current, e := readDaemon(target)
			if os.IsNotExist(e) || (e == nil && current.Token != state.Token) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if current, e := readDaemon(target); e == nil && current.Token == state.Token {
			return fmt.Errorf("session %s did not finish closing", item["name"])
		}
	}
	return nil
}

func runAgentCLI(args []string) error {
	flags, args, err := parseGlobal(args)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return errors.New("choose a command; run openwebhands help")
	}
	command, rest := args[0], args[1:]
	hasExpectation := flags.expect.Text != "" || flags.expect.URLContains != ""
	if hasExpectation || command == "verify" {
		if err := flags.expect.Validate(); err != nil {
			return err
		}
	}
	switch command {
	case "goto", "navigate":
		command = "open"
	case "quit", "exit":
		command = "close"
	case "scrollintoview":
		command = "scroll-to"
	case "key":
		command = "press"
	}
	if command == "help" || command == "--help" || command == "-h" {
		printHelp()
		return nil
	}
	if command == "plugin" || command == "plugins" {
		inventory := openwebhands.BuiltinPlugins()
		if len(rest) == 0 || (len(rest) == 1 && rest[0] == "list") {
			if flags.json {
				printJSON(map[string]any{"success": true, "data": map[string]any{"plugins": inventory}})
			} else {
				for _, v := range inventory {
					fmt.Println(v.Name + ": " + strings.Join(v.Provides, ", "))
				}
			}
			return nil
		}
		if len(rest) == 2 && rest[0] == "show" {
			for _, v := range inventory {
				if v.Name == rest[1] {
					if flags.json {
						printJSON(map[string]any{"success": true, "data": v})
					} else {
						fmt.Println(v.Name + ": " + strings.Join(v.Provides, ", "))
					}
					return nil
				}
			}
			return fmt.Errorf("plugin not found")
		}
		return fmt.Errorf("usage: plugin list | plugin show <name>; plugins are compiled, not downloaded at runtime")
	}
	if command == "batch" {
		return runBatch(flags, rest)
	}
	if command == "session" {
		if len(rest) == 0 {
			if flags.json {
				printJSON(map[string]any{"success": true, "data": map[string]any{"session": flags.session}})
			} else {
				fmt.Println(flags.session)
			}
			return nil
		}
		if len(rest) != 1 || (rest[0] != "list" && rest[0] != "info") {
			return fmt.Errorf("usage: session [list|info]")
		}
		if rest[0] == "list" {
			sessions, err := sessionInventory(flags.session)
			if err != nil {
				return err
			}
			if flags.json {
				printJSON(map[string]any{"success": true, "data": map[string]any{"sessions": sessions}})
			} else if len(sessions) == 0 {
				fmt.Println("No active sessions")
			} else {
				for _, entry := range sessions {
					fmt.Println(entry["name"])
				}
			}
		} else {
			dir, err := sessionDir(flags.session)
			if err != nil {
				return err
			}
			_, active, err := existingDaemon(dir)
			if err != nil {
				return err
			}
			data := map[string]any{"session": flags.session, "active": active}
			if flags.json {
				printJSON(map[string]any{"success": true, "data": data})
			} else {
				fmt.Printf("Session: %s\nActive: %t\n", flags.session, active)
			}
		}
		return nil
	}
	if command == "close" && len(rest) == 1 && rest[0] == "--all" {
		if err := closeAllSessions(flags.session); err != nil {
			return err
		}
		if flags.json {
			printJSON(map[string]any{"success": true, "data": map[string]any{"closed": true}})
		} else {
			fmt.Println("All sessions closed")
		}
		return nil
	}

	method, path := "GET", ""
	var body any
	imagePath := ""
	fileOutput := false
	privateStatePath := ""
	conditionalScreenshot := false
	diagnosticPath := ""
	switch command {
	case "verify":
		if len(removeBoundary(rest)) != 0 {
			return fmt.Errorf("usage: verify --expect-text TEXT or --expect-url PART")
		}
		method, path = "POST", "/v1/verify"
		body = map[string]any{"expect": flags.expect}
	case "connect":
		rest = removeBoundary(rest)
		if len(rest) > 2 || flags.cdpEndpoint != "" {
			return fmt.Errorf("usage: connect [auto|port|loopback CDP url] [page-url]")
		}
		flags.cdpEndpoint = "auto"
		if len(rest) >= 1 {
			flags.cdpEndpoint = rest[0]
		}
		method, path = "GET", "/v1/page"
		if len(rest) == 2 {
			method, path = "POST", "/v1/tabs"
			body = map[string]any{"op": "new", "url": targetURL(rest[1])}
		}
	case "open":
		rest = removeBoundary(rest)
		if len(rest) > 1 {
			return fmt.Errorf("usage: openwebhands open [url]")
		}
		target := "about:blank"
		if len(rest) == 1 {
			target = targetURL(rest[0])
		}
		u, e := url.Parse(target)
		if e != nil || u.Scheme == "" {
			return fmt.Errorf("invalid URL")
		}
		method, path = "POST", "/v1/goto"
		body = map[string]any{"url": target}
	case "diff":
		if len(rest) != 1 || rest[0] != "snapshot" {
			return fmt.Errorf("usage: diff snapshot")
		}
		path = "/v1/snapshot?diff=true"
		command = "snapshot"
	case "snapshot":
		sf := flagset("snapshot")
		interactive := sf.Bool("i", false, "interactive")
		sf.BoolVar(interactive, "interactive", false, "interactive")
		full := sf.Bool("full", false, "full")
		compact := sf.Bool("c", false, "compact")
		sf.BoolVar(compact, "compact", false, "compact")
		depth := sf.Int("d", -1, "depth")
		sf.IntVar(depth, "depth", -1, "depth")
		scope := sf.String("s", "", "selector")
		sf.StringVar(scope, "selector", "", "selector")
		filter := sf.String("filter", "", "text filter")
		contextLines := sf.Int("context", 0, "semantic context; nearby lines if no item/form boundary (0-12)")
		waitMS := sf.Int("wait-ms", 0, "wait for the filter to match (0-30000)")
		delta := sf.Bool("delta", false, "structural delta")
		if err := sf.Parse(rest); err != nil {
			return err
		}
		if sf.NArg() != 0 || *contextLines < 0 || *contextLines > 12 || (*contextLines > 0 && *filter == "") || *waitMS < 0 || *waitMS > 30000 || (*waitMS > 0 && *filter == "") {
			return fmt.Errorf("usage: snapshot [-i] [-c] [-d N] [-s CSS] [--filter TEXT --context 0..12 --wait-ms 0..30000] [--delta] [--full]")
		}
		q := url.Values{}
		if *interactive {
			q.Set("interactive", "true")
		}
		if *full && !*delta {
			q.Set("full", "true")
		}
		if *compact {
			q.Set("compact", "true")
		}
		if *depth >= 0 {
			q.Set("max_depth", strconv.Itoa(*depth))
		}
		if *scope != "" {
			q.Set("selector", *scope)
		}
		if *filter != "" {
			q.Set("filter", *filter)
			if *contextLines > 0 {
				q.Set("context", strconv.Itoa(*contextLines))
			}
			if *waitMS > 0 {
				q.Set("wait_ms", strconv.Itoa(*waitMS))
			}
		}
		if *delta {
			q.Set("delta", "true")
			if *full {
				q.Set("force_full", "true")
			}
		}
		path = "/v1/snapshot?" + q.Encode()
	case "click", "dblclick", "focus", "hover", "check", "uncheck", "scroll-to":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--button": true})
		if e != nil {
			return e
		}
		if len(pos) != 1 {
			return fmt.Errorf("usage: openwebhands %s <selector|ref>", command)
		}
		p, e := targetOperand(pos[0])
		if e != nil {
			return e
		}
		op := command
		if op == "scroll-to" {
			op = "scroll_to"
		}
		p["op"] = op
		if b := opts["--button"]; b != "" {
			p["button"] = b
		}
		method, path, body = "POST", "/v1/run", p
	case "fill", "type", "select":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--by": true})
		if e != nil {
			return e
		}
		if len(pos) < 2 || (command != "select" && len(pos) != 2) {
			return fmt.Errorf("usage: %s <selector|ref> <value>", command)
		}
		p, e := targetOperand(pos[0])
		if e != nil {
			return e
		}
		p["op"] = command
		p["value"] = pos[1]
		if command == "select" {
			by := opts["--by"]
			if by == "" {
				by = "auto"
			}
			if by != "auto" && by != "value" && by != "label" {
				return fmt.Errorf("invalid select --by option")
			}
			p["by"] = by
			p["values"] = pos[1:]
		}
		method, path, body = "POST", "/v1/run", p
	case "press":
		rest = removeBoundary(rest)
		if len(rest) != 1 && len(rest) != 2 {
			return fmt.Errorf("usage: press [selector|ref] <key>")
		}
		p := map[string]any{"op": "press", "value": rest[len(rest)-1]}
		if len(rest) == 2 {
			t, e := targetOperand(rest[0])
			if e != nil {
				return e
			}
			for k, v := range t {
				p[k] = v
			}
		}
		method, path, body = "POST", "/v1/run", p
	case "keyboard":
		rest = removeBoundary(rest)
		if len(rest) != 2 || (rest[0] != "type" && rest[0] != "inserttext") {
			return fmt.Errorf("usage: keyboard type|inserttext <text>")
		}
		method, path, body = "POST", "/v1/run", map[string]any{"op": "keyboard-type", "value": rest[1]}
	case "back", "forward", "reload":
		if len(rest) != 0 {
			return fmt.Errorf("usage: %s", command)
		}
		method, path, body = "POST", "/v1/run", map[string]any{"op": command}
	case "scroll":
		if len(rest) < 1 || len(rest) > 2 {
			return fmt.Errorf("usage: scroll up|down|left|right [pixels]")
		}
		pixels := 500
		if len(rest) == 2 {
			v, e := strconv.Atoi(rest[1])
			if e != nil || v < 1 || v > 100000 {
				return fmt.Errorf("pixels must be in 1..100000")
			}
			pixels = v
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
		method, path, body = "POST", "/v1/run", map[string]any{"op": "scroll", "dx": dx, "dy": dy}
	case "get", "is":
		rest = removeBoundary(rest)
		if len(rest) == 0 {
			return fmt.Errorf("usage: %s <property> [selector|ref]", command)
		}
		prop := rest[0]
		if command == "get" && (prop == "title" || prop == "url") {
			if len(rest) != 1 {
				return fmt.Errorf("usage: get title|url")
			}
			method, path, body = "POST", "/_cli/advanced", map[string]any{"group": "frame-meta"}
			break
		}
		if command == "get" && prop == "cdp-url" {
			if len(rest) != 1 {
				return fmt.Errorf("usage: get cdp-url")
			}
			method, path, body = "POST", "/_cli/advanced", map[string]any{"group": "cdp-url"}
			break
		}
		p := map[string]any{"property": prop}
		if command == "get" && prop == "text" && len(rest) == 1 {
			path = "/v1/inspect"
			method = "POST"
			body = p
			break
		}
		if len(rest) < 2 || len(rest) > 3 {
			return fmt.Errorf("usage: %s <property> <selector|ref> [attribute]", command)
		}
		t, e := targetOperand(rest[1])
		if e != nil {
			return e
		}
		for k, v := range t {
			p[k] = v
		}
		if prop == "attr" {
			if len(rest) != 3 {
				return fmt.Errorf("get attr <selector> <name>")
			}
			p["attribute"] = rest[2]
		} else if len(rest) != 2 {
			return fmt.Errorf("unexpected property argument")
		}
		method, path, body = "POST", "/v1/inspect", p
	case "find":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--name": true})
		if e != nil {
			return e
		}
		if len(pos) < 3 {
			return fmt.Errorf("usage: find role|text|label|placeholder|alt|title|testid|first|last|nth <value> <action> [text]")
		}
		kind, value, op := pos[0], pos[1], pos[2]
		tail := pos[3:]
		p := map[string]any{"kind": kind, "selector": value, "name": opts["--name"]}
		if kind == "nth" {
			if len(pos) < 4 {
				return fmt.Errorf("find nth <index> <selector> <action>")
			}
			idx, e := strconv.Atoi(value)
			if e != nil || idx < 0 {
				return fmt.Errorf("invalid nth index")
			}
			p["index"] = idx
			p["selector"] = pos[2]
			op = pos[3]
			tail = pos[4:]
		}
		if op == "text" || op == "html" || op == "value" || op == "count" || op == "visible" || op == "enabled" || op == "checked" {
			p["property"] = op
			method, path, body = "POST", "/v1/inspect", p
			break
		}
		p["op"] = op
		if len(tail) > 0 {
			p["value"] = tail[0]
		}
		method, path, body = "POST", "/v1/run", p
	case "tab":
		path = "/v1/tabs"
		if len(rest) > 0 && rest[0] != "list" {
			method = "POST"
			action := rest[0]
			switch action {
			case "new":
				if len(rest) > 2 {
					return fmt.Errorf("usage: tab new [url]")
				}
				p := map[string]any{"op": "new"}
				if len(rest) == 2 {
					p["url"] = targetURL(rest[1])
				}
				body = p
			case "select", "close":
				if len(rest) > 2 || (action == "select" && len(rest) != 2) {
					return fmt.Errorf("usage: tab select <id> | tab close [id]")
				}
				p := map[string]any{"op": action}
				if len(rest) == 2 {
					p["id"] = normalizeTabID(rest[1])
				}
				body = p
			default:
				if len(rest) != 1 {
					return fmt.Errorf("usage: tab list|new|select|close|<index>")
				}
				if _, e := strconv.Atoi(action); e != nil && !cliTabID.MatchString(action) && !strings.HasPrefix(action, "tab-") {
					return fmt.Errorf("unknown tab operation")
				}
				body = map[string]any{"op": "select", "id": normalizeTabID(action)}
			}
		} else if len(rest) > 1 {
			return fmt.Errorf("usage: tab list")
		}
	case "wait":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--url": true, "--text": true, "--timeout": true, "--fn": true, "--load": true})
		if e != nil {
			return e
		}
		timeout := 25000
		if v := opts["--timeout"]; v != "" {
			timeout, e = strconv.Atoi(v)
			if e != nil || timeout < 1 || timeout > 120000 {
				return fmt.Errorf("invalid wait timeout")
			}
		}
		if opts["--fn"] != "" || opts["--load"] != "" {
			if len(pos) > 0 || opts["--url"] != "" || opts["--text"] != "" || (opts["--fn"] != "" && opts["--load"] != "") {
				return fmt.Errorf("choose one wait condition")
			}
			group, value := "wait-fn", opts["--fn"]
			if value == "" {
				group, value = "wait-load", opts["--load"]
			}
			method, path, body = "POST", "/_cli/advanced", map[string]any{"group": group, "args": []string{value}, "options": opts}
			break
		}
		p := map[string]any{"timeout_ms": timeout}
		if v := opts["--url"]; v != "" {
			p["op"] = "wait-url"
			p["value"] = v
		} else if v := opts["--text"]; v != "" {
			p["op"] = "wait-text"
			p["value"] = v
		} else if len(pos) == 1 {
			if ms, e := strconv.Atoi(pos[0]); e == nil {
				if ms < 0 || ms > 120000 {
					return fmt.Errorf("invalid wait duration")
				}
				time.Sleep(time.Duration(ms) * time.Millisecond)
				if flags.json {
					printJSON(map[string]any{"success": true, "data": map[string]any{"completed": 1}})
				} else {
					fmt.Println("OK")
				}
				return nil
			}
			t, e := targetOperand(pos[0])
			if e != nil {
				return e
			}
			for k, v := range t {
				p[k] = v
			}
			p["op"] = "wait-selector"
		} else {
			return fmt.Errorf("usage: wait <ms|selector> | wait --url <pattern> | wait --text <text>")
		}
		method, path, body = "POST", "/v1/run", p
	case "trace", "profiler":
		rest = removeBoundary(rest)
		if len(rest) == 0 || len(rest) > 2 || (rest[0] != "start" && rest[0] != "stop") || (rest[0] == "start" && len(rest) != 1) {
			return fmt.Errorf("usage: %s start | %s stop [path]", command, command)
		}
		if rest[0] == "stop" {
			diagnosticPath = command + ".json"
			if len(rest) == 2 {
				diagnosticPath = rest[1]
			}
		}
		method, path, body = "POST", "/_cli/advanced", map[string]any{"group": command, "args": rest[:1]}
	case "state":
		rest = removeBoundary(rest)
		if len(rest) != 2 || (rest[0] != "save" && rest[0] != "load") {
			return fmt.Errorf("usage: state save|load <path>")
		}
		if rest[0] == "save" {
			privateStatePath = rest[1]
			method, path, body = "POST", "/_cli/advanced", map[string]any{"group": "state-save"}
		} else {
			f, e := os.Open(rest[1])
			if e != nil {
				return e
			}
			raw, e := io.ReadAll(io.LimitReader(f, (1<<20)+1))
			f.Close()
			if e != nil {
				return e
			}
			if len(raw) > 1<<20 || !json.Valid(raw) {
				return fmt.Errorf("invalid state file or exceeds 1 MiB")
			}
			method, path, body = "POST", "/_cli/advanced", map[string]any{"group": "state-load", "args": []string{string(raw)}}
		}
	case "set", "cookies", "storage", "console", "errors", "network", "mouse", "keydown", "keyup", "highlight", "frame":
		known := map[string]bool{}
		switch command {
		case "cookies":
			known = map[string]bool{"--url": true, "--domain": true, "--path": true, "--same-site": true, "--expires": true, "--secure": false, "--http-only": false}
		case "console", "errors", "network":
			known = map[string]bool{"--clear": false}
			if command == "network" {
				known["--filter"] = true
				known["--abort"] = false
				known["--body"] = true
				known["--allow-origin"] = true
				known["--resource-type"] = true
			}
		}
		opts, pos, e := splitOwnOptions(rest, known)
		if e != nil {
			return e
		}
		p := map[string]any{"group": command, "args": pos, "options": opts}
		if command == "highlight" || (command == "frame" && len(pos) == 1 && pos[0] != "main") {
			if len(pos) != 1 {
				return fmt.Errorf("usage: highlight <selector|ref>")
			}
			target, e := targetOperand(pos[0])
			if e != nil {
				return e
			}
			p["target"] = target
		}
		method, path, body = "POST", "/_cli/advanced", p
	case "read":
		options, pos, e := splitOwnOptions(rest, map[string]bool{"--format": true, "--markdown": false, "--main": false})
		if e != nil {
			return e
		}
		if len(pos) > 1 {
			return fmt.Errorf("usage: read [url] [--format text|markdown] [--main]")
		}
		format := options["--format"]
		if options["--markdown"] != "" {
			if format != "" && format != "markdown" {
				return fmt.Errorf("conflicting read formats")
			}
			format = "markdown"
		}
		if format != "" && format != "text" && format != "markdown" {
			return fmt.Errorf("read format must be text or markdown")
		}
		rest = pos
		payload := map[string]any{"format": format, "main": options["--main"] != ""}
		if len(pos) == 1 {
			payload["url"] = targetURL(pos[0])
		}
		method, path, body = "POST", "/v1/read", payload
	case "download":
		rest = removeBoundary(rest)
		if len(rest) != 2 {
			return fmt.Errorf("usage: download <selector|ref> <path>")
		}
		target, e := targetOperand(rest[0])
		if e != nil {
			return e
		}
		method, path, body = "POST", "/v1/download", target
		fileOutput = true
		imagePath = rest[1]
	case "drag":
		rest = removeBoundary(rest)
		if len(rest) != 2 {
			return fmt.Errorf("usage: drag <source> <destination>")
		}
		src, e := targetOperand(rest[0])
		if e != nil {
			return e
		}
		dst, e := targetOperand(rest[1])
		if e != nil {
			return e
		}
		method, path, body = "POST", "/v1/drag", map[string]any{"source": src, "dest": dst}

	case "eval":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--stdin": false, "--base64": true, "-b": true})
		if e != nil {
			return e
		}
		script := ""
		if opts["--stdin"] != "" {
			if len(pos) != 0 || opts["--base64"] != "" || opts["-b"] != "" {
				return fmt.Errorf("choose one eval input")
			}
			raw, e := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
			if e != nil {
				return e
			}
			if len(raw) > 1<<20 {
				return fmt.Errorf("eval input exceeds 1 MiB")
			}
			script = string(raw)
		} else if opts["--base64"] != "" || opts["-b"] != "" {
			if len(pos) != 0 || (opts["--base64"] != "" && opts["-b"] != "") {
				return fmt.Errorf("choose one eval input")
			}
			value := opts["--base64"]
			if value == "" {
				value = opts["-b"]
			}
			raw, e := base64.StdEncoding.DecodeString(value)
			if e != nil || len(raw) > 1<<20 {
				return fmt.Errorf("invalid or oversized base64 script")
			}
			script = string(raw)
		} else {
			if len(pos) != 1 {
				return fmt.Errorf("usage: eval <javascript> | eval -b <base64> | eval --stdin")
			}
			script = pos[0]
		}
		if strings.TrimSpace(script) == "" {
			return fmt.Errorf("eval requires a script")
		}
		method, path, body = "POST", "/_cli/advanced", map[string]any{"group": "eval", "args": []string{script}}
	case "screenshot", "pdf":
		opts, pos, e := splitOwnOptions(rest, map[string]bool{"--full": false, "--if-changed": false, "--threshold": true})
		if e != nil {
			return e
		}
		if len(pos) > 1 || (command == "pdf" && len(pos) != 1) {
			return fmt.Errorf("usage: %s [--full] <path>", command)
		}
		if len(pos) == 1 {
			imagePath = pos[0]
		}
		path = "/v1/" + command
		if opts["--full"] != "" && command == "screenshot" {
			path += "?full_page=true"
		}
		if opts["--if-changed"] != "" || opts["--threshold"] != "" {
			if command != "screenshot" {
				return fmt.Errorf("conditional capture applies to screenshots only")
			}
			threshold := 0.0
			if raw := opts["--threshold"]; raw != "" {
				threshold, e = strconv.ParseFloat(raw, 64)
				if e != nil || math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 || threshold > 1 {
					return fmt.Errorf("invalid screenshot threshold")
				}
			}
			method, path, body = "POST", "/_cli/screenshot-delta", map[string]any{"full": opts["--full"] != "", "threshold": threshold}
			conditionalScreenshot = true
		} else {
			fileOutput = true
		}
	case "upload":
		rest = removeBoundary(rest)
		if len(rest) < 2 {
			return fmt.Errorf("usage: upload <selector|ref> <files...>")
		}
		p, e := targetOperand(rest[0])
		if e != nil {
			return e
		}
		p["op"] = "upload"
		p["values"] = rest[1:]
		method, path, body = "POST", "/v1/run", p
	case "close":
		if len(rest) != 0 {
			return fmt.Errorf("usage: close")
		}
		method, path = "POST", "/_cli/close"
	default:
		return fmt.Errorf("unknown command %q; run openwebhands help", command)
	}
	if flags.observeFilter != "" && !supportsAutoObserve(command, method, path) {
		return fmt.Errorf("observe-filter is supported on browser actions; use snapshot --filter for read-only search")
	}
	if hasExpectation && command != "verify" && !supportsAutoObserve(command, method, path) {
		return fmt.Errorf("expectation is supported on browser actions or verify")
	}
	if flags.cdpEndpoint != "" {
		flags.cdpEndpoint, err = normalizeCDP(flags.cdpEndpoint)
		if err != nil {
			return err
		}
	}
	dir, err := sessionDir(flags.session)
	if err != nil {
		return err
	}
	state, ok, err := existingDaemon(dir)
	if err != nil {
		return err
	}
	respond := func(data any) {
		if flags.json {
			printJSON(map[string]any{"success": true, "data": data})
		}
	}
	if !ok {
		if command == "close" {
			if flags.json {
				respond(map[string]any{"closed": true})
			} else {
				fmt.Println("No session running")
			}
			return nil
		}
		if command != "open" && command != "connect" && flags.cdpEndpoint == "" && !(command == "read" && len(rest) == 1) {
			return fmt.Errorf("no session is open; run openwebhands open <url>")
		}
		state, err = ensureDaemon(dir, flags.config, flags.headed, flags.cdpEndpoint)
		if err != nil {
			return err
		}
	} else if command == "connect" || flags.cdpEndpoint != "" || (flags.headed || flags.config != "") && command == "open" {
		return fmt.Errorf("session already running; close it before changing launch settings")
	}
	budget := 190 * time.Second
	switch command {
	case "connect":
		budget = 40 * time.Second
		if !flags.json {
			fmt.Fprintln(os.Stderr, "Connecting to Chrome; if prompted, click Allow remote debugging.")
		}
	case "click", "dblclick", "fill", "type", "press", "check", "uncheck", "scroll", "scrollintoview", "hover", "focus", "select", "find":
		budget = 18 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	data, err := state.call(ctx, method, path, body)
	if err != nil {
		if command == "connect" {
			cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
			_, _ = state.call(cleanup, "POST", "/_cli/close", nil)
			stop()
			return fmt.Errorf("Chrome connection failed; enable Remote Debugging and approve Chrome's prompt: %w", err)
		}
		if ctx.Err() != nil {
			return fmt.Errorf("%s timed out; the action may be unverified, inspect current state before retrying", command)
		}
		return err
	}
	if command == "close" {
		for i := 0; i < 200; i++ {
			current, e := readDaemon(dir)
			if os.IsNotExist(e) || (e == nil && current.Token != state.Token) {
				if flags.json {
					respond(map[string]any{"closed": true})
				} else {
					fmt.Println("Session closed")
				}
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		return fmt.Errorf("shutdown requested but the session did not finish closing")
	}
	if diagnosticPath != "" {
		var result struct {
			Artifact json.RawMessage `json:"artifact"`
		}
		if e := json.Unmarshal(data, &result); e != nil {
			return e
		}
		if len(result.Artifact) == 0 || !json.Valid(result.Artifact) {
			return fmt.Errorf("missing diagnostics artifact")
		}
		if e := writePrivateState(diagnosticPath, result.Artifact); e != nil {
			return e
		}
		if flags.json {
			respond(map[string]any{"path": diagnosticPath})
		} else {
			fmt.Println(diagnosticPath)
		}
		return nil
	}
	if privateStatePath != "" {
		if err := writePrivateState(privateStatePath, data); err != nil {
			return err
		}
		if flags.json {
			respond(map[string]any{"path": privateStatePath})
		} else {
			fmt.Println(privateStatePath)
		}
		return nil
	}
	if conditionalScreenshot {
		var result map[string]any
		if e := json.Unmarshal(data, &result); e != nil {
			return e
		}
		if result["changed"] == true {
			encoded, ok := result["png"].(string)
			if !ok {
				return fmt.Errorf("missing conditional screenshot data")
			}
			raw, e := base64.StdEncoding.DecodeString(encoded)
			if e != nil {
				return e
			}
			if imagePath == "" {
				f, e := os.CreateTemp(dir, "screenshot-*.png")
				if e != nil {
					return e
				}
				imagePath = f.Name()
				f.Close()
			}
			if e = os.WriteFile(imagePath, raw, 0600); e != nil {
				return e
			}
			result["path"] = imagePath
		}
		delete(result, "png")
		if flags.json {
			respond(result)
		} else if result["changed"] == true {
			fmt.Println(imagePath)
		} else {
			fmt.Println("Screenshot unchanged")
		}
		return nil
	}
	if fileOutput {
		if imagePath == "" {
			file, e := os.CreateTemp(dir, "screenshot-*.png")
			if e != nil {
				return e
			}
			imagePath = file.Name()
			file.Close()
		}
		if err := os.WriteFile(imagePath, data, 0600); err != nil {
			return err
		}
		if flags.json {
			respond(map[string]any{"path": imagePath})
		} else {
			fmt.Println(imagePath)
		}
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("invalid daemon response: %w", err)
	}
	if command == "connect" && path == "/v1/tabs" {
		if tabs, ok := result["tabs"].([]any); ok {
			for _, v := range tabs {
				if tab, ok := v.(map[string]any); ok && tab["active"] == true {
					result = map[string]any{"title": tab["title"], "url": tab["url"], "tab": tab["id"]}
					break
				}
			}
		}
	}
	if hasExpectation && command != "verify" {
		vctx, stop := context.WithTimeout(context.Background(), 7*time.Second)
		raw, verr := state.call(vctx, "POST", "/v1/verify", map[string]any{"expect": flags.expect})
		stop()
		var verification map[string]any
		if verr == nil {
			verr = json.Unmarshal(raw, &verification)
		}
		if verr != nil {
			verification = map[string]any{"state": "unavailable", "matched": false}
		}
		result["verification"] = verification
		if !flags.json {
			defer printVerification(verification)
		}
	}
	if flags.observe && supportsAutoObserve(command, method, path) {
		obsBudget := 8 * time.Second
		obsPath := "/v1/snapshot?delta=true"
		if flags.observeFilter != "" {
			q := url.Values{"filter": {flags.observeFilter}, "context": {strconv.Itoa(flags.observeContext)}, "wait_ms": {strconv.Itoa(flags.observeWaitMS)}}
			obsPath = "/v1/snapshot?" + q.Encode()
			obsBudget = time.Duration(flags.observeWaitMS)*time.Millisecond + 8*time.Second
		}
		observeCtx, stop := context.WithTimeout(context.Background(), obsBudget)
		raw, obsErr := state.call(observeCtx, "GET", obsPath, nil)
		stop()
		var after map[string]any
		if obsErr == nil {
			obsErr = json.Unmarshal(raw, &after)
			if obsErr == nil && flags.observeFilter != "" && after["tree"] == "" {
				obsErr = fmt.Errorf("no matching observation")
			}
		}
		if obsErr != nil {
			result["snapshot_error"] = cleanError(obsErr)
			if !flags.json {
				defer fmt.Fprintln(os.Stderr, "Observation unavailable; inspect current state before retrying.")
			}
		} else {
			if flags.observeFilter != "" {
				after["kind"] = "focused"
				after["filter"] = flags.observeFilter
				if !flags.json {
					defer fmt.Println(after["tree"])
				}
			} else if !flags.json {
				defer fmt.Println(openwebhands.FormatSnapshotChange(after))
			}
			result["snapshot_observation"] = after
		}
	}
	if command == "snapshot" {
		if tree, ok := result["tree"].(string); ok {
			result["snapshot"] = tree
			delete(result, "tree")
		} else if _, ok := result["treeChange"].(map[string]any); ok {

			if changes, ok := result["changes"].([]any); ok {
				for _, item := range changes {
					if change, ok := item.(map[string]any); ok {
						if id, ok := change["ref"].(string); ok {
							change["ref"] = displayRef(id)
						}
					}
				}
			}
		}
		if flags.json {
			respond(result)
		} else if snapshot, ok := result["snapshot"]; ok {
			fmt.Println(snapshot)
		} else {
			printJSON(result)
		}
		return nil
	}

	if flags.json {
		respond(result)
		return nil
	}
	switch command {
	case "verify":
		printVerification(result)
	case "open", "connect":
		fmt.Printf("%s\n%s\n", result["title"], result["url"])
		printObservation(result)
	case "get", "is":
		value, ok := result[rest[0]]
		if !ok {
			return fmt.Errorf("daemon returned no %s", rest[0])
		}
		if v, ok := value.(string); ok {
			fmt.Println(v)
		} else {
			printJSON(value)
		}
	case "cookies", "storage", "console", "errors", "network":
		if result["completed"] == float64(1) {
			fmt.Println("OK")
			return nil
		}
		for _, key := range []string{"cookies", "storage", "value", "messages", "errors", "requests"} {
			if val, ok := result[key]; ok {
				if v, ok := val.(string); ok {
					fmt.Println(v)
				} else {
					printJSON(val)
				}
				return nil
			}
		}
		return fmt.Errorf("unexpected advanced command response")
	case "read":
		fmt.Println(result["text"])
	case "eval":
		if raw, ok := result["unserializable"].(string); ok {
			fmt.Println(raw)
			return nil
		}
		if s, ok := result["result"].(string); ok {
			fmt.Println(s)
		} else {
			printJSON(result["result"])
		}
	case "tab":
		tabs, ok := result["tabs"].([]any)
		if !ok {
			return fmt.Errorf("daemon returned no tabs")
		}
		for i, item := range tabs {
			tab, ok := item.(map[string]any)
			if !ok {
				continue
			}
			marker := " "
			if tab["active"] == true {
				marker = "*"
			}
			fmt.Printf("%s %d  %s  %s  %s\n", marker, i, tab["id"], tab["title"], tab["url"])
		}
	case "find":
		if method == "POST" && path == "/v1/inspect" {
			for _, v := range result {
				if s, ok := v.(string); ok {
					fmt.Println(s)
				} else {
					printJSON(v)
				}
			}
			return nil
		}
		fallthrough
	default:
		if result["completed"] != float64(1) {
			return fmt.Errorf("action did not complete")
		}
		fmt.Println("OK")
		printObservation(result)
	}
	return nil
}

// Keep ordinary dispatch output compact; surface actual document problems and
// URL changes without implying completion of the user goal.
func printVerification(result map[string]any) {
	if result["matched"] == true {
		fmt.Println("Condition verified")
		return
	}
	fmt.Printf("Condition not verified (%v); inspect current state before retrying.\n", result["state"])
}

func supportsAutoObserve(command, method, path string) bool {
	if command == "connect" {
		return path == "/v1/tabs"
	}
	if command == "tab" {
		return method == "POST"
	}
	switch command {
	case "open", "click", "dblclick", "fill", "type", "press", "keyboard", "keydown", "keyup", "focus", "hover", "check", "uncheck", "select", "scroll", "scroll-to", "back", "forward", "reload", "frame", "drag":
		return true
	case "find":
		return method == "POST" && path == "/v1/run"
	default:
		return false
	}
}

func printObservation(result map[string]any) {
	o, ok := result["observation"].(map[string]any)
	if !ok {
		return
	}
	if o["url_changed"] == true {
		fmt.Printf("URL: %s\n", result["url"])
	}
	switch o["document_state"] {
	case "http_error":
		fmt.Printf("HTTP error: %v (inspect response; task unverified)\n", o["http_status"])
	case "navigation_error":
		fmt.Println("Navigation error (task unverified)")
	case "loading":
		fmt.Println("Page still loading; inspect again")
	}
}
func printJSON(value any) {
	data, err := json.Marshal(value)
	if err != nil {
		fmt.Println("null")
		return
	}
	fmt.Println(string(data))
}

func writePrivateState(path string, data []byte) error {
	dir := filepath.Dir(path)
	file, e := os.CreateTemp(dir, ".owh-state-*")
	if e != nil {
		return e
	}
	name := file.Name()
	defer os.Remove(name)
	if _, e = file.Write(data); e != nil {
		file.Close()
		return e
	}
	if e = file.Close(); e != nil {
		return e
	}
	return os.Rename(name, path)
}

// The single-binary CLI supports trusted local Chromium CDP only; arbitrary
// remote providers need explicit authentication and a separate implementation.
func normalizeCDP(value string) (string, error) {
	if value == "auto" {
		return autoChromeEndpoint(0)
	}
	if p, e := strconv.Atoi(value); e == nil {
		if p < 1 || p > 65535 {
			return "", fmt.Errorf("invalid CDP port")
		}
		if endpoint, err := autoChromeEndpoint(p); err == nil {
			return endpoint, nil
		}
		return fmt.Sprintf("http://127.0.0.1:%d", p), nil
	}
	u, e := url.Parse(value)
	if e != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "ws") || u.Hostname() != "127.0.0.1" || u.Port() == "" {
		return "", fmt.Errorf("CDP requires an explicit 127.0.0.1 HTTP or WebSocket endpoint")
	}
	return u.String(), nil
}

func normalizeTabID(v string) string {
	if cliTabID.MatchString(v) {
		return "tab-" + v[1:]
	}
	return v
}
