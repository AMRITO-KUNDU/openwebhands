package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"

	socket "openwebhands/plugins/protocol-socket"
)

// clientVerbs are the commands a coding agent runs. Each one is a thin client of
// the daemon, which owns the browser session and does the hard part.
var clientVerbs = map[string]bool{
	"open": true, "navigate": true, "read": true, "snapshot": true, "map": true, "click": true, "fill": true, "select": true, "check": true,
	"drag":   true,
	"hover":  true,
	"keys":   true,
	"scroll": true,
	"upload": true, "submit": true, "wait": true, "back": true, "forward": true,
	"reload": true, "url": true, "tabs": true, "session": true, "ping": true,
	"eval": true, "extract": true, "assert": true, "totp": true,
	"screenshot": true, "console": true, "network": true, "dialogs": true,
	"find": true, "emulate": true, "webmcp": true, "record": true, "pdf": true, "block": true,
	"look": true, "download": true, "captcha": true,
}

func dialDaemon() (*socket.Client, error) {
	c, err := socket.Dial(socket.DefaultPath())
	if err != nil {
		return nil, fmt.Errorf("cannot reach the openwebhands daemon at %s\nstart it with: openwebhands serve", socket.DefaultPath())
	}
	return c, nil
}

// runClient sends one command to the daemon and prints the reply.
func runClient(args []string) {
	req := buildRequest(args[0], args[1:])

	c, err := dialDaemon()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer c.Close()

	resp, err := c.Send(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if !resp.OK {
		switch {
		case resp.Err != "":
			fmt.Fprintln(os.Stderr, "error:", resp.Err)
		case resp.Text != "":
			// A failed assertion reports through Text, not Err. Exiting 1 in
			// silence left the caller with no idea why.
			fmt.Fprintln(os.Stderr, resp.Text)
		}
		os.Exit(1)
	}
	switch args[0] {
	case "screenshot":
		saveBinary(req, resp.Text, "screenshot.png")
		return
	case "pdf":
		saveBinary(req, resp.Text, "page.pdf")
		return
	}
	if resp.Text != "" {
		fmt.Println(resp.Text)
	}
}

// runAsk is human handoff: it prints a question and returns what the person
// types. This is the one thing a headless test tool cannot do — pausing mid-run
// for a 2FA code or a CAPTCHA (Constitution, VI).
func runAsk(args []string) {
	q := strings.Join(args, " ")
	if q == "" {
		fmt.Fprintln(os.Stderr, "usage: openwebhands ask <question>")
		os.Exit(2)
	}
	fmt.Println(q)
	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		os.Exit(1)
	}
	fmt.Println(sc.Text())
}

// saveBinary decodes a base64 reply and writes it to a file.
func saveBinary(req socket.Request, b64, defName string) {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: bad binary data:", err)
		os.Exit(1)
	}
	out := defName
	if v, ok := req.Args["out"]; ok {
		out = fmt.Sprint(v)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("saved %s (%d bytes)\n", out, len(data))
}

// runRecipeCmd runs a recipe file and reports the outcome.
func runRecipeCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: openwebhands run <recipe.json>")
		os.Exit(2)
	}
	recipe, err := socket.LoadRecipe(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	c, err := dialDaemon()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer c.Close()

	rep := socket.RunRecipe(c, recipe)
	fmt.Print(socket.FormatReport(rep))
	if !rep.OK {
		os.Exit(1)
	}
}

// runBenchCmd runs every recipe in a directory and prints a score.
func runBenchCmd(args []string) {
	dir := "recipes"
	if len(args) > 0 {
		dir = args[0]
	}
	c, err := dialDaemon()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer c.Close()

	out, err := socket.BenchDir(c, dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	for _, rep := range out.Recipes {
		fmt.Print(socket.FormatReport(rep))
		fmt.Println()
	}
	fmt.Printf("score: %d/%d recipes passed\n", out.Passed, out.Total)
	if out.Passed != out.Total {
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
	case "scroll":
		if len(pos) > 0 {
			if f, err := strconv.ParseFloat(pos[0], 64); err == nil {
				req.Args["dy"] = f
			}
		}
	case "ask":
		if len(pos) > 0 {
			req.Args["answer"] = pos[0]
		}
	case "keys":
		if len(pos) > 0 {
			req.Args["keys"] = pos[0]
		}
	case "hover", "click", "submit":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
	case "drag":
		if len(pos) > 0 {
			req.Args["ref"] = pos[0]
		}
		if len(pos) > 1 {
			if f, err := strconv.ParseFloat(pos[1], 64); err == nil {
				req.Args["dx"] = f
			}
		}
		if len(pos) > 2 {
			if f, err := strconv.ParseFloat(pos[2], 64); err == nil {
				req.Args["dy"] = f
			}
		}
	case "download":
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
	case "record":
		if len(pos) > 0 {
			req.Args["action"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["dir"] = pos[1]
		}
	case "webmcp":
		if len(pos) > 0 {
			req.Args["name"] = pos[0]
		}
		if len(pos) > 1 {
			req.Args["arguments"] = pos[1]
		}
	case "find":
		if len(pos) > 0 {
			req.Args["query"] = pos[0]
		}
	case "block":
		if len(pos) > 0 {
			req.Args["patterns"] = strings.Join(pos, ",")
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
