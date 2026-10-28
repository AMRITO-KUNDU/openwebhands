package socket

import (
	"context"
	"path/filepath"
	"testing"

	"openwebhands/kernel"
)

// TestRunRecipe runs a recipe against an in-process daemon: good steps pass, a
// bad step fails, and the report is not OK.
func TestRunRecipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ab.sock")

	p := New(path)
	if err := p.Init(context.Background(), kernel.Dependencies{}); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer p.Stop(context.Background())

	c, err := Dial(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	rep := RunRecipe(c, Recipe{Name: "t", Steps: []Step{
		{Op: "ping"}, {Op: "ping"}, {Op: "bogus"},
	}})

	if rep.Total != 3 {
		t.Fatalf("Total = %d, want 3", rep.Total)
	}
	if rep.Passed != 2 {
		t.Fatalf("Passed = %d, want 2", rep.Passed)
	}
	if rep.OK {
		t.Fatal("report should not be OK when a step failed")
	}
	if rep.Results[2].Err == "" {
		t.Fatal("failing step should carry an error")
	}
}
