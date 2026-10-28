package main

import (
	"os"
	"strings"
	"testing"
)

// TestSkillDocumentsEveryVerb guards against the skill drifting out of date.
// It had: 21 of 37 commands were missing, including find and assert — so the
// agent-facing instructions did not describe half the tool.
func TestSkillDocumentsEveryVerb(t *testing.T) {
	b, err := os.ReadFile("../../skills/openwebhands/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)

	for v := range clientVerbs {
		if !strings.Contains(doc, v) {
			t.Errorf("SKILL.md does not mention the %q command", v)
		}
	}
	for _, v := range []string{"serve", "mcp-http", "run", "bench", "ask", "help", "version"} {
		if !strings.Contains(doc, v) {
			t.Errorf("SKILL.md does not mention the %q command", v)
		}
	}
}
