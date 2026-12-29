// Package openwebhands is a browser for agents, in one process and one binary.
//
// It is a client for a browser an agent drives: LaunchLocalBrowser starts Chrome,
// Create wraps it, and from there a page is read with Snapshot, acted on with a
// locator or an id, and answered with Act, Observe and Extract.
//
// The surface is deliberately small and stable: LaunchLocalBrowser, Create,
// Browser.Context().Pages(), Page.Goto, Page.Locator, Act, Observe, Extract,
// Close. Results are one shape throughout — {data, metadata} — so a caller writes
// one decoder and reads every answer the same way.
//
// One thing is ours and it is the point: there is no model in this process. The
// caller is already an agent, so Act and Observe match deterministically against
// the words the page itself uses, and Extract reads the page rather than asking
// about it. An instruction that cannot be matched fails with ErrNoMatch and says
// what it could not find.
package openwebhands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Version is the product version. It is overridden at build time with
// -ldflags "-X github.com/AMRITO-KUNDU/openwebhands/sdk.Version=...".
var Version = "0.43.0"

// ErrNoMatch is returned when an instruction names something the page does not
// offer. It is a sentinel so a caller can tell "the page changed" from "the
// browser broke".
var ErrNoMatch = errors.New("no matching element")

// Client is the client that acts on a Browser.
type Client struct {
	browser *Browser
	timeout time.Duration

	mu     sync.Mutex
	closed bool
}

// Create connects a client to a browser.
func Create(ctx context.Context, options CreateOptions) (*Client, error) {
	if options.Browser == nil {
		return nil, errors.New("CreateOptions.Browser is required: call LaunchLocalBrowser first")
	}
	if options.Cache != nil && options.Cache.Enabled != nil && *options.Cache.Enabled {
		return nil, errors.New("Cache.Enabled is not supported: this build never consults a cache, and reporting every call as a MISS would be a lie")
	}
	timeout := 45 * time.Second
	if options.DOMSettleTimeoutMs != nil && *options.DOMSettleTimeoutMs > 0 {
		timeout = time.Duration(*options.DOMSettleTimeoutMs) * time.Millisecond
	}
	return &Client{browser: options.Browser, timeout: timeout}, nil
}

// Browser is the browser this client drives.
func (s *Client) Browser() *Browser { return s.browser }

// Initialized reports whether the client is usable.
func (s *Client) Initialized() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.browser != nil && !s.closed
}

// Metrics is the session's token accounting, in Client's field names.
//
// Every value is zero because nothing in this process calls a model. The method
// exists so a caller that reports metrics keeps compiling and reports honestly.
func (s *Client) Metrics(ctx context.Context) (Metrics, error) {
	return Metrics{}, nil
}

// Close releases the client. It does not close the browser: that is Browser.Close,
// which is Client's split too.
func (s *Client) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// Act performs the action an instruction describes, or runs an Action that
// Observe returned.
func (s *Client) Act(ctx context.Context, instruction ActInstructionValue, options *ActOptions) (*ActResult, error) {
	var opts ActOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("openwebhands is closed")
	}

	page, err := s.target(ctx, opts.Page)
	if err != nil {
		return nil, err
	}
	ctx, cancel := s.callContext(ctx, opts.Timeout)
	defer cancel()

	// A deterministic action needs no look at the page at all.
	if action, ok := instruction.Action(); ok {
		return s.perform(ctx, page, action)
	}

	text, _ := instruction.Instruction()
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("act: an instruction is required")
	}

	snap, err := s.snapshot(ctx, page, opts.Locator, opts.IgnoreLocators)
	if err != nil {
		return nil, fmt.Errorf("act: %w", err)
	}
	ranked := rank(text, snap, 1)
	if len(ranked) == 0 {
		return nil, fmt.Errorf("%w: nothing on the page matches %q — call Observe to see what is available", ErrNoMatch, text)
	}
	action := ranked[0]
	deriveArguments(text, &action)
	return s.perform(ctx, page, action)
}

// Observe lists what can be done to the page, best match first. A nil or empty
// instruction returns every interactive element.
func (s *Client) Observe(ctx context.Context, instruction *string, options *ObserveOptions) (*ObserveResult, error) {
	var opts ObserveOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("openwebhands is closed")
	}

	page, err := s.target(ctx, opts.Page)
	if err != nil {
		return nil, err
	}
	ctx, cancel := s.callContext(ctx, opts.Timeout)
	defer cancel()

	snap, err := s.snapshot(ctx, page, opts.Locator, opts.IgnoreLocators)
	if err != nil {
		return nil, fmt.Errorf("observe: %w", err)
	}

	var actions []Action
	if instruction == nil || strings.TrimSpace(*instruction) == "" {
		actions = snap.Actions
	} else {
		actions = rank(*instruction, snap, 0)
	}
	if actions == nil {
		actions = []Action{}
	}
	return &ObserveResult{Data: actions, Metadata: newMetadata()}, nil
}

// Extract fills a schema from the page.
//
// Fields the page answers are returned; fields it does not are omitted rather
// than invented. If nothing at all matches, it is an error — a result with an
// empty object would look like a page with no data, which is a different thing.
func (s *Client) extract(ctx context.Context, instruction string, schema any, options *ExtractOptions) (*ExtractResult, error) {
	var opts ExtractOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("openwebhands is closed")
	}

	page, err := s.target(ctx, opts.Page)
	if err != nil {
		return nil, err
	}
	ctx, cancel := s.callContext(ctx, opts.Timeout)
	defer cancel()

	snap, err := s.snapshot(ctx, page, opts.Locator, opts.IgnoreLocators)
	if err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}

	fields := schemaFields(schema)
	data := make(map[string]any, len(fields))
	for _, field := range fields {
		if v, ok := matchField(snap, field); ok {
			data[field] = v
		}
	}
	if len(fields) > 0 && len(data) == 0 {
		return nil, fmt.Errorf("%w: nothing on the page answers %v", ErrNoMatch, fields)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("extract: encode result: %w", err)
	}
	return &ExtractResult{Data: raw, Metadata: newMetadata()}, nil
}

// Extract decodes an extraction into T. The schema is derived from T's JSON
// tags, which is how Client's Go SDK does it.
func Extract[T any](ctx context.Context, s *Client, instruction string, options *ExtractOptions) (*ExtractResultOf[T], error) {
	result, err := s.extract(ctx, instruction, schemaOf[T](), options)
	if err != nil {
		return nil, err
	}
	var data T
	if err := json.Unmarshal(result.Data, &data); err != nil {
		return nil, fmt.Errorf("extract: decode into %T: %w", data, err)
	}
	return &ExtractResultOf[T]{Data: data, Metadata: result.Metadata}, nil
}

// ExtractFields is Extract for a schema that is only known at runtime.
//
// A caller with a Go type calls Extract[T] and gets T back. A transport that
// received the field names as JSON — the HTTP server, the Python and TypeScript
// clients — has no type to reflect over, so it names the fields and gets the same
// map Extract would have produced. The matching is identical: every field is
// looked up on the page, and a field the page does not answer is omitted rather
// than invented.
func (s *Client) ExtractFields(ctx context.Context, instruction string, fields []string, options *ExtractOptions) (*ExtractResult, error) {
	if len(fields) == 0 {
		return nil, errors.New("extract: at least one field name is required")
	}
	return s.extract(ctx, instruction, fields, options)
}

// ---- internals -------------------------------------------------------------

// target is the page a call applies to: the one it named, or the active page.
func (s *Client) target(ctx context.Context, page *Page) (*Page, error) {
	if s.browser == nil {
		return nil, errors.New("openwebhands has no browser")
	}
	if page != nil {
		return page, nil
	}
	return s.browser.activePage(ctx)
}

func (s *Client) snapshot(ctx context.Context, page *Page, locator *PageLocator, ignore []*PageLocator) (contracts.Snapshot, error) {
	opts := contracts.SnapshotOptions{}
	if locator != nil {
		opts.Root = locator.selector
	}
	for _, l := range ignore {
		if l != nil && l.selector != "" {
			opts.Ignore = append(opts.Ignore, l.selector)
		}
	}
	return page.browser.snapshot.Snapshot(ctx, page.tab, opts)
}

func (s *Client) callContext(ctx context.Context, timeoutMS *float64) (context.Context, context.CancelFunc) {
	d := s.timeout
	if timeoutMS != nil && *timeoutMS > 0 {
		d = time.Duration(*timeoutMS) * time.Millisecond
	}
	if d <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}

// perform runs one action and shapes the result the way Client does.
func (s *Client) perform(ctx context.Context, page *Page, action Action) (*ActResult, error) {
	msg, err := page.browser.actions.Run(ctx, page.tab, boundLocator{page.Locator(action.Selector)}, action)
	if err != nil {
		return nil, err
	}
	return &ActResult{
		Data: ActResultData{
			Success:           true,
			Message:           "Successfully " + msg,
			ActionDescription: upperFirst(msg),
			Actions:           []Action{action},
		},
		Metadata: newMetadata(),
	}, nil
}

// schemaOf derives the field names a Go type asks for, from its JSON tags.
func schemaOf[T any]() any {
	var zero T
	t := reflect.TypeOf(&zero).Elem()
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	out := map[string]any{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue
		}
		name := f.Name
		if tag := f.Tag.Get("json"); tag != "" {
			n := strings.Split(tag, ",")[0]
			if n == "-" {
				continue
			}
			if n != "" {
				name = n
			}
		}
		out[name] = nil
	}
	return out
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
