package mapper

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"openwebhands/contracts"
)

// The delta: what changed since the last look, and nothing else.
//
// This is the whole token argument. A page that did not change costs one line —
// "no change since the last look" — instead of a second full description, and the
// caller can tell the difference between "nothing happened" and "I was not told".

// consoleErrors renders recent console errors as one line, or "" when there are
// none. Only errors: a page that throws is the one an agent needs to know about,
// and warnings on a normal page are noise.
func consoleErrors(msgs []contracts.ConsoleMessage) string {
	var errs []string
	for _, m := range msgs {
		if strings.EqualFold(m.Level, "error") {
			if t := squeeze(m.Text); t != "" {
				errs = append(errs, t)
			}
		}
	}
	if len(errs) == 0 {
		return ""
	}
	// A page usually repeats one failure; the last few are the story.
	if len(errs) > 4 {
		errs = errs[len(errs)-4:]
	}
	for i, e := range errs {
		if len(e) > 120 {
			errs[i] = e[:120] + "\u2026"
		}
	}
	return "!! The page is reporting errors — it may misbehave:\n    " +
		strings.Join(errs, "\n    ") + "\n"
}

// sameAsPrev reports whether an element reads exactly as it did last time.
func sameAsPrev(prev map[string]contracts.Element, t contracts.Element) bool {
	p, ok := prev[t.Handle]
	if !ok {
		return false
	}
	return describe(p.Role, p.Name, p.Value) == describe(t.Role, t.Name, t.Value)
}

// deltaOf is the change between two looks, or nil when there is nothing to
// compare against (the first look, or the first after a navigation).
func deltaOf(now []contracts.Element, prev map[string]contracts.Element) (*contracts.PageDelta, int) {
	if prev == nil {
		return nil, 0
	}
	cur := make(map[string]contracts.Element, len(now))
	for _, t := range now {
		cur[t.Handle] = t
	}
	d := &contracts.PageDelta{}
	unchanged := 0
	for _, t := range now {
		p, ok := prev[t.Handle]
		switch {
		case !ok:
			d.Added = append(d.Added, t)
		case describe(p.Role, p.Name, p.Value) != describe(t.Role, t.Name, t.Value):
			d.Changed = append(d.Changed, t)
		default:
			unchanged++
		}
	}
	for _, p := range prev {
		if _, ok := cur[p.Handle]; !ok {
			d.Removed = append(d.Removed, p)
		}
	}
	sort.SliceStable(d.Added, func(i, j int) bool { return d.Added[i].Handle < d.Added[j].Handle })
	sort.SliceStable(d.Changed, func(i, j int) bool { return d.Changed[i].Handle < d.Changed[j].Handle })
	return d, unchanged
}

// writeDelta reports what changed since the previous look, actionable first. What
// did not change is still named — in one line rather than not at all — so a caller
// keeps the ability to act on it by name without paying to be told about it twice.
func writeDelta(out *strings.Builder, now []contracts.Element, prev map[string]contracts.Element) {
	cur := make(map[string]contracts.Element, len(now))
	for _, t := range now {
		cur[t.Handle] = t
	}

	var added, changed, gone, still []contracts.Element
	for _, t := range now {
		p, ok := prev[t.Handle]
		switch {
		case !ok:
			added = append(added, t)
		case describe(p.Role, p.Name, p.Value) != describe(t.Role, t.Name, t.Value):
			changed = append(changed, t)
		default:
			still = append(still, t)
		}
	}
	for h, p := range prev {
		if _, ok := cur[h]; !ok {
			gone = append(gone, p)
		}
	}

	byHandle := func(s []contracts.Element) {
		sort.SliceStable(s, func(i, j int) bool { return s[i].Handle < s[j].Handle })
	}
	byHandle(added)
	byHandle(changed)
	byHandle(gone)
	byHandle(still)

	if len(added)+len(changed)+len(gone) == 0 {
		fmt.Fprintf(out, "no change since the last look")
	} else {
		fmt.Fprintf(out, "delta since the last look: %d added, %d changed, %d gone",
			len(added), len(changed), len(gone))
	}
	if len(still) > 0 {
		fmt.Fprintf(out, " (%d unchanged)", len(still))
	}
	out.WriteString("\n")

	for _, t := range added {
		fmt.Fprintf(out, "  +[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}
	for _, t := range changed {
		fmt.Fprintf(out, "  ~[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}
	for _, t := range gone {
		fmt.Fprintf(out, "  -[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}

	if len(still) > 0 {
		seen := map[string]bool{}
		names := make([]string, 0, len(still))
		for _, t := range still {
			n := squeeze(t.Name)
			if n == "" || seen[n] {
				continue
			}
			seen[n] = true
			names = append(names, strconv.Quote(n))
		}
		const maxNames = 12
		if len(names) > maxNames {
			extra := len(names) - maxNames
			names = append(names[:maxNames], fmt.Sprintf("… %d more", extra))
		}
		if len(names) > 0 {
			fmt.Fprintf(out, "unchanged and still actionable: %s\n", strings.Join(names, ", "))
		}
	}
}
