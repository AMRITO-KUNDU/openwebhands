package browser

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/go-rod/rod/lib/proto"
)

// Both recording commands write Chrome-native formats. The caller chooses the
// destination; the browser driver never writes to an arbitrary filesystem path.
func (t *CDPTab) advancedDiagnostics(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	if len(args) != 1 || (args[0] != "start" && args[0] != "stop") {
		return nil, fmt.Errorf("usage: %s start|stop [path]", group)
	}
	switch group {
	case "profiler":
		if args[0] == "start" {
			if t.agentProfilerActive {
				return nil, fmt.Errorf("profiler already active")
			}
			if err := (proto.ProfilerEnable{}).Call(t.Page.Context(ctx)); err != nil {
				return nil, err
			}
			if err := (proto.ProfilerStart{}).Call(t.Page.Context(ctx)); err != nil {
				return nil, err
			}
			t.agentProfilerActive = true
			return map[string]any{"completed": 1}, nil
		}
		if !t.agentProfilerActive {
			return nil, fmt.Errorf("no profiler recording active")
		}
		result, err := (proto.ProfilerStop{}).Call(t.Page.Context(ctx))
		if err != nil {
			return nil, err
		}
		t.agentProfilerActive = false
		if result == nil || result.Profile == nil {
			return nil, fmt.Errorf("empty CPU profile")
		}
		raw, err := json.Marshal(result.Profile)
		if err != nil {
			return nil, err
		}
		if len(raw) > 16<<20 {
			return nil, fmt.Errorf("CPU profile exceeds 16 MiB")
		}
		return map[string]any{"artifact": json.RawMessage(raw)}, nil
	case "trace":
		b := t.browser
		b.mu.Lock()
		defer b.mu.Unlock()
		client := b.client.Context(ctx)
		if args[0] == "start" {
			if b.agentTraceActive {
				return nil, fmt.Errorf("trace already active")
			}
			err := (proto.TracingStart{Categories: "devtools.timeline,blink.user_timing,loading", TransferMode: proto.TracingStartTransferModeReturnAsStream}).Call(client)
			if err != nil {
				return nil, err
			}
			b.agentTraceActive = true
			return map[string]any{"completed": 1}, nil
		}
		if !b.agentTraceActive {
			return nil, fmt.Errorf("no trace recording active")
		}
		event := &proto.TracingTracingComplete{}
		wait := client.WaitEvent(event)
		if err := (proto.TracingEnd{}).Call(client); err != nil {
			return nil, err
		}
		b.agentTraceActive = false
		done := make(chan struct{})
		go func() { wait(); close(done) }()
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("trace completion timed out")
		case <-done:
		}
		if event.Stream == "" {
			return nil, fmt.Errorf("browser returned no trace stream")
		}
		defer func() { _ = (proto.IOClose{Handle: event.Stream}).Call(client) }()
		var raw bytes.Buffer
		size := 256 << 10
		for {
			part, err := (proto.IORead{Handle: event.Stream, Size: &size}).Call(client)
			if err != nil {
				return nil, err
			}
			var chunk []byte
			if part.Base64Encoded {
				chunk, err = base64.StdEncoding.DecodeString(part.Data)
				if err != nil {
					return nil, err
				}
			} else {
				chunk = []byte(part.Data)
			}
			if raw.Len()+len(chunk) > 16<<20 {
				return nil, fmt.Errorf("trace exceeds 16 MiB")
			}
			raw.Write(chunk)
			if part.EOF {
				break
			}
			if len(chunk) == 0 {
				return nil, fmt.Errorf("trace stream returned empty chunk")
			}
		}
		if !json.Valid(raw.Bytes()) {
			return nil, fmt.Errorf("invalid trace JSON")
		}
		if event.DataLossOccurred {
			return nil, fmt.Errorf("browser reported trace data loss")
		}
		return map[string]any{"artifact": json.RawMessage(raw.Bytes())}, nil
	}
	return nil, fmt.Errorf("unsupported diagnostics operation")
}
