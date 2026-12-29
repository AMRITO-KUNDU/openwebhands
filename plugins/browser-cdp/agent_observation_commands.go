package browser

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (t *CDPTab) advancedObservation(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	call := newNativeCommand(t, ctx).call
	invalid := newNativeCommand(t, ctx).invalid
	switch group {
	case "console", "errors":
		if len(args) > 0 {
			return invalid(group + " [--clear]")
		}
		t.mu.Lock()
		defer t.mu.Unlock()
		if group == "errors" {
			events := append([]contracts.ConsoleMessage{}, t.errors...)
			if options["--clear"] != "" {
				t.errors = nil
			}
			return map[string]any{"errors": events}, nil
		}
		events := append([]contracts.ConsoleMessage{}, t.console...)
		if options["--clear"] != "" {
			t.console = nil
		}
		return map[string]any{"messages": events}, nil

	case "network":
		if len(args) > 0 && (args[0] == "route" || args[0] == "unroute") {
			if args[0] == "route" {
				if len(args) != 2 || options["--abort"] == "" {
					return invalid("network route <pattern> --abort")
				}
				if len(t.agentBlockedURLs) >= 100 {
					return nil, fmt.Errorf("too many network routes")
				}
				for _, v := range t.agentBlockedURLs {
					if v == args[1] {
						return map[string]any{"completed": 1}, nil
					}
				}
				next := append(append([]string{}, t.agentBlockedURLs...), args[1])
				if _, e := call("Network.setBlockedURLs", map[string]any{"urls": next}); e != nil {
					return nil, e
				}
				t.agentBlockedURLs = next
				return map[string]any{"completed": 1}, nil
			}
			if len(args) > 2 {
				return invalid("network unroute [pattern]")
			}
			next := []string{}
			if len(args) == 2 {
				for _, v := range t.agentBlockedURLs {
					if v != args[1] {
						next = append(next, v)
					}
				}
			}
			if _, e := call("Network.setBlockedURLs", map[string]any{"urls": next}); e != nil {
				return nil, e
			}
			t.agentBlockedURLs = next
			return map[string]any{"completed": 1}, nil
		}
		if len(args) == 0 || args[0] != "requests" || len(args) != 1 {
			return invalid("network requests [--clear] [--filter pattern]")
		}
		t.mu.Lock()
		defer t.mu.Unlock()
		events := []contracts.NetworkEvent{}
		for _, v := range t.network {
			if strings.Contains(v.URL, options["--filter"]) {
				events = append(events, v)
			}
		}
		if options["--clear"] != "" {
			t.network = nil
		}
		return map[string]any{"requests": events}, nil

	default:
		return nil, fmt.Errorf("unsupported observation command %q", group)
	}
}
