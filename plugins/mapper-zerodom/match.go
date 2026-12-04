package mapper

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"openwebhands/contracts"
)

// Finding the control a caller named.
//
// The caller types what the page says, in the page's language. This matches that
// against accessible names, and refuses when more than one control answers — a
// guess here is how an agent deletes the wrong row.

// Resolve finds the elements a person's description refers to. It reports every
// match and never chooses between them: a caller that is about to act must
// refuse an ambiguous target rather than guess, which is what prevents a
// misclick.
func (m *ZeroDOMMapper) Resolve(ctx context.Context, tab contracts.Tab, query string) ([]contracts.Element, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("target is empty")
	}

	// 1. Prefer an exact name from the most recent live accessibility look. Some
	// trees expose the same name on a control and its gridcell/generic wrappers;
	// prefer a known interactive role when present, but preserve duplicate
	// actionable matches so the caller can refuse ambiguity. The DOM text scan
	// below can also expose only a repeated piece of a control's name (for example,
	// the day number "14"), making an otherwise exact target look ambiguous.
	// lastLook is replaced with the complete current target set by Look.
	var observedExact []contracts.Element
	for _, e := range m.lastLook {
		if e.Name != "" && strings.EqualFold(strings.TrimSpace(e.Name), q) {
			observedExact = append(observedExact, e)
		}
	}
	if len(observedExact) > 0 {
		var actionableExact []contracts.Element
		for _, e := range observedExact {
			if interactiveRoles[strings.ToLower(strings.TrimSpace(e.Role))] {
				actionableExact = append(actionableExact, e)
			}
		}
		if len(actionableExact) > 0 {
			observedExact = actionableExact
		} else {
			// Chrome may expose a visually clickable, non-semantic target only as a
			// generic AX node. That handle cannot be resolved by role/name at click time.
			// Prefer an exact current deep DOM locator for such a target when available;
			// if it is not found, retain the observed AX target rather than guessing.
			genericExact := false
			for _, e := range observedExact {
				role := strings.ToLower(strings.TrimSpace(e.Role))
				if role == "generic" || role == "statictext" {
					genericExact = true
					break
				}
			}
			if genericExact {
				found, findErr := m.Find(ctx, tab, q, "text")
				if findErr == nil {
					var deepExact []contracts.Element
					for _, e := range found {
						if !strings.EqualFold(strings.TrimSpace(e.Name), q) {
							continue
						}
						locator, ok := m.Locator(e.Handle)
						if ok && strings.HasPrefix(locator, contracts.DeepPrefix) {
							deepExact = append(deepExact, e)
						}
					}
					if len(deepExact) > 0 {
						sort.SliceStable(deepExact, func(i, j int) bool { return deepExact[i].Handle < deepExact[j].Handle })
						return deepExact, nil
					}
				}
			}
		}
		sort.SliceStable(observedExact, func(i, j int) bool { return observedExact[i].Handle < observedExact[j].Handle })
		return observedExact, nil
	}

	// 2. An exact name from the deep scan is better than a substring, so prefer it.
	els, err := m.Find(ctx, tab, q, "text")
	if err != nil {
		return nil, err
	}
	var exact []contracts.Element
	for _, e := range els {
		if strings.EqualFold(strings.TrimSpace(e.Name), q) {
			exact = append(exact, e)
		}
	}
	if len(exact) > 0 {
		return exact, nil
	}
	if len(els) > 0 {
		return els, nil
	}

	// 3. Nothing matched. A caller — often a model — may describe the target
	// ("the Email field") rather than quote it, so retry on significant words.
	// For multiword names, require multiple independent terms to match: otherwise
	// a missing long target such as an airport name can resolve to an unrelated
	// control that happens to contain one common word such as "International".
	words := significantWords(q)
	minOverlap := requiredSignificantWordOverlap(words)
	for _, w := range words {
		got, gerr := m.Find(ctx, tab, w, "text")
		if gerr != nil || len(got) == 0 {
			continue
		}
		if minOverlap <= 1 {
			return got, nil
		}
		var supported []contracts.Element
		for _, candidate := range got {
			if significantWordOverlap(candidate.Name, words) >= minOverlap {
				supported = append(supported, candidate)
			}
		}
		if len(supported) > 0 {
			return supported, nil
		}
	}

	// 4. Last resort: the list `look` handed the caller. It says "act on any of
	// these by name", so a name from that list must resolve — otherwise we
	// advertise targets and then refuse to act on them. This runs last so it
	// cannot make an ordinary target ambiguous; it only reaches what nothing else
	// can, such as a control the browser reports as clickable whose role we do
	// not model.
	var advertised []contracts.Element
	for _, e := range m.refMeta {
		if e.Name != "" && strings.EqualFold(strings.TrimSpace(e.Name), q) {
			advertised = append(advertised, e)
		}
	}
	if len(advertised) > 0 {
		sort.SliceStable(advertised, func(i, j int) bool { return advertised[i].Handle < advertised[j].Handle })
		return advertised, nil
	}
	return nil, nil
}

// significantWords returns the words of a phrase that are worth matching on,
// longest first: "the Email field" should try "Email", not "the".
func significantWords(q string) []string {
	stop := map[string]bool{
		"the": true, "a": true, "an": true, "this": true, "that": true, "its": true,
		"field": true, "button": true, "link": true, "box": true, "input": true,
		"click": true, "type": true, "into": true, "on": true, "in": true, "to": true,
		"and": true, "for": true, "with": true, "please": true,
	}
	var out []string
	for _, w := range strings.FieldsFunc(q, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) < 2 || stop[strings.ToLower(w)] {
			continue
		}
		out = append(out, w)
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

func requiredSignificantWordOverlap(words []string) int {
	switch n := len(words); {
	case n <= 1:
		return n
	case n < 5:
		return 2
	default:
		return (n + 1) / 2
	}
}

func significantWordOverlap(name string, words []string) int {
	lowerName := strings.ToLower(name)
	seen := make(map[string]bool, len(words))
	matched := 0
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		if seen[lowerWord] {
			continue
		}
		seen[lowerWord] = true
		if strings.Contains(lowerName, lowerWord) {
			matched++
		}
	}
	return matched
}

// squeeze collapses the whitespace a landmark's name carries from the markup. An
// accessible name can hold newlines and runs of spaces, and a landmark is printed
// inside an error message — where a line break turns one candidate into two lines
// and makes the list hard to read, or to parse.
func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }
