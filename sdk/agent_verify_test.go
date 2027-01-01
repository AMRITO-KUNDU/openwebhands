package openwebhands

import (
	"strings"
	"testing"
)

func TestAgentExpectationValidate(t *testing.T) {
	for _, tc := range []struct {
		e     AgentExpectation
		valid bool
	}{
		{AgentExpectation{}, false},
		{AgentExpectation{Text: "Saved"}, true},
		{AgentExpectation{URLContains: "/settings"}, true},
		{AgentExpectation{Text: "Saved", URLContains: "/settings"}, true},
		{AgentExpectation{Text: "  "}, false},
		{AgentExpectation{Text: "  ", URLContains: "/settings"}, false},
		{AgentExpectation{Text: strings.Repeat("x", 4097)}, false},
	} {
		if got := tc.e.Validate() == nil; got != tc.valid {
			t.Fatalf("%+v: valid=%v", tc.e, got)
		}
	}
}
