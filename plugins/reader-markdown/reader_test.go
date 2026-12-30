package reader

import (
	"context"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
	"testing"
)

type fixtureTab struct{ contracts.Tab }

func (fixtureTab) RenderedDocument(context.Context, contracts.ReadOptions) (contracts.RenderedDocument, error) {
	return contracts.RenderedDocument{URL: "https://example.com", Title: "Example", Scope: "main", Content: `<h1>Title</h1><p><strong>Important</strong> <a href="https://example.com/docs">Docs</a></p><table><thead><tr><th>A</th><th>B</th></tr></thead><tbody><tr><td>1</td><td>2</td></tr></tbody></table>`}, nil
}
func TestUpstreamConverter(t *testing.T) {
	got, err := (Plugin{}).Read(context.Background(), fixtureTab{}, contracts.ReadOptions{Format: "markdown", Main: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Title", "**Important**", "[Docs](https://example.com/docs)", "| A", "| 1"} {
		if !strings.Contains(got.Text, want) {
			t.Fatalf("missing %q in %s", want, got.Text)
		}
	}
	if got.Scope != "main" || got.Format != "markdown" {
		t.Fatal(got)
	}
}
