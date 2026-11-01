package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"

	"openwebhands/contracts"
)

func TestDecodeStepsAcceptsStructuredArrayAndLegacyJSONString(t *testing.T) {
	cases := []struct {
		name string
		raw  any
	}{
		{
			name: "structured array with Unicode",
			raw: []any{map[string]any{
				"action": "fill",
				"target": "お名前",
				"value":  "山田花子 🏠",
			}},
		},
		{
			name: "legacy JSON string",
			raw:  `[{"action":"click","target":"次へ"}]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeSteps(tc.raw)
			if err != nil {
				t.Fatalf("decodeSteps: %v", err)
			}
			if len(got) != 1 {
				t.Fatalf("decoded %d steps, want 1", len(got))
			}
			if tc.name == "structured array with Unicode" &&
				(got[0] != (contracts.Step{Action: "fill", Target: "お名前", Value: "山田花子 🏠"})) {
				t.Fatalf("decoded step = %+v; Unicode text was not preserved", got[0])
			}
			if tc.name == "legacy JSON string" && got[0].Target != "次へ" {
				t.Fatalf("legacy target = %q, want 次へ", got[0].Target)
			}
		})
	}
}

func TestDecodeStepsRejectsMalformedInput(t *testing.T) {
	if _, err := decodeSteps(`[not json`); err == nil {
		t.Fatal("decodeSteps accepted malformed JSON")
	}
}

func TestDecodeStepsRejectsNonArrayJSON(t *testing.T) {
	if _, err := decodeSteps(`{"action":"click","target":"次へ"}`); err == nil {
		t.Fatal("decodeSteps accepted an object where an array is required")
	}
}

func TestImageResultEncodesPNGExactlyOnceOnMCPWire(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nOWH screenshot bytes")
	result := imageResult("screenshot", png, "image/png")
	if len(result.Content) != 2 {
		t.Fatalf("image result has %d content items, want caption and image", len(result.Content))
	}
	wire, err := json.Marshal(result.Content[1])
	if err != nil {
		t.Fatalf("marshal image content: %v", err)
	}
	var payload struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(wire, &payload); err != nil {
		t.Fatalf("unmarshal MCP image content: %v", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(payload.Data)
	if err != nil {
		t.Fatalf("decode MCP image data: %v", err)
	}
	if !bytes.Equal(decoded, png) {
		t.Fatalf("one MCP base64 decode = %q, want raw PNG bytes %q", decoded, png)
	}
}
