package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

func (t *CDPTab) advancedEmulation(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	done := newNativeCommand(t, ctx).done
	invalid := newNativeCommand(t, ctx).invalid
	number := newNativeCommand(t, ctx).number
	switch group {
	case "set":
		if len(args) == 0 {
			return invalid("set viewport|geo|offline|headers|media")
		}
		switch args[0] {
		case "viewport":
			if len(args) != 3 {
				return invalid("set viewport <w> <h>")
			}
			w, e := strconv.Atoi(args[1])
			h, e2 := strconv.Atoi(args[2])
			if e != nil || e2 != nil || w < 1 || h < 1 || w > 16384 || h > 16384 {
				return invalid("set viewport <w> <h> (1..16384)")
			}
			return map[string]any{"completed": 1}, t.SetViewportSize(ctx, w, h)
		case "geo":
			if len(args) != 3 {
				return invalid("set geo <lat> <lng>")
			}
			lat, e := number(args[1])
			lng, e2 := number(args[2])
			if e != nil || e2 != nil || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
				return invalid("set geo <lat> <lng>")
			}
			return done("Emulation.setGeolocationOverride", map[string]any{"latitude": lat, "longitude": lng, "accuracy": 0})
		case "offline":
			if len(args) > 2 || (len(args) == 2 && args[1] != "on" && args[1] != "off") {
				return invalid("set offline [on|off]")
			}
			return done("Network.emulateNetworkConditions", map[string]any{"offline": len(args) == 1 || args[1] == "on", "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})
		case "headers":
			var headers map[string]string
			if len(args) != 2 || json.Unmarshal([]byte(args[1]), &headers) != nil || headers == nil {
				return invalid("set headers <JSON object>")
			}
			return map[string]any{"completed": 1}, t.SetExtraHTTPHeaders(ctx, headers)
		case "media":
			if len(args) < 2 || len(args) > 3 {
				return invalid("set media dark|light [reduced-motion]")
			}
			if args[1] != "dark" && args[1] != "light" && args[1] != "no-preference" {
				return invalid("set media dark|light|no-preference")
			}
			features := []map[string]string{{"name": "prefers-color-scheme", "value": args[1]}}
			if len(args) == 3 {
				if args[2] != "reduced-motion" && args[2] != "no-preference" {
					return invalid("set media dark|light [reduced-motion]")
				}
				v := args[2]
				if v == "reduced-motion" {
					v = "reduce"
				}
				features = append(features, map[string]string{"name": "prefers-reduced-motion", "value": v})
			}
			return done("Emulation.setEmulatedMedia", map[string]any{"features": features})
		default:
			return invalid("set viewport|geo|offline|headers|media")
		}

	default:
		return nil, fmt.Errorf("unsupported emulation command %q", group)
	}
}
