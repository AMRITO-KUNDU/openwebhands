package openwebhands

import (
	"reflect"
	"sort"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// The deterministic engine behind Act, Observe and Extract.
//
// Client asks a model which element an instruction means. With no model in
// the process, the honest alternative is a scored match over the words the page
// already uses, and an extraction that reports only what it actually found.

// schemaFields reads the field names out of whatever a caller passed: a map's
// keys, a struct's json tags, a list of names, or nothing at all.
func schemaFields(schema any) []string {
	if schema == nil {
		return []string{"value"}
	}
	switch v := schema.(type) {
	case []string:
		return v
	case map[string]any:
		out := make([]string, 0, len(v))
		for k := range v {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	case map[string]string:
		out := make([]string, 0, len(v))
		for k := range v {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	rv := reflect.ValueOf(schema)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return []string{"value"}
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return []string{"value"}
	}
	t := rv.Type()
	out := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue
		}
		name := f.Name
		if tag := f.Tag.Get("json"); tag != "" {
			n := strings.Split(tag, ",")[0]
			if n == "-" {
				continue
			}
			if n != "" {
				name = n
			}
		}
		out = append(out, name)
	}
	if len(out) == 0 {
		return []string{"value"}
	}
	return out
}

// matchField finds the element that answers a field name and returns what the
// page shows for it: the value if it holds one, its name otherwise.
func matchField(snap contracts.Snapshot, field string) (string, bool) {
	words := tokens(strings.ReplaceAll(strings.ReplaceAll(field, "_", " "), "-", " "))
	if len(words) == 0 {
		words = []string{strings.ToLower(field)}
	}
	best := 0
	var bestEl contracts.SnapshotElement
	for _, el := range snap.Elements {
		s := score(el, words, "")
		if s > best {
			best, bestEl = s, el
		}
	}
	if best == 0 {
		return "", false
	}
	if bestEl.Value != "" {
		return bestEl.Value, true
	}
	if bestEl.Name != "" {
		return bestEl.Name, true
	}
	return "", false
}

// deriveArguments fills in a method's operands from the instruction itself.
//
// A model would read "fill the email with hi@example.com" and hand back both the
// element and the value. Without one, the value is already in the sentence — it
// is the part after "with", or inside quotes — so it is taken from there rather
// than left empty. An action that resolves the right element and then types
// nothing is the worst of both worlds: it looks like it worked.
func deriveArguments(instruction string, a *Action) {
	if len(a.Arguments) > 0 {
		return
	}
	switch strings.ToLower(a.Method) {
	case "fill", "type", "select", "press", "upload", "drag", "scroll", "goto", "navigate", "eval", "evaluate":
	default:
		return
	}
	lower := strings.ToLower(instruction)

	for _, pair := range [][2]string{{`"`, `"`}, {`'`, `'`}} {
		if i := strings.Index(instruction, pair[0]); i >= 0 {
			rest := instruction[i+len(pair[0]):]
			if j := strings.Index(rest, pair[1]); j > 0 {
				if v := strings.TrimSpace(rest[:j]); v != "" {
					a.Arguments = []string{v}
					return
				}
			}
		}
	}

	if strings.ToLower(a.Method) == "press" {
		if i := strings.Index(lower, "press "); i >= 0 {
			fields := strings.Fields(instruction[i+len("press "):])
			if len(fields) > 0 {
				a.Arguments = []string{strings.Trim(fields[0], ".,:;!?\"'")}
				return
			}
		}
		return
	}

	for _, marker := range []string{" with ", " as ", " to ", " into it ", " = "} {
		if i := strings.Index(lower, marker); i >= 0 {
			v := strings.Trim(strings.TrimSpace(instruction[i+len(marker):]), " \t.,;:!?\"'")
			if v != "" {
				a.Arguments = []string{v}
				return
			}
		}
	}

	for _, marker := range []string{" into ", " in the ", " in ", " on the "} {
		if i := strings.Index(lower, marker); i >= 0 {
			head := strings.Fields(strings.TrimSpace(instruction[:i]))
			if len(head) > 1 {
				head = head[1:]
			}
			if v := strings.Trim(strings.Join(head, " "), " \t.,;:!?\"'"); v != "" {
				a.Arguments = []string{v}
				return
			}
		}
	}
}
