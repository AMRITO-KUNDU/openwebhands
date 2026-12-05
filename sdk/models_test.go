package stagehand

import (
	"encoding/json"
	"testing"
)

// The output is the contract, so it is tested as output: the same keys, the same
// nesting, the same omissions as Stagehand's Go SDK.
func TestActResultMatchesStagehandShape(t *testing.T) {
	result := ActResult{
		Data: ActResultData{
			Success:           true,
			Message:           "Successfully clicked button \"Sign in\"",
			ActionDescription: "Clicked button \"Sign in\"",
			Actions: []Action{{
				Selector:    "/html[1]/body[1]/button[1]",
				Description: "button \"Sign in\"",
				Method:      "click",
			}},
		},
		Metadata: newMetadata(),
	}

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	want := `{"data":{"action_description":"Clicked button \"Sign in\"","actions":[{"description":"button \"Sign in\"","method":"click","selector":"/html[1]/body[1]/button[1]"}],"message":"Successfully clicked button \"Sign in\"","success":true},"metadata":{"cache":{"status":"DISABLED"},"usage":{}}}`
	if string(raw) != want {
		t.Fatalf("act result JSON\n got: %s\nwant: %s", raw, want)
	}
}

func TestObserveResultMatchesStagehandShape(t *testing.T) {
	result := ObserveResult{Data: []Action{}, Metadata: newMetadata()}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"data":[],"metadata":{"cache":{"status":"DISABLED"},"usage":{}}}`
	if string(raw) != want {
		t.Fatalf("observe result JSON\n got: %s\nwant: %s", raw, want)
	}
}

func TestExtractResultMatchesStagehandShape(t *testing.T) {
	result := ExtractResult{Data: json.RawMessage(`{"email":"hi@example.com"}`), Metadata: newMetadata()}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"data":{"email":"hi@example.com"},"metadata":{"cache":{"status":"DISABLED"},"usage":{}}}`
	if string(raw) != want {
		t.Fatalf("extract result JSON\n got: %s\nwant: %s", raw, want)
	}
}

// An Action with no method and no arguments omits both, exactly as the generated
// model does.
func TestActionOmitsEmptyFields(t *testing.T) {
	raw, err := json.Marshal(Action{Selector: "#go", Description: "button \"Go\""})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"description":"button \"Go\"","selector":"#go"}`
	if string(raw) != want {
		t.Fatalf("action JSON\n got: %s\nwant: %s", raw, want)
	}
}

func TestMetricsAreZeroWithoutAModel(t *testing.T) {
	raw, err := json.Marshal(StagehandMetrics{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back map[string]float64
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for k, v := range back {
		if v != 0 {
			t.Errorf("%s = %v; want 0", k, v)
		}
	}
	if len(back) != 15 {
		t.Errorf("got %d metric fields; want 15", len(back))
	}
}
