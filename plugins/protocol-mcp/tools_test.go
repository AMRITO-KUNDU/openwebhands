package mcp

import (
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
