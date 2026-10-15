package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"

	socket "agentbrowser/plugins/protocol-socket"
)

// clientVerbs are the commands a coding agent runs. Each one is a thin client of
// the daemon, which owns the browser session and does the hard part.
var clientVerbs = map[string]bool{
	"open": true, "navigate": true, "read": true, "snapshot": true, "map": true,
	"elements": true, "click": true, "fill": true, "select": true, "check": true,
	"upload": true, "submit": true, "wait": true, "back": true, "forward": true,
	"reload": true, "url": true, "tabs": true, "session": true, "ping": true,
	"eval": true, "extract": true, "assert": true, "totp": true,
}

// runClient sends one command to the daemon and prints the reply.
func runClient(args []string) {
	req := buildRequest(args[0], args[1:])

	path := socket.DefaultPath()
	conn, err := net.Dial("unix", path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot reach the agentbrowser daemon at %s\nstart it with: agentbrowser serve\n", path)
		os.Exit(1)
	}
	defer conn.Close()

	b, _ := json.Marshal(req)
	if _, err := conn.Write(append(b, '\n')); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	if !sc.Scan() {
		fmt.Fprintln(os.Stderr, "error: no response from daemon")
		os.Exit(1)
	}
	var resp socket.Response
	if err := json.Unmarshal(sc.Bytes(), &resp); err != nil {
		fmt.Fprintln(os.Stderr, "error: bad response:", err)
		os.Exit(1)
	}
	if resp.Text != "" {
		fmt.Println(resp.Text)
	}
	if !resp.OK {
		if resp.Err != "" {
			fmt.Fprintln(os.Stderr, "error:", resp.Err)
		}
		os.Exit(1)
	}
}

// buildRequest maps a verb plus positional args and flags to a Request.
func buildRequest(verb string, rest []string) socket.Request {
	req := socket.Request{Op: verb, Args: map[string]any{}}

	var pos []string
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		if strings.HasPrefix(a, "--") {
			key := strings.TrimPrefix(a, "--")
			val := "true"
			if eq := strings.Index(key, "="); eq >= 0 {
				val = key[eq+1:]
				key = key[:eq]
			} else if i+1 < len(rest) && !strings.HasPrefix(rest[i+1], "--") {
				val = rest[i+1]
				i++
			}
			req.Args[strings.ReplaceAll(key, "-", "_")] = val
			continue
		}
		pos = append(pos, a)
	}

	switch verb {
	case "open", "navigate":
		if len(pos) > 0 {
			req.Args["url"] = pos[0]
		}
	case "click", "submit":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
	case "fill", "select":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["value"] = pos[1]
		}
	case "check":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
		if _, ok := req.Args["uncheck"]; ok {
			req.Args["checked"] = false
			delete(req.Args, "uncheck")
		}
	case "upload":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["path"] = pos[1]
		}
	case "wait", "assert":
		if len(pos) > 0 {
			req.Args["condition"] = pos[0]
		}
	case "eval":
		if len(pos) > 0 {
			req.Args["script"] = pos[0]
		}
	case "extract":
		if len(pos) > 0 {
			req.Args["fields"] = pos[0]
		}
	case "totp":
		if len(pos) > 0 {
			req.Args["secret"] = pos[0]
		}
	case "tabs":
		if len(pos) > 0 {
			req.Args["action"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["id"] = pos[1]
		}
	case "session":
		if len(pos) > 0 {
			req.Args["action"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["path"] = pos[1]
		}
	}
	return req
}
