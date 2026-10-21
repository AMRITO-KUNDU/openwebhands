package contracts

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestEveryContractFieldIsUsed guards against a field that looks present and does
// nothing.
//
// Three times in one session a contract promised something the code did not do:
// a tool-name matcher nothing called, a UserDataDir nothing read, an ExecPath
// nothing read. Each looked like a feature in the contract, each was a no-op at
// runtime, and each was found by accident — by reading the launch path for an
// unrelated reason.
//
// That is not three mistakes, it is a missing check. This is the check.
//
// A field counts as used when its name appears anywhere in the tree outside its
// own declaration, either read as a selector (x.Field) or set as a struct-literal
// key (Field: ...). The scan is by name, so it can miss a field that shares a name
// with a live one on another type — a false negative, which is the safe direction
// for a guard. It does not produce false positives, which would be worse: a guard
// that cries wolf gets deleted.
func TestEveryContractFieldIsUsed(t *testing.T) {
	fset := token.NewFileSet()

	// Every exported field declared in this package.
	declared := map[string]string{} // field -> type it belongs to
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing the package: %v", err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", f, err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, fld := range st.Fields.List {
				for _, nm := range fld.Names {
					if nm.IsExported() {
						declared[nm.Name] = ts.Name.Name
					}
				}
			}
			return true
		})
	}
	if len(declared) < 20 {
		t.Fatalf("only found %d contract fields — the scan is probably wrong, not the code", len(declared))
	}

	// Every name used anywhere in the tree.
	used := map[string]int{}
	root := ".."
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if strings.Contains(path, "/.git/") {
			return nil
		}
		af, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return nil // a file that does not parse is not this test's business
		}
		ast.Inspect(af, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.SelectorExpr:
				used[v.Sel.Name]++
			case *ast.KeyValueExpr:
				if id, ok := v.Key.(*ast.Ident); ok {
					used[id.Name]++
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking the tree: %v", err)
	}

	var dead []string
	for name, owner := range declared {
		if used[name] == 0 {
			dead = append(dead, owner+"."+name)
		}
	}
	sort.Strings(dead)

	if len(dead) > 0 {
		t.Errorf("contract fields nothing reads:\n  %s\n\n"+
			"A field that is declared and never used is a feature that looks present\n"+
			"and does nothing at runtime. Either wire it up or delete it — a config\n"+
			"option a user can set that has no effect is worse than no option at all.",
			strings.Join(dead, "\n  "))
	}
}
