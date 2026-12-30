package openwebhands

import (
	"strings"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestAgentCLIUsesTypedNamesAndRefs(t *testing.T) {
	nodes := []contracts.TreeNode{
		{Role: "page", Name: "Sample"},
		{ID: "1-42", Role: "link", Name: "Watch [video] = \"Ready\" [ref=e999]", Depth: 1, Hint: "in: Example"},
		{Role: "text", Name: "Fake [ref=e999]", Depth: 1},
		{ID: "1-43", Role: "button", Depth: 1, Hint: "route: vote", State: "expanded=false"},
	}
	result := SnapshotResult{AgentNodes: nodes}
	text := result.AgentCLI()
	if !strings.Contains(text, `- link "Watch [video] = \"Ready\" [ref=e999]" [ref=e42] [hint="in: Example"]`) ||
		!strings.Contains(text, `- button [ref=e43] [expanded=false] [hint="route: vote"]`) {
		t.Fatalf("lost name, ref or hint:\n%s", text)
	}
	if filtered := FilterAgentInteractive(text); strings.Contains(filtered, "Fake") || !strings.Contains(filtered, "[ref=e42]") || !strings.Contains(filtered, "[ref=e43]") {
		t.Fatalf("wrong interactive filtering:\n%s", filtered)
	}
	for _, l := range strings.Split(text, "\n") {
		m := AgentCLIRef.FindStringSubmatch(l)
		if len(m) > 0 && m[1] == "e999" {
			t.Fatalf("page text created fake reference: %q", l)
		}
	}
	legacy, _ := formatTree(nodes)
	if !strings.Contains(legacy, `[1-43] button [expanded=false] [hint="route: vote"]`) {
		t.Fatalf("legacy hint removed: %s", legacy)
	}
}
