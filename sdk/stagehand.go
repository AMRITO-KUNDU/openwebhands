// Package stagehand is a browser for agents, with Stagehand's surface and
// Stagehand's responses.
//
// The API is the one in github.com/browserbase/stagehand/packages/sdk-go:
// LaunchLocalBrowser, Create, Browser.Context().Pages(), Page.Goto,
// Page.Locator, Act, Observe, Extract, Close — and the results are the same
// structs with the same JSON, {data, metadata} included.
//
// One thing is not Stagehand's, and it is stated in every file that matters:
// there is no model in this process. Stagehand sends the page and the
// instruction to an LLM; here the caller is already an agent, so Act and Observe
// match deterministically against the words the page itself uses, and Extract
// fills what the page shows and omits the rest. ModelConfig is carried for
// compatibility and never read.
package stagehand

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"openwebhands/contracts"
)

// Version is the product version. It is overridden at build time with
// -ldflags "-X openwebhands/sdk.Version=...".
var Version = "0.42.0"

// ErrNoMatch is returned when an instruction names something the page does not
// offer. It is a sentinel so a caller can tell "the page changed" from "the
// browser broke".
var ErrNoMatch = errors.New("no matching element")

// Stagehand is the client that acts on a Browser.
type Stagehand struct {
	browser *Browser
	timeout time.Duration

	mu     sync.Mutex
	closed bool
}

// Create connects a client to a browser.
func Create(ctx context.Context, options CreateOptions) (*Stagehand, error) {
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
	return &Stagehand{browser: options.Browser, timeout: timeout}, nil
}

// Browser is the browser this client drives.
func (s *Stagehand) Browser() *Browser { return s.browser }

// Initialized reports whether the client is usable.
func (s *Stagehand) Initialized() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.browser != nil && !s.closed
}

// Metrics is the session's token accounting, in Stagehand's field names.
//
// Every value is zero because nothing in this process calls a model. The method
// exists so a caller that reports metrics keeps compiling and reports honestly.
func (s *Stagehand) Metrics(ctx context.Context) (StagehandMetrics, error) {
	return StagehandMetrics{}, nil
}

// Close releases the client. It does not close the browser: that is Browser.Close,
// which is Stagehand's split too.
func (s *Stagehand) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// Act performs the action an instruction describes, or runs an Action that
// Observe returned.
func (s *Stagehand) Act(ctx context.Context, instruction ActInstructionValue, options *StagehandClientActOptions) (*ActResult, error) {
	var opts StagehandClientActOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("stagehand is closed")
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
	text = expand(text, opts.Variables)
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
func (s *Stagehand) Observe(ctx context.Context, instruction *string, options *StagehandClientObserveOptions) (*ObserveResult, error) {
	var opts StagehandClientObserveOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("stagehand is closed")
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
		actions = rank(expand(*instruction, opts.Variables), snap, 0)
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
func (s *Stagehand) extract(ctx context.Context, instruction string, schema any, options *StagehandClientExtractOptions) (*ExtractResult, error) {
	var opts StagehandClientExtractOptions
	if options != nil {
		opts = *options
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("stagehand is closed")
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
// tags, which is how Stagehand's Go SDK does it.
func Extract[T any](ctx context.Context, s *Stagehand, instruction string, options *StagehandClientExtractOptions) (*ExtractResultOf[T], error) {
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

// ---- internals -------------------------------------------------------------

// target is the page a call applies to: the one it named, or the active page.
func (s *Stagehand) target(ctx context.Context, page *Page) (*Page, error) {
	if s.browser == nil {
		return nil, errors.New("stagehand has no browser")
	}
	if page != nil {
		return page, nil
	}
	return s.browser.activePage(ctx)
}

func (s *Stagehand) snapshot(ctx context.Context, page *Page, locator *PageLocator, ignore []*PageLocator) (contracts.Snapshot, error) {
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

func (s *Stagehand) callContext(ctx context.Context, timeoutMS *float64) (context.Context, context.CancelFunc) {
	d := s.timeout
	if timeoutMS != nil && *timeoutMS > 0 {
		d = time.Duration(*timeoutMS) * time.Millisecond
	}
	if d <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}

// perform runs one action and shapes the result the way Stagehand does.
func (s *Stagehand) perform(ctx context.Context, page *Page, action Action) (*ActResult, error) {
	msg, err := page.browser.runner.Run(ctx, page.tab, action)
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
