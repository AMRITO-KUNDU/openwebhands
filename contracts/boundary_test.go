package contracts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoAgentContract enforces Article XIII: this repo is a browser FOR agents,
// not an agent. A goal-running interface here would make the framework own the
// control loop, which is out of order.
func TestNoAgentContract(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		for _, bad := range []string{"type Agent interface", "type Task struct", "type Result struct"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s declares %q; the control loop belongs to the caller (Article XIII)", f, bad)
			}
		}
	}
}
