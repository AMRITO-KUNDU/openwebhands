package contracts

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoAgentContract enforces Article XIII: this repo is a browser FOR agents,
// not an agent. A goal-running interface here would make the framework own the
// control loop, which is out of order.
func TestNoAgentContract(t *testing.T) {
	bad := []string{"type Agent interface", "type Task struct", "type Result struct"}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(b)
		for _, s := range bad {
			if strings.Contains(src, s) {
				t.Errorf("%s declares %q; the control loop belongs to the caller (Article XIII)", path, s)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
