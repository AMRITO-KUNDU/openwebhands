package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod/lib/proto"
	"strings"
)

func (t *CDPTab) advancedStorage(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	call := newNativeCommand(t, ctx).call
	done := newNativeCommand(t, ctx).done
	invalid := newNativeCommand(t, ctx).invalid
	number := newNativeCommand(t, ctx).number
	switch group {
	case "state-save":
		raw, e := call("Storage.getCookies", map[string]any{})
		if e != nil {
			return nil, e
		}
		var result struct {
			Cookies []proto.NetworkCookie `json:"cookies"`
		}
		if e = json.Unmarshal(raw, &result); e != nil {
			return nil, e
		}
		cookies := []map[string]any{}
		for _, c := range result.Cookies {
			if c.PartitionKey != nil {
				return nil, fmt.Errorf("partitioned cookies cannot be exported by this state format")
			}
			cookies = append(cookies, map[string]any{"name": c.Name, "value": c.Value, "domain": c.Domain, "path": c.Path, "httpOnly": c.HTTPOnly, "secure": c.Secure, "expires": c.Expires, "sameSite": c.SameSite})
		}
		origin, e := t.agentOrigin(ctx)
		if e != nil {
			return nil, e
		}
		storage, e := t.advancedStorage(ctx, "storage", []string{"local", "get"}, nil)
		if e != nil {
			return nil, e
		}
		values, _ := storage["storage"].(map[string]string)
		items := []map[string]string{}
		for k, v := range values {
			items = append(items, map[string]string{"name": k, "value": v})
		}
		return map[string]any{"cookies": cookies, "origins": []any{map[string]any{"origin": origin, "localStorage": items}}}, nil

	case "state-load":
		if len(args) != 1 {
			return invalid("state load <json>")
		}
		var state struct {
			Cookies []proto.NetworkCookieParam `json:"cookies"`
			Origins []struct {
				Origin       string `json:"origin"`
				LocalStorage []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"localStorage"`
			} `json:"origins"`
		}
		if e := json.Unmarshal([]byte(args[0]), &state); e != nil {
			return nil, fmt.Errorf("invalid state JSON")
		}
		origin, e := t.agentOrigin(ctx)
		if e != nil {
			return nil, e
		}
		if len(state.Origins) > 1 || (len(state.Origins) == 1 && state.Origins[0].Origin != origin) {
			return nil, fmt.Errorf("state load requires the saved origin to be active; open it first")
		}
		for i, c := range state.Cookies {
			if c.Name == "" || c.Domain == "" || c.Path == "" || c.PartitionKey != nil {
				return nil, fmt.Errorf("invalid or unsupported cookie in state")
			}
			if c.Expires < 0 {
				state.Cookies[i].Expires = 0
			}
		}
		if _, e = call("Storage.setCookies", map[string]any{"cookies": state.Cookies}); e != nil {
			return nil, e
		}
		if len(state.Origins) == 1 {
			for _, item := range state.Origins[0].LocalStorage {
				if _, e = t.advancedStorage(ctx, "storage", []string{"local", "set", item.Name, item.Value}, nil); e != nil {
					return nil, e
				}
			}
		}
		return map[string]any{"completed": 1}, nil

	case "cookies":
		op := "get"
		if len(args) > 0 {
			op = args[0]
		}
		switch op {
		case "get":
			if len(args) > 2 {
				return invalid("cookies get [name]")
			}
			cookies, err := t.browser.GetCookies(ctx)
			if err != nil {
				return nil, err
			}
			if len(args) == 2 {
				filtered := []contracts.Cookie{}
				for _, c := range cookies {
					if c.Name == args[1] {
						filtered = append(filtered, c)
					}
				}
				cookies = filtered
			}
			return map[string]any{"cookies": cookies}, nil
		case "clear":
			if len(args) != 1 {
				return invalid("cookies clear")
			}
			return done("Network.clearBrowserCookies", map[string]any{})
		case "set":
			if len(args) != 3 {
				return invalid("cookies set <name> <value> [--url URL] [--domain DOMAIN] [--path PATH] [--secure] [--http-only] [--same-site Strict|Lax|None] [--expires EPOCH]")
			}
			p := map[string]any{"name": args[1], "value": args[2]}
			for _, k := range []string{"url", "domain", "path"} {
				if v := options["--"+k]; v != "" {
					p[k] = v
				}
			}
			if p["url"] == nil && p["domain"] == nil {
				u, e := t.URL(ctx)
				if e != nil {
					return nil, e
				}
				p["url"] = u
			}
			if options["--secure"] != "" {
				p["secure"] = true
			}
			if options["--http-only"] != "" {
				p["httpOnly"] = true
			}
			if v := options["--same-site"]; v != "" {
				switch strings.ToLower(v) {
				case "strict":
					p["sameSite"] = "Strict"
				case "lax":
					p["sameSite"] = "Lax"
				case "none":
					p["sameSite"] = "None"
				default:
					return invalid("cookies set --same-site Strict|Lax|None")
				}
			}
			if v := options["--expires"]; v != "" {
				n, e := number(v)
				if e != nil {
					return nil, e
				}
				p["expires"] = n
			}
			raw, e := call("Network.setCookie", p)
			if e != nil {
				return nil, e
			}
			var result struct {
				Success bool `json:"success"`
			}
			if json.Unmarshal(raw, &result) != nil || !result.Success {
				return nil, fmt.Errorf("browser rejected cookie")
			}
			return map[string]any{"completed": 1}, nil
		default:
			return invalid("cookies get|set|clear")
		}

	case "storage":
		if len(args) == 0 || (args[0] != "local" && args[0] != "session") {
			return invalid("storage local|session [get [key]|set key value|clear]")
		}
		origin, e := t.agentOrigin(ctx)
		if e != nil {
			return nil, e
		}
		id := map[string]any{"securityOrigin": origin, "isLocalStorage": args[0] == "local"}
		if _, e = call("DOMStorage.enable", map[string]any{}); e != nil {
			return nil, e
		}
		params := map[string]any{"storageId": id}
		op := "get"
		if len(args) > 1 {
			op = args[1]
		}
		if len(args) == 2 && op != "get" && op != "set" && op != "remove" && op != "delete" && op != "clear" {
			args = []string{args[0], "get", args[1]}
			op = "get"
		}
		switch op {
		case "get":
			if len(args) > 3 {
				return invalid("storage local|session get [key]")
			}
			raw, e := call("DOMStorage.getDOMStorageItems", params)
			if e != nil {
				return nil, e
			}
			var items struct {
				Entries [][]string `json:"entries"`
			}
			if e = json.Unmarshal(raw, &items); e != nil {
				return nil, e
			}
			values := map[string]string{}
			for _, row := range items.Entries {
				if len(row) == 2 {
					values[row[0]] = row[1]
				}
			}
			if len(args) == 3 {
				v, ok := values[args[2]]
				if !ok {
					return map[string]any{"value": nil}, nil
				}
				return map[string]any{"value": v}, nil
			}
			return map[string]any{"storage": values}, nil
		case "set":
			if len(args) != 4 {
				return invalid("storage local|session set <key> <value>")
			}
			params["key"] = args[2]
			params["value"] = args[3]
			return done("DOMStorage.setDOMStorageItem", params)
		case "remove", "delete":
			if len(args) != 3 {
				return invalid("storage local|session remove <key>")
			}
			params["key"] = args[2]
			return done("DOMStorage.removeDOMStorageItem", params)
		case "clear":
			if len(args) != 2 {
				return invalid("storage local|session clear")
			}
			return done("DOMStorage.clear", params)
		default:
			return invalid("storage local|session get|set|remove|clear")
		}

	default:
		return nil, fmt.Errorf("unsupported storage command %q", group)
	}
}
