package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type nativeRoute struct {
	pattern     string
	match       *regexp.Regexp
	kinds       map[string]bool
	abort       bool
	body        string
	allowOrigin string
}

func routeMatcher(pattern string) (*regexp.Regexp, error) {
	if pattern == "" || len(pattern) > 2048 {
		return nil, fmt.Errorf("invalid route pattern")
	}
	var b strings.Builder
	b.WriteString("^")
	escaped := false
	for _, r := range pattern {
		if escaped {
			b.WriteString(regexp.QuoteMeta(string(r)))
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	if escaped {
		return nil, fmt.Errorf("route pattern ends in escape")
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

func (t *CDPTab) configureRoutes(ctx context.Context, args []string, options map[string]string) (map[string]any, error) {
	page := t.Page
	t.mu.Lock()
	prior := append([]nativeRoute(nil), t.agentRoutes...)
	existingPage := t.agentRoutePage
	t.mu.Unlock()
	if existingPage != nil && existingPage.TargetID != page.TargetID && !(args[0] == "unroute" && len(args) == 1) {
		return nil, fmt.Errorf("routing belongs to previous page; use network unroute to remove all routes")
	}
	next := []nativeRoute{}
	if args[0] == "unroute" {
		if len(args) > 2 {
			return nil, fmt.Errorf("usage: network unroute [pattern]")
		}
		if len(args) == 2 {
			for _, r := range prior {
				if r.pattern != args[1] {
					next = append(next, r)
				}
			}
		}
	} else {
		body, hasBody := options["--body"]
		abort := options["--abort"] != ""
		if len(args) != 2 || abort == hasBody || len(body) > 1<<20 {
			return nil, fmt.Errorf("usage: network route <pattern> --abort | --body <response>")
		}
		matcher, e := routeMatcher(args[1])
		if e != nil {
			return nil, e
		}
		rule := nativeRoute{pattern: args[1], match: matcher, abort: abort, body: body, allowOrigin: options["--allow-origin"], kinds: map[string]bool{}}
		if rule.allowOrigin != "" {
			u, e := url.Parse(rule.allowOrigin)
			if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(rule.allowOrigin, "\r\n") {
				return nil, fmt.Errorf("--allow-origin must be an exact HTTP(S) origin")
			}
			if abort {
				return nil, fmt.Errorf("--allow-origin requires a mocked response")
			}
		}
		if raw := options["--resource-type"]; raw != "" {
			for _, v := range strings.Split(raw, ",") {
				v = strings.ToLower(strings.TrimSpace(v))
				switch v {
				case "document", "stylesheet", "image", "media", "font", "script", "texttrack", "xhr", "fetch", "prefetch", "eventsource", "websocket", "manifest", "signedexchange", "ping", "cspviolationreport", "preflight", "other":
					rule.kinds[v] = true
				default:
					return nil, fmt.Errorf("unknown resource type %q", v)
				}
			}
		}
		for _, r := range prior {
			if r.pattern != rule.pattern {
				next = append(next, r)
			}
		}
		if len(next) >= 100 {
			return nil, fmt.Errorf("too many network routes")
		}
		next = append(next, rule)
	}
	if len(next) == 0 {
		if existingPage != nil {
			if e := (proto.FetchDisable{}).Call(existingPage.Context(ctx)); e != nil {
				return nil, e
			}
		}
		t.mu.Lock()
		t.agentRoutes = nil
		if t.agentRouteCancel != nil {
			t.agentRouteCancel()
		}
		t.agentRouteCancel = nil
		t.agentRoutePage = nil
		t.mu.Unlock()
		return map[string]any{"completed": 1}, nil
	}
	// Subscribe before enabling interception, so no request remains paused
	// because the event consumer had not started.
	if existingPage == nil {
		watchCtx, cancel := context.WithCancel(page.GetContext())
		events := page.Context(watchCtx).Event()
		t.mu.Lock()
		t.agentRouteCancel = cancel
		t.agentRoutePage = page
		t.mu.Unlock()
		go t.routeLoop(watchCtx, page, events)
	}
	patterns := make([]*proto.FetchRequestPattern, 0, len(next))
	for _, rule := range next {
		patterns = append(patterns, &proto.FetchRequestPattern{URLPattern: rule.pattern, RequestStage: proto.FetchRequestStageRequest})
	}
	t.mu.Lock()
	t.agentRoutes = next
	t.mu.Unlock()
	if err := (proto.FetchEnable{Patterns: patterns}).Call(page.Context(ctx)); err != nil {
		t.mu.Lock()
		t.agentRoutes = prior
		if existingPage == nil {
			t.agentRouteCancel()
			t.agentRouteCancel = nil
			t.agentRoutePage = nil
		}
		t.mu.Unlock()
		return nil, err
	}
	return map[string]any{"completed": 1}, nil
}

func (t *CDPTab) routeLoop(ctx context.Context, page *rod.Page, events <-chan *rod.Message) {
	for message := range events {
		var e proto.FetchRequestPaused
		if !message.Load(&e) || message.SessionID != page.SessionID {
			continue
		}
		t.mu.Lock()
		routes := append([]nativeRoute(nil), t.agentRoutes...)
		t.mu.Unlock()
		var matched *nativeRoute
		if e.Request != nil {
			for i := len(routes) - 1; i >= 0; i-- {
				r := routes[i]
				if r.match.MatchString(e.Request.URL) && (len(r.kinds) == 0 || r.kinds[strings.ToLower(string(e.ResourceType))]) {
					matched = &r
					break
				}
			}
		}
		opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		p := page.Context(opCtx)
		var err error
		if matched == nil {
			err = (proto.FetchContinueRequest{RequestID: e.RequestID}).Call(p)
		} else if matched.abort {
			err = (proto.FetchFailRequest{RequestID: e.RequestID, ErrorReason: proto.NetworkErrorReasonBlockedByClient}).Call(p)
		} else {
			contentType := "text/plain; charset=utf-8"
			if json.Valid([]byte(matched.body)) {
				contentType = "application/json"
			}
			headers := []*proto.FetchHeaderEntry{{Name: "Content-Type", Value: contentType}, {Name: "Cache-Control", Value: "no-store"}}
			if matched.allowOrigin != "" {
				headers = append(headers, &proto.FetchHeaderEntry{Name: "Access-Control-Allow-Origin", Value: matched.allowOrigin})
			}
			err = (proto.FetchFulfillRequest{RequestID: e.RequestID, ResponseCode: 200, ResponseHeaders: headers, Body: []byte(matched.body)}).Call(p)
		}
		if err != nil {
			_ = (proto.FetchFailRequest{RequestID: e.RequestID, ErrorReason: proto.NetworkErrorReasonFailed}).Call(p)
			t.recordConsole("error", "network route: "+err.Error())
		}
		cancel()
	}
}

// Attached sessions must not leave an externally owned page paused after close.
func (t *CDPTab) stopRoutes(ctx context.Context) {
	t.mu.Lock()
	p, cancel := t.agentRoutePage, t.agentRouteCancel
	t.agentRoutes = nil
	t.agentRoutePage = nil
	t.agentRouteCancel = nil
	t.mu.Unlock()
	if p != nil {
		_ = (proto.FetchDisable{}).Call(p.Context(ctx))
	}
	if cancel != nil {
		cancel()
	}
}
