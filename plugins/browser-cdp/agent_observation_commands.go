package browser

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (t *CDPTab) advancedObservation(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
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
			if options["--clear"] != "" || options["--filter"] != "" || (args[0] == "unroute" && len(options) > 0) {
				return invalid("network route <pattern> --abort|--body or network unroute [pattern]")
			}
			return t.configureRoutes(ctx, args, options)
		}
		if len(args) == 0 || args[0] != "requests" || len(args) != 1 || options["--abort"] != "" || options["--resource-type"] != "" || options["--allow-origin"] != "" {
			return invalid("network requests [--clear] [--filter pattern]")
		}
		if _, ok := options["--body"]; ok {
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
