package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"unicode"
)

// splitBatch treats command strings as arguments, not shell programs.
// Shell expansion, pipes, substitutions, and command execution are never performed.
func splitBatch(raw string) ([]string, error) {
	var out []string
	var word strings.Builder
	var quote rune
	escaped, started := false, false
	flush := func() {
		if started {
			out = append(out, word.String())
			word.Reset()
			started = false
		}
	}
	for _, r := range raw {
		if escaped {
			word.WriteRune(r)
			started = true
			escaped = false
			continue
		}
		if quote == '\'' {
			if r == '\'' {
				quote = 0
			} else {
				word.WriteRune(r)
			}
			continue
		}
		if r == '\\' {
			escaped = true
			started = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			started = true
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		word.WriteRune(r)
		started = true
	}
	if escaped || quote != 0 {
		return nil, fmt.Errorf("unterminated quote or escape in batch command")
	}
	flush()
	return out, nil
}
func runBatch(flags cliFlags, args []string) error {
	opts, commands, e := splitOwnOptions(args, map[string]bool{"--bail": false, "--omit-command": false})
	if e != nil {
		return e
	}
	if len(commands) == 0 {
		scanner := bufio.NewScanner(io.LimitReader(os.Stdin, 1<<20))
		scanner.Buffer(make([]byte, 4096), 1<<20)
		for scanner.Scan() {
			if in := strings.TrimSpace(scanner.Text()); in != "" {
				commands = append(commands, in)
			}
		}
		if e = scanner.Err(); e != nil {
			return e
		}
	}
	if len(commands) == 0 || len(commands) > 1000 {
		return fmt.Errorf("batch requires 1..1000 commands")
	}
	path, e := os.Executable()
	if e != nil {
		return e
	}
	results := []map[string]any{}
	failed := false
	allowed := map[string]bool{}
	for _, name := range strings.Fields("open goto navigate read snapshot click dblclick fill type press keyboard key keydown keyup focus hover check uncheck select scroll scrollintoview scroll-to get is find back forward reload wait screenshot pdf upload download drag eval tab frame set mouse cookies storage state console errors network highlight trace profiler diff session close quit exit") {
		allowed[name] = true
	}
	for i, line := range commands {
		parts, err := splitBatch(line)
		if err == nil && (len(parts) == 0 || !allowed[parts[0]]) {
			err = fmt.Errorf("unsupported batch command")
		}
		if err == nil {
			for _, v := range parts[1:] {
				if v == "--" {
					break
				}
				if v == "--all" && (parts[0] == "close" || parts[0] == "quit" || parts[0] == "exit") {
					err = fmt.Errorf("close --all is not allowed inside batch")
					break
				}
				for _, f := range []string{"--session", "--config", "--cdp", "--headed", "--json"} {
					if v == f || strings.HasPrefix(v, f+"=") {
						err = fmt.Errorf("global flags belong outside batch items")
						break
					}
				}
			}
		}
		row := map[string]any{}
		if opts["--omit-command"] != "" {
			row["index"] = i
		} else {
			row["command"] = parts
		}
		if err == nil {
			argv := []string{"--session", flags.session, "--json"}
			if parts[0] == "open" || parts[0] == "goto" || parts[0] == "navigate" {
				if flags.config != "" {
					argv = append(argv, "--config", flags.config)
				}
				if flags.headed {
					argv = append(argv, "--headed")
				}
				if flags.cdpEndpoint != "" {
					argv = append(argv, "--cdp", flags.cdpEndpoint)
				}
			}
			cmd := exec.Command(path, append(argv, parts...)...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, runErr := cmd.Output()
			var data map[string]any
			if json.Unmarshal(out, &data) == nil && data != nil {
				for k, v := range data {
					row[k] = v
				}
			} else if runErr != nil {
				err = fmt.Errorf("batch item failed: %s", strings.TrimSpace(stderr.String()))
			} else {
				err = fmt.Errorf("invalid batch response")
			}
			if runErr != nil {
				failed = true
				if row["success"] != false && err == nil {
					err = runErr
				}
			}
		}
		if err != nil {
			row["success"] = false
			row["error"] = err.Error()
			failed = true
		}
		results = append(results, row)
		if !flags.json {
			if row["success"] == true {
				fmt.Printf("OK %d ", i+1)
				printJSON(row["data"])
			} else {
				fmt.Printf("ERROR %d: %v\n", i+1, row["error"])
			}
		}
		if failed && opts["--bail"] != "" {
			break
		}
	}
	if flags.json {
		printJSON(map[string]any{"success": !failed, "data": map[string]any{"results": results}})
	}
	if failed {
		return &batchReportedError{}
	}
	return nil
}

// The batch printed structured item-level errors; main need not emit a second
// JSON document on failure.
type batchReportedError struct{}

func (*batchReportedError) Error() string { return "batch had failed commands" }
